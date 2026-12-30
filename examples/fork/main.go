// Command fork proves the Go SDK against a live Virtax cluster by doing
// the platform's signature move with nothing but the SDK: make a machine
// from an image, run a web server in it, write a page into it, take a
// point of it, and start a second machine from the point — a fork — then
// show both machines answering, the fork under its own name serving the
// page the original was serving when the point was taken.
//
// Run it against any cluster the SDK can dial:
//
//	VIRTAX_ADDR=192.168.1.157:7400 VIRTAX_API_KEY_FILE=/path/to/key go run ./examples/fork
//
// Flags:
//
//	-addr      cluster address (default $VIRTAX_ADDR, else 192.168.1.157:7400)
//	-key       API key (default $VIRTAX_API_KEY)
//	-key-file  file holding the API key (default $VIRTAX_API_KEY_FILE)
//	-prefix    name prefix for everything it makes (default "go-fork")
//	-range     the ingress range public ports are taken from (default
//	           $VIRTAX_RANGE, else "ports", the one-server range's name)
//	-keep      leave what it made in place (default: clean up at the end)
//	-cleanup   only remove what a -keep run with this prefix left, then exit
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	virtax "github.com/1OF1Research/virtax-go"
	controlportpb "github.com/1OF1Research/virtax-go/gen/virtax/control/port"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

const (
	image    = "docker.io/library/busybox:1.37"
	pagePath = "/index.html"
	pageBody = "hello from web-1\n"
)

var (
	addr      = flag.String("addr", envOr("VIRTAX_ADDR", "192.168.1.157:7400"), "cluster address")
	key       = flag.String("key", os.Getenv("VIRTAX_API_KEY"), "API key")
	keyFile   = flag.String("key-file", os.Getenv("VIRTAX_API_KEY_FILE"), "file holding the API key")
	prefix    = flag.String("prefix", "go-fork", "name prefix for everything created")
	rangeName = flag.String("range", envOr("VIRTAX_RANGE", "ports"), "ingress range for public ports")
	keep      = flag.Bool("keep", false, "leave what was made in place")
	cleanOnly = flag.Bool("cleanup", false, "remove what a previous -keep run with this prefix left, then exit")
)

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func step(format string, args ...any) {
	fmt.Printf("\n== %s\n", fmt.Sprintf(format, args...))
}

func say(format string, args ...any) {
	fmt.Printf("   %s\n", fmt.Sprintf(format, args...))
}

// failCleanup, when set, runs before a failure exit: os.Exit skips
// deferred calls, so the cleanup a non-keep run promises has to hang
// here instead.
var failCleanup func()

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "\nFAILED: %s\n", fmt.Sprintf(format, args...))
	if failCleanup != nil {
		failCleanup()
	}
	os.Exit(1)
}

func minutes(m int) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Duration(m)*time.Minute)
}

// made tracks what this run created, by id, for cleanup.
type made struct {
	ports    []string
	machines []string
	points   []string
	disks    []string
	networks []string
}

func (m *made) cleanup(c *virtax.Client) {
	ctx, cancel := minutes(5)
	defer cancel()
	for _, id := range m.ports {
		if _, err := c.Ports.Release(ctx, id); err != nil {
			say("releasing port %s: %v", id, err)
		}
	}
	for _, id := range m.machines {
		_, _ = c.Machines.StopAndWait(ctx, id)
		if _, err := c.Machines.Remove(ctx, id); err != nil {
			say("removing machine %s: %v", id, err)
		}
	}
	for _, id := range m.points {
		if _, err := c.Points.Remove(ctx, id); err != nil {
			say("removing point %s: %v", id, err)
		}
	}
	for _, id := range m.disks {
		if _, err := c.Disks.Remove(ctx, id); err != nil {
			say("removing disk %s: %v", id, err)
		}
	}
	for _, id := range m.networks {
		if _, err := c.Networks.Remove(ctx, id); err != nil {
			say("removing network %s: %v", id, err)
		}
	}
	say("cleanup done")
}

// exec runs a command in a machine and prints it with what it wrote.
func exec(ctx context.Context, c *virtax.Client, machine string, command ...string) string {
	fmt.Printf("   $ %s\n", strings.Join(command, " "))
	result, err := c.Inside.Exec(ctx, machine, command...)
	if err != nil {
		fail("exec in %s: %v", machine, err)
	}
	out := strings.TrimRight(string(result.Output), "\n")
	for _, line := range strings.Split(out, "\n") {
		fmt.Printf("   %s\n", line)
	}
	if len(result.Errors) > 0 {
		fmt.Printf("   (stderr) %s\n", strings.TrimRight(string(result.Errors), "\n"))
	}
	if result.Signal != "" {
		fail("command in %s ended by signal %s", machine, result.Signal)
	}
	if result.Code != 0 {
		fail("command in %s exited %d", machine, result.Code)
	}
	return out
}

func netAddress(placed *virtax.Placed, device string) string {
	for _, dev := range placed.GetShape().GetDevices() {
		if nd := dev.GetNet(); nd != nil && nd.GetName() == device {
			return nd.GetAddress()
		}
	}
	return ""
}

func main() {
	flag.Parse()

	apiKey := *key
	if apiKey == "" && *keyFile != "" {
		raw, err := os.ReadFile(*keyFile)
		if err != nil {
			fail("reading the API key file: %v", err)
		}
		apiKey = strings.TrimSpace(string(raw))
	}
	if apiKey == "" {
		fail("no API key: pass -key, set VIRTAX_API_KEY, or point -key-file at the key file")
	}

	client, err := virtax.Dial(*addr, virtax.WithAPIKey(apiKey))
	if err != nil {
		fail("dialing the cluster: %v", err)
	}
	defer client.Close()
	say("connected to %s", *addr)

	if *cleanOnly {
		cleanupByName(client)
		return
	}

	created := &made{}
	if !*keep {
		defer created.cleanup(client)
		failCleanup = func() { created.cleanup(client) }
	}

	ctx, cancel := minutes(20)
	defer cancel()

	step("Cluster version")
	version, err := client.Cluster.Version(ctx)
	if err != nil {
		fail("cluster version: %v", err)
	}
	say("build %s, rules %d", version.GetBuild(), version.GetRules())

	step("Network %s-net", *prefix)
	network, err := client.Networks.Create(ctx, virtax.Named(*prefix+"-net"), "")
	if err != nil {
		if e, ok := virtax.FromError(err); ok && e.Class == virtax.ClassConflict {
			networks, lerr := client.Networks.List(ctx, virtax.Matching(*prefix+"-net", nil, nil))
			if lerr != nil || len(networks) == 0 {
				fail("the network name is taken and listing it failed: %v", err)
			}
			network = networks[0]
			say("reusing the network of that name: %s", network.GetId())
		} else {
			fail("creating the network: %v", err)
		}
	} else {
		created.networks = append(created.networks, network.GetId())
		say("network %s", network.GetId())
	}

	step("Disk from image %s", image)
	disk, err := client.Disks.FromImage(ctx, image, virtax.Named(*prefix+"-boot"))
	if err != nil {
		fail("making the disk: %v", err)
	}
	created.disks = append(created.disks, disk.GetId())
	disk, err = client.Disks.WaitReady(ctx, disk.GetId())
	if err != nil {
		fail("waiting for the disk: %v", err)
	}
	say("disk %s ready, %d bytes", disk.GetId(), disk.GetSize())

	step("Machine %s-web-1 from the disk, running httpd", *prefix)
	web1, err := client.Machines.Create(ctx,
		virtax.OCIStart(disk.GetId(), 1, 512<<20, "httpd", "-f", "-p", "8080"),
		virtax.Named(*prefix+"-web-1"),
		[]*virtax.Device{virtax.NetDevice("eth0", network.GetId())})
	if err != nil {
		fail("creating web-1: %v", err)
	}
	created.machines = append(created.machines, web1.GetId())
	web1, err = client.Machines.Until(ctx, web1.GetId(), virtax.PhaseRunning)
	if err != nil {
		fail("waiting for web-1 to run: %v", err)
	}
	say("machine %s running on %s, eth0 %s", web1.GetId(), web1.GetOn(), netAddress(web1, "eth0"))

	step("Write the page into web-1")
	if _, err := client.Fs.WriteFile(ctx, web1.GetId(), pagePath, []byte(pageBody), nil); err != nil {
		fail("writing %s: %v", pagePath, err)
	}
	say("wrote %s: %q", pagePath, strings.TrimRight(pageBody, "\n"))

	step("web-1 answers")
	exec(ctx, client, web1.GetId(), "hostname")
	page := exec(ctx, client, web1.GetId(), "wget", "-qO-", "http://127.0.0.1:8080/")
	if page != strings.TrimRight(pageBody, "\n") {
		fail("web-1 served %q, want %q", page, strings.TrimRight(pageBody, "\n"))
	}

	step("Public port for web-1")
	port1, err := client.Ports.AllocateTCP(ctx, *rangeName, web1.GetId(), "eth0", 8080, virtax.Named(*prefix+"-web-1-port"))
	if err != nil {
		fail("allocating web-1's port: %v", err)
	}
	created.ports = append(created.ports, port1.GetId())
	say("public port %s -> web-1:8080 at %s:%d", port1.GetId(), port1.GetAddress(), port1.GetPort())

	step("Capture a point of web-1")
	point, err := client.Machines.Capture(ctx, web1.GetId(), virtax.Named(*prefix+"-point"))
	if err != nil {
		fail("capturing the point: %v", err)
	}
	created.points = append(created.points, point.GetId())
	point, err = client.Points.WaitReady(ctx, point.GetId())
	if err != nil {
		fail("waiting for the point: %v", err)
	}
	say("point %s of %s ready", point.GetId(), point.GetOf())

	step("Copy the point's boot disk")
	bootDisk := virtax.BootDisk(point)
	if bootDisk == "" {
		fail("the point names no boot disk")
	}
	copyDisk, err := client.Disks.Copy(ctx, bootDisk, virtax.Named(*prefix+"-boot-copy"))
	if err != nil {
		fail("copying the boot disk: %v", err)
	}
	created.disks = append(created.disks, copyDisk.GetId())
	copyDisk, err = client.Disks.WaitReady(ctx, copyDisk.GetId())
	if err != nil {
		fail("waiting for the copy: %v", err)
	}
	say("copy %s of disk %s ready", copyDisk.GetId(), bootDisk)

	step("Fork: machine %s-web-2 from the point", *prefix)
	var devices []*virtax.Device
	for _, dev := range point.GetShape().GetDevices() {
		switch {
		case dev.GetNet() != nil:
			nd := dev.GetNet()
			forkNet := virtax.NetDevice(nd.GetName(), network.GetId())
			if egress := nd.GetEgress(); egress != nil {
				forkNet.GetNet().Egress = egress
			}
			devices = append(devices, forkNet)
		case dev.GetBlock() != nil && dev.GetBlock().GetName() != "boot":
			// A block besides the boot disk: copy the point's disk of
			// that name and attach the copy under the same name.
			name := dev.GetBlock().GetName()
			for _, pd := range point.GetDisks() {
				if pd.GetName() != name {
					continue
				}
				extra, err := client.Disks.Copy(ctx, pd.GetDisk(), virtax.Named(*prefix+"-"+name+"-copy"))
				if err != nil {
					fail("copying the point's %s disk: %v", name, err)
				}
				created.disks = append(created.disks, extra.GetId())
				if _, err := client.Disks.WaitReady(ctx, extra.GetId()); err != nil {
					fail("waiting for the %s copy: %v", name, err)
				}
				devices = append(devices, virtax.BlockDevice(name, extra.GetId()))
			}
		}
	}
	web2, err := client.Machines.Create(ctx,
		virtax.PointStart(point.GetId(), copyDisk.GetId()),
		virtax.Named(*prefix+"-web-2"),
		devices)
	if err != nil {
		fail("creating the fork: %v", err)
	}
	created.machines = append(created.machines, web2.GetId())
	web2, err = client.Machines.Until(ctx, web2.GetId(), virtax.PhaseRunning)
	if err != nil {
		fail("waiting for the fork to run: %v", err)
	}
	say("machine %s running on %s, eth0 %s", web2.GetId(), web2.GetOn(), netAddress(web2, "eth0"))

	step("The fork answers — its own name, the original's page")
	name := exec(ctx, client, web2.GetId(), "hostname")
	if name != *prefix+"-web-2" {
		fail("the fork's hostname is %q, want %q", name, *prefix+"-web-2")
	}
	served := exec(ctx, client, web2.GetId(), "wget", "-qO-", "http://127.0.0.1:8080/")
	if served != strings.TrimRight(pageBody, "\n") {
		fail("the fork served %q, want the page web-1 was serving, %q", served, strings.TrimRight(pageBody, "\n"))
	}

	step("Public port for the fork")
	port2, err := client.Ports.AllocateTCP(ctx, *rangeName, web2.GetId(), "eth0", 8080, virtax.Named(*prefix+"-web-2-port"))
	if err != nil {
		fail("allocating the fork's port: %v", err)
	}
	created.ports = append(created.ports, port2.GetId())
	say("public port %s -> web-2:8080 at %s:%d", port2.GetId(), port2.GetAddress(), port2.GetPort())

	step("Fork proven")
	say("web-1  %s  %s:%d", web1.GetId(), port1.GetAddress(), port1.GetPort())
	say("web-2  %s  %s:%d  (a fork of web-1 from point %s)", web2.GetId(), port2.GetAddress(), port2.GetPort(), point.GetId())
	say("both machines run at once; the fork serves the page the original served when the point was taken")
	if *keep {
		say("left in place (-keep): network %s, disks %v, point %s", network.GetId(), created.disks, point.GetId())
	}
}

// cleanupByName removes everything a -keep run with this prefix left,
// found again by name.
func cleanupByName(c *virtax.Client) {
	ctx, cancel := minutes(5)
	defer cancel()
	found := &made{}
	// Ports are found through their machines below; the port list call
	// takes a machine filter, so gather machines first.
	machines, err := c.Machines.List(ctx, nil)
	if err != nil {
		fail("listing machines for cleanup: %v", err)
	}
	for _, m := range machines {
		if !strings.HasPrefix(m.GetName(), *prefix+"-") {
			continue
		}
		ports, err := c.Ports.List(ctx, portListForMachine(m.GetId()))
		if err == nil {
			for _, p := range ports {
				found.ports = append(found.ports, p.GetId())
			}
		}
		found.machines = append(found.machines, m.GetId())
	}
	if points, err := c.Points.List(ctx, "", virtax.Matching(*prefix+"-point", nil, nil)); err == nil {
		for _, p := range points {
			found.points = append(found.points, p.GetId())
		}
	}
	if disks, err := c.Disks.List(ctx, nil); err == nil {
		for _, d := range disks {
			if strings.HasPrefix(d.GetName(), *prefix+"-") {
				found.disks = append(found.disks, d.GetId())
			}
		}
	}
	if networks, err := c.Networks.List(ctx, virtax.Matching(*prefix+"-net", nil, nil)); err == nil {
		for _, n := range networks {
			found.networks = append(found.networks, n.GetId())
		}
	}
	found.cleanup(c)
}

func portListForMachine(machine string) *controlportpb.ListRequest {
	return &controlportpb.ListRequest{Machine: &machine}
}

var _ = machinepb.Phase_PHASE_RUNNING

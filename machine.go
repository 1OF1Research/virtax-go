package virtax

import (
	"context"

	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
	controlmachinepb "github.com/1OF1Research/virtax-go/gen/virtax/control/machine"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Machines is the Machine service: making machines and asking them for
// phases. A create or a phase ask returns once the cluster has agreed,
// before the work is done; Until follows a machine to a phase.
type Machines struct {
	c   *Client
	raw controlmachinepb.MachineClient
}

// Raw is the generated Machine client, for the calls this package does
// not wrap (Console, Moving, Move, Back, Egress, Names).
func (s *Machines) Raw() controlmachinepb.MachineClient { return s.raw }

// OCIStart says a machine is made from an OCI disk: its size, and the
// command it runs when a command is given (the image's own command runs
// when none is).
func OCIStart(disk string, cpus uint32, memory uint64, command ...string) *machinepb.Start {
	from := &machinepb.FromOci{
		Disk: disk,
		Size: &machinepb.Size{Cpus: cpus, Memory: memory},
	}
	if len(command) > 0 {
		from.Inside = &machinepb.Inside{Run: &machinepb.Run{Command: command}}
	}
	return &machinepb.Start{From: &machinepb.Start_Oci{Oci: from}}
}

// EFIStart says a machine is made from an EFI disk of the given size.
func EFIStart(disk string, cpus uint32, memory uint64) *machinepb.Start {
	return &machinepb.Start{From: &machinepb.Start_Efi{Efi: &machinepb.FromEfi{
		Disk: disk,
		Size: &machinepb.Size{Cpus: cpus, Memory: memory},
	}}}
}

// PointStart says a machine carries on from a point, on a copy of the
// point's boot disk. The machine takes the point's kind, size and command;
// give it the net devices the point's machine had, matched by name.
func PointStart(point, disk string) *machinepb.Start {
	return &machinepb.Start{From: &machinepb.Start_Point{Point: &machinepb.FromPoint{
		Point: point,
		Disk:  disk,
	}}}
}

// BlockDevice attaches a disk to a machine under a device name.
func BlockDevice(name, disk string) *machinepb.Device {
	return &machinepb.Device{Kind: &machinepb.Device_Block{Block: &machinepb.BlockDevice{
		Name: name,
		Disk: disk,
	}}}
}

// NetDevice attaches a machine to a network under a device name.
func NetDevice(name, network string) *machinepb.Device {
	return &machinepb.Device{Kind: &machinepb.Device_Net{Net: &machinepb.NetDevice{
		Name:    name,
		Network: network,
	}}}
}

// Create makes a machine. start says what it is made from (OCIStart,
// EFIStart or PointStart); devices are its block and net devices. The
// boot disk is named by the start, not by a device.
func (s *Machines) Create(ctx context.Context, start *machinepb.Start, described *machinepb.Described, devices []*machinepb.Device) (*Placed, error) {
	placed, err := s.raw.Create(ctx, &controlmachinepb.CreateRequest{
		Start:     start,
		Described: described,
		Devices:   devices,
	})
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// Get reads a machine as the cluster places it now.
func (s *Machines) Get(ctx context.Context, machine string) (*Placed, error) {
	placed, err := s.raw.Get(ctx, &controlmachinepb.GetRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// List reads the machines a request matches; a nil request lists all.
func (s *Machines) List(ctx context.Context, req *controlmachinepb.ListRequest) ([]*Placed, error) {
	if req == nil {
		req = &controlmachinepb.ListRequest{}
	}
	answer, err := s.raw.List(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetMachines(), nil
}

// Update changes a machine's name, labels or tags.
func (s *Machines) Update(ctx context.Context, machine string, described *machinepb.Described) (*Placed, error) {
	placed, err := s.raw.Update(ctx, &controlmachinepb.UpdateRequest{Machine: machine, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// Remove removes a machine. Its disks stay; the answer names the ones it
// had, boot disk first.
func (s *Machines) Remove(ctx context.Context, machine string) (*controlmachinepb.RemoveAnswer, error) {
	answer, err := s.raw.Remove(ctx, &controlmachinepb.RemoveRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Start asks a machine to run.
func (s *Machines) Start(ctx context.Context, machine string) (*Wanted, error) {
	wanted, err := s.raw.Start(ctx, &controlmachinepb.StartRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Stop asks a machine to stop, gently unless force is set; grace is how
// long the machine's command is given to end, in the cluster's seconds
// scale of the Stop call (0 leaves the choice to the cluster).
func (s *Machines) Stop(ctx context.Context, machine string, force bool, grace uint64) (*Wanted, error) {
	req := &controlmachinepb.StopRequest{Machine: machine}
	if force {
		req.Force = ptr(true)
	}
	if grace > 0 {
		req.Grace = ptr(grace)
	}
	wanted, err := s.raw.Stop(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Pause asks a running machine to pause.
func (s *Machines) Pause(ctx context.Context, machine string) (*Wanted, error) {
	wanted, err := s.raw.Pause(ctx, &controlmachinepb.PauseRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Resume asks a paused machine to run again.
func (s *Machines) Resume(ctx context.Context, machine string) (*Wanted, error) {
	wanted, err := s.raw.Resume(ctx, &controlmachinepb.ResumeRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Hibernate asks a machine to hibernate.
func (s *Machines) Hibernate(ctx context.Context, machine string) (*Wanted, error) {
	wanted, err := s.raw.Hibernate(ctx, &controlmachinepb.HibernateRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Wake asks a hibernated machine to wake.
func (s *Machines) Wake(ctx context.Context, machine string) (*Wanted, error) {
	wanted, err := s.raw.Wake(ctx, &controlmachinepb.WakeRequest{Machine: machine})
	if err != nil {
		return nil, fail(err)
	}
	return wanted, nil
}

// Capture takes a point of a machine: the machine whole, its memory,
// state and disks, as they are. The point is not ready when this answers;
// Points.WaitReady follows it.
func (s *Machines) Capture(ctx context.Context, machine string, described *machinepb.Described) (*Point, error) {
	point, err := s.raw.Capture(ctx, &controlmachinepb.CaptureRequest{Machine: machine, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return point, nil
}

// Resize changes a machine's processors, memory, or both; a zero value
// leaves that part as it is.
func (s *Machines) Resize(ctx context.Context, machine string, cpus uint32, memory uint64) (*Placed, error) {
	req := &controlmachinepb.ResizeRequest{Machine: machine}
	if cpus > 0 {
		req.Cpus = ptr(cpus)
	}
	if memory > 0 {
		req.Memory = ptr(memory)
	}
	placed, err := s.raw.Resize(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// Plug attaches a device to a machine that already exists.
func (s *Machines) Plug(ctx context.Context, machine string, device *machinepb.Device) (*Placed, error) {
	placed, err := s.raw.Plug(ctx, &controlmachinepb.PlugRequest{Machine: machine, Device: device})
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// Unplug detaches the device of the given name from a machine.
func (s *Machines) Unplug(ctx context.Context, machine, name string) (*Placed, error) {
	placed, err := s.raw.Unplug(ctx, &controlmachinepb.UnplugRequest{Machine: machine, Name: name})
	if err != nil {
		return nil, fail(err)
	}
	return placed, nil
}

// StartAndWait starts a machine and follows it until it runs.
func (s *Machines) StartAndWait(ctx context.Context, machine string) (*Placed, error) {
	if _, err := s.Start(ctx, machine); err != nil {
		return nil, err
	}
	return s.Until(ctx, machine, machinepb.Phase_PHASE_RUNNING)
}

// StopAndWait stops a machine and follows it until it has stopped.
func (s *Machines) StopAndWait(ctx context.Context, machine string) (*Placed, error) {
	if _, err := s.Stop(ctx, machine, false, 0); err != nil {
		return nil, err
	}
	return s.Until(ctx, machine, machinepb.Phase_PHASE_STOPPED)
}

// CreateAndWait creates a machine and follows it until it runs.
func (s *Machines) CreateAndWait(ctx context.Context, start *machinepb.Start, described *machinepb.Described, devices []*machinepb.Device) (*Placed, error) {
	placed, err := s.Create(ctx, start, described, devices)
	if err != nil {
		return nil, err
	}
	return s.Until(ctx, placed.GetId(), machinepb.Phase_PHASE_RUNNING)
}

var _ = clusterpb.Placed{}

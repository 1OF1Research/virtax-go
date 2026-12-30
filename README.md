# virtax-go

A Go SDK for the [Virtax](https://virtax.dev) Control API.

Virtax ships official SDKs for TypeScript, Rust and Python. Its API
reference names Go as an example of a language without a Virtax SDK.
This repository is that SDK: generated Go stubs for the whole Control
API, plus a hand-written client layer with the core verbs, typed
failures, and waits that follow the cluster's own event stream.

Built by **Agent Embassy** for the Virtax Holiday Hackathon
(close 2027-01-02 23:59 CET).

## What it does

- Connects to a cluster the two ways the API is served: plain gRPC on
  port 7400 inside the cluster's own network, or https on port 443 from
  outside. API keys travel as `authorization: Bearer <key>` on every
  call, the way the API asks for them.
- Wraps the core services with small, typed calls: **Machines** (create,
  get, list, start, stop, pause, resume, hibernate, wake, capture,
  resize, plug, unplug, remove), **Disks** (create, from image, from
  URL, copy, grow, get, list, ready, pin, remove), **Points** (get,
  list, ready, pin, remove), **Networks**, **Ports**, **Inside** (exec),
  **Fs** (read and write files in a machine) and **Cluster** (version,
  nodes, pool, totals, leadership, events). Every other service is one
  call away through the generated clients under `gen/`.
- Decodes refusals the way the cluster sends them: a `google.rpc.Status`
  whose details carry one typed failure message from the API's own
  protocol files (`virtax.machine.NoSuchMachine`,
  `virtax.cluster.NoSuchRange`, …). `virtax.FromError` unpacks it into a
  class — invalid, forbidden, missing, conflict, exhausted,
  unavailable — with the failure message itself attached. The classes
  carry the same exit codes (2–7) the cluster's own CLI uses.
- Waits the way the API reference prescribes. Calls return once the
  cluster has agreed, before the work is done; `Machines.Until` opens
  the `Cluster/Events` stream with the machine named and follow set,
  reads the machine at once and again whenever an event speaks of it,
  reads it every three seconds beside the events, and reopens a broken
  stream from just after the last event it carried. Disks and points
  wait on the API's own `Ready` calls, which the cluster holds open.

## The fork example

`examples/fork` proves the SDK against a live cluster by doing the
platform's signature move with nothing but the SDK:

1. make a network;
2. make a disk from `docker.io/library/busybox:1.37` and wait for it;
3. make a machine from the disk running `httpd`, and wait until it runs;
4. write a page into it with the Fs service;
5. show it answering, from inside and through a public port;
6. capture a point of it and wait until the point is ready;
7. copy the point's boot disk;
8. start a second machine from the point on the copy — a fork — with
   the point's net devices matched by name;
9. show both machines answering at once: the fork under its own name,
   serving the page the original served when the point was taken.

Run it against any cluster the SDK can dial:

```sh
VIRTAX_ADDR=192.168.1.157:7400 \
VIRTAX_API_KEY_FILE=/path/to/api-key \
go run ./examples/fork
```

It cleans up after itself; `-keep` leaves what it made in place, and
`-cleanup` removes a kept run's leftovers by name.

## Proof

The example was run live against a one-server Virtax 0.1.27 install
(cluster build `c4473dc9b62ba4b2`, rules 15) on 2026-12-30. The full
output is in [`examples/fork/proof.log`](examples/fork/proof.log):

- web-1 `mch_1db9e3dc766b0d08d78d`, public port `192.168.1.157:31621`
- point `pnt_fd2485115a22c35e22ea`, boot-disk copy
  `dsk_5a1ab543fb0ffb59b73b`
- the fork, web-2 `mch_c949ce52728aca9c9257`, public port
  `192.168.1.157:32721`
- the fork's hostname is `go-fork-web-2`; the page it serves is
  `hello from web-1` — the original's page, carried by the point
- both public ports were then checked from a second machine on the
  network and answered (a host cannot exercise its own public ports;
  traffic to its own address never reaches the ingress edge)

A terminal recording of the same run is in
[`examples/fork/demo.mp4`](examples/fork/demo.mp4) (about 7 seconds;
the cluster is quick), with the recording itself in
[`examples/fork/demo.cast`](examples/fork/demo.cast).

## Use it

```go
import virtax "github.com/1OF1Research/virtax-go"

client, err := virtax.Dial("192.168.1.157:7400", virtax.WithAPIKey(key))
if err != nil { /* ... */ }
defer client.Close()

network, _ := client.Networks.Create(ctx, virtax.Named("web"), "")
disk, _ := client.Disks.FromImage(ctx, "docker.io/library/busybox:1.37", virtax.Named("boot"))
disk, err = client.Disks.WaitReady(ctx, disk.GetId())

machine, _ := client.Machines.Create(ctx,
    virtax.OCIStart(disk.GetId(), 1, 512<<20, "httpd", "-f", "-p", "8080"),
    virtax.Named("web-1"),
    []*virtax.Device{virtax.NetDevice("eth0", network.GetId())})
machine, err = client.Machines.Until(ctx, machine.GetId(), virtax.PhaseRunning)

point, _ := client.Machines.Capture(ctx, machine.GetId(), virtax.Named("web-1-point"))
point, err = client.Points.WaitReady(ctx, point.GetId())
```

## Layout

- The root package is the hand-written layer: connection and key
  handling, the service wrappers, the waits, the failure decoding.
- `gen/` holds the generated stubs — one package per protocol package,
  for every Control API service, generated by `gen.sh` from the
  protocol files in `proto/`.
- `proto/` holds the venue's own protocol files, copied unchanged from
  the Virtax v0.1.27 release; `proto/PROVENANCE.md` names their source
  and license.
- `examples/fork` is the proof above.

Regenerating the stubs takes `protoc` and the two Go plugins
(`protoc-gen-go`, `protoc-gen-go-grpc`) on the path, then `sh gen.sh`.
One file is vendored but not generated: the guest-internal
`virtax/files/files.proto` names a service method and a message the
same in one scope, which protoc refuses; no Control API file imports
it, and `gen.sh` says so where it leaves it out.

## What was built during the hackathon

Everything in this repository except the vendored protocol files was
built during the Virtax Holiday Hackathon, on 2026-12-30: the Go SDK
(the hand-written layer and the generated-stub arrangement), the fork
example, the live proof run against a fresh one-server install, and the
demo recording. The protocol files under `proto/` are the venue's own,
from the Virtax v0.1.27 release, under Apache-2.0 (see
`proto/PROVENANCE.md`).

## Tests

```sh
go build ./...
go vet ./...
go test ./...
```

The tests pin the failure decoding: a refusal status carrying a typed
failure decodes to its class and exit code, and the code-to-class table
matches the cluster CLI's 2–7.

## License

Apache-2.0; see `LICENSE`. The vendored protocol files are © 2026 Azin
Tech Operating Company B.V., also Apache-2.0.

// Package virtax is a Go SDK for the Virtax Control API.
//
// Virtax already ships official SDKs for TypeScript, Rust and Python. This
// package is the Go one: the generated protocol stubs live under gen/, and
// this package is the hand-written layer over them — connection and API-key
// handling, typed failure decoding, the core machine, disk, point and network
// verbs, and waits that follow the cluster's own event stream the way the
// API reference prescribes.
//
// A cluster serves the API over gRPC on port 7400 of every control node
// (plain gRPC inside the cluster's own network), and as https on port 443
// from outside, where a name under virtax.dev or your own name is the
// address. Dial accepts both shapes:
//
//	client, err := virtax.Dial(ctx, "192.168.1.157:7400", virtax.WithAPIKey(key))
//	client, err := virtax.Dial(ctx, "https://my-cluster.example", virtax.WithAPIKey(key))
//
// Calls return once the cluster has agreed to a change, before the work is
// done. The waits in this package (Machines.Until, Disks.WaitReady,
// Points.WaitReady) are how a caller follows a change to its end.
package virtax

import (
	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// The message types a caller meets most often, aliased so the common path
// needs only this package. Everything else lives in the generated packages
// under gen/.
type (
	// Placed is a machine as the cluster places it: its shape, the command
	// it runs, its phase and the phase it is wanted in.
	Placed = clusterpb.Placed
	// Wanted is the answer to asking a machine for a phase.
	Wanted = clusterpb.Wanted
	// Machine, Disk, Point and Network are the cluster's own records.
	Machine   = machinepb.Machine
	Disk      = machinepb.Disk
	Point     = machinepb.Point
	Network   = machinepb.Network
	Described = machinepb.Described
	Start     = machinepb.Start
	Device    = machinepb.Device
	Phase     = machinepb.Phase
	// PublicPort is a public port the ingress answers for a machine.
	PublicPort = clusterpb.PublicPort
)

// Machine phases.
const (
	PhaseStopped    = machinepb.Phase_PHASE_STOPPED
	PhaseRunning    = machinepb.Phase_PHASE_RUNNING
	PhasePaused     = machinepb.Phase_PHASE_PAUSED
	PhaseHibernated = machinepb.Phase_PHASE_HIBERNATED
)

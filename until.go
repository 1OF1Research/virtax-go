package virtax

import (
	"context"
	"time"

	controlclusterpb "github.com/1OF1Research/virtax-go/gen/virtax/control/cluster"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Until follows a machine until it is in the wanted phase, the way the
// API reference prescribes: the cluster's event stream is opened with
// the machine named and follow set before the machine is read, the
// machine is read at once and again whenever an event speaks of it, and
// a read is also made every three seconds beside the events, in case one
// was missed. A stream that breaks is reopened from just after the last
// event it carried.
//
// The wait ends with the machine as it then is. It ends with a
// *CalledOff when what the machine was asked to do was called off, and
// with the context's error when the caller's context ends; giving up the
// wait never undoes what was asked of the machine.
func (s *Machines) Until(ctx context.Context, machine string, want machinepb.Phase) (*Placed, error) {
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	wake := make(chan struct{}, 1)
	notify := func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}

	go func() {
		var after uint64
		var haveAfter bool
		for streamCtx.Err() == nil {
			req := &controlclusterpb.EventsRequest{
				Follow:  ptr(true),
				Machine: ptr(machine),
			}
			if haveAfter {
				req.After = ptr(after)
			}
			stream, err := s.c.Cluster.raw.Events(streamCtx, req)
			if err != nil {
				if !sleepFor(streamCtx, 500*time.Millisecond) {
					return
				}
				continue
			}
			for {
				event, err := stream.Recv()
				if err != nil {
					break
				}
				after = event.GetAt()
				haveAfter = true
				notify()
			}
			if !sleepFor(streamCtx, 250*time.Millisecond) {
				return
			}
		}
	}()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		placed, err := s.Get(ctx, machine)
		if err != nil {
			return nil, err
		}
		if placed.GetPhase() == want {
			return placed, nil
		}
		if calledOff := placed.GetCalledOff(); calledOff != nil {
			return placed, &CalledOff{
				Machine: machine,
				Doing:   calledOff.GetDoing(),
				Why:     calledOff.GetWhy(),
			}
		}
		select {
		case <-ctx.Done():
			return placed, ctx.Err()
		case <-wake:
		case <-ticker.C:
		}
	}
}

// sleepFor waits for d, or for the context to end; it answers false when
// the context ended first.
func sleepFor(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

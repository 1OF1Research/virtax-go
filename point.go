package virtax

import (
	"context"

	controlpointpb "github.com/1OF1Research/virtax-go/gen/virtax/control/point"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Points is the Point service. A point is a machine whole — memory, state
// and disks — captured at a moment. Copying a point's disks before the
// point is ready is refused; WaitReady follows it, through the API's own
// Ready call.
type Points struct {
	c   *Client
	raw controlpointpb.PointClient
}

// Raw is the generated Point client.
func (s *Points) Raw() controlpointpb.PointClient { return s.raw }

// Get reads a point.
func (s *Points) Get(ctx context.Context, point string) (*Point, error) {
	read, err := s.raw.Get(ctx, &controlpointpb.GetRequest{Point: point})
	if err != nil {
		return nil, fail(err)
	}
	return read, nil
}

// List reads points, optionally only those of one machine.
func (s *Points) List(ctx context.Context, of string, matching *machinepb.Matching) ([]*Point, error) {
	req := &controlpointpb.ListRequest{Matching: matching}
	if of != "" {
		req.Of = ptr(of)
	}
	answer, err := s.raw.List(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetPoints(), nil
}

// Update changes a point's name, labels or tags.
func (s *Points) Update(ctx context.Context, point string, described *machinepb.Described) (*Point, error) {
	updated, err := s.raw.Update(ctx, &controlpointpb.UpdateRequest{Point: point, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return updated, nil
}

// WaitReady follows a point until it is ready, on the API's own Ready
// call. The caller's context bounds the wait. A point that can never
// become ready ends the wait with a *Failed.
func (s *Points) WaitReady(ctx context.Context, point string) (*Point, error) {
	ready, err := s.raw.Ready(ctx, &controlpointpb.ReadyRequest{Point: point})
	if err != nil {
		return nil, fail(err)
	}
	if why := ready.GetFailed(); why != "" {
		return ready, &Failed{What: "point", ID: ready.GetId(), Why: why}
	}
	return ready, nil
}

// Remove removes a point.
func (s *Points) Remove(ctx context.Context, point string) (*controlpointpb.RemoveAnswer, error) {
	answer, err := s.raw.Remove(ctx, &controlpointpb.RemoveRequest{Point: point})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Pin asks the cluster to keep a point on the given workers, or on every
// worker of its architecture when none is given.
func (s *Points) Pin(ctx context.Context, point string, on ...string) (*Point, error) {
	pinned, err := s.raw.Pin(ctx, &controlpointpb.PinRequest{Point: point, On: on})
	if err != nil {
		return nil, fail(err)
	}
	return pinned, nil
}

// Unpin stops keeping a point pinned.
func (s *Points) Unpin(ctx context.Context, point string) (*Point, error) {
	unpinned, err := s.raw.Unpin(ctx, &controlpointpb.UnpinRequest{Point: point})
	if err != nil {
		return nil, fail(err)
	}
	return unpinned, nil
}

// BootDisk answers the id of the point's boot disk: the disk of the
// point's device named "boot", or the first of its disks when none is
// named that.
func BootDisk(point *Point) string {
	for _, disk := range point.GetDisks() {
		if disk.GetName() == "boot" {
			return disk.GetDisk()
		}
	}
	if disks := point.GetDisks(); len(disks) > 0 {
		return disks[0].GetDisk()
	}
	return ""
}

package virtax

import (
	"context"

	controldiskpb "github.com/1OF1Research/virtax-go/gen/virtax/control/disk"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Disks is the Disk service. A disk made from an image or a URL is not
// ready when the call answers; WaitReady follows it, through the API's
// own Ready call, which the cluster holds open until the disk is ready
// or can never be.
type Disks struct {
	c   *Client
	raw controldiskpb.DiskClient
}

// Raw is the generated Disk client.
func (s *Disks) Raw() controldiskpb.DiskClient { return s.raw }

// Create makes an empty disk of the given size in bytes.
func (s *Disks) Create(ctx context.Context, size uint64, described *machinepb.Described) (*Disk, error) {
	disk, err := s.raw.Create(ctx, &controldiskpb.CreateRequest{Size: size, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return disk, nil
}

// FromImage makes a disk from an OCI image reference, such as
// "docker.io/library/busybox:1.37".
func (s *Disks) FromImage(ctx context.Context, image string, described *machinepb.Described) (*Disk, error) {
	disk, err := s.raw.FromImage(ctx, &controldiskpb.FromImageRequest{Image: image, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return disk, nil
}

// FromURL makes a disk from a raw disk image at a URL.
func (s *Disks) FromURL(ctx context.Context, url string, described *machinepb.Described) (*Disk, error) {
	disk, err := s.raw.FromUrl(ctx, &controldiskpb.FromUrlRequest{Url: url, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return disk, nil
}

// Copy copies a disk. The copy takes no time or room up front; it shares
// what it can with the disk it copies and grows apart as either changes.
func (s *Disks) Copy(ctx context.Context, disk string, described *machinepb.Described) (*Disk, error) {
	copied, err := s.raw.Copy(ctx, &controldiskpb.CopyRequest{Disk: disk, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return copied, nil
}

// Grow grows a disk to the given size in bytes.
func (s *Disks) Grow(ctx context.Context, disk string, size uint64) (*Disk, error) {
	grown, err := s.raw.Grow(ctx, &controldiskpb.GrowRequest{Disk: disk, Size: size})
	if err != nil {
		return nil, fail(err)
	}
	return grown, nil
}

// Get reads a disk.
func (s *Disks) Get(ctx context.Context, disk string) (*Disk, error) {
	read, err := s.raw.Get(ctx, &controldiskpb.GetRequest{Disk: disk})
	if err != nil {
		return nil, fail(err)
	}
	return read, nil
}

// List reads the disks a request matches; a nil request lists all.
func (s *Disks) List(ctx context.Context, req *controldiskpb.ListRequest) ([]*Disk, error) {
	if req == nil {
		req = &controldiskpb.ListRequest{}
	}
	answer, err := s.raw.List(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetDisks(), nil
}

// Update changes a disk's name, labels or tags.
func (s *Disks) Update(ctx context.Context, disk string, described *machinepb.Described) (*Disk, error) {
	updated, err := s.raw.Update(ctx, &controldiskpb.UpdateRequest{Disk: disk, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return updated, nil
}

// WaitReady follows a disk until it is ready, on the API's own Ready
// call. The caller's context bounds the wait. A disk that can never
// become ready ends the wait with a *Failed.
func (s *Disks) WaitReady(ctx context.Context, disk string) (*Disk, error) {
	ready, err := s.raw.Ready(ctx, &controldiskpb.ReadyRequest{Disk: disk})
	if err != nil {
		return nil, fail(err)
	}
	if why := ready.GetFailed(); why != "" {
		return ready, &Failed{What: "disk", ID: ready.GetId(), Why: why}
	}
	return ready, nil
}

// Remove removes a disk.
func (s *Disks) Remove(ctx context.Context, disk string) (*controldiskpb.RemoveAnswer, error) {
	answer, err := s.raw.Remove(ctx, &controldiskpb.RemoveRequest{Disk: disk})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Pin asks the cluster to keep a disk on the given workers, or on every
// worker of its architecture when none is given.
func (s *Disks) Pin(ctx context.Context, disk string, on ...string) (*Disk, error) {
	pinned, err := s.raw.Pin(ctx, &controldiskpb.PinRequest{Disk: disk, On: on})
	if err != nil {
		return nil, fail(err)
	}
	return pinned, nil
}

// Unpin stops keeping a disk pinned.
func (s *Disks) Unpin(ctx context.Context, disk string) (*Disk, error) {
	unpinned, err := s.raw.Unpin(ctx, &controldiskpb.UnpinRequest{Disk: disk})
	if err != nil {
		return nil, fail(err)
	}
	return unpinned, nil
}

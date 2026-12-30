package virtax

import (
	"context"

	controlnetworkpb "github.com/1OF1Research/virtax-go/gen/virtax/control/network"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Networks is the Network service: the cluster's own networks machines
// are attached to, each with its own range of addresses unless one is
// given at the making.
type Networks struct {
	c   *Client
	raw controlnetworkpb.NetworkClient
}

// Raw is the generated Network client.
func (s *Networks) Raw() controlnetworkpb.NetworkClient { return s.raw }

// Create makes a network. range is the IPv4 block its nets are addressed
// from; leave it empty for a range of the cluster's own.
func (s *Networks) Create(ctx context.Context, described *machinepb.Described, rangeBlock string) (*Network, error) {
	req := &controlnetworkpb.CreateRequest{Described: described}
	if rangeBlock != "" {
		req.Range = ptr(rangeBlock)
	}
	network, err := s.raw.Create(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return network, nil
}

// Get reads a network.
func (s *Networks) Get(ctx context.Context, network string) (*Network, error) {
	read, err := s.raw.Get(ctx, &controlnetworkpb.GetRequest{Network: network})
	if err != nil {
		return nil, fail(err)
	}
	return read, nil
}

// List reads the networks a filter matches; a nil filter lists all.
func (s *Networks) List(ctx context.Context, matching *machinepb.Matching) ([]*Network, error) {
	answer, err := s.raw.List(ctx, &controlnetworkpb.ListRequest{Matching: matching})
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetNetworks(), nil
}

// Update changes a network's name, labels or tags.
func (s *Networks) Update(ctx context.Context, network string, described *machinepb.Described) (*Network, error) {
	updated, err := s.raw.Update(ctx, &controlnetworkpb.UpdateRequest{Network: network, Described: described})
	if err != nil {
		return nil, fail(err)
	}
	return updated, nil
}

// Remove removes a network.
func (s *Networks) Remove(ctx context.Context, network string) (*controlnetworkpb.RemoveAnswer, error) {
	answer, err := s.raw.Remove(ctx, &controlnetworkpb.RemoveRequest{Network: network})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

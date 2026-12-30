package virtax

import (
	"context"

	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
	controlportpb "github.com/1OF1Research/virtax-go/gen/virtax/control/port"
	machinepb "github.com/1OF1Research/virtax-go/gen/virtax/machine"
)

// Ports is the Port service: public ports on the cluster's ingress,
// pointed at a machine's net and port. A public port is how a machine is
// reached from outside its network.
type Ports struct {
	c   *Client
	raw controlportpb.PortClient
}

// Raw is the generated Port client.
func (s *Ports) Raw() controlportpb.PortClient { return s.raw }

// Allocate takes a public port in the named range and points it at the
// target. The answer carries the address and port it was given.
func (s *Ports) Allocate(ctx context.Context, req *controlportpb.AllocateRequest) (*PublicPort, error) {
	port, err := s.raw.Allocate(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return port, nil
}

// AllocateTCP takes a public TCP port in the named range, pointed at
// machine's net device and port.
func (s *Ports) AllocateTCP(ctx context.Context, rangeName, machine, net string, port uint32, described *machinepb.Described) (*PublicPort, error) {
	return s.Allocate(ctx, &controlportpb.AllocateRequest{
		Range:     rangeName,
		Protocol:  clusterpb.Protocol_PROTOCOL_TCP,
		To:        &clusterpb.Target{Machine: machine, Net: net, Port: port},
		Described: described,
	})
}

// Get reads a public port.
func (s *Ports) Get(ctx context.Context, port string) (*PublicPort, error) {
	read, err := s.raw.Get(ctx, &controlportpb.GetRequest{Port: port})
	if err != nil {
		return nil, fail(err)
	}
	return read, nil
}

// List reads the public ports a request matches; a nil request lists
// all.
func (s *Ports) List(ctx context.Context, req *controlportpb.ListRequest) ([]*PublicPort, error) {
	if req == nil {
		req = &controlportpb.ListRequest{}
	}
	answer, err := s.raw.List(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetPorts(), nil
}

// Point points a public port at a new target.
func (s *Ports) Point(ctx context.Context, port string, to *clusterpb.Target) (*PublicPort, error) {
	pointed, err := s.raw.Point(ctx, &controlportpb.PointRequest{Port: port, To: to})
	if err != nil {
		return nil, fail(err)
	}
	return pointed, nil
}

// Allow sets the address blocks a public port answers from.
func (s *Ports) Allow(ctx context.Context, port string, blocks []string) (*PublicPort, error) {
	allowed, err := s.raw.Allow(ctx, &controlportpb.AllowRequest{
		Port: port,
		From: &machinepb.AddressBlocks{Blocks: blocks},
	})
	if err != nil {
		return nil, fail(err)
	}
	return allowed, nil
}

// Release gives a public port back.
func (s *Ports) Release(ctx context.Context, port string) (*controlportpb.ReleaseAnswer, error) {
	answer, err := s.raw.Release(ctx, &controlportpb.ReleaseRequest{Port: port})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

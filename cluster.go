package virtax

import (
	"context"

	"google.golang.org/grpc"

	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
	controlclusterpb "github.com/1OF1Research/virtax-go/gen/virtax/control/cluster"
)

// Cluster is the Cluster service: the cluster's own state — its nodes,
// its version, its pool, its leadership and its event stream. The waits
// in this package follow the event stream; Events opens it directly.
type Cluster struct {
	c   *Client
	raw controlclusterpb.ClusterClient
}

// Raw is the generated Cluster client, for the membership calls this
// package does not wrap (Join, Drain, Exclude, Include, Leave, Undrain).
func (s *Cluster) Raw() controlclusterpb.ClusterClient { return s.raw }

// Version reads the cluster's build and the rules it applies.
func (s *Cluster) Version(ctx context.Context) (*controlclusterpb.VersionAnswer, error) {
	answer, err := s.raw.Version(ctx, &controlclusterpb.VersionRequest{})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Nodes reads the cluster's control nodes and members, and the leader's
// name when one is elected.
func (s *Cluster) Nodes(ctx context.Context) (*controlclusterpb.NodesAnswer, error) {
	answer, err := s.raw.Nodes(ctx, &controlclusterpb.NodesRequest{})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Pool reads the cluster pool: its volumes and the reserve it keeps.
func (s *Cluster) Pool(ctx context.Context) (*controlclusterpb.PoolAnswer, error) {
	answer, err := s.raw.Pool(ctx, &controlclusterpb.PoolRequest{})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Totals reads the cluster's totals: workers, machines, processors,
// memory and pool, used and whole.
func (s *Cluster) Totals(ctx context.Context) (*controlclusterpb.Totals, error) {
	answer, err := s.raw.Totals(ctx, &controlclusterpb.TotalsRequest{})
	if err != nil {
		return nil, fail(err)
	}
	return answer, nil
}

// Events opens the cluster's event stream. With Follow set the stream
// stays open and speaks as things happen; After resumes from just after
// the event of that position, so a broken stream is reopened where it
// left off. Machine and Node narrow the stream to one machine or node.
func (s *Cluster) Events(ctx context.Context, req *controlclusterpb.EventsRequest) (grpc.ServerStreamingClient[controlclusterpb.Event], error) {
	if req == nil {
		req = &controlclusterpb.EventsRequest{}
	}
	stream, err := s.raw.Events(ctx, req)
	if err != nil {
		return nil, fail(err)
	}
	return stream, nil
}

var _ = clusterpb.Control{}

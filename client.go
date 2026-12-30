package virtax

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	clusterpb "github.com/1OF1Research/virtax-go/gen/virtax/cluster"
	controlclusterpb "github.com/1OF1Research/virtax-go/gen/virtax/control/cluster"
	controldiskpb "github.com/1OF1Research/virtax-go/gen/virtax/control/disk"
	controlfspb "github.com/1OF1Research/virtax-go/gen/virtax/control/fs"
	controlinsidepb "github.com/1OF1Research/virtax-go/gen/virtax/control/inside"
	controlmachinepb "github.com/1OF1Research/virtax-go/gen/virtax/control/machine"
	controlnetworkpb "github.com/1OF1Research/virtax-go/gen/virtax/control/network"
	controlpointpb "github.com/1OF1Research/virtax-go/gen/virtax/control/point"
	controlportpb "github.com/1OF1Research/virtax-go/gen/virtax/control/port"
)

// Client is a connection to one Virtax cluster, with the Control API's
// services grouped the way the API groups them.
type Client struct {
	conn   *grpc.ClientConn
	target string

	Machines *Machines
	Disks    *Disks
	Points   *Points
	Networks *Networks
	Ports    *Ports
	Inside   *Inside
	Fs       *Fs
	Cluster  *Cluster
}

// Option changes how Dial connects.
type Option func(*dialConfig)

type dialConfig struct {
	apiKey    string
	tlsConfig *tls.Config
	dialOpts  []grpc.DialOption
}

// WithAPIKey sends the cluster's API key as "authorization: Bearer <key>"
// on every call. Calls that name a thing that is not there are answered as
// if it were not there to anyone, so a wrong key reads as missing things,
// not as a refused key.
func WithAPIKey(key string) Option {
	return func(c *dialConfig) { c.apiKey = key }
}

// WithTLSConfig uses this TLS configuration for the connection. It implies
// an https (TLS) connection even when the target has no scheme.
func WithTLSConfig(cfg *tls.Config) Option {
	return func(c *dialConfig) { c.tlsConfig = cfg }
}

// WithDialOptions adds grpc dial options of the caller's own, after the
// ones this package sets.
func WithDialOptions(opts ...grpc.DialOption) Option {
	return func(c *dialConfig) { c.dialOpts = append(c.dialOpts, opts...) }
}

type bearerKey string

func (b bearerKey) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	if b == "" {
		return nil, nil
	}
	return map[string]string{"authorization": "Bearer " + string(b)}, nil
}

func (b bearerKey) RequireTransportSecurity() bool { return false }

// Dial connects to a cluster. The target is either a host or host:port on
// the cluster's own network (plain gRPC, port 7400 unless given) or an
// https URL for a cluster reached from outside (TLS, port 443 unless
// given).
func Dial(target string, opts ...Option) (*Client, error) {
	cfg := &dialConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	host := target
	useTLS := cfg.tlsConfig != nil
	if strings.Contains(target, "://") {
		u, err := url.Parse(target)
		if err != nil {
			return nil, fmt.Errorf("virtax: reading address %q: %w", target, err)
		}
		switch u.Scheme {
		case "https":
			useTLS = true
			host = u.Host
			if _, _, err := net.SplitHostPort(host); err != nil {
				host = net.JoinHostPort(host, "443")
			}
		case "http":
			host = u.Host
			if _, _, err := net.SplitHostPort(host); err != nil {
				host = net.JoinHostPort(host, "7400")
			}
		default:
			return nil, fmt.Errorf("virtax: address scheme %q is not one the API is served on (use https, or a plain host for the cluster network)", u.Scheme)
		}
	} else if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(host, "7400")
	}

	dialOpts := []grpc.DialOption{}
	if cfg.apiKey != "" {
		dialOpts = append(dialOpts, grpc.WithPerRPCCredentials(bearerKey(cfg.apiKey)))
	}
	if useTLS {
		tlsCfg := cfg.tlsConfig
		if tlsCfg == nil {
			tlsCfg = &tls.Config{MinVersion: tls.VersionTLS12}
		}
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	dialOpts = append(dialOpts, cfg.dialOpts...)

	conn, err := grpc.NewClient(host, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("virtax: connecting to %s: %w", host, err)
	}
	return Wrap(conn), nil
}

// Wrap builds a Client over a connection the caller dialed. The connection
// must already carry whatever credentials the cluster asks for (see
// WithAPIKey for the usual route).
func Wrap(conn *grpc.ClientConn) *Client {
	c := &Client{conn: conn, target: conn.Target()}
	c.Machines = &Machines{c: c, raw: controlmachinepb.NewMachineClient(conn)}
	c.Disks = &Disks{c: c, raw: controldiskpb.NewDiskClient(conn)}
	c.Points = &Points{c: c, raw: controlpointpb.NewPointClient(conn)}
	c.Networks = &Networks{c: c, raw: controlnetworkpb.NewNetworkClient(conn)}
	c.Ports = &Ports{c: c, raw: controlportpb.NewPortClient(conn)}
	c.Inside = &Inside{c: c, raw: controlinsidepb.NewInsideClient(conn)}
	c.Fs = &Fs{c: c, raw: controlfspb.NewFsClient(conn)}
	c.Cluster = &Cluster{c: c, raw: controlclusterpb.NewClusterClient(conn)}
	return c
}

// Conn is the underlying connection, for generated clients this package
// does not wrap (the gen/ packages carry a client for every service).
func (c *Client) Conn() *grpc.ClientConn { return c.conn }

// Target is the address the client is connected to.
func (c *Client) Target() string { return c.target }

// Close closes the connection.
func (c *Client) Close() error { return c.conn.Close() }

// Leader asks the connected node who leads the cluster now. Leadership
// needs no key. The answer's At is the leader's own API address.
func (c *Client) Leader(ctx context.Context) (*clusterpb.Control, error) {
	stream, err := c.Cluster.raw.Leadership(ctx, &controlclusterpb.LeadershipRequest{})
	if err != nil {
		return nil, fail(err)
	}
	answer, err := stream.Recv()
	if err != nil {
		return nil, fail(err)
	}
	return answer.GetLeader(), nil
}

// DialLeader connects to the cluster's current leader: it asks the seed
// address for the leader, then connects to the leader's address with the
// same options. Any control node takes any call (a node that is not the
// leader passes changes on), so this is a convenience, not a need.
func DialLeader(ctx context.Context, seed string, opts ...Option) (*Client, error) {
	seedClient, err := Dial(seed, opts...)
	if err != nil {
		return nil, err
	}
	leader, err := seedClient.Leader(ctx)
	seedClient.Close()
	if err != nil {
		return nil, err
	}
	at := leader.GetAt()
	if at == "" {
		return nil, fmt.Errorf("virtax: the cluster's leader named no address")
	}
	return Dial(at, opts...)
}

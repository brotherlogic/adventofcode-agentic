package solverclient

import (
	"context"
	"errors"
	"strings"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type clientOptions struct {
	maxMsgSize int
	dialOpts   []grpc.DialOption
}

// Option configures NewGRPCClient.
type Option func(*clientOptions)

// WithMaxMsgSize sets the maximum send and receive gRPC message size in bytes.
// Values <= 0 fall back to DefaultMaxMsgSize (16 MiB).
func WithMaxMsgSize(bytes int) Option {
	return func(o *clientOptions) {
		o.maxMsgSize = bytes
	}
}

// WithDialOptions appends extra grpc.DialOption values (e.g., bufconn dialers in tests).
func WithDialOptions(opts ...grpc.DialOption) Option {
	return func(o *clientOptions) {
		o.dialOpts = append(o.dialOpts, opts...)
	}
}

// GRPCClient is a real gRPC SolverClient targeting a static solver address.
type GRPCClient struct {
	conn   *grpc.ClientConn
	client pb.SolverServiceClient
}

// NewGRPCClient dials addr using insecure transport credentials and configured message limits.
func NewGRPCClient(addr string, opts ...Option) (*GRPCClient, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, errors.New("solverclient: solver address must not be empty")
	}

	cfg := clientOptions{
		maxMsgSize: DefaultMaxMsgSize,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.maxMsgSize <= 0 {
		cfg.maxMsgSize = DefaultMaxMsgSize
	}

	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(cfg.maxMsgSize),
			grpc.MaxCallSendMsgSize(cfg.maxMsgSize),
		),
	}
	dialOpts = append(dialOpts, cfg.dialOpts...)

	conn, err := grpc.NewClient(addr, dialOpts...)
	if err != nil {
		return nil, err
	}
	return &GRPCClient{
		conn:   conn,
		client: pb.NewSolverServiceClient(conn),
	}, nil
}

// Solve invokes SolverService.Solve.
func (g *GRPCClient) Solve(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	return g.client.Solve(ctx, req)
}

// GetCapabilities invokes SolverService.GetCapabilities.
func (g *GRPCClient) GetCapabilities(ctx context.Context, req *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error) {
	return g.client.GetCapabilities(ctx, req)
}

// Close closes the underlying gRPC connection. Calling Close on a nil receiver is a no-op.
func (g *GRPCClient) Close() error {
	if g == nil || g.conn == nil {
		return nil
	}
	return g.conn.Close()
}

package solverclient

import (
	"context"
	"net"
	"testing"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type testSolverServer struct {
	pb.UnimplementedSolverServiceServer
}

func (s *testSolverServer) Solve(_ context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
	return &pb.SolveResponse{
		Answer:       "123",
		DurationMs:   2,
		BuildVersion: "test-ver",
	}, nil
}

func (s *testSolverServer) GetCapabilities(_ context.Context, _ *pb.GetCapabilitiesRequest) (*pb.GetCapabilitiesResponse, error) {
	return &pb.GetCapabilitiesResponse{
		BuildVersion: "test-ver",
		Capabilities: []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}},
	}, nil
}

func TestNewGRPCClientValidation(t *testing.T) {
	t.Parallel()
	if _, err := NewGRPCClient("   "); err == nil {
		t.Fatal("NewGRPCClient(\"\") expected error, got nil")
	}

	var nilClient *GRPCClient
	if err := nilClient.Close(); err != nil {
		t.Fatalf("nil Close() error = %v, want nil", err)
	}
}

func TestGRPCClientBufconnAndMaxMsgSize(t *testing.T) {
	t.Parallel()
	if DefaultMaxMsgSize != 16<<20 {
		t.Fatalf("DefaultMaxMsgSize = %d, want %d", DefaultMaxMsgSize, 16<<20)
	}

	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	pb.RegisterSolverServiceServer(srv, &testSolverServer{})
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	dialerOpt := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return lis.DialContext(ctx)
	})

	client, err := NewGRPCClient("passthrough:///bufnet", WithDialOptions(dialerOpt))
	if err != nil {
		t.Fatalf("NewGRPCClient failed: %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})

	ctx := context.Background()
	resp, err := client.Solve(ctx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   []byte("smoke"),
	})
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if resp.GetAnswer() != "123" || resp.GetBuildVersion() != "test-ver" {
		t.Fatalf("unexpected SolveResponse: %+v", resp)
	}

	caps, err := client.GetCapabilities(ctx, &pb.GetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("GetCapabilities failed: %v", err)
	}
	if caps.GetBuildVersion() != "test-ver" || len(caps.GetCapabilities()) != 1 {
		t.Fatalf("unexpected GetCapabilitiesResponse: %+v", caps)
	}

	// Verify WithMaxMsgSize enforces ResourceExhausted on oversized send payloads.
	smallClient, err := NewGRPCClient("passthrough:///bufnet", WithMaxMsgSize(64), WithDialOptions(dialerOpt))
	if err != nil {
		t.Fatalf("NewGRPCClient smallClient failed: %v", err)
	}
	defer func() { _ = smallClient.Close() }()

	_, err = smallClient.Solve(ctx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   make([]byte, 512),
	})
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("oversized Solve code = %v, want ResourceExhausted", status.Code(err))
	}
}

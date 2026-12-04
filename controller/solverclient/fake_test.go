package solverclient

import (
	"context"
	"sync"
	"testing"
	"time"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFakeClientCannedAnswersAndErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := NewFakeClient()
	var client SolverClient = f

	// Unconfigured puzzle defaults to codes.Unimplemented.
	_, err := client.Solve(ctx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		Data:   []byte("()"),
	})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("unconfigured Solve code = %v, want Unimplemented", status.Code(err))
	}

	// Configure canned answer for Day 0 Part 1.
	f.SetSolveResponse(0, 0, 1, &pb.SolveResponse{
		Answer:       "123",
		DurationMs:   5,
		BuildVersion: "v0.1.0",
	})
	resp, err := client.Solve(ctx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   []byte("ignored"),
	})
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if resp.GetAnswer() != "123" || resp.GetBuildVersion() != "v0.1.0" {
		t.Fatalf("unexpected SolveResponse: %+v", resp)
	}

	// Configure typed gRPC error.
	f.SetSolveError(status.Error(codes.Internal, "panic recovered"))
	_, err = client.Solve(ctx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("Solve error code = %v, want Internal", status.Code(err))
	}
	f.SetSolveError(nil)

	// Capabilities.
	f.SetCapabilities("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	caps, err := client.GetCapabilities(ctx, &pb.GetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("GetCapabilities failed: %v", err)
	}
	if caps.GetBuildVersion() != "v0.1.0" || len(caps.GetCapabilities()) != 1 {
		t.Fatalf("unexpected GetCapabilitiesResponse: %+v", caps)
	}

	if got := len(f.SolveCalls()); got != 3 {
		t.Fatalf("SolveCalls len = %d, want 3", got)
	}
	if got := f.GetCapabilitiesCalls(); got != 1 {
		t.Fatalf("GetCapabilitiesCalls = %d, want 1", got)
	}
}

func TestFakeClientBlockUntilCancel(t *testing.T) {
	t.Parallel()
	f := NewFakeClient()
	f.SetBlockUntilCancel(true)

	// Timeout -> DeadlineExceeded.
	ctxTimeout, cancelTimeout := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelTimeout()
	_, err := f.Solve(ctxTimeout, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("timeout Solve code = %v, want DeadlineExceeded", status.Code(err))
	}

	// Explicit cancel -> Canceled.
	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = f.GetCapabilities(ctxCancel, &pb.GetCapabilitiesRequest{})
	if status.Code(err) != codes.Canceled {
		t.Fatalf("canceled GetCapabilities code = %v, want Canceled", status.Code(err))
	}
}

func TestFakeClientConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := NewFakeClient()
	f.SetSolveResponse(0, 0, 1, &pb.SolveResponse{Answer: "123"})
	f.SetCapabilities("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})

	var wg sync.WaitGroup
	for g := 0; g < 12; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				_, _ = f.Solve(ctx, &pb.SolveRequest{Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}})
				_, _ = f.GetCapabilities(ctx, &pb.GetCapabilitiesRequest{})
				_ = f.SolveCalls()
				_ = f.GetCapabilitiesCalls()
			}
		}()
	}
	wg.Wait()
}

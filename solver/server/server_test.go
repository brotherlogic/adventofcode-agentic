package server_test

import (
	"bytes"
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	_ "github.com/brotherlogic/adventofcode-agentic/solver/puzzles"
	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
	"github.com/brotherlogic/adventofcode-agentic/solver/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestGetCapabilities(t *testing.T) {
	reg := registry.New()
	reg.Register(2025, 2, 1, func(context.Context, string) (string, error) { return "a", nil })
	reg.Register(0, 0, 1, func(context.Context, string) (string, error) { return "123", nil })
	reg.Register(2024, 1, 2, func(context.Context, string) (string, error) { return "b", nil })

	srv := server.New(reg, time.Second)

	origVersion := version.BuildVersion
	t.Cleanup(func() {
		version.BuildVersion = origVersion
	})

	for _, tc := range []struct {
		name        string
		buildVer    string
		wantVersion string
	}{
		{name: "empty falls back to dev", buildVer: "", wantVersion: "dev"},
		{name: "whitespace falls back to dev", buildVer: "   \t", wantVersion: "dev"},
		{name: "injected version", buildVer: "v1.2.3", wantVersion: "v1.2.3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version.BuildVersion = tc.buildVer
			resp, err := srv.GetCapabilities(context.Background(), &pb.GetCapabilitiesRequest{})
			if err != nil {
				t.Fatalf("GetCapabilities failed: %v", err)
			}
			if resp.GetBuildVersion() != tc.wantVersion {
				t.Fatalf("BuildVersion = %q, want %q", resp.GetBuildVersion(), tc.wantVersion)
			}
			want := []*pb.PuzzleKey{
				{Year: 0, Day: 0, Part: 1},
				{Year: 2024, Day: 1, Part: 2},
				{Year: 2025, Day: 2, Part: 1},
			}
			got := resp.GetCapabilities()
			if len(got) != len(want) {
				t.Fatalf("Capabilities len = %d, want %d", len(got), len(want))
			}
			for i := range want {
				if got[i].GetYear() != want[i].GetYear() ||
					got[i].GetDay() != want[i].GetDay() ||
					got[i].GetPart() != want[i].GetPart() {
					t.Fatalf("Capabilities[%d] = (%d,%d,%d), want (%d,%d,%d)",
						i, got[i].GetYear(), got[i].GetDay(), got[i].GetPart(),
						want[i].GetYear(), want[i].GetDay(), want[i].GetPart())
				}
			}
		})
	}
}

func TestSolveHappyPathDay0(t *testing.T) {
	t.Parallel()
	srv := server.New(registry.Default(), time.Second)

	resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   []byte("smoke input"),
	})
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if resp.GetAnswer() != "123" {
		t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "123")
	}
	if resp.GetDurationMs() < 0 {
		t.Fatalf("DurationMs = %d, want >= 0", resp.GetDurationMs())
	}
	if resp.GetDurationUs() < 1 {
		t.Fatalf("DurationUs = %d, want >= 1", resp.GetDurationUs())
	}
	if resp.GetBuildVersion() == "" {
		t.Fatal("BuildVersion should not be empty")
	}
}

func TestSolveUnregisteredPuzzle(t *testing.T) {
	t.Parallel()
	srv := server.New(registry.New(), time.Second)

	_, err := srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
	})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("code = %v, want Unimplemented (err=%v)", status.Code(err), err)
	}
}

func TestSolveInvalidCoordinates(t *testing.T) {
	t.Parallel()
	srv := server.New(registry.Default(), time.Second)

	cases := []struct {
		name string
		key  *pb.PuzzleKey
	}{
		{name: "nil key", key: nil},
		{name: "negative year", key: &pb.PuzzleKey{Year: -1, Day: 1, Part: 1}},
		{name: "day zero nonzero year", key: &pb.PuzzleKey{Year: 2025, Day: 0, Part: 1}},
		{name: "day 26", key: &pb.PuzzleKey{Year: 2025, Day: 26, Part: 1}},
		{name: "part 0", key: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 0}},
		{name: "part 3", key: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 3}},
		{name: "day 0 part 2", key: &pb.PuzzleKey{Year: 0, Day: 0, Part: 2}},
		{name: "year 0 day 1", key: &pb.PuzzleKey{Year: 0, Day: 1, Part: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := srv.Solve(context.Background(), &pb.SolveRequest{
				Puzzle: tc.key,
			})
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("code = %v, want InvalidArgument (err=%v)", status.Code(err), err)
			}
		})
	}
}

func TestSolveBinaryNonUTF8Payload(t *testing.T) {
	t.Parallel()
	payload := []byte{0xff, 0xfe, 0x00, 0x80, '\n', 0xc3, 0x28}

	// Verify Day 0 Part 1 handles binary/non-UTF-8 bytes cleanly.
	day0Srv := server.New(registry.Default(), time.Second)
	resp, err := day0Srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   payload,
	})
	if err != nil {
		t.Fatalf("Day 0 Solve failed on binary input: %v", err)
	}
	if resp.GetAnswer() != "123" {
		t.Fatalf("Day 0 Answer = %q, want %q", resp.GetAnswer(), "123")
	}

	// Verify custom solver receives the exact raw bytes via string(req.GetData()).
	reg := registry.New()
	var got []byte
	reg.Register(2025, 1, 1, func(_ context.Context, input string) (string, error) {
		got = []byte(input)
		return "ok", nil
	})
	srv := server.New(reg, time.Second)
	resp, err = srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
		Data:   payload,
	})
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if resp.GetAnswer() != "ok" {
		t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "ok")
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("received bytes = %x, want %x", got, payload)
	}
}

func TestSolveOversizedMessage(t *testing.T) {
	t.Parallel()

	lis := bufconn.Listen(1024 * 1024)
	grpcSrv := grpc.NewServer(
		grpc.MaxRecvMsgSize(1024),
		grpc.MaxSendMsgSize(1024),
	)
	pb.RegisterSolverServiceServer(grpcSrv, server.New(registry.Default(), time.Second))
	go func() {
		_ = grpcSrv.Serve(lis)
	}()
	t.Cleanup(grpcSrv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient failed: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})

	client := pb.NewSolverServiceClient(conn)
	_, err = client.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		Data:   make([]byte, 4096),
	})
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("code = %v, want ResourceExhausted (err=%v)", status.Code(err), err)
	}
}

func TestSolveHungPuzzleTimeoutAndConcurrency(t *testing.T) {
	t.Parallel()

	reg := registry.New()
	unblock := make(chan struct{})
	t.Cleanup(func() {
		close(unblock)
	})

	hungStarted := make(chan struct{}, 1)
	reg.Register(2025, 1, 1, func(_ context.Context, _ string) (string, error) {
		select {
		case hungStarted <- struct{}{}:
		default:
		}
		<-unblock
		return "never", nil
	})
	reg.Register(2025, 1, 2, func(_ context.Context, _ string) (string, error) {
		return "fast", nil
	})

	srv := server.New(reg, 50*time.Millisecond)

	var wg sync.WaitGroup
	wg.Add(1)
	var hungErr error
	go func() {
		defer wg.Done()
		_, hungErr = srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
		})
	}()

	<-hungStarted
	// Concurrent fast RPC must complete immediately while hung RPC is blocked.
	fastResp, fastErr := srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 2},
	})
	if fastErr != nil {
		t.Fatalf("concurrent fast Solve failed: %v", fastErr)
	}
	if fastResp.GetAnswer() != "fast" {
		t.Fatalf("fast Answer = %q, want %q", fastResp.GetAnswer(), "fast")
	}

	wg.Wait()
	if status.Code(hungErr) != codes.DeadlineExceeded {
		t.Fatalf("hung code = %v, want DeadlineExceeded (err=%v)", status.Code(hungErr), hungErr)
	}

	// Verify shorter caller context deadline overrides longer server defaultTimeout.
	longSrv := server.New(reg, 5*time.Second)
	shortCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := longSrv.Solve(shortCtx, &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
	})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("caller deadline code = %v, want DeadlineExceeded (err=%v)", status.Code(err), err)
	}
}

func TestSolvePanicRecovery(t *testing.T) {
	t.Parallel()

	reg := registry.New()
	reg.Register(2025, 2, 1, func(context.Context, string) (string, error) {
		panic("boom")
	})
	reg.Register(0, 0, 1, func(context.Context, string) (string, error) {
		return "123", nil
	})

	srv := server.New(reg, time.Second)

	_, err := srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 2025, Day: 2, Part: 1},
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("panicking Solve code = %v, want Internal (err=%v)", status.Code(err), err)
	}

	resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
		Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
	})
	if err != nil {
		t.Fatalf("subsequent Solve failed: %v", err)
	}
	if resp.GetAnswer() != "123" {
		t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "123")
	}
}

func TestSolveConcurrency(t *testing.T) {
	t.Parallel()

	reg := registry.New()
	reg.Register(0, 0, 1, func(context.Context, string) (string, error) { return "123", nil })
	reg.Register(2025, 3, 1, func(context.Context, string) (string, error) { panic("concurrent boom") })

	srv := server.New(reg, time.Second)

	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers*4)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if _, err := srv.GetCapabilities(context.Background(), &pb.GetCapabilitiesRequest{}); err != nil {
				errs <- err
			}
			resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
				Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
			})
			if err != nil || resp.GetAnswer() != "123" {
				errs <- err
			}
			if _, err := srv.Solve(context.Background(), &pb.SolveRequest{
				Puzzle: &pb.PuzzleKey{Year: 2025, Day: 1, Part: 1},
			}); status.Code(err) != codes.Unimplemented {
				errs <- err
			}
			if _, err := srv.Solve(context.Background(), &pb.SolveRequest{
				Puzzle: &pb.PuzzleKey{Year: 2025, Day: 3, Part: 1},
			}); status.Code(err) != codes.Internal {
				errs <- err
			}
		}()
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent RPC returned unexpected error: %v", err)
		}
	}
}

func TestSolveCancellationAndPreExpiredContext(t *testing.T) {
	t.Parallel()

	t.Run("pre-canceled context returns Canceled without invoking solver", func(t *testing.T) {
		t.Parallel()
		var called atomic.Bool
		reg := registry.New()
		reg.Register(2025, 4, 1, func(context.Context, string) (string, error) {
			called.Store(true)
			return "should-not-run", nil
		})
		srv := server.New(reg, time.Second)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := srv.Solve(ctx, &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 4, Part: 1},
		})
		if status.Code(err) != codes.Canceled {
			t.Fatalf("code = %v, want Canceled (err=%v)", status.Code(err), err)
		}
		if called.Load() {
			t.Fatal("solver should not be invoked when caller context is already canceled")
		}
	})

	t.Run("pre-expired context returns DeadlineExceeded without invoking solver", func(t *testing.T) {
		t.Parallel()
		var called atomic.Bool
		reg := registry.New()
		reg.Register(2025, 4, 2, func(context.Context, string) (string, error) {
			called.Store(true)
			return "should-not-run", nil
		})
		srv := server.New(reg, time.Second)

		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()

		_, err := srv.Solve(ctx, &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 4, Part: 2},
		})
		if status.Code(err) != codes.DeadlineExceeded {
			t.Fatalf("code = %v, want DeadlineExceeded (err=%v)", status.Code(err), err)
		}
		if called.Load() {
			t.Fatal("solver should not be invoked when caller context is already expired")
		}
	})

	t.Run("mid-flight caller cancellation on blocking solver", func(t *testing.T) {
		t.Parallel()
		unblock := make(chan struct{})
		t.Cleanup(func() {
			close(unblock)
		})
		started := make(chan struct{}, 1)

		reg := registry.New()
		reg.Register(2025, 5, 1, func(_ context.Context, _ string) (string, error) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-unblock
			return "never", nil
		})
		reg.Register(0, 0, 1, func(context.Context, string) (string, error) {
			return "123", nil
		})
		srv := server.New(reg, 5*time.Second)

		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			_, err := srv.Solve(ctx, &pb.SolveRequest{
				Puzzle: &pb.PuzzleKey{Year: 2025, Day: 5, Part: 1},
			})
			errCh <- err
		}()

		<-started
		cancel()

		select {
		case err := <-errCh:
			if status.Code(err) != codes.Canceled {
				t.Fatalf("code = %v, want Canceled (err=%v)", status.Code(err), err)
			}
		case <-time.After(time.Second):
			t.Fatal("Solve did not return promptly after caller cancellation")
		}

		// Subsequent valid Solve must succeed cleanly.
		resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		})
		if err != nil {
			t.Fatalf("subsequent Solve failed: %v", err)
		}
		if resp.GetAnswer() != "123" {
			t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "123")
		}
	})

	t.Run("context-aware solver returning ctx.Err on cancellation", func(t *testing.T) {
		t.Parallel()
		started := make(chan struct{}, 1)
		reg := registry.New()
		reg.Register(2025, 5, 2, func(ctx context.Context, _ string) (string, error) {
			select {
			case started <- struct{}{}:
			default:
			}
			<-ctx.Done()
			return "", ctx.Err()
		})
		srv := server.New(reg, 5*time.Second)

		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			_, err := srv.Solve(ctx, &pb.SolveRequest{
				Puzzle: &pb.PuzzleKey{Year: 2025, Day: 5, Part: 2},
			})
			errCh <- err
		}()

		<-started
		cancel()

		if err := <-errCh; status.Code(err) != codes.Canceled {
			t.Fatalf("code = %v, want Canceled (err=%v)", status.Code(err), err)
		}
	})
}

func TestSolveContextAwareTimeoutAndErrorMapping(t *testing.T) {
	t.Parallel()

	t.Run("context-aware solver returning ctx.Err on timeout", func(t *testing.T) {
		t.Parallel()
		reg := registry.New()
		reg.Register(2025, 6, 1, func(ctx context.Context, _ string) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		})
		reg.Register(0, 0, 1, func(context.Context, string) (string, error) {
			return "123", nil
		})
		srv := server.New(reg, 30*time.Millisecond)

		_, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 6, Part: 1},
		})
		if status.Code(err) != codes.DeadlineExceeded {
			t.Fatalf("code = %v, want DeadlineExceeded (err=%v)", status.Code(err), err)
		}

		// Subsequent valid Solve must succeed cleanly.
		resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1},
		})
		if err != nil {
			t.Fatalf("subsequent Solve failed: %v", err)
		}
		if resp.GetAnswer() != "123" {
			t.Fatalf("Answer = %q, want %q", resp.GetAnswer(), "123")
		}
	})

	t.Run("plain solver error maps to Internal", func(t *testing.T) {
		t.Parallel()
		reg := registry.New()
		reg.Register(2025, 6, 2, func(context.Context, string) (string, error) {
			return "", errors.New("boom")
		})
		srv := server.New(reg, time.Second)

		_, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 6, Part: 2},
		})
		if status.Code(err) != codes.Internal {
			t.Fatalf("code = %v, want Internal (err=%v)", status.Code(err), err)
		}
	})
}

func TestSolveDurationUsClampingAndConsistency(t *testing.T) {
	t.Parallel()

	reg := registry.New()
	reg.Register(2025, 7, 1, func(context.Context, string) (string, error) {
		return "instant", nil
	})
	reg.Register(2025, 7, 2, func(context.Context, string) (string, error) {
		time.Sleep(2 * time.Millisecond)
		return "delayed", nil
	})
	srv := server.New(reg, time.Second)

	t.Run("near-instant solve clamps DurationUs to at least 1", func(t *testing.T) {
		t.Parallel()
		resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 7, Part: 1},
		})
		if err != nil {
			t.Fatalf("Solve failed: %v", err)
		}
		if resp.GetDurationMs() < 0 {
			t.Fatalf("DurationMs = %d, want >= 0", resp.GetDurationMs())
		}
		if resp.GetDurationUs() < 1 {
			t.Fatalf("DurationUs = %d, want >= 1", resp.GetDurationUs())
		}
	})

	t.Run("millisecond solve reports consistent DurationUs and DurationMs", func(t *testing.T) {
		t.Parallel()
		resp, err := srv.Solve(context.Background(), &pb.SolveRequest{
			Puzzle: &pb.PuzzleKey{Year: 2025, Day: 7, Part: 2},
		})
		if err != nil {
			t.Fatalf("Solve failed: %v", err)
		}
		if resp.GetDurationMs() < 1 {
			t.Fatalf("DurationMs = %d, want >= 1", resp.GetDurationMs())
		}
		if resp.GetDurationUs() < 1000 {
			t.Fatalf("DurationUs = %d, want >= 1000", resp.GetDurationUs())
		}
		if resp.GetDurationUs() < resp.GetDurationMs()*1000 {
			t.Fatalf("DurationUs = %d < DurationMs*1000 (%d)", resp.GetDurationUs(), resp.GetDurationMs()*1000)
		}
	})
}

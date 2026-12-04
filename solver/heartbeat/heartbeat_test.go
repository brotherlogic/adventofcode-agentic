package heartbeat_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"github.com/brotherlogic/adventofcode-agentic/solver/heartbeat"
)

func TestNextBackoff(t *testing.T) {
	t.Parallel()

	const maxInterval = 30 * time.Second
	cases := []struct {
		current time.Duration
		want    time.Duration
	}{
		{current: 1 * time.Second, want: 2 * time.Second},
		{current: 2 * time.Second, want: 4 * time.Second},
		{current: 4 * time.Second, want: 8 * time.Second},
		{current: 8 * time.Second, want: 16 * time.Second},
		{current: 16 * time.Second, want: 30 * time.Second},
		{current: 30 * time.Second, want: 30 * time.Second},
	}

	for _, tc := range cases {
		if got := heartbeat.NextBackoff(tc.current, maxInterval); got != tc.want {
			t.Fatalf("NextBackoff(%v, %v) = %v, want %v", tc.current, maxInterval, got, tc.want)
		}
	}
}

func TestRunInitialFailureAndRetryBackoff(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var attemptTimes []time.Time
	var registeredReq *pb.RegisterSolverRequest
	successCh := make(chan struct{})

	var calls atomic.Int32
	start := time.Now()
	registerFn := func(_ context.Context, req *pb.RegisterSolverRequest) error {
		n := calls.Add(1)
		mu.Lock()
		attemptTimes = append(attemptTimes, time.Now())
		mu.Unlock()

		if n <= 4 {
			return errors.New("controller unreachable")
		}
		mu.Lock()
		if registeredReq == nil {
			registeredReq = req
			close(successCh)
		}
		mu.Unlock()
		return nil
	}

	caps := []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		heartbeat.RunWithInitialBackoff(ctx, registerFn, "v0.1.0", caps, 35*time.Millisecond, 10*time.Millisecond)
	}()

	select {
	case <-successCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial registration to succeed")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("RunWithInitialBackoff did not exit after context cancellation")
	}

	mu.Lock()
	defer mu.Unlock()

	if len(attemptTimes) < 5 {
		t.Fatalf("attemptTimes len = %d, want >= 5", len(attemptTimes))
	}
	// First attempt should happen immediately on startup.
	if firstDelay := attemptTimes[0].Sub(start); firstDelay > 100*time.Millisecond {
		t.Fatalf("first attempt delay = %v, expected immediate attempt", firstDelay)
	}
	// Total elapsed time across 4 failed retries (10ms + 20ms + 35ms + 35ms = 100ms nominal)
	// proves backoff delays occurred rather than spinning tightly.
	if totalRetryElapsed := attemptTimes[4].Sub(attemptTimes[0]); totalRetryElapsed < 70*time.Millisecond {
		t.Fatalf("retry elapsed = %v, expected >= 70ms from exponential backoff", totalRetryElapsed)
	}
	if registeredReq.GetBuildVersion() != "v0.1.0" {
		t.Fatalf("BuildVersion = %q, want %q", registeredReq.GetBuildVersion(), "v0.1.0")
	}
	if len(registeredReq.GetCapabilities()) != 1 || registeredReq.GetCapabilities()[0].GetPart() != 1 {
		t.Fatalf("unexpected capabilities: %+v", registeredReq.GetCapabilities())
	}
}

func TestRunPeriodicHeartbeatAndControllerRestart(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var mu sync.Mutex
	var storedVersion string
	var storedCaps []*pb.PuzzleKey
	var callNum int

	initialOK := make(chan struct{})
	healedCh := make(chan struct{})

	registerFn := func(_ context.Context, req *pb.RegisterSolverRequest) error {
		mu.Lock()
		defer mu.Unlock()
		callNum++
		switch callNum {
		case 1:
			storedVersion = req.GetBuildVersion()
			storedCaps = req.GetCapabilities()
			close(initialOK)
			return nil
		case 2:
			// Simulate Controller restart wiping in-memory state and temporarily failing.
			storedVersion = ""
			storedCaps = nil
			return errors.New("connection reset by restarted controller")
		default:
			storedVersion = req.GetBuildVersion()
			storedCaps = req.GetCapabilities()
			if callNum == 3 {
				close(healedCh)
			}
			return nil
		}
	}

	caps := []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		heartbeat.RunWithInitialBackoff(ctx, registerFn, "v0.2.0", caps, 15*time.Millisecond, 5*time.Millisecond)
	}()

	select {
	case <-initialOK:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for initial registration")
	}

	select {
	case <-healedCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for heartbeat re-registration after simulated controller restart")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("heartbeat loop did not exit on cancellation")
	}

	mu.Lock()
	defer mu.Unlock()
	if storedVersion != "v0.2.0" {
		t.Fatalf("healed version = %q, want %q", storedVersion, "v0.2.0")
	}
	if len(storedCaps) != 1 || storedCaps[0].GetYear() != 0 || storedCaps[0].GetDay() != 0 || storedCaps[0].GetPart() != 1 {
		t.Fatalf("healed capabilities = %+v, want [(0,0,1)]", storedCaps)
	}
}

func TestRunContextCancellation(t *testing.T) {
	t.Parallel()

	t.Run("cancel during initial backoff", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())

		attempted := make(chan struct{}, 1)
		registerFn := func(_ context.Context, _ *pb.RegisterSolverRequest) error {
			select {
			case attempted <- struct{}{}:
			default:
			}
			return errors.New("unavailable")
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			heartbeat.RunWithInitialBackoff(ctx, registerFn, "dev", nil, time.Hour, time.Hour)
		}()

		<-attempted
		cancel()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("RunWithInitialBackoff blocked on backoff timer after ctx cancellation")
		}
	})

	t.Run("cancel during periodic heartbeat", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())

		registered := make(chan struct{}, 1)
		registerFn := func(_ context.Context, _ *pb.RegisterSolverRequest) error {
			select {
			case registered <- struct{}{}:
			default:
			}
			return nil
		}

		done := make(chan struct{})
		go func() {
			defer close(done)
			heartbeat.RunWithInitialBackoff(ctx, registerFn, "dev", nil, time.Hour, time.Millisecond)
		}()

		<-registered
		cancel()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("RunWithInitialBackoff blocked on heartbeat ticker after ctx cancellation")
		}
	})
}

func TestRunPublicSignature(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var count atomic.Int32
	doneTwo := make(chan struct{})
	registerFn := func(_ context.Context, req *pb.RegisterSolverRequest) error {
		if count.Add(1) == 2 {
			close(doneTwo)
		}
		return nil
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		heartbeat.Run(ctx, registerFn, "v1.0.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}}, 20*time.Millisecond)
	}()

	select {
	case <-doneTwo:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for periodic heartbeat via Run")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not exit on cancellation")
	}
}

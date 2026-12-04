package vault

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleflightCoalescesConcurrentCallers(t *testing.T) {
	var fg Singleflight
	var fgAlias *flightGroup = &fg
	_ = fgAlias

	const numCallers = 10
	var calls atomic.Int32
	fnStarted := make(chan struct{})
	releaseFn := make(chan struct{})

	type outcome struct {
		val any
		err error
	}
	results := make(chan outcome, numCallers)

	// Start the first caller so the flight is definitely active before launching
	// the remaining callers, while releaseFn keeps the flight in-progress.
	go func() {
		v, err := fg.Do(context.Background(), "same-key", func(context.Context) (any, error) {
			calls.Add(1)
			close(fnStarted)
			<-releaseFn
			return "shared-result", nil
		})
		results <- outcome{val: v, err: err}
	}()

	select {
	case <-fnStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial flight to start")
	}

	var ready sync.WaitGroup
	ready.Add(numCallers - 1)
	for i := 1; i < numCallers; i++ {
		go func() {
			ready.Done()
			v, err := fg.Do(context.Background(), "same-key", func(context.Context) (any, error) {
				calls.Add(1)
				return "unexpected-second-exec", nil
			})
			results <- outcome{val: v, err: err}
		}()
	}
	ready.Wait()
	// Give joining goroutines a brief moment to enter Do before releasing the flight.
	time.Sleep(25 * time.Millisecond)
	close(releaseFn)

	for i := 0; i < numCallers; i++ {
		select {
		case res := <-results:
			if res.err != nil {
				t.Fatalf("caller %d got unexpected error: %v", i, res.err)
			}
			if res.val != "shared-result" {
				t.Fatalf("caller %d got %v, want %q", i, res.val, "shared-result")
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for caller %d", i)
		}
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("fn call count = %d, want 1", got)
	}
}

func TestSingleflightDistinctKeysRunInParallel(t *testing.T) {
	var fg flightGroup

	startedA := make(chan struct{})
	startedB := make(chan struct{})

	type outcome struct {
		val any
		err error
	}
	resA := make(chan outcome, 1)
	resB := make(chan outcome, 1)

	go func() {
		v, err := fg.Do(context.Background(), "key-a", func(context.Context) (any, error) {
			close(startedA)
			select {
			case <-startedB:
				return "val-a", nil
			case <-time.After(2 * time.Second):
				return nil, errors.New("key-a blocked waiting for key-b")
			}
		})
		resA <- outcome{val: v, err: err}
	}()

	go func() {
		v, err := fg.Do(context.Background(), "key-b", func(context.Context) (any, error) {
			close(startedB)
			select {
			case <-startedA:
				return "val-b", nil
			case <-time.After(2 * time.Second):
				return nil, errors.New("key-b blocked waiting for key-a")
			}
		})
		resB <- outcome{val: v, err: err}
	}()

	a := <-resA
	b := <-resB
	if a.err != nil || a.val != "val-a" {
		t.Fatalf("key-a outcome = (%v, %v), want (val-a, nil)", a.val, a.err)
	}
	if b.err != nil || b.val != "val-b" {
		t.Fatalf("key-b outcome = (%v, %v), want (val-b, nil)", b.val, b.err)
	}
}

func TestSingleflightCancelOneWaiterKeepsFlightAlive(t *testing.T) {
	var fg Singleflight

	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	ctx2 := context.Background()

	fnStarted := make(chan struct{})
	releaseFn := make(chan struct{})
	flightCtxErr := make(chan error, 1)

	type outcome struct {
		val any
		err error
	}
	res1 := make(chan outcome, 1)
	res2 := make(chan outcome, 1)

	go func() {
		v, err := fg.Do(ctx1, "shared-key", func(flightCtx context.Context) (any, error) {
			close(fnStarted)
			<-releaseFn
			flightCtxErr <- flightCtx.Err()
			return "completed", nil
		})
		res1 <- outcome{val: v, err: err}
	}()

	select {
	case <-fnStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for flight to start")
	}

	go func() {
		v, err := fg.Do(ctx2, "shared-key", func(context.Context) (any, error) {
			return "should-not-run", nil
		})
		res2 <- outcome{val: v, err: err}
	}()

	// Ensure waiter 2 has joined before canceling waiter 1.
	time.Sleep(25 * time.Millisecond)
	cancel1()

	select {
	case r1 := <-res1:
		if !errors.Is(r1.err, context.Canceled) {
			t.Fatalf("waiter 1 err = %v, want context.Canceled", r1.err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter 1 did not unblock promptly after context cancellation")
	}

	close(releaseFn)

	select {
	case err := <-flightCtxErr:
		if err != nil {
			t.Fatalf("shared flight context canceled unexpectedly: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for flight completion")
	}

	select {
	case r2 := <-res2:
		if r2.err != nil {
			t.Fatalf("waiter 2 err = %v, want nil", r2.err)
		}
		if r2.val != "completed" {
			t.Fatalf("waiter 2 val = %v, want %q", r2.val, "completed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter 2 did not receive completed result")
	}
}

func TestSingleflightCancelAllWaitersCancelsFlightContext(t *testing.T) {
	var fg Singleflight

	ctx1, cancel1 := context.WithCancel(context.Background())
	ctx2, cancel2 := context.WithCancel(context.Background())

	fnStarted := make(chan struct{})
	flightDone := make(chan struct{})
	flightCanceled := make(chan error, 1)

	type outcome struct {
		val any
		err error
	}
	res1 := make(chan outcome, 1)
	res2 := make(chan outcome, 1)

	go func() {
		v, err := fg.Do(ctx1, "abort-key", func(flightCtx context.Context) (any, error) {
			close(fnStarted)
			<-flightCtx.Done()
			flightCanceled <- flightCtx.Err()
			close(flightDone)
			return nil, flightCtx.Err()
		})
		res1 <- outcome{val: v, err: err}
	}()

	select {
	case <-fnStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for flight to start")
	}

	go func() {
		v, err := fg.Do(ctx2, "abort-key", func(context.Context) (any, error) {
			return "should-not-run", nil
		})
		res2 <- outcome{val: v, err: err}
	}()

	time.Sleep(25 * time.Millisecond)

	// Cancel first waiter only: shared flight must still stay alive.
	cancel1()
	select {
	case <-flightDone:
		t.Fatal("shared flight canceled while second waiter was still active")
	case <-time.After(25 * time.Millisecond):
	}

	// Cancel second (last) waiter: shared flight context must now cancel.
	cancel2()

	select {
	case err := <-flightCanceled:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("flightCtx.Err() = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("shared flight context was not canceled after all waiters canceled")
	}

	if r1 := <-res1; !errors.Is(r1.err, context.Canceled) {
		t.Fatalf("waiter 1 err = %v, want context.Canceled", r1.err)
	}
	if r2 := <-res2; !errors.Is(r2.err, context.Canceled) {
		t.Fatalf("waiter 2 err = %v, want context.Canceled", r2.err)
	}

	// Subsequent call on the same key after all-waiter cancellation starts a fresh flight.
	v, err := fg.Do(context.Background(), "abort-key", func(flightCtx context.Context) (any, error) {
		if flightCtx.Err() != nil {
			return nil, flightCtx.Err()
		}
		return "recovered", nil
	})
	if err != nil || v != "recovered" {
		t.Fatalf("subsequent Do = (%v, %v), want (recovered, nil)", v, err)
	}
}

func TestSingleflightFreshFlightAfterCompletionAndAlreadyCanceled(t *testing.T) {
	var fg Singleflight

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	var calls atomic.Int32
	v, err := fg.Do(canceledCtx, "k", func(context.Context) (any, error) {
		calls.Add(1)
		return "never", nil
	})
	if !errors.Is(err, context.Canceled) || v != nil {
		t.Fatalf("already-canceled Do = (%v, %v), want (nil, context.Canceled)", v, err)
	}
	if calls.Load() != 0 {
		t.Fatalf("already-canceled Do invoked fn %d times, want 0", calls.Load())
	}

	v1, err1 := fg.Do(context.Background(), "k", func(context.Context) (any, error) {
		return calls.Add(1), nil
	})
	if err1 != nil || v1 != int32(1) {
		t.Fatalf("first Do = (%v, %v), want (1, nil)", v1, err1)
	}

	v2, err2 := fg.Do(context.Background(), "k", func(context.Context) (any, error) {
		return calls.Add(1), nil
	})
	if err2 != nil || v2 != int32(2) {
		t.Fatalf("second Do = (%v, %v), want (2, nil)", v2, err2)
	}
}

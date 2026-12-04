package aoc

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

type faultStore struct {
	inner     store.Store
	readErr   error
	writeErr  error
	mu        sync.Mutex
	writes    []int64
	readCalls int
}

func (s *faultStore) Read(ctx context.Context, key string) ([]byte, error) {
	s.mu.Lock()
	s.readCalls++
	readErr := s.readErr
	s.mu.Unlock()
	if readErr != nil {
		return nil, readErr
	}
	return s.inner.Read(ctx, key)
}

func (s *faultStore) Write(ctx context.Context, key string, val []byte) error {
	s.mu.Lock()
	writeErr := s.writeErr
	s.mu.Unlock()
	if writeErr != nil {
		return writeErr
	}
	if err := s.inner.Write(ctx, key, val); err != nil {
		return err
	}
	var st pb.StoredThrottleState
	if key == ThrottleKey && proto.Unmarshal(val, &st) == nil {
		s.mu.Lock()
		s.writes = append(s.writes, st.GetLastRequestUnixNano())
		s.mu.Unlock()
	}
	return nil
}

func (s *faultStore) Delete(ctx context.Context, key string) error {
	return s.inner.Delete(ctx, key)
}

func (s *faultStore) GetKeys(ctx context.Context, prefix string) ([]string, error) {
	return s.inner.GetKeys(ctx, prefix)
}

func readThrottleState(t *testing.T, st store.Store) *pb.StoredThrottleState {
	t.Helper()
	raw, err := st.Read(context.Background(), ThrottleKey)
	if err != nil {
		t.Fatalf("Read(%q) failed: %v", ThrottleKey, err)
	}
	var state pb.StoredThrottleState
	if err := proto.Unmarshal(raw, &state); err != nil {
		t.Fatalf("Unmarshal StoredThrottleState failed: %v", err)
	}
	return &state
}

func TestNewThrottleDefaults(t *testing.T) {
	t.Parallel()
	mem := store.NewMemoryStore()

	th := NewThrottle(mem, 0, nil)
	if th.minInterval != DefaultMinInterval {
		t.Fatalf("minInterval = %v, want %v", th.minInterval, DefaultMinInterval)
	}
	if th.now == nil {
		t.Fatal("now func should default to non-nil time.Now")
	}
	if th.sleep == nil {
		t.Fatal("sleep func should default to non-nil")
	}

	thNeg := NewThrottle(mem, -time.Second, nil)
	if thNeg.minInterval != DefaultMinInterval {
		t.Fatalf("negative minInterval = %v, want %v", thNeg.minInterval, DefaultMinInterval)
	}
}

func TestThrottleSequentialSpacing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemoryStore()
	cur := time.Date(2025, 12, 2, 12, 0, 0, 0, time.UTC)

	th := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })
	var slept []time.Duration
	th.sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		cur = cur.Add(d)
		return nil
	}

	// First call: no prior state -> no sleep, persists current timestamp.
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("first Wait failed: %v", err)
	}
	if len(slept) != 0 {
		t.Fatalf("first Wait slept %v, want none", slept)
	}
	if got := readThrottleState(t, mem).GetLastRequestUnixNano(); got != cur.UnixNano() {
		t.Fatalf("stored timestamp = %d, want %d", got, cur.UnixNano())
	}

	// Second call immediately after: sleeps full 5s.
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("second Wait failed: %v", err)
	}
	if len(slept) != 1 || slept[0] != 5*time.Second {
		t.Fatalf("second Wait slept = %v, want [5s]", slept)
	}

	// Advance 2s (< 5s): sleeps remaining 3s.
	cur = cur.Add(2 * time.Second)
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("third Wait failed: %v", err)
	}
	if len(slept) != 2 || slept[1] != 3*time.Second {
		t.Fatalf("third Wait slept = %v, want [5s, 3s]", slept)
	}

	// Advance 6s (>= 5s): sleeps 0.
	cur = cur.Add(6 * time.Second)
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("fourth Wait failed: %v", err)
	}
	if len(slept) != 2 {
		t.Fatalf("fourth Wait slept unexpectedly: %v", slept)
	}
}

func TestThrottleConcurrentCallers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fs := &faultStore{inner: store.NewMemoryStore()}
	interval := 25 * time.Millisecond
	th := NewThrottle(fs, interval, time.Now)

	const callers = 5
	start := make(chan struct{})
	errs := make(chan error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- th.Wait(ctx)
		}()
	}
	close(start)
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Wait failed: %v", err)
		}
	}

	fs.mu.Lock()
	writes := append([]int64(nil), fs.writes...)
	fs.mu.Unlock()
	if len(writes) != callers {
		t.Fatalf("recorded %d writes, want %d", len(writes), callers)
	}
	for i := 1; i < len(writes); i++ {
		gap := time.Duration(writes[i] - writes[i-1])
		if gap < interval {
			t.Fatalf("gap between write %d and %d = %v, want >= %v", i-1, i, gap, interval)
		}
	}
}

func TestThrottleRestartPersistence(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemoryStore()
	cur := time.Date(2025, 12, 2, 12, 0, 0, 0, time.UTC)

	th1 := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })
	if err := th1.Wait(ctx); err != nil {
		t.Fatalf("th1.Wait failed: %v", err)
	}

	// Simulate process restart with a brand-new Throttle over the same store.
	cur = cur.Add(2 * time.Second)
	th2 := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })
	var slept []time.Duration
	th2.sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		cur = cur.Add(d)
		return nil
	}

	if err := th2.Wait(ctx); err != nil {
		t.Fatalf("th2.Wait failed: %v", err)
	}
	if len(slept) != 1 || slept[0] != 3*time.Second {
		t.Fatalf("th2 slept = %v, want [3s]", slept)
	}
	if got := readThrottleState(t, mem).GetLastRequestUnixNano(); got != cur.UnixNano() {
		t.Fatalf("persisted timestamp = %d, want %d", got, cur.UnixNano())
	}
}

func TestThrottleContextCancellationDoesNotAdvanceState(t *testing.T) {
	t.Parallel()
	mem := store.NewMemoryStore()
	cur := time.Date(2025, 12, 2, 12, 0, 0, 0, time.UTC)
	initialNano := cur.UnixNano()

	th := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })
	if err := th.Wait(context.Background()); err != nil {
		t.Fatalf("initial Wait failed: %v", err)
	}

	// Pre-canceled context fails immediately without changing state.
	preCanceled, cancelPre := context.WithCancel(context.Background())
	cancelPre()
	if err := th.Wait(preCanceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled Wait = %v, want context.Canceled", err)
	}
	if got := readThrottleState(t, mem).GetLastRequestUnixNano(); got != initialNano {
		t.Fatalf("timestamp after pre-canceled = %d, want %d", got, initialNano)
	}

	// Timeout/cancel while sleeping during Wait aborts promptly without advancing state.
	cur = cur.Add(1 * time.Second)
	timeoutCtx, cancelTimeout := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelTimeout()

	start := time.Now()
	err := th.Wait(timeoutCtx)
	elapsed := time.Since(start)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Wait during timeout = %v, want context.DeadlineExceeded", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("Wait took too long to abort on timeout: %v", elapsed)
	}
	if got := readThrottleState(t, mem).GetLastRequestUnixNano(); got != initialNano {
		t.Fatalf("timestamp after canceled wait = %d, want unchanged %d", got, initialNano)
	}
}

func TestThrottlePreservesNextSubmitAllowed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	mem := store.NewMemoryStore()

	cur := time.Date(2025, 12, 2, 12, 0, 10, 0, time.UTC)
	const preservedSubmitNano int64 = 987654321
	seed, err := proto.Marshal(&pb.StoredThrottleState{
		LastRequestUnixNano:       cur.Add(-10 * time.Second).UnixNano(),
		NextSubmitAllowedUnixNano: preservedSubmitNano,
	})
	if err != nil {
		t.Fatalf("proto.Marshal failed: %v", err)
	}
	if err := mem.Write(ctx, ThrottleKey, seed); err != nil {
		t.Fatalf("seed Write failed: %v", err)
	}

	th := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}

	got := readThrottleState(t, mem)
	if got.GetLastRequestUnixNano() != cur.UnixNano() {
		t.Fatalf("LastRequestUnixNano = %d, want %d", got.GetLastRequestUnixNano(), cur.UnixNano())
	}
	if got.GetNextSubmitAllowedUnixNano() != preservedSubmitNano {
		t.Fatalf("NextSubmitAllowedUnixNano = %d, want %d", got.GetNextSubmitAllowedUnixNano(), preservedSubmitNano)
	}
}

func TestThrottleFailClosedOnStoreErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Nil store fails closed without panicking.
	nilThrottle := NewThrottle(nil, time.Second, time.Now)
	if err := nilThrottle.Wait(ctx); err == nil {
		t.Fatal("nil store Wait succeeded, want error")
	}

	// Read error other than ErrNotFound fails closed without sleeping or writing.
	readBoom := errors.New("pstore read unavailable")
	fsRead := &faultStore{inner: store.NewMemoryStore(), readErr: readBoom}
	thRead := NewThrottle(fsRead, time.Second, time.Now)
	slept := false
	thRead.sleep = func(_ context.Context, _ time.Duration) error {
		slept = true
		return nil
	}
	if err := thRead.Wait(ctx); !errors.Is(err, readBoom) {
		t.Fatalf("Wait on read error = %v, want %v", err, readBoom)
	}
	if slept {
		t.Fatal("Wait slept despite store read error")
	}

	// Write error fails closed.
	writeBoom := errors.New("pstore write unavailable")
	fsWrite := &faultStore{inner: store.NewMemoryStore(), writeErr: writeBoom}
	thWrite := NewThrottle(fsWrite, time.Second, time.Now)
	if err := thWrite.Wait(ctx); !errors.Is(err, writeBoom) {
		t.Fatalf("Wait on write error = %v, want %v", err, writeBoom)
	}

	// Corrupt stored protobuf fails closed.
	corruptMem := store.NewMemoryStore()
	if err := corruptMem.Write(ctx, ThrottleKey, []byte{0xff, 0xff, 0xff}); err != nil {
		t.Fatalf("Write corrupt bytes failed: %v", err)
	}
	thCorrupt := NewThrottle(corruptMem, time.Second, time.Now)
	if err := thCorrupt.Wait(ctx); err == nil {
		t.Fatal("Wait on corrupt throttle state succeeded, want error")
	}
}

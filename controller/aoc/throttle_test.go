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

func TestThrottleSubmitCooldownLifecycleAndPersistence(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	if DefaultSubmitCooldown != 60*time.Second {
		t.Fatalf("DefaultSubmitCooldown = %v, want 60s", DefaultSubmitCooldown)
	}
	if DefaultErrorBackoff != 60*time.Second {
		t.Fatalf("DefaultErrorBackoff = %v, want 60s", DefaultErrorBackoff)
	}

	mem := store.NewMemoryStore()
	cur := time.Date(2025, 12, 2, 12, 0, 0, 0, time.UTC)
	th := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })

	// Unset cooldown returns zero time and zero remaining duration.
	until, err := th.NextSubmitAllowedAt(ctx)
	if err != nil {
		t.Fatalf("NextSubmitAllowedAt unset failed: %v", err)
	}
	if !until.IsZero() {
		t.Fatalf("NextSubmitAllowedAt unset = %v, want zero", until)
	}
	rem, until, err := th.SubmitCooldownRemaining(ctx)
	if err != nil {
		t.Fatalf("SubmitCooldownRemaining unset failed: %v", err)
	}
	if rem != 0 || !until.IsZero() {
		t.Fatalf("SubmitCooldownRemaining unset = (%v, %v), want (0, zero)", rem, until)
	}

	// Seed a last_request_unix_nano and verify SetSubmitCooldown preserves it.
	if err := th.Wait(ctx); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
	initialLastReq := cur.UnixNano()

	// Set 5m cooldown.
	wantFirstUntil := cur.Add(5 * time.Minute)
	gotUntil, err := th.SetSubmitCooldown(ctx, 5*time.Minute)
	if err != nil {
		t.Fatalf("SetSubmitCooldown(5m) failed: %v", err)
	}
	if !gotUntil.Equal(wantFirstUntil) {
		t.Fatalf("SetSubmitCooldown(5m) = %v, want %v", gotUntil, wantFirstUntil)
	}
	if got := readThrottleState(t, mem).GetLastRequestUnixNano(); got != initialLastReq {
		t.Fatalf("LastRequestUnixNano = %d, want preserved %d", got, initialLastReq)
	}

	// Attempting to set a shorter cooldown (1m) must NOT shorten existing 5m cooldown.
	cur = cur.Add(10 * time.Second)
	gotUntil, err = th.SetSubmitCooldown(ctx, 1*time.Minute)
	if err != nil {
		t.Fatalf("SetSubmitCooldown(1m) failed: %v", err)
	}
	if !gotUntil.Equal(wantFirstUntil) {
		t.Fatalf("SetSubmitCooldown(1m) shortened cooldown to %v, want %v", gotUntil, wantFirstUntil)
	}

	// Non-positive cooldown must not shorten or corrupt existing cooldown.
	gotUntil, err = th.SetSubmitCooldown(ctx, 0)
	if err != nil {
		t.Fatalf("SetSubmitCooldown(0) failed: %v", err)
	}
	if !gotUntil.Equal(wantFirstUntil) {
		t.Fatalf("SetSubmitCooldown(0) = %v, want %v", gotUntil, wantFirstUntil)
	}

	// Extending past existing deadline updates persisted timestamp.
	wantExtendedUntil := cur.Add(10 * time.Minute)
	gotUntil, err = th.SetSubmitCooldown(ctx, 10*time.Minute)
	if err != nil {
		t.Fatalf("SetSubmitCooldown(10m) failed: %v", err)
	}
	if !gotUntil.Equal(wantExtendedUntil) {
		t.Fatalf("SetSubmitCooldown(10m) = %v, want %v", gotUntil, wantExtendedUntil)
	}

	// Simulate restart: new Throttle over same store reads persisted deadline.
	cur = cur.Add(2 * time.Minute)
	thRestart := NewThrottle(mem, 5*time.Second, func() time.Time { return cur })

	gotNext, err := thRestart.NextSubmitAllowedAt(ctx)
	if err != nil {
		t.Fatalf("thRestart.NextSubmitAllowedAt failed: %v", err)
	}
	if !gotNext.Equal(wantExtendedUntil) {
		t.Fatalf("thRestart.NextSubmitAllowedAt = %v, want %v", gotNext, wantExtendedUntil)
	}
	rem, until, err = thRestart.SubmitCooldownRemaining(ctx)
	if err != nil {
		t.Fatalf("thRestart.SubmitCooldownRemaining failed: %v", err)
	}
	if rem != 8*time.Minute || !until.Equal(wantExtendedUntil) {
		t.Fatalf("thRestart.SubmitCooldownRemaining = (%v, %v), want (8m, %v)", rem, until, wantExtendedUntil)
	}

	// Wait(ctx) must only enforce minInterval (5s), NOT the 8m submit cooldown.
	var slept []time.Duration
	thRestart.sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		cur = cur.Add(d)
		return nil
	}
	if err := thRestart.Wait(ctx); err != nil {
		t.Fatalf("thRestart.Wait during active submit cooldown failed: %v", err)
	}
	if len(slept) != 0 {
		t.Fatalf("Wait slept %v during active submit cooldown (>5s since last request), want no sleep", slept)
	}
	if got := readThrottleState(t, mem).GetNextSubmitAllowedUnixNano(); got != wantExtendedUntil.UnixNano() {
		t.Fatalf("Wait altered NextSubmitAllowedUnixNano = %d, want %d", got, wantExtendedUntil.UnixNano())
	}

	// Advance clock past cooldown expiry -> remaining returns 0.
	cur = wantExtendedUntil.Add(time.Second)
	rem, until, err = thRestart.SubmitCooldownRemaining(ctx)
	if err != nil {
		t.Fatalf("SubmitCooldownRemaining after expiry failed: %v", err)
	}
	if rem != 0 || !until.Equal(wantExtendedUntil) {
		t.Fatalf("SubmitCooldownRemaining after expiry = (%v, %v), want (0, %v)", rem, until, wantExtendedUntil)
	}
}

func TestThrottleSubmitCooldownFailClosed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	canceled, cancel := context.WithCancel(ctx)
	cancel()

	mem := store.NewMemoryStore()
	th := NewThrottle(mem, time.Second, time.Now)
	if _, err := th.NextSubmitAllowedAt(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("NextSubmitAllowedAt(canceled) = %v, want context.Canceled", err)
	}
	if _, _, err := th.SubmitCooldownRemaining(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("SubmitCooldownRemaining(canceled) = %v, want context.Canceled", err)
	}
	if _, err := th.SetSubmitCooldown(canceled, time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("SetSubmitCooldown(canceled) = %v, want context.Canceled", err)
	}

	nilTh := NewThrottle(nil, time.Second, time.Now)
	if _, err := nilTh.NextSubmitAllowedAt(ctx); err == nil {
		t.Fatal("nil store NextSubmitAllowedAt succeeded, want error")
	}
	if _, _, err := nilTh.SubmitCooldownRemaining(ctx); err == nil {
		t.Fatal("nil store SubmitCooldownRemaining succeeded, want error")
	}
	if _, err := nilTh.SetSubmitCooldown(ctx, time.Minute); err == nil {
		t.Fatal("nil store SetSubmitCooldown succeeded, want error")
	}

	readBoom := errors.New("read failed")
	fsRead := NewThrottle(&faultStore{inner: store.NewMemoryStore(), readErr: readBoom}, time.Second, time.Now)
	if _, err := fsRead.NextSubmitAllowedAt(ctx); !errors.Is(err, readBoom) {
		t.Fatalf("NextSubmitAllowedAt(readErr) = %v, want %v", err, readBoom)
	}
	if _, _, err := fsRead.SubmitCooldownRemaining(ctx); !errors.Is(err, readBoom) {
		t.Fatalf("SubmitCooldownRemaining(readErr) = %v, want %v", err, readBoom)
	}
	if _, err := fsRead.SetSubmitCooldown(ctx, time.Minute); !errors.Is(err, readBoom) {
		t.Fatalf("SetSubmitCooldown(readErr) = %v, want %v", err, readBoom)
	}

	writeBoom := errors.New("write failed")
	fsWrite := NewThrottle(&faultStore{inner: store.NewMemoryStore(), writeErr: writeBoom}, time.Second, time.Now)
	if _, err := fsWrite.SetSubmitCooldown(ctx, time.Minute); !errors.Is(err, writeBoom) {
		t.Fatalf("SetSubmitCooldown(writeErr) = %v, want %v", err, writeBoom)
	}

	corruptMem := store.NewMemoryStore()
	if err := corruptMem.Write(ctx, ThrottleKey, []byte{0xff, 0xff, 0xff}); err != nil {
		t.Fatalf("Write corrupt failed: %v", err)
	}
	thCorrupt := NewThrottle(corruptMem, time.Second, time.Now)
	if _, err := thCorrupt.NextSubmitAllowedAt(ctx); err == nil {
		t.Fatal("corrupt NextSubmitAllowedAt succeeded, want error")
	}
	if _, _, err := thCorrupt.SubmitCooldownRemaining(ctx); err == nil {
		t.Fatal("corrupt SubmitCooldownRemaining succeeded, want error")
	}
	if _, err := thCorrupt.SetSubmitCooldown(ctx, time.Minute); err == nil {
		t.Fatal("corrupt SetSubmitCooldown succeeded, want error")
	}
}

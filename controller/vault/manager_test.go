package vault

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

const (
	testValidToken = "valid-session-token"
	testBadToken   = "bad-secret-cookie"
)

type faultStore struct {
	*store.MemoryStore
	mu           sync.Mutex
	readErr      error
	writeErr     error
	getKeysErr   error
	keyReadErrs  map[string]error
	keyWriteErrs map[string]error
	readCalls    atomic.Int64
	writeCalls   atomic.Int64
	deleteCalls  atomic.Int64
	getKeysCalls atomic.Int64
}

func newFaultStore() *faultStore {
	return &faultStore{
		MemoryStore:  store.NewMemoryStore(),
		keyReadErrs:  make(map[string]error),
		keyWriteErrs: make(map[string]error),
	}
}

func (s *faultStore) setReadErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readErr = err
}

func (s *faultStore) setWriteErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writeErr = err
}

func (s *faultStore) setGetKeysErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.getKeysErr = err
}

func (s *faultStore) setKeyReadErr(key string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		delete(s.keyReadErrs, key)
		return
	}
	s.keyReadErrs[key] = err
}

func (s *faultStore) setKeyWriteErr(key string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err == nil {
		delete(s.keyWriteErrs, key)
		return
	}
	s.keyWriteErrs[key] = err
}

func (s *faultStore) Read(ctx context.Context, key string) ([]byte, error) {
	s.readCalls.Add(1)
	s.mu.Lock()
	err := s.readErr
	if kerr, ok := s.keyReadErrs[key]; ok {
		err = kerr
	}
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return s.MemoryStore.Read(ctx, key)
}

func (s *faultStore) Write(ctx context.Context, key string, val []byte) error {
	s.writeCalls.Add(1)
	s.mu.Lock()
	err := s.writeErr
	if kerr, ok := s.keyWriteErrs[key]; ok {
		err = kerr
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.MemoryStore.Write(ctx, key, val)
}

func (s *faultStore) Delete(ctx context.Context, key string) error {
	s.deleteCalls.Add(1)
	return s.MemoryStore.Delete(ctx, key)
}

func (s *faultStore) GetKeys(ctx context.Context, prefix string) ([]string, error) {
	s.getKeysCalls.Add(1)
	s.mu.Lock()
	err := s.getKeysErr
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return s.MemoryStore.GetKeys(ctx, prefix)
}

func (s *faultStore) totalCalls() int64 {
	return s.readCalls.Load() + s.writeCalls.Load() + s.deleteCalls.Load() + s.getKeysCalls.Load()
}

type faultGitHub struct {
	*github.FakeClient
	mu          sync.Mutex
	getErr      error
	listErr     error
	createErr   error
	closeErr    error
	createCalls atomic.Int64
	closeCalls  atomic.Int64
}

func newFaultGitHub() *faultGitHub {
	return &faultGitHub{
		FakeClient: github.NewFakeClient(),
	}
}

func (g *faultGitHub) setErrors(getErr, listErr, createErr, closeErr error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.getErr = getErr
	g.listErr = listErr
	g.createErr = createErr
	g.closeErr = closeErr
}

func (g *faultGitHub) CreateIssue(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
	g.createCalls.Add(1)
	g.mu.Lock()
	err := g.createErr
	g.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return g.FakeClient.CreateIssue(ctx, req)
}

func (g *faultGitHub) GetIssue(ctx context.Context, issueNumber int64) (*github.Issue, error) {
	g.mu.Lock()
	err := g.getErr
	g.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return g.FakeClient.GetIssue(ctx, issueNumber)
}

func (g *faultGitHub) CloseIssue(ctx context.Context, issueNumber int64) error {
	g.closeCalls.Add(1)
	g.mu.Lock()
	err := g.closeErr
	g.mu.Unlock()
	if err != nil {
		return err
	}
	return g.FakeClient.CloseIssue(ctx, issueNumber)
}

func (g *faultGitHub) ListOpenIssues(ctx context.Context) ([]*github.Issue, error) {
	g.mu.Lock()
	err := g.listErr
	g.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return g.FakeClient.ListOpenIssues(ctx)
}

type hookAoCClient struct {
	*aoc.FakeClient
	mu            sync.RWMutex
	fetchEventsFn func(ctx context.Context, session string, next func(context.Context, string) (*aoc.EventSummary, error)) (*aoc.EventSummary, error)
	fetchSpecFn   func(ctx context.Context, session string, year, day, part int32, next func(context.Context, string, int32, int32, int32) (*aoc.Spec, error)) (*aoc.Spec, error)
	fetchInputFn  func(ctx context.Context, session string, year, day int32, next func(context.Context, string, int32, int32) ([]byte, error)) ([]byte, error)
	fetchStarsFn  func(ctx context.Context, session string, year int32, next func(context.Context, string, int32) (*aoc.StarCalendar, error)) (*aoc.StarCalendar, error)
}

func newHookAoCClient() *hookAoCClient {
	return &hookAoCClient{
		FakeClient: aoc.NewFakeClient(),
	}
}

func (h *hookAoCClient) FetchEvents(ctx context.Context, session string) (*aoc.EventSummary, error) {
	h.mu.RLock()
	fn := h.fetchEventsFn
	h.mu.RUnlock()
	if fn != nil {
		return fn(ctx, session, h.FakeClient.FetchEvents)
	}
	return h.FakeClient.FetchEvents(ctx, session)
}

func (h *hookAoCClient) FetchSpec(ctx context.Context, session string, year, day, part int32) (*aoc.Spec, error) {
	h.mu.RLock()
	fn := h.fetchSpecFn
	h.mu.RUnlock()
	if fn != nil {
		return fn(ctx, session, year, day, part, h.FakeClient.FetchSpec)
	}
	return h.FakeClient.FetchSpec(ctx, session, year, day, part)
}

func (h *hookAoCClient) FetchInput(ctx context.Context, session string, year, day int32) ([]byte, error) {
	h.mu.RLock()
	fn := h.fetchInputFn
	h.mu.RUnlock()
	if fn != nil {
		return fn(ctx, session, year, day, h.FakeClient.FetchInput)
	}
	return h.FakeClient.FetchInput(ctx, session, year, day)
}

func (h *hookAoCClient) FetchStars(ctx context.Context, session string, year int32) (*aoc.StarCalendar, error) {
	h.mu.RLock()
	fn := h.fetchStarsFn
	h.mu.RUnlock()
	if fn != nil {
		return fn(ctx, session, year, h.FakeClient.FetchStars)
	}
	return h.FakeClient.FetchStars(ctx, session, year)
}

func newConfiguredTestSetup(t *testing.T, now time.Time) (*faultStore, *hookAoCClient, *faultGitHub, *Manager) {
	t.Helper()
	st := newFaultStore()
	fakeAoC := newHookAoCClient()
	fakeAoC.SetValidSession(testValidToken)
	fakeAoC.SetEvents(&aoc.EventSummary{
		YearStars: map[int32]int32{
			2015: 0,
		},
	})
	gh := newFaultGitHub()
	mgr := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	return st, fakeAoC, gh, mgr
}

func TestManagerWriteOnceSpecAndInputCachingAndRestart(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	wantProse := "## --- Day 1: Not Quite Lisp ---\n\nSanta is trying to deliver presents."
	wantInput := []byte("  (()()) \n\n()\t\n")
	fakeAoC.SetSpec(2015, 1, 1, &aoc.Spec{Year: 2015, Day: 1, Part: 1, Prose: wantProse})
	fakeAoC.SetInput(2015, 1, wantInput)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// First spec fetch hits AoC and writes to pstore.
	prose, fromCache, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil {
		t.Fatalf("GetPuzzleSpec miss: %v", err)
	}
	if fromCache {
		t.Errorf("GetPuzzleSpec first call fromCache = true, want false")
	}
	if prose != wantProse {
		t.Errorf("GetPuzzleSpec prose = %q, want %q", prose, wantProse)
	}
	if got := fakeAoC.SpecCalls(); got != 1 {
		t.Errorf("SpecCalls() = %d, want 1", got)
	}

	// Second spec fetch hits pstore with zero AoC calls.
	prose, fromCache, err = mgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil {
		t.Fatalf("GetPuzzleSpec hit: %v", err)
	}
	if !fromCache {
		t.Errorf("GetPuzzleSpec second call fromCache = false, want true")
	}
	if prose != wantProse {
		t.Errorf("GetPuzzleSpec cached prose = %q, want %q", prose, wantProse)
	}
	if got := fakeAoC.SpecCalls(); got != 1 {
		t.Errorf("SpecCalls() after hit = %d, want 1", got)
	}

	// First input fetch hits AoC and stores verbatim bytes.
	gotInput, err := mgr.GetPuzzleInput(ctx, 2015, 1)
	if err != nil {
		t.Fatalf("GetPuzzleInput miss: %v", err)
	}
	if !bytes.Equal(gotInput, wantInput) {
		t.Errorf("GetPuzzleInput = %q, want verbatim %q", gotInput, wantInput)
	}
	if got := fakeAoC.InputCalls(); got != 1 {
		t.Errorf("InputCalls() = %d, want 1", got)
	}

	// Mutating returned slice must not affect cached copy.
	gotInput[0] = 'X'

	gotInput2, err := mgr.GetPuzzleInput(ctx, 2015, 1)
	if err != nil {
		t.Fatalf("GetPuzzleInput hit: %v", err)
	}
	if !bytes.Equal(gotInput2, wantInput) {
		t.Errorf("GetPuzzleInput cached = %q, want %q", gotInput2, wantInput)
	}
	if got := fakeAoC.InputCalls(); got != 1 {
		t.Errorf("InputCalls() after hit = %d, want 1", got)
	}

	// Simulate fresh Manager restart over the same MemoryStore (even unhydrated or expired).
	freshMgr := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	prose3, fromCache3, err := freshMgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil || !fromCache3 || prose3 != wantProse {
		t.Fatalf("freshMgr.GetPuzzleSpec = (%q, %v, %v), want (%q, true, nil)", prose3, fromCache3, err, wantProse)
	}
	gotInput3, err := freshMgr.GetPuzzleInput(ctx, 2015, 1)
	if err != nil || !bytes.Equal(gotInput3, wantInput) {
		t.Fatalf("freshMgr.GetPuzzleInput = (%q, %v), want (%q, nil)", gotInput3, err, wantInput)
	}
	if fakeAoC.SpecCalls() != 1 || fakeAoC.InputCalls() != 1 {
		t.Errorf("freshMgr caused upstream AoC calls: spec=%d input=%d, want 1/1", fakeAoC.SpecCalls(), fakeAoC.InputCalls())
	}
}

func TestManagerPart1ThenLockedPart2ThenUnlockedPart2(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, _, mgr := newConfiguredTestSetup(t, now)

	part1Prose := "## Part One\n\nSolve part 1."
	part2Prose := "## Part Two\n\nSolve part 2."
	fakeAoC.SetSpec(2015, 1, 1, &aoc.Spec{Year: 2015, Day: 1, Part: 1, Prose: part1Prose})

	var unlocked atomic.Bool
	fakeAoC.fetchSpecFn = func(ctx context.Context, session string, year, day, part int32, next func(context.Context, string, int32, int32, int32) (*aoc.Spec, error)) (*aoc.Spec, error) {
		if part == 2 && !unlocked.Load() {
			// Still count the upstream call via FakeClient by delegating after or tracking.
			_, _ = next(ctx, session, year, day, part)
			return nil, aoc.ErrPart2Locked
		}
		return next(ctx, session, year, day, part)
	}

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	got1, fromCache1, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil || fromCache1 || got1 != part1Prose {
		t.Fatalf("Part 1 = (%q, %v, %v), want (%q, false, nil)", got1, fromCache1, err, part1Prose)
	}

	// Locked Part 2 must return ErrPart2Locked and NOT write anything to pstore.
	_, _, err = mgr.GetPuzzleSpec(ctx, 2015, 1, 2)
	if !errors.Is(err, ErrPart2Locked) {
		t.Fatalf("locked Part 2 err = %v, want ErrPart2Locked", err)
	}
	if _, rerr := st.Read(ctx, KeySpec(2015, 1, 2)); !errors.Is(rerr, store.ErrNotFound) {
		t.Fatalf("expected locked Part 2 NOT to be written to pstore, Read err = %v", rerr)
	}

	// Unlock Part 2 and fetch again.
	unlocked.Store(true)
	fakeAoC.SetSpec(2015, 1, 2, &aoc.Spec{Year: 2015, Day: 1, Part: 2, Prose: part2Prose})

	got2, fromCache2, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 2)
	if err != nil || fromCache2 || got2 != part2Prose {
		t.Fatalf("unlocked Part 2 = (%q, %v, %v), want (%q, false, nil)", got2, fromCache2, err, part2Prose)
	}

	// Repeat Part 2 and Part 1 reads both come from cache independently.
	got2Cached, fromCache2Again, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 2)
	if err != nil || !fromCache2Again || got2Cached != part2Prose {
		t.Fatalf("cached Part 2 = (%q, %v, %v)", got2Cached, fromCache2Again, err)
	}
	got1Cached, fromCache1Again, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil || !fromCache1Again || got1Cached != part1Prose {
		t.Fatalf("cached Part 1 = (%q, %v, %v)", got1Cached, fromCache1Again, err)
	}
}

func TestManagerSingleflightStampedeAndCancellation(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, fakeAoC, _, mgr := newConfiguredTestSetup(t, now)

	fakeAoC.SetSpec(2015, 2, 1, &aoc.Spec{Year: 2015, Day: 2, Part: 1, Prose: "shared prose"})
	fakeAoC.SetInput(2015, 2, []byte("1x2x3\n"))

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var startedOnce sync.Once
	fakeAoC.fetchSpecFn = func(fctx context.Context, session string, year, day, part int32, next func(context.Context, string, int32, int32, int32) (*aoc.Spec, error)) (*aoc.Spec, error) {
		startedOnce.Do(func() { close(started) })
		select {
		case <-release:
			return next(fctx, session, year, day, part)
		case <-fctx.Done():
			return nil, fctx.Err()
		}
	}

	const waiters = 10
	type result struct {
		prose     string
		fromCache bool
		err       error
	}
	results := make([]result, waiters)
	var wg sync.WaitGroup

	// Waiter 0 uses a cancelable context; waiters 1..9 share the same flight.
	cancelCtx, cancel := context.WithCancel(ctx)
	wg.Add(1)
	go func() {
		defer wg.Done()
		p, fc, err := mgr.GetPuzzleSpec(cancelCtx, 2015, 2, 1)
		results[0] = result{p, fc, err}
	}()

	<-started
	for i := 1; i < waiters; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			p, fc, err := mgr.GetPuzzleSpec(ctx, 2015, 2, 1)
			results[idx] = result{p, fc, err}
		}(i)
	}

	// Give goroutines a moment to register on the flight before canceling waiter 0.
	time.Sleep(20 * time.Millisecond)
	cancel()
	close(release)
	wg.Wait()

	if !errors.Is(results[0].err, context.Canceled) {
		t.Errorf("canceled waiter err = %v, want context.Canceled", results[0].err)
	}
	for i := 1; i < waiters; i++ {
		if results[i].err != nil || results[i].prose != "shared prose" {
			t.Errorf("waiter %d = (%q, %v), want (%q, nil)", i, results[i].prose, results[i].err, "shared prose")
		}
	}
	if got := fakeAoC.SpecCalls(); got != 1 {
		t.Errorf("SpecCalls() during 10-way stampede = %d, want 1", got)
	}

	// Concurrent GetPuzzleInput callers must receive isolated defensive byte slices.
	const inputWaiters = 6
	var inputWG sync.WaitGroup
	inputErrs := make([]error, inputWaiters)
	for i := 0; i < inputWaiters; i++ {
		inputWG.Add(1)
		go func(idx int) {
			defer inputWG.Done()
			b, err := mgr.GetPuzzleInput(ctx, 2015, 2)
			if err != nil {
				inputErrs[idx] = err
				return
			}
			if string(b) != "1x2x3\n" {
				inputErrs[idx] = errors.New("unexpected input content")
				return
			}
			// Mutate local slice to prove no shared backing array race under -race.
			b[0] = byte('A' + idx)
		}(i)
	}
	inputWG.Wait()
	for i, err := range inputErrs {
		if err != nil {
			t.Errorf("input waiter %d err: %v", i, err)
		}
	}
	if got := fakeAoC.InputCalls(); got != 1 {
		t.Errorf("InputCalls() during concurrent input fetch = %d, want 1", got)
	}
}

func TestManager24HourESTEligibilityAndValidation(t *testing.T) {
	ctx := context.Background()
	currentTime := est(t, 2025, 12, 1, 23, 59, 59)

	st := newFaultStore()
	fakeAoC := newHookAoCClient()
	fakeAoC.SetValidSession(testValidToken)
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2025: 0}})
	fakeAoC.SetSpec(2025, 1, 1, &aoc.Spec{Year: 2025, Day: 1, Part: 1, Prose: "day 1 2025"})
	fakeAoC.SetInput(2025, 1, []byte("2025-input\n"))
	gh := newFaultGitHub()

	mgr := NewManager(st, fakeAoC, gh, func() time.Time { return currentTime })
	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Pre-populate pstore to prove 24h buffer is checked BEFORE touching pstore or AoC.
	if err := st.Write(ctx, KeySpec(2025, 1, 1), []byte("prepopulated")); err != nil {
		t.Fatalf("prepopulate spec: %v", err)
	}
	if err := st.Write(ctx, KeyInput(2025, 1), []byte("prepopulated-input")); err != nil {
		t.Fatalf("prepopulate input: %v", err)
	}

	if _, _, err := mgr.GetPuzzleSpec(ctx, 2025, 1, 1); !errors.Is(err, ErrNotYetEligible) {
		t.Errorf("before 24h boundary GetPuzzleSpec err = %v, want ErrNotYetEligible", err)
	}
	if _, err := mgr.GetPuzzleInput(ctx, 2025, 1); !errors.Is(err, ErrNotYetEligible) {
		t.Errorf("before 24h boundary GetPuzzleInput err = %v, want ErrNotYetEligible", err)
	}
	if fakeAoC.SpecCalls() != 0 || fakeAoC.InputCalls() != 0 {
		t.Errorf("ineligible calls triggered AoC fetches: spec=%d input=%d", fakeAoC.SpecCalls(), fakeAoC.InputCalls())
	}

	// Advance to exact 24h boundary: 2025-12-02 00:00:00 EST.
	currentTime = est(t, 2025, 12, 2, 0, 0, 0)
	prose, fromCache, err := mgr.GetPuzzleSpec(ctx, 2025, 1, 1)
	if err != nil || !fromCache || prose != "prepopulated" {
		t.Errorf("at 24h boundary GetPuzzleSpec = (%q, %v, %v)", prose, fromCache, err)
	}
	in, err := mgr.GetPuzzleInput(ctx, 2025, 1)
	if err != nil || string(in) != "prepopulated-input" {
		t.Errorf("at 24h boundary GetPuzzleInput = (%q, %v)", in, err)
	}

	// Invalid coordinate checks.
	invalidCoords := [][3]int32{
		{2014, 1, 1},
		{2024, 26, 1},
		{2025, 13, 1},
		{2024, 1, 3},
	}
	for _, c := range invalidCoords {
		if _, _, err := mgr.GetPuzzleSpec(ctx, c[0], c[1], c[2]); !errors.Is(err, ErrInvalidPuzzleKey) {
			t.Errorf("GetPuzzleSpec(%v) err = %v, want ErrInvalidPuzzleKey", c, err)
		}
	}
	if _, err := mgr.GetPuzzleInput(ctx, 2025, 13); !errors.Is(err, ErrInvalidPuzzleKey) {
		t.Errorf("GetPuzzleInput(2025, 13) err = %v, want ErrInvalidPuzzleKey", err)
	}
}

func TestManagerColdStartBehavior(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	// Pre-cache one spec/input to verify cache hits succeed even on cold start.
	if err := st.Write(ctx, KeySpec(2015, 1, 1), []byte("cached-cold-start")); err != nil {
		t.Fatalf("seed spec: %v", err)
	}
	if err := st.Write(ctx, KeyInput(2015, 1), []byte("cached-cold-input")); err != nil {
		t.Fatalf("seed input: %v", err)
	}

	if err := mgr.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate on empty auth: %v", err)
	}
	snap := mgr.Snapshot()
	if snap.SessionValid {
		t.Errorf("Snapshot().SessionValid = true on cold start, want false")
	}

	status, err := mgr.Status(ctx, false)
	if err != nil {
		t.Fatalf("Status on cold start: %v", err)
	}
	if status.Session.GetState() != pb.SessionState_SESSION_STATE_UNCONFIGURED {
		t.Errorf("Session.State = %v, want UNCONFIGURED", status.Session.GetState())
	}
	if status.NextPuzzle.GetHasNext() || status.NextPuzzle.GetReason() != "session_unconfigured" {
		t.Errorf("NextPuzzle = %+v, want has_next=false reason=session_unconfigured", status.NextPuzzle)
	}

	// Cache hits succeed without AoC or alerts.
	if prose, fc, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 1); err != nil || !fc || prose != "cached-cold-start" {
		t.Errorf("cold start spec hit = (%q, %v, %v)", prose, fc, err)
	}
	if in, err := mgr.GetPuzzleInput(ctx, 2015, 1); err != nil || string(in) != "cached-cold-input" {
		t.Errorf("cold start input hit = (%q, %v)", in, err)
	}

	// Cache misses return ErrSessionUnconfigured without AoC calls or GitHub alert issues.
	if _, _, err := mgr.GetPuzzleSpec(ctx, 2015, 2, 1); !errors.Is(err, ErrSessionUnconfigured) {
		t.Errorf("cold start spec miss err = %v, want ErrSessionUnconfigured", err)
	}
	if _, err := mgr.GetPuzzleInput(ctx, 2015, 2); !errors.Is(err, ErrSessionUnconfigured) {
		t.Errorf("cold start input miss err = %v, want ErrSessionUnconfigured", err)
	}

	if fakeAoC.EventsCalls() != 0 || fakeAoC.SpecCalls() != 0 || fakeAoC.InputCalls() != 0 || fakeAoC.StarsCalls() != 0 {
		t.Errorf("cold start made AoC calls: events=%d spec=%d input=%d stars=%d",
			fakeAoC.EventsCalls(), fakeAoC.SpecCalls(), fakeAoC.InputCalls(), fakeAoC.StarsCalls())
	}
	openIssues, err := gh.ListOpenIssues(ctx)
	if err != nil || len(openIssues) != 0 {
		t.Errorf("cold start opened GitHub issues: %v (err=%v)", openIssues, err)
	}
}

func TestManagerCircuitBreakerTripDeduplicationAndNoLeak(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Token expires upstream -> FetchSpec returns ErrAuthExpired.
	fakeAoC.SetValidSession("rotated-token")
	if _, _, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 1); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("expired FetchSpec err = %v, want ErrSessionExpired", err)
	}
	if mgr.Snapshot().SessionValid {
		t.Errorf("Snapshot().SessionValid = true after breaker trip, want false")
	}

	// Verify persisted cookie state has EXPIRED and cleared session token.
	rawState, err := st.Read(ctx, KeyAuthCookie)
	if err != nil {
		t.Fatalf("read KeyAuthCookie: %v", err)
	}
	var persisted pb.StoredCookieState
	if err := proto.Unmarshal(rawState, &persisted); err != nil {
		t.Fatalf("unmarshal StoredCookieState: %v", err)
	}
	if persisted.GetState() != pb.SessionState_SESSION_STATE_EXPIRED || persisted.GetSession() != "" {
		t.Errorf("persisted cookie = %+v, want EXPIRED with empty session", &persisted)
	}
	if persisted.GetAlertIssueId() == 0 {
		t.Errorf("persisted AlertIssueId = 0, want non-zero")
	}

	// Verify single unlabeled alert issue without cookie leakage.
	openIssues, err := gh.ListOpenIssues(ctx)
	if err != nil || len(openIssues) != 1 {
		t.Fatalf("openIssues = %v (err=%v), want 1 issue", openIssues, err)
	}
	iss := openIssues[0]
	if iss.Title != AlertIssueTitle {
		t.Errorf("issue Title = %q, want %q", iss.Title, AlertIssueTitle)
	}
	if len(iss.Labels) != 0 {
		t.Errorf("issue Labels = %v, want strictly zero labels", iss.Labels)
	}
	if strings.Contains(iss.Body, testValidToken) {
		t.Errorf("issue Body leaked valid cookie token")
	}

	// Subsequent misses must NOT call AoC or open a second alert issue.
	specCallsBefore := fakeAoC.SpecCalls()
	if _, _, err := mgr.GetPuzzleSpec(ctx, 2015, 3, 1); !errors.Is(err, ErrSessionExpired) {
		t.Errorf("post-trip spec miss err = %v, want ErrSessionExpired", err)
	}
	if _, err := mgr.GetPuzzleInput(ctx, 2015, 3); !errors.Is(err, ErrSessionExpired) {
		t.Errorf("post-trip input miss err = %v, want ErrSessionExpired", err)
	}
	if fakeAoC.SpecCalls() != specCallsBefore || fakeAoC.InputCalls() != 0 {
		t.Errorf("post-trip calls still hit AoC: spec=%d (was %d), input=%d",
			fakeAoC.SpecCalls(), specCallsBefore, fakeAoC.InputCalls())
	}

	// Repeated trip via invalid SetCookie must deduplicate and never leak the bad token.
	_, err = mgr.SetCookie(ctx, testBadToken)
	if !errors.Is(err, ErrSessionExpired) {
		t.Errorf("invalid SetCookie err = %v, want ErrSessionExpired", err)
	}
	if strings.Contains(err.Error(), testBadToken) {
		t.Errorf("SetCookie error leaked bad token: %q", err.Error())
	}
	openIssues, _ = gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Errorf("openIssues count after repeated invalid SetCookie = %d, want 1", len(openIssues))
	}
	if strings.Contains(openIssues[0].Body, testBadToken) {
		t.Errorf("issue Body leaked bad token")
	}

	// Pre-existing open alert issue (when local state has AlertIssueId == 0) is adopted, not duplicated.
	st2 := newFaultStore()
	fakeAoC2 := newHookAoCClient()
	fakeAoC2.SetValidSession("other-valid-token")
	gh2 := newFaultGitHub()
	existingID, _ := gh2.CreateIssue(ctx, github.CreateIssueRequest{Title: AlertIssueTitle, Body: "existing"})
	mgr2 := NewManager(st2, fakeAoC2, gh2, func() time.Time { return now })
	if _, err := mgr2.SetCookie(ctx, testBadToken); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("mgr2 invalid SetCookie err = %v, want ErrSessionExpired", err)
	}
	if gh2.createCalls.Load() != 1 { // only the manual CreateIssue above
		t.Errorf("createCalls = %d, want 1 (should adopt existing open issue)", gh2.createCalls.Load())
	}
	st2Raw, _ := st2.Read(ctx, KeyAuthCookie)
	var st2Cookie pb.StoredCookieState
	_ = proto.Unmarshal(st2Raw, &st2Cookie)
	if st2Cookie.GetAlertIssueId() != existingID {
		t.Errorf("adopted AlertIssueId = %d, want %d", st2Cookie.GetAlertIssueId(), existingID)
	}

	// GitHub outage during trip must NOT revert breaker state.
	st3 := newFaultStore()
	fakeAoC3 := newHookAoCClient()
	fakeAoC3.SetValidSession("other-valid-token")
	gh3 := newFaultGitHub()
	gh3.setErrors(nil, errors.New("github unavailable"), errors.New("github unavailable"), nil)
	mgr3 := NewManager(st3, fakeAoC3, gh3, func() time.Time { return now })
	if _, err := mgr3.SetCookie(ctx, testBadToken); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("mgr3 invalid SetCookie err = %v, want ErrSessionExpired", err)
	}
	if mgr3.Snapshot().SessionValid {
		t.Errorf("mgr3 SessionValid = true despite breaker trip")
	}
	status3, err := mgr3.Status(ctx, false)
	if err != nil || status3.Session.GetState() != pb.SessionState_SESSION_STATE_EXPIRED {
		t.Errorf("mgr3 Status = (%+v, %v), want EXPIRED", status3, err)
	}
}

func TestManagerSetCookieRecoveryAndLazyStarSync(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	// Empty/whitespace cookie -> ErrInvalidCookieArg without AoC call.
	if _, err := mgr.SetCookie(ctx, "   \t\n "); !errors.Is(err, ErrInvalidCookieArg) {
		t.Fatalf("blank SetCookie err = %v, want ErrInvalidCookieArg", err)
	}
	if fakeAoC.EventsCalls() != 0 {
		t.Fatalf("blank SetCookie contacted AoC")
	}

	// Configure multi-year events: 2015 has 0 stars, 2016 has 4 stars, 2017 has 0 stars.
	fakeAoC.SetEvents(&aoc.EventSummary{
		YearStars: map[int32]int32{
			2015: 0,
			2016: 4,
			2017: 0,
		},
	})
	fakeAoC.SetStars(2016, &aoc.StarCalendar{
		Year:  2016,
		Stars: map[int32]int32{1: 2, 2: 2},
	})

	// First trip via invalid cookie to open alert issue.
	if _, err := mgr.SetCookie(ctx, testBadToken); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("invalid SetCookie err = %v, want ErrSessionExpired", err)
	}
	openIssues, _ := gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Fatalf("expected 1 open alert issue, got %d", len(openIssues))
	}
	alertID := openIssues[0].Number

	// Transient 429 error during SetCookie must NOT corrupt EXPIRED state or clear alert.
	fakeAoC.SetError(aoc.ErrRateLimited)
	if _, err := mgr.SetCookie(ctx, testValidToken); !errors.Is(err, aoc.ErrRateLimited) {
		t.Fatalf("transient SetCookie err = %v, want ErrRateLimited", err)
	}
	fakeAoC.SetError(nil)
	if mgr.Snapshot().SessionValid {
		t.Errorf("transient SetCookie flipped SessionValid=true")
	}

	// Recover with valid cookie (with surrounding whitespace trimmed).
	starsBefore := fakeAoC.StarsCalls()
	outcome, err := mgr.SetCookie(ctx, "  "+testValidToken+"\n")
	if err != nil {
		t.Fatalf("recovery SetCookie: %v", err)
	}
	if outcome.Session.GetState() != pb.SessionState_SESSION_STATE_VALID {
		t.Errorf("Session.State = %v, want VALID", outcome.Session.GetState())
	}
	if outcome.ClosedAlertIssueID != alertID {
		t.Errorf("ClosedAlertIssueID = %d, want %d", outcome.ClosedAlertIssueID, alertID)
	}
	if outcome.Warning != "" {
		t.Errorf("unexpected Warning = %q", outcome.Warning)
	}
	if !mgr.Snapshot().SessionValid {
		t.Errorf("Snapshot().SessionValid = false after recovery")
	}
	openIssues, _ = gh.ListOpenIssues(ctx)
	if len(openIssues) != 0 {
		t.Errorf("alert issue was not auto-closed: %v", openIssues)
	}

	// 0-star years (2015, 2017) must NOT trigger FetchStars; only 2016 should fetch.
	if got := fakeAoC.StarsCalls() - starsBefore; got != 1 {
		t.Errorf("StarsCalls during recovery = %d, want 1 (0-star years skipped)", got)
	}
	if outcome.Stars.GetTotalStars() != 4 {
		t.Errorf("Stars.TotalStars = %d, want 4", outcome.Stars.GetTotalStars())
	}

	// Verify 2015 all-zero calendar was persisted to pstore.
	raw2015, err := st.Read(ctx, KeyCalendar(2015))
	if err != nil {
		t.Fatalf("read 2015 calendar: %v", err)
	}
	var cal2015 pb.StoredStarCalendar
	if err := proto.Unmarshal(raw2015, &cal2015); err != nil {
		t.Fatalf("unmarshal 2015 calendar: %v", err)
	}
	if len(cal2015.GetDayStars()) != 25 || cal2015.GetTotalStars() != 0 {
		t.Errorf("2015 zero calendar = %+v, want 25 days and 0 stars", &cal2015)
	}

	// Delta-only sync: unchanged star totals trigger ZERO FetchStars calls.
	starsBefore = fakeAoC.StarsCalls()
	if _, err := mgr.Status(ctx, true); err != nil {
		t.Fatalf("Status(forceSync=true) unchanged: %v", err)
	}
	if got := fakeAoC.StarsCalls() - starsBefore; got != 0 {
		t.Errorf("unchanged forceSync made %d FetchStars calls, want 0", got)
	}

	// Delta-only sync: changing 2016 total triggers 1 FetchStars call for 2016 only.
	fakeAoC.SetEvents(&aoc.EventSummary{
		YearStars: map[int32]int32{
			2015: 0,
			2016: 5,
			2017: 0,
		},
	})
	fakeAoC.SetStars(2016, &aoc.StarCalendar{
		Year:  2016,
		Stars: map[int32]int32{1: 2, 2: 2, 3: 1},
	})
	starsBefore = fakeAoC.StarsCalls()
	stDelta, err := mgr.Status(ctx, true)
	if err != nil {
		t.Fatalf("Status(forceSync=true) delta: %v", err)
	}
	if got := fakeAoC.StarsCalls() - starsBefore; got != 1 {
		t.Errorf("delta forceSync made %d FetchStars calls, want 1", got)
	}
	if stDelta.Stars.GetTotalStars() != 5 {
		t.Errorf("delta TotalStars = %d, want 5", stDelta.Stars.GetTotalStars())
	}

	// Already-closed alert issue and transient githubridge close failure handling.
	// 1) Already-closed alert issue -> clean no-op, no warning.
	gh.CreateIssue(ctx, github.CreateIssueRequest{Title: AlertIssueTitle, Body: "manual"})
	fakeAoC.SetValidSession("force-expire")
	_, _ = mgr.SetCookie(ctx, testBadToken)
	openIssues, _ = gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Fatalf("expected 1 open alert issue, got %d", len(openIssues))
	}
	_ = gh.CloseIssue(ctx, openIssues[0].Number)
	fakeAoC.SetValidSession(testValidToken)
	outcomeClosed, err := mgr.SetCookie(ctx, testValidToken)
	if err != nil {
		t.Fatalf("SetCookie with already-closed alert: %v", err)
	}
	if outcomeClosed.Warning != "" {
		t.Errorf("already-closed alert produced unexpected Warning: %q", outcomeClosed.Warning)
	}

	// 2) Transient githubridge error during alert closure -> SessionValid=true + non-empty Warning.
	fakeAoC.SetValidSession("force-expire-2")
	_, _ = mgr.SetCookie(ctx, testBadToken)
	fakeAoC.SetValidSession(testValidToken)
	gh.setErrors(nil, nil, nil, errors.New("githubridge timeout"))
	outcomeWarn, err := mgr.SetCookie(ctx, testValidToken)
	if err != nil {
		t.Fatalf("SetCookie with transient githubridge close error: %v", err)
	}
	if outcomeWarn.Session.GetState() != pb.SessionState_SESSION_STATE_VALID || !mgr.Snapshot().SessionValid {
		t.Errorf("Session should be VALID despite githubridge close failure")
	}
	if outcomeWarn.Warning == "" {
		t.Errorf("expected non-empty Warning on githubridge close failure")
	}
}

func TestManagerFetchStarsAuthExpiredTripsBreaker(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 2}})
	fakeAoC.fetchStarsFn = func(ctx context.Context, session string, year int32, next func(context.Context, string, int32) (*aoc.StarCalendar, error)) (*aoc.StarCalendar, error) {
		return nil, aoc.ErrAuthExpired
	}

	if _, err := mgr.SetCookie(ctx, testValidToken); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("SetCookie when FetchStars returns ErrAuthExpired = %v, want ErrSessionExpired", err)
	}
	if mgr.Snapshot().SessionValid {
		t.Errorf("SessionValid = true after FetchStars ErrAuthExpired")
	}
	openIssues, _ := gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 || openIssues[0].Title != AlertIssueTitle {
		t.Errorf("expected 1 alert issue after FetchStars ErrAuthExpired, got %v", openIssues)
	}
}

func TestManagerStatusSelectorStuckAndFailClosedStorage(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2015, 12, 3, 12, 0, 0) // Only 2015 days 1 and 2 eligible.
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	// Seed valid cookie, calendar with Day 1 solved (2 stars), and Day 2 Part 1 stuck -> all_solved_or_parked.
	cookieBytes, _ := proto.Marshal(&pb.StoredCookieState{
		Session:       testValidToken,
		State:         pb.SessionState_SESSION_STATE_VALID,
		UpdatedAtUnix: now.Unix(),
	})
	_ = st.Write(ctx, KeyAuthCookie, cookieBytes)
	calBytes, _ := proto.Marshal(&pb.StoredStarCalendar{
		Year:           2015,
		DayStars:       map[int32]int32{1: 2, 2: 0},
		TotalStars:     2,
		LastSyncedUnix: now.Unix(),
	})
	_ = st.Write(ctx, KeyCalendar(2015), calBytes)
	stuckBytes, _ := proto.Marshal(&pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 2, 1): {Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}},
		},
	})
	_ = st.Write(ctx, KeyStuck, stuckBytes)

	status, err := mgr.Status(ctx, false)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if fakeAoC.EventsCalls() != 0 {
		t.Errorf("Status(forceSync=false) with synced cache called FetchEvents %d times, want 0", fakeAoC.EventsCalls())
	}
	if status.NextPuzzle.GetHasNext() || status.NextPuzzle.GetReason() != "all_solved_or_parked" {
		t.Errorf("NextPuzzle = %+v, want has_next=false reason=all_solved_or_parked", status.NextPuzzle)
	}

	// Removing stuck entry makes 2015-2-1 eligible.
	_ = st.Delete(ctx, KeyStuck)
	mgrUnstuck := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	statusUnstuck, err := mgrUnstuck.Status(ctx, false)
	if err != nil {
		t.Fatalf("Status unstuck: %v", err)
	}
	if !statusUnstuck.NextPuzzle.GetHasNext() ||
		statusUnstuck.NextPuzzle.GetPuzzle().GetYear() != 2015 ||
		statusUnstuck.NextPuzzle.GetPuzzle().GetDay() != 2 ||
		statusUnstuck.NextPuzzle.GetPuzzle().GetPart() != 1 {
		t.Errorf("NextPuzzle = %+v, want 2015-2-1", statusUnstuck.NextPuzzle)
	}

	// Snapshot must never touch pstore even if pstore fails every operation.
	st.setReadErr(errors.New("pstore down"))
	st.setWriteErr(errors.New("pstore down"))
	st.setGetKeysErr(errors.New("pstore down"))
	snap := mgrUnstuck.Snapshot()
	if !snap.SessionValid || snap.YearStars[2015] != 2 {
		t.Errorf("Snapshot = %+v, want SessionValid=true 2015:2", snap)
	}

	// Resilient startup hydration vs fail-closed RPCs when pstore is unavailable.
	badStore := newFaultStore()
	badStore.setReadErr(errors.New("pstore unreachable"))
	badStore.setWriteErr(errors.New("pstore unreachable"))
	badStore.setGetKeysErr(errors.New("pstore unreachable"))
	degradedMgr := NewManager(badStore, fakeAoC, gh, func() time.Time { return now })

	if err := degradedMgr.Hydrate(ctx); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("Hydrate on unavailable pstore = %v, want ErrStorageUnavailable", err)
	}

	degradedStatus, err := degradedMgr.Status(ctx, false)
	if err != nil {
		t.Fatalf("Status(forceSync=false) on unavailable pstore should be resilient, got err: %v", err)
	}
	if degradedStatus.Session.GetState() != pb.SessionState_SESSION_STATE_UNCONFIGURED ||
		degradedStatus.NextPuzzle.GetReason() != "storage_unavailable" {
		t.Errorf("degradedStatus = %+v, want UNCONFIGURED / storage_unavailable", degradedStatus)
	}

	if _, err := degradedMgr.Status(ctx, true); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("Status(forceSync=true) on unavailable pstore = %v, want ErrStorageUnavailable", err)
	}
	if _, _, err := degradedMgr.GetPuzzleSpec(ctx, 2015, 1, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("GetPuzzleSpec on unavailable pstore = %v, want ErrStorageUnavailable", err)
	}
	if _, err := degradedMgr.GetPuzzleInput(ctx, 2015, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("GetPuzzleInput on unavailable pstore = %v, want ErrStorageUnavailable", err)
	}
	if _, err := degradedMgr.SetCookie(ctx, testValidToken); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("SetCookie on unavailable pstore = %v, want ErrStorageUnavailable", err)
	}

	// Write failure on spec/input must fail closed (never returning uncached data silently).
	writeFailStore := newFaultStore()
	mgrWriteFail := NewManager(writeFailStore, fakeAoC, gh, func() time.Time { return now })
	if _, err := mgrWriteFail.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}
	fakeAoC.SetSpec(2015, 1, 1, &aoc.Spec{Year: 2015, Day: 1, Part: 1, Prose: "prose"})
	fakeAoC.SetInput(2015, 1, []byte("input"))
	writeFailStore.setKeyWriteErr(KeySpec(2015, 1, 1), errors.New("write refused"))
	writeFailStore.setKeyWriteErr(KeyInput(2015, 1), errors.New("write refused"))

	if _, _, err := mgrWriteFail.GetPuzzleSpec(ctx, 2015, 1, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("GetPuzzleSpec on pstore write failure = %v, want ErrStorageUnavailable", err)
	}
	if _, err := mgrWriteFail.GetPuzzleInput(ctx, 2015, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Errorf("GetPuzzleInput on pstore write failure = %v, want ErrStorageUnavailable", err)
	}
}

func TestManagerConcurrentBreakerTripsOpenSingleIssue(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Simulate simultaneous ErrAuthExpired across distinct keys before any call finishes.
	fakeAoC.SetValidSession("rotated-token")
	gate := make(chan struct{})
	var arrived atomic.Int32
	allArrived := make(chan struct{})
	fakeAoC.fetchSpecFn = func(fctx context.Context, session string, year, day, part int32, next func(context.Context, string, int32, int32, int32) (*aoc.Spec, error)) (*aoc.Spec, error) {
		if arrived.Add(1) == 4 {
			close(allArrived)
		}
		<-gate
		return next(fctx, session, year, day, part)
	}

	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _, errs[idx] = mgr.GetPuzzleSpec(ctx, 2015, int32(idx+1), 1)
		}(i)
	}
	<-allArrived
	close(gate)
	wg.Wait()

	for i, err := range errs {
		if !errors.Is(err, ErrSessionExpired) {
			t.Errorf("concurrent trip %d err = %v, want ErrSessionExpired", i, err)
		}
	}
	openIssues, err := gh.ListOpenIssues(ctx)
	if err != nil || len(openIssues) != 1 {
		t.Errorf("expected 1 deduplicated alert issue, got %v (err=%v)", openIssues, err)
	}
}

func TestManagerStatusUnsyncedTriggersCoalescedSync(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, _ := newConfiguredTestSetup(t, now)

	// Persist a valid cookie directly without any cached calendars.
	cookieBytes, _ := proto.Marshal(&pb.StoredCookieState{
		Session:       testValidToken,
		State:         pb.SessionState_SESSION_STATE_VALID,
		UpdatedAtUnix: now.Unix(),
	})
	_ = st.Write(ctx, KeyAuthCookie, cookieBytes)

	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 2}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2}})

	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	fakeAoC.fetchEventsFn = func(fctx context.Context, session string, next func(context.Context, string) (*aoc.EventSummary, error)) (*aoc.EventSummary, error) {
		once.Do(func() { close(started) })
		<-release
		return next(fctx, session)
	}

	mgr := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	var wg sync.WaitGroup
	statuses := make([]*VaultStatus, 4)
	errs := make([]error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			statuses[idx], errs[idx] = mgr.Status(ctx, false)
		}(i)
	}
	<-started
	close(release)
	wg.Wait()

	for i := range statuses {
		if errs[i] != nil {
			t.Fatalf("Status[%d] err: %v", i, errs[i])
		}
		if statuses[i].Stars.GetTotalStars() != 2 {
			t.Errorf("Status[%d].Stars.TotalStars = %d, want 2", i, statuses[i].Stars.GetTotalStars())
		}
	}
	if fakeAoC.EventsCalls() != 1 || fakeAoC.StarsCalls() != 1 {
		t.Errorf("expected coalesced 1 Events + 1 Stars call, got events=%d stars=%d",
			fakeAoC.EventsCalls(), fakeAoC.StarsCalls())
	}
}

func TestManagerNextEligiblePuzzleAndInitialSync(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)

	// 1. Unconfigured session.
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)
	key, state, reason, err := mgr.NextEligiblePuzzle(ctx)
	if err != nil {
		t.Fatalf("NextEligiblePuzzle(unconfigured) err = %v", err)
	}
	if key != nil || state != pb.SessionState_SESSION_STATE_UNCONFIGURED || reason != "session_unconfigured" {
		t.Fatalf("NextEligiblePuzzle(unconfigured) = (%v, %v, %q), want (nil, UNCONFIGURED, session_unconfigured)", key, state, reason)
	}

	// 2. Expired session.
	expiredBytes, _ := proto.Marshal(&pb.StoredCookieState{
		State:         pb.SessionState_SESSION_STATE_EXPIRED,
		UpdatedAtUnix: now.Unix(),
	})
	_ = st.Write(ctx, KeyAuthCookie, expiredBytes)
	mgrExpired := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	key, state, reason, err = mgrExpired.NextEligiblePuzzle(ctx)
	if err != nil {
		t.Fatalf("NextEligiblePuzzle(expired) err = %v", err)
	}
	if key != nil || state != pb.SessionState_SESSION_STATE_EXPIRED || reason != "session_expired" {
		t.Fatalf("NextEligiblePuzzle(expired) = (%v, %v, %q), want (nil, EXPIRED, session_expired)", key, state, reason)
	}

	// 3. Valid session with unsynced calendars triggers initial coalesced sync.
	st3, fakeAoC3, gh3, _ := newConfiguredTestSetup(t, now)
	validBytes, _ := proto.Marshal(&pb.StoredCookieState{
		Session:       testValidToken,
		State:         pb.SessionState_SESSION_STATE_VALID,
		UpdatedAtUnix: now.Unix(),
	})
	_ = st3.Write(ctx, KeyAuthCookie, validBytes)
	fakeAoC3.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 2}})
	fakeAoC3.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2}})

	mgr3 := NewManager(st3, fakeAoC3, gh3, func() time.Time { return now })
	key, state, reason, err = mgr3.NextEligiblePuzzle(ctx)
	if err != nil {
		t.Fatalf("NextEligiblePuzzle(valid unsynced) err = %v", err)
	}
	if state != pb.SessionState_SESSION_STATE_VALID || reason != "eligible" {
		t.Fatalf("state/reason = (%v, %q), want (VALID, eligible)", state, reason)
	}
	if key.GetYear() != 2015 || key.GetDay() != 2 || key.GetPart() != 1 {
		t.Fatalf("NextEligiblePuzzle() = %v, want 2015-2-1", key)
	}
	if fakeAoC3.EventsCalls() != 1 || fakeAoC3.StarsCalls() != 1 {
		t.Fatalf("expected 1 FetchEvents and 1 FetchStars, got %d / %d", fakeAoC3.EventsCalls(), fakeAoC3.StarsCalls())
	}

	// Calling again when LastSyncedUnix > 0 must NOT re-call FetchEvents.
	key, state, reason, err = mgr3.NextEligiblePuzzle(ctx)
	if err != nil {
		t.Fatalf("NextEligiblePuzzle(already synced) err = %v", err)
	}
	if fakeAoC3.EventsCalls() != 1 {
		t.Fatalf("expected FetchEvents calls to stay 1, got %d", fakeAoC3.EventsCalls())
	}
	if key.GetYear() != 2015 || key.GetDay() != 2 || key.GetPart() != 1 || state != pb.SessionState_SESSION_STATE_VALID || reason != "eligible" {
		t.Fatalf("unexpected second result: (%v, %v, %q)", key, state, reason)
	}

	// 4. Initial sync hitting ErrAuthExpired trips circuit breaker and returns SESSION_STATE_EXPIRED.
	st4, fakeAoC4, gh4, _ := newConfiguredTestSetup(t, now)
	_ = st4.Write(ctx, KeyAuthCookie, validBytes)
	fakeAoC4.SetValidSession("different-token")
	mgr4 := NewManager(st4, fakeAoC4, gh4, func() time.Time { return now })
	key, state, reason, err = mgr4.NextEligiblePuzzle(ctx)
	if err != nil {
		t.Fatalf("NextEligiblePuzzle(auth expired sync) err = %v", err)
	}
	if key != nil || state != pb.SessionState_SESSION_STATE_EXPIRED || reason != "session_expired" {
		t.Fatalf("NextEligiblePuzzle(auth expired sync) = (%v, %v, %q), want (nil, EXPIRED, session_expired)", key, state, reason)
	}
	openIssues, _ := gh4.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Fatalf("expected circuit breaker alert issue, got %v", openIssues)
	}
}

func TestManagerIsPuzzleSolvedAndRecordSolvedStar(t *testing.T) {
	ctx := context.Background()
	cur := est(t, 2024, 12, 10, 12, 0, 0)
	st := newFaultStore()
	fakeAoC := newHookAoCClient()
	fakeAoC.SetValidSession(testValidToken)
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	gh := newFaultGitHub()
	mgr := NewManager(st, fakeAoC, gh, func() time.Time { return cur })

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Invalid coordinates and absent stars return false.
	if mgr.IsPuzzleSolved(2015, 1, 0) || mgr.IsPuzzleSolved(2014, 1, 1) || mgr.IsPuzzleSolved(2025, 25, 1) {
		t.Fatal("expected false for invalid coordinates")
	}
	if mgr.IsPuzzleSolved(2015, 1, 1) || mgr.IsPuzzleSolved(2015, 1, 2) {
		t.Fatal("expected false before stars are recorded")
	}

	// Invalid key rejected by RecordSolvedStar.
	if err := mgr.RecordSolvedStar(ctx, 2015, 0, 1); !errors.Is(err, ErrInvalidPuzzleKey) {
		t.Fatalf("RecordSolvedStar(invalid) err = %v, want ErrInvalidPuzzleKey", err)
	}

	// Record Part 1: updates Snapshot, IsPuzzleSolved, NextEligiblePuzzle, and pstore.
	cur = cur.Add(10 * time.Second)
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar(2015, 1, 1): %v", err)
	}
	if !mgr.IsPuzzleSolved(2015, 1, 1) || mgr.IsPuzzleSolved(2015, 1, 2) {
		t.Fatalf("after Part 1: solved(1)=%v solved(2)=%v, want true/false", mgr.IsPuzzleSolved(2015, 1, 1), mgr.IsPuzzleSolved(2015, 1, 2))
	}
	if snap := mgr.Snapshot(); snap.YearStars[2015] != 1 {
		t.Fatalf("Snapshot().YearStars[2015] = %d, want 1", snap.YearStars[2015])
	}
	nextKey, _, _, err := mgr.NextEligiblePuzzle(ctx)
	if err != nil || nextKey.GetYear() != 2015 || nextKey.GetDay() != 1 || nextKey.GetPart() != 2 {
		t.Fatalf("NextEligiblePuzzle after Part 1 = (%v, %v), want 2015-1-2", nextKey, err)
	}

	// Record Part 2: updates TotalStars, LastSyncedUnix, and advances NextEligiblePuzzle to Day 2 Part 1.
	cur = cur.Add(10 * time.Second)
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 2); err != nil {
		t.Fatalf("RecordSolvedStar(2015, 1, 2): %v", err)
	}
	if !mgr.IsPuzzleSolved(2015, 1, 1) || !mgr.IsPuzzleSolved(2015, 1, 2) {
		t.Fatal("expected both Part 1 and Part 2 solved")
	}
	if snap := mgr.Snapshot(); snap.YearStars[2015] != 2 {
		t.Fatalf("Snapshot().YearStars[2015] = %d, want 2", snap.YearStars[2015])
	}
	nextKey, _, _, err = mgr.NextEligiblePuzzle(ctx)
	if err != nil || nextKey.GetYear() != 2015 || nextKey.GetDay() != 2 || nextKey.GetPart() != 1 {
		t.Fatalf("NextEligiblePuzzle after Part 2 = (%v, %v), want 2015-2-1", nextKey, err)
	}

	// Never downgrades an already-earned 2-star day when recording Part 1 again.
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar(downgrade check): %v", err)
	}
	if !mgr.IsPuzzleSolved(2015, 1, 2) || mgr.Snapshot().YearStars[2015] != 2 {
		t.Fatal("RecordSolvedStar downgraded existing 2 stars")
	}

	// Verify persistence across restart via fresh Manager.Hydrate.
	restarted := NewManager(st, fakeAoC, gh, func() time.Time { return cur })
	if err := restarted.Hydrate(ctx); err != nil {
		t.Fatalf("restarted.Hydrate: %v", err)
	}
	if !restarted.IsPuzzleSolved(2015, 1, 2) || restarted.Snapshot().YearStars[2015] != 2 {
		t.Fatalf("restarted state = solved:%v stars:%d, want true / 2",
			restarted.IsPuzzleSolved(2015, 1, 2), restarted.Snapshot().YearStars[2015])
	}
	status, err := restarted.Status(ctx, false)
	if err != nil || status.Stars.GetLastSyncedUnix() != cur.Unix() {
		t.Fatalf("restarted Status LastSyncedUnix = %d, want %d (err=%v)", status.Stars.GetLastSyncedUnix(), cur.Unix(), err)
	}

	// Storage write failure leaves in-memory state uncorrupted.
	st.setKeyWriteErr(KeyCalendar(2015), errors.New("disk full"))
	if err := mgr.RecordSolvedStar(ctx, 2015, 2, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Fatalf("RecordSolvedStar(write err) = %v, want ErrStorageUnavailable", err)
	}
	if mgr.IsPuzzleSolved(2015, 2, 1) || mgr.Snapshot().YearStars[2015] != 2 {
		t.Fatal("in-memory calendar mutated despite pstore write error")
	}
}

func TestManagerResyncYear(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)

	// Invalid year & unconfigured session.
	if err := mgr.ResyncYear(ctx, 2014); !errors.Is(err, ErrInvalidPuzzleKey) {
		t.Fatalf("ResyncYear(2014) err = %v, want ErrInvalidPuzzleKey", err)
	}
	if err := mgr.ResyncYear(ctx, 2015); !errors.Is(err, ErrSessionUnconfigured) {
		t.Fatalf("ResyncYear(unconfigured) err = %v, want ErrSessionUnconfigured", err)
	}

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	fakeAoC.SetStars(2015, &aoc.StarCalendar{
		Year:  2015,
		Stars: map[int32]int32{1: 2, 2: 1},
	})
	if err := mgr.ResyncYear(ctx, 2015); err != nil {
		t.Fatalf("ResyncYear(2015): %v", err)
	}
	if !mgr.IsPuzzleSolved(2015, 1, 2) || !mgr.IsPuzzleSolved(2015, 2, 1) || mgr.IsPuzzleSolved(2015, 2, 2) {
		t.Fatal("unexpected solved state after ResyncYear")
	}
	if snap := mgr.Snapshot(); snap.YearStars[2015] != 3 {
		t.Fatalf("Snapshot().YearStars[2015] = %d, want 3", snap.YearStars[2015])
	}

	// Verify persisted to pstore.
	restarted := NewManager(st, fakeAoC, gh, func() time.Time { return now })
	if err := restarted.Hydrate(ctx); err != nil {
		t.Fatalf("restarted.Hydrate: %v", err)
	}
	if restarted.Snapshot().YearStars[2015] != 3 {
		t.Fatalf("restarted Snapshot().YearStars[2015] = %d, want 3", restarted.Snapshot().YearStars[2015])
	}

	// ErrAuthExpired trips circuit breaker and returns ErrSessionExpired.
	fakeAoC.SetValidSession("rotated-token")
	if err := mgr.ResyncYear(ctx, 2015); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("ResyncYear(auth expired) err = %v, want ErrSessionExpired", err)
	}
	if mgr.Snapshot().SessionValid {
		t.Fatal("expected circuit breaker to mark session invalid")
	}
	openIssues, _ := gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Fatalf("expected 1 alert issue, got %v", openIssues)
	}
}

func TestManagerSubmitAnswerAndCircuitBreaker(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)

	// Case 1: Validation, unconfigured check, success path, and ErrAuthExpired error trip.
	st, fakeAoC, gh, mgr := newConfiguredTestSetup(t, now)
	if _, err := mgr.SubmitAnswer(ctx, 2015, 1, 3, "42"); !errors.Is(err, ErrInvalidPuzzleKey) {
		t.Fatalf("SubmitAnswer(invalid part) err = %v, want ErrInvalidPuzzleKey", err)
	}
	if _, err := mgr.SubmitAnswer(ctx, 2015, 1, 1, "42"); !errors.Is(err, ErrSessionUnconfigured) {
		t.Fatalf("SubmitAnswer(unconfigured) err = %v, want ErrSessionUnconfigured", err)
	}

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}
	fakeAoC.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{
		Outcome:    aoc.OutcomeCorrect,
		RawMessage: "That's the right answer!",
	})
	res, err := mgr.SubmitAnswer(ctx, 2015, 1, 1, "42")
	if err != nil {
		t.Fatalf("SubmitAnswer(valid): %v", err)
	}
	if res.Outcome != aoc.OutcomeCorrect {
		t.Fatalf("SubmitAnswer Outcome = %v, want OutcomeCorrect", res.Outcome)
	}

	// Trip breaker via aoc.ErrAuthExpired error.
	fakeAoC.SetValidSession("other-token")
	if _, err := mgr.SubmitAnswer(ctx, 2015, 1, 1, "42"); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("SubmitAnswer(ErrAuthExpired) err = %v, want ErrSessionExpired", err)
	}
	if mgr.Snapshot().SessionValid {
		t.Fatal("expected circuit breaker to invalidate session on ErrAuthExpired")
	}
	openIssues, _ := gh.ListOpenIssues(ctx)
	if len(openIssues) != 1 {
		t.Fatalf("expected 1 alert issue after ErrAuthExpired, got %v", openIssues)
	}
	_ = st

	// Case 2: Trip breaker via OutcomeAuthExpired in non-nil SubmitResult with nil error.
	st2, fakeAoC2, gh2, mgr2 := newConfiguredTestSetup(t, now)
	if _, err := mgr2.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie 2: %v", err)
	}
	fakeAoC2.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{
		Outcome:    aoc.OutcomeAuthExpired,
		RawMessage: "Please log in",
	})
	if _, err := mgr2.SubmitAnswer(ctx, 2015, 1, 1, "42"); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("SubmitAnswer(OutcomeAuthExpired) err = %v, want ErrSessionExpired", err)
	}
	if mgr2.Snapshot().SessionValid {
		t.Fatal("expected circuit breaker to invalidate session on OutcomeAuthExpired")
	}
	openIssues2, _ := gh2.ListOpenIssues(ctx)
	if len(openIssues2) != 1 {
		t.Fatalf("expected 1 alert issue after OutcomeAuthExpired, got %v", openIssues2)
	}
	rawCookie, err := st2.Read(ctx, KeyAuthCookie)
	if err != nil {
		t.Fatalf("Read cookie state: %v", err)
	}
	var stored pb.StoredCookieState
	_ = proto.Unmarshal(rawCookie, &stored)
	if stored.GetState() != pb.SessionState_SESSION_STATE_EXPIRED {
		t.Fatalf("persisted cookie state = %v, want EXPIRED", stored.GetState())
	}
}

func TestManagerPart1ToPart2UnlockAfterRecordSolvedStar(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, fakeAoC, _, mgr := newConfiguredTestSetup(t, now)

	part2Prose := "## Part Two\n\nUnlocked Part 2 prose."
	var unlocked atomic.Bool
	fakeAoC.fetchSpecFn = func(fctx context.Context, session string, year, day, part int32, next func(context.Context, string, int32, int32, int32) (*aoc.Spec, error)) (*aoc.Spec, error) {
		if part == 2 && !unlocked.Load() {
			return nil, aoc.ErrPart2Locked
		}
		return next(fctx, session, year, day, part)
	}

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Initially Part 2 is locked and ErrPart2Locked must not be cached in pstore.
	if _, _, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 2); !errors.Is(err, ErrPart2Locked) {
		t.Fatalf("locked GetPuzzleSpec(2015, 1, 2) err = %v, want ErrPart2Locked", err)
	}
	if _, rerr := st.Read(ctx, KeySpec(2015, 1, 2)); !errors.Is(rerr, store.ErrNotFound) {
		t.Fatalf("locked Part 2 cached unexpectedly: %v", rerr)
	}

	// Record Part 1 solved and unlock Part 2 on AoC.
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar: %v", err)
	}
	unlocked.Store(true)
	fakeAoC.SetSpec(2015, 1, 2, &aoc.Spec{Year: 2015, Day: 1, Part: 2, Prose: part2Prose})

	nextKey, _, _, err := mgr.NextEligiblePuzzle(ctx)
	if err != nil || nextKey.GetYear() != 2015 || nextKey.GetDay() != 1 || nextKey.GetPart() != 2 {
		t.Fatalf("NextEligiblePuzzle = (%v, %v), want 2015-1-2", nextKey, err)
	}

	got2, fromCache, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 2)
	if err != nil || fromCache || got2 != part2Prose {
		t.Fatalf("unlocked GetPuzzleSpec = (%q, %v, %v), want (%q, false, nil)", got2, fromCache, err, part2Prose)
	}

	// Subsequent call hits write-once cache.
	got2Cached, fromCache2, err := mgr.GetPuzzleSpec(ctx, 2015, 1, 2)
	if err != nil || !fromCache2 || got2Cached != part2Prose {
		t.Fatalf("cached GetPuzzleSpec = (%q, %v, %v), want (%q, true, nil)", got2Cached, fromCache2, err, part2Prose)
	}
}

func TestManagerParkPuzzlePersistenceHydrateAndSnapshot(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, _, _, mgr := newConfiguredTestSetup(t, now)

	// Validation errors.
	invalidEntries := []*pb.StuckEntry{
		nil,
		{IssueId: 10},
		{Puzzle: &pb.PuzzleKey{Year: 2014, Day: 1, Part: 1}, IssueId: 11, Reason: "timeout"},
		{Puzzle: &pb.PuzzleKey{Year: 2025, Day: 13, Part: 1}, IssueId: 12, Reason: "timeout"},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 3}, IssueId: 13, Reason: "timeout"},
	}
	for i, entry := range invalidEntries {
		if err := mgr.ParkPuzzle(ctx, entry); !errors.Is(err, ErrInvalidPuzzleKey) {
			t.Fatalf("invalidEntries[%d] ParkPuzzle err = %v, want ErrInvalidPuzzleKey", i, err)
		}
	}

	// Nil store returns ErrStorageUnavailable.
	nilStoreMgr := NewManager(nil, nil, nil, func() time.Time { return now })
	if err := nilStoreMgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		IssueId: 100,
		Reason:  "timeout",
	}); !errors.Is(err, ErrStorageUnavailable) {
		t.Fatalf("nil store ParkPuzzle err = %v, want ErrStorageUnavailable", err)
	}

	// Default ParkedAtUnix and defensive cloning of input entry.
	inputEntry := &pb.StuckEntry{
		Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		IssueId: 101,
		Reason:  "timeout",
	}
	if err := mgr.ParkPuzzle(ctx, inputEntry); err != nil {
		t.Fatalf("ParkPuzzle(default timestamp): %v", err)
	}
	inputEntry.Reason = "mutated-after-park"
	inputEntry.Puzzle.Year = 9999

	// Explicit positive ParkedAtUnix preserved, plus normalized/unknown reasons.
	parkCases := []*pb.StuckEntry{
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, IssueId: 102, Reason: "  Timeout  ", ParkedAtUnix: 12345},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}, IssueId: 103, Reason: "wrong_answer", ParkedAtUnix: 12346},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2}, IssueId: 104, Reason: "", ParkedAtUnix: 12347},
		{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1}, IssueId: 105, Reason: "   ", ParkedAtUnix: 12348},
	}
	for _, entry := range parkCases {
		if err := mgr.ParkPuzzle(ctx, entry); err != nil {
			t.Fatalf("ParkPuzzle(%v): %v", entry.GetPuzzle(), err)
		}
	}

	// Write failure leaves in-memory state unchanged.
	st.setKeyWriteErr(KeyStuck, errors.New("disk full"))
	if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 4, Part: 1},
		IssueId: 106,
		Reason:  "runtime_error",
	}); !errors.Is(err, ErrStorageUnavailable) {
		t.Fatalf("ParkPuzzle on write failure err = %v, want ErrStorageUnavailable", err)
	}
	st.setKeyWriteErr(KeyStuck, nil)

	if entries := mgr.StuckEntries(); len(entries) != 5 {
		t.Fatalf("len(StuckEntries()) = %d, want 5", len(entries))
	} else {
		if entries[0].GetReason() != "timeout" || entries[0].GetPuzzle().GetYear() != 2015 || entries[0].GetParkedAtUnix() != now.Unix() {
			t.Errorf("entries[0] = %+v, want year=2015 reason=timeout parked_at=%d", entries[0], now.Unix())
		}
		if entries[1].GetParkedAtUnix() != 12345 {
			t.Errorf("entries[1].ParkedAtUnix = %d, want 12345", entries[1].GetParkedAtUnix())
		}
	}

	// Reload via Hydrate in a fresh Manager.
	reloaded := NewManager(st, nil, nil, func() time.Time { return now })
	if err := reloaded.Hydrate(ctx); err != nil {
		t.Fatalf("reloaded.Hydrate: %v", err)
	}
	reloadedEntries := reloaded.StuckEntries()
	if len(reloadedEntries) != 5 {
		t.Fatalf("reloaded len(StuckEntries()) = %d, want 5", len(reloadedEntries))
	}

	// Snapshot must report StuckByReason with zero I/O even if store errors on all operations.
	st.setReadErr(errors.New("pstore down"))
	st.setWriteErr(errors.New("pstore down"))
	st.setGetKeysErr(errors.New("pstore down"))
	snap := reloaded.Snapshot()
	wantReasons := map[string]int32{
		"timeout":      2,
		"wrong_answer": 1,
		"unknown":      2,
	}
	if len(snap.StuckByReason) != len(wantReasons) {
		t.Fatalf("Snapshot().StuckByReason = %v, want %v", snap.StuckByReason, wantReasons)
	}
	for k, wantCount := range wantReasons {
		if snap.StuckByReason[k] != wantCount {
			t.Errorf("Snapshot().StuckByReason[%q] = %d, want %d", k, snap.StuckByReason[k], wantCount)
		}
	}
}

func TestManagerUnstickPuzzleErrorsAtomicityAndReload(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	st, _, _, mgr := newConfiguredTestSetup(t, now)

	// Invalid coordinates.
	for _, k := range [][3]int32{{2014, 1, 1}, {2025, 13, 1}, {2015, 1, 3}} {
		if _, _, err := mgr.UnstickPuzzle(ctx, k[0], k[1], k[2]); !errors.Is(err, ErrInvalidPuzzleKey) {
			t.Fatalf("UnstickPuzzle(%v) err = %v, want ErrInvalidPuzzleKey", k, err)
		}
	}

	// Nil store.
	nilStoreMgr := NewManager(nil, nil, nil, func() time.Time { return now })
	if _, _, err := nilStoreMgr.UnstickPuzzle(ctx, 2015, 1, 1); !errors.Is(err, ErrStorageUnavailable) {
		t.Fatalf("nil store UnstickPuzzle err = %v, want ErrStorageUnavailable", err)
	}

	// ErrNotStuck when unsolved and not parked.
	if _, _, err := mgr.UnstickPuzzle(ctx, 2015, 1, 1); !errors.Is(err, ErrNotStuck) {
		t.Fatalf("UnstickPuzzle(not stuck) err = %v, want ErrNotStuck", err)
	}

	// ErrAlreadySolved when calendar shows solved (both unparked and parked).
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar: %v", err)
	}
	if _, _, err := mgr.UnstickPuzzle(ctx, 2015, 1, 1); !errors.Is(err, ErrAlreadySolved) {
		t.Fatalf("UnstickPuzzle(already solved) err = %v, want ErrAlreadySolved", err)
	}

	// Park two unsolved puzzles.
	if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
		IssueId:      201,
		Reason:       "timeout",
		ParkedAtUnix: 5000,
	}); err != nil {
		t.Fatalf("ParkPuzzle(2015-1-2): %v", err)
	}
	if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
		IssueId:      202,
		Reason:       "wrong_answer",
		ParkedAtUnix: 6000,
	}); err != nil {
		t.Fatalf("ParkPuzzle(2015-2-1): %v", err)
	}

	// Write failure leaves in-memory state unchanged.
	st.setKeyWriteErr(KeyStuck, errors.New("pstore write failed"))
	if _, _, err := mgr.UnstickPuzzle(ctx, 2015, 1, 2); !errors.Is(err, ErrStorageUnavailable) {
		t.Fatalf("UnstickPuzzle on write error err = %v, want ErrStorageUnavailable", err)
	}
	st.setKeyWriteErr(KeyStuck, nil)
	if len(mgr.StuckEntries()) != 2 {
		t.Fatalf("len(StuckEntries()) after write failure = %d, want 2", len(mgr.StuckEntries()))
	}
	if mgr.Snapshot().StuckByReason["timeout"] != 1 {
		t.Fatalf("Snapshot().StuckByReason[timeout] after write failure = %d, want 1", mgr.Snapshot().StuckByReason["timeout"])
	}

	// Successful unstick of first puzzle.
	removed, remaining, err := mgr.UnstickPuzzle(ctx, 2015, 1, 2)
	if err != nil {
		t.Fatalf("UnstickPuzzle(2015-1-2): %v", err)
	}
	if remaining != 1 {
		t.Fatalf("remaining = %d, want 1", remaining)
	}
	if removed.GetIssueId() != 201 || removed.GetReason() != "timeout" || removed.GetPuzzle().GetDay() != 1 || removed.GetPuzzle().GetPart() != 2 {
		t.Fatalf("removed = %+v, want 2015-1-2 issue 201 timeout", removed)
	}
	// Mutate returned clone to verify isolation.
	removed.Reason = "mutated"
	removed.Puzzle.Year = 9999

	snap := mgr.Snapshot()
	if _, hasTimeout := snap.StuckByReason["timeout"]; hasTimeout {
		t.Errorf("Snapshot().StuckByReason still contains timeout: %v", snap.StuckByReason)
	}
	if snap.StuckByReason["wrong_answer"] != 1 {
		t.Errorf("Snapshot().StuckByReason[wrong_answer] = %d, want 1", snap.StuckByReason["wrong_answer"])
	}

	// Reload in fresh manager verifies persisted deletion.
	reloaded := NewManager(st, nil, nil, func() time.Time { return now })
	if err := reloaded.Hydrate(ctx); err != nil {
		t.Fatalf("reloaded.Hydrate: %v", err)
	}
	entries := reloaded.StuckEntries()
	if len(entries) != 1 || entries[0].GetIssueId() != 202 {
		t.Fatalf("reloaded StuckEntries = %+v, want single entry issue 202", entries)
	}

	// Unstick remaining puzzle.
	_, remaining2, err := reloaded.UnstickPuzzle(ctx, 2015, 2, 1)
	if err != nil || remaining2 != 0 {
		t.Fatalf("UnstickPuzzle(2015-2-1) = (%d, %v), want (0, nil)", remaining2, err)
	}
	if len(reloaded.Snapshot().StuckByReason) != 0 {
		t.Errorf("Snapshot().StuckByReason = %v, want empty", reloaded.Snapshot().StuckByReason)
	}
}

func TestManagerStuckEntriesOrderingAndDefensiveClone(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2025, 12, 10, 12, 0, 0)
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	if got := mgr.StuckEntries(); len(got) != 0 {
		t.Fatalf("empty manager StuckEntries() = %v, want empty", got)
	}

	outOfOrder := []*pb.PuzzleKey{
		{Year: 2025, Day: 1, Part: 1},
		{Year: 2015, Day: 2, Part: 1},
		{Year: 2015, Day: 1, Part: 2},
		{Year: 2015, Day: 1, Part: 1},
		{Year: 2016, Day: 1, Part: 1},
	}
	for i, k := range outOfOrder {
		if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:  k,
			IssueId: int64(300 + i),
			Reason:  "runtime_error",
		}); err != nil {
			t.Fatalf("ParkPuzzle(%v): %v", k, err)
		}
	}

	entries := mgr.StuckEntries()
	wantOrder := []string{"2015-1-1", "2015-1-2", "2015-2-1", "2016-1-1", "2025-1-1"}
	if len(entries) != len(wantOrder) {
		t.Fatalf("len(StuckEntries()) = %d, want %d", len(entries), len(wantOrder))
	}
	for i, e := range entries {
		got := puzzle.KeyString(e.GetPuzzle().GetYear(), e.GetPuzzle().GetDay(), e.GetPuzzle().GetPart())
		if got != wantOrder[i] {
			t.Errorf("entries[%d] = %s, want %s", i, got, wantOrder[i])
		}
	}

	// Mutating returned slice elements must not affect manager state.
	entries[0].Reason = "tampered"
	entries[0].Puzzle.Year = 9999
	after := mgr.StuckEntries()
	if after[0].GetReason() != "runtime_error" || after[0].GetPuzzle().GetYear() != 2015 {
		t.Fatalf("mutating StuckEntries() output mutated manager state: %+v", after[0])
	}
	if mgr.Snapshot().StuckByReason["tampered"] != 0 || mgr.Snapshot().StuckByReason["runtime_error"] != 5 {
		t.Fatalf("Snapshot().StuckByReason corrupted by caller mutation: %v", mgr.Snapshot().StuckByReason)
	}
}

func TestManagerParkAndUnstickSelectNextPuzzleIntegration(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2015, 12, 5, 12, 0, 0)
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	// Initially 2015-1-1 is selected.
	next, _, _, err := mgr.NextEligiblePuzzle(ctx)
	if err != nil || puzzle.KeyString(next.GetYear(), next.GetDay(), next.GetPart()) != "2015-1-1" {
		t.Fatalf("initial NextEligiblePuzzle = (%v, %v), want 2015-1-1", next, err)
	}

	// Parking Part 1 skips Part 1 and keeps Part 2 blocked, advancing to 2015-2-1.
	if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		IssueId: 401,
		Reason:  "timeout",
	}); err != nil {
		t.Fatalf("ParkPuzzle(2015-1-1): %v", err)
	}
	next, _, _, err = mgr.NextEligiblePuzzle(ctx)
	if err != nil || puzzle.KeyString(next.GetYear(), next.GetDay(), next.GetPart()) != "2015-2-1" {
		t.Fatalf("after parking 2015-1-1 NextEligiblePuzzle = (%v, %v), want 2015-2-1", next, err)
	}

	// Unsticking 2015-1-1 returns it as next eligible.
	if _, _, err := mgr.UnstickPuzzle(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("UnstickPuzzle(2015-1-1): %v", err)
	}
	next, _, _, err = mgr.NextEligiblePuzzle(ctx)
	if err != nil || puzzle.KeyString(next.GetYear(), next.GetDay(), next.GetPart()) != "2015-1-1" {
		t.Fatalf("after unsticking 2015-1-1 NextEligiblePuzzle = (%v, %v), want 2015-1-1", next, err)
	}

	// Solving 2015-1-1 unlocks 2015-1-2.
	if err := mgr.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar(2015-1-1): %v", err)
	}
	next, _, _, err = mgr.NextEligiblePuzzle(ctx)
	if err != nil || puzzle.KeyString(next.GetYear(), next.GetDay(), next.GetPart()) != "2015-1-2" {
		t.Fatalf("after solving 2015-1-1 NextEligiblePuzzle = (%v, %v), want 2015-1-2", next, err)
	}
}

func TestManagerStuckConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	var wg sync.WaitGroup
	for g := range 6 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			day := int32((worker % 5) + 1)
			for range 15 {
				_ = mgr.ParkPuzzle(ctx, &pb.StuckEntry{
					Puzzle:  &pb.PuzzleKey{Year: 2015, Day: day, Part: 1},
					IssueId: int64(500 + worker),
					Reason:  "wrong_answer",
				})
				_ = mgr.StuckEntries()
				_ = mgr.Snapshot()
				_, _, _ = mgr.UnstickPuzzle(ctx, 2015, day, 1)
			}
		}(g)
	}
	wg.Wait()
}

type panicStore struct{}

func (panicStore) Read(context.Context, string) ([]byte, error) {
	panic("unexpected store I/O: Read")
}
func (panicStore) Write(context.Context, string, []byte) error {
	panic("unexpected store I/O: Write")
}
func (panicStore) Delete(context.Context, string) error {
	panic("unexpected store I/O: Delete")
}
func (panicStore) GetKeys(context.Context, string) ([]string, error) {
	panic("unexpected store I/O: GetKeys")
}

type panicAoCClient struct{}

func (panicAoCClient) FetchEvents(context.Context, string) (*aoc.EventSummary, error) {
	panic("unexpected AoC I/O: FetchEvents")
}
func (panicAoCClient) FetchSpec(context.Context, string, int32, int32, int32) (*aoc.Spec, error) {
	panic("unexpected AoC I/O: FetchSpec")
}
func (panicAoCClient) FetchInput(context.Context, string, int32, int32) ([]byte, error) {
	panic("unexpected AoC I/O: FetchInput")
}
func (panicAoCClient) FetchStars(context.Context, string, int32) (*aoc.StarCalendar, error) {
	panic("unexpected AoC I/O: FetchStars")
}
func (panicAoCClient) SubmitAnswer(context.Context, string, int32, int32, int32, string) (*aoc.SubmitResult, error) {
	panic("unexpected AoC I/O: SubmitAnswer")
}

type panicGitHubClient struct{}

func (panicGitHubClient) CreateIssue(context.Context, github.CreateIssueRequest) (int64, error) {
	panic("unexpected GitHub I/O: CreateIssue")
}
func (panicGitHubClient) GetIssue(context.Context, int64) (*github.Issue, error) {
	panic("unexpected GitHub I/O: GetIssue")
}
func (panicGitHubClient) CommentOnIssue(context.Context, int64, string) error {
	panic("unexpected GitHub I/O: CommentOnIssue")
}
func (panicGitHubClient) AddLabel(context.Context, int64, string) error {
	panic("unexpected GitHub I/O: AddLabel")
}
func (panicGitHubClient) RemoveLabel(context.Context, int64, string) error {
	panic("unexpected GitHub I/O: RemoveLabel")
}
func (panicGitHubClient) AddAssignee(context.Context, int64, string) error {
	panic("unexpected GitHub I/O: AddAssignee")
}
func (panicGitHubClient) CloseIssue(context.Context, int64) error {
	panic("unexpected GitHub I/O: CloseIssue")
}
func (panicGitHubClient) ListOpenIssues(context.Context) ([]*github.Issue, error) {
	panic("unexpected GitHub I/O: ListOpenIssues")
}

func TestManagerDashboardSnapshotZeroIOAndDefaults(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)

	// Unhydrated Manager with panicking store/AoC/GitHub mocks must perform zero I/O.
	mgr := NewManager(panicStore{}, panicAoCClient{}, panicGitHubClient{}, func() time.Time { return now })
	snap := mgr.DashboardSnapshot()
	if snap.Session == nil {
		t.Fatalf("DashboardSnapshot().Session = nil, want non-nil")
	}
	if snap.Session.GetState() != pb.SessionState_SESSION_STATE_UNCONFIGURED {
		t.Errorf("Session.State = %v, want UNCONFIGURED", snap.Session.GetState())
	}
	if snap.Session.GetAlertIssueId() != 0 || snap.Session.GetUpdatedAtUnix() != 0 {
		t.Errorf("Session metadata = (%d, %d), want (0, 0)", snap.Session.GetAlertIssueId(), snap.Session.GetUpdatedAtUnix())
	}
	if snap.Calendars == nil || len(snap.Calendars) != 0 {
		t.Errorf("Calendars = %v, want empty non-nil map", snap.Calendars)
	}
	if snap.LastSyncedUnix != 0 {
		t.Errorf("LastSyncedUnix = %d, want 0", snap.LastSyncedUnix)
	}
	if len(snap.StuckEntries) != 0 {
		t.Errorf("StuckEntries = %v, want empty", snap.StuckEntries)
	}

	// Populated Manager with failing store and AoC mocks must still serve from memory with zero I/O.
	st, fakeAoC, _, populatedMgr := newConfiguredTestSetup(t, now)
	fakeAoC.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 2}})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2}})
	if _, err := populatedMgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}
	if err := populatedMgr.ParkPuzzle(ctx, &pb.StuckEntry{
		Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
		IssueId: 77,
		Reason:  "timeout",
	}); err != nil {
		t.Fatalf("ParkPuzzle: %v", err)
	}

	eventsBefore := fakeAoC.EventsCalls()
	starsBefore := fakeAoC.StarsCalls()
	specBefore := fakeAoC.SpecCalls()
	inputBefore := fakeAoC.InputCalls()

	st.setReadErr(errors.New("pstore down"))
	st.setWriteErr(errors.New("pstore down"))
	st.setGetKeysErr(errors.New("pstore down"))
	fakeAoC.SetError(errors.New("aoc down"))

	popSnap := populatedMgr.DashboardSnapshot()
	if popSnap.Session.GetState() != pb.SessionState_SESSION_STATE_VALID {
		t.Errorf("populated Session.State = %v, want VALID", popSnap.Session.GetState())
	}
	if len(popSnap.Calendars) != 1 || popSnap.Calendars[2015].TotalStars != 2 {
		t.Errorf("populated Calendars = %+v, want 2015 with 2 stars", popSnap.Calendars)
	}
	if len(popSnap.StuckEntries) != 1 || popSnap.StuckEntries[0].GetIssueId() != 77 {
		t.Errorf("populated StuckEntries = %+v, want 1 entry issue 77", popSnap.StuckEntries)
	}
	if fakeAoC.EventsCalls() != eventsBefore || fakeAoC.StarsCalls() != starsBefore ||
		fakeAoC.SpecCalls() != specBefore || fakeAoC.InputCalls() != inputBefore {
		t.Errorf("DashboardSnapshot triggered AoC calls")
	}
}

func TestManagerDashboardSnapshotCalendarsCloningSortingAndNoTokenLeak(t *testing.T) {
	ctx := context.Background()
	t1 := est(t, 2025, 12, 10, 12, 0, 0)
	t2 := t1.Add(10 * time.Minute)
	t3 := t1.Add(25 * time.Minute)

	var currentMu sync.Mutex
	currentTime := t1
	setNow := func(next time.Time) {
		currentMu.Lock()
		defer currentMu.Unlock()
		currentTime = next
	}
	nowFn := func() time.Time {
		currentMu.Lock()
		defer currentMu.Unlock()
		return currentTime
	}

	st := newFaultStore()
	fakeAoC := newHookAoCClient()
	fakeAoC.SetValidSession(testValidToken)
	fakeAoC.SetEvents(&aoc.EventSummary{
		YearStars: map[int32]int32{
			2015: 3,
			2016: 2,
		},
	})
	fakeAoC.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 2, 2: 1}})
	fakeAoC.SetStars(2016, &aoc.StarCalendar{Year: 2016, Stars: map[int32]int32{1: 2}})
	gh := newFaultGitHub()
	mgr := NewManager(st, fakeAoC, gh, nowFn)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	setNow(t2)
	if err := mgr.RecordSolvedStar(ctx, 2025, 1, 1); err != nil {
		t.Fatalf("RecordSolvedStar(2025, 1, 1): %v", err)
	}

	setNow(t3)
	if err := mgr.RecordSolvedStar(ctx, 2016, 2, 1); err != nil {
		t.Fatalf("RecordSolvedStar(2016, 2, 1): %v", err)
	}

	outOfOrder := []*pb.PuzzleKey{
		{Year: 2025, Day: 2, Part: 1},
		{Year: 2015, Day: 4, Part: 1},
		{Year: 2015, Day: 3, Part: 2},
		{Year: 2015, Day: 3, Part: 1},
		{Year: 2016, Day: 3, Part: 1},
	}
	for i, k := range outOfOrder {
		if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:  k,
			IssueId: int64(800 + i),
			Reason:  "timeout",
		}); err != nil {
			t.Fatalf("ParkPuzzle(%v): %v", k, err)
		}
	}

	snap := mgr.DashboardSnapshot()
	if snap.Session.GetState() != pb.SessionState_SESSION_STATE_VALID {
		t.Errorf("Session.State = %v, want VALID", snap.Session.GetState())
	}
	if snap.Session.GetUpdatedAtUnix() != t1.Unix() || snap.Session.GetAlertIssueId() != 0 {
		t.Errorf("Session = %+v, want updated_at=%d alert_issue_id=0", snap.Session, t1.Unix())
	}
	if len(snap.Calendars) != 3 {
		t.Fatalf("len(Calendars) = %d, want 3", len(snap.Calendars))
	}

	cal2015 := snap.Calendars[2015]
	if cal2015.Year != 2015 || cal2015.TotalStars != 3 || cal2015.LastSyncedUnix != t1.Unix() ||
		cal2015.DayStars[1] != 2 || cal2015.DayStars[2] != 1 {
		t.Errorf("Calendars[2015] = %+v, want year=2015 total=3 synced=%d day1=2 day2=1", cal2015, t1.Unix())
	}
	cal2016 := snap.Calendars[2016]
	if cal2016.Year != 2016 || cal2016.TotalStars != 3 || cal2016.LastSyncedUnix != t3.Unix() ||
		cal2016.DayStars[1] != 2 || cal2016.DayStars[2] != 1 {
		t.Errorf("Calendars[2016] = %+v, want year=2016 total=3 synced=%d day1=2 day2=1", cal2016, t3.Unix())
	}
	cal2025 := snap.Calendars[2025]
	if cal2025.Year != 2025 || cal2025.TotalStars != 1 || cal2025.LastSyncedUnix != t2.Unix() ||
		cal2025.DayStars[1] != 1 {
		t.Errorf("Calendars[2025] = %+v, want year=2025 total=1 synced=%d day1=1", cal2025, t2.Unix())
	}
	if snap.LastSyncedUnix != t3.Unix() {
		t.Errorf("LastSyncedUnix = %d, want max %d", snap.LastSyncedUnix, t3.Unix())
	}

	wantOrder := []string{"2015-3-1", "2015-3-2", "2015-4-1", "2016-3-1", "2025-2-1"}
	if len(snap.StuckEntries) != len(wantOrder) {
		t.Fatalf("len(StuckEntries) = %d, want %d", len(snap.StuckEntries), len(wantOrder))
	}
	for i, e := range snap.StuckEntries {
		got := puzzle.KeyString(e.GetPuzzle().GetYear(), e.GetPuzzle().GetDay(), e.GetPuzzle().GetPart())
		if got != wantOrder[i] {
			t.Errorf("StuckEntries[%d] = %s, want %s", i, got, wantOrder[i])
		}
	}

	// Verify zero raw session cookie token leakage.
	if strings.Contains(fmt.Sprintf("%+v", snap), testValidToken) {
		t.Errorf("DashboardSnapshot string representation leaked raw session cookie")
	}
	rawSessionProto, err := proto.Marshal(snap.Session)
	if err != nil {
		t.Fatalf("proto.Marshal(snap.Session): %v", err)
	}
	if bytes.Contains(rawSessionProto, []byte(testValidToken)) {
		t.Errorf("marshaled SessionStatus leaked raw session cookie")
	}

	// Mutate returned snapshot structures and verify internal Manager state is unaffected.
	snap.Calendars[2015].DayStars[1] = 99
	snap.Calendars[2015].DayStars[25] = 2
	delete(snap.Calendars, 2016)
	snap.Session.State = pb.SessionState_SESSION_STATE_EXPIRED
	snap.Session.AlertIssueId = 999
	snap.StuckEntries[0].Reason = "tampered"
	snap.StuckEntries[0].Puzzle.Year = 9999
	snap.StuckEntries[1] = nil

	snap2 := mgr.DashboardSnapshot()
	if snap2.Session.GetState() != pb.SessionState_SESSION_STATE_VALID || snap2.Session.GetAlertIssueId() != 0 {
		t.Errorf("mutating snap.Session mutated manager state: %+v", snap2.Session)
	}
	if len(snap2.Calendars) != 3 {
		t.Fatalf("mutating snap.Calendars affected manager calendars: len=%d, want 3", len(snap2.Calendars))
	}
	if snap2.Calendars[2015].DayStars[1] != 2 || snap2.Calendars[2015].DayStars[25] != 0 {
		t.Errorf("mutating snap.Calendars[2015].DayStars mutated manager state: %+v", snap2.Calendars[2015].DayStars)
	}
	if snap2.Calendars[2016].TotalStars != 3 {
		t.Errorf("deleting snap.Calendars[2016] affected manager state: %+v", snap2.Calendars[2016])
	}
	if snap2.StuckEntries[0].GetReason() != "timeout" || snap2.StuckEntries[0].GetPuzzle().GetYear() != 2015 || snap2.StuckEntries[1] == nil {
		t.Errorf("mutating snap.StuckEntries mutated manager state: %+v", snap2.StuckEntries)
	}
}

func TestManagerDashboardSnapshotConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}

	var wg sync.WaitGroup
	for g := range 6 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			day := int32((worker % 5) + 1)
			for i := range 20 {
				_ = mgr.RecordSolvedStar(ctx, 2015, day, 1)
				_ = mgr.ParkPuzzle(ctx, &pb.StuckEntry{
					Puzzle:  &pb.PuzzleKey{Year: 2015, Day: day, Part: 2},
					IssueId: int64(900 + worker),
					Reason:  "wrong_answer",
				})
				if i%5 == 0 {
					_, _ = mgr.SetCookie(ctx, testValidToken)
				}
				if i%7 == 0 {
					_ = mgr.Hydrate(ctx)
				}
				_, _, _ = mgr.UnstickPuzzle(ctx, 2015, day, 2)
			}
		}(g)
	}

	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 40 {
				snap := mgr.DashboardSnapshot()
				if snap.Session != nil {
					snap.Session.AlertIssueId = 12345
				}
				for y, cal := range snap.Calendars {
					cal.DayStars[1] = 99
					cal.DayStars[25] = 2
					snap.Calendars[y] = cal
				}
				for _, entry := range snap.StuckEntries {
					if entry != nil && entry.Puzzle != nil {
						entry.Reason = "mutated"
						entry.Puzzle.Year = 9999
					}
				}
			}
		}()
	}
	wg.Wait()
}

func TestManagerHasHydratedCalendars(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)

	totalAoCCalls := func(c *hookAoCClient) int {
		return c.EventsCalls() + c.StarsCalls() + c.SpecCalls() + c.InputCalls()
	}

	// 1. Pre-hydration: returns false even when calendars exist in pstore, with zero I/O.
	seededStore := newFaultStore()
	seededAoC := newHookAoCClient()
	seededGH := newFaultGitHub()
	calBytes, err := proto.Marshal(&pb.StoredStarCalendar{
		Year:           2015,
		DayStars:       map[int32]int32{1: 1},
		TotalStars:     1,
		LastSyncedUnix: now.Unix(),
	})
	if err != nil {
		t.Fatalf("proto.Marshal calendar: %v", err)
	}
	if err := seededStore.Write(ctx, KeyCalendar(2015), calBytes); err != nil {
		t.Fatalf("seed calendar in pstore: %v", err)
	}

	seededMgr := NewManager(seededStore, seededAoC, seededGH, func() time.Time { return now })
	storeBefore := seededStore.totalCalls()
	aocBefore := totalAoCCalls(seededAoC)
	if seededMgr.HasHydratedCalendars() {
		t.Errorf("pre-hydration HasHydratedCalendars() = true, want false")
	}
	if seededStore.totalCalls() != storeBefore {
		t.Errorf("pre-hydration HasHydratedCalendars() made %d store calls, want 0", seededStore.totalCalls()-storeBefore)
	}
	if totalAoCCalls(seededAoC) != aocBefore {
		t.Errorf("pre-hydration HasHydratedCalendars() made %d AoC calls, want 0", totalAoCCalls(seededAoC)-aocBefore)
	}

	// 2. Post-hydration with zero calendars stored: returns false with zero I/O.
	emptyStore := newFaultStore()
	emptyAoC := newHookAoCClient()
	emptyMgr := NewManager(emptyStore, emptyAoC, newFaultGitHub(), func() time.Time { return now })
	if err := emptyMgr.Hydrate(ctx); err != nil {
		t.Fatalf("emptyMgr.Hydrate: %v", err)
	}
	storeBefore = emptyStore.totalCalls()
	aocBefore = totalAoCCalls(emptyAoC)
	if emptyMgr.HasHydratedCalendars() {
		t.Errorf("post-hydration empty store HasHydratedCalendars() = true, want false")
	}
	if emptyStore.totalCalls() != storeBefore {
		t.Errorf("post-hydration empty HasHydratedCalendars() made %d store calls, want 0", emptyStore.totalCalls()-storeBefore)
	}
	if totalAoCCalls(emptyAoC) != aocBefore {
		t.Errorf("post-hydration empty HasHydratedCalendars() made %d AoC calls, want 0", totalAoCCalls(emptyAoC)-aocBefore)
	}

	// 3. Post-hydration with at least one persisted calendar: returns true with zero I/O.
	if err := seededMgr.Hydrate(ctx); err != nil {
		t.Fatalf("seededMgr.Hydrate: %v", err)
	}
	storeBefore = seededStore.totalCalls()
	aocBefore = totalAoCCalls(seededAoC)
	if !seededMgr.HasHydratedCalendars() {
		t.Errorf("post-hydration seeded HasHydratedCalendars() = false, want true")
	}
	if seededStore.totalCalls() != storeBefore {
		t.Errorf("post-hydration seeded HasHydratedCalendars() made %d store calls, want 0", seededStore.totalCalls()-storeBefore)
	}
	if totalAoCCalls(seededAoC) != aocBefore {
		t.Errorf("post-hydration seeded HasHydratedCalendars() made %d AoC calls, want 0", totalAoCCalls(seededAoC)-aocBefore)
	}

	// 4. After syncing calendars via SetCookie: returns true with zero I/O.
	syncStore, syncAoC, _, syncMgr := newConfiguredTestSetup(t, now)
	if syncMgr.HasHydratedCalendars() {
		t.Errorf("initial syncMgr.HasHydratedCalendars() = true, want false")
	}
	if _, err := syncMgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("syncMgr.SetCookie: %v", err)
	}
	storeBefore = syncStore.totalCalls()
	aocBefore = totalAoCCalls(syncAoC)
	if !syncMgr.HasHydratedCalendars() {
		t.Errorf("post-SetCookie HasHydratedCalendars() = false, want true")
	}
	if syncStore.totalCalls() != storeBefore {
		t.Errorf("post-SetCookie HasHydratedCalendars() made %d store calls, want 0", syncStore.totalCalls()-storeBefore)
	}
	if totalAoCCalls(syncAoC) != aocBefore {
		t.Errorf("post-SetCookie HasHydratedCalendars() made %d AoC calls, want 0", totalAoCCalls(syncAoC)-aocBefore)
	}
}

func TestManagerHasHydratedCalendarsConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	var wg sync.WaitGroup
	for g := range 6 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			day := int32((worker % 5) + 1)
			for i := range 20 {
				if i%4 == 0 {
					_ = mgr.Hydrate(ctx)
				}
				if i%5 == 0 {
					_, _ = mgr.SetCookie(ctx, testValidToken)
				}
				_ = mgr.RecordSolvedStar(ctx, 2015, day, 1)
			}
		}(g)
	}

	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				_ = mgr.HasHydratedCalendars()
			}
		}()
	}
	wg.Wait()

	if !mgr.HasHydratedCalendars() {
		t.Errorf("final HasHydratedCalendars() = false, want true")
	}
}

func TestManagerSelectAutoRetryCandidateHydrationAndSelection(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()

	// 1. Hydration failure propagates error.
	errStore := newFaultStore()
	errStore.setReadErr(errors.New("pstore unavailable"))
	errMgr := NewManager(errStore, newHookAoCClient(), newFaultGitHub(), func() time.Time { return now })
	if got, ok, err := errMgr.SelectAutoRetryCandidate(ctx, func(*pb.PuzzleKey) (int32, error) {
		return 1, nil
	}, 3, time.Hour); err == nil || ok || got != nil {
		t.Fatalf("SelectAutoRetryCandidate on hydration error = (%v, %v, %v), want non-nil error", got, ok, err)
	}

	// 2. Pre-seeded store hydrates lazily on SelectAutoRetryCandidate, selects lowest-cycle candidate,
	//    returns a defensive clone, and does NOT hold m.mu while calling cycleOf.
	st := newFaultStore()
	calBytes, err := proto.Marshal(&pb.StoredStarCalendar{
		Year:           2015,
		DayStars:       map[int32]int32{1: 0, 2: 1},
		TotalStars:     1,
		LastSyncedUnix: now.Unix(),
	})
	if err != nil {
		t.Fatalf("proto.Marshal calendar: %v", err)
	}
	if err := st.Write(ctx, KeyCalendar(2015), calBytes); err != nil {
		t.Fatalf("seed calendar: %v", err)
	}

	stuckBytes, err := proto.Marshal(&pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			puzzle.KeyString(2015, 1, 1): {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				IssueId:      101,
				Reason:       "wrong_answer",
				ParkedAtUnix: parked,
			},
			puzzle.KeyString(2015, 2, 2): {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2},
				IssueId:      102,
				Reason:       "timeout",
				ParkedAtUnix: parked,
			},
		},
	})
	if err != nil {
		t.Fatalf("proto.Marshal stuck: %v", err)
	}
	if err := st.Write(ctx, KeyStuck, stuckBytes); err != nil {
		t.Fatalf("seed stuck map: %v", err)
	}

	mgr := NewManager(st, newHookAoCClient(), newFaultGitHub(), func() time.Time { return now })
	parkedInsideCallback := false
	got, ok, err := mgr.SelectAutoRetryCandidate(ctx, func(k *pb.PuzzleKey) (int32, error) {
		// Verify m.mu is not held during cycleOf by calling a write-locking Manager method once.
		if !parkedInsideCallback {
			parkedInsideCallback = true
			if parkErr := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
				IssueId:      103,
				Reason:       "runtime_error",
				ParkedAtUnix: parked,
			}); parkErr != nil {
				return 0, fmt.Errorf("ParkPuzzle inside cycleOf: %w", parkErr)
			}
		}
		if k.GetDay() == 1 {
			return 2, nil
		}
		return 1, nil
	}, 3, time.Hour)
	if err != nil {
		t.Fatalf("SelectAutoRetryCandidate: %v", err)
	}
	if !ok || got == nil || got.GetPuzzle().GetDay() != 2 || got.GetPuzzle().GetPart() != 2 {
		t.Fatalf("SelectAutoRetryCandidate = (%v, %v), want 2015-2-2", got, ok)
	}
	if !mgr.HasHydratedCalendars() {
		t.Fatalf("expected Manager to be hydrated after SelectAutoRetryCandidate")
	}

	// Mutating returned clone must not affect internal Manager state.
	got.Reason = "mutated"
	for _, e := range mgr.StuckEntries() {
		if e.GetPuzzle().GetDay() == 2 && e.GetReason() != "timeout" {
			t.Fatalf("mutating returned candidate altered internal stuck entry: %+v", e)
		}
	}
}

func TestManagerSelectAutoRetryCandidateConcurrentSafety(t *testing.T) {
	ctx := context.Background()
	now := est(t, 2024, 12, 10, 12, 0, 0)
	parked := now.Add(-2 * time.Hour).Unix()
	_, _, _, mgr := newConfiguredTestSetup(t, now)

	if _, err := mgr.SetCookie(ctx, testValidToken); err != nil {
		t.Fatalf("SetCookie: %v", err)
	}
	for day := int32(1); day <= 5; day++ {
		if err := mgr.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: day, Part: 1},
			IssueId:      int64(200 + day),
			Reason:       "wrong_answer",
			ParkedAtUnix: parked,
		}); err != nil {
			t.Fatalf("ParkPuzzle day %d: %v", day, err)
		}
	}

	var wg sync.WaitGroup
	for g := range 6 {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			day := int32((worker % 5) + 1)
			for i := range 25 {
				switch i % 4 {
				case 0:
					_ = mgr.ParkPuzzle(ctx, &pb.StuckEntry{
						Puzzle:       &pb.PuzzleKey{Year: 2015, Day: day, Part: 1},
						IssueId:      int64(300 + i),
						Reason:       "timeout",
						ParkedAtUnix: parked,
					})
				case 1:
					_, _, _ = mgr.UnstickPuzzle(ctx, 2015, day, 1)
				case 2:
					_ = mgr.RecordSolvedStar(ctx, 2015, day+10, 1)
				case 3:
					_ = mgr.Hydrate(ctx)
				}
			}
		}(g)
	}

	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 40 {
				_, _, err := mgr.SelectAutoRetryCandidate(ctx, func(k *pb.PuzzleKey) (int32, error) {
					return (k.GetDay() % 2) + 1, nil
				}, 3, time.Hour)
				if err != nil {
					t.Errorf("SelectAutoRetryCandidate error: %v", err)
				}
				_ = mgr.Snapshot()
				_ = mgr.StuckEntries()
			}
		}()
	}
	wg.Wait()
}

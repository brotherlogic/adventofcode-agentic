package reconciler

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	"github.com/brotherlogic/adventofcode-agentic/controller/github"
	"github.com/brotherlogic/adventofcode-agentic/controller/metrics"
	"github.com/brotherlogic/adventofcode-agentic/controller/solverclient"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(initial time.Time) *fakeClock {
	return &fakeClock{now: initial}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type hookGitHubClient struct {
	*github.FakeClient
	createFn      func(ctx context.Context, req github.CreateIssueRequest) (int64, error)
	getFn         func(ctx context.Context, issueNumber int64) (*github.Issue, error)
	commentFn     func(ctx context.Context, issueNumber int64, body string) error
	addLabelFn    func(ctx context.Context, issueNumber int64, label string) error
	removeLabelFn func(ctx context.Context, issueNumber int64, label string) error
	addAssigneeFn func(ctx context.Context, issueNumber int64, assignee string) error
	closeFn       func(ctx context.Context, issueNumber int64) error
	listOpenFn    func(ctx context.Context) ([]*github.Issue, error)
}

func (h *hookGitHubClient) CreateIssue(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
	if h.createFn != nil {
		return h.createFn(ctx, req)
	}
	return h.FakeClient.CreateIssue(ctx, req)
}

func (h *hookGitHubClient) GetIssue(ctx context.Context, issueNumber int64) (*github.Issue, error) {
	if h.getFn != nil {
		return h.getFn(ctx, issueNumber)
	}
	return h.FakeClient.GetIssue(ctx, issueNumber)
}

func (h *hookGitHubClient) CommentOnIssue(ctx context.Context, issueNumber int64, body string) error {
	if h.commentFn != nil {
		return h.commentFn(ctx, issueNumber, body)
	}
	return h.FakeClient.CommentOnIssue(ctx, issueNumber, body)
}

func (h *hookGitHubClient) AddLabel(ctx context.Context, issueNumber int64, label string) error {
	if h.addLabelFn != nil {
		return h.addLabelFn(ctx, issueNumber, label)
	}
	return h.FakeClient.AddLabel(ctx, issueNumber, label)
}

func (h *hookGitHubClient) RemoveLabel(ctx context.Context, issueNumber int64, label string) error {
	if h.removeLabelFn != nil {
		return h.removeLabelFn(ctx, issueNumber, label)
	}
	return h.FakeClient.RemoveLabel(ctx, issueNumber, label)
}

func (h *hookGitHubClient) AddAssignee(ctx context.Context, issueNumber int64, assignee string) error {
	if h.addAssigneeFn != nil {
		return h.addAssigneeFn(ctx, issueNumber, assignee)
	}
	return h.FakeClient.AddAssignee(ctx, issueNumber, assignee)
}

func (h *hookGitHubClient) CloseIssue(ctx context.Context, issueNumber int64) error {
	if h.closeFn != nil {
		return h.closeFn(ctx, issueNumber)
	}
	return h.FakeClient.CloseIssue(ctx, issueNumber)
}

func (h *hookGitHubClient) ListOpenIssues(ctx context.Context) ([]*github.Issue, error) {
	if h.listOpenFn != nil {
		return h.listOpenFn(ctx)
	}
	return h.FakeClient.ListOpenIssues(ctx)
}

type hookStore struct {
	*store.MemoryStore
	readFn   func(ctx context.Context, key string) ([]byte, error)
	writeFn  func(ctx context.Context, key string, val []byte) error
	deleteFn func(ctx context.Context, key string) error
}

func (s *hookStore) Read(ctx context.Context, key string) ([]byte, error) {
	if s.readFn != nil {
		return s.readFn(ctx, key)
	}
	return s.MemoryStore.Read(ctx, key)
}

func (s *hookStore) Write(ctx context.Context, key string, val []byte) error {
	if s.writeFn != nil {
		return s.writeFn(ctx, key, val)
	}
	return s.MemoryStore.Write(ctx, key, val)
}

func (s *hookStore) Delete(ctx context.Context, key string) error {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, key)
	}
	return s.MemoryStore.Delete(ctx, key)
}

type testEnv struct {
	st       *hookStore
	aoc      *aoc.FakeClient
	throttle *aoc.Throttle
	gh       *hookGitHubClient
	vault    *vault.Manager
	tracker  *state.Tracker
	solver   *solverclient.FakeClient
	recorder *metrics.Recorder
	clock    *fakeClock
	rec      *Reconciler
}

func newTestEnv(t *testing.T, dryRun bool) *testEnv {
	t.Helper()
	clk := newFakeClock(time.Date(2026, time.January, 15, 12, 0, 0, 0, time.UTC))
	st := &hookStore{MemoryStore: store.NewMemoryStore()}
	aocFake := aoc.NewFakeClient()
	aocFake.SetValidSession("test-session")
	aocFake.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 0}})
	aocFake.SetInput(2015, 1, []byte("((()\n"))

	throttle := aoc.NewThrottle(st, time.Nanosecond, clk.Now)
	gh := &hookGitHubClient{FakeClient: github.NewFakeClient()}
	v := vault.NewManager(st, aocFake, gh, clk.Now)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	solver := solverclient.NewFakeClient()
	rec := metrics.NewRecorder()

	r := New(Deps{
		Store:    st,
		Vault:    v,
		Throttle: throttle,
		GitHub:   gh,
		Tracker:  tracker,
		Solver:   solver,
	}, Config{
		DryRunSubmit: dryRun,
		Now:          clk.Now,
		Recorder:     rec,
	})

	return &testEnv{
		st:       st,
		aoc:      aocFake,
		throttle: throttle,
		gh:       gh,
		vault:    v,
		tracker:  tracker,
		solver:   solver,
		recorder: rec,
		clock:    clk,
		rec:      r,
	}
}

func (e *testEnv) seedValidCookie(t *testing.T) {
	t.Helper()
	if _, err := e.vault.SetCookie(context.Background(), "test-session"); err != nil {
		t.Fatalf("SetCookie() error = %v", err)
	}
}

func (e *testEnv) newReconciler(dryRun bool, cfgOverrides ...func(*Config)) *Reconciler {
	cfg := Config{
		DryRunSubmit: dryRun,
		Now:          e.clock.Now,
		Recorder:     e.recorder,
	}
	for _, fn := range cfgOverrides {
		fn(&cfg)
	}
	return New(Deps{
		Store:    e.st,
		Vault:    e.vault,
		Throttle: e.throttle,
		GitHub:   e.gh,
		Tracker:  e.tracker,
		Solver:   e.solver,
	}, cfg)
}

func readActiveIssueFromStore(t *testing.T, st store.Store) (*pb.StoredActiveIssue, bool) {
	t.Helper()
	raw, err := st.Read(context.Background(), vault.KeyActiveIssue)
	if errors.Is(err, store.ErrNotFound) {
		return nil, false
	}
	if err != nil {
		t.Fatalf("Read(KeyActiveIssue) error = %v", err)
	}
	var out pb.StoredActiveIssue
	if err := proto.Unmarshal(raw, &out); err != nil {
		t.Fatalf("Unmarshal(StoredActiveIssue) error = %v", err)
	}
	return &out, true
}

func readSolutionsFromStore(t *testing.T, st store.Store) *pb.StoredSolutionsMap {
	t.Helper()
	raw, err := st.Read(context.Background(), vault.KeySolutions)
	if errors.Is(err, store.ErrNotFound) {
		return &pb.StoredSolutionsMap{Entries: map[string]*pb.VerifiedSolution{}}
	}
	if err != nil {
		t.Fatalf("Read(KeySolutions) error = %v", err)
	}
	var out pb.StoredSolutionsMap
	if err := proto.Unmarshal(raw, &out); err != nil {
		t.Fatalf("Unmarshal(StoredSolutionsMap) error = %v", err)
	}
	return &out
}

func readAttemptsFromStore(t *testing.T, st store.Store, year, day, part int32) (*pb.StoredPuzzleAttempts, bool) {
	t.Helper()
	raw, err := st.Read(context.Background(), vault.KeyAttempts(year, day, part))
	if errors.Is(err, store.ErrNotFound) {
		return nil, false
	}
	if err != nil {
		t.Fatalf("Read(KeyAttempts) error = %v", err)
	}
	var out pb.StoredPuzzleAttempts
	if err := proto.Unmarshal(raw, &out); err != nil {
		t.Fatalf("Unmarshal(StoredPuzzleAttempts) error = %v", err)
	}
	return &out, true
}

func gatherMetricValue(t *testing.T, rec *metrics.Recorder, name, labelName, labelVal string) (float64, uint64, bool) {
	t.Helper()
	reg := prometheus.NewRegistry()
	if err := reg.Register(rec); err != nil {
		t.Fatalf("Register(rec) error = %v", err)
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	for _, mf := range families {
		if mf.GetName() != name {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, lp := range m.GetLabel() {
				if lp.GetName() == labelName && lp.GetValue() == labelVal {
					switch mf.GetType() {
					case dto.MetricType_COUNTER:
						return m.GetCounter().GetValue(), 0, true
					case dto.MetricType_HISTOGRAM:
						return 0, m.GetHistogram().GetSampleCount(), true
					}
				}
			}
		}
	}
	return 0, 0, false
}

func TestSessionGuard(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	// Unconfigured session: ReconcileOnce idles; PostNextProblem returns ErrSessionUnconfigured.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(unconfigured) error = %v", err)
	}
	if _, err := env.rec.PostNextProblem(ctx); !errors.Is(err, vault.ErrSessionUnconfigured) {
		t.Fatalf("PostNextProblem(unconfigured) err = %v, want ErrSessionUnconfigured", err)
	}
	issues, err := env.gh.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues() error = %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected 0 open issues, got %d", len(issues))
	}

	// Trip circuit breaker to EXPIRED.
	env.seedValidCookie(t)
	env.aoc.SetError(aoc.ErrAuthExpired)
	if _, err := env.vault.Status(ctx, true); !errors.Is(err, vault.ErrSessionExpired) {
		t.Fatalf("Status(forceSync) err = %v, want ErrSessionExpired", err)
	}
	env.aoc.SetError(nil)

	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(expired) error = %v", err)
	}
	if _, err := env.rec.PostNextProblem(ctx); !errors.Is(err, vault.ErrSessionExpired) {
		t.Fatalf("PostNextProblem(expired) err = %v, want ErrSessionExpired", err)
	}
}

func TestConcurrentReconcileAndPostNextProblem(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers*2)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				if err := env.rec.ReconcileOnce(ctx); err != nil {
					errs <- err
				}
			} else {
				resp, err := env.rec.PostNextProblem(ctx)
				if err != nil {
					errs <- err
					return
				}
				if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED &&
					resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ALREADY_ACTIVE {
					errs <- fmt.Errorf("unexpected action %v", resp.GetAction())
				}
			}
			_, _, _ = env.rec.Status()
			_ = env.rec.MetricsSnapshot()
			_ = env.rec.ReconcilerMetricsSnapshot()
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent call failed: %v", err)
	}

	issues, err := env.gh.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues() error = %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("expected exactly 1 open issue, got %d", len(issues))
	}
	iss := issues[0]
	if iss.Title != "Solve 2015 Day 1 Part 1" {
		t.Fatalf("Title = %q, want %q", iss.Title, "Solve 2015 Day 1 Part 1")
	}
	if !slices.Equal(iss.Assignees, []string{DefaultAssignee}) {
		t.Fatalf("Assignees = %v, want [%s]", iss.Assignees, DefaultAssignee)
	}
	if !slices.Equal(iss.Labels, []string{DefaultSolverLabel}) {
		t.Fatalf("Labels = %v, want [%s]", iss.Labels, DefaultSolverLabel)
	}
	if !strings.Contains(iss.Body, "aocctl spec --year 2015 --day 1 --part 1") {
		t.Fatalf("Body missing spec pointer: %s", iss.Body)
	}
	if !strings.Contains(iss.Body, "Refs #") {
		t.Fatalf("Body missing Refs #<N> workflow note: %s", iss.Body)
	}
	if !strings.Contains(iss.Body, "`seraphine-adventofcode-agentic-solve`") {
		t.Fatalf("Body missing default solver label: %s", iss.Body)
	}
	if strings.Contains(iss.Body, "`seraphine-solver`") {
		t.Fatalf("Body unexpectedly contained legacy label: %s", iss.Body)
	}
	if strings.Contains(iss.Body, "((()") || strings.Contains(iss.Body, "test-session") {
		t.Fatalf("Body leaked input or cookie: %s", iss.Body)
	}
}

func TestDriftAdoption(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)

	// Pre-create an open matching issue without DefaultSolverLabel (already removed by contributor)
	// and verify OpenedAtUnix == 0 falls back to now.Unix().
	var preID int64
	env.gh.getFn = func(ctx context.Context, issueNumber int64) (*github.Issue, error) {
		iss, err := env.gh.FakeClient.GetIssue(ctx, issueNumber)
		if err == nil {
			iss.OpenedAtUnix = 0
		}
		return iss, err
	}
	env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
		Title:     "Solve 2015 Day 1 Part 1",
		Body:      "pre-existing issue",
		Labels:    []string{"custom-label"},
		Assignees: []string{DefaultAssignee},
	})
	openList, _ := env.gh.ListOpenIssues(ctx)
	preID = openList[0].Number

	// Wrap ListOpenIssues via a custom GH client to simulate OpenedAtUnix == 0 on ListOpenIssues too.
	zeroOpenGH := &zeroOpenedAtGitHub{GitHubClient: env.gh.FakeClient}
	r := New(Deps{
		Store:    env.st,
		Vault:    env.vault,
		Throttle: env.throttle,
		GitHub:   zeroOpenGH,
		Tracker:  env.tracker,
		Solver:   env.solver,
	}, Config{DryRunSubmit: true, Now: env.clock.Now, Recorder: env.recorder})

	if err := r.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := r.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED {
		t.Fatalf("Action = %v, want ADOPTED", resp.GetAction())
	}
	if resp.GetActiveIssue().GetIssueId() != preID {
		t.Fatalf("ActiveIssue.IssueId = %d, want %d", resp.GetActiveIssue().GetIssueId(), preID)
	}
	if resp.GetActiveIssue().GetOpenedAtUnix() != env.clock.Now().Unix() {
		t.Fatalf("OpenedAtUnix = %d, want fallback %d", resp.GetActiveIssue().GetOpenedAtUnix(), env.clock.Now().Unix())
	}

	// Ensure no duplicate issue was created and existing labels were preserved (no DefaultSolverLabel re-added).
	issues, _ := env.gh.ListOpenIssues(ctx)
	if len(issues) != 1 {
		t.Fatalf("expected 1 open issue, got %d", len(issues))
	}
	if slices.Contains(issues[0].Labels, DefaultSolverLabel) {
		t.Fatalf("expected %s NOT to be re-added on adoption, labels = %v", DefaultSolverLabel, issues[0].Labels)
	}
	if !slices.Contains(issues[0].Labels, "custom-label") {
		t.Fatalf("expected custom-label preserved, labels = %v", issues[0].Labels)
	}

	stored, ok := readActiveIssueFromStore(t, env.st)
	if !ok || stored.GetIssueId() != preID {
		t.Fatalf("StoredActiveIssue = (%v, %v), want issue %d", stored, ok, preID)
	}
}

type zeroOpenedAtGitHub struct {
	github.GitHubClient
}

func (z *zeroOpenedAtGitHub) ListOpenIssues(ctx context.Context) ([]*github.Issue, error) {
	issues, err := z.GitHubClient.ListOpenIssues(ctx)
	if err != nil {
		return nil, err
	}
	for _, iss := range issues {
		iss.OpenedAtUnix = 0
	}
	return issues, nil
}

func TestManualCloseAndNotFoundRecovery(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	firstID := resp.GetActiveIssue().GetIssueId()

	// Case 1: Manually closed on GitHub.
	if err := env.gh.CloseIssue(ctx, firstID); err != nil {
		t.Fatalf("CloseIssue() error = %v", err)
	}
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(closed) error = %v", err)
	}
	if _, ok := readActiveIssueFromStore(t, env.st); ok {
		t.Fatalf("expected active_issue cleared after manual close")
	}

	// Next tick opens a fresh issue.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(reopen) error = %v", err)
	}
	stored, ok := readActiveIssueFromStore(t, env.st)
	if !ok || stored.GetIssueId() == firstID {
		t.Fatalf("expected fresh issue opened, got (%v, %v)", stored, ok)
	}
	secondID := stored.GetIssueId()

	// Case 2: ErrIssueNotFound from GetIssue.
	env.gh.getFn = func(ctx context.Context, issueNumber int64) (*github.Issue, error) {
		if issueNumber == secondID {
			return nil, github.ErrIssueNotFound
		}
		return env.gh.FakeClient.GetIssue(ctx, issueNumber)
	}
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(not found) error = %v", err)
	}
	if _, ok := readActiveIssueFromStore(t, env.st); ok {
		t.Fatalf("expected active_issue cleared after ErrIssueNotFound")
	}
}

func TestTransientAddLabelFailureRecovery(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)

	var createCount int
	env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
		createCount++
		reqNoLabel := req
		reqNoLabel.Labels = nil
		id, err := env.gh.FakeClient.CreateIssue(ctx, reqNoLabel)
		if err != nil {
			return 0, err
		}
		return id, errors.New("transient add label failed")
	}

	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	if err := env.rec.ReconcileOnce(ctx); err == nil {
		t.Fatalf("expected ReconcileOnce() to surface transient AddLabel error")
	}

	stored, ok := readActiveIssueFromStore(t, env.st)
	if !ok || stored.GetIssueId() == 0 {
		t.Fatalf("expected StoredActiveIssue persisted despite transient AddLabel error")
	}
	id := stored.GetIssueId()

	// Second tick repairs missing DefaultSolverLabel without creating a duplicate or invoking solver.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(repair) error = %v", err)
	}
	if createCount != 1 {
		t.Fatalf("CreateIssue called %d times, want 1", createCount)
	}
	iss, err := env.gh.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue() error = %v", err)
	}
	if !slices.Contains(iss.Labels, DefaultSolverLabel) {
		t.Fatalf("expected %s repaired onto issue, labels = %v", DefaultSolverLabel, iss.Labels)
	}
	if len(env.solver.SolveCalls()) != 0 {
		t.Fatalf("expected solver not invoked during label repair")
	}
}

func TestBatonPassAndReadinessGate(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	// Open issue -> phase CODING.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(open) error = %v", err)
	}
	st, _, _ := env.rec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
		t.Fatalf("phase = %v, want CODING", st.GetPhase())
	}

	// Remove DefaultSolverLabel while solver unregistered -> WAITING_FOR_DEPLOY.
	if err := env.gh.RemoveLabel(ctx, st.GetIssueId(), DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel() error = %v", err)
	}
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(unregistered) error = %v", err)
	}
	st, _, _ = env.rec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
		t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
	}

	// Register solver without capability (2015,1,1) -> WAITING_FOR_DEPLOY.
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(missing cap) error = %v", err)
	}
	st, _, _ = env.rec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
		t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
	}

	// Register with capability then advance clock past staleness threshold -> WAITING_FOR_DEPLOY.
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.clock.Advance(state.DefaultStalenessThreshold + time.Second)
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(stale) error = %v", err)
	}
	st, _, _ = env.rec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
		t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
	}
	if len(env.solver.SolveCalls()) != 0 {
		t.Fatalf("expected 0 Solve calls while waiting for deploy")
	}

	// Fresh heartbeat with capability -> Solve invoked!
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(ready) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 1 {
		t.Fatalf("SolveCalls = %d, want 1", len(env.solver.SolveCalls()))
	}
}

func TestDryRunDedupThenLiveSubmit(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	id := resp.GetActiveIssue().GetIssueId()
	if err := env.gh.RemoveLabel(ctx, id, DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel() error = %v", err)
	}

	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "232", DurationMs: 7, BuildVersion: "v1"})

	// First dry-run tick runs solver once, skips AoC & comments.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(dry-run 1) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 1 {
		t.Fatalf("SolveCalls = %d, want 1", len(env.solver.SolveCalls()))
	}
	if len(env.aoc.Submissions()) != 0 {
		t.Fatalf("expected 0 AoC submissions in dry-run")
	}
	st, dryRun, _ := env.rec.Status()
	if !dryRun || st.GetLastDryRunVersion() != "v1" || st.GetLastTestedVersion() != "" {
		t.Fatalf("unexpected dry-run status: st=%v dryRun=%v", st, dryRun)
	}

	// Second dry-run tick on same v1 is deduped.
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(dry-run 2) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 1 {
		t.Fatalf("expected SolveCalls still 1 (deduped), got %d", len(env.solver.SolveCalls()))
	}

	// Flip --dry-run-submit=false with same deployed v1 -> immediately submits live!
	liveRec := env.newReconciler(false)
	if err := liveRec.Hydrate(ctx); err != nil {
		t.Fatalf("live Hydrate() error = %v", err)
	}
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
	if err := liveRec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("live ReconcileOnce(v1) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 2 {
		t.Fatalf("expected SolveCalls = 2 after flip to live, got %d", len(env.solver.SolveCalls()))
	}
	if len(env.aoc.Submissions()) != 1 {
		t.Fatalf("expected 1 live AoC submission on v1, got %d", len(env.aoc.Submissions()))
	}
	st, _, _ = liveRec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || st.GetWrongAnswerRetries() != 1 || st.GetAttemptCycle() != 1 {
		t.Fatalf("expected CODING with WrongAnswerRetries=1 Cycle=1 after wrong answer, got %+v", st)
	}

	// Agent iterates and removes DefaultSolverLabel, but v1 is still deduped by LastTestedVersion == "v1".
	if err := env.gh.RemoveLabel(ctx, id, DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel(after retry) error = %v", err)
	}

	// Advance past cooldown: still v1 -> skipped because LastTestedVersion == "v1".
	env.clock.Advance(2 * time.Minute)
	if err := liveRec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("live ReconcileOnce(v1 repeat) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 2 {
		t.Fatalf("expected SolveCalls still 2 for already-tested v1, got %d", len(env.solver.SolveCalls()))
	}

	// Deploy v2 -> triggers fresh solve and live submit.
	env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "233", DurationMs: 4, BuildVersion: "v2"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
	if err := liveRec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("live ReconcileOnce(v2) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 3 {
		t.Fatalf("expected SolveCalls = 3 for v2, got %d", len(env.solver.SolveCalls()))
	}
	if len(env.aoc.Submissions()) != 2 {
		t.Fatalf("expected 2 AoC submissions, got %d", len(env.aoc.Submissions()))
	}
}

func TestCorrectSubmissionAdvancesToPart2(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	p1ID := resp.GetActiveIssue().GetIssueId()
	if err := env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel() error = %v", err)
	}

	env.tracker.Register("v1.0.1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "  280 \n", DurationMs: 12, BuildVersion: "v1.0.1"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce() error = %v", err)
	}

	// Trimmed answer submitted.
	subs := env.aoc.Submissions()
	if len(subs) != 1 || subs[0].Answer != "280" {
		t.Fatalf("Submissions = %+v, want trimmed '280'", subs)
	}

	// Solution persisted.
	sols := readSolutionsFromStore(t, env.st)
	sol := sols.GetEntries()[puzzle.KeyString(2015, 1, 1)]
	if sol == nil || sol.GetAnswer() != "280" || sol.GetBuildVersion() != "v1.0.1" {
		t.Fatalf("VerifiedSolution = %v, want answer=280 build=v1.0.1", sol)
	}

	// Star recorded in vault.
	if !env.vault.IsPuzzleSolved(2015, 1, 1) {
		t.Fatalf("expected IsPuzzleSolved(2015, 1, 1) == true")
	}

	// Metrics recorded.
	if val, _, ok := gatherMetricValue(t, env.recorder, "aoc_agentic_submissions_total", "outcome", string(aoc.OutcomeCorrect)); !ok || val != 1 {
		t.Fatalf("submissions_total{outcome=correct} = (%v, %v), want 1", val, ok)
	}
	if _, cnt, ok := gatherMetricValue(t, env.recorder, "aoc_agentic_solve_duration_ms", "result", metrics.SolveResultOK); !ok || cnt != 1 {
		t.Fatalf("solve_duration_ms{result=ok} count = (%v, %v), want 1", cnt, ok)
	}

	// Part 1 issue commented and closed.
	p1Iss, err := env.gh.GetIssue(ctx, p1ID)
	if err != nil {
		t.Fatalf("GetIssue(p1) error = %v", err)
	}
	if p1Iss.State != github.IssueStateClosed {
		t.Fatalf("p1 State = %v, want closed", p1Iss.State)
	}
	if len(p1Iss.Comments) != 1 || !strings.Contains(p1Iss.Comments[0].Body, "v1.0.1") || strings.Contains(p1Iss.Comments[0].Body, "((()") {
		t.Fatalf("unexpected p1 comments: %+v", p1Iss.Comments)
	}

	// Immediately opened Part 2 issue.
	openIssues, err := env.gh.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues() error = %v", err)
	}
	if len(openIssues) != 1 || openIssues[0].Title != "Solve 2015 Day 1 Part 2" {
		t.Fatalf("openIssues = %+v, want Solve 2015 Day 1 Part 2", openIssues)
	}
	if !slices.Contains(openIssues[0].Labels, DefaultSolverLabel) || !slices.Contains(openIssues[0].Assignees, DefaultAssignee) {
		t.Fatalf("Part 2 issue missing label/assignee: %+v", openIssues[0])
	}
}

func TestAlreadySolvedAndCrashRecovery(t *testing.T) {
	ctx := context.Background()

	// Case A: Crash recovery guard when vault already knows puzzle is solved.
	t.Run("crash_recovery_guard", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		p1ID := resp.GetActiveIssue().GetIssueId()

		if err := env.vault.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
			t.Fatalf("RecordSolvedStar() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		p1Iss, _ := env.gh.GetIssue(ctx, p1ID)
		if p1Iss.State != github.IssueStateClosed {
			t.Fatalf("expected p1 closed via crash-recovery guard")
		}
		if len(env.solver.SolveCalls()) != 0 || len(env.aoc.Submissions()) != 0 {
			t.Fatalf("expected no solver or AoC submit calls on crash-recovery guard")
		}
		openIssues, _ := env.gh.ListOpenIssues(ctx)
		if len(openIssues) != 1 || openIssues[0].Title != "Solve 2015 Day 1 Part 2" {
			t.Fatalf("expected advancement to Part 2, openIssues = %+v", openIssues)
		}
	})

	// Case B: AoC returns ALREADY_SOLVED -> ResyncYear, brief comment, close, advance to Part 2.
	t.Run("already_solved_outcome", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		p1ID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeAlreadySolved})
		env.aoc.SetStars(2015, &aoc.StarCalendar{Year: 2015, Stars: map[int32]int32{1: 1}})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		if env.aoc.StarsCalls() < 1 {
			t.Fatalf("expected ResyncYear to invoke FetchStars")
		}
		p1Iss, _ := env.gh.GetIssue(ctx, p1ID)
		if p1Iss.State != github.IssueStateClosed || len(p1Iss.Comments) != 1 {
			t.Fatalf("expected p1 closed with 1 comment, got state=%v comments=%d", p1Iss.State, len(p1Iss.Comments))
		}
		openIssues, _ := env.gh.ListOpenIssues(ctx)
		if len(openIssues) != 1 || openIssues[0].Title != "Solve 2015 Day 1 Part 2" {
			t.Fatalf("expected Part 2 opened, openIssues = %+v", openIssues)
		}
	})
}

func TestRateLimitedCooldownPersistenceAndRetry(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	id := resp.GetActiveIssue().GetIssueId()
	_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 3, BuildVersion: "v1"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{
		Outcome:      aoc.OutcomeRateLimited,
		WaitDuration: 90 * time.Second,
	})

	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(rate limited) error = %v", err)
	}
	st, _, allowUnix := env.rec.Status()
	if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN {
		t.Fatalf("phase = %v, want WAITING_COOLDOWN", st.GetPhase())
	}
	if st.GetLastTestedVersion() != "" {
		t.Fatalf("LastTestedVersion = %q, want empty on RATE_LIMITED", st.GetLastTestedVersion())
	}
	if allowUnix != env.clock.Now().Add(90*time.Second).Unix() {
		t.Fatalf("nextSubmitAllowedUnix = %d, want %d", allowUnix, env.clock.Now().Add(90*time.Second).Unix())
	}

	// Restart simulation with fresh Reconciler over same store: skips solver during cooldown.
	restarted := env.newReconciler(false)
	if err := restarted.Hydrate(ctx); err != nil {
		t.Fatalf("restarted.Hydrate() error = %v", err)
	}
	_, _, rAllow := restarted.Status()
	if rAllow != allowUnix {
		t.Fatalf("restarted nextSubmitAllowedUnix = %d, want %d", rAllow, allowUnix)
	}
	if err := restarted.ReconcileOnce(ctx); err != nil {
		t.Fatalf("restarted.ReconcileOnce(during cooldown) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 1 {
		t.Fatalf("expected solver skipped during cooldown, SolveCalls = %d", len(env.solver.SolveCalls()))
	}

	// Advance past 90s (keeping solver heartbeat fresh) -> retries v1 and succeeds.
	env.clock.Advance(91 * time.Second)
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
	if err := restarted.ReconcileOnce(ctx); err != nil {
		t.Fatalf("restarted.ReconcileOnce(after cooldown) error = %v", err)
	}
	if len(env.solver.SolveCalls()) != 2 {
		t.Fatalf("expected solver invoked after cooldown, SolveCalls = %d", len(env.solver.SolveCalls()))
	}
	if !env.vault.IsPuzzleSolved(2015, 1, 1) {
		t.Fatalf("expected puzzle solved after cooldown retry")
	}
}

func TestAuthExpiredCircuitBreaker(t *testing.T) {
	ctx := context.Background()

	t.Run("submit_auth_expired", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeAuthExpired})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(auth expired) error = %v", err)
		}
		if _, ok := readActiveIssueFromStore(t, env.st); !ok {
			t.Fatalf("expected active issue preserved on AUTH_EXPIRED")
		}
		iss, _ := env.gh.GetIssue(ctx, id)
		if iss.State != github.IssueStateOpen {
			t.Fatalf("expected issue kept open on AUTH_EXPIRED")
		}
		st, _, _ := env.rec.Status()
		if st.GetLastTestedVersion() != "" {
			t.Fatalf("LastTestedVersion = %q, want empty on AUTH_EXPIRED", st.GetLastTestedVersion())
		}
	})

	t.Run("input_fetch_auth_expired", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.aoc.SetError(aoc.ErrAuthExpired)

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(input auth expired) error = %v", err)
		}
		if _, ok := readActiveIssueFromStore(t, env.st); !ok {
			t.Fatalf("expected active issue preserved when input fetch hits ErrSessionExpired")
		}
	})
}

func TestInterimErrorHandlingAndSanitization(t *testing.T) {
	ctx := context.Background()

	t.Run("wrong_too_high_too_low", func(t *testing.T) {
		for _, outcome := range []aoc.SubmitOutcome{aoc.OutcomeWrong, aoc.OutcomeTooHigh, aoc.OutcomeTooLow} {
			t.Run(string(outcome), func(t *testing.T) {
				env := newTestEnv(t, false)
				env.seedValidCookie(t)
				_ = env.rec.Hydrate(ctx)
				resp, _ := env.rec.PostNextProblem(ctx)
				id := resp.GetActiveIssue().GetIssueId()
				_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

				env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "99", DurationMs: 5, BuildVersion: "v1"})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: outcome})

				if err := env.rec.ReconcileOnce(ctx); err != nil {
					t.Fatalf("ReconcileOnce(%s) error = %v", outcome, err)
				}
				st, _, allowUnix := env.rec.Status()
				if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
					t.Fatalf("phase = %v, want CODING", st.GetPhase())
				}
				if st.GetLastTestedVersion() != "v1" {
					t.Fatalf("LastTestedVersion = %q, want v1", st.GetLastTestedVersion())
				}
				if st.GetWrongAnswerRetries() != 1 || st.GetMaxWrongAnswerRetries() != DefaultMaxWrongAnswerRetries || st.GetRuntimeRetries() != 0 || st.GetMaxRuntimeRetries() != DefaultMaxRuntimeRetries || st.GetAttemptCycle() != 1 {
					t.Fatalf("unexpected retry status = %+v", st)
				}
				if allowUnix != env.clock.Now().Add(aoc.DefaultSubmitCooldown).Unix() {
					t.Fatalf("cooldown = %d, want DefaultSubmitCooldown", allowUnix)
				}
				iss, _ := env.gh.GetIssue(ctx, id)
				if iss.State != github.IssueStateOpen || len(iss.Comments) != 1 {
					t.Fatalf("expected open issue with 1 comment, state=%v comments=%d", iss.State, len(iss.Comments))
				}
				if !slices.Contains(iss.Labels, DefaultSolverLabel) || slices.Contains(iss.Labels, DefaultStuckLabel) {
					t.Fatalf("expected %s re-applied and no %s, labels = %v", DefaultSolverLabel, DefaultStuckLabel, iss.Labels)
				}
			})
		}
	})

	t.Run("timeout_error_empty_answer_and_sanitization", func(t *testing.T) {
		secretCookie := "session=" + strings.Repeat("a", 64)
		rawInputLine := "secret-puzzle-input-line-12345"

		cases := []struct {
			name       string
			dryRun     bool
			setup      func(env *testEnv)
			wantResult string
		}{
			{
				name:   "solver_timeout_live",
				dryRun: false,
				setup: func(env *testEnv) {
					env.solver.SetBlockUntilCancel(true)
				},
				wantResult: metrics.SolveResultTimeout,
			},
			{
				name:   "solver_error_sanitized_live",
				dryRun: false,
				setup: func(env *testEnv) {
					env.solver.SetSolveError(fmt.Errorf("failed on input %s with %s and Authorization: Bearer supersecret\x00\x1b[31m", rawInputLine, secretCookie))
				},
				wantResult: metrics.SolveResultError,
			},
			{
				name:   "empty_whitespace_answer_live",
				dryRun: false,
				setup: func(env *testEnv) {
					env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: " \t\n ", DurationMs: 1, BuildVersion: "v1"})
				},
				wantResult: metrics.SolveResultEmptyAnswer,
			},
			{
				name:   "empty_answer_dry_run",
				dryRun: true,
				setup: func(env *testEnv) {
					env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "   ", DurationMs: 1, BuildVersion: "v1"})
				},
				wantResult: metrics.SolveResultEmptyAnswer,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				env := newTestEnv(t, tc.dryRun)
				env.aoc.SetInput(2015, 1, []byte(rawInputLine+"\nother-line\n"))
				env.rec = env.newReconciler(tc.dryRun, func(c *Config) {
					c.SolveTimeout = 25 * time.Millisecond
				})
				env.seedValidCookie(t)
				_ = env.rec.Hydrate(ctx)
				resp, _ := env.rec.PostNextProblem(ctx)
				id := resp.GetActiveIssue().GetIssueId()
				_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

				env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				tc.setup(env)

				if err := env.rec.ReconcileOnce(ctx); err != nil {
					t.Fatalf("ReconcileOnce() error = %v", err)
				}
				if len(env.aoc.Submissions()) != 0 {
					t.Fatalf("expected 0 AoC submissions, got %d", len(env.aoc.Submissions()))
				}
				if _, cnt, ok := gatherMetricValue(t, env.recorder, "aoc_agentic_solve_duration_ms", "result", tc.wantResult); !ok || cnt != 1 {
					t.Fatalf("solve_duration_ms{result=%s} = (%d, %v), want 1", tc.wantResult, cnt, ok)
				}

				st, _, _ := env.rec.Status()
				iss, _ := env.gh.GetIssue(ctx, id)
				if tc.dryRun {
					if st.GetLastDryRunVersion() != "v1" || len(iss.Comments) != 0 {
						t.Fatalf("dry-run expected LastDryRunVersion=v1 and 0 comments, got st=%v comments=%d", st, len(iss.Comments))
					}
				} else {
					if st.GetLastTestedVersion() != "v1" || st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
						t.Fatalf("live expected LastTestedVersion=v1 and CODING, got st=%v", st)
					}
					if st.GetRuntimeRetries() != 1 || st.GetWrongAnswerRetries() != 0 || st.GetMaxWrongAnswerRetries() != DefaultMaxWrongAnswerRetries || st.GetMaxRuntimeRetries() != DefaultMaxRuntimeRetries || st.GetAttemptCycle() != 1 {
						t.Fatalf("unexpected runtime retry status = %+v", st)
					}
					if len(iss.Comments) != 1 || iss.State != github.IssueStateOpen {
						t.Fatalf("expected open issue with 1 comment, state=%v comments=%d", iss.State, len(iss.Comments))
					}
					if !slices.Contains(iss.Labels, DefaultSolverLabel) || slices.Contains(iss.Labels, DefaultStuckLabel) {
						t.Fatalf("expected %s re-applied and no %s, labels = %v", DefaultSolverLabel, DefaultStuckLabel, iss.Labels)
					}
					body := iss.Comments[0].Body
					if strings.Contains(body, rawInputLine) || strings.Contains(body, secretCookie) || strings.Contains(body, "supersecret") || strings.ContainsAny(body, "\x00\x1b") {
						t.Fatalf("comment leaked sensitive data or control chars: %q", body)
					}
				}
			})
		}
	})

	t.Run("transient_unavailable_and_parse_error_backoff", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(status.Error(codes.Unavailable, "pod restarting"))

		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected error on codes.Unavailable")
		}
		st, _, _ := env.rec.Status()
		iss, _ := env.gh.GetIssue(ctx, id)
		if st.GetLastTestedVersion() != "" || len(iss.Comments) != 0 {
			t.Fatalf("expected no version bump or comment on Unavailable, got st=%v comments=%d", st, len(iss.Comments))
		}

		// Clear solver error, inject malformed HTML from AoC -> 60s DefaultErrorBackoff, version untouched.
		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			return nil, aoc.ErrParseFailed
		})

		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected error on ErrParseFailed")
		}
		st, _, allowUnix := env.rec.Status()
		if st.GetLastTestedVersion() != "" {
			t.Fatalf("LastTestedVersion = %q, want empty on ErrParseFailed", st.GetLastTestedVersion())
		}
		if allowUnix != env.clock.Now().Add(aoc.DefaultErrorBackoff).Unix() {
			t.Fatalf("backoff = %d, want DefaultErrorBackoff", allowUnix)
		}

		// Advance past 60s backoff and succeed.
		env.clock.Advance(aoc.DefaultErrorBackoff + time.Second)
		env.aoc.SetSubmitFunc(nil)
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(after backoff) error = %v", err)
		}
		if !env.vault.IsPuzzleSolved(2015, 1, 1) {
			t.Fatalf("expected puzzle solved after backoff")
		}
	})
}

func TestFinalDayPart2AutoClaim(t *testing.T) {
	ctx := context.Background()

	seedCompleteYear := func(aocFake *aoc.FakeClient, year int32, skipFinalPart2 bool) {
		days := puzzle.DaysInYear(year)
		dayMap := make(map[int32]int32, days)
		var total int32
		for d := int32(1); d <= days; d++ {
			stars := int32(2)
			if skipFinalPart2 && d == days {
				stars = 1
			}
			dayMap[d] = stars
			total += stars
		}
		aocFake.SetStars(year, &aoc.StarCalendar{Year: year, Stars: dayMap})
	}

	t.Run("2015_day25_part2_dry_run_cooldown_and_live", func(t *testing.T) {
		env := newTestEnv(t, true)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		// Dry-run auto-claim returns NONE ("dry_run_auto_claim") and skips POST /answer and GitHub issue creation.
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(dry-run auto-claim) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE || resp.GetReason() != "dry_run_auto_claim" {
			t.Fatalf("resp = %v, want NONE/dry_run_auto_claim", resp)
		}
		// Repeated tick dedupes dry-run log and still makes 0 submissions / 0 issues.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dry-run repeat) error = %v", err)
		}
		if len(env.aoc.Submissions()) != 0 {
			t.Fatalf("expected 0 submissions in dry-run auto-claim")
		}
		issues, _ := env.gh.ListOpenIssues(ctx)
		if len(issues) != 0 {
			t.Fatalf("expected 0 GitHub issues for final-day Part 2")
		}

		// Live with active cooldown defers.
		liveRec := env.newReconciler(false)
		_ = liveRec.Hydrate(ctx)
		_, _ = env.throttle.SetSubmitCooldown(ctx, 30*time.Second)
		resp, err = liveRec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(cooldown) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE || resp.GetReason() != "cooldown_active" {
			t.Fatalf("resp = %v, want NONE/cooldown_active", resp)
		}

		// Advance past cooldown -> live auto-claim submits "0", records star 50, persists auto-claim solution.
		env.clock.Advance(31 * time.Second)
		env.aoc.SetSubmitResult(2015, 25, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		resp, err = liveRec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(live auto-claim) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}
		if cp := resp.GetClaimedPuzzle(); cp.GetYear() != 2015 || cp.GetDay() != 25 || cp.GetPart() != 2 {
			t.Fatalf("ClaimedPuzzle = %v, want (2015,25,2)", cp)
		}
		subs := env.aoc.Submissions()
		if len(subs) != 1 || subs[0].Year != 2015 || subs[0].Day != 25 || subs[0].Part != 2 || subs[0].Answer != "0" {
			t.Fatalf("Submissions = %+v, want (2015,25,2,'0')", subs)
		}
		if !env.vault.IsPuzzleSolved(2015, 25, 2) {
			t.Fatalf("expected (2015,25,2) recorded as solved")
		}
		sols := readSolutionsFromStore(t, env.st)
		sol := sols.GetEntries()[puzzle.KeyString(2015, 25, 2)]
		if sol == nil || sol.GetBuildVersion() != AutoClaimBuildVersion {
			t.Fatalf("VerifiedSolution = %v, want BuildVersion=%q", sol, AutoClaimBuildVersion)
		}
		if val, _, ok := gatherMetricValue(t, env.recorder, "aoc_agentic_submissions_total", "outcome", string(aoc.OutcomeCorrect)); !ok || val != 1 {
			t.Fatalf("submissions_total{outcome=correct} = (%v, %v), want 1", val, ok)
		}
	})

	t.Run("2025_day12_part2_already_solved_and_rate_limit", func(t *testing.T) {
		env := newTestEnv(t, false)
		events := &aoc.EventSummary{YearStars: make(map[int32]int32)}
		for y := int32(2015); y <= 2024; y++ {
			seedCompleteYear(env.aoc, y, false)
			events.YearStars[y] = puzzle.MaxStarsInYear(y)
		}
		seedCompleteYear(env.aoc, 2025, true)
		events.YearStars[2025] = 23
		env.aoc.SetEvents(events)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		// First attempt returns RATE_LIMITED -> persists cooldown.
		env.aoc.SetSubmitResult(2025, 12, 2, &aoc.SubmitResult{
			Outcome:      aoc.OutcomeRateLimited,
			WaitDuration: 45 * time.Second,
		})
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(rate limited) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE {
			t.Fatalf("Action = %v, want NONE", resp.GetAction())
		}

		// Advance clock, return ALREADY_SOLVED -> ResyncYear + AUTO_CLAIMED.
		env.clock.Advance(46 * time.Second)
		env.aoc.SetSubmitResult(2025, 12, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeAlreadySolved})
		seedCompleteYear(env.aoc, 2025, false)

		resp, err = env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(2025 auto-claim already solved) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}
		if cp := resp.GetClaimedPuzzle(); cp.GetYear() != 2025 || cp.GetDay() != 12 || cp.GetPart() != 2 {
			t.Fatalf("ClaimedPuzzle = %v, want (2025,12,2)", cp)
		}
		if !env.vault.IsPuzzleSolved(2025, 12, 2) {
			t.Fatalf("expected (2025,12,2) solved after ResyncYear")
		}
	})

	t.Run("parse_failed_resync_confirms_solved", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		starsBefore := env.aoc.StarsCalls()
		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			seedCompleteYear(env.aoc, 2015, false)
			return nil, fmt.Errorf("%w: unrecognized submit response", aoc.ErrParseFailed)
		})

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(parse failed resync solved) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}
		if cp := resp.GetClaimedPuzzle(); cp.GetYear() != 2015 || cp.GetDay() != 25 || cp.GetPart() != 2 {
			t.Fatalf("ClaimedPuzzle = %v, want (2015,25,2)", cp)
		}
		if env.aoc.StarsCalls() <= starsBefore {
			t.Fatalf("expected ResyncYear to invoke FetchStars (before=%d, after=%d)", starsBefore, env.aoc.StarsCalls())
		}
		if !env.vault.IsPuzzleSolved(2015, 25, 2) {
			t.Fatalf("expected (2015,25,2) solved after ResyncYear")
		}
		sols := readSolutionsFromStore(t, env.st)
		sol := sols.GetEntries()[puzzle.KeyString(2015, 25, 2)]
		if sol == nil || sol.GetBuildVersion() != AutoClaimBuildVersion || sol.GetAnswer() != "0" {
			t.Fatalf("VerifiedSolution = %v, want Answer='0' and BuildVersion=%q", sol, AutoClaimBuildVersion)
		}
		if val, _, ok := gatherMetricValue(t, env.recorder, "aoc_agentic_submissions_total", "outcome", string(aoc.OutcomeCorrect)); !ok || val != 1 {
			t.Fatalf("submissions_total{outcome=correct} = (%v, %v), want 1", val, ok)
		}
		nextKey, _, _, err := env.vault.NextEligiblePuzzle(ctx)
		if err != nil {
			t.Fatalf("NextEligiblePuzzle() error = %v", err)
		}
		if nextKey.GetYear() != 2016 || nextKey.GetDay() != 1 || nextKey.GetPart() != 1 {
			t.Fatalf("NextEligiblePuzzle() = %v, want (2016,1,1)", nextKey)
		}
	})

	t.Run("parse_failed_resync_star_still_missing", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			return nil, fmt.Errorf("%w: unrecognized submit response", aoc.ErrParseFailed)
		})

		_, err := env.rec.PostNextProblem(ctx)
		if !errors.Is(err, aoc.ErrParseFailed) {
			t.Fatalf("PostNextProblem() err = %v, want ErrParseFailed", err)
		}
		if env.vault.IsPuzzleSolved(2015, 25, 2) {
			t.Fatalf("expected (2015,25,2) to remain unsolved")
		}
		sols := readSolutionsFromStore(t, env.st)
		if sol := sols.GetEntries()[puzzle.KeyString(2015, 25, 2)]; sol != nil {
			t.Fatalf("expected no VerifiedSolution for (2015,25,2), got %v", sol)
		}
		rem, _, err := env.throttle.SubmitCooldownRemaining(ctx)
		if err != nil || rem != aoc.DefaultErrorBackoff {
			t.Fatalf("SubmitCooldownRemaining() = (%v, %v), want (%v, nil)", rem, err, aoc.DefaultErrorBackoff)
		}
	})

	t.Run("parse_failed_resync_session_expired", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			env.aoc.SetValidSession("expired-after-submit")
			return nil, fmt.Errorf("%w: unrecognized submit response", aoc.ErrParseFailed)
		})

		_, err := env.rec.PostNextProblem(ctx)
		if !errors.Is(err, vault.ErrSessionExpired) {
			t.Fatalf("PostNextProblem() err = %v, want vault.ErrSessionExpired", err)
		}
		rem, _, err := env.throttle.SubmitCooldownRemaining(ctx)
		if err != nil || rem != 0 {
			t.Fatalf("SubmitCooldownRemaining() = (%v, %v), want (0, nil)", rem, err)
		}
	})
}

func TestRunLifecycleAndMetricsSnapshot(t *testing.T) {
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	env.rec = env.newReconciler(true, func(c *Config) {
		c.ReconcileInterval = 15 * time.Millisecond
	})
	if err := env.rec.Hydrate(context.Background()); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	snap := env.rec.MetricsSnapshot()
	if snap.HasActiveIssue {
		t.Fatalf("expected HasActiveIssue=false before Run")
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		env.rec.Run(ctx)
		close(done)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for {
		snap = env.rec.ReconcilerMetricsSnapshot()
		if snap.HasActiveIssue {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			<-done
			t.Fatalf("timed out waiting for Run() immediate startup tick to open active issue")
		}
		time.Sleep(5 * time.Millisecond)
	}

	env.clock.Advance(42 * time.Second)
	snap = env.rec.ReconcilerMetricsSnapshot()
	if !snap.HasActiveIssue || snap.ActiveIssueAgeSeconds < 42 {
		t.Fatalf("ReconcilerMetricsSnapshot() = %+v, want age >= 42s", snap)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Run() did not exit cleanly after context cancellation")
	}
}

func TestConfigDefaultsAndStatusSnapshotSync(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)

	if DefaultMaxWrongAnswerRetries != 5 {
		t.Fatalf("DefaultMaxWrongAnswerRetries = %d, want 5", DefaultMaxWrongAnswerRetries)
	}
	if DefaultMaxRuntimeRetries != 3 {
		t.Fatalf("DefaultMaxRuntimeRetries = %d, want 3", DefaultMaxRuntimeRetries)
	}

	// Default Config values reflected in Status().
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	id := resp.GetActiveIssue().GetIssueId()
	st, _, _ := env.rec.Status()
	if st.GetWrongAnswerRetries() != 0 || st.GetMaxWrongAnswerRetries() != 5 ||
		st.GetRuntimeRetries() != 0 || st.GetMaxRuntimeRetries() != 3 || st.GetAttemptCycle() != 1 {
		t.Fatalf("unexpected initial active status = %+v", st)
	}

	// Custom Config values + hydrate synchronization from persisted KeyAttempts.
	_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 4, BuildVersion: "v1"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Second})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce() error = %v", err)
	}

	customRec := env.newReconciler(false, func(c *Config) {
		c.MaxWrongAnswerRetries = 7
		c.MaxRuntimeRetries = 4
		c.StuckLabel = "custom-stuck"
	})
	if err := customRec.Hydrate(ctx); err != nil {
		t.Fatalf("customRec.Hydrate() error = %v", err)
	}
	st, _, _ = customRec.Status()
	if st.GetWrongAnswerRetries() != 1 || st.GetMaxWrongAnswerRetries() != 7 ||
		st.GetRuntimeRetries() != 0 || st.GetMaxRuntimeRetries() != 4 || st.GetAttemptCycle() != 1 {
		t.Fatalf("hydrated custom status = %+v", st)
	}

	// Closing issue clears active status and retry counters.
	_ = env.gh.CloseIssue(ctx, id)
	if err := customRec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(closed) error = %v", err)
	}
	st, _, _ = customRec.Status()
	if st.GetHasActive() || st.GetWrongAnswerRetries() != 0 || st.GetRuntimeRetries() != 0 || st.GetAttemptCycle() != 0 {
		t.Fatalf("expected cleared status after close, got %+v", st)
	}
}

func TestFailureTransitionsBoundsAndDuplicateGuard(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	env.rec = env.newReconciler(false, func(c *Config) {
		c.SolveTimeout = 25 * time.Millisecond
		c.MaxWrongAnswerRetries = 10
		c.MaxRuntimeRetries = 10
	})
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	id := resp.GetActiveIssue().GetIssueId()

	step := func(ver string, setup func()) {
		t.Helper()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register(ver, []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		setup()
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(%s) error = %v", ver, err)
		}
	}

	// 1. Timeout -> runtime_retries = 1, 0 AoC submits.
	step("v1", func() {
		env.solver.SetSolveError(nil)
		env.solver.SetBlockUntilCancel(true)
	})
	if len(env.aoc.Submissions()) != 0 {
		t.Fatalf("timeout burned AoC submissions: %d", len(env.aoc.Submissions()))
	}

	// 2. Runtime error -> runtime_retries = 2, 0 AoC submits.
	step("v2", func() {
		env.solver.SetBlockUntilCancel(false)
		env.solver.SetSolveError(errors.New("panic: index out of range"))
	})
	if len(env.aoc.Submissions()) != 0 {
		t.Fatalf("runtime error burned AoC submissions: %d", len(env.aoc.Submissions()))
	}

	// 3. Empty/whitespace answer -> runtime_retries = 3, 0 AoC submits.
	step("v3", func() {
		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: " \n\t ", DurationMs: 2, BuildVersion: "v3"})
	})
	if len(env.aoc.Submissions()) != 0 {
		t.Fatalf("empty answer burned AoC submissions: %d", len(env.aoc.Submissions()))
	}

	// 4. TOO_LOW ("10") -> wrong_answer_retries = 1, lower bound = 10.
	step("v4", func() {
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 3, BuildVersion: "v4"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
	})

	// 5. TOO_HIGH ("100") -> wrong_answer_retries = 2, upper bound = 100.
	step("v5", func() {
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: " 100\n", DurationMs: 4, BuildVersion: "v5"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
	})

	// 6. WRONG ("abc") -> wrong_answer_retries = 3, bounds unaffected.
	step("v6", func() {
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "abc", DurationMs: 5, BuildVersion: "v6"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
	})
	if len(env.aoc.Submissions()) != 3 {
		t.Fatalf("expected 3 AoC submissions before duplicate guard, got %d", len(env.aoc.Submissions()))
	}

	// 7. Duplicate of TOO_HIGH ("100") -> wrong_answer_retries = 4, 0 AoC submissions!
	step("v7", func() {
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "100", DurationMs: 6, BuildVersion: "v7"})
	})
	if len(env.aoc.Submissions()) != 3 {
		t.Fatalf("duplicate answer should skip AoC submission, got %d submissions", len(env.aoc.Submissions()))
	}

	att, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
	if !ok {
		t.Fatalf("expected StoredPuzzleAttempts persisted")
	}
	if att.GetRuntimeRetries() != 3 || att.GetWrongAnswerRetries() != 4 {
		t.Fatalf("retries = (wrong=%d, runtime=%d), want (4, 3)", att.GetWrongAnswerRetries(), att.GetRuntimeRetries())
	}
	if !att.GetBounds().GetHasLower() || att.GetBounds().GetLower() != 10 ||
		!att.GetBounds().GetHasUpper() || att.GetBounds().GetUpper() != 100 {
		t.Fatalf("bounds = %+v, want (10 < answer < 100)", att.GetBounds())
	}
	if att.GetRejectedAnswers()["10"] != string(aoc.OutcomeTooLow) ||
		att.GetRejectedAnswers()["100"] != string(aoc.OutcomeTooHigh) ||
		att.GetRejectedAnswers()["abc"] != string(aoc.OutcomeWrong) {
		t.Fatalf("RejectedAnswers = %v", att.GetRejectedAnswers())
	}
	if len(att.GetAttempts()) != 7 {
		t.Fatalf("len(Attempts) = %d, want 7", len(att.GetAttempts()))
	}
	lastAtt := att.GetAttempts()[6]
	if lastAtt.GetFailureClass() != FailureClassDuplicateAnswer || lastAtt.GetAocHint() != string(aoc.OutcomeTooHigh) {
		t.Fatalf("last attempt = %+v, want duplicate_answer with hint too_high", lastAtt)
	}

	iss, _ := env.gh.GetIssue(ctx, id)
	if len(iss.Comments) != 7 {
		t.Fatalf("len(Comments) = %d, want 7", len(iss.Comments))
	}
	dupBody := iss.Comments[6].Body
	if !strings.Contains(dupBody, FailureClassDuplicateAnswer) || !strings.Contains(dupBody, "too_high") || !strings.Contains(dupBody, "10 < answer < 100") {
		t.Fatalf("duplicate comment missing expected diagnostics: %s", dupBody)
	}
}

func TestIndependentMixedBudgetsAndParkAdvance(t *testing.T) {
	ctx := context.Background()

	runMixed := func(t *testing.T, finalIsRuntime bool, wantParkLabel string) {
		t.Helper()
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		p1ID := resp.GetActiveIssue().GetIssueId()

		verNum := 0
		nextBuild := func() string {
			verNum++
			ver := fmt.Sprintf("v%d", verNum)
			_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
			env.clock.Advance(2 * time.Minute)
			env.tracker.Register(ver, []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
			return ver
		}

		// 2 runtime failures (budget = 3) + 4 wrong answers (budget = 5) -> still retrying!
		for i := 0; i < 2; i++ {
			_ = nextBuild()
			env.solver.SetSolveError(errors.New("boom"))
			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("runtime fail %d error = %v", i+1, err)
			}
		}
		env.solver.SetSolveError(nil)
		for i := 0; i < 4; i++ {
			ver := nextBuild()
			ans := fmt.Sprintf("%d", 100+i)
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: ans, DurationMs: 2, BuildVersion: ver})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("wrong answer %d error = %v", i+1, err)
			}
		}

		st, _, _ := env.rec.Status()
		if st.GetIssueId() != p1ID || st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING ||
			st.GetWrongAnswerRetries() != 4 || st.GetRuntimeRetries() != 2 {
			t.Fatalf("expected still retrying at (4/5 wrong, 2/3 runtime), got %+v", st)
		}
		if len(env.vault.StuckEntries()) != 0 {
			t.Fatalf("expected 0 stuck entries before hitting limit")
		}

		// Exhaust either runtime (3rd) or wrong-answer (5th) budget -> PARK & advance!
		ver := nextBuild()
		if finalIsRuntime {
			env.solver.SetSolveError(errors.New("final crash"))
		} else {
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "200", DurationMs: 2, BuildVersion: ver})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("final failing ReconcileOnce() error = %v", err)
		}

		// Issue stays open, labeled stuck + failure:<category>, without DefaultSolverLabel.
		p1Iss, err := env.gh.GetIssue(ctx, p1ID)
		if err != nil {
			t.Fatalf("GetIssue(p1) error = %v", err)
		}
		if p1Iss.State != github.IssueStateOpen {
			t.Fatalf("parked issue state = %v, want open", p1Iss.State)
		}
		if !slices.Contains(p1Iss.Labels, DefaultStuckLabel) || !slices.Contains(p1Iss.Labels, wantParkLabel) {
			t.Fatalf("parked labels = %v, want %q and %q", p1Iss.Labels, DefaultStuckLabel, wantParkLabel)
		}
		if slices.Contains(p1Iss.Labels, DefaultSolverLabel) {
			t.Fatalf("parked issue must not retain %s, labels = %v", DefaultSolverLabel, p1Iss.Labels)
		}
		lastComment := p1Iss.Comments[len(p1Iss.Comments)-1].Body
		if !strings.Contains(lastComment, "Operator Recovery") || !strings.Contains(lastComment, "aocctl unstick --year 2015 --day 1 --part 1") {
			t.Fatalf("stuck summary comment missing recovery details: %s", lastComment)
		}

		// Vault recorded parked entry.
		stuck := env.vault.StuckEntries()
		if len(stuck) != 1 || stuck[0].GetIssueId() != p1ID || "failure:"+stuck[0].GetReason() != wantParkLabel {
			t.Fatalf("StuckEntries = %+v, want issue %d reason %s", stuck, p1ID, wantParkLabel)
		}

		// Immediately opened next eligible puzzle (2015-1-2 blocked by parked 2015-1-1 -> 2015-2-1).
		st, _, _ = env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() == p1ID {
			t.Fatalf("expected immediate advancement to next puzzle, status = %+v", st)
		}
		if st.GetPuzzle().GetYear() != 2015 || st.GetPuzzle().GetDay() != 2 || st.GetPuzzle().GetPart() != 1 {
			t.Fatalf("advanced puzzle = %+v, want (2015,2,1)", st.GetPuzzle())
		}
	}

	t.Run("3rd_runtime_parks", func(t *testing.T) {
		runMixed(t, true, "failure:runtime_error")
	})
	t.Run("5th_wrong_answer_parks", func(t *testing.T) {
		runMixed(t, false, "failure:wrong_answer")
	})
}

func TestTransientErrorsAndDryRunNeverBurnRetries(t *testing.T) {
	ctx := context.Background()

	t.Run("transient_errors_burn_zero_retries", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
			c.MaxRuntimeRetries = 1
		})
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})

		// 1. Solver Unavailable.
		env.solver.SetSolveError(status.Error(codes.Unavailable, "restarting"))
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected Unavailable error")
		}

		// 2. AoC RATE_LIMITED.
		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeRateLimited, WaitDuration: time.Second})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(RATE_LIMITED) error = %v", err)
		}

		// 3. AoC ErrParseFailed.
		env.clock.Advance(2 * time.Second)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			return nil, aoc.ErrParseFailed
		})
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected ErrParseFailed error")
		}
		env.aoc.SetSubmitFunc(nil)

		// 4. GitHub GetIssue error.
		env.gh.getFn = func(ctx context.Context, issueNumber int64) (*github.Issue, error) {
			return nil, errors.New("github 502")
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected github error")
		}
		env.gh.getFn = nil

		// 5. pstore error on KeyAttempts read -> returns error without parking or burning retries.
		env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
			if key == vault.KeyAttempts(2015, 1, 1) {
				return nil, errors.New("pstore read transient")
			}
			return env.st.MemoryStore.Read(ctx, key)
		}
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected pstore error")
		}
		env.st.readFn = nil

		// 6. AoC AUTH_EXPIRED.
		env.clock.Advance(2 * time.Second)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeAuthExpired})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(AUTH_EXPIRED) error = %v", err)
		}

		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() != id || st.GetWrongAnswerRetries() != 0 || st.GetRuntimeRetries() != 0 {
			t.Fatalf("transient errors modified budgets or parked issue: %+v", st)
		}
		if len(env.vault.StuckEntries()) != 0 {
			t.Fatalf("transient errors parked issue: %+v", env.vault.StuckEntries())
		}
		if _, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1); ok {
			t.Fatalf("expected no attempts persisted across transient errors")
		}
	})

	t.Run("dry_run_never_burns_retries_or_parks", func(t *testing.T) {
		env := newTestEnv(t, true)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(true, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
			c.MaxRuntimeRetries = 1
			c.SolveTimeout = 20 * time.Millisecond
		})
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(errors.New("dry-run fail"))
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dry-run err) error = %v", err)
		}
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "   ", DurationMs: 1, BuildVersion: "v2"})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dry-run empty) error = %v", err)
		}

		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() != id || st.GetWrongAnswerRetries() != 0 || st.GetRuntimeRetries() != 0 {
			t.Fatalf("dry-run burned retries or parked: %+v", st)
		}
		if len(env.vault.StuckEntries()) != 0 {
			t.Fatalf("dry-run parked issue: %+v", env.vault.StuckEntries())
		}
	})
}

func TestCrashRecoveryMidRetryAndMidPark(t *testing.T) {
	ctx := context.Background()

	t.Run("mid_retry_comment_failure_then_label_present_restart", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})

		// Fail GitHub CommentOnIssue after PendingAction=RETRY is persisted.
		env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
			return errors.New("github comment 500")
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected CommentOnIssue error")
		}
		stored, ok := readActiveIssueFromStore(t, env.st)
		if !ok || stored.GetPendingAction() != pb.PendingIssueAction_PENDING_ISSUE_ACTION_RETRY {
			t.Fatalf("expected PendingAction=RETRY persisted, got %+v", stored)
		}

		// Simulate controller restart: clear comment error, but fail KeyActiveIssue write AFTER CommentOnIssue + AddLabel succeed.
		env.gh.commentFn = nil
		env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
			if key == vault.KeyActiveIssue {
				return errors.New("pstore write active fail")
			}
			return env.st.MemoryStore.Write(ctx, key, val)
		}
		restarted1 := env.newReconciler(false)
		_ = restarted1.Hydrate(ctx)
		if err := restarted1.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected KeyActiveIssue write failure after GitHub mutations")
		}
		iss, _ := env.gh.GetIssue(ctx, id)
		if len(iss.Comments) != 1 || !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected 1 comment and %s label applied, got comments=%d labels=%v", DefaultSolverLabel, len(iss.Comments), iss.Labels)
		}

		// Simulate second restart with pstore recovered: skips duplicate comment because DefaultSolverLabel is already present, clears pending action!
		env.st.writeFn = nil
		restarted2 := env.newReconciler(false)
		_ = restarted2.Hydrate(ctx)
		if err := restarted2.ReconcileOnce(ctx); err != nil {
			t.Fatalf("restarted2.ReconcileOnce() error = %v", err)
		}

		iss, _ = env.gh.GetIssue(ctx, id)
		if len(iss.Comments) != 1 {
			t.Fatalf("expected NO duplicate comment on crash-resume, got %d comments", len(iss.Comments))
		}
		if !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected %s label present, got %v", DefaultSolverLabel, iss.Labels)
		}
		stored, _ = readActiveIssueFromStore(t, env.st)
		if stored.GetPendingAction() != pb.PendingIssueAction_PENDING_ISSUE_ACTION_UNSPECIFIED ||
			stored.GetLastTestedVersion() != "v1" || stored.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
			t.Fatalf("unexpected post-recovery StoredActiveIssue = %+v", stored)
		}
		att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if att.GetWrongAnswerRetries() != 1 || len(att.GetAttempts()) != 1 {
			t.Fatalf("expected no double-counted attempts, got retries=%d len=%d", att.GetWrongAnswerRetries(), len(att.GetAttempts()))
		}
	})

	t.Run("mid_park_comment_and_label_crash_recovery", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		p1ID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "99", DurationMs: 4, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})

		// Tick 1: fail AddLabel("failure:wrong_answer") AFTER stuck comment and stuck label succeeded.
		env.gh.addLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			if strings.HasPrefix(label, FailureLabelPrefix) {
				return errors.New("github add failure label failed")
			}
			return env.gh.FakeClient.AddLabel(ctx, issueNumber, label)
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected AddLabel(failure:*) error")
		}
		stored, ok := readActiveIssueFromStore(t, env.st)
		if !ok || stored.GetPendingAction() != pb.PendingIssueAction_PENDING_ISSUE_ACTION_PARK {
			t.Fatalf("expected PendingAction=PARK persisted, got %+v", stored)
		}
		if len(env.vault.StuckEntries()) != 0 {
			t.Fatalf("expected vault not yet parked before completion")
		}

		// Restart and recover: skips duplicate stuck comment because stuck label is already present, finishes park, advances to 2015-2-1.
		env.gh.addLabelFn = nil
		restarted := env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = restarted.Hydrate(ctx)
		if err := restarted.ReconcileOnce(ctx); err != nil {
			t.Fatalf("restarted.ReconcileOnce(park resume) error = %v", err)
		}

		p1Iss, _ := env.gh.GetIssue(ctx, p1ID)
		if len(p1Iss.Comments) != 1 {
			t.Fatalf("expected 1 stuck comment (no duplicate on resume), got %d", len(p1Iss.Comments))
		}
		if !slices.Contains(p1Iss.Labels, DefaultStuckLabel) || !slices.Contains(p1Iss.Labels, "failure:wrong_answer") || slices.Contains(p1Iss.Labels, DefaultSolverLabel) {
			t.Fatalf("unexpected labels on parked issue = %v", p1Iss.Labels)
		}
		if len(env.vault.StuckEntries()) != 1 {
			t.Fatalf("expected 1 parked entry in vault")
		}
		att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if att.GetWrongAnswerRetries() != 1 || len(att.GetAttempts()) != 1 {
			t.Fatalf("expected no double-counted attempts on mid-park crash, got retries=%d len=%d", att.GetWrongAnswerRetries(), len(att.GetAttempts()))
		}
		st, _, _ := restarted.Status()
		if !st.GetHasActive() || st.GetPuzzle().GetDay() != 2 {
			t.Fatalf("expected active issue advanced to Day 2, got %+v", st)
		}
	})

	t.Run("dedup_attempt_after_crash_before_pending_action_save", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)
		resp, _ := env.rec.PostNextProblem(ctx)
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)

		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "77", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Nanosecond})

		// Fail KeyActiveIssue write right after saveAttemptsLocked succeeds.
		env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
			if key == vault.KeyActiveIssue {
				return errors.New("crash before pending action persisted")
			}
			return env.st.MemoryStore.Write(ctx, key, val)
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected active issue write error")
		}
		env.st.writeFn = nil

		// Restart with same v1 (after cooldown): LastRecordedCycle/LastRecordedVersion prevents double counting.
		env.clock.Advance(time.Minute)
		restarted := env.newReconciler(false)
		_ = restarted.Hydrate(ctx)
		if err := restarted.ReconcileOnce(ctx); err != nil {
			t.Fatalf("restarted.ReconcileOnce() error = %v", err)
		}
		att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if att.GetWrongAnswerRetries() != 1 || len(att.GetAttempts()) != 1 {
			t.Fatalf("expected attempt deduplicated across crash, got retries=%d len=%d", att.GetWrongAnswerRetries(), len(att.GetAttempts()))
		}
	})
}

func TestUnstickPuzzleAndExistingIssueReuse(t *testing.T) {
	ctx := context.Background()

	t.Run("unstick_errors_non_preemption_and_open_issue_reuse", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
			c.MaxRuntimeRetries = 1
			c.Cycle2MaxWrongAnswerRetries = 1
			c.Cycle2MaxRuntimeRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		// Validation & error propagation.
		if _, err := env.rec.UnstickPuzzle(ctx, nil); !errors.Is(err, vault.ErrInvalidPuzzleKey) {
			t.Fatalf("UnstickPuzzle(nil) err = %v, want ErrInvalidPuzzleKey", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2014, Day: 1, Part: 1}); !errors.Is(err, vault.ErrInvalidPuzzleKey) {
			t.Fatalf("UnstickPuzzle(invalid) err = %v, want ErrInvalidPuzzleKey", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); !errors.Is(err, vault.ErrNotStuck) {
			t.Fatalf("UnstickPuzzle(not stuck) err = %v, want ErrNotStuck", err)
		}

		// Park 2015-1-1 -> opens 2015-2-1 as active issue.
		resp, _ := env.rec.PostNextProblem(ctx)
		p1ID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 3, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park 2015-1-1) error = %v", err)
		}

		st, _, _ := env.rec.Status()
		day2ID := st.GetIssueId()
		if !st.GetHasActive() || st.GetPuzzle().GetDay() != 2 || day2ID == p1ID {
			t.Fatalf("expected active issue 2015-2-1, got %+v", st)
		}

		// Unstick 2015-1-1 while 2015-2-1 is active -> must NOT disturb active issue!
		unstickResp, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
		if err != nil {
			t.Fatalf("UnstickPuzzle(2015-1-1) error = %v", err)
		}
		if unstickResp.GetIssueId() != p1ID || unstickResp.GetPreviousReason() != "wrong_answer" || unstickResp.GetRemainingStuckCount() != 0 {
			t.Fatalf("unstickResp = %+v", unstickResp)
		}
		st, _, _ = env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() != day2ID || st.GetPuzzle().GetDay() != 2 {
			t.Fatalf("UnstickPuzzle preempted active issue: %+v", st)
		}

		// Verify attempt cycle incremented & budgets reset while preserving rejected answers & bounds.
		att, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok || att.GetCycle() != 2 || att.GetWrongAnswerRetries() != 0 || att.GetRuntimeRetries() != 0 ||
			att.GetLastRecordedVersion() != "" || att.GetIssueId() != p1ID ||
			att.GetRejectedAnswers()["10"] != string(aoc.OutcomeTooLow) || att.GetBounds().GetLower() != 10 {
			t.Fatalf("unexpected unstuck StoredPuzzleAttempts = %+v", att)
		}

		// Now solve active 2015-2-1 -> closes prior parked p1ID and opens a fresh Cycle 2 issue for 2015-1-1!
		env.aoc.SetInput(2015, 2, []byte("1x1x1\n"))
		_ = env.gh.RemoveLabel(ctx, day2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 2, Part: 1}})
		env.solver.SetSolveResponse(2015, 2, 1, &pb.SolveResponse{Answer: "555", DurationMs: 2, BuildVersion: "v2"})
		env.aoc.SetSubmitResult(2015, 2, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-2-1) error = %v", err)
		}

		// Active issue should now be a NEW issue p2ID != p1ID for (2015,1,1) in CODING, cycle 2.
		st, _, _ = env.rec.Status()
		p2ID := st.GetIssueId()
		if !st.GetHasActive() || p2ID == p1ID || st.GetPuzzle().GetDay() != 1 ||
			st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || st.GetAttemptCycle() != 2 {
			t.Fatalf("expected fresh Cycle 2 issue != %d in CODING cycle 2, got %+v", p1ID, st)
		}
		p1Iss, _ := env.gh.GetIssue(ctx, p1ID)
		if p1Iss.State != github.IssueStateClosed {
			t.Fatalf("expected prior parked issue %d closed, got state %q", p1ID, p1Iss.State)
		}
		if !slices.Contains(p1Iss.Labels, DefaultStuckLabel) {
			t.Fatalf("expected %s retained on closed prior issue, labels = %v", DefaultStuckLabel, p1Iss.Labels)
		}
		hasFailureLbl := false
		for _, lbl := range p1Iss.Labels {
			if strings.HasPrefix(lbl, FailureLabelPrefix) {
				hasFailureLbl = true
				break
			}
		}
		if !hasFailureLbl {
			t.Fatalf("expected %s* label retained on closed prior issue, labels = %v", FailureLabelPrefix, p1Iss.Labels)
		}
		if len(p1Iss.Comments) < 2 {
			t.Fatalf("expected transition + cross-link comments on prior issue %d, got %d", p1ID, len(p1Iss.Comments))
		}
		transitionComment := p1Iss.Comments[len(p1Iss.Comments)-2].Body
		if !strings.Contains(transitionComment, "Cycle `2`") || !strings.Contains(transitionComment, "closing this prior cycle issue") {
			t.Fatalf("expected cycle transition comment, got %q", transitionComment)
		}
		crossLinkComment := p1Iss.Comments[len(p1Iss.Comments)-1].Body
		if !strings.Contains(crossLinkComment, fmt.Sprintf("#%d", p2ID)) || !strings.Contains(crossLinkComment, "Cycle `2`") {
			t.Fatalf("expected cross-link comment referencing #%d, got %q", p2ID, crossLinkComment)
		}

		p2Iss, _ := env.gh.GetIssue(ctx, p2ID)
		if p2Iss.State != github.IssueStateOpen || p2Iss.Title != "Solve 2015 Day 1 Part 1" {
			t.Fatalf("unexpected fresh issue %d: state=%q title=%q", p2ID, p2Iss.State, p2Iss.Title)
		}
		if !slices.Contains(p2Iss.Labels, DefaultSolverLabel) || !slices.Equal(p2Iss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("fresh issue labels=%v assignees=%v, want [%s] / [%s]", p2Iss.Labels, p2Iss.Assignees, DefaultSolverLabel, DefaultAssignee)
		}
		for _, want := range []string{"Clean-Slate Retry Cycle 2", "wrong answers `0/1`, runtime/timeout `0/1`", "`10` (`too_low`)", "answer > 10"} {
			if !strings.Contains(p2Iss.Body, want) {
				t.Fatalf("fresh Cycle 2 body missing %q:\n%s", want, p2Iss.Body)
			}
		}
		att, ok = readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok || att.GetIssueId() != p2ID {
			t.Fatalf("attempts.IssueId = %d, want %d", att.GetIssueId(), p2ID)
		}

		// Re-submitting "10" in Cycle 2 triggers duplicate_answer with 0 AoC submissions!
		subsBefore := len(env.aoc.Submissions())
		_ = env.gh.RemoveLabel(ctx, p2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 2, BuildVersion: "v3"})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dup in cycle 2) error = %v", err)
		}
		if len(env.aoc.Submissions()) != subsBefore {
			t.Fatalf("expected duplicate_answer in Cycle 2 to skip AoC submit")
		}

		// Since MaxWrongAnswerRetries == 1, the duplicate above re-parked p2ID; unstick via Reconciler and verify fresh Cycle 3 issue.
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("second UnstickPuzzle error = %v", err)
		}
		if cur, ok := readActiveIssueFromStore(t, env.st); ok {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.ReconcileOnce(ctx)
		}
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(cycle 3 clean slate) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED || postResp.GetReason() != "created" {
			t.Fatalf("postResp = %+v, want CREATED/created", postResp)
		}
		p3ID := postResp.GetActiveIssue().GetIssueId()
		if p3ID == p2ID || p3ID == p1ID {
			t.Fatalf("expected fresh Cycle 3 issue ID != %d/%d, got %d", p1ID, p2ID, p3ID)
		}
		p2Iss, _ = env.gh.GetIssue(ctx, p2ID)
		if p2Iss.State != github.IssueStateClosed {
			t.Fatalf("expected Cycle 2 parked issue %d closed before Cycle 3 creation, got %q", p2ID, p2Iss.State)
		}

		_ = env.gh.RemoveLabel(ctx, p3ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v4", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "280", DurationMs: 2, BuildVersion: "v4"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-1-1) error = %v", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); !errors.Is(err, vault.ErrAlreadySolved) {
			t.Fatalf("UnstickPuzzle(solved) err = %v, want ErrAlreadySolved", err)
		}
	})

	t.Run("closed_and_deleted_parked_issue_fallback", func(t *testing.T) {
		for _, simulateNotFound := range []bool{false, true} {
			name := "closed"
			if simulateNotFound {
				name = "not_found"
			}
			t.Run(name, func(t *testing.T) {
				env := newTestEnv(t, false)
				env.seedValidCookie(t)
				env.rec = env.newReconciler(false, func(c *Config) {
					c.MaxWrongAnswerRetries = 1
				})
				_ = env.rec.Hydrate(ctx)

				resp, _ := env.rec.PostNextProblem(ctx)
				p1ID := resp.GetActiveIssue().GetIssueId()
				_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
				env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "50", DurationMs: 2, BuildVersion: "v1"})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
				if err := env.rec.ReconcileOnce(ctx); err != nil {
					t.Fatalf("park error = %v", err)
				}

				// Unstick 2015-1-1, close active day 2 issue, and close/delete p1ID.
				if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
					t.Fatalf("UnstickPuzzle error = %v", err)
				}
				st, _, _ := env.rec.Status()
				_ = env.gh.CloseIssue(ctx, st.GetIssueId())
				_ = env.rec.clearActiveIssueLocked(ctx) // clear active slot cleanly

				if simulateNotFound {
					env.gh.getFn = func(ctx context.Context, issueNumber int64) (*github.Issue, error) {
						if issueNumber == p1ID {
							return nil, github.ErrIssueNotFound
						}
						return env.gh.FakeClient.GetIssue(ctx, issueNumber)
					}
					_ = env.gh.CloseIssue(ctx, p1ID) // also exclude from ListOpenIssues
				} else {
					_ = env.gh.CloseIssue(ctx, p1ID)
				}

				postResp, err := env.rec.PostNextProblem(ctx)
				if err != nil {
					t.Fatalf("PostNextProblem(fallback) error = %v", err)
				}
				if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
					t.Fatalf("Action = %v, want CREATED", postResp.GetAction())
				}
				newID := postResp.GetActiveIssue().GetIssueId()
				if newID == p1ID {
					t.Fatalf("expected new issue ID, got same %d", newID)
				}
				att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
				if att.GetIssueId() != newID || att.GetCycle() != 2 ||
					att.GetRejectedAnswers()["50"] != string(aoc.OutcomeTooHigh) || att.GetBounds().GetUpper() != 50 {
					t.Fatalf("expected attempts updated to IssueId=%d with preserved history, got %+v", newID, att)
				}
			})
		}
	})
}

func TestCreateIssueBodyUsesConfiguredSolverLabel(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	rec := env.newReconciler(true, func(c *Config) {
		c.SolverLabel = "custom-solver"
	})
	if err := rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}
	resp, err := rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	iss, err := env.gh.GetIssue(ctx, resp.GetActiveIssue().GetIssueId())
	if err != nil {
		t.Fatalf("GetIssue() error = %v", err)
	}
	if !slices.Contains(iss.Labels, "custom-solver") {
		t.Fatalf("Labels = %v, want custom-solver", iss.Labels)
	}
	if !strings.Contains(iss.Body, "`custom-solver`") {
		t.Fatalf("Body missing custom solver label: %s", iss.Body)
	}
	if strings.Contains(iss.Body, DefaultSolverLabel) || strings.Contains(iss.Body, "seraphine-solver") {
		t.Fatalf("Body should not contain default/legacy label: %s", iss.Body)
	}
}

func TestLegacySolverLabelRollout(t *testing.T) {
	if DefaultSolverLabel != "seraphine-adventofcode-agentic-solve" {
		t.Fatalf("DefaultSolverLabel = %q, want %q", DefaultSolverLabel, "seraphine-adventofcode-agentic-solve")
	}

	ctx := context.Background()
	setupPart1Solved := func(t *testing.T) *testEnv {
		t.Helper()
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.vault.RecordSolvedStar(ctx, 2015, 1, 1); err != nil {
			t.Fatalf("RecordSolvedStar(2015, 1, 1) error = %v", err)
		}
		env.tracker.Register("v1.0.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		return env
	}

	t.Run("adopted_open_legacy_issue", func(t *testing.T) {
		env := setupPart1Solved(t)
		legacyID, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:     "Solve 2015 Day 1 Part 2",
			Body:      "legacy issue #78",
			Labels:    []string{"seraphine-solver"},
			Assignees: []string{DefaultAssignee},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		// First tick adopts #78 without creating a duplicate; since (2015,1,2) is absent from capabilities,
		// and "seraphine-adventofcode-agentic-solve" is absent, it lands in WAITING_FOR_DEPLOY.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(1) error = %v", err)
		}
		openIssues, err := env.gh.ListOpenIssues(ctx)
		if err != nil {
			t.Fatalf("ListOpenIssues() error = %v", err)
		}
		if len(openIssues) != 1 || openIssues[0].Number != legacyID {
			t.Fatalf("openIssues = %+v, want single legacy issue %d", openIssues, legacyID)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() != legacyID || st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("status after adoption = %+v, want issue %d in WAITING_FOR_DEPLOY", st, legacyID)
		}
		if len(env.solver.SolveCalls()) != 0 || len(env.aoc.Submissions()) != 0 {
			t.Fatalf("expected 0 solve calls and 0 AoC submissions")
		}

		// Second tick while capability is still absent remains safely in WAITING_FOR_DEPLOY with no duplicate issue.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(2) error = %v", err)
		}
		openIssues, _ = env.gh.ListOpenIssues(ctx)
		if len(openIssues) != 1 {
			t.Fatalf("expected still 1 open issue, got %d", len(openIssues))
		}
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("phase on second tick = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("expected 0 solve calls while waiting for deploy")
		}

		// Manually relabel from legacy "seraphine-solver" to "seraphine-adventofcode-agentic-solve".
		if err := env.gh.RemoveLabel(ctx, legacyID, "seraphine-solver"); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}
		if err := env.gh.AddLabel(ctx, legacyID, "seraphine-adventofcode-agentic-solve"); err != nil {
			t.Fatalf("AddLabel() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(relabeled) error = %v", err)
		}
		openIssues, _ = env.gh.ListOpenIssues(ctx)
		if len(openIssues) != 1 {
			t.Fatalf("expected 1 open issue after relabel, got %d", len(openIssues))
		}
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
			t.Fatalf("phase after relabel = %v, want CODING", st.GetPhase())
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("expected 0 solve calls while in CODING")
		}
	})

	t.Run("persisted_active_legacy_issue", func(t *testing.T) {
		env := setupPart1Solved(t)
		legacyID, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:     "Solve 2015 Day 1 Part 2",
			Body:      "legacy issue #78",
			Labels:    []string{"seraphine-solver"},
			Assignees: []string{DefaultAssignee},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		raw, err := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:       legacyID,
			Puzzle:        &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
			OpenedAtUnix:  env.clock.Now().Unix(),
			Phase:         pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
			UpdatedAtUnix: env.clock.Now().Unix(),
		})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if err := env.st.Write(ctx, vault.KeyActiveIssue, raw); err != nil {
			t.Fatalf("Write(KeyActiveIssue) error = %v", err)
		}

		restarted := env.newReconciler(false)
		if err := restarted.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := restarted.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(initial) error = %v", err)
		}
		openIssues, _ := env.gh.ListOpenIssues(ctx)
		if len(openIssues) != 1 || openIssues[0].Number != legacyID {
			t.Fatalf("openIssues = %+v, want single legacy issue %d", openIssues, legacyID)
		}
		st, _, _ := restarted.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("expected 0 solve calls while waiting for deploy")
		}

		if err := env.gh.RemoveLabel(ctx, legacyID, "seraphine-solver"); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}
		if err := env.gh.AddLabel(ctx, legacyID, "seraphine-adventofcode-agentic-solve"); err != nil {
			t.Fatalf("AddLabel() error = %v", err)
		}
		if err := restarted.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(relabeled) error = %v", err)
		}
		st, _, _ = restarted.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
			t.Fatalf("phase after relabel = %v, want CODING", st.GetPhase())
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("expected 0 solve calls while in CODING")
		}
	})
}

func TestEnsureSolverAssigneeAcrossPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("active_coding_issue_backfills_missing_assignee", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		id, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  "Solve 2015 Day 1 Part 1",
			Body:   "unassigned active issue #114",
			Labels: []string{DefaultSolverLabel},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		raw, err := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:       id,
			Puzzle:        &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix:  env.clock.Now().Unix(),
			Phase:         pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
			UpdatedAtUnix: env.clock.Now().Unix(),
		})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if err := env.st.Write(ctx, vault.KeyActiveIssue, raw); err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		var addAssigneeCalls int
		env.gh.addAssigneeFn = func(ctx context.Context, issueNumber int64, assignee string) error {
			addAssigneeCalls++
			return env.gh.FakeClient.AddAssignee(ctx, issueNumber, assignee)
		}

		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(1) error = %v", err)
		}
		if addAssigneeCalls != 1 {
			t.Fatalf("AddAssignee calls = %d, want 1", addAssigneeCalls)
		}
		iss, err := env.gh.GetIssue(ctx, id)
		if err != nil {
			t.Fatalf("GetIssue() error = %v", err)
		}
		if !slices.Equal(iss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("Assignees = %v, want [%s]", iss.Assignees, DefaultAssignee)
		}

		// Second tick is a no-op once DefaultAssignee is present.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(2) error = %v", err)
		}
		if addAssigneeCalls != 1 {
			t.Fatalf("AddAssignee calls on second tick = %d, want 1", addAssigneeCalls)
		}
	})

	t.Run("retry_assigns_before_add_label_and_avoids_duplicate_comment_on_error", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		id, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title: "Solve 2015 Day 1 Part 1",
			Body:  "retry without assignee",
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		raw, err := proto.Marshal(&pb.StoredActiveIssue{
			IssueId:             id,
			Puzzle:              &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix:        env.clock.Now().Unix(),
			Phase:               pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING,
			PendingAction:       pb.PendingIssueAction_PENDING_ISSUE_ACTION_RETRY,
			PendingFailureClass: FailureClassWrong,
			PendingBuildVersion: "v1.0.1",
			PendingAnswer:       "99",
			UpdatedAtUnix:       env.clock.Now().Unix(),
		})
		if err != nil {
			t.Fatalf("Marshal() error = %v", err)
		}
		if err := env.st.Write(ctx, vault.KeyActiveIssue, raw); err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		var order []string
		failNextAssignee := true
		env.gh.addAssigneeFn = func(ctx context.Context, issueNumber int64, assignee string) error {
			order = append(order, "add_assignee")
			if failNextAssignee {
				failNextAssignee = false
				return errors.New("transient add assignee error")
			}
			return env.gh.FakeClient.AddAssignee(ctx, issueNumber, assignee)
		}
		env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
			order = append(order, "comment")
			return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
		}
		env.gh.addLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			order = append(order, "add_label")
			return env.gh.FakeClient.AddLabel(ctx, issueNumber, label)
		}

		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected ReconcileOnce(1) to return transient AddAssignee error")
		}
		iss, _ := env.gh.GetIssue(ctx, id)
		if len(iss.Comments) != 0 {
			t.Fatalf("expected 0 comments after failed AddAssignee, got %d", len(iss.Comments))
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(2) error = %v", err)
		}
		iss, _ = env.gh.GetIssue(ctx, id)
		if !slices.Equal(iss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("Assignees = %v, want [%s]", iss.Assignees, DefaultAssignee)
		}
		if !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("Labels = %v, want %s", iss.Labels, DefaultSolverLabel)
		}
		if len(iss.Comments) != 1 {
			t.Fatalf("Comments = %d, want 1", len(iss.Comments))
		}
		wantOrder := []string{"add_assignee", "add_assignee", "comment", "add_label"}
		if !slices.Equal(order, wantOrder) {
			t.Fatalf("call order = %v, want %v", order, wantOrder)
		}
	})

	t.Run("unstuck_reuse_assigns_before_add_label", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		id, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  "Solve 2015 Day 1 Part 1",
			Body:   "parked without assignee",
			Labels: []string{DefaultStuckLabel, FailureLabelPrefix + FailureClassWrong},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			IssueId:      id,
			Reason:       FailureClassWrong,
			ParkedAtUnix: env.clock.Now().Unix(),
		}); err != nil {
			t.Fatalf("ParkPuzzle() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}

		var createdReq github.CreateIssueRequest
		env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
			createdReq = req
			return env.gh.FakeClient.CreateIssue(ctx, req)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		oldIss, _ := env.gh.GetIssue(ctx, id)
		if oldIss.State != github.IssueStateClosed {
			t.Fatalf("prior parked issue %d state = %q, want closed", id, oldIss.State)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() == id || st.GetAttemptCycle() != 2 {
			t.Fatalf("status = %+v, want fresh Cycle 2 issue != %d", st, id)
		}
		newIss, _ := env.gh.GetIssue(ctx, st.GetIssueId())
		if !slices.Equal(newIss.Assignees, []string{DefaultAssignee}) || !slices.Equal(createdReq.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("Assignees = %v / createdReq=%v, want [%s]", newIss.Assignees, createdReq.Assignees, DefaultAssignee)
		}
		if !slices.Contains(newIss.Labels, DefaultSolverLabel) || !slices.Contains(createdReq.Labels, DefaultSolverLabel) {
			t.Fatalf("Labels = %v / createdReq=%v, want %s", newIss.Labels, createdReq.Labels, DefaultSolverLabel)
		}
	})

	t.Run("adopt_open_issue_with_solver_label_assigns_missing_assignee", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		id, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  "Solve 2015 Day 1 Part 1",
			Body:   "preexisting unassigned solver issue",
			Labels: []string{DefaultSolverLabel},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		iss, _ := env.gh.GetIssue(ctx, id)
		if !slices.Equal(iss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("Assignees = %v, want [%s]", iss.Assignees, DefaultAssignee)
		}
	})

	t.Run("needs_label_repair_repairs_missing_assignee_before_add_label", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)

		env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
			reqBare := req
			reqBare.Labels = nil
			reqBare.Assignees = nil
			id, err := env.gh.FakeClient.CreateIssue(ctx, reqBare)
			if err != nil {
				return 0, err
			}
			return id, errors.New("transient create post-step error")
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected ReconcileOnce(1) to return partial creation error")
		}
		stored, ok := readActiveIssueFromStore(t, env.st)
		if !ok {
			t.Fatalf("expected active issue persisted")
		}

		var order []string
		env.gh.addAssigneeFn = func(ctx context.Context, issueNumber int64, assignee string) error {
			order = append(order, "add_assignee")
			return env.gh.FakeClient.AddAssignee(ctx, issueNumber, assignee)
		}
		env.gh.addLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			order = append(order, "add_label")
			return env.gh.FakeClient.AddLabel(ctx, issueNumber, label)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(repair) error = %v", err)
		}
		iss, _ := env.gh.GetIssue(ctx, stored.GetIssueId())
		if !slices.Equal(iss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("Assignees = %v, want [%s]", iss.Assignees, DefaultAssignee)
		}
		if !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("Labels = %v, want %s", iss.Labels, DefaultSolverLabel)
		}
		if !slices.Equal(order, []string{"add_assignee", "add_label"}) {
			t.Fatalf("call order = %v, want [add_assignee add_label]", order)
		}
	})
}

func TestAutoRemoveSolverLabelWhenCapabilityAlreadyDeployed(t *testing.T) {
	ctx := context.Background()

	t.Run("attempt_1_healthy_solver_with_capability_removes_label_and_submits", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(open) error = %v", err)
		}

		st, _, _ := env.rec.Status()
		issueID := st.GetIssueId()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
			t.Fatalf("phase = %v, want CODING", st.GetPhase())
		}

		var removed []string
		env.gh.removeLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			removed = append(removed, fmt.Sprintf("%d:%s", issueNumber, label))
			return env.gh.FakeClient.RemoveLabel(ctx, issueNumber, label)
		}

		env.tracker.Register("v0.67.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v0.67.0"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(auto-recover) error = %v", err)
		}

		wantRemoved := []string{fmt.Sprintf("%d:%s", issueID, DefaultSolverLabel)}
		if !slices.Equal(removed, wantRemoved) {
			t.Fatalf("RemoveLabel calls = %v, want %v", removed, wantRemoved)
		}
		iss, err := env.gh.GetIssue(ctx, issueID)
		if err != nil {
			t.Fatalf("GetIssue() error = %v", err)
		}
		if iss.State != github.IssueStateClosed {
			t.Fatalf("issue state = %v, want closed", iss.State)
		}
		if slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected %s removed from issue, labels = %v", DefaultSolverLabel, iss.Labels)
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls = %d, want 1", len(env.solver.SolveCalls()))
		}
		if !env.vault.IsPuzzleSolved(2015, 1, 1) {
			t.Fatalf("expected IsPuzzleSolved(2015, 1, 1) == true")
		}
	})

	t.Run("attempt_1_wrong_answer_after_auto_remove_reapplies_label_and_comments", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(open) error = %v", err)
		}

		st, _, _ := env.rec.Status()
		issueID := st.GetIssueId()

		var removed []string
		env.gh.removeLabelFn = func(ctx context.Context, issueNumber int64, label string) error {
			removed = append(removed, fmt.Sprintf("%d:%s", issueNumber, label))
			return env.gh.FakeClient.RemoveLabel(ctx, issueNumber, label)
		}

		env.tracker.Register("v0.67.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "99", DurationMs: 5, BuildVersion: "v0.67.0"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(wrong) error = %v", err)
		}

		wantRemoved := []string{fmt.Sprintf("%d:%s", issueID, DefaultSolverLabel)}
		if !slices.Equal(removed, wantRemoved) {
			t.Fatalf("RemoveLabel calls = %v, want %v", removed, wantRemoved)
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls = %d, want 1", len(env.solver.SolveCalls()))
		}
		iss, err := env.gh.GetIssue(ctx, issueID)
		if err != nil {
			t.Fatalf("GetIssue() error = %v", err)
		}
		if len(iss.Comments) != 1 {
			t.Fatalf("Comments = %d, want 1", len(iss.Comments))
		}
		if !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected %s re-added onto issue, labels = %v", DefaultSolverLabel, iss.Labels)
		}
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING ||
			st.GetLastTestedVersion() != "v0.67.0" ||
			st.GetWrongAnswerRetries() != 1 {
			t.Fatalf("status = %+v, want CODING, LastTestedVersion=v0.67.0, WrongAnswerRetries=1", st)
		}
	})

	t.Run("attempt_1_solver_missing_capability_or_unhealthy_remains_in_coding", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(open) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		issueID := st.GetIssueId()

		// Unregistered solver -> stays in CODING with label.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(unregistered) error = %v", err)
		}
		iss, _ := env.gh.GetIssue(ctx, issueID)
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("unregistered: phase=%v labels=%v, want CODING with %s", st.GetPhase(), iss.Labels, DefaultSolverLabel)
		}

		// Healthy solver without (2015, 1, 1) -> stays in CODING with label.
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(missing cap) error = %v", err)
		}
		iss, _ = env.gh.GetIssue(ctx, issueID)
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("missing cap: phase=%v labels=%v, want CODING with %s", st.GetPhase(), iss.Labels, DefaultSolverLabel)
		}

		// Stale/unhealthy solver with (2015, 1, 1) -> stays in CODING with label.
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.clock.Advance(state.DefaultStalenessThreshold + time.Second)
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(stale) error = %v", err)
		}
		iss, _ = env.gh.GetIssue(ctx, issueID)
		st, _, _ = env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("stale: phase=%v labels=%v, want CODING with %s", st.GetPhase(), iss.Labels, DefaultSolverLabel)
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("SolveCalls = %d, want 0", len(env.solver.SolveCalls()))
		}
	})

	t.Run("retry_cycle_1_with_label_and_deployed_capability_remains_in_coding", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(open) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		issueID := st.GetIssueId()

		if err := env.gh.RemoveLabel(ctx, issueID, DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "99", DurationMs: 5, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(attempt1 wrong) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls after attempt 1 = %d, want 1", len(env.solver.SolveCalls()))
		}

		// Advance past cooldown and register a new healthy version still advertising (2015, 1, 1).
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(unrelated deploy) error = %v", err)
		}

		iss, _ := env.gh.GetIssue(ctx, issueID)
		st, _, _ = env.rec.Status()
		if !slices.Contains(iss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected %s retained during retry, labels = %v", DefaultSolverLabel, iss.Labels)
		}
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING {
			t.Fatalf("phase = %v, want CODING", st.GetPhase())
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls = %d, want 1 (no premature re-run)", len(env.solver.SolveCalls()))
		}
	})

	t.Run("unstuck_cycle_2_with_label_and_deployed_capability_remains_in_coding", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		issueID, err := env.gh.FakeClient.CreateIssue(ctx, github.CreateIssueRequest{
			Title:     "Solve 2015 Day 1 Part 1",
			Body:      "parked issue for cycle 2 test",
			Labels:    []string{DefaultStuckLabel, FailureLabelPrefix + FailureClassWrong},
			Assignees: []string{DefaultAssignee},
		})
		if err != nil {
			t.Fatalf("CreateIssue() error = %v", err)
		}
		if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			IssueId:      issueID,
			Reason:       FailureClassWrong,
			ParkedAtUnix: env.clock.Now().Unix(),
		}); err != nil {
			t.Fatalf("ParkPuzzle() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}

		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})

		// First tick closes old issueID and opens fresh Cycle 2 issue into CODING with DefaultSolverLabel.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(clean slate) error = %v", err)
		}
		// Second tick reconciles active issue while DefaultSolverLabel is still present and solver advertises (2015, 1, 1).
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(tick2) error = %v", err)
		}

		oldIss, _ := env.gh.GetIssue(ctx, issueID)
		if oldIss.State != github.IssueStateClosed {
			t.Fatalf("expected prior issue %d closed, got %q", issueID, oldIss.State)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() == issueID {
			t.Fatalf("expected new active Cycle 2 issue != %d, got %+v", issueID, st)
		}
		newIss, _ := env.gh.GetIssue(ctx, st.GetIssueId())
		if !slices.Contains(newIss.Labels, DefaultSolverLabel) {
			t.Fatalf("expected %s retained in cycle 2, labels = %v", DefaultSolverLabel, newIss.Labels)
		}
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING || st.GetAttemptCycle() != 2 {
			t.Fatalf("status = %+v, want CODING and AttemptCycle=2", st)
		}
		if len(env.solver.SolveCalls()) != 0 {
			t.Fatalf("SolveCalls = %d, want 0", len(env.solver.SolveCalls()))
		}
	})
}

func TestDurationUsPersistence(t *testing.T) {
	ctx := context.Background()

	seedCompleteYear := func(aocFake *aoc.FakeClient, year int32, skipFinalPart2 bool) {
		days := puzzle.DaysInYear(year)
		dayMap := make(map[int32]int32, days)
		for d := int32(1); d <= days; d++ {
			stars := int32(2)
			if skipFinalPart2 && d == days {
				stars = 1
			}
			dayMap[d] = stars
		}
		aocFake.SetStars(year, &aoc.StarCalendar{Year: year, Stars: dayMap})
	}

	t.Run("positive_duration_us", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if err := env.gh.RemoveLabel(ctx, resp.GetActiveIssue().GetIssueId(), DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}

		env.tracker.Register("v1.2.3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
			Answer:       "42",
			DurationMs:   0,
			DurationUs:   142,
			BuildVersion: "v1.2.3",
		})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		key := puzzle.KeyString(2015, 1, 1)
		sols := readSolutionsFromStore(t, env.st)
		sol := sols.GetEntries()[key]
		if sol == nil {
			t.Fatalf("expected stored solution for %s", key)
		}
		if sol.GetDurationUs() != 142 || sol.GetDurationMs() != 0 || sol.GetBuildVersion() != "v1.2.3" || sol.GetAnswer() != "42" {
			t.Fatalf("VerifiedSolution = %+v, want DurationUs=142 DurationMs=0 BuildVersion=v1.2.3 Answer=42", sol)
		}

		snap := env.rec.DashboardSnapshot()
		got, ok := snap.Solutions[key]
		if !ok {
			t.Fatalf("DashboardSnapshot().Solutions missing %s", key)
		}
		want := SolutionSummary{
			Year:         2015,
			Day:          1,
			Part:         1,
			SolvedAtUnix: env.clock.Now().Unix(),
			BuildVersion: "v1.2.3",
			DurationMs:   0,
			DurationUs:   142,
			Attempts:     1,
		}
		if got != want {
			t.Fatalf("DashboardSnapshot().Solutions[%s] = %+v, want %+v", key, got, want)
		}
	})

	t.Run("zero_and_negative_no_rpc_fallback", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			durationUs int64
		}{
			{name: "zero_duration_us", durationUs: 0},
			{name: "negative_duration_us_clamped", durationUs: -10},
		} {
			t.Run(tc.name, func(t *testing.T) {
				env := newTestEnv(t, false)
				env.seedValidCookie(t)
				if err := env.rec.Hydrate(ctx); err != nil {
					t.Fatalf("Hydrate() error = %v", err)
				}

				resp, err := env.rec.PostNextProblem(ctx)
				if err != nil {
					t.Fatalf("PostNextProblem() error = %v", err)
				}
				if err := env.gh.RemoveLabel(ctx, resp.GetActiveIssue().GetIssueId(), DefaultSolverLabel); err != nil {
					t.Fatalf("RemoveLabel() error = %v", err)
				}

				env.tracker.Register("v1.0.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveFunc(func(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
					time.Sleep(3 * time.Millisecond)
					return &pb.SolveResponse{
						Answer:       "99",
						DurationMs:   5,
						DurationUs:   tc.durationUs,
						BuildVersion: "v1.0.0",
					}, nil
				})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

				if err := env.rec.ReconcileOnce(ctx); err != nil {
					t.Fatalf("ReconcileOnce() error = %v", err)
				}

				key := puzzle.KeyString(2015, 1, 1)
				sols := readSolutionsFromStore(t, env.st)
				sol := sols.GetEntries()[key]
				if sol == nil {
					t.Fatalf("expected stored solution for %s", key)
				}
				if sol.GetDurationUs() != 0 {
					t.Fatalf("VerifiedSolution.DurationUs = %d, want 0 (must not fall back to RPC elapsed)", sol.GetDurationUs())
				}
				if sol.GetDurationMs() != 5 {
					t.Fatalf("VerifiedSolution.DurationMs = %d, want 5", sol.GetDurationMs())
				}

				got, ok := env.rec.DashboardSnapshot().Solutions[key]
				if !ok {
					t.Fatalf("DashboardSnapshot().Solutions missing %s", key)
				}
				if got.DurationUs != 0 || got.DurationMs != 5 {
					t.Fatalf("SolutionSummary = %+v, want DurationUs=0 DurationMs=5", got)
				}
			})
		}
	})

	t.Run("auto_claim_final_day_part2", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		env.aoc.SetSubmitResult(2015, 25, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(auto-claim) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}

		key := puzzle.KeyString(2015, 25, 2)
		sols := readSolutionsFromStore(t, env.st)
		sol := sols.GetEntries()[key]
		if sol == nil {
			t.Fatalf("expected stored solution for %s", key)
		}
		if sol.GetDurationMs() != 0 || sol.GetDurationUs() != 0 || sol.GetBuildVersion() != AutoClaimBuildVersion {
			t.Fatalf("VerifiedSolution = %+v, want DurationMs=0 DurationUs=0 BuildVersion=%q", sol, AutoClaimBuildVersion)
		}

		got, ok := env.rec.DashboardSnapshot().Solutions[key]
		if !ok {
			t.Fatalf("DashboardSnapshot().Solutions missing %s", key)
		}
		want := SolutionSummary{
			Year:         2015,
			Day:          25,
			Part:         2,
			SolvedAtUnix: env.clock.Now().Unix(),
			BuildVersion: AutoClaimBuildVersion,
			DurationMs:   0,
			DurationUs:   0,
		}
		if got != want {
			t.Fatalf("DashboardSnapshot().Solutions[%s] = %+v, want %+v", key, got, want)
		}
	})
}

func TestDashboardSnapshotZeroIOAndDefensiveClones(t *testing.T) {
	ctx := context.Background()

	t.Run("unhydrated_zero_io", func(t *testing.T) {
		env := newTestEnv(t, true)
		env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
			t.Fatalf("unexpected Store.Read(%q) in DashboardSnapshot", key)
			return nil, nil
		}
		env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
			t.Fatalf("unexpected Store.Write(%q) in DashboardSnapshot", key)
			return nil
		}
		env.st.deleteFn = func(ctx context.Context, key string) error {
			t.Fatalf("unexpected Store.Delete(%q) in DashboardSnapshot", key)
			return nil
		}

		snap := env.rec.DashboardSnapshot()
		if snap.Solutions == nil || len(snap.Solutions) != 0 {
			t.Fatalf("Solutions = %v, want non-nil empty map", snap.Solutions)
		}
		if snap.ActiveIssue == nil || snap.ActiveIssue.GetHasActive() {
			t.Fatalf("ActiveIssue = %+v, want HasActive=false", snap.ActiveIssue)
		}
		if !snap.DryRunSubmit {
			t.Fatalf("DryRunSubmit = false, want true")
		}
		if snap.NextSubmitAllowedUnix != 0 {
			t.Fatalf("NextSubmitAllowedUnix = %d, want 0", snap.NextSubmitAllowedUnix)
		}
	})

	t.Run("hydrated_zero_io_privacy_and_clones", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)

		const secretCanary = "SECRET_ANSWER_CANARY_379"
		key := puzzle.KeyString(2015, 1, 1)
		seedMap := &pb.StoredSolutionsMap{
			Entries: map[string]*pb.VerifiedSolution{
				key: {
					Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
					Answer:       secretCanary,
					SolvedAtUnix: 1700000000,
					BuildVersion: "v2.0.0",
					DurationMs:   3,
					DurationUs:   3210,
				},
			},
		}
		raw, err := proto.Marshal(seedMap)
		if err != nil {
			t.Fatalf("proto.Marshal(seedMap) error = %v", err)
		}
		if err := env.st.MemoryStore.Write(ctx, vault.KeySolutions, raw); err != nil {
			t.Fatalf("MemoryStore.Write(KeySolutions) error = %v", err)
		}

		// Set an active issue and cooldown before hydrating.
		if _, err := env.throttle.SetSubmitCooldown(ctx, 2*time.Minute); err != nil {
			t.Fatalf("SetSubmitCooldown() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		if _, err := env.rec.PostNextProblem(ctx); err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}

		// Fail test on any storage or GitHub I/O during DashboardSnapshot().
		env.st.readFn = func(ctx context.Context, k string) ([]byte, error) {
			t.Fatalf("unexpected Store.Read(%q) in DashboardSnapshot", k)
			return nil, nil
		}
		env.st.writeFn = func(ctx context.Context, k string, val []byte) error {
			t.Fatalf("unexpected Store.Write(%q) in DashboardSnapshot", k)
			return nil
		}
		env.st.deleteFn = func(ctx context.Context, k string) error {
			t.Fatalf("unexpected Store.Delete(%q) in DashboardSnapshot", k)
			return nil
		}
		env.gh.getFn = func(ctx context.Context, issueNumber int64) (*github.Issue, error) {
			t.Fatalf("unexpected GitHub.GetIssue(%d) in DashboardSnapshot", issueNumber)
			return nil, nil
		}

		// Structural check: SolutionSummary must not have an Answer field.
		summaryType := reflect.TypeOf(SolutionSummary{})
		for i := 0; i < summaryType.NumField(); i++ {
			if strings.EqualFold(summaryType.Field(i).Name, "Answer") {
				t.Fatalf("SolutionSummary must structurally omit Answer, found field %q", summaryType.Field(i).Name)
			}
		}

		snap := env.rec.DashboardSnapshot()
		if strings.Contains(fmt.Sprintf("%+v", snap), secretCanary) {
			t.Fatalf("DashboardSnapshot leaked answer canary %q", secretCanary)
		}
		if !snap.ActiveIssue.GetHasActive() {
			t.Fatalf("expected ActiveIssue.HasActive == true")
		}
		if snap.NextSubmitAllowedUnix == 0 {
			t.Fatalf("expected non-zero NextSubmitAllowedUnix")
		}
		got := snap.Solutions[key]
		want := SolutionSummary{
			Year:         2015,
			Day:          1,
			Part:         1,
			SolvedAtUnix: 1700000000,
			BuildVersion: "v2.0.0",
			DurationMs:   3,
			DurationUs:   3210,
		}
		if got != want {
			t.Fatalf("Solutions[%s] = %+v, want %+v", key, got, want)
		}

		origIssueID := snap.ActiveIssue.GetIssueId()
		origYear := snap.ActiveIssue.GetPuzzle().GetYear()
		origPhase := snap.ActiveIssue.GetPhase()

		// Mutate returned snapshot aggressively.
		delete(snap.Solutions, key)
		snap.Solutions["9999-99-p1"] = SolutionSummary{Year: 9999, Day: 99, Part: 1, DurationUs: 1}
		snap.ActiveIssue.IssueId = 99999
		snap.ActiveIssue.Puzzle.Year = 9999
		snap.ActiveIssue.Phase = pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING

		snap2 := env.rec.DashboardSnapshot()
		if len(snap2.Solutions) != 1 || snap2.Solutions[key] != want {
			t.Fatalf("snapshot Solutions mutated across calls: %+v", snap2.Solutions)
		}
		if snap2.ActiveIssue.GetIssueId() != origIssueID ||
			snap2.ActiveIssue.GetPuzzle().GetYear() != origYear ||
			snap2.ActiveIssue.GetPhase() != origPhase {
			t.Fatalf("snapshot ActiveIssue mutated across calls: %+v", snap2.ActiveIssue)
		}
	})

	t.Run("store_write_failure_does_not_update_snapshot", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if err := env.gh.RemoveLabel(ctx, resp.GetActiveIssue().GetIssueId(), DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}

		env.tracker.Register("v1.0.1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
			Answer:       "42",
			DurationMs:   1,
			DurationUs:   1111,
			BuildVersion: "v1.0.1",
		})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
			if key == vault.KeySolutions {
				return errors.New("simulated pstore write failure")
			}
			return env.st.MemoryStore.Write(ctx, key, val)
		}

		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected ReconcileOnce() to fail on KeySolutions write error")
		}
		if len(env.rec.DashboardSnapshot().Solutions) != 0 {
			t.Fatalf("expected DashboardSnapshot().Solutions empty after failed store write, got %+v", env.rec.DashboardSnapshot().Solutions)
		}
	})
}

func TestDashboardSnapshotConcurrentRace(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	resp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	if err := env.gh.RemoveLabel(ctx, resp.GetActiveIssue().GetIssueId(), DefaultSolverLabel); err != nil {
		t.Fatalf("RemoveLabel() error = %v", err)
	}

	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	inSolve := make(chan struct{})
	releaseSolve := make(chan struct{})
	env.solver.SetSolveFunc(func(ctx context.Context, req *pb.SolveRequest) (*pb.SolveResponse, error) {
		close(inSolve)
		<-releaseSolve
		return &pb.SolveResponse{
			Answer:       "232",
			DurationMs:   2,
			DurationUs:   2050,
			BuildVersion: "v1",
		}, nil
	})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

	reconcileDone := make(chan error, 1)
	go func() {
		reconcileDone <- env.rec.ReconcileOnce(ctx)
	}()

	<-inSolve

	// DashboardSnapshot() must not block on r.reconcileMu while Solve is in flight.
	snapDone := make(chan DashboardSnapshot, 1)
	go func() {
		snapDone <- env.rec.DashboardSnapshot()
	}()
	select {
	case snap := <-snapDone:
		if snap.ActiveIssue == nil || !snap.ActiveIssue.GetHasActive() {
			t.Fatalf("expected active issue while Solve is in flight, got %+v", snap.ActiveIssue)
		}
	case <-time.After(500 * time.Millisecond):
		close(releaseSolve)
		t.Fatal("DashboardSnapshot() blocked while ReconcileOnce held reconcileMu")
	}

	close(releaseSolve)
	if err := <-reconcileDone; err != nil {
		t.Fatalf("ReconcileOnce() error = %v", err)
	}

	// Concurrent readers vs Hydrate/ReconcileOnce writers under -race.
	stopReaders := make(chan struct{})
	var readerWG sync.WaitGroup
	for i := 0; i < 6; i++ {
		readerWG.Add(1)
		go func() {
			defer readerWG.Done()
			for {
				select {
				case <-stopReaders:
					return
				default:
					snap := env.rec.DashboardSnapshot()
					_ = len(snap.Solutions)
					_ = snap.ActiveIssue.GetIssueId()
				}
			}
		}()
	}

	for i := 0; i < 5; i++ {
		if err := env.rec.Hydrate(ctx); err != nil {
			close(stopReaders)
			readerWG.Wait()
			t.Fatalf("Hydrate() loop error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			close(stopReaders)
			readerWG.Wait()
			t.Fatalf("ReconcileOnce() loop error = %v", err)
		}
	}

	close(stopReaders)
	readerWG.Wait()

	finalSnap := env.rec.DashboardSnapshot()
	sol, ok := finalSnap.Solutions[puzzle.KeyString(2015, 1, 1)]
	if !ok || sol.DurationUs != 2050 {
		t.Fatalf("final DashboardSnapshot().Solutions[2015-01-p1] = (%+v, %v), want DurationUs=2050", sol, ok)
	}
}

func TestReconcilerTransientUnimplementedDuringRollout(t *testing.T) {
	ctx := context.Background()

	t.Run("live_rollout_mismatch_retries_without_burning_budget", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxRuntimeRetries = 1
		})
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()
		if err := env.gh.RemoveLabel(ctx, id, DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}

		env.tracker.Register("v0.381.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(status.Error(codes.Unimplemented, "puzzle (2015, 1, 1) is not registered"))

		for attempt := 1; attempt <= 2; attempt++ {
			err := env.rec.ReconcileOnce(ctx)
			if err == nil {
				t.Fatalf("attempt %d: expected error on codes.Unimplemented", attempt)
			}
			if status.Code(err) != codes.Unimplemented {
				t.Fatalf("attempt %d: error code = %v, want %v (err=%v)", attempt, status.Code(err), codes.Unimplemented, err)
			}

			st, _, _ := env.rec.Status()
			if !st.GetHasActive() || st.GetLastTestedVersion() != "" || st.GetRuntimeRetries() != 0 {
				t.Fatalf("attempt %d: unexpected status on transient Unimplemented: %+v", attempt, st)
			}
			iss, getErr := env.gh.GetIssue(ctx, id)
			if getErr != nil {
				t.Fatalf("attempt %d: GetIssue() error = %v", attempt, getErr)
			}
			if len(iss.Comments) != 0 {
				t.Fatalf("attempt %d: expected no comments on transient Unimplemented, got %d", attempt, len(iss.Comments))
			}
			if slices.Contains(iss.Labels, DefaultSolverLabel) || slices.Contains(iss.Labels, DefaultStuckLabel) {
				t.Fatalf("attempt %d: unexpected labels on transient Unimplemented: %v", attempt, iss.Labels)
			}
			if len(env.vault.StuckEntries()) != 0 {
				t.Fatalf("attempt %d: expected no stuck entries, got %+v", attempt, env.vault.StuckEntries())
			}
			if _, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1); ok {
				t.Fatalf("attempt %d: expected no attempts persisted on transient Unimplemented", attempt)
			}
		}

		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v0.381.0"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(after rollout) error = %v", err)
		}
		if !env.vault.IsPuzzleSolved(2015, 1, 1) {
			t.Fatalf("expected puzzle (2015, 1, 1) to be solved after rollout settles")
		}
		iss, err := env.gh.GetIssue(ctx, id)
		if err != nil {
			t.Fatalf("GetIssue() error = %v", err)
		}
		if iss.State != github.IssueStateClosed {
			t.Fatalf("issue state = %q, want %q", iss.State, github.IssueStateClosed)
		}
	})

	t.Run("dry_run_rollout_mismatch_does_not_mark_version", func(t *testing.T) {
		env := newTestEnv(t, true)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()
		if err := env.gh.RemoveLabel(ctx, id, DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}

		env.tracker.Register("v0.381.0", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(status.Error(codes.Unimplemented, "puzzle (2015, 1, 1) is not registered"))

		err = env.rec.ReconcileOnce(ctx)
		if err == nil {
			t.Fatalf("expected error on codes.Unimplemented")
		}
		if status.Code(err) != codes.Unimplemented {
			t.Fatalf("error code = %v, want %v (err=%v)", status.Code(err), codes.Unimplemented, err)
		}
		st, _, _ := env.rec.Status()
		if st.GetLastDryRunVersion() != "" {
			t.Fatalf("LastDryRunVersion = %q, want empty on transient Unimplemented", st.GetLastDryRunVersion())
		}

		env.solver.SetSolveError(nil)
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v0.381.0"})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(after rollout) error = %v", err)
		}
		st, _, _ = env.rec.Status()
		if st.GetLastDryRunVersion() != "v0.381.0" {
			t.Fatalf("LastDryRunVersion = %q, want %q", st.GetLastDryRunVersion(), "v0.381.0")
		}
	})
}

func TestOrphanSweepConfigDefaultsAndHoldLabels(t *testing.T) {
	if DefaultOrphanSweepInterval != 5*time.Minute {
		t.Fatalf("DefaultOrphanSweepInterval = %v, want 5m", DefaultOrphanSweepInterval)
	}
	if DefaultStaleIssueThreshold != time.Hour {
		t.Fatalf("DefaultStaleIssueThreshold = %v, want 1h", DefaultStaleIssueThreshold)
	}
	if DefaultOrphanCloseCooldown != 15*time.Minute {
		t.Fatalf("DefaultOrphanCloseCooldown = %v, want 15m", DefaultOrphanCloseCooldown)
	}

	wantHoldDefaults := []string{
		"seraphine-bug-analysis",
		"seraphine-bug",
		"seraphine-needs-requirements",
		"seraphine-needs-implementation-plan",
		"seraphine-break-down-issue",
		"seraphine-ready-to-implement",
	}
	gotDefaults := DefaultHoldLabels()
	if !slices.Equal(gotDefaults, wantHoldDefaults) {
		t.Fatalf("DefaultHoldLabels() = %v, want %v", gotDefaults, wantHoldDefaults)
	}
	// DefaultHoldLabels must return a fresh slice on every call.
	gotDefaults[0] = "mutated"
	if !slices.Equal(DefaultHoldLabels(), wantHoldDefaults) {
		t.Fatalf("DefaultHoldLabels() mutated across calls: got %v", DefaultHoldLabels())
	}

	env := newTestEnv(t, true)

	t.Run("defaults_applied_for_unset_or_non_positive", func(t *testing.T) {
		rec := env.newReconciler(true, func(c *Config) {
			c.OrphanSweepInterval = -1 * time.Second
			c.StaleIssueThreshold = 0
			c.OrphanCloseCooldown = -5 * time.Minute
			c.HoldLabels = nil
		})
		if rec.cfg.OrphanSweepInterval != DefaultOrphanSweepInterval {
			t.Fatalf("OrphanSweepInterval = %v, want %v", rec.cfg.OrphanSweepInterval, DefaultOrphanSweepInterval)
		}
		if rec.cfg.StaleIssueThreshold != DefaultStaleIssueThreshold {
			t.Fatalf("StaleIssueThreshold = %v, want %v", rec.cfg.StaleIssueThreshold, DefaultStaleIssueThreshold)
		}
		if rec.cfg.OrphanCloseCooldown != DefaultOrphanCloseCooldown {
			t.Fatalf("OrphanCloseCooldown = %v, want %v", rec.cfg.OrphanCloseCooldown, DefaultOrphanCloseCooldown)
		}
		if !slices.Equal(rec.cfg.HoldLabels, wantHoldDefaults) {
			t.Fatalf("HoldLabels = %v, want %v", rec.cfg.HoldLabels, wantHoldDefaults)
		}

		for _, lbl := range wantHoldDefaults {
			if !rec.hasHoldLabel([]string{lbl}) {
				t.Fatalf("expected hasHoldLabel(%q) = true", lbl)
			}
			if !rec.hasHoldLabel([]string{"  " + strings.ToUpper(lbl) + "  "}) {
				t.Fatalf("expected case-insensitive trimmed hasHoldLabel(%q) = true", lbl)
			}
		}
		if !rec.hasHoldLabel([]string{DefaultStuckLabel}) {
			t.Fatalf("expected hasHoldLabel(%q) = true", DefaultStuckLabel)
		}
		if !rec.hasHoldLabel([]string{"  StUcK "}) {
			t.Fatalf("expected case-insensitive trimmed hasHoldLabel(%q) = true", "  StUcK ")
		}
		for _, nonHold := range []string{DefaultSolverLabel, "enhancement", "", "   "} {
			if rec.hasHoldLabel([]string{nonHold}) {
				t.Fatalf("expected hasHoldLabel(%q) = false", nonHold)
			}
		}
		if rec.hasHoldLabel(nil) {
			t.Fatalf("expected hasHoldLabel(nil) = false")
		}
		if !rec.hasHoldLabel([]string{"enhancement", "Seraphine-Ready-To-Implement"}) {
			t.Fatalf("expected hasHoldLabel to return true when any label matches")
		}
	})

	t.Run("explicit_positive_and_custom_hold_labels_omitting_stuck_and_immutable_after_new", func(t *testing.T) {
		custom := []string{"  Custom-Hold ", "Needs-Triage", "  "}
		rec := env.newReconciler(true, func(c *Config) {
			c.OrphanSweepInterval = 2 * time.Minute
			c.StaleIssueThreshold = 30 * time.Minute
			c.OrphanCloseCooldown = 10 * time.Minute
			c.StuckLabel = "  Custom-Stuck  "
			c.HoldLabels = custom
		})
		// Mutate caller slice after New to ensure holdLabelSet and cfg.HoldLabels are isolated.
		custom[0] = "other-label"

		if rec.cfg.OrphanSweepInterval != 2*time.Minute {
			t.Fatalf("OrphanSweepInterval = %v, want 2m", rec.cfg.OrphanSweepInterval)
		}
		if rec.cfg.StaleIssueThreshold != 30*time.Minute {
			t.Fatalf("StaleIssueThreshold = %v, want 30m", rec.cfg.StaleIssueThreshold)
		}
		if rec.cfg.OrphanCloseCooldown != 10*time.Minute {
			t.Fatalf("OrphanCloseCooldown = %v, want 10m", rec.cfg.OrphanCloseCooldown)
		}
		if !rec.hasHoldLabel([]string{"CUSTOM-HOLD"}) {
			t.Fatalf("expected custom-hold to match even after caller slice mutation")
		}
		if rec.hasHoldLabel([]string{"other-label"}) {
			t.Fatalf("did not expect mutated caller label to be in holdLabelSet")
		}
		if !rec.hasHoldLabel([]string{"needs-triage"}) {
			t.Fatalf("expected needs-triage to match")
		}
		if !rec.hasHoldLabel([]string{"custom-stuck"}) {
			t.Fatalf("expected custom StuckLabel to always be unioned into holdLabelSet")
		}
		for _, def := range wantHoldDefaults {
			if rec.hasHoldLabel([]string{def}) {
				t.Fatalf("custom HoldLabels should override defaults, unexpected match for %q", def)
			}
		}
		if rec.hasHoldLabel([]string{""}) {
			t.Fatalf("blank entries in HoldLabels must not match empty labels")
		}
	})

	t.Run("non_nil_empty_hold_labels_overrides_defaults_but_keeps_stuck", func(t *testing.T) {
		rec := env.newReconciler(true, func(c *Config) {
			c.HoldLabels = []string{}
		})
		if rec.cfg.HoldLabels == nil || len(rec.cfg.HoldLabels) != 0 {
			t.Fatalf("HoldLabels = %#v, want non-nil empty slice", rec.cfg.HoldLabels)
		}
		for _, def := range wantHoldDefaults {
			if rec.hasHoldLabel([]string{def}) {
				t.Fatalf("non-nil empty HoldLabels should override default %q", def)
			}
		}
		if !rec.hasHoldLabel([]string{DefaultStuckLabel}) {
			t.Fatalf("expected StuckLabel %q to remain matched when HoldLabels is empty", DefaultStuckLabel)
		}
		if !rec.hasHoldLabel([]string{"STUCK"}) {
			t.Fatalf("expected case-insensitive StuckLabel match when HoldLabels is empty")
		}
	})
}

func TestMetricsSnapshotActiveIssueStalled(t *testing.T) {
	ctx := context.Background()

	t.Run("no_active_issue_is_not_stalled", func(t *testing.T) {
		env := newTestEnv(t, true)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		snap := env.rec.MetricsSnapshot()
		if snap.HasActiveIssue || snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot() = %+v, want HasActiveIssue=false ActiveIssueStalled=false", snap)
		}
	})

	t.Run("lifecycle_coding_to_waiting_for_deploy_restart_and_exit", func(t *testing.T) {
		env := newTestEnv(t, true)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()

		// In CODING phase, even well past StaleIssueThreshold, stalled must be false.
		env.clock.Advance(2 * time.Hour)
		if snap := env.rec.MetricsSnapshot(); !snap.HasActiveIssue || snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(CODING after 2h) = %+v, want HasActiveIssue=true ActiveIssueStalled=false", snap)
		}

		// Transition to WAITING_FOR_DEPLOY by removing solver label with unregistered solver.
		if err := env.gh.RemoveLabel(ctx, id, DefaultSolverLabel); err != nil {
			t.Fatalf("RemoveLabel() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(waiting_for_deploy) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
		}

		// Below threshold (59m59s): not stalled.
		env.clock.Advance(time.Hour - time.Second)
		if snap := env.rec.MetricsSnapshot(); snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(59m59s) = %+v, want ActiveIssueStalled=false", snap)
		}

		// Exactly at threshold (1h): stalled.
		env.clock.Advance(time.Second)
		if snap := env.rec.MetricsSnapshot(); !snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(1h) = %+v, want ActiveIssueStalled=true", snap)
		}

		// Restart persistence via Hydrate on a fresh Reconciler.
		restarted := env.newReconciler(true)
		if err := restarted.Hydrate(ctx); err != nil {
			t.Fatalf("restarted.Hydrate() error = %v", err)
		}
		if snap := restarted.MetricsSnapshot(); !snap.HasActiveIssue || !snap.ActiveIssueStalled {
			t.Fatalf("restarted.MetricsSnapshot() = %+v, want HasActiveIssue=true ActiveIssueStalled=true", snap)
		}

		// Re-applying solver label moves phase out of WAITING_FOR_DEPLOY back to CODING -> stalled=false.
		if err := env.gh.AddLabel(ctx, id, DefaultSolverLabel); err != nil {
			t.Fatalf("AddLabel() error = %v", err)
		}
		if err := restarted.ReconcileOnce(ctx); err != nil {
			t.Fatalf("restarted.ReconcileOnce(back to CODING) error = %v", err)
		}
		if snap := restarted.MetricsSnapshot(); !snap.HasActiveIssue || snap.ActiveIssueStalled {
			t.Fatalf("restarted.MetricsSnapshot(back to CODING) = %+v, want HasActiveIssue=true ActiveIssueStalled=false", snap)
		}
	})

	t.Run("fallback_to_opened_at_and_missing_timestamps", func(t *testing.T) {
		env := newTestEnv(t, true)
		opened := env.clock.Now().Unix()

		st := &pb.StoredActiveIssue{
			IssueId:       42,
			Puzzle:        &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix:  opened,
			Phase:         pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY,
			UpdatedAtUnix: 0,
		}
		raw, err := proto.Marshal(st)
		if err != nil {
			t.Fatalf("proto.Marshal() error = %v", err)
		}
		if err := env.st.Write(ctx, vault.KeyActiveIssue, raw); err != nil {
			t.Fatalf("st.Write() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		env.clock.Advance(59 * time.Minute)
		if snap := env.rec.MetricsSnapshot(); snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(59m fallback) = %+v, want ActiveIssueStalled=false", snap)
		}
		env.clock.Advance(time.Minute)
		if snap := env.rec.MetricsSnapshot(); !snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(60m fallback) = %+v, want ActiveIssueStalled=true", snap)
		}

		// Both UpdatedAtUnix and OpenedAtUnix <= 0 must return ActiveIssueStalled=false.
		stZero := &pb.StoredActiveIssue{
			IssueId:       43,
			Puzzle:        &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			OpenedAtUnix:  0,
			Phase:         pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY,
			UpdatedAtUnix: 0,
		}
		rawZero, err := proto.Marshal(stZero)
		if err != nil {
			t.Fatalf("proto.Marshal() error = %v", err)
		}
		if err := env.st.Write(ctx, vault.KeyActiveIssue, rawZero); err != nil {
			t.Fatalf("st.Write() error = %v", err)
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate(zero timestamps) error = %v", err)
		}
		if snap := env.rec.MetricsSnapshot(); !snap.HasActiveIssue || snap.ActiveIssueStalled {
			t.Fatalf("MetricsSnapshot(both timestamps <= 0) = %+v, want HasActiveIssue=true ActiveIssueStalled=false", snap)
		}
	})
}

func TestMetricsSnapshotOrphanedByReasonDefensiveCopyAndRace(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, true)
	env.seedValidCookie(t)
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	env.rec.snapMu.Lock()
	env.rec.orphanedSnap = map[string]int32{
		"solved_orphan": 2,
		"duplicate":     1,
	}
	env.rec.snapMu.Unlock()

	// Without active issue, OrphanedByReason must still be populated and defensively copied.
	snapNoActive := env.rec.MetricsSnapshot()
	if snapNoActive.HasActiveIssue || snapNoActive.ActiveIssueStalled {
		t.Fatalf("MetricsSnapshot(no active) = %+v, want HasActiveIssue=false ActiveIssueStalled=false", snapNoActive)
	}
	wantMap := map[string]int32{"solved_orphan": 2, "duplicate": 1}
	if !reflect.DeepEqual(snapNoActive.OrphanedByReason, wantMap) {
		t.Fatalf("OrphanedByReason(no active) = %v, want %v", snapNoActive.OrphanedByReason, wantMap)
	}
	snapNoActive.OrphanedByReason["solved_orphan"] = 999
	snapNoActive.OrphanedByReason["injected"] = 42

	snapVerify := env.rec.MetricsSnapshot()
	if !reflect.DeepEqual(snapVerify.OrphanedByReason, wantMap) {
		t.Fatalf("OrphanedByReason mutated internal snapshot: got %v, want %v", snapVerify.OrphanedByReason, wantMap)
	}

	// With active issue, OrphanedByReason must also be defensively copied.
	if _, err := env.rec.PostNextProblem(ctx); err != nil {
		t.Fatalf("PostNextProblem() error = %v", err)
	}
	snapActive := env.rec.MetricsSnapshot()
	if !snapActive.HasActiveIssue {
		t.Fatalf("expected HasActiveIssue=true")
	}
	if !reflect.DeepEqual(snapActive.OrphanedByReason, wantMap) {
		t.Fatalf("OrphanedByReason(active) = %v, want %v", snapActive.OrphanedByReason, wantMap)
	}
	snapActive.OrphanedByReason["duplicate"] = 777
	if got := env.rec.MetricsSnapshot().OrphanedByReason; !reflect.DeepEqual(got, wantMap) {
		t.Fatalf("OrphanedByReason(active) mutated internal snapshot: got %v, want %v", got, wantMap)
	}

	// Concurrent reads and writes under -race.
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				env.rec.snapMu.Lock()
				env.rec.orphanedSnap = map[string]int32{
					"solved_orphan": int32((id + i) % 5),
					"held":          int32(i % 3),
				}
				env.rec.snapMu.Unlock()
			}
		}(w)
	}
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				s1 := env.rec.MetricsSnapshot()
				if s1.OrphanedByReason != nil {
					s1.OrphanedByReason["tamper"] = 1
				}
				s2 := env.rec.ReconcilerMetricsSnapshot()
				if s2.OrphanedByReason != nil {
					s2.OrphanedByReason["tamper"] = 2
				}
			}
		}()
	}
	wg.Wait()
}

func TestReconcilerSteppedBudgetAndAutoRetryDefaults(t *testing.T) {
	if DefaultMaxAutoCycles != 3 {
		t.Fatalf("DefaultMaxAutoCycles = %d, want 3", DefaultMaxAutoCycles)
	}
	if DefaultAutoRetryCooldown != time.Hour {
		t.Fatalf("DefaultAutoRetryCooldown = %v, want %v", DefaultAutoRetryCooldown, time.Hour)
	}
	if DefaultCycle2MaxWrongAnswerRetries != 8 {
		t.Fatalf("DefaultCycle2MaxWrongAnswerRetries = %d, want 8", DefaultCycle2MaxWrongAnswerRetries)
	}
	if DefaultCycle2MaxRuntimeRetries != 5 {
		t.Fatalf("DefaultCycle2MaxRuntimeRetries = %d, want 5", DefaultCycle2MaxRuntimeRetries)
	}
	if DefaultCycle3MaxWrongAnswerRetries != 10 {
		t.Fatalf("DefaultCycle3MaxWrongAnswerRetries = %d, want 10", DefaultCycle3MaxWrongAnswerRetries)
	}
	if DefaultCycle3MaxRuntimeRetries != 6 {
		t.Fatalf("DefaultCycle3MaxRuntimeRetries = %d, want 6", DefaultCycle3MaxRuntimeRetries)
	}

	assertDefaults := func(name string, cfg Config) {
		t.Helper()
		rec := New(Deps{}, cfg)
		if rec.cfg.MaxAutoCycles != DefaultMaxAutoCycles {
			t.Fatalf("%s: MaxAutoCycles = %d, want %d", name, rec.cfg.MaxAutoCycles, DefaultMaxAutoCycles)
		}
		if rec.cfg.AutoRetryCooldown != DefaultAutoRetryCooldown {
			t.Fatalf("%s: AutoRetryCooldown = %v, want %v", name, rec.cfg.AutoRetryCooldown, DefaultAutoRetryCooldown)
		}
		if rec.cfg.Cycle2MaxWrongAnswerRetries != DefaultCycle2MaxWrongAnswerRetries {
			t.Fatalf("%s: Cycle2MaxWrongAnswerRetries = %d, want %d", name, rec.cfg.Cycle2MaxWrongAnswerRetries, DefaultCycle2MaxWrongAnswerRetries)
		}
		if rec.cfg.Cycle2MaxRuntimeRetries != DefaultCycle2MaxRuntimeRetries {
			t.Fatalf("%s: Cycle2MaxRuntimeRetries = %d, want %d", name, rec.cfg.Cycle2MaxRuntimeRetries, DefaultCycle2MaxRuntimeRetries)
		}
		if rec.cfg.Cycle3MaxWrongAnswerRetries != DefaultCycle3MaxWrongAnswerRetries {
			t.Fatalf("%s: Cycle3MaxWrongAnswerRetries = %d, want %d", name, rec.cfg.Cycle3MaxWrongAnswerRetries, DefaultCycle3MaxWrongAnswerRetries)
		}
		if rec.cfg.Cycle3MaxRuntimeRetries != DefaultCycle3MaxRuntimeRetries {
			t.Fatalf("%s: Cycle3MaxRuntimeRetries = %d, want %d", name, rec.cfg.Cycle3MaxRuntimeRetries, DefaultCycle3MaxRuntimeRetries)
		}
	}

	assertDefaults("zero_config", Config{})
	assertDefaults("negative_config", Config{
		MaxAutoCycles:               -1,
		AutoRetryCooldown:           -time.Second,
		Cycle2MaxWrongAnswerRetries: -2,
		Cycle2MaxRuntimeRetries:     -1,
		Cycle3MaxWrongAnswerRetries: -3,
		Cycle3MaxRuntimeRetries:     -1,
	})

	// MaxAutoCycles == 1 is valid and disables auto-retries without defaulting to 3.
	recOne := New(Deps{}, Config{MaxAutoCycles: 1})
	if recOne.cfg.MaxAutoCycles != 1 {
		t.Fatalf("MaxAutoCycles = %d, want 1", recOne.cfg.MaxAutoCycles)
	}

	custom := New(Deps{}, Config{
		MaxAutoCycles:               5,
		AutoRetryCooldown:           30 * time.Minute,
		Cycle2MaxWrongAnswerRetries: 9,
		Cycle2MaxRuntimeRetries:     6,
		Cycle3MaxWrongAnswerRetries: 12,
		Cycle3MaxRuntimeRetries:     7,
	})
	if custom.cfg.MaxAutoCycles != 5 ||
		custom.cfg.AutoRetryCooldown != 30*time.Minute ||
		custom.cfg.Cycle2MaxWrongAnswerRetries != 9 ||
		custom.cfg.Cycle2MaxRuntimeRetries != 6 ||
		custom.cfg.Cycle3MaxWrongAnswerRetries != 12 ||
		custom.cfg.Cycle3MaxRuntimeRetries != 7 {
		t.Fatalf("custom config was overwritten: %+v", custom.cfg)
	}
}

func TestEffectiveBudgets(t *testing.T) {
	defaultCfg := Config{
		MaxWrongAnswerRetries:       DefaultMaxWrongAnswerRetries,
		MaxRuntimeRetries:           DefaultMaxRuntimeRetries,
		Cycle2MaxWrongAnswerRetries: DefaultCycle2MaxWrongAnswerRetries,
		Cycle2MaxRuntimeRetries:     DefaultCycle2MaxRuntimeRetries,
		Cycle3MaxWrongAnswerRetries: DefaultCycle3MaxWrongAnswerRetries,
		Cycle3MaxRuntimeRetries:     DefaultCycle3MaxRuntimeRetries,
	}

	tests := []struct {
		name        string
		cfg         Config
		cycle       int32
		wantWrong   int32
		wantRuntime int32
	}{
		{name: "negative_cycle", cfg: defaultCfg, cycle: -1, wantWrong: 5, wantRuntime: 3},
		{name: "zero_cycle", cfg: defaultCfg, cycle: 0, wantWrong: 5, wantRuntime: 3},
		{name: "cycle_1", cfg: defaultCfg, cycle: 1, wantWrong: 5, wantRuntime: 3},
		{name: "cycle_2", cfg: defaultCfg, cycle: 2, wantWrong: 8, wantRuntime: 5},
		{name: "cycle_3", cfg: defaultCfg, cycle: 3, wantWrong: 10, wantRuntime: 6},
		{name: "cycle_4_capped", cfg: defaultCfg, cycle: 4, wantWrong: 10, wantRuntime: 6},
		{name: "cycle_10_capped", cfg: defaultCfg, cycle: 10, wantWrong: 10, wantRuntime: 6},
		{
			name: "monotonic_c1_higher_than_c2_c3_cycle_1",
			cfg: Config{
				MaxWrongAnswerRetries:       12,
				MaxRuntimeRetries:           9,
				Cycle2MaxWrongAnswerRetries: 8,
				Cycle2MaxRuntimeRetries:     5,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       1,
			wantWrong:   12,
			wantRuntime: 9,
		},
		{
			name: "monotonic_c1_higher_than_c2_c3_cycle_2",
			cfg: Config{
				MaxWrongAnswerRetries:       12,
				MaxRuntimeRetries:           9,
				Cycle2MaxWrongAnswerRetries: 8,
				Cycle2MaxRuntimeRetries:     5,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       2,
			wantWrong:   12,
			wantRuntime: 9,
		},
		{
			name: "monotonic_c1_higher_than_c2_c3_cycle_3",
			cfg: Config{
				MaxWrongAnswerRetries:       12,
				MaxRuntimeRetries:           9,
				Cycle2MaxWrongAnswerRetries: 8,
				Cycle2MaxRuntimeRetries:     5,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       3,
			wantWrong:   12,
			wantRuntime: 9,
		},
		{
			name: "monotonic_c1_higher_than_c2_c3_cycle_4",
			cfg: Config{
				MaxWrongAnswerRetries:       12,
				MaxRuntimeRetries:           9,
				Cycle2MaxWrongAnswerRetries: 8,
				Cycle2MaxRuntimeRetries:     5,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       4,
			wantWrong:   12,
			wantRuntime: 9,
		},
		{
			name: "monotonic_c2_higher_than_c3_cycle_1",
			cfg: Config{
				MaxWrongAnswerRetries:       5,
				MaxRuntimeRetries:           3,
				Cycle2MaxWrongAnswerRetries: 12,
				Cycle2MaxRuntimeRetries:     7,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       1,
			wantWrong:   5,
			wantRuntime: 3,
		},
		{
			name: "monotonic_c2_higher_than_c3_cycle_2",
			cfg: Config{
				MaxWrongAnswerRetries:       5,
				MaxRuntimeRetries:           3,
				Cycle2MaxWrongAnswerRetries: 12,
				Cycle2MaxRuntimeRetries:     7,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       2,
			wantWrong:   12,
			wantRuntime: 7,
		},
		{
			name: "monotonic_c2_higher_than_c3_cycle_3",
			cfg: Config{
				MaxWrongAnswerRetries:       5,
				MaxRuntimeRetries:           3,
				Cycle2MaxWrongAnswerRetries: 12,
				Cycle2MaxRuntimeRetries:     7,
				Cycle3MaxWrongAnswerRetries: 10,
				Cycle3MaxRuntimeRetries:     6,
			},
			cycle:       3,
			wantWrong:   12,
			wantRuntime: 7,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotWrong, gotRuntime := effectiveBudgets(tc.cfg, tc.cycle)
			if gotWrong != tc.wantWrong || gotRuntime != tc.wantRuntime {
				t.Fatalf("effectiveBudgets(cycle=%d) = (%d, %d), want (%d, %d)",
					tc.cycle, gotWrong, gotRuntime, tc.wantWrong, tc.wantRuntime)
			}
		})
	}
}

func TestSteppedBudgetsEndToEnd(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)
	env.seedValidCookie(t)
	env.rec = env.newReconciler(false, func(c *Config) {
		c.MaxWrongAnswerRetries = 1
		c.MaxRuntimeRetries = 1
		c.Cycle2MaxWrongAnswerRetries = 2
		c.Cycle2MaxRuntimeRetries = 2
		c.Cycle3MaxWrongAnswerRetries = 3
		c.Cycle3MaxRuntimeRetries = 2
	})
	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	// Cycle 1 (1/1): opens 2015-1-1 and parks after 1 wrong answer.
	postResp, err := env.rec.PostNextProblem(ctx)
	if err != nil {
		t.Fatalf("PostNextProblem(cycle 1) error = %v", err)
	}
	p1ID := postResp.GetActiveIssue().GetIssueId()
	st, _, _ := env.rec.Status()
	if st.GetMaxWrongAnswerRetries() != 1 || st.GetMaxRuntimeRetries() != 1 || st.GetAttemptCycle() != 1 {
		t.Fatalf("cycle 1 initial status = %+v, want max 1/1 cycle 1", st)
	}

	_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
	env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 3, BuildVersion: "v1"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(cycle 1 park) error = %v", err)
	}

	p1Iss, _ := env.gh.GetIssue(ctx, p1ID)
	lastComment := p1Iss.Comments[len(p1Iss.Comments)-1].Body
	if !strings.Contains(lastComment, "`1/1`") || !strings.Contains(lastComment, "Cycle: `1`") {
		t.Fatalf("cycle 1 stuck comment = %q, want 1/1 and Cycle: `1`", lastComment)
	}

	// Helper to unstick 2015-1-1, clear active Day 2 issue, and open a fresh Cycle N issue for 2015-1-1.
	reactivate := func(wantCycle int32, wantMaxWrong, wantMaxRuntime int32) {
		t.Helper()
		prevID := p1ID
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle(cycle %d) error = %v", wantCycle, err)
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			if err := env.rec.clearActiveIssueLocked(ctx); err != nil {
				t.Fatalf("clearActiveIssueLocked(cycle %d) error = %v", wantCycle, err)
			}
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(cycle %d) error = %v", wantCycle, err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("cycle %d action = %v, want CREATED", wantCycle, resp.GetAction())
		}
		newID := resp.GetActiveIssue().GetIssueId()
		if newID == prevID {
			t.Fatalf("cycle %d expected fresh issue ID != %d", wantCycle, prevID)
		}
		prevIss, _ := env.gh.GetIssue(ctx, prevID)
		if prevIss.State != github.IssueStateClosed {
			t.Fatalf("cycle %d expected prior issue %d closed, got %q", wantCycle, prevID, prevIss.State)
		}
		p1ID = newID
		curSt, _, _ := env.rec.Status()
		if curSt.GetMaxWrongAnswerRetries() != wantMaxWrong ||
			curSt.GetMaxRuntimeRetries() != wantMaxRuntime ||
			curSt.GetAttemptCycle() != wantCycle {
			t.Fatalf("cycle %d initial status = %+v, want max %d/%d cycle %d",
				wantCycle, curSt, wantMaxWrong, wantMaxRuntime, wantCycle)
		}
		iss, _ := env.gh.GetIssue(ctx, p1ID)
		wantCycleHeader := fmt.Sprintf("Clean-Slate Retry Cycle %d", wantCycle)
		wantBudget := fmt.Sprintf("wrong answers `0/%d`, runtime/timeout `0/%d`", wantMaxWrong, wantMaxRuntime)
		if !strings.Contains(iss.Body, wantCycleHeader) || !strings.Contains(iss.Body, wantBudget) {
			t.Fatalf("cycle %d clean-slate body missing %q or %q:\n%s", wantCycle, wantCycleHeader, wantBudget, iss.Body)
		}
	}

	// Cycle 2 (2/2): first wrong answer retries, second wrong answer parks.
	reactivate(2, 2, 2)

	_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
	env.clock.Advance(2 * time.Minute)
	env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "11", DurationMs: 3, BuildVersion: "v2"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(cycle 2 failure 1) error = %v", err)
	}

	st, _, _ = env.rec.Status()
	if !st.GetHasActive() || st.GetIssueId() != p1ID || st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING ||
		st.GetWrongAnswerRetries() != 1 || st.GetMaxWrongAnswerRetries() != 2 || st.GetAttemptCycle() != 2 {
		t.Fatalf("cycle 2 after failure 1 status = %+v, want active CODING 1/2 cycle 2", st)
	}
	p1Iss, _ = env.gh.GetIssue(ctx, p1ID)
	if !slices.Contains(p1Iss.Labels, DefaultSolverLabel) || slices.Contains(p1Iss.Labels, DefaultStuckLabel) {
		t.Fatalf("cycle 2 failure 1 labels = %v, want %s and not %s", p1Iss.Labels, DefaultSolverLabel, DefaultStuckLabel)
	}
	lastComment = p1Iss.Comments[len(p1Iss.Comments)-1].Body
	if !strings.Contains(lastComment, "wrong answers `1/2`, runtime/timeout `0/2` (Cycle: `2`)") {
		t.Fatalf("cycle 2 diagnostic comment = %q", lastComment)
	}

	_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
	env.clock.Advance(2 * time.Minute)
	env.tracker.Register("v3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "12", DurationMs: 3, BuildVersion: "v3"})
	env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(cycle 2 failure 2) error = %v", err)
	}

	p1Iss, _ = env.gh.GetIssue(ctx, p1ID)
	if !slices.Contains(p1Iss.Labels, DefaultStuckLabel) {
		t.Fatalf("cycle 2 failure 2 expected %s label, got %v", DefaultStuckLabel, p1Iss.Labels)
	}
	lastComment = p1Iss.Comments[len(p1Iss.Comments)-1].Body
	if !strings.Contains(lastComment, "wrong answers `2/2`, runtime/timeout `0/2` (Cycle: `2`)") {
		t.Fatalf("cycle 2 stuck comment = %q", lastComment)
	}

	// Cycle 3 (3/2): first runtime failure retries, second runtime failure parks.
	reactivate(3, 3, 2)

	_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
	env.clock.Advance(2 * time.Minute)
	env.tracker.Register("v4", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveError(errors.New("boom 1"))
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(cycle 3 runtime 1) error = %v", err)
	}

	st, _, _ = env.rec.Status()
	if !st.GetHasActive() || st.GetIssueId() != p1ID || st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING ||
		st.GetRuntimeRetries() != 1 || st.GetMaxRuntimeRetries() != 2 || st.GetMaxWrongAnswerRetries() != 3 || st.GetAttemptCycle() != 3 {
		t.Fatalf("cycle 3 after runtime 1 status = %+v, want active CODING runtime 1/2 wrong max 3 cycle 3", st)
	}
	p1Iss, _ = env.gh.GetIssue(ctx, p1ID)
	lastComment = p1Iss.Comments[len(p1Iss.Comments)-1].Body
	if !strings.Contains(lastComment, "wrong answers `0/3`, runtime/timeout `1/2` (Cycle: `3`)") {
		t.Fatalf("cycle 3 diagnostic comment = %q", lastComment)
	}

	_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
	env.clock.Advance(2 * time.Minute)
	env.tracker.Register("v5", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
	env.solver.SetSolveError(errors.New("boom 2"))
	if err := env.rec.ReconcileOnce(ctx); err != nil {
		t.Fatalf("ReconcileOnce(cycle 3 runtime 2) error = %v", err)
	}

	p1Iss, _ = env.gh.GetIssue(ctx, p1ID)
	if !slices.Contains(p1Iss.Labels, DefaultStuckLabel) {
		t.Fatalf("cycle 3 failure 2 expected %s label, got %v", DefaultStuckLabel, p1Iss.Labels)
	}
	lastComment = p1Iss.Comments[len(p1Iss.Comments)-1].Body
	if !strings.Contains(lastComment, "wrong answers `0/3`, runtime/timeout `2/2` (Cycle: `3`)") {
		t.Fatalf("cycle 3 stuck comment = %q", lastComment)
	}

	// Cycle 4: capped at Cycle 3 budgets (3/2).
	reactivate(4, 3, 2)
}

func TestCleanSlateFlowAndDedup(t *testing.T) {
	ctx := context.Background()

	t.Run("closes_prior_before_create_preserves_history_and_cross_links", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
			c.Cycle2MaxWrongAnswerRetries = 3
			c.Cycle2MaxRuntimeRetries = 2
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		// Park 2015-1-1 in Cycle 1.
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		priorID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, priorID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park) error = %v", err)
		}

		// Unstick and clear active Day 2 issue.
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}

		// Record exact GitHub call ordering for githubridge dedup safety.
		var ops []string
		env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
			ops = append(ops, fmt.Sprintf("comment:%d", issueNumber))
			return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
		}
		env.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
			ops = append(ops, fmt.Sprintf("close:%d", issueNumber))
			return env.gh.FakeClient.CloseIssue(ctx, issueNumber)
		}
		env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
			openList, _ := env.gh.FakeClient.ListOpenIssues(ctx)
			for _, o := range openList {
				if o.Title == req.Title {
					t.Fatalf("githubridge dedup violation: open issue %d with title %q still open during CreateIssue", o.Number, req.Title)
				}
			}
			id, err := env.gh.FakeClient.CreateIssue(ctx, req)
			ops = append(ops, fmt.Sprintf("create:%d", id))
			return id, err
		}

		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(cycle 2) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("Action = %v, want CREATED", postResp.GetAction())
		}
		newID := postResp.GetActiveIssue().GetIssueId()
		wantOps := []string{
			fmt.Sprintf("comment:%d", priorID),
			fmt.Sprintf("close:%d", priorID),
			fmt.Sprintf("create:%d", newID),
			fmt.Sprintf("comment:%d", priorID),
		}
		if !slices.Equal(ops, wantOps) {
			t.Fatalf("GitHub call order = %v, want %v", ops, wantOps)
		}

		priorIss, _ := env.gh.GetIssue(ctx, priorID)
		if priorIss.State != github.IssueStateClosed {
			t.Fatalf("prior issue state = %q, want closed", priorIss.State)
		}
		if !slices.Contains(priorIss.Labels, DefaultStuckLabel) || !slices.Contains(priorIss.Labels, FailureLabelPrefix+normalizeParkReason(FailureClassWrongTooHigh)) {
			t.Fatalf("prior issue lost audit labels: %v", priorIss.Labels)
		}

		newIss, _ := env.gh.GetIssue(ctx, newID)
		if newIss.Title != "Solve 2015 Day 1 Part 1" ||
			!slices.Contains(newIss.Labels, DefaultSolverLabel) ||
			!slices.Equal(newIss.Assignees, []string{DefaultAssignee}) {
			t.Fatalf("unexpected fresh issue metadata: %+v", newIss)
		}
		if !strings.Contains(newIss.Body, "Clean-Slate Retry Cycle 2") || !strings.Contains(newIss.Body, "`42` (`too_high`)") {
			t.Fatalf("unexpected clean-slate body:\n%s", newIss.Body)
		}

		att, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok || att.GetIssueId() != newID || att.GetCycle() != 2 ||
			att.GetRejectedAnswers()["42"] != string(aoc.OutcomeTooHigh) ||
			att.GetBounds().GetUpper() != 42 || len(att.GetAttempts()) != 1 {
			t.Fatalf("unexpected preserved attempts after clean-slate activation: %+v", att)
		}
	})

	t.Run("cross_link_comment_failure_is_non_fatal", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		resp, _ := env.rec.PostNextProblem(ctx)
		priorID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, priorID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "42", DurationMs: 5, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		_ = env.rec.ReconcileOnce(ctx)

		_, _ = env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}

		env.gh.commentFn = func(ctx context.Context, issueNumber int64, body string) error {
			if issueNumber == priorID && strings.Contains(body, "now tracked in #") {
				return errors.New("transient cross-link failure")
			}
			return env.gh.FakeClient.CommentOnIssue(ctx, issueNumber, body)
		}

		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() failed on non-fatal cross-link error: %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("Action = %v, want CREATED", postResp.GetAction())
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() == priorID || st.GetAttemptCycle() != 2 {
			t.Fatalf("expected active Cycle 2 issue despite cross-link error, got %+v", st)
		}
	})
}

func TestCleanSlateFailClosedPuzzleInputPrivacy(t *testing.T) {
	ctx := context.Background()

	t.Run("fails_closed_when_rejected_answers_exist_and_input_unreadable", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		resp, _ := env.rec.PostNextProblem(ctx)
		priorID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, priorID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "((()", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park) error = %v", err)
		}

		_, _ = env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}

		failInputRead := true
		env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
			if failInputRead && key == vault.KeyInput(2015, 1) {
				return nil, errors.New("pstore input unavailable")
			}
			return env.st.MemoryStore.Read(ctx, key)
		}
		createCalls := 0
		env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
			createCalls++
			return env.gh.FakeClient.CreateIssue(ctx, req)
		}

		if _, err := env.rec.PostNextProblem(ctx); err == nil {
			t.Fatalf("expected fail-closed error when GetPuzzleInput fails with rejected answers")
		}
		if createCalls != 0 {
			t.Fatalf("CreateIssue called %d times on GetPuzzleInput failure, want 0", createCalls)
		}

		// Once input becomes readable again, next tick creates the clean-slate issue with redacted input.
		failInputRead = false
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(retry after input restored) error = %v", err)
		}
		if createCalls != 1 || postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("expected 1 CreateIssue after restore, got calls=%d resp=%+v", createCalls, postResp)
		}
		newIss, _ := env.gh.GetIssue(ctx, postResp.GetActiveIssue().GetIssueId())
		if !strings.Contains(newIss.Body, "[redacted-input]") {
			t.Fatalf("expected puzzle input redacted in clean-slate body:\n%s", newIss.Body)
		}
	})

	t.Run("does_not_require_puzzle_input_when_no_rejected_answers", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxRuntimeRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		resp, _ := env.rec.PostNextProblem(ctx)
		priorID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, priorID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveError(errors.New("runtime crash"))
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(runtime park) error = %v", err)
		}

		_, _ = env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}

		env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
			if key == vault.KeyInput(2015, 1) {
				return nil, errors.New("pstore input unavailable")
			}
			return env.st.MemoryStore.Read(ctx, key)
		}
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() unexpected error with 0 rejected answers: %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("Action = %v, want CREATED", postResp.GetAction())
		}
	})
}

func TestLatestTestedBuildVersion(t *testing.T) {
	if got := latestTestedBuildVersion(nil); got != "" {
		t.Fatalf("nil attempts = %q, want empty", got)
	}
	if got := latestTestedBuildVersion(&pb.StoredPuzzleAttempts{}); got != "" {
		t.Fatalf("empty attempts = %q, want empty", got)
	}
	allUnknown := &pb.StoredPuzzleAttempts{
		Attempts: []*pb.PuzzleAttemptRecord{
			{BuildVersion: ""},
			{BuildVersion: "unknown"},
			{BuildVersion: " UNKNOWN "},
		},
	}
	if got := latestTestedBuildVersion(allUnknown); got != "" {
		t.Fatalf("allUnknown = %q, want empty", got)
	}
	mixed := &pb.StoredPuzzleAttempts{
		Attempts: []*pb.PuzzleAttemptRecord{
			{BuildVersion: "v1.0.0"},
			{BuildVersion: "v1.2.0"},
			{BuildVersion: " unknown "},
			nil,
			{BuildVersion: ""},
		},
	}
	if got := latestTestedBuildVersion(mixed); got != "v1.2.0" {
		t.Fatalf("mixed = %q, want v1.2.0", got)
	}
}

func TestStaleBuildSuppressionCycle2(t *testing.T) {
	ctx := context.Background()

	t.Run("live_mode_suppresses_stale_cycle1_build_until_new_deploy", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		resp, _ := env.rec.PostNextProblem(ctx)
		p1ID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 3, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park) error = %v", err)
		}

		// Also append a trailing "unknown" record to verify latestTestedBuildVersion skips it and picks "v1".
		att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		att.Attempts = append(att.Attempts, &pb.PuzzleAttemptRecord{AttemptNumber: 2, Cycle: 1, BuildVersion: "unknown"})
		_ = env.rec.saveAttemptsLocked(ctx, att)

		_, _ = env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}

		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(cycle 2) error = %v", err)
		}
		p2ID := postResp.GetActiveIssue().GetIssueId()
		if postResp.GetActiveIssue().GetLastTestedVersion() != "v1" {
			t.Fatalf("LastTestedVersion = %q, want v1", postResp.GetActiveIssue().GetLastTestedVersion())
		}

		// Remove solver label while solver still reports stale Cycle 1 build "v1".
		_ = env.gh.RemoveLabel(ctx, p2ID, DefaultSolverLabel)
		solveCallsBefore := len(env.solver.SolveCalls())
		subsBefore := len(env.aoc.Submissions())

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(stale v1) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != solveCallsBefore {
			t.Fatalf("SolveCalls changed on stale build v1: %d -> %d", solveCallsBefore, len(env.solver.SolveCalls()))
		}
		if len(env.aoc.Submissions()) != subsBefore {
			t.Fatalf("AoC Submissions changed on stale build v1: %d -> %d", subsBefore, len(env.aoc.Submissions()))
		}
		st, _, _ := env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
		}

		// Register new build "v2" -> validates and submits normally.
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "280", DurationMs: 2, BuildVersion: "v2"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(v2) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != solveCallsBefore+1 {
			t.Fatalf("expected 1 SolveCall on new build v2, got %d", len(env.solver.SolveCalls())-solveCallsBefore)
		}
		if len(env.aoc.Submissions()) != subsBefore+1 {
			t.Fatalf("expected 1 AoC submission on new build v2, got %d", len(env.aoc.Submissions())-subsBefore)
		}
	})

	t.Run("dry_run_mode_transitions_to_waiting_for_deploy_on_stale_build", func(t *testing.T) {
		env := newTestEnv(t, true)
		env.seedValidCookie(t)
		_ = env.rec.Hydrate(ctx)

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "232", DurationMs: 4, BuildVersion: "v1"})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dry-run v1) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls = %d, want 1", len(env.solver.SolveCalls()))
		}

		// Second tick with same v1 transitions phase to WAITING_FOR_DEPLOY without calling Solver.Solve.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(stale dry-run v1) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != 1 {
			t.Fatalf("SolveCalls = %d, want still 1", len(env.solver.SolveCalls()))
		}
		st, _, _ := env.rec.Status()
		if st.GetPhase() != pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY {
			t.Fatalf("phase = %v, want WAITING_FOR_DEPLOY", st.GetPhase())
		}

		// New build v2 triggers dry-run validation normally.
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "233", DurationMs: 4, BuildVersion: "v2"})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(dry-run v2) error = %v", err)
		}
		if len(env.solver.SolveCalls()) != 2 {
			t.Fatalf("SolveCalls = %d, want 2", len(env.solver.SolveCalls()))
		}
		st, _, _ = env.rec.Status()
		if st.GetLastDryRunVersion() != "v2" {
			t.Fatalf("LastDryRunVersion = %q, want v2", st.GetLastDryRunVersion())
		}
	})
}

func TestCleanSlateCrashRecovery(t *testing.T) {
	ctx := context.Background()

	setupParkedAndUnstuck := func(t *testing.T) (*testEnv, int64) {
		t.Helper()
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 1
		})
		_ = env.rec.Hydrate(ctx)

		resp, _ := env.rec.PostNextProblem(ctx)
		priorID := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, priorID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 3, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park) error = %v", err)
		}
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			_ = env.gh.CloseIssue(ctx, cur.GetIssueId())
			_ = env.rec.clearActiveIssueLocked(ctx)
		}
		return env, priorID
	}

	t.Run("failure_after_transition_comment_before_close_no_duplicate_comment", func(t *testing.T) {
		env, priorID := setupParkedAndUnstuck(t)
		failClose := true
		env.gh.closeFn = func(ctx context.Context, issueNumber int64) error {
			if failClose && issueNumber == priorID {
				return errors.New("transient close error")
			}
			return env.gh.FakeClient.CloseIssue(ctx, issueNumber)
		}

		if _, err := env.rec.PostNextProblem(ctx); err == nil {
			t.Fatalf("expected error on CloseIssue failure")
		}
		priorIss, _ := env.gh.GetIssue(ctx, priorID)
		commentsAfterFail := len(priorIss.Comments)

		failClose = false
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(retry) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("Action = %v, want CREATED", postResp.GetAction())
		}
		priorIss, _ = env.gh.GetIssue(ctx, priorID)
		if priorIss.State != github.IssueStateClosed {
			t.Fatalf("expected prior issue %d closed on retry", priorID)
		}
		transitionCount := 0
		for _, c := range priorIss.Comments {
			if strings.Contains(c.Body, "closing this prior cycle issue") {
				transitionCount++
			}
		}
		if transitionCount != 1 {
			t.Fatalf("transition comment count = %d, want 1 (commentsAfterFail=%d, total=%d)", transitionCount, commentsAfterFail, len(priorIss.Comments))
		}
	})

	t.Run("failure_after_close_before_create", func(t *testing.T) {
		env, priorID := setupParkedAndUnstuck(t)
		failCreate := true
		env.gh.createFn = func(ctx context.Context, req github.CreateIssueRequest) (int64, error) {
			if failCreate {
				return 0, errors.New("transient create error")
			}
			return env.gh.FakeClient.CreateIssue(ctx, req)
		}

		if _, err := env.rec.PostNextProblem(ctx); err == nil {
			t.Fatalf("expected error on CreateIssue failure")
		}
		priorIss, _ := env.gh.GetIssue(ctx, priorID)
		if priorIss.State != github.IssueStateClosed {
			t.Fatalf("expected prior issue %d closed before create error", priorID)
		}

		failCreate = false
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(retry) error = %v", err)
		}
		newID := postResp.GetActiveIssue().GetIssueId()
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED || newID == priorID {
			t.Fatalf("unexpected retry response: %+v", postResp)
		}
		priorIss, _ = env.gh.GetIssue(ctx, priorID)
		lastComment := priorIss.Comments[len(priorIss.Comments)-1].Body
		if !strings.Contains(lastComment, fmt.Sprintf("#%d", newID)) {
			t.Fatalf("expected cross-link comment referencing #%d, got %q", newID, lastComment)
		}
	})

	t.Run("crash_after_create_before_save_active_issue_adopts_and_seeds", func(t *testing.T) {
		env, priorID := setupParkedAndUnstuck(t)
		failActiveWrite := true
		env.st.writeFn = func(ctx context.Context, key string, val []byte) error {
			if failActiveWrite && key == vault.KeyActiveIssue {
				failActiveWrite = false
				return errors.New("simulated crash before saveActiveIssue")
			}
			return env.st.MemoryStore.Write(ctx, key, val)
		}

		if _, err := env.rec.PostNextProblem(ctx); err == nil {
			t.Fatalf("expected error on simulated crash writing KeyActiveIssue")
		}

		// Locate the newly created open Cycle 2 issue on GitHub.
		openIssues, _ := env.gh.ListOpenIssues(ctx)
		var newOpenID int64
		for _, iss := range openIssues {
			if iss.Title == "Solve 2015 Day 1 Part 1" && iss.Number != priorID {
				newOpenID = iss.Number
				break
			}
		}
		if newOpenID <= 0 {
			t.Fatalf("expected open Cycle 2 issue on GitHub after crash")
		}

		// Next tick adopts the created issue, preserves it open, seeds LastTestedVersion, updates attempts.IssueId, and cross-links priorID.
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(adopt after crash) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_ADOPTED {
			t.Fatalf("Action = %v, want ADOPTED", postResp.GetAction())
		}
		active := postResp.GetActiveIssue()
		if active.GetIssueId() != newOpenID || active.GetLastTestedVersion() != "v1" || active.GetAttemptCycle() != 2 {
			t.Fatalf("adopted active issue = %+v, want IssueId=%d LastTestedVersion=v1 AttemptCycle=2", active, newOpenID)
		}
		adoptedIss, _ := env.gh.GetIssue(ctx, newOpenID)
		if adoptedIss.State != github.IssueStateOpen {
			t.Fatalf("adopted issue %d was closed unexpectedly: %q", newOpenID, adoptedIss.State)
		}
		att, _ := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if att.GetIssueId() != newOpenID {
			t.Fatalf("attempts.IssueId = %d, want %d", att.GetIssueId(), newOpenID)
		}
		priorIss, _ := env.gh.GetIssue(ctx, priorID)
		lastComment := priorIss.Comments[len(priorIss.Comments)-1].Body
		if !strings.Contains(lastComment, fmt.Sprintf("#%d", newOpenID)) {
			t.Fatalf("expected cross-link comment referencing #%d on prior issue %d, got %q", newOpenID, priorID, lastComment)
		}
	})
}

func seedDrainedCalendars(t *testing.T, env *testEnv, overrides map[string]int32) {
	t.Helper()
	latestYear := puzzle.LatestEligibleYear(env.clock.Now())
	yearStars := make(map[int32]int32)
	for y := puzzle.FirstAoCYear; y <= latestYear; y++ {
		days := puzzle.DaysInYear(y)
		dayMap := make(map[int32]int32, days)
		var total int32
		for d := int32(1); d <= days; d++ {
			stars := int32(2)
			if override, ok := overrides[fmt.Sprintf("%d-%d", y, d)]; ok {
				stars = override
			}
			dayMap[d] = stars
			total += stars
		}
		env.aoc.SetStars(y, &aoc.StarCalendar{Year: y, Stars: dayMap})
		yearStars[y] = total
	}
	env.aoc.SetEvents(&aoc.EventSummary{YearStars: yearStars})
	env.seedValidCookie(t)
}

func TestAutoRetryQueueDrainedFallback(t *testing.T) {
	ctx := context.Background()

	t.Run("normal_queue_takes_priority_over_cooled_down_parked_puzzle", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedDrainedCalendars(t, env, map[string]int32{
			"2015-1": 0,
			"2015-2": 0,
		})
		env.aoc.SetInput(2015, 2, []byte("1x1x1\n"))
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		priorID, err := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
			Title:  puzzle.FormatIssueTitle(2015, 1, 1),
			Labels: []string{DefaultStuckLabel, FailureLabelPrefix + FailureClassWrong},
		})
		if err != nil {
			t.Fatalf("CreateIssue(parked) error = %v", err)
		}
		if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
			IssueId:      priorID,
			Reason:       FailureClassWrong,
			ParkedAtUnix: env.clock.Now().Add(-2 * time.Hour).Unix(),
		}); err != nil {
			t.Fatalf("ParkPuzzle() error = %v", err)
		}

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetPuzzle().GetYear() != 2015 || st.GetPuzzle().GetDay() != 2 || st.GetPuzzle().GetPart() != 1 {
			t.Fatalf("active issue = %+v, want normal queue puzzle 2015-2-1", st)
		}
		stuck := env.vault.StuckEntries()
		if len(stuck) != 1 || stuck[0].GetPuzzle().GetDay() != 1 {
			t.Fatalf("expected 2015-1-1 to remain parked while normal queue has work, got %+v", stuck)
		}
	})

	t.Run("queue_drained_auto_retry_via_reconcile_and_post_next_all_reasons", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedDrainedCalendars(t, env, map[string]int32{
			"2015-1": 1,
			"2015-2": 1,
			"2015-3": 1,
			"2015-4": 1,
		})
		for d := int32(1); d <= 4; d++ {
			env.aoc.SetInput(2015, d, []byte("input\n"))
		}
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		// Seed 2015-1-2 at Cycle 2 (wrong_answer), and Days 2..4 Part 2 at Cycle 1
		// covering timeout, runtime_error, and duplicate_answer.
		parkAt := env.clock.Now().Unix()
		seedParked := func(day, cycle int32, reason string) int64 {
			t.Helper()
			id, err := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, day, 2),
				Labels: []string{DefaultStuckLabel, FailureLabelPrefix + reason},
			})
			if err != nil {
				t.Fatalf("CreateIssue(2015-%d-2) error = %v", day, err)
			}
			att := &pb.StoredPuzzleAttempts{
				Puzzle:  &pb.PuzzleKey{Year: 2015, Day: day, Part: 2},
				IssueId: id,
				Cycle:   cycle,
			}
			if err := env.rec.saveAttemptsLocked(ctx, att); err != nil {
				t.Fatalf("saveAttemptsLocked(2015-%d-2) error = %v", day, err)
			}
			if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: day, Part: 2},
				IssueId:      id,
				Reason:       reason,
				ParkedAtUnix: parkAt,
			}); err != nil {
				t.Fatalf("ParkPuzzle(2015-%d-2) error = %v", day, err)
			}
			return id
		}

		id1 := seedParked(1, 2, FailureClassWrong)
		id2 := seedParked(2, 1, FailureClassTimeout)
		id3 := seedParked(3, 1, FailureClassRuntimeError)
		id4 := seedParked(4, 1, FailureClassDuplicateAnswer)

		// Before cooldown elapses: NextEligiblePuzzle and PostNextProblem report all_solved_or_parked.
		env.clock.Advance(30 * time.Minute)
		nextKey, _, nextReason, err := env.vault.NextEligiblePuzzle(ctx)
		if err != nil || nextKey != nil || nextReason != "all_solved_or_parked" {
			t.Fatalf("NextEligiblePuzzle(before cooldown) = (%v, %q, %v), want (nil, all_solved_or_parked, nil)", nextKey, nextReason, err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(before cooldown) error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE || resp.GetReason() != "all_solved_or_parked" {
			t.Fatalf("PostNextProblem(before cooldown) = %+v, want NONE/all_solved_or_parked", resp)
		}

		// After cooldown elapses: GetStatus.NextPuzzle path (NextEligiblePuzzle) still reports
		// all_solved_or_parked until ReconcileOnce/PostNextProblem unsticks a candidate.
		env.clock.Advance(35 * time.Minute)
		nextKey, _, nextReason, err = env.vault.NextEligiblePuzzle(ctx)
		if err != nil || nextKey != nil || nextReason != "all_solved_or_parked" {
			t.Fatalf("NextEligiblePuzzle(after cooldown) = (%v, %q, %v), want (nil, all_solved_or_parked, nil)", nextKey, nextReason, err)
		}

		// 1) ReconcileOnce picks lowest-cycle (1), oldest coord: 2015-2-2 (timeout).
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(auto-retry 2015-2-2) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetPuzzle().GetDay() != 2 || st.GetPuzzle().GetPart() != 2 || st.GetAttemptCycle() != 2 {
			t.Fatalf("active after ReconcileOnce = %+v, want 2015-2-2 cycle 2", st)
		}
		iss2, _ := env.gh.GetIssue(ctx, id2)
		if iss2.State != github.IssueStateClosed {
			t.Fatalf("expected prior parked issue %d closed, got %q", id2, iss2.State)
		}
		// Solve 2015-2-2 and clear active issue so we can trigger the next auto-retry via PostNextProblem.
		_ = env.gh.RemoveLabel(ctx, st.GetIssueId(), DefaultSolverLabel)
		env.tracker.Register("v-solve-2", []*pb.PuzzleKey{{Year: 2015, Day: 2, Part: 2}})
		env.solver.SetSolveResponse(2015, 2, 2, &pb.SolveResponse{Answer: "42", DurationMs: 2, BuildVersion: "v-solve-2"})
		env.aoc.SetSubmitResult(2015, 2, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-2-2) error = %v", err)
		}

		// Wait: solving 2015-2-2 triggers reconcile completion, which clears active and waits for next tick (or triggers next).
		// Check whether 2015-3-2 (runtime_error, Cycle 1->2) was picked or pick it via PostNextProblem.
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			if cur.GetPuzzle().GetDay() != 3 || cur.GetAttemptCycle() != 2 {
				t.Fatalf("unexpected active after solving 2015-2-2: %+v", cur)
			}
		} else {
			postResp, err := env.rec.PostNextProblem(ctx)
			if err != nil {
				t.Fatalf("PostNextProblem(2015-3-2) error = %v", err)
			}
			if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED ||
				postResp.GetActiveIssue().GetPuzzle().GetDay() != 3 ||
				postResp.GetActiveIssue().GetAttemptCycle() != 2 {
				t.Fatalf("PostNextProblem(2015-3-2) = %+v, want CREATED 2015-3-2 cycle 2", postResp)
			}
		}
		iss3, _ := env.gh.GetIssue(ctx, id3)
		if iss3.State != github.IssueStateClosed {
			t.Fatalf("expected prior parked issue %d closed, got %q", id3, iss3.State)
		}

		// Solve 2015-3-2 cleanly, clear active, and test PostNextProblem directly for 2015-4-2 (duplicate_answer).
		cur, _, _ := env.rec.Status()
		_ = env.gh.RemoveLabel(ctx, cur.GetIssueId(), DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v-solve-3", []*pb.PuzzleKey{{Year: 2015, Day: 3, Part: 2}})
		env.solver.SetSolveResponse(2015, 3, 2, &pb.SolveResponse{Answer: "43", DurationMs: 2, BuildVersion: "v-solve-3"})
		env.aoc.SetSubmitResult(2015, 3, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-3-2) error = %v", err)
		}
		// Reset active if already posted, or invoke PostNextProblem if not active.
		cur, _, _ = env.rec.Status()
		if !cur.GetHasActive() {
			postResp, err := env.rec.PostNextProblem(ctx)
			if err != nil {
				t.Fatalf("PostNextProblem(2015-4-2) error = %v", err)
			}
			if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED ||
				postResp.GetActiveIssue().GetPuzzle().GetDay() != 4 ||
				postResp.GetActiveIssue().GetAttemptCycle() != 2 {
				t.Fatalf("PostNextProblem(2015-4-2) = %+v, want CREATED 2015-4-2 cycle 2", postResp)
			}
			cur = postResp.GetActiveIssue()
		}
		if cur.GetPuzzle().GetDay() != 4 || cur.GetAttemptCycle() != 2 {
			t.Fatalf("expected 2015-4-2 cycle 2 next, got %+v", cur)
		}
		iss4, _ := env.gh.GetIssue(ctx, id4)
		if iss4.State != github.IssueStateClosed {
			t.Fatalf("expected prior parked issue %d closed, got %q", id4, iss4.State)
		}

		// Solve 2015-4-2; now only Cycle 2 2015-1-2 (wrong_answer) remains -> advances to Cycle 3!
		_ = env.gh.RemoveLabel(ctx, cur.GetIssueId(), DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v-solve-4", []*pb.PuzzleKey{{Year: 2015, Day: 4, Part: 2}})
		env.solver.SetSolveResponse(2015, 4, 2, &pb.SolveResponse{Answer: "44", DurationMs: 2, BuildVersion: "v-solve-4"})
		env.aoc.SetSubmitResult(2015, 4, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-4-2) error = %v", err)
		}
		cur, _, _ = env.rec.Status()
		if !cur.GetHasActive() {
			postResp, err := env.rec.PostNextProblem(ctx)
			if err != nil {
				t.Fatalf("PostNextProblem(2015-1-2 cycle 3) error = %v", err)
			}
			cur = postResp.GetActiveIssue()
		}
		if !cur.GetHasActive() || cur.GetPuzzle().GetDay() != 1 || cur.GetPuzzle().GetPart() != 2 || cur.GetAttemptCycle() != 3 {
			t.Fatalf("expected 2015-1-2 cycle 3 after all Cycle 1 entries cleared, got %+v", cur)
		}
		iss1, _ := env.gh.GetIssue(ctx, id1)
		if iss1.State != github.IssueStateClosed {
			t.Fatalf("expected prior parked issue %d closed, got %q", id1, iss1.State)
		}
		if len(env.vault.StuckEntries()) != 0 {
			t.Fatalf("expected empty stuck map after all candidates unstuck, got %+v", env.vault.StuckEntries())
		}
	})

	t.Run("full_automatic_cycle_1_to_2_to_3_stepped_budgets_and_cycle_3_cap", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedDrainedCalendars(t, env, map[string]int32{
			"2015-1": 0,
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		exhaustWrongAnswers := func(cycle int32, count int, verPrefix string) int64 {
			t.Helper()
			st, _, _ := env.rec.Status()
			id := st.GetIssueId()
			for i := 1; i <= count; i++ {
				_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
				env.clock.Advance(2 * time.Minute)
				ver := fmt.Sprintf("%s-%d", verPrefix, i)
				env.tracker.Register(ver, []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
				env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{
					Answer:       fmt.Sprintf("%d", int(cycle)*100+i),
					DurationMs:   3,
					BuildVersion: ver,
				})
				env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
				if err := env.rec.ReconcileOnce(ctx); err != nil {
					t.Fatalf("ReconcileOnce(cycle %d attempt %d) error = %v", cycle, i, err)
				}
			}
			st, _, _ = env.rec.Status()
			if st.GetHasActive() {
				t.Fatalf("expected puzzle parked after %d wrong answers in cycle %d, still active: %+v", count, cycle, st)
			}
			iss, _ := env.gh.GetIssue(ctx, id)
			if !slices.Contains(iss.Labels, DefaultStuckLabel) {
				t.Fatalf("expected %s on issue %d after exhausting cycle %d", DefaultStuckLabel, id, cycle)
			}
			return id
		}

		// Cycle 1: 5/3 budget.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle 1 start) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetAttemptCycle() != 1 || st.GetMaxWrongAnswerRetries() != 5 || st.GetMaxRuntimeRetries() != 3 {
			t.Fatalf("cycle 1 initial status = %+v, want cycle 1 max 5/3", st)
		}
		c1ID := exhaustWrongAnswers(1, 5, "c1")

		// Cooldown elapses -> ReconcileOnce auto-triggers Cycle 2 (8/5 budget).
		env.clock.Advance(DefaultAutoRetryCooldown)
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(auto-retry cycle 2) error = %v", err)
		}
		st, _, _ = env.rec.Status()
		c2ID := st.GetIssueId()
		if !st.GetHasActive() || c2ID == c1ID || st.GetAttemptCycle() != 2 ||
			st.GetMaxWrongAnswerRetries() != 8 || st.GetMaxRuntimeRetries() != 5 ||
			st.GetWrongAnswerRetries() != 0 || st.GetRuntimeRetries() != 0 {
			t.Fatalf("cycle 2 initial status = %+v, want new issue != %d cycle 2 max 8/5", st, c1ID)
		}
		c1Iss, _ := env.gh.GetIssue(ctx, c1ID)
		if c1Iss.State != github.IssueStateClosed {
			t.Fatalf("expected Cycle 1 issue %d closed", c1ID)
		}
		c2Iss, _ := env.gh.GetIssue(ctx, c2ID)
		if !strings.Contains(c2Iss.Body, "Clean-Slate Retry Cycle 2") || !strings.Contains(c2Iss.Body, "wrong answers `0/8`, runtime/timeout `0/5`") {
			t.Fatalf("Cycle 2 body missing stepped budget:\n%s", c2Iss.Body)
		}
		exhaustWrongAnswers(2, 8, "c2")

		// Cooldown elapses -> PostNextProblem auto-triggers Cycle 3 (10/6 budget).
		env.clock.Advance(DefaultAutoRetryCooldown)
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(auto-retry cycle 3) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_CREATED {
			t.Fatalf("PostNextProblem(cycle 3) action = %v, want CREATED", postResp.GetAction())
		}
		st, _, _ = env.rec.Status()
		c3ID := st.GetIssueId()
		if !st.GetHasActive() || c3ID == c2ID || st.GetAttemptCycle() != 3 ||
			st.GetMaxWrongAnswerRetries() != 10 || st.GetMaxRuntimeRetries() != 6 ||
			st.GetWrongAnswerRetries() != 0 || st.GetRuntimeRetries() != 0 {
			t.Fatalf("cycle 3 initial status = %+v, want new issue != %d cycle 3 max 10/6", st, c2ID)
		}
		c2Iss, _ = env.gh.GetIssue(ctx, c2ID)
		if c2Iss.State != github.IssueStateClosed {
			t.Fatalf("expected Cycle 2 issue %d closed", c2ID)
		}
		c3Iss, _ := env.gh.GetIssue(ctx, c3ID)
		if !strings.Contains(c3Iss.Body, "Clean-Slate Retry Cycle 3") || !strings.Contains(c3Iss.Body, "wrong answers `0/10`, runtime/timeout `0/6`") {
			t.Fatalf("Cycle 3 body missing stepped budget:\n%s", c3Iss.Body)
		}
		exhaustWrongAnswers(3, 10, "c3")

		// Cycle 3 exhausted: stays parked indefinitely even after 24h cooldown until manual UnstickPuzzle.
		env.clock.Advance(24 * time.Hour)
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(post-cycle-3) error = %v", err)
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			t.Fatalf("expected no auto-retry after Cycle 3 exhaustion, got active %+v", cur)
		}
		postResp, err = env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(post-cycle-3) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE || len(env.vault.StuckEntries()) != 1 {
			t.Fatalf("expected puzzle to remain parked after Cycle 3 exhaustion, resp=%+v stuck=%+v", postResp, env.vault.StuckEntries())
		}

		// Manual UnstickPuzzle advances Cycle 3 -> Cycle 4 using clean-slate fresh issue flow and 10/6 budget.
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle(cycle 4) error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle 4) error = %v", err)
		}
		st, _, _ = env.rec.Status()
		c4ID := st.GetIssueId()
		if !st.GetHasActive() || c4ID == c3ID || st.GetAttemptCycle() != 4 ||
			st.GetMaxWrongAnswerRetries() != 10 || st.GetMaxRuntimeRetries() != 6 {
			t.Fatalf("cycle 4 status = %+v, want new issue != %d cycle 4 max 10/6", st, c3ID)
		}
		c3Iss, _ = env.gh.GetIssue(ctx, c3ID)
		if c3Iss.State != github.IssueStateClosed {
			t.Fatalf("expected Cycle 3 issue %d closed on manual unstick", c3ID)
		}
	})

	t.Run("max_auto_cycles_one_disables_auto_retry_manual_unstick_still_works", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedDrainedCalendars(t, env, map[string]int32{"2015-1": 0})
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxAutoCycles = 1
			c.MaxWrongAnswerRetries = 1
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		// Start and park Cycle 1.
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(start) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		c1ID := st.GetIssueId()
		_ = env.gh.RemoveLabel(ctx, c1ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "99", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(park) error = %v", err)
		}

		// Even after 24h, MaxAutoCycles == 1 never auto-retries.
		env.clock.Advance(24 * time.Hour)
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(disabled auto-retry) error = %v", err)
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			t.Fatalf("expected no active issue when MaxAutoCycles=1, got %+v", cur)
		}
		postResp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem(disabled auto-retry) error = %v", err)
		}
		if postResp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_NONE || len(env.vault.StuckEntries()) != 1 {
			t.Fatalf("expected puzzle to remain parked when MaxAutoCycles=1, resp=%+v", postResp)
		}

		// Manual UnstickPuzzle still advances to Cycle 2 clean-slate issue.
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle() error = %v", err)
		}
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(manual cycle 2) error = %v", err)
		}
		st, _, _ = env.rec.Status()
		if !st.GetHasActive() || st.GetIssueId() == c1ID || st.GetAttemptCycle() != 2 {
			t.Fatalf("expected fresh Cycle 2 issue after manual unstick, got %+v", st)
		}
	})

	t.Run("load_attempts_error_during_candidate_scan_leaves_stuck_map_untouched", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedDrainedCalendars(t, env, map[string]int32{
			"2015-1": 1,
			"2015-2": 1,
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		parkAt := env.clock.Now().Add(-2 * time.Hour).Unix()
		for _, day := range []int32{1, 2} {
			id, _ := env.gh.CreateIssue(ctx, github.CreateIssueRequest{
				Title:  puzzle.FormatIssueTitle(2015, day, 2),
				Labels: []string{DefaultStuckLabel, FailureLabelPrefix + FailureClassWrong},
			})
			if err := env.vault.ParkPuzzle(ctx, &pb.StuckEntry{
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: day, Part: 2},
				IssueId:      id,
				Reason:       FailureClassWrong,
				ParkedAtUnix: parkAt,
			}); err != nil {
				t.Fatalf("ParkPuzzle(2015-%d-2) error = %v", day, err)
			}
		}

		failAttemptsRead := true
		env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
			if failAttemptsRead && key == vault.KeyAttempts(2015, 1, 2) {
				return nil, errors.New("simulated pstore attempts read failure")
			}
			return env.st.MemoryStore.Read(ctx, key)
		}

		if err := env.rec.ReconcileOnce(ctx); err == nil {
			t.Fatalf("expected ReconcileOnce error when loadAttemptsLocked fails during candidate scan")
		}
		if _, err := env.rec.PostNextProblem(ctx); err == nil {
			t.Fatalf("expected PostNextProblem error when loadAttemptsLocked fails during candidate scan")
		}
		if cur, _, _ := env.rec.Status(); cur.GetHasActive() {
			t.Fatalf("expected no active issue created when candidate scan errored, got %+v", cur)
		}
		stuck := env.vault.StuckEntries()
		if len(stuck) != 2 || stuck[0].GetPuzzle().GetDay() != 1 || stuck[1].GetPuzzle().GetDay() != 2 {
			t.Fatalf("expected stuck map untouched [day 1, day 2], got %+v", stuck)
		}

		// Clearing the pstore error allows deterministic selection of 2015-1-2 first.
		failAttemptsRead = false
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(after error cleared) error = %v", err)
		}
		st, _, _ := env.rec.Status()
		if !st.GetHasActive() || st.GetPuzzle().GetDay() != 1 || st.GetPuzzle().GetPart() != 2 || st.GetAttemptCycle() != 2 {
			t.Fatalf("expected 2015-1-2 cycle 2 selected first once recovered, got %+v", st)
		}
		stuck = env.vault.StuckEntries()
		if len(stuck) != 1 || stuck[0].GetPuzzle().GetDay() != 2 {
			t.Fatalf("expected only 2015-2-2 left in stuck map, got %+v", stuck)
		}
	})
}

func TestRecordAttemptsOnLiveCorrectSubmission(t *testing.T) {
	ctx := context.Background()

	t.Run("first_try_correct", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()
		_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "74", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce() error = %v", err)
		}

		key := puzzle.KeyString(2015, 1, 1)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetAttempts() != 1 {
			t.Fatalf("VerifiedSolution = %+v, want Attempts=1", sol)
		}
		snap := env.rec.DashboardSnapshot()
		if got := snap.Solutions[key].Attempts; got != 1 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 1", key, got)
		}
	})

	t.Run("wrong_answers_and_excluded_failures_then_correct", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.SolveTimeout = 25 * time.Millisecond
			c.MaxWrongAnswerRetries = 10
			c.MaxRuntimeRetries = 10
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		id := resp.GetActiveIssue().GetIssueId()

		step := func(ver string, setup func()) {
			t.Helper()
			_ = env.gh.RemoveLabel(ctx, id, DefaultSolverLabel)
			env.clock.Advance(2 * time.Minute)
			env.tracker.Register(ver, []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
			setup()
			if err := env.rec.ReconcileOnce(ctx); err != nil {
				t.Fatalf("ReconcileOnce(%s) error = %v", ver, err)
			}
		}

		// 1. TOO_LOW -> counted #1
		step("v1", func() {
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 2, BuildVersion: "v1"})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
		})
		// 2. Duplicate answer -> excluded
		step("v2", func() {
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 2, BuildVersion: "v2"})
		})
		// 3. Runtime error -> excluded
		step("v3", func() {
			env.solver.SetSolveError(errors.New("panic: boom"))
		})
		// 4. Timeout -> excluded
		step("v4", func() {
			env.solver.SetSolveError(nil)
			env.solver.SetBlockUntilCancel(true)
		})
		// 5. TOO_HIGH -> counted #2
		step("v5", func() {
			env.solver.SetBlockUntilCancel(false)
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "100", DurationMs: 3, BuildVersion: "v5"})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
		})
		// 6. WRONG -> counted #3
		step("v6", func() {
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "abc", DurationMs: 3, BuildVersion: "v6"})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		})
		// 7. CORRECT -> winning attempt (#4)
		step("v7", func() {
			env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "74", DurationMs: 4, BuildVersion: "v7"})
			env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		})

		att, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok {
			t.Fatalf("expected StoredPuzzleAttempts persisted")
		}
		seen := make(map[string]int)
		for _, rec := range att.GetAttempts() {
			seen[rec.GetFailureClass()]++
		}
		for _, class := range []string{
			FailureClassDuplicateAnswer,
			FailureClassRuntimeError,
			FailureClassTimeout,
			FailureClassWrongTooLow,
			FailureClassWrongTooHigh,
			FailureClassWrong,
		} {
			if seen[class] != 1 {
				t.Fatalf("failure class %q count = %d, want 1 (seen=%v)", class, seen[class], seen)
			}
		}

		key := puzzle.KeyString(2015, 1, 1)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetAttempts() != 4 {
			t.Fatalf("VerifiedSolution = %+v, want Attempts=4", sol)
		}
		snap := env.rec.DashboardSnapshot()
		if got := snap.Solutions[key].Attempts; got != 4 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 4", key, got)
		}
	})

	t.Run("multi_cycle_unstick_counts_across_all_cycles", func(t *testing.T) {
		env := newTestEnv(t, false)
		env.seedValidCookie(t)
		env.rec = env.newReconciler(false, func(c *Config) {
			c.MaxWrongAnswerRetries = 2
		})
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		p1ID := resp.GetActiveIssue().GetIssueId()

		// Cycle 1: 2 wrong answers park 2015-1-1 and advance active issue to 2015-2-1.
		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
		env.tracker.Register("v1", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 2, BuildVersion: "v1"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooLow, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle1 wrong1) error = %v", err)
		}

		_ = env.gh.RemoveLabel(ctx, p1ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v2", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "100", DurationMs: 2, BuildVersion: "v2"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeTooHigh, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle1 wrong2 park) error = %v", err)
		}

		// Unstick 2015-1-1 -> cycle advances to 2 and WrongAnswerRetries resets to 0.
		if _, err := env.rec.UnstickPuzzle(ctx, &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}); err != nil {
			t.Fatalf("UnstickPuzzle(2015-1-1) error = %v", err)
		}
		attAfterUnstick, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok || attAfterUnstick.GetCycle() != 2 || attAfterUnstick.GetWrongAnswerRetries() != 0 {
			t.Fatalf("unexpected unstuck StoredPuzzleAttempts = %+v", attAfterUnstick)
		}

		// Solve active 2015-2-1 so 2015-1-1 re-opens in Cycle 2.
		st, _, _ := env.rec.Status()
		day2ID := st.GetIssueId()
		env.aoc.SetInput(2015, 2, []byte("1x1x1\n"))
		_ = env.gh.RemoveLabel(ctx, day2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v3", []*pb.PuzzleKey{{Year: 2015, Day: 2, Part: 1}})
		env.solver.SetSolveResponse(2015, 2, 1, &pb.SolveResponse{Answer: "555", DurationMs: 2, BuildVersion: "v3"})
		env.aoc.SetSubmitResult(2015, 2, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(solve 2015-2-1) error = %v", err)
		}

		st, _, _ = env.rec.Status()
		p2ID := st.GetIssueId()
		if !st.GetHasActive() || st.GetPuzzle().GetDay() != 1 || st.GetAttemptCycle() != 2 {
			t.Fatalf("expected 2015-1-1 active in cycle 2, got %+v", st)
		}

		// Cycle 2: 1 wrong answer, 1 duplicate (excluded), then CORRECT.
		_ = env.gh.RemoveLabel(ctx, p2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v4", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "abc", DurationMs: 2, BuildVersion: "v4"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeWrong, WaitDuration: time.Minute})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle2 wrong) error = %v", err)
		}

		_ = env.gh.RemoveLabel(ctx, p2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v5", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "10", DurationMs: 2, BuildVersion: "v5"})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle2 duplicate) error = %v", err)
		}

		_ = env.gh.RemoveLabel(ctx, p2ID, DefaultSolverLabel)
		env.clock.Advance(2 * time.Minute)
		env.tracker.Register("v6", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})
		env.solver.SetSolveResponse(2015, 1, 1, &pb.SolveResponse{Answer: "74", DurationMs: 2, BuildVersion: "v6"})
		env.aoc.SetSubmitResult(2015, 1, 1, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})
		if err := env.rec.ReconcileOnce(ctx); err != nil {
			t.Fatalf("ReconcileOnce(cycle2 correct) error = %v", err)
		}

		// In live reconciler execution across multi-cycle unsticks,
		// len(RejectedAnswers) equals countWrongAnswerSubmissions(att) 1:1
		// because duplicate answers are intercepted prior to SubmitAnswer and
		// recorded as duplicate_answer, every AoC wrong-answer outcome inserts
		// a distinct key into RejectedAnswers, and prepareNextCycleAttemptsLocked
		// preserves both Attempts and RejectedAnswers across cycles. Counting
		// Attempts[] records remains canonical because it explicitly filters the
		// append-only submission log by failure class.
		att, ok := readAttemptsFromStore(t, env.st, 2015, 1, 1)
		if !ok {
			t.Fatalf("expected StoredPuzzleAttempts persisted")
		}
		counted := countWrongAnswerSubmissions(att)
		if counted != 3 {
			t.Fatalf("countWrongAnswerSubmissions() = %d, want 3 (wrong retries=%d)", counted, att.GetWrongAnswerRetries())
		}
		if len(att.GetRejectedAnswers()) != int(counted) {
			t.Fatalf("len(RejectedAnswers) = %d, want %d to match countWrongAnswerSubmissions", len(att.GetRejectedAnswers()), counted)
		}

		key := puzzle.KeyString(2015, 1, 1)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetAttempts() != 4 {
			t.Fatalf("VerifiedSolution = %+v, want Attempts=4 (2 cycle1 + 1 cycle2 + 1 winning)", sol)
		}
		snap := env.rec.DashboardSnapshot()
		if got := snap.Solutions[key].Attempts; got != 4 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 4", key, got)
		}
	})
}

func TestAutoClaimSolutionsKeepZeroAttempts(t *testing.T) {
	ctx := context.Background()

	seedCompleteYear := func(aocFake *aoc.FakeClient, year int32, skipFinalPart2 bool) {
		days := puzzle.DaysInYear(year)
		dayMap := make(map[int32]int32, days)
		for d := int32(1); d <= days; d++ {
			stars := int32(2)
			if skipFinalPart2 && d == days {
				stars = 1
			}
			dayMap[d] = stars
		}
		aocFake.SetStars(year, &aoc.StarCalendar{Year: year, Stars: dayMap})
	}

	t.Run("outcome_correct_auto_claim", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		env.aoc.SetSubmitResult(2015, 25, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeCorrect})

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}

		key := puzzle.KeyString(2015, 25, 2)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetBuildVersion() != AutoClaimBuildVersion || sol.GetAttempts() != 0 {
			t.Fatalf("VerifiedSolution = %+v, want BuildVersion=%q Attempts=0", sol, AutoClaimBuildVersion)
		}
		if got := env.rec.DashboardSnapshot().Solutions[key].Attempts; got != 0 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 0", key, got)
		}
	})

	t.Run("outcome_already_solved_auto_claim", func(t *testing.T) {
		env := newTestEnv(t, false)
		events := &aoc.EventSummary{YearStars: make(map[int32]int32)}
		for y := int32(2015); y <= 2024; y++ {
			seedCompleteYear(env.aoc, y, false)
			events.YearStars[y] = puzzle.MaxStarsInYear(y)
		}
		seedCompleteYear(env.aoc, 2025, true)
		events.YearStars[2025] = 23
		env.aoc.SetEvents(events)
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		env.aoc.SetSubmitResult(2025, 12, 2, &aoc.SubmitResult{Outcome: aoc.OutcomeAlreadySolved})
		seedCompleteYear(env.aoc, 2025, false)

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}

		key := puzzle.KeyString(2025, 12, 2)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetBuildVersion() != AutoClaimBuildVersion || sol.GetAttempts() != 0 {
			t.Fatalf("VerifiedSolution = %+v, want BuildVersion=%q Attempts=0", sol, AutoClaimBuildVersion)
		}
		if got := env.rec.DashboardSnapshot().Solutions[key].Attempts; got != 0 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 0", key, got)
		}
	})

	t.Run("parse_failed_resync_auto_claim", func(t *testing.T) {
		env := newTestEnv(t, false)
		seedCompleteYear(env.aoc, 2015, true)
		env.aoc.SetEvents(&aoc.EventSummary{YearStars: map[int32]int32{2015: 49}})
		env.seedValidCookie(t)
		if err := env.rec.Hydrate(ctx); err != nil {
			t.Fatalf("Hydrate() error = %v", err)
		}
		env.aoc.SetSubmitFunc(func(ctx context.Context, year, day, part int32, answer string) (*aoc.SubmitResult, error) {
			seedCompleteYear(env.aoc, 2015, false)
			return nil, fmt.Errorf("%w: unrecognized submit response", aoc.ErrParseFailed)
		})

		resp, err := env.rec.PostNextProblem(ctx)
		if err != nil {
			t.Fatalf("PostNextProblem() error = %v", err)
		}
		if resp.GetAction() != pb.PostNextProblemAction_POST_NEXT_PROBLEM_ACTION_AUTO_CLAIMED {
			t.Fatalf("Action = %v, want AUTO_CLAIMED", resp.GetAction())
		}

		key := puzzle.KeyString(2015, 25, 2)
		sol := readSolutionsFromStore(t, env.st).GetEntries()[key]
		if sol == nil || sol.GetBuildVersion() != AutoClaimBuildVersion || sol.GetAttempts() != 0 {
			t.Fatalf("VerifiedSolution = %+v, want BuildVersion=%q Attempts=0", sol, AutoClaimBuildVersion)
		}
		if got := env.rec.DashboardSnapshot().Solutions[key].Attempts; got != 0 {
			t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 0", key, got)
		}
	})
}

func TestDashboardSnapshotExposesSolutionAttemptsAfterHydrate(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t, false)

	regKey := puzzle.KeyString(2015, 1, 1)
	autoKey := puzzle.KeyString(2015, 25, 2)
	seeded := &pb.StoredSolutionsMap{
		Entries: map[string]*pb.VerifiedSolution{
			regKey: {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				Answer:       "74",
				SolvedAtUnix: 1700000001,
				BuildVersion: "v1.0.0",
				DurationMs:   5,
				DurationUs:   5123,
				Attempts:     3,
			},
			autoKey: {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 25, Part: 2},
				Answer:       "0",
				SolvedAtUnix: 1700000002,
				BuildVersion: AutoClaimBuildVersion,
				Attempts:     0,
			},
		},
	}
	raw, err := proto.Marshal(seeded)
	if err != nil {
		t.Fatalf("Marshal(StoredSolutionsMap) error = %v", err)
	}
	if err := env.st.Write(ctx, vault.KeySolutions, raw); err != nil {
		t.Fatalf("Write(KeySolutions) error = %v", err)
	}

	if err := env.rec.Hydrate(ctx); err != nil {
		t.Fatalf("Hydrate() error = %v", err)
	}

	var readCount int
	env.st.readFn = func(ctx context.Context, key string) ([]byte, error) {
		readCount++
		return env.st.MemoryStore.Read(ctx, key)
	}

	snap := env.rec.DashboardSnapshot()
	if readCount != 0 {
		t.Fatalf("DashboardSnapshot() performed %d store reads, want 0", readCount)
	}
	if got := snap.Solutions[regKey].Attempts; got != 3 {
		t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 3", regKey, got)
	}
	if got := snap.Solutions[autoKey].Attempts; got != 0 {
		t.Fatalf("DashboardSnapshot().Solutions[%q].Attempts = %d, want 0", autoKey, got)
	}
}

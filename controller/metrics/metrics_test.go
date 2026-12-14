package metrics

import (
	"fmt"
	"maps"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"

	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func newTestClock(initial time.Time) *testClock {
	return &testClock{now: initial}
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func findMetricFamily(t *testing.T, families []*dto.MetricFamily, name string) *dto.MetricFamily {
	t.Helper()
	for _, mf := range families {
		if mf.GetName() == name {
			return mf
		}
	}
	return nil
}

func TestCollector_ColdStartUnregistered(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	collector := NewCollector(tracker, "v1.0.0")

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register(collector) error = %v", err)
	}

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}

	if mf := findMetricFamily(t, families, "aoc_agentic_solver_info"); mf != nil {
		t.Fatalf("expected aoc_agentic_solver_info to be omitted when unregistered, got %v", mf.GetMetric())
	}

	assertSingleGauge(t, families, "aoc_agentic_solver_registered", 0)
	assertSingleGauge(t, families, "aoc_agentic_solver_healthy", 0)
	assertSingleGauge(t, families, "aoc_agentic_solver_capabilities_total", 0)
	assertSingleGauge(t, families, "aoc_agentic_solver_last_heartbeat_timestamp_seconds", 0)
	assertSingleGauge(t, families, "aoc_agentic_solver_heartbeat_age_seconds", 0)
	assertLabeledGauge(t, families, "aoc_agentic_controller_info", "build_version", "v1.0.0", 1)

	// Blank controller version falls back to version.Get().
	fallbackReg := prometheus.NewRegistry()
	if err := fallbackReg.Register(NewCollector(tracker, "   ")); err != nil {
		t.Fatalf("Register(fallback collector) error = %v", err)
	}
	fallbackFamilies, err := fallbackReg.Gather()
	if err != nil {
		t.Fatalf("fallback Gather() error = %v", err)
	}
	assertLabeledGauge(t, fallbackFamilies, "aoc_agentic_controller_info", "build_version", version.Get(), 1)
}

func TestCollector_RegisteredAndDynamicStalenessOnScrape(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newTestClock(t0)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	collector := NewCollector(tracker, "v1.2.3")

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register(collector) error = %v", err)
	}

	tracker.Register("v0.1.0", []*pb.PuzzleKey{
		{Year: 0, Day: 0, Part: 1},
		{Year: 2025, Day: 1, Part: 1},
	})

	// Advance 15s (healthy).
	clk.Set(t0.Add(15 * time.Second))
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}

	assertSingleGauge(t, families, "aoc_agentic_solver_registered", 1)
	assertSingleGauge(t, families, "aoc_agentic_solver_healthy", 1)
	assertSingleGauge(t, families, "aoc_agentic_solver_capabilities_total", 2)
	assertSingleGauge(t, families, "aoc_agentic_solver_last_heartbeat_timestamp_seconds", float64(t0.Unix()))
	assertSingleGauge(t, families, "aoc_agentic_solver_heartbeat_age_seconds", 15)
	assertLabeledGauge(t, families, "aoc_agentic_solver_info", "build_version", "v0.1.0", 1)
	assertLabeledGauge(t, families, "aoc_agentic_controller_info", "build_version", "v1.2.3", 1)

	// Advance clock past 90s threshold with zero incoming Register/Status calls.
	clk.Set(t0.Add(91 * time.Second))
	staleFamilies, err := reg.Gather()
	if err != nil {
		t.Fatalf("stale Gather() error = %v", err)
	}

	assertSingleGauge(t, staleFamilies, "aoc_agentic_solver_registered", 1)
	assertSingleGauge(t, staleFamilies, "aoc_agentic_solver_healthy", 0)
	assertSingleGauge(t, staleFamilies, "aoc_agentic_solver_heartbeat_age_seconds", 91)
	assertSingleGauge(t, staleFamilies, "aoc_agentic_solver_last_heartbeat_timestamp_seconds", float64(t0.Unix()))
}

func TestCollector_UpgradeLeavesNoStaleBuildVersionSeries(t *testing.T) {
	t0 := time.Unix(1700000000, 0).UTC()
	clk := newTestClock(t0)
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	collector := NewCollector(tracker, "v1.0.0")

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register(collector) error = %v", err)
	}

	tracker.Register("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	families1, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() v0.1.0 error = %v", err)
	}
	assertLabeledGauge(t, families1, "aoc_agentic_solver_info", "build_version", "v0.1.0", 1)

	// Upgrade to v0.2.0.
	clk.Advance(10 * time.Second)
	tracker.Register("v0.2.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
	families2, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() v0.2.0 error = %v", err)
	}

	mf := findMetricFamily(t, families2, "aoc_agentic_solver_info")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_solver_info metric family after upgrade")
	}
	if len(mf.GetMetric()) != 1 {
		t.Fatalf("expected exactly 1 series for aoc_agentic_solver_info after upgrade, got %d (%v)",
			len(mf.GetMetric()), mf.GetMetric())
	}
	assertLabeledGauge(t, families2, "aoc_agentic_solver_info", "build_version", "v0.2.0", 1)

	// Also verify via GatherAndCompare on aoc_agentic_solver_info that v0.1.0 is absent.
	expectedInfo := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_solver_info{build_version="v0.2.0"} 1
`, "aoc_agentic_solver_info", mf.GetHelp(), "aoc_agentic_solver_info")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedInfo), "aoc_agentic_solver_info"); err != nil {
		t.Fatalf("GatherAndCompare(aoc_agentic_solver_info) error = %v", err)
	}
}

func TestCollector_ConcurrentScrapesAndRegistrations(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	collector := NewCollector(tracker, "v1.0.0")

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register(collector) error = %v", err)
	}

	const goroutines = 12
	const iterations = 60

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				switch (id + i) % 3 {
				case 0:
					ver := fmt.Sprintf("v0.%d.%d", id%3, i%5)
					tracker.Register(ver, []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
					clk.Advance(time.Millisecond)
				case 1:
					_ = tracker.Status()
				case 2:
					families, err := reg.Gather()
					if err != nil {
						t.Errorf("concurrent Gather() error = %v", err)
					}
					if mf := findMetricFamily(t, families, "aoc_agentic_solver_info"); mf != nil && len(mf.GetMetric()) > 1 {
						t.Errorf("expected at most 1 aoc_agentic_solver_info series, got %d", len(mf.GetMetric()))
					}
				}
			}
		}(g)
	}
	wg.Wait()
}

func assertSingleGauge(t *testing.T, families []*dto.MetricFamily, name string, want float64) {
	t.Helper()
	mf := findMetricFamily(t, families, name)
	if mf == nil {
		t.Fatalf("metric family %q not found", name)
	}
	if len(mf.GetMetric()) != 1 {
		t.Fatalf("metric family %q has %d series, want 1", name, len(mf.GetMetric()))
	}
	got := mf.GetMetric()[0].GetGauge().GetValue()
	if got != want {
		t.Fatalf("metric %q = %v, want %v", name, got, want)
	}
}

func assertLabeledGauge(t *testing.T, families []*dto.MetricFamily, name, labelKey, labelVal string, want float64) {
	t.Helper()
	mf := findMetricFamily(t, families, name)
	if mf == nil {
		t.Fatalf("metric family %q not found", name)
	}
	if len(mf.GetMetric()) != 1 {
		t.Fatalf("metric family %q has %d series, want 1", name, len(mf.GetMetric()))
	}
	m := mf.GetMetric()[0]
	var found bool
	for _, lp := range m.GetLabel() {
		if lp.GetName() == labelKey && lp.GetValue() == labelVal {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("metric %q labels = %v, want %s=%q", name, m.GetLabel(), labelKey, labelVal)
	}
	got := m.GetGauge().GetValue()
	if got != want {
		t.Fatalf("metric %q{%s=%q} = %v, want %v", name, labelKey, labelVal, got, want)
	}
}

type fakeAoCMetricsProvider struct {
	mu   sync.RWMutex
	snap AoCMetricsSnapshot
}

func (f *fakeAoCMetricsProvider) Set(snap AoCMetricsSnapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snap = AoCMetricsSnapshot{
		SessionValid:  snap.SessionValid,
		YearStars:     maps.Clone(snap.YearStars),
		StuckByReason: maps.Clone(snap.StuckByReason),
	}
}

func (f *fakeAoCMetricsProvider) AoCMetricsSnapshot() AoCMetricsSnapshot {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return AoCMetricsSnapshot{
		SessionValid:  f.snap.SessionValid,
		YearStars:     maps.Clone(f.snap.YearStars),
		StuckByReason: maps.Clone(f.snap.StuckByReason),
	}
}

func TestCollector_AoCMetrics_NilProvider(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)

	for _, tc := range []struct {
		name     string
		register bool
		coll     *Collector
	}{
		{
			name:     "default_unregistered",
			register: false,
			coll:     NewCollector(tracker, "v1.0.0"),
		},
		{
			name:     "explicit_nil_provider_registered",
			register: true,
			coll:     NewCollector(tracker, "v1.0.0", WithAoCMetricsProvider(nil)),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.register {
				tracker.Register("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})
			}
			reg := prometheus.NewRegistry()
			if err := reg.Register(tc.coll); err != nil {
				t.Fatalf("Register() error = %v", err)
			}
			families, err := reg.Gather()
			if err != nil {
				t.Fatalf("Gather() error = %v", err)
			}
			assertSingleGauge(t, families, "aoc_agentic_session_valid", 0)
			if mf := findMetricFamily(t, families, "aoc_agentic_stars_total"); mf != nil {
				t.Fatalf("expected no aoc_agentic_stars_total series when nil provider, got %v", mf.GetMetric())
			}
			if mf := findMetricFamily(t, families, "aoc_agentic_puzzles_stuck_total"); mf != nil {
				t.Fatalf("expected no aoc_agentic_puzzles_stuck_total series when nil provider, got %v", mf.GetMetric())
			}
		})
	}
}

func TestCollector_AoCMetrics_DynamicStarsAndDeterministicOrder(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	// Register solver to verify AoC metrics are still emitted alongside solver metrics.
	tracker.Register("v0.1.0", []*pb.PuzzleKey{{Year: 0, Day: 0, Part: 1}})

	provider := &fakeAoCMetricsProvider{}
	provider.Set(AoCMetricsSnapshot{
		SessionValid: true,
		YearStars: map[int32]int32{
			2025: 12,
			2015: 42,
			2020: 0,
		},
	})

	collector := NewCollector(tracker, "v1.0.0", WithAoCMetricsProvider(provider))
	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	assertSingleGauge(t, families, "aoc_agentic_session_valid", 1)

	mf := findMetricFamily(t, families, "aoc_agentic_stars_total")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_stars_total metric family")
	}
	if len(mf.GetMetric()) != 3 {
		t.Fatalf("expected 3 aoc_agentic_stars_total series, got %d", len(mf.GetMetric()))
	}
	wantOrder := []struct {
		year  string
		stars float64
	}{
		{year: "2015", stars: 42},
		{year: "2020", stars: 0},
		{year: "2025", stars: 12},
	}
	for i, w := range wantOrder {
		m := mf.GetMetric()[i]
		if len(m.GetLabel()) != 1 || m.GetLabel()[0].GetName() != "year" || m.GetLabel()[0].GetValue() != w.year {
			t.Fatalf("series[%d] labels = %v, want year=%q", i, m.GetLabel(), w.year)
		}
		if got := m.GetGauge().GetValue(); got != w.stars {
			t.Fatalf("series[%d] value = %v, want %v", i, got, w.stars)
		}
	}

	// Transition to expired session and changed/removed years; stale year="2020" must disappear.
	provider.Set(AoCMetricsSnapshot{
		SessionValid: false,
		YearStars: map[int32]int32{
			2015: 44,
		},
	})

	expected := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_session_valid 0
# HELP %s %s
# TYPE %s gauge
aoc_agentic_stars_total{year="2015"} 44
`, "aoc_agentic_session_valid", findMetricFamily(t, families, "aoc_agentic_session_valid").GetHelp(), "aoc_agentic_session_valid",
		"aoc_agentic_stars_total", mf.GetHelp(), "aoc_agentic_stars_total")

	if err := testutil.GatherAndCompare(reg, strings.NewReader(expected), "aoc_agentic_session_valid", "aoc_agentic_stars_total"); err != nil {
		t.Fatalf("GatherAndCompare() after transition error = %v", err)
	}
}

func TestCollector_PuzzlesStuck_DeterministicOrderAndNoStaleSeries(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	provider := &fakeAoCMetricsProvider{}
	provider.Set(AoCMetricsSnapshot{
		SessionValid: true,
		StuckByReason: map[string]int32{
			"timeout":          2,
			"runtime_error":    1,
			"wrong_answer":     3,
			"duplicate_answer": 1,
			"ignored_zero":     0,
			"ignored_neg":      -2,
			"":                 1,
			"   ":              2,
		},
	})

	collector := NewCollector(tracker, "v1.0.0", WithAoCMetricsProvider(provider))
	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	mf := findMetricFamily(t, families, "aoc_agentic_puzzles_stuck_total")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_puzzles_stuck_total metric family")
	}

	wantOrder := []struct {
		reason string
		count  float64
	}{
		{reason: "duplicate_answer", count: 1},
		{reason: "runtime_error", count: 1},
		{reason: "timeout", count: 2},
		{reason: "unknown", count: 3},
		{reason: "wrong_answer", count: 3},
	}
	if len(mf.GetMetric()) != len(wantOrder) {
		t.Fatalf("expected %d aoc_agentic_puzzles_stuck_total series, got %d (%v)", len(wantOrder), len(mf.GetMetric()), mf.GetMetric())
	}
	for i, w := range wantOrder {
		m := mf.GetMetric()[i]
		if len(m.GetLabel()) != 1 || m.GetLabel()[0].GetName() != "reason" || m.GetLabel()[0].GetValue() != w.reason {
			t.Fatalf("series[%d] labels = %v, want reason=%q", i, m.GetLabel(), w.reason)
		}
		if got := m.GetGauge().GetValue(); got != w.count {
			t.Fatalf("series[%d] reason=%q value = %v, want %v", i, w.reason, got, w.count)
		}
	}

	// Colliding blank key and explicit "unknown" key must aggregate cleanly without duplicate-series errors.
	provider.Set(AoCMetricsSnapshot{
		SessionValid: true,
		StuckByReason: map[string]int32{
			"":        1,
			"unknown": 2,
		},
	})
	expectedUnknown := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_puzzles_stuck_total{reason="unknown"} 3
`, "aoc_agentic_puzzles_stuck_total", mf.GetHelp(), "aoc_agentic_puzzles_stuck_total")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedUnknown), "aoc_agentic_puzzles_stuck_total"); err != nil {
		t.Fatalf("GatherAndCompare(colliding unknown) error = %v", err)
	}

	// Simulate UnstickPuzzle removing "timeout" and "unknown": no stale series remain.
	provider.Set(AoCMetricsSnapshot{
		SessionValid: true,
		StuckByReason: map[string]int32{
			"duplicate_answer": 1,
			"runtime_error":    1,
			"wrong_answer":     3,
		},
	})
	expectedUnstuck := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_puzzles_stuck_total{reason="duplicate_answer"} 1
aoc_agentic_puzzles_stuck_total{reason="runtime_error"} 1
aoc_agentic_puzzles_stuck_total{reason="wrong_answer"} 3
`, "aoc_agentic_puzzles_stuck_total", mf.GetHelp(), "aoc_agentic_puzzles_stuck_total")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedUnstuck), "aoc_agentic_puzzles_stuck_total"); err != nil {
		t.Fatalf("GatherAndCompare(after unstick) error = %v", err)
	}

	// Zero stuck puzzles (empty map and non-positive-only map) emits no series.
	for _, zeroSnap := range []map[string]int32{
		{},
		{"timeout": 0, "wrong_answer": -1},
	} {
		provider.Set(AoCMetricsSnapshot{
			SessionValid:  true,
			StuckByReason: zeroSnap,
		})
		zeroFamilies, err := reg.Gather()
		if err != nil {
			t.Fatalf("Gather(zero stuck %v) error = %v", zeroSnap, err)
		}
		if gotMF := findMetricFamily(t, zeroFamilies, "aoc_agentic_puzzles_stuck_total"); gotMF != nil {
			t.Fatalf("expected no aoc_agentic_puzzles_stuck_total series for %v, got %v", zeroSnap, gotMF.GetMetric())
		}
	}
}

func TestCollector_AoCMetrics_ConcurrentScrapes(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	provider := &fakeAoCMetricsProvider{}
	collector := NewCollector(tracker, "v1.0.0", WithAoCMetricsProvider(provider))

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	const goroutines = 8
	const iterations = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				if (id+i)%2 == 0 {
					provider.Set(AoCMetricsSnapshot{
						SessionValid: i%2 == 0,
						YearStars: map[int32]int32{
							2015: int32(i),
							2024: int32(id),
						},
						StuckByReason: map[string]int32{
							"timeout":      int32(i % 3),
							"wrong_answer": int32((id + i) % 4),
						},
					})
				} else {
					if _, err := reg.Gather(); err != nil {
						t.Errorf("concurrent Gather() error = %v", err)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}

type fakeReconcilerMetricsProvider struct {
	mu   sync.RWMutex
	snap ReconcilerMetricsSnapshot
}

func (f *fakeReconcilerMetricsProvider) Set(snap ReconcilerMetricsSnapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snap = ReconcilerMetricsSnapshot{
		HasActiveIssue:        snap.HasActiveIssue,
		ActiveIssueAgeSeconds: snap.ActiveIssueAgeSeconds,
		ActiveIssueStalled:    snap.ActiveIssueStalled,
		OrphanedByReason:      maps.Clone(snap.OrphanedByReason),
	}
}

func (f *fakeReconcilerMetricsProvider) ReconcilerMetricsSnapshot() ReconcilerMetricsSnapshot {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return ReconcilerMetricsSnapshot{
		HasActiveIssue:        f.snap.HasActiveIssue,
		ActiveIssueAgeSeconds: f.snap.ActiveIssueAgeSeconds,
		ActiveIssueStalled:    f.snap.ActiveIssueStalled,
		OrphanedByReason:      maps.Clone(f.snap.OrphanedByReason),
	}
}

func TestCollector_ActiveIssueAge_NilProviderAndInactive(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)

	for _, tc := range []struct {
		name string
		coll *Collector
	}{
		{
			name: "default_no_provider",
			coll: NewCollector(tracker, "v1.0.0"),
		},
		{
			name: "explicit_nil_provider",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(nil)),
		},
		{
			name: "inactive_ignores_positive_age",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:        false,
						ActiveIssueAgeSeconds: 120,
					}
				}),
			)),
		},
		{
			name: "active_negative_age_clamped",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:        true,
						ActiveIssueAgeSeconds: -5,
					}
				}),
			)),
		},
		{
			name: "active_nan_age_clamped",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:        true,
						ActiveIssueAgeSeconds: math.NaN(),
					}
				}),
			)),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			if err := reg.Register(tc.coll); err != nil {
				t.Fatalf("Register() error = %v", err)
			}
			families, err := reg.Gather()
			if err != nil {
				t.Fatalf("Gather() error = %v", err)
			}
			assertSingleGauge(t, families, "aoc_agentic_active_issue_age_seconds", 0)
		})
	}
}

func TestCollector_ActiveIssueAge_ActiveAndTransitions(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	provider := &fakeReconcilerMetricsProvider{}
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:        true,
		ActiveIssueAgeSeconds: 42.5,
	})

	collector := NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(provider))
	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	assertSingleGauge(t, families, "aoc_agentic_active_issue_age_seconds", 42.5)

	mf := findMetricFamily(t, families, "aoc_agentic_active_issue_age_seconds")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_active_issue_age_seconds metric family")
	}

	// Transition to larger age.
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:        true,
		ActiveIssueAgeSeconds: 180,
	})
	expectedActive := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_active_issue_age_seconds 180
`, "aoc_agentic_active_issue_age_seconds", mf.GetHelp(), "aoc_agentic_active_issue_age_seconds")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedActive), "aoc_agentic_active_issue_age_seconds"); err != nil {
		t.Fatalf("GatherAndCompare(active) error = %v", err)
	}

	// Transition back to inactive.
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:        false,
		ActiveIssueAgeSeconds: 0,
	})
	expectedInactive := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_active_issue_age_seconds 0
`, "aoc_agentic_active_issue_age_seconds", mf.GetHelp(), "aoc_agentic_active_issue_age_seconds")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedInactive), "aoc_agentic_active_issue_age_seconds"); err != nil {
		t.Fatalf("GatherAndCompare(inactive) error = %v", err)
	}

	// Also verify ReconcilerMetricsProviderFunc directly.
	fnReg := prometheus.NewRegistry()
	fnColl := NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
		ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
			return ReconcilerMetricsSnapshot{
				HasActiveIssue:        true,
				ActiveIssueAgeSeconds: 7.25,
			}
		}),
	))
	if err := fnReg.Register(fnColl); err != nil {
		t.Fatalf("Register(fnColl) error = %v", err)
	}
	fnFamilies, err := fnReg.Gather()
	if err != nil {
		t.Fatalf("Gather(fnColl) error = %v", err)
	}
	assertSingleGauge(t, fnFamilies, "aoc_agentic_active_issue_age_seconds", 7.25)
}

func TestCollector_ActiveIssueStalled(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)

	for _, tc := range []struct {
		name string
		coll *Collector
		want float64
	}{
		{
			name: "default_no_provider",
			coll: NewCollector(tracker, "v1.0.0"),
			want: 0,
		},
		{
			name: "explicit_nil_provider",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(nil)),
			want: 0,
		},
		{
			name: "inactive_ignores_stalled_true",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:     false,
						ActiveIssueStalled: true,
					}
				}),
			)),
			want: 0,
		},
		{
			name: "active_not_stalled",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:     true,
						ActiveIssueStalled: false,
					}
				}),
			)),
			want: 0,
		},
		{
			name: "active_and_stalled",
			coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(
				ReconcilerMetricsProviderFunc(func() ReconcilerMetricsSnapshot {
					return ReconcilerMetricsSnapshot{
						HasActiveIssue:     true,
						ActiveIssueStalled: true,
					}
				}),
			)),
			want: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			if err := reg.Register(tc.coll); err != nil {
				t.Fatalf("Register() error = %v", err)
			}
			families, err := reg.Gather()
			if err != nil {
				t.Fatalf("Gather() error = %v", err)
			}
			assertSingleGauge(t, families, "aoc_agentic_active_issue_stalled", tc.want)
		})
	}

	provider := &fakeReconcilerMetricsProvider{}
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:     true,
		ActiveIssueStalled: false,
	})
	dynReg := prometheus.NewRegistry()
	if err := dynReg.Register(NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(provider))); err != nil {
		t.Fatalf("Register(dyn) error = %v", err)
	}
	families, err := dynReg.Gather()
	if err != nil {
		t.Fatalf("Gather(dyn) error = %v", err)
	}
	mf := findMetricFamily(t, families, "aoc_agentic_active_issue_stalled")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_active_issue_stalled metric family")
	}

	compareStalled := func(want int) {
		t.Helper()
		expected := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_active_issue_stalled %d
`, "aoc_agentic_active_issue_stalled", mf.GetHelp(), "aoc_agentic_active_issue_stalled", want)
		if err := testutil.GatherAndCompare(dynReg, strings.NewReader(expected), "aoc_agentic_active_issue_stalled"); err != nil {
			t.Fatalf("GatherAndCompare(stalled=%d) error = %v", want, err)
		}
	}

	compareStalled(0)
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:     true,
		ActiveIssueStalled: true,
	})
	compareStalled(1)
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue:     false,
		ActiveIssueStalled: true,
	})
	compareStalled(0)
}

func TestCollector_OrphanedIssues_DeterministicOrderAndNoStaleSeries(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)

	// Nil / unset provider emits no aoc_agentic_orphaned_issues_total series.
	for _, tc := range []struct {
		name string
		coll *Collector
	}{
		{name: "no_provider", coll: NewCollector(tracker, "v1.0.0")},
		{name: "nil_provider", coll: NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(nil))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			if err := reg.Register(tc.coll); err != nil {
				t.Fatalf("Register() error = %v", err)
			}
			families, err := reg.Gather()
			if err != nil {
				t.Fatalf("Gather() error = %v", err)
			}
			if mf := findMetricFamily(t, families, "aoc_agentic_orphaned_issues_total"); mf != nil {
				t.Fatalf("expected no aoc_agentic_orphaned_issues_total series, got %v", mf.GetMetric())
			}
		})
	}

	provider := &fakeReconcilerMetricsProvider{}
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue: false,
		OrphanedByReason: map[string]int32{
			"untracked":      2,
			"duplicate":      1,
			"held":           3,
			" solved_orphan ": 1,
			"solved_orphan":  2,
			"ignored_zero":   0,
			"ignored_neg":    -4,
			"":               1,
			"   ":            2,
			"unknown":        1,
		},
	})

	collector := NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(provider))
	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}
	mf := findMetricFamily(t, families, "aoc_agentic_orphaned_issues_total")
	if mf == nil {
		t.Fatalf("expected aoc_agentic_orphaned_issues_total metric family")
	}

	wantOrder := []struct {
		reason string
		count  float64
	}{
		{reason: "duplicate", count: 1},
		{reason: "held", count: 3},
		{reason: "solved_orphan", count: 3},
		{reason: "unknown", count: 4},
		{reason: "untracked", count: 2},
	}
	if len(mf.GetMetric()) != len(wantOrder) {
		t.Fatalf("expected %d aoc_agentic_orphaned_issues_total series, got %d (%v)", len(wantOrder), len(mf.GetMetric()), mf.GetMetric())
	}
	for i, w := range wantOrder {
		m := mf.GetMetric()[i]
		if len(m.GetLabel()) != 1 || m.GetLabel()[0].GetName() != "reason" || m.GetLabel()[0].GetValue() != w.reason {
			t.Fatalf("series[%d] labels = %v, want reason=%q", i, m.GetLabel(), w.reason)
		}
		if got := m.GetGauge().GetValue(); got != w.count {
			t.Fatalf("series[%d] reason=%q value = %v, want %v", i, w.reason, got, w.count)
		}
	}

	// Clearing some reasons removes stale series cleanly.
	provider.Set(ReconcilerMetricsSnapshot{
		HasActiveIssue: true,
		OrphanedByReason: map[string]int32{
			"held":      1,
			"untracked": 2,
		},
	})
	expectedReduced := fmt.Sprintf(`
# HELP %s %s
# TYPE %s gauge
aoc_agentic_orphaned_issues_total{reason="held"} 1
aoc_agentic_orphaned_issues_total{reason="untracked"} 2
`, "aoc_agentic_orphaned_issues_total", mf.GetHelp(), "aoc_agentic_orphaned_issues_total")
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expectedReduced), "aoc_agentic_orphaned_issues_total"); err != nil {
		t.Fatalf("GatherAndCompare(reduced) error = %v", err)
	}

	// Empty and non-positive-only maps emit no series.
	for _, zeroSnap := range []map[string]int32{
		{},
		{"duplicate": 0, "held": -1},
	} {
		provider.Set(ReconcilerMetricsSnapshot{
			HasActiveIssue:   false,
			OrphanedByReason: zeroSnap,
		})
		zeroFamilies, err := reg.Gather()
		if err != nil {
			t.Fatalf("Gather(zero orphan %v) error = %v", zeroSnap, err)
		}
		if gotMF := findMetricFamily(t, zeroFamilies, "aoc_agentic_orphaned_issues_total"); gotMF != nil {
			t.Fatalf("expected no aoc_agentic_orphaned_issues_total series for %v, got %v", zeroSnap, gotMF.GetMetric())
		}
	}
}

func TestRecorder_SubmissionsAndSolveDuration(t *testing.T) {
	if SolveResultOK != "ok" {
		t.Fatalf("SolveResultOK = %q, want %q", SolveResultOK, "ok")
	}
	if SolveResultError != "error" {
		t.Fatalf("SolveResultError = %q, want %q", SolveResultError, "error")
	}
	if SolveResultTimeout != "timeout" {
		t.Fatalf("SolveResultTimeout = %q, want %q", SolveResultTimeout, "timeout")
	}
	if SolveResultEmptyAnswer != "empty_answer" {
		t.Fatalf("SolveResultEmptyAnswer = %q, want %q", SolveResultEmptyAnswer, "empty_answer")
	}

	rec := NewRecorder()
	reg := prometheus.NewRegistry()
	if err := reg.Register(rec); err != nil {
		t.Fatalf("Register(rec) error = %v", err)
	}

	rec.RecordSubmission("correct")
	rec.RecordSubmission("correct")
	rec.RecordSubmission("wrong")
	rec.RecordSubmission("   ")

	rec.ObserveSolveDuration(SolveResultOK, 12*time.Millisecond)
	rec.ObserveSolveDuration(SolveResultOK, 1500*time.Millisecond)
	rec.ObserveSolveDuration(SolveResultTimeout, 60*time.Second)
	rec.ObserveSolveDuration(SolveResultEmptyAnswer, 500*time.Microsecond)
	rec.ObserveSolveDuration(SolveResultError, -5*time.Millisecond)
	rec.ObserveSolveDuration(" ", 10*time.Millisecond)

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() error = %v", err)
	}

	subMF := findMetricFamily(t, families, "aoc_agentic_submissions_total")
	if subMF == nil {
		t.Fatalf("metric family aoc_agentic_submissions_total not found")
	}
	wantSubmissions := map[string]float64{
		"correct": 2,
		"wrong":   1,
		"unknown": 1,
	}
	if len(subMF.GetMetric()) != len(wantSubmissions) {
		t.Fatalf("submissions series count = %d, want %d", len(subMF.GetMetric()), len(wantSubmissions))
	}
	for _, m := range subMF.GetMetric() {
		var outcome string
		for _, lp := range m.GetLabel() {
			if lp.GetName() == "outcome" {
				outcome = lp.GetValue()
			}
		}
		want, ok := wantSubmissions[outcome]
		if !ok {
			t.Fatalf("unexpected submission outcome label %q", outcome)
		}
		if got := m.GetCounter().GetValue(); got != want {
			t.Fatalf("aoc_agentic_submissions_total{outcome=%q} = %v, want %v", outcome, got, want)
		}
	}

	durMF := findMetricFamily(t, families, "aoc_agentic_solve_duration_ms")
	if durMF == nil {
		t.Fatalf("metric family aoc_agentic_solve_duration_ms not found")
	}
	wantBuckets := []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000, 60000, 120000}

	byResult := make(map[string]*dto.Histogram)
	for _, m := range durMF.GetMetric() {
		var res string
		for _, lp := range m.GetLabel() {
			if lp.GetName() == "result" {
				res = lp.GetValue()
			}
		}
		byResult[res] = m.GetHistogram()
	}

	for _, res := range []string{SolveResultOK, SolveResultTimeout, SolveResultEmptyAnswer, SolveResultError, "unknown"} {
		h, ok := byResult[res]
		if !ok {
			t.Fatalf("missing histogram series for result=%q", res)
		}
		if len(h.GetBucket()) != len(wantBuckets) {
			t.Fatalf("result=%q bucket count = %d, want %d", res, len(h.GetBucket()), len(wantBuckets))
		}
		for i, b := range h.GetBucket() {
			if b.GetUpperBound() != wantBuckets[i] {
				t.Fatalf("result=%q bucket[%d] upper bound = %v, want %v", res, i, b.GetUpperBound(), wantBuckets[i])
			}
		}
	}

	okHist := byResult[SolveResultOK]
	if okHist.GetSampleCount() != 2 {
		t.Fatalf("ok sample count = %d, want 2", okHist.GetSampleCount())
	}
	if math.Abs(okHist.GetSampleSum()-1512) > 1e-6 {
		t.Fatalf("ok sample sum = %v, want 1512", okHist.GetSampleSum())
	}
	bucketCount := func(h *dto.Histogram, le float64) uint64 {
		for _, b := range h.GetBucket() {
			if b.GetUpperBound() == le {
				return b.GetCumulativeCount()
			}
		}
		t.Fatalf("bucket le=%v not found", le)
		return 0
	}
	if got := bucketCount(okHist, 10); got != 0 {
		t.Fatalf("ok bucket le=10 count = %d, want 0", got)
	}
	if got := bucketCount(okHist, 25); got != 1 {
		t.Fatalf("ok bucket le=25 count = %d, want 1", got)
	}
	if got := bucketCount(okHist, 1000); got != 1 {
		t.Fatalf("ok bucket le=1000 count = %d, want 1", got)
	}
	if got := bucketCount(okHist, 2500); got != 2 {
		t.Fatalf("ok bucket le=2500 count = %d, want 2", got)
	}

	emptyHist := byResult[SolveResultEmptyAnswer]
	if emptyHist.GetSampleCount() != 1 {
		t.Fatalf("empty_answer sample count = %d, want 1", emptyHist.GetSampleCount())
	}
	if got := bucketCount(emptyHist, 1); got != 1 {
		t.Fatalf("empty_answer bucket le=1 count = %d, want 1", got)
	}

	errHist := byResult[SolveResultError]
	if errHist.GetSampleCount() != 1 || errHist.GetSampleSum() != 0 {
		t.Fatalf("error histogram count=%d sum=%v, want count=1 sum=0", errHist.GetSampleCount(), errHist.GetSampleSum())
	}
}

func TestRecorder_NilAndZeroValueSafe(t *testing.T) {
	var nilRec *Recorder
	nilRec.RecordSubmission("correct")
	nilRec.ObserveSolveDuration(SolveResultOK, 10*time.Millisecond)

	descCh := make(chan *prometheus.Desc, 8)
	nilRec.Describe(descCh)
	close(descCh)
	if len(descCh) != 0 {
		t.Fatalf("nil Recorder.Describe emitted %d descs, want 0", len(descCh))
	}

	metricCh := make(chan prometheus.Metric, 8)
	nilRec.Collect(metricCh)
	close(metricCh)
	if len(metricCh) != 0 {
		t.Fatalf("nil Recorder.Collect emitted %d metrics, want 0", len(metricCh))
	}

	zeroRec := &Recorder{}
	zeroRec.RecordSubmission("wrong")
	zeroRec.ObserveSolveDuration(SolveResultError, 5*time.Millisecond)

	zeroDescCh := make(chan *prometheus.Desc, 8)
	zeroRec.Describe(zeroDescCh)
	close(zeroDescCh)
	if len(zeroDescCh) != 0 {
		t.Fatalf("zero Recorder.Describe emitted %d descs, want 0", len(zeroDescCh))
	}

	zeroMetricCh := make(chan prometheus.Metric, 8)
	zeroRec.Collect(zeroMetricCh)
	close(zeroMetricCh)
	if len(zeroMetricCh) != 0 {
		t.Fatalf("zero Recorder.Collect emitted %d metrics, want 0", len(zeroMetricCh))
	}
}

func TestCollectorAndRecorder_ConcurrentUse(t *testing.T) {
	clk := newTestClock(time.Unix(1700000000, 0).UTC())
	tracker := state.NewTracker(state.DefaultStalenessThreshold, clk.Now)
	recProvider := &fakeReconcilerMetricsProvider{}
	collector := NewCollector(tracker, "v1.0.0", WithReconcilerMetricsProvider(recProvider))
	recorder := NewRecorder()

	reg := prometheus.NewRegistry()
	if err := reg.Register(collector); err != nil {
		t.Fatalf("Register(collector) error = %v", err)
	}
	if err := reg.Register(recorder); err != nil {
		t.Fatalf("Register(recorder) error = %v", err)
	}

	const goroutines = 8
	const iterations = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				switch (id + i) % 3 {
				case 0:
					recProvider.Set(ReconcilerMetricsSnapshot{
						HasActiveIssue:        i%2 == 0,
						ActiveIssueAgeSeconds: float64(i + 1),
						ActiveIssueStalled:    i%4 == 0,
						OrphanedByReason: map[string]int32{
							"duplicate":     int32(i % 2),
							"solved_orphan": int32((id + i) % 3),
							"held":          int32(i % 3),
						},
					})
				case 1:
					recorder.RecordSubmission("correct")
					recorder.ObserveSolveDuration(SolveResultOK, time.Duration(i+1)*time.Millisecond)
				case 2:
					if _, err := reg.Gather(); err != nil {
						t.Errorf("concurrent Gather() error = %v", err)
					}
				}
			}
		}(g)
	}
	wg.Wait()
}

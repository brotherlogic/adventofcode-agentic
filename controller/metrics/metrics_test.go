package metrics

import (
	"fmt"
	"maps"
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
		SessionValid: snap.SessionValid,
		YearStars:    maps.Clone(snap.YearStars),
	}
}

func (f *fakeAoCMetricsProvider) AoCMetricsSnapshot() AoCMetricsSnapshot {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return AoCMetricsSnapshot{
		SessionValid: f.snap.SessionValid,
		YearStars:    maps.Clone(f.snap.YearStars),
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

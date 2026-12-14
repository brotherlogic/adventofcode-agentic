// Package metrics exposes a custom Prometheus collector backed by the
// Controller's in-memory solver state tracker and AoC vault snapshot.
package metrics

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
)

// AoCMetricsSnapshot captures the AoC session validity, per-year star totals,
// and parked (stuck) puzzle counts by failure reason exported by Collector.
type AoCMetricsSnapshot struct {
	SessionValid  bool
	YearStars     map[int32]int32
	StuckByReason map[string]int32
}

// AoCMetricsProvider supplies a lock-safe AoCMetricsSnapshot during Prometheus scrapes.
type AoCMetricsProvider interface {
	AoCMetricsSnapshot() AoCMetricsSnapshot
}

// AoCMetricsProviderFunc adapts a function into an AoCMetricsProvider.
type AoCMetricsProviderFunc func() AoCMetricsSnapshot

// AoCMetricsSnapshot invokes f and returns its snapshot.
func (f AoCMetricsProviderFunc) AoCMetricsSnapshot() AoCMetricsSnapshot {
	return f()
}

// ReconcilerMetricsSnapshot captures active puzzle issue and orphan audit state exported by Collector.
type ReconcilerMetricsSnapshot struct {
	HasActiveIssue        bool
	ActiveIssueAgeSeconds float64
	ActiveIssueStalled    bool
	OrphanedByReason      map[string]int32
}

// ReconcilerMetricsProvider supplies a lock-safe ReconcilerMetricsSnapshot during Prometheus scrapes.
type ReconcilerMetricsProvider interface {
	ReconcilerMetricsSnapshot() ReconcilerMetricsSnapshot
}

// ReconcilerMetricsProviderFunc adapts a function into a ReconcilerMetricsProvider.
type ReconcilerMetricsProviderFunc func() ReconcilerMetricsSnapshot

// ReconcilerMetricsSnapshot invokes f and returns its snapshot.
func (f ReconcilerMetricsProviderFunc) ReconcilerMetricsSnapshot() ReconcilerMetricsSnapshot {
	return f()
}

// Option configures optional Collector dependencies.
type Option func(*Collector)

// WithAoCMetricsProvider wires an AoCMetricsProvider into Collector.
func WithAoCMetricsProvider(p AoCMetricsProvider) Option {
	return func(c *Collector) {
		c.aocProvider = p
	}
}

// WithReconcilerMetricsProvider wires a ReconcilerMetricsProvider into Collector.
func WithReconcilerMetricsProvider(p ReconcilerMetricsProvider) Option {
	return func(c *Collector) {
		c.reconcilerProvider = p
	}
}

// Collector implements prometheus.Collector to export live solver health,
// heartbeat recency, capability count, AoC session validity, per-year stars,
// parked (stuck) puzzles by reason, active issue age and stall status,
// orphaned puzzle issues by reason, and active build_version metrics without
// retaining stale label series.
type Collector struct {
	tracker            *state.Tracker
	aocProvider        AoCMetricsProvider
	reconcilerProvider ReconcilerMetricsProvider
	controllerVersion  string

	solverRegisteredDesc    *prometheus.Desc
	solverHealthyDesc       *prometheus.Desc
	solverCapabilitiesDesc  *prometheus.Desc
	solverLastHeartbeatDesc *prometheus.Desc
	solverHeartbeatAgeDesc  *prometheus.Desc
	solverInfoDesc          *prometheus.Desc
	controllerInfoDesc      *prometheus.Desc
	sessionValidDesc        *prometheus.Desc
	starsTotalDesc          *prometheus.Desc
	puzzlesStuckDesc        *prometheus.Desc
	activeIssueAgeDesc      *prometheus.Desc
	activeIssueStalledDesc  *prometheus.Desc
	orphanedIssuesDesc      *prometheus.Desc
}

// NewCollector builds a Collector backed by tracker and controllerVersion.
// Blank controllerVersion values fall back to version.Get().
func NewCollector(tracker *state.Tracker, controllerVersion string, opts ...Option) *Collector {
	v := strings.TrimSpace(controllerVersion)
	if v == "" {
		v = version.Get()
	}

	c := &Collector{
		tracker:           tracker,
		controllerVersion: v,
		solverRegisteredDesc: prometheus.NewDesc(
			"aoc_agentic_solver_registered",
			"Whether a Super Solver has registered with the Controller (1=registered, 0=unregistered).",
			nil, nil,
		),
		solverHealthyDesc: prometheus.NewDesc(
			"aoc_agentic_solver_healthy",
			"Whether the registered Super Solver heartbeat is within the staleness threshold (1=healthy, 0=unhealthy).",
			nil, nil,
		),
		solverCapabilitiesDesc: prometheus.NewDesc(
			"aoc_agentic_solver_capabilities_total",
			"Total number of puzzle capabilities reported by the currently registered Super Solver.",
			nil, nil,
		),
		solverLastHeartbeatDesc: prometheus.NewDesc(
			"aoc_agentic_solver_last_heartbeat_timestamp_seconds",
			"Unix timestamp in seconds of the last accepted Super Solver heartbeat (0 when unregistered).",
			nil, nil,
		),
		solverHeartbeatAgeDesc: prometheus.NewDesc(
			"aoc_agentic_solver_heartbeat_age_seconds",
			"Seconds elapsed since the last accepted Super Solver heartbeat (0 when unregistered).",
			nil, nil,
		),
		solverInfoDesc: prometheus.NewDesc(
			"aoc_agentic_solver_info",
			"Build information for the currently registered Super Solver (omitted when unregistered).",
			[]string{"build_version"}, nil,
		),
		controllerInfoDesc: prometheus.NewDesc(
			"aoc_agentic_controller_info",
			"Build information for the Controller.",
			[]string{"build_version"}, nil,
		),
		sessionValidDesc: prometheus.NewDesc(
			"aoc_agentic_session_valid",
			"Whether the Controller currently holds a valid AoC session cookie (1=valid, 0=unconfigured/expired).",
			nil, nil,
		),
		starsTotalDesc: prometheus.NewDesc(
			"aoc_agentic_stars_total",
			"Total verified Advent of Code stars earned per year.",
			[]string{"year"}, nil,
		),
		puzzlesStuckDesc: prometheus.NewDesc(
			"aoc_agentic_puzzles_stuck_total",
			"Number of currently parked (stuck) puzzles partitioned by failure reason.",
			[]string{"reason"}, nil,
		),
		activeIssueAgeDesc: prometheus.NewDesc(
			"aoc_agentic_active_issue_age_seconds",
			"Seconds elapsed since the currently active puzzle GitHub issue was opened (0 when no active issue).",
			nil, nil,
		),
		activeIssueStalledDesc: prometheus.NewDesc(
			"aoc_agentic_active_issue_stalled",
			"Whether the currently active puzzle GitHub issue is stalled waiting for deploy (1=stalled, 0=not stalled or no active issue).",
			nil, nil,
		),
		orphanedIssuesDesc: prometheus.NewDesc(
			"aoc_agentic_orphaned_issues_total",
			"Number of currently detected orphaned puzzle GitHub issues partitioned by reason.",
			[]string{"reason"}, nil,
		),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Describe sends all metric descriptors emitted by Collector to ch.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.solverRegisteredDesc
	ch <- c.solverHealthyDesc
	ch <- c.solverCapabilitiesDesc
	ch <- c.solverLastHeartbeatDesc
	ch <- c.solverHeartbeatAgeDesc
	ch <- c.solverInfoDesc
	ch <- c.controllerInfoDesc
	ch <- c.sessionValidDesc
	ch <- c.starsTotalDesc
	ch <- c.puzzlesStuckDesc
	ch <- c.activeIssueAgeDesc
	ch <- c.activeIssueStalledDesc
	ch <- c.orphanedIssuesDesc
}

// Collect reads atomic snapshots from the tracker and AoC provider and emits
// current Prometheus metrics on scrape.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(
		c.controllerInfoDesc,
		prometheus.GaugeValue,
		1,
		c.controllerVersion,
	)

	var snap state.Snapshot
	if c.tracker != nil {
		snap = c.tracker.Status()
	}

	ch <- prometheus.MustNewConstMetric(
		c.solverRegisteredDesc,
		prometheus.GaugeValue,
		boolToFloat(snap.Registered),
	)
	ch <- prometheus.MustNewConstMetric(
		c.solverHealthyDesc,
		prometheus.GaugeValue,
		boolToFloat(snap.Healthy),
	)
	ch <- prometheus.MustNewConstMetric(
		c.solverCapabilitiesDesc,
		prometheus.GaugeValue,
		float64(len(snap.Capabilities)),
	)

	if snap.Registered {
		ch <- prometheus.MustNewConstMetric(
			c.solverLastHeartbeatDesc,
			prometheus.GaugeValue,
			float64(snap.LastSeen.Unix()),
		)
		ch <- prometheus.MustNewConstMetric(
			c.solverHeartbeatAgeDesc,
			prometheus.GaugeValue,
			snap.HeartbeatAge.Seconds(),
		)
		ch <- prometheus.MustNewConstMetric(
			c.solverInfoDesc,
			prometheus.GaugeValue,
			1,
			snap.BuildVersion,
		)
	} else {
		ch <- prometheus.MustNewConstMetric(
			c.solverLastHeartbeatDesc,
			prometheus.GaugeValue,
			0,
		)
		ch <- prometheus.MustNewConstMetric(
			c.solverHeartbeatAgeDesc,
			prometheus.GaugeValue,
			0,
		)
	}

	var aocSnap AoCMetricsSnapshot
	if c.aocProvider != nil {
		aocSnap = c.aocProvider.AoCMetricsSnapshot()
	}
	ch <- prometheus.MustNewConstMetric(
		c.sessionValidDesc,
		prometheus.GaugeValue,
		boolToFloat(aocSnap.SessionValid),
	)

	if len(aocSnap.YearStars) > 0 {
		years := make([]int32, 0, len(aocSnap.YearStars))
		for y := range aocSnap.YearStars {
			years = append(years, y)
		}
		slices.Sort(years)
		for _, y := range years {
			ch <- prometheus.MustNewConstMetric(
				c.starsTotalDesc,
				prometheus.GaugeValue,
				float64(aocSnap.YearStars[y]),
				strconv.Itoa(int(y)),
			)
		}
	}

	emitCountByReason(ch, c.puzzlesStuckDesc, aocSnap.StuckByReason)

	var recSnap ReconcilerMetricsSnapshot
	if c.reconcilerProvider != nil {
		recSnap = c.reconcilerProvider.ReconcilerMetricsSnapshot()
	}

	var activeIssueAge float64
	if recSnap.HasActiveIssue && !math.IsNaN(recSnap.ActiveIssueAgeSeconds) && !math.IsInf(recSnap.ActiveIssueAgeSeconds, 0) && recSnap.ActiveIssueAgeSeconds > 0 {
		activeIssueAge = recSnap.ActiveIssueAgeSeconds
	}
	ch <- prometheus.MustNewConstMetric(
		c.activeIssueAgeDesc,
		prometheus.GaugeValue,
		activeIssueAge,
	)

	activeIssueStalled := recSnap.HasActiveIssue && recSnap.ActiveIssueStalled
	ch <- prometheus.MustNewConstMetric(
		c.activeIssueStalledDesc,
		prometheus.GaugeValue,
		boolToFloat(activeIssueStalled),
	)

	emitCountByReason(ch, c.orphanedIssuesDesc, recSnap.OrphanedByReason)
}

func emitCountByReason(ch chan<- prometheus.Metric, desc *prometheus.Desc, raw map[string]int32) {
	if len(raw) == 0 {
		return
	}
	byReason := make(map[string]int32, len(raw))
	for rawReason, count := range raw {
		if count <= 0 {
			continue
		}
		reason := strings.TrimSpace(rawReason)
		if reason == "" {
			reason = "unknown"
		}
		byReason[reason] += count
	}
	if len(byReason) == 0 {
		return
	}
	reasons := make([]string, 0, len(byReason))
	for reason := range byReason {
		reasons = append(reasons, reason)
	}
	slices.Sort(reasons)
	for _, reason := range reasons {
		ch <- prometheus.MustNewConstMetric(
			desc,
			prometheus.GaugeValue,
			float64(byReason[reason]),
			reason,
		)
	}
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// Low-cardinality result label values for aoc_agentic_solve_duration_ms.
const (
	SolveResultOK          = "ok"
	SolveResultError       = "error"
	SolveResultTimeout     = "timeout"
	SolveResultEmptyAnswer = "empty_answer"
)

var solveDurationBucketsMs = []float64{
	1, 5, 10, 25, 50, 100, 250, 500,
	1000, 2500, 5000, 10000, 30000, 60000, 120000,
}

var _ prometheus.Collector = (*Recorder)(nil)

// Recorder records low-cardinality AoC submission outcomes and Super Solver
// solve durations as Prometheus metrics. All methods are nil-safe.
type Recorder struct {
	submissionsTotal *prometheus.CounterVec
	solveDurationMs  *prometheus.HistogramVec
}

// NewRecorder constructs a Recorder exporting aoc_agentic_submissions_total and
// aoc_agentic_solve_duration_ms.
func NewRecorder() *Recorder {
	return &Recorder{
		submissionsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "aoc_agentic_submissions_total",
				Help: "Total Advent of Code answer submissions partitioned by outcome.",
			},
			[]string{"outcome"},
		),
		solveDurationMs: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "aoc_agentic_solve_duration_ms",
				Help:    "Super Solver execution duration in milliseconds partitioned by result.",
				Buckets: slices.Clone(solveDurationBucketsMs),
			},
			[]string{"result"},
		),
	}
}

// Describe sends all metric descriptors emitted by Recorder to ch.
func (r *Recorder) Describe(ch chan<- *prometheus.Desc) {
	if r == nil {
		return
	}
	if r.submissionsTotal != nil {
		r.submissionsTotal.Describe(ch)
	}
	if r.solveDurationMs != nil {
		r.solveDurationMs.Describe(ch)
	}
}

// Collect sends all recorded Prometheus metrics to ch.
func (r *Recorder) Collect(ch chan<- prometheus.Metric) {
	if r == nil {
		return
	}
	if r.submissionsTotal != nil {
		r.submissionsTotal.Collect(ch)
	}
	if r.solveDurationMs != nil {
		r.solveDurationMs.Collect(ch)
	}
}

// RecordSubmission increments aoc_agentic_submissions_total for outcome.
// Empty or whitespace outcomes are normalized to "unknown".
func (r *Recorder) RecordSubmission(outcome string) {
	if r == nil || r.submissionsTotal == nil {
		return
	}
	outcome = strings.TrimSpace(outcome)
	if outcome == "" {
		outcome = "unknown"
	}
	r.submissionsTotal.WithLabelValues(outcome).Inc()
}

// ObserveSolveDuration records a Super Solver execution duration in milliseconds
// under aoc_agentic_solve_duration_ms for result. Negative durations clamp to 0
// and empty or whitespace results normalize to "unknown".
func (r *Recorder) ObserveSolveDuration(result string, d time.Duration) {
	if r == nil || r.solveDurationMs == nil {
		return
	}
	result = strings.TrimSpace(result)
	if result == "" {
		result = "unknown"
	}
	ms := float64(d) / float64(time.Millisecond)
	if ms < 0 {
		ms = 0
	}
	r.solveDurationMs.WithLabelValues(result).Observe(ms)
}

// Package metrics exposes a custom Prometheus collector backed by the
// Controller's in-memory solver state tracker and AoC vault snapshot.
package metrics

import (
	"slices"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
)

// AoCMetricsSnapshot captures the AoC session validity and per-year star totals
// exported by Collector.
type AoCMetricsSnapshot struct {
	SessionValid bool
	YearStars    map[int32]int32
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

// Option configures optional Collector dependencies.
type Option func(*Collector)

// WithAoCMetricsProvider wires an AoCMetricsProvider into Collector.
func WithAoCMetricsProvider(p AoCMetricsProvider) Option {
	return func(c *Collector) {
		c.aocProvider = p
	}
}

// Collector implements prometheus.Collector to export live solver health,
// heartbeat recency, capability count, AoC session validity, per-year stars,
// and active build_version metrics without retaining stale label series.
type Collector struct {
	tracker           *state.Tracker
	aocProvider       AoCMetricsProvider
	controllerVersion string

	solverRegisteredDesc    *prometheus.Desc
	solverHealthyDesc       *prometheus.Desc
	solverCapabilitiesDesc  *prometheus.Desc
	solverLastHeartbeatDesc *prometheus.Desc
	solverHeartbeatAgeDesc  *prometheus.Desc
	solverInfoDesc          *prometheus.Desc
	controllerInfoDesc      *prometheus.Desc
	sessionValidDesc        *prometheus.Desc
	starsTotalDesc          *prometheus.Desc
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
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

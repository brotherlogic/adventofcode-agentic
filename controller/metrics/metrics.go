// Package metrics exposes a custom Prometheus collector backed by the
// Controller's in-memory solver state tracker.
package metrics

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/internal/version"
)

// Collector implements prometheus.Collector to export live solver health,
// heartbeat recency, capability count, and active build_version metrics without
// retaining stale label series across solver upgrades.
type Collector struct {
	tracker           *state.Tracker
	controllerVersion string

	solverRegisteredDesc    *prometheus.Desc
	solverHealthyDesc       *prometheus.Desc
	solverCapabilitiesDesc  *prometheus.Desc
	solverLastHeartbeatDesc *prometheus.Desc
	solverHeartbeatAgeDesc  *prometheus.Desc
	solverInfoDesc          *prometheus.Desc
	controllerInfoDesc      *prometheus.Desc
}

// NewCollector builds a Collector backed by tracker and controllerVersion.
// Blank controllerVersion values fall back to version.Get().
func NewCollector(tracker *state.Tracker, controllerVersion string) *Collector {
	v := strings.TrimSpace(controllerVersion)
	if v == "" {
		v = version.Get()
	}

	return &Collector{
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
	}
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
}

// Collect reads a single atomic snapshot from the tracker and emits current
// Prometheus metrics on scrape.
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
		return
	}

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

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

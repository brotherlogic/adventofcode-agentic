// Package web builds read-only, privacy-safe view models, runtime formatting,
// and aggregate statistics for the Controller's embedded web dashboard.
package web

import (
	"fmt"
	"math"
	"slices"
	"time"
	_ "time/tzdata" // Embed tzdata so America/Los_Angeles resolves in distroless/scratch images.
)

const (
	pacificTimeLayout = "2006-01-02 15:04:05 MST"
	pacificDateLayout = "2006-01-02"
)

var (
	pacificLoc       = mustLoadPacificLocation()
	maxPredictedUnix = time.Date(9999, time.December, 31, 23, 59, 59, 0, pacificLoc).Unix()
)

func mustLoadPacificLocation() *time.Location {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		panic(fmt.Sprintf("web: failed to load America/Los_Angeles timezone: %v", err))
	}
	return loc
}

// FormatUnixPacific formats a Unix epoch timestamp in US Pacific Time
// (America/Los_Angeles) using the 24-hour "YYYY-MM-DD HH:MM:SS PST|PDT" layout.
// Non-positive timestamps return "—".
func FormatUnixPacific(unixSec int64) string {
	if unixSec <= 0 {
		return "—"
	}
	return time.Unix(unixSec, 0).In(pacificLoc).Format(pacificTimeLayout)
}

// FormatUnixPacificDate formats a Unix epoch timestamp as a YYYY-MM-DD calendar
// date in US Pacific Time (America/Los_Angeles). Non-positive or out-of-range
// timestamps return "—".
func FormatUnixPacificDate(unixSec int64) string {
	if unixSec <= 0 || unixSec > maxPredictedUnix {
		return "—"
	}
	return time.Unix(unixSec, 0).In(pacificLoc).Format(pacificDateLayout)
}

// FormatPace formats a positive per-star pace in seconds using adaptive units.
func FormatPace(paceSeconds float64) string {
	if math.IsNaN(paceSeconds) || math.IsInf(paceSeconds, 0) || paceSeconds <= 0 || paceSeconds >= float64(math.MaxInt64) {
		return "—"
	}
	if paceSeconds < 60 {
		return "<1m/star"
	}
	total := int64(math.Round(paceSeconds))
	if total < 3600 {
		return fmt.Sprintf("%dm/star", total/60)
	}
	if total < 86400 {
		return fmt.Sprintf("%dh %dm/star", total/3600, (total%3600)/60)
	}
	return fmt.Sprintf("%dd %dh/star", total/86400, (total%86400)/3600)
}

// Auto-claim build version identifiers stored by the reconciler.
const (
	autoClaimVersion   = "auto-claim"
	autoClaimedVersion = "auto-claimed"
)

// FormatDurationUs formats a microsecond duration with adaptive human-readable units.
func FormatDurationUs(us int64) string {
	if us < 0 {
		us = 0
	}
	if us < 1000 {
		return fmt.Sprintf("%dµs", us)
	}
	if us < 1_000_000 {
		ms := float64(us) / 1000.0
		if ms >= 999.95 {
			return fmt.Sprintf("%.2fs", float64(us)/1_000_000.0)
		}
		return fmt.Sprintf("%.1fms", ms)
	}
	return fmt.Sprintf("%.2fs", float64(us)/1_000_000.0)
}

// FormatLegacyDurationMs formats a millisecond-only legacy duration cleanly.
func FormatLegacyDurationMs(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.2fs", float64(ms)/1000.0)
}

// IsAutoClaimBuildVersion reports whether buildVersion represents an auto-claimed star.
func IsAutoClaimBuildVersion(buildVersion string) bool {
	return buildVersion == autoClaimVersion || buildVersion == autoClaimedVersion
}

func computeRelativeBar(partUs, yearSlowestUs int64) (float64, string) {
	if yearSlowestUs <= 0 {
		return 0, RuntimeTierFast
	}
	ratio := float64(partUs) / float64(yearSlowestUs)
	clamped := max(0.0, min(ratio, 1.0))
	barPct := clamped * 100.0
	switch {
	case ratio < 0.25:
		return barPct, RuntimeTierFast
	case ratio < 0.70:
		return barPct, RuntimeTierMedium
	default:
		return barPct, RuntimeTierSlow
	}
}

func computeRuntimeStats(samples []int64) RuntimeStatsView {
	if len(samples) == 0 {
		return RuntimeStatsView{
			TotalDisplay:     "—",
			SlowestDisplay:   "—",
			AverageDisplay:   "—",
			MedianDisplay:    "—",
			CountedSolutions: 0,
		}
	}

	sorted := slices.Clone(samples)
	slices.Sort(sorted)

	var total int64
	for _, s := range sorted {
		total += s
	}
	n := len(sorted)
	slowest := sorted[n-1]
	average := total / int64(n)

	var median int64
	if n%2 == 1 {
		median = sorted[n/2]
	} else {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}

	return RuntimeStatsView{
		TotalUs:          int64Ptr(total),
		TotalDisplay:     FormatDurationUs(total),
		SlowestUs:        int64Ptr(slowest),
		SlowestDisplay:   FormatDurationUs(slowest),
		AverageUs:        int64Ptr(average),
		AverageDisplay:   FormatDurationUs(average),
		MedianUs:         int64Ptr(median),
		MedianDisplay:    FormatDurationUs(median),
		CountedSolutions: n,
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}

func int32Ptr(v int32) *int32 {
	return &v
}

func float64Ptr(v float64) *float64 {
	return &v
}

// FormatAttempts formats a positive AoC submission attempt count as "1 attempt"
// or "N attempts". Non-positive counts return "—".
func FormatAttempts(attempts int64) string {
	if attempts <= 0 {
		return "—"
	}
	if attempts == 1 {
		return "1 attempt"
	}
	return fmt.Sprintf("%d attempts", attempts)
}

// FormatAverageAttempts formats a positive average attempts-per-puzzle value
// to two decimal places. Non-positive or non-finite values return "—".
func FormatAverageAttempts(avg float64) string {
	if math.IsNaN(avg) || math.IsInf(avg, 0) || avg <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.2f", avg)
}

// FormatFirstTryPct formats a first-try percentage in [0, 100] to one decimal
// place with a trailing "%". Out-of-range or non-finite values return "—".
func FormatFirstTryPct(pct float64) string {
	if math.IsNaN(pct) || math.IsInf(pct, 0) || pct < 0 || pct > 100 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", pct)
}

func computeAttemptStats(samples []int32) AttemptStatsView {
	var total int64
	var count, firstTry int
	for _, s := range samples {
		if s <= 0 {
			continue
		}
		total += int64(s)
		count++
		if s == 1 {
			firstTry++
		}
	}

	if count == 0 {
		return AttemptStatsView{
			TotalDisplay:     "—",
			AverageDisplay:   "—",
			FirstTryDisplay:  "—",
			CountedSolutions: 0,
		}
	}

	avg := float64(total) / float64(count)
	firstTryPct := (float64(firstTry) / float64(count)) * 100.0
	return AttemptStatsView{
		TotalAttempts:    int64Ptr(total),
		TotalDisplay:     FormatAttempts(total),
		AverageAttempts:  float64Ptr(avg),
		AverageDisplay:   FormatAverageAttempts(avg),
		FirstTryCount:    firstTry,
		FirstTryPct:      float64Ptr(firstTryPct),
		FirstTryDisplay:  FormatFirstTryPct(firstTryPct),
		CountedSolutions: count,
	}
}

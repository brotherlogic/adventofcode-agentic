package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

type stubVaultProvider struct {
	snap vault.DashboardSnapshot
}

func (s stubVaultProvider) DashboardSnapshot() vault.DashboardSnapshot {
	return s.snap
}

type stubReconcilerProvider struct {
	snap reconciler.DashboardSnapshot
}

func (s stubReconcilerProvider) DashboardSnapshot() reconciler.DashboardSnapshot {
	return s.snap
}

type stubSolverProvider struct {
	snap state.Snapshot
}

func (s stubSolverProvider) Status() state.Snapshot {
	return s.snap
}

func nyTime(year int, month time.Month, day, hour, min int) time.Time {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	return time.Date(year, month, day, hour, min, 0, 0, loc)
}

func TestFormatDurationUs(t *testing.T) {
	tests := []struct {
		name string
		us   int64
		want string
	}{
		{name: "zero", us: 0, want: "0µs"},
		{name: "sub_millisecond", us: 142, want: "142µs"},
		{name: "upper_sub_millisecond", us: 999, want: "999µs"},
		{name: "exact_one_millisecond", us: 1000, want: "1.0ms"},
		{name: "milliseconds", us: 12400, want: "12.4ms"},
		{name: "rounding_boundary_to_second", us: 999950, want: "1.00s"},
		{name: "exact_one_second", us: 1000000, want: "1.00s"},
		{name: "seconds", us: 1234567, want: "1.23s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatDurationUs(tc.us); got != tc.want {
				t.Fatalf("FormatDurationUs(%d) = %q, want %q", tc.us, got, tc.want)
			}
		})
	}
}

func TestFormatLegacyDurationMs(t *testing.T) {
	tests := []struct {
		name string
		ms   int64
		want string
	}{
		{name: "zero", ms: 0, want: "0ms"},
		{name: "sub_second", ms: 42, want: "42ms"},
		{name: "upper_sub_second", ms: 999, want: "999ms"},
		{name: "exact_one_second", ms: 1000, want: "1.00s"},
		{name: "seconds", ms: 1234, want: "1.23s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatLegacyDurationMs(tc.ms); got != tc.want {
				t.Fatalf("FormatLegacyDurationMs(%d) = %q, want %q", tc.ms, got, tc.want)
			}
		})
	}
}

func TestBuilder_ColdStartNilProviders(t *testing.T) {
	fixedNow := nyTime(2026, time.January, 15, 12, 0)
	b := NewBuilder(Config{
		ControllerBuildVersion: "v0.166.0",
		GitHubOwner:            "brotherlogic",
		GitHubRepo:             "adventofcode-agentic",
		Now:                    func() time.Time { return fixedNow },
	})

	summary := b.BuildSummary()
	if summary.ControllerBuildVersion != "v0.166.0" {
		t.Fatalf("ControllerBuildVersion = %q, want %q", summary.ControllerBuildVersion, "v0.166.0")
	}

	wantYears := int(puzzle.LatestEligibleYear(fixedNow) - puzzle.FirstAoCYear + 1)
	if len(summary.Years) != wantYears {
		t.Fatalf("len(summary.Years) = %d, want %d", len(summary.Years), wantYears)
	}

	var wantMaxStars int32
	for y := puzzle.FirstAoCYear; y <= puzzle.LatestEligibleYear(fixedNow); y++ {
		wantMaxStars += puzzle.MaxStarsInYear(y)
	}
	if summary.Overall.StarsEarned != 0 || summary.Overall.MaxStars != wantMaxStars {
		t.Fatalf("Overall stars = %d/%d, want 0/%d", summary.Overall.StarsEarned, summary.Overall.MaxStars, wantMaxStars)
	}
	if summary.Overall.CompletionPct != 0 {
		t.Fatalf("Overall.CompletionPct = %v, want 0", summary.Overall.CompletionPct)
	}
	if summary.Overall.TotalRuntimeUs != nil || summary.Overall.TotalRuntimeDisplay != "—" {
		t.Fatalf("Overall runtime = (%v, %q), want (nil, %q)", summary.Overall.TotalRuntimeUs, summary.Overall.TotalRuntimeDisplay, "—")
	}
	if summary.Overall.CountedSolutions != 0 {
		t.Fatalf("Overall.CountedSolutions = %d, want 0", summary.Overall.CountedSolutions)
	}

	if summary.Pipeline.ActiveIssue.HasActive {
		t.Fatalf("expected idle active issue on cold start")
	}
	if summary.Pipeline.Session.State != "unconfigured" {
		t.Fatalf("Session.State = %q, want %q", summary.Pipeline.Session.State, "unconfigured")
	}
	if summary.Pipeline.Solver.Registered || summary.Pipeline.Solver.Healthy || summary.Pipeline.Solver.Status != "unregistered" {
		t.Fatalf("unexpected cold-start solver status: %+v", summary.Pipeline.Solver)
	}

	// Nil Now clock must also never panic.
	nilClockBuilder := NewBuilder(Config{})
	if s := nilClockBuilder.BuildSummary(); len(s.Years) == 0 {
		t.Fatalf("expected non-empty years when Now defaults to time.Now")
	}

	yv, ok := b.BuildYear(2015)
	if !ok {
		t.Fatalf("BuildYear(2015) returned ok=false")
	}
	if yv.StarsEarned != 0 || yv.MaxStars != 50 || yv.CompletionPct != 0 {
		t.Fatalf("2015 cold-start stats = %d/%d (%.1f%%), want 0/50 (0.0%%)", yv.StarsEarned, yv.MaxStars, yv.CompletionPct)
	}
	if yv.RuntimeStats.TotalDisplay != "—" || yv.RuntimeStats.TotalUs != nil ||
		yv.RuntimeStats.SlowestDisplay != "—" || yv.RuntimeStats.SlowestUs != nil ||
		yv.RuntimeStats.AverageDisplay != "—" || yv.RuntimeStats.AverageUs != nil ||
		yv.RuntimeStats.MedianDisplay != "—" || yv.RuntimeStats.MedianUs != nil {
		t.Fatalf("unexpected cold-start RuntimeStats: %+v", yv.RuntimeStats)
	}
	if yv.Days[0].Part1.Status != PartStatusUnsolved || yv.Days[0].Part1.DurationDisplay != "—" || yv.Days[0].Part1.DurationUs != nil {
		t.Fatalf("unexpected cold-start Part1: %+v", yv.Days[0].Part1)
	}
}

func TestBuilder_RuntimeFormattingAndAggregateMath(t *testing.T) {
	fixedNow := nyTime(2026, time.January, 10, 12, 0)

	tests := []struct {
		name             string
		dayStars         map[int32]int32
		solutions        map[string]reconciler.SolutionSummary
		wantPartDisplay  map[string]string
		wantPartUs       map[string]*int64
		wantPartStatus   map[string]string
		wantPartBarPct   map[string]float64
		wantPartTier     map[string]string
		wantCounted      int
		wantTotalUs      *int64
		wantTotalDisp    string
		wantSlowestUs    *int64
		wantSlowestDisp  string
		wantAverageUs    *int64
		wantAverageDisp  string
		wantMedianUs     *int64
		wantMedianDisp   string
	}{
		{
			name: "zero_counted_solves_only_aoc_synced",
			dayStars: map[int32]int32{
				1: 2,
			},
			solutions: map[string]reconciler.SolutionSummary{},
			wantPartDisplay: map[string]string{
				"2015-1-1": "—",
				"2015-1-2": "—",
				"2015-2-1": "—",
			},
			wantPartUs: map[string]*int64{
				"2015-1-1": nil,
				"2015-1-2": nil,
				"2015-2-1": nil,
			},
			wantPartStatus: map[string]string{
				"2015-1-1": PartStatusSolved,
				"2015-1-2": PartStatusSolved,
				"2015-2-1": PartStatusUnsolved,
			},
			wantPartBarPct:  map[string]float64{"2015-1-1": 0, "2015-1-2": 0},
			wantPartTier:    map[string]string{"2015-1-1": RuntimeTierFast, "2015-1-2": RuntimeTierFast},
			wantCounted:     0,
			wantTotalDisp:   "—",
			wantSlowestDisp: "—",
			wantAverageDisp: "—",
			wantMedianDisp:  "—",
		},
		{
			name: "only_auto_claimed_0us_div_by_zero_guard",
			dayStars: map[int32]int32{
				25: 2,
			},
			solutions: map[string]reconciler.SolutionSummary{
				"2015-25-2": {
					Year: 2015, Day: 25, Part: 2,
					BuildVersion: "auto-claim",
					DurationMs:   0,
					DurationUs:   0,
				},
			},
			wantPartDisplay: map[string]string{
				"2015-25-1": "—",
				"2015-25-2": "auto-claimed",
			},
			wantPartUs: map[string]*int64{
				"2015-25-1": nil,
				"2015-25-2": ptrInt64(0),
			},
			wantPartStatus: map[string]string{
				"2015-25-1": PartStatusSolved,
				"2015-25-2": PartStatusAutoClaimed,
			},
			wantPartBarPct:  map[string]float64{"2015-25-2": 0},
			wantPartTier:    map[string]string{"2015-25-2": RuntimeTierFast},
			wantCounted:     1,
			wantTotalUs:     ptrInt64(0),
			wantTotalDisp:   "0µs",
			wantSlowestUs:   ptrInt64(0),
			wantSlowestDisp: "0µs",
			wantAverageUs:   ptrInt64(0),
			wantAverageDisp: "0µs",
			wantMedianUs:    ptrInt64(0),
			wantMedianDisp:  "0µs",
		},
		{
			name: "single_solve_100pct_bar",
			solutions: map[string]reconciler.SolutionSummary{
				"2015-1-1": {Year: 2015, Day: 1, Part: 1, BuildVersion: "v1", DurationUs: 142},
			},
			wantPartDisplay: map[string]string{"2015-1-1": "142µs"},
			wantPartUs:      map[string]*int64{"2015-1-1": ptrInt64(142)},
			wantPartStatus:  map[string]string{"2015-1-1": PartStatusSolved},
			wantPartBarPct:  map[string]float64{"2015-1-1": 100},
			wantPartTier:    map[string]string{"2015-1-1": RuntimeTierSlow},
			wantCounted:     1,
			wantTotalUs:     ptrInt64(142),
			wantTotalDisp:   "142µs",
			wantSlowestUs:   ptrInt64(142),
			wantSlowestDisp: "142µs",
			wantAverageUs:   ptrInt64(142),
			wantAverageDisp: "142µs",
			wantMedianUs:    ptrInt64(142),
			wantMedianDisp:  "142µs",
		},
		{
			name: "odd_count_mixed_units_and_tier_boundaries",
			solutions: map[string]reconciler.SolutionSummary{
				// 100µs -> ratio 0.10 (< 0.25) -> fast
				"2015-1-1": {Year: 2015, Day: 1, Part: 1, BuildVersion: "v1", DurationUs: 100},
				// 249µs -> ratio 0.249 (< 0.25) -> fast
				"2015-1-2": {Year: 2015, Day: 1, Part: 2, BuildVersion: "v1", DurationUs: 249},
				// 250µs -> ratio 0.25 (>= 0.25, < 0.70) -> medium
				"2015-2-1": {Year: 2015, Day: 2, Part: 1, BuildVersion: "v1", DurationUs: 250},
				// 699µs -> ratio 0.699 (< 0.70) -> medium
				"2015-2-2": {Year: 2015, Day: 2, Part: 2, BuildVersion: "v1", DurationUs: 699},
				// 1000µs (legacy 0ms -> <1ms, 1000µs) -> ratio 1.0 (>= 0.70) -> slow
				"2015-3-1": {Year: 2015, Day: 3, Part: 1, BuildVersion: "v1", DurationMs: 0, DurationUs: 0},
			},
			wantPartDisplay: map[string]string{
				"2015-1-1": "100µs",
				"2015-1-2": "249µs",
				"2015-2-1": "250µs",
				"2015-2-2": "699µs",
				"2015-3-1": "<1ms",
			},
			wantPartUs: map[string]*int64{
				"2015-1-1": ptrInt64(100),
				"2015-3-1": ptrInt64(1000),
			},
			wantPartTier: map[string]string{
				"2015-1-1": RuntimeTierFast,
				"2015-1-2": RuntimeTierFast,
				"2015-2-1": RuntimeTierMedium,
				"2015-2-2": RuntimeTierMedium,
				"2015-3-1": RuntimeTierSlow,
			},
			wantPartBarPct: map[string]float64{
				"2015-1-1": 10,
				"2015-3-1": 100,
			},
			wantCounted:     5,
			wantTotalUs:     ptrInt64(2298),
			wantTotalDisp:   "2.3ms",
			wantSlowestUs:   ptrInt64(1000),
			wantSlowestDisp: "1.0ms",
			wantAverageUs:   ptrInt64(459),
			wantAverageDisp: "459µs",
			wantMedianUs:    ptrInt64(250),
			wantMedianDisp:  "250µs",
		},
		{
			name: "even_count_legacy_ms_and_auto_claimed_variant",
			solutions: map[string]reconciler.SolutionSummary{
				// auto-claimed variant -> 0µs counted
				"2015-25-2": {Year: 2015, Day: 25, Part: 2, BuildVersion: "auto-claimed"},
				// legacy duration_ms=42 -> 42ms / 42000µs
				"2015-1-1": {Year: 2015, Day: 1, Part: 1, BuildVersion: "v1", DurationMs: 42, DurationUs: 0},
				// 700000µs -> ratio 0.70 (>= 0.70) -> slow
				"2015-1-2": {Year: 2015, Day: 1, Part: 2, BuildVersion: "v1", DurationUs: 700000},
				// legacy duration_ms=1000 -> 1.00s / 1000000µs
				"2015-2-1": {Year: 2015, Day: 2, Part: 1, BuildVersion: "v1", DurationMs: 1000, DurationUs: 0},
			},
			wantPartDisplay: map[string]string{
				"2015-25-2": "auto-claimed",
				"2015-1-1":  "42ms",
				"2015-1-2":  "700.0ms",
				"2015-2-1":  "1.00s",
			},
			wantPartStatus: map[string]string{
				"2015-25-2": PartStatusAutoClaimed,
				"2015-1-1":  PartStatusSolved,
			},
			wantPartUs: map[string]*int64{
				"2015-25-2": ptrInt64(0),
				"2015-1-1":  ptrInt64(42000),
				"2015-1-2":  ptrInt64(700000),
				"2015-2-1":  ptrInt64(1000000),
			},
			wantPartTier: map[string]string{
				"2015-25-2": RuntimeTierFast,
				"2015-1-1":  RuntimeTierFast,
				"2015-1-2":  RuntimeTierSlow,
				"2015-2-1":  RuntimeTierSlow,
			},
			wantCounted:     4,
			wantTotalUs:     ptrInt64(1742000),
			wantTotalDisp:   "1.74s",
			wantSlowestUs:   ptrInt64(1000000),
			wantSlowestDisp: "1.00s",
			wantAverageUs:   ptrInt64(435500),
			wantAverageDisp: "435.5ms",
			wantMedianUs:    ptrInt64(371000), // (42000 + 700000) / 2
			wantMedianDisp:  "371.0ms",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := NewBuilder(Config{
				Vault: stubVaultProvider{
					snap: vault.DashboardSnapshot{
						Calendars: map[int32]vault.YearCalendarSnapshot{
							2015: {
								Year:     2015,
								DayStars: tc.dayStars,
							},
						},
					},
				},
				Reconciler: stubReconcilerProvider{
					snap: reconciler.DashboardSnapshot{
						Solutions: tc.solutions,
					},
				},
				Now: func() time.Time { return fixedNow },
			})

			yv, ok := b.BuildYear(2015)
			if !ok {
				t.Fatalf("BuildYear(2015) returned ok=false")
			}

			rs := yv.RuntimeStats
			if rs.CountedSolutions != tc.wantCounted {
				t.Fatalf("CountedSolutions = %d, want %d", rs.CountedSolutions, tc.wantCounted)
			}
			assertInt64PtrEqual(t, "TotalUs", rs.TotalUs, tc.wantTotalUs)
			assertInt64PtrEqual(t, "SlowestUs", rs.SlowestUs, tc.wantSlowestUs)
			assertInt64PtrEqual(t, "AverageUs", rs.AverageUs, tc.wantAverageUs)
			assertInt64PtrEqual(t, "MedianUs", rs.MedianUs, tc.wantMedianUs)

			if rs.TotalDisplay != tc.wantTotalDisp {
				t.Fatalf("TotalDisplay = %q, want %q", rs.TotalDisplay, tc.wantTotalDisp)
			}
			if rs.SlowestDisplay != tc.wantSlowestDisp {
				t.Fatalf("SlowestDisplay = %q, want %q", rs.SlowestDisplay, tc.wantSlowestDisp)
			}
			if rs.AverageDisplay != tc.wantAverageDisp {
				t.Fatalf("AverageDisplay = %q, want %q", rs.AverageDisplay, tc.wantAverageDisp)
			}
			if rs.MedianDisplay != tc.wantMedianDisp {
				t.Fatalf("MedianDisplay = %q, want %q", rs.MedianDisplay, tc.wantMedianDisp)
			}

			partsByKey := indexYearParts(yv)
			for k, wantDisp := range tc.wantPartDisplay {
				p := partsByKey[k]
				if p.DurationDisplay != wantDisp {
					t.Errorf("part %s DurationDisplay = %q, want %q", k, p.DurationDisplay, wantDisp)
				}
			}
			for k, wantUs := range tc.wantPartUs {
				p := partsByKey[k]
				assertInt64PtrEqual(t, "part "+k+" DurationUs", p.DurationUs, wantUs)
			}
			for k, wantStatus := range tc.wantPartStatus {
				p := partsByKey[k]
				if p.Status != wantStatus {
					t.Errorf("part %s Status = %q, want %q", k, p.Status, wantStatus)
				}
			}
			for k, wantTier := range tc.wantPartTier {
				p := partsByKey[k]
				if p.Tier != wantTier {
					t.Errorf("part %s Tier = %q, want %q", k, p.Tier, wantTier)
				}
			}
			for k, wantBar := range tc.wantPartBarPct {
				p := partsByKey[k]
				if p.BarPct != wantBar {
					t.Errorf("part %s BarPct = %v, want %v", k, p.BarPct, wantBar)
				}
			}
		})
	}
}

func TestBuilder_CalendarBoundariesAndReleaseBuffer(t *testing.T) {
	// At 2025-12-03 12:00 America/New_York:
	// Day 1 released Dec 1 00:00 -> eligible Dec 2 00:00 (eligible)
	// Day 2 released Dec 2 00:00 -> eligible Dec 3 00:00 (eligible)
	// Day 3 released Dec 3 00:00 -> eligible Dec 4 00:00 (within 24h buffer -> unreleased)
	activeDecNow := nyTime(2025, time.December, 3, 12, 0)

	b := NewBuilder(Config{
		Vault: stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2025: {
						Year:     2025,
						DayStars: map[int32]int32{1: 2, 2: 1},
					},
				},
			},
		},
		Now: func() time.Time { return activeDecNow },
	})

	summary := b.BuildSummary()
	if len(summary.Years) != 11 { // 2015..2025 inclusive
		t.Fatalf("len(summary.Years) = %d, want 11", len(summary.Years))
	}
	if summary.Years[0].Year != 2015 || summary.Years[len(summary.Years)-1].Year != 2025 {
		t.Fatalf("years range = [%d..%d], want [2015..2025]", summary.Years[0].Year, summary.Years[len(summary.Years)-1].Year)
	}

	y2015Summary := summary.Years[0]
	if y2015Summary.DaysInYear != 25 || y2015Summary.MaxStars != 50 {
		t.Fatalf("2015 summary bounds = (%d days, %d stars), want (25, 50)", y2015Summary.DaysInYear, y2015Summary.MaxStars)
	}

	y2025Summary := summary.Years[len(summary.Years)-1]
	if y2025Summary.DaysInYear != 12 || y2025Summary.MaxStars != 24 {
		t.Fatalf("2025 summary bounds = (%d days, %d stars), want (12, 24)", y2025Summary.DaysInYear, y2025Summary.MaxStars)
	}
	if y2025Summary.StarsEarned != 3 {
		t.Fatalf("2025 StarsEarned = %d, want 3", y2025Summary.StarsEarned)
	}
	// Denominator must remain full 24 stars even during active December with unreleased days.
	wantPct := (3.0 / 24.0) * 100.0
	if y2025Summary.CompletionPct != wantPct {
		t.Fatalf("2025 CompletionPct = %v, want %v", y2025Summary.CompletionPct, wantPct)
	}

	y2015, ok := b.BuildYear(2015)
	if !ok {
		t.Fatalf("BuildYear(2015) failed")
	}
	if len(y2015.Days) != 25 || y2015.PrevYear != nil || y2015.NextYear == nil || *y2015.NextYear != 2016 {
		t.Fatalf("2015 nav/days unexpected: days=%d prev=%v next=%v", len(y2015.Days), y2015.PrevYear, y2015.NextYear)
	}

	y2024, ok := b.BuildYear(2024)
	if !ok {
		t.Fatalf("BuildYear(2024) failed")
	}
	if y2024.PrevYear == nil || *y2024.PrevYear != 2023 || y2024.NextYear == nil || *y2024.NextYear != 2025 {
		t.Fatalf("2024 nav unexpected: prev=%v next=%v", y2024.PrevYear, y2024.NextYear)
	}

	y2025, ok := b.BuildYear(2025)
	if !ok {
		t.Fatalf("BuildYear(2025) failed")
	}
	if len(y2025.Days) != 12 || y2025.MaxStars != 24 {
		t.Fatalf("2025 days/maxStars = (%d, %d), want (12, 24)", len(y2025.Days), y2025.MaxStars)
	}
	if y2025.PrevYear == nil || *y2025.PrevYear != 2024 || y2025.NextYear != nil {
		t.Fatalf("2025 nav unexpected: prev=%v next=%v", y2025.PrevYear, y2025.NextYear)
	}
	if y2025.Days[1].Part1.Status != PartStatusSolved || y2025.Days[1].Part2.Status != PartStatusUnsolved {
		t.Fatalf("2025 Day 2 mixed state unexpected: p1=%s p2=%s", y2025.Days[1].Part1.Status, y2025.Days[1].Part2.Status)
	}
	if y2025.Days[2].Part1.Status != PartStatusUnreleased || y2025.Days[2].Part2.Status != PartStatusUnreleased {
		t.Fatalf("2025 Day 3 release buffer unexpected: p1=%s p2=%s", y2025.Days[2].Part1.Status, y2025.Days[2].Part2.Status)
	}

	if _, ok := b.BuildYear(2014); ok {
		t.Fatalf("expected BuildYear(2014) to return false")
	}
	if _, ok := b.BuildYear(2026); ok {
		t.Fatalf("expected BuildYear(2026) before Dec 2026 to return false")
	}
}

func TestBuilder_StatusPrecedenceSmokeExclusionAndSourceLinks(t *testing.T) {
	fixedNow := nyTime(2026, time.January, 15, 12, 0)

	// Scenario 1: Auto-claimed beats Solved/Active/Stuck; Solved beats Active/Stuck; Active beats Stuck;
	// Stuck beats Unreleased/Unsolved; Smoke puzzle (0,0,1) excluded everywhere; source links gated.
	b := NewBuilder(Config{
		ControllerBuildVersion: "v0.166.0",
		GitHubOwner:            "brotherlogic",
		GitHubRepo:             "adventofcode-agentic",
		Now:                    func() time.Time { return fixedNow },
		Vault: stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Session: &pb.SessionStatus{
					State:         pb.SessionState_SESSION_STATE_EXPIRED,
					AlertIssueId:  901,
					UpdatedAtUnix: 1700000100,
				},
				LastSyncedUnix: 1700000200,
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2015: {
						Year: 2015,
						DayStars: map[int32]int32{
							1:  2, // 1-1 has solution+cap; 1-2 AoC-synced only, NO cap & NO solution -> no source_url
							25: 2, // 25-2 auto-claim -> no source_url unless in cap
						},
					},
				},
				StuckEntries: []*pb.StuckEntry{
					{Puzzle: &pb.PuzzleKey{Year: 0, Day: 0, Part: 1}, IssueId: 10, Reason: "smoke stuck"},
					// 2015-1-1 is solved -> solved must beat stuck
					{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, IssueId: 11, Reason: "stale stuck"},
					// 2015-2-1 is active -> active must beat stuck
					{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}, IssueId: 12, Reason: "also active"},
					// 2015-2-2 is stuck only (and in solver capabilities)
					{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2}, IssueId: 13, Reason: "wrong answer <script>alert(1)</script>", ParkedAtUnix: 1700000050},
				},
			},
		},
		Reconciler: stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				DryRunSubmit:          true,
				NextSubmitAllowedUnix: 1700000999,
				ActiveIssue: &pb.ActiveIssueStatus{
					HasActive:             true,
					IssueId:               555,
					Puzzle:                &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
					Phase:                 pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING,
					OpenedAtUnix:          1700000000,
					AgeSeconds:            45,
					WrongAnswerRetries:    1,
					MaxWrongAnswerRetries: 3,
					RuntimeRetries:        0,
					MaxRuntimeRetries:     2,
					AttemptCycle:          1,
					LastTestedVersion:     "v0.165.0",
					LastDryRunVersion:     "v0.164.0",
				},
				Solutions: map[string]reconciler.SolutionSummary{
					// Smoke puzzle must be ignored in totals and aggregates
					"0-0-1": {Year: 0, Day: 0, Part: 1, BuildVersion: "v1", DurationUs: 999999},
					// 2015-1-1 solved with solution record (source_url allowed even without capability)
					"2015-1-1": {Year: 2015, Day: 1, Part: 1, BuildVersion: "v0.160.0", SolvedAtUnix: 1700000010, DurationUs: 500},
					// 2015-25-2 auto-claim (source_url must NOT be set)
					"2015-25-2": {Year: 2015, Day: 25, Part: 2, BuildVersion: "auto-claim", SolvedAtUnix: 1700000020},
				},
			},
		},
		Solver: stubSolverProvider{
			snap: state.Snapshot{
				Registered:   true,
				Healthy:      true,
				BuildVersion: "v0.166.0",
				LastSeen:     fixedNow.Add(-10 * time.Second),
				HeartbeatAge: 10 * time.Second,
				Capabilities: []*pb.PuzzleKey{
					{Year: 0, Day: 0, Part: 1},   // smoke excluded from capability count
					{Year: 2015, Day: 2, Part: 2}, // stuck but implemented in solver -> source_url populated
				},
			},
		},
	})

	summary := b.BuildSummary()
	if summary.Pipeline.Solver.CapabilityCount != 1 {
		t.Fatalf("Solver.CapabilityCount = %d, want 1 (smoke puzzle excluded)", summary.Pipeline.Solver.CapabilityCount)
	}
	if summary.Pipeline.Solver.Status != "healthy" {
		t.Fatalf("Solver.Status = %q, want %q", summary.Pipeline.Solver.Status, "healthy")
	}
	if summary.Pipeline.Session.State != "expired" || summary.Pipeline.Session.AlertIssueURL != "https://github.com/brotherlogic/adventofcode-agentic/issues/901" {
		t.Fatalf("unexpected session view: %+v", summary.Pipeline.Session)
	}
	if summary.Pipeline.ActiveIssue.IssueURL != "https://github.com/brotherlogic/adventofcode-agentic/issues/555" || summary.Pipeline.ActiveIssue.Phase != "validating" {
		t.Fatalf("unexpected active issue view: %+v", summary.Pipeline.ActiveIssue)
	}
	if summary.Pipeline.StuckCount != 3 {
		t.Fatalf("Pipeline.StuckCount = %d, want 3 (smoke excluded)", summary.Pipeline.StuckCount)
	}
	if summary.Overall.CountedSolutions != 2 {
		t.Fatalf("Overall.CountedSolutions = %d, want 2 (smoke excluded)", summary.Overall.CountedSolutions)
	}
	if summary.Overall.TotalRuntimeUs == nil || *summary.Overall.TotalRuntimeUs != 500 || summary.Overall.TotalRuntimeDisplay != "500µs" {
		t.Fatalf("Overall runtime = (%v, %q), want (500, 500µs)", summary.Overall.TotalRuntimeUs, summary.Overall.TotalRuntimeDisplay)
	}
	if summary.Years[0].ActiveCount != 1 || summary.Years[0].StuckCount != 1 || summary.Years[0].SolvedCount != 4 {
		t.Fatalf("2015 summary counts = solved:%d active:%d stuck:%d, want 4/1/1", summary.Years[0].SolvedCount, summary.Years[0].ActiveCount, summary.Years[0].StuckCount)
	}

	yv, ok := b.BuildYear(2015)
	if !ok {
		t.Fatalf("BuildYear(2015) failed")
	}
	parts := indexYearParts(yv)

	if p := parts["2015-1-1"]; p.Status != PartStatusSolved || p.SourceURL != "https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day01.go" {
		t.Fatalf("2015-1-1 unexpected: %+v", p)
	}
	if p := parts["2015-1-2"]; p.Status != PartStatusSolved || p.SourceURL != "" {
		t.Fatalf("2015-1-2 AoC-synced without cap/solution should have empty SourceURL, got: %+v", p)
	}
	if p := parts["2015-2-1"]; p.Status != PartStatusActive || p.IssueID != 555 || p.IssueURL != "https://github.com/brotherlogic/adventofcode-agentic/issues/555" || p.Phase != "validating" {
		t.Fatalf("2015-2-1 active precedence failed: %+v", p)
	}
	if p := parts["2015-2-2"]; p.Status != PartStatusStuck || p.IssueID != 13 || p.IssueURL != "https://github.com/brotherlogic/adventofcode-agentic/issues/13" || p.SourceURL != "https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day02.go" {
		t.Fatalf("2015-2-2 stuck + capability link failed: %+v", p)
	}
	if p := parts["2015-25-2"]; p.Status != PartStatusAutoClaimed || p.SourceURL != "" {
		t.Fatalf("2015-25-2 auto-claimed unexpected: %+v", p)
	}

	// Verify snake_case JSON marshaling and absence of sensitive fields.
	rawSummary, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("json.Marshal(summary) failed: %v", err)
	}
	sJSON := string(rawSummary)
	for _, wantKey := range []string{
		`"controller_build_version":`,
		`"stars_earned":`,
		`"max_stars":`,
		`"completion_pct":`,
		`"total_runtime_us":`,
		`"total_runtime_display":`,
		`"active_issue":`,
		`"dry_run_submit":`,
		`"next_submit_allowed_unix":`,
		`"stuck_count":`,
		`"last_synced_unix":`,
	} {
		if !strings.Contains(sJSON, wantKey) {
			t.Errorf("summary JSON missing key %s: %s", wantKey, sJSON)
		}
	}

	rawYear, err := json.Marshal(yv)
	if err != nil {
		t.Fatalf("json.Marshal(yv) failed: %v", err)
	}
	yJSON := string(rawYear)
	if strings.Contains(yJSON, `"prev_year":`) {
		t.Errorf("2015 JSON should omit nil prev_year: %s", yJSON)
	}
	for _, wantKey := range []string{`"days_in_year":`, `"next_year":2016`, `"runtime_stats":`, `"days":`, `"part1":`, `"part2":`} {
		if !strings.Contains(yJSON, wantKey) {
			t.Errorf("year JSON missing key %s: %s", wantKey, yJSON)
		}
	}

	// Scenario 2: Solved beats Active when active issue still points at an already-solved puzzle.
	bSolvedBeatsActive := NewBuilder(Config{
		Now: func() time.Time { return fixedNow },
		Vault: stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2015: {Year: 2015, DayStars: map[int32]int32{3: 1}},
				},
			},
		},
		Reconciler: stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				ActiveIssue: &pb.ActiveIssueStatus{
					HasActive: true,
					IssueId:   777,
					Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
					Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
				},
			},
		},
	})
	ySolvedBeatsActive, ok := bSolvedBeatsActive.BuildYear(2015)
	if !ok {
		t.Fatalf("BuildYear(2015) failed")
	}
	if got := indexYearParts(ySolvedBeatsActive)["2015-3-1"].Status; got != PartStatusSolved {
		t.Fatalf("expected solved to beat active, got %q", got)
	}
}

func ptrInt64(v int64) *int64 {
	return &v
}

func assertInt64PtrEqual(t *testing.T, label string, got, want *int64) {
	t.Helper()
	if got == nil && want == nil {
		return
	}
	if got == nil || want == nil || *got != *want {
		var gv, wv any = nil, nil
		if got != nil {
			gv = *got
		}
		if want != nil {
			wv = *want
		}
		t.Fatalf("%s = %v, want %v", label, gv, wv)
	}
}

func indexYearParts(yv YearView) map[string]PartView {
	out := make(map[string]PartView, len(yv.Days)*2)
	for _, d := range yv.Days {
		out[puzzle.KeyString(yv.Year, d.Day, 1)] = d.Part1
		out[puzzle.KeyString(yv.Year, d.Day, 2)] = d.Part2
	}
	return out
}

package web

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

func testInt32Ptr(v int32) *int32     { return &v }
func testInt64Ptr(v int64) *int64     { return &v }
func testFloat64Ptr(v float64) *float64 { return &v }

func assertSafeRenderedHTML(t *testing.T, html string) {
	t.Helper()
	lower := strings.ToLower(html)
	if strings.Contains(lower, "<script") {
		t.Fatalf("rendered HTML must not contain <script> tags, got snippet near script: %s", html)
	}
	if strings.Contains(lower, `http-equiv="refresh"`) || strings.Contains(lower, `http-equiv='refresh'`) {
		t.Fatalf("rendered HTML must not contain meta refresh tags")
	}
	if strings.Contains(html, "ZgotmplZ") {
		t.Fatalf("rendered HTML contains Go template sanitization marker ZgotmplZ")
	}
}

func TestNewRendererAndEmbeddedCSS(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer() unexpected error: %v", err)
	}
	if r == nil {
		t.Fatal("NewRenderer() returned nil renderer")
	}
	if DefaultRenderer() == nil {
		t.Fatal("DefaultRenderer() returned nil")
	}

	css := string(r.CSS())
	if css == "" {
		t.Fatal("embedded CSS is empty")
	}

	requiredTokens := []string{
		"--bg: #0f0f23",
		"--surface: #16162e",
		"--border: #2a2a4a",
		"--text: #cccccc",
		"--text-muted: #8c8ca6",
		"--star-gold: #ffff66",
		"--star-silver: #9999cc",
		"--accent-green: #009900",
		"--tier-fast: #2ecc71",
		"--tier-medium: #f1c40f",
		"--tier-slow: #e74c3c",
		"ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
		"grid-template-columns: repeat(auto-fit, minmax(150px, 1fr))",
		"@media (max-width: 768px)",
		"overflow-wrap: anywhere",
		".badge-cycle",
		".badge-attempts",
	}
	for _, token := range requiredTokens {
		if !strings.Contains(css, token) {
			t.Errorf("embedded CSS missing required token %q", token)
		}
	}
	if !strings.Contains(css, ".badge-warn,\n.badge-cycle {\n  border-color: var(--tier-medium);\n  color: var(--tier-medium);\n}") {
		t.Errorf("embedded CSS missing .badge-cycle grouped amber rule with --tier-medium")
	}
}

func TestRenderOverview_ActiveAndPopulated(t *testing.T) {
	r := DefaultRenderer()
	summary := SummaryView{
		ControllerBuildVersion: "v2.3.4",
		Overall: OverallSummaryView{
			StarsEarned:         142,
			MaxStars:            524,
			CompletionPct:       27.1,
			TotalRuntimeUs:      testInt64Ptr(12400),
			TotalRuntimeDisplay: "12.4ms",
			CountedSolutions:    70,
		},
		Pipeline: PipelineView{
			ActiveIssue: ActiveIssueView{
				HasActive:             true,
				IssueID:               400,
				IssueURL:              "https://github.com/brotherlogic/adventofcode-agentic/issues/400",
				Year:                  2017,
				Day:                   14,
				Part:                  2,
				Phase:                 "coding",
				OpenedAtUnix:          1765200000,
				AgeSeconds:            185,
				WrongAnswerRetries:    1,
				MaxWrongAnswerRetries: 5,
				RuntimeRetries:        0,
				MaxRuntimeRetries:     3,
				AttemptCycle:          1,
			},
			Solver: SolverView{
				Registered:          true,
				Healthy:             true,
				Status:              "healthy",
				BuildVersion:        "v1.2.3",
				LastHeartbeatUnix:   1765200100,
				HeartbeatAgeSeconds: 4.2,
				CapabilityCount:     140,
			},
			Session: SessionView{
				State:         "expired",
				AlertIssueID:  399,
				AlertIssueURL: "https://github.com/brotherlogic/adventofcode-agentic/issues/399",
				UpdatedAtUnix: 1765200050,
			},
			DryRunSubmit:          true,
			NextSubmitAllowedUnix: 1765200500,
			StuckCount:            2,
			LastSyncedUnix:        1765200120,
		},
		Years: []YearSummaryView{
			{
				Year:                2015,
				DaysInYear:          25,
				StarsEarned:         50,
				MaxStars:            50,
				CompletionPct:       100.0,
				SolvedCount:         50,
				ActiveCount:         0,
				StuckCount:          0,
				TotalRuntimeUs:      testInt64Ptr(8400),
				TotalRuntimeDisplay: "8.4ms",
				CountedSolutions:    49,
				URL:                 "/years/2015",
			},
			{
				Year:                2025,
				DaysInYear:          12,
				StarsEarned:         12,
				MaxStars:            24,
				CompletionPct:       50.0,
				SolvedCount:         10,
				ActiveCount:         1,
				StuckCount:          1,
				TotalRuntimeUs:      testInt64Ptr(4000),
				TotalRuntimeDisplay: "4.0ms",
				CountedSolutions:    10,
				URL:                 "/years/2025",
			},
		},
	}

	raw, err := r.RenderOverview(summary)
	if err != nil {
		t.Fatalf("RenderOverview() error: %v", err)
	}
	html := string(raw)
	assertSafeRenderedHTML(t, html)

	checks := []string{
		"<style>",
		"--bg: #0f0f23",
		`href="/"`,
		"Advent of Code Agentic",
		"v2.3.4",
		"v1.2.3",
		"142 / 524",
		"27.1%",
		"12.4ms",
		"2017",
		"14",
		"Part 2",
		"#400",
		"https://github.com/brotherlogic/adventofcode-agentic/issues/400",
		"1/5",
		"0/3",
		"Dry-Run",
		"Cooldown",
		"Expired",
		"#399",
		"https://github.com/brotherlogic/adventofcode-agentic/issues/399",
		`href="/years/2015"`,
		"50 / 50",
		"8.4ms",
		`href="/years/2025"`,
		"12 / 24",
		"4.0ms",
		"<time",
		"2025-12-08 05:28:20 PST",
		"2025-12-08 05:22:00 PST",
		`datetime="2025-12-08T13:28:20Z"`,
		`datetime="2025-12-08T13:22:00Z"`,
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("overview HTML missing %q", want)
		}
	}
	if strings.Contains(html, "UTC") {
		t.Errorf("overview HTML must not contain visible UTC")
	}
	if idx := strings.Index(html, "</style>"); idx >= 0 {
		bodyHTML := html[idx:]
		if strings.Contains(bodyHTML, "badge-cycle") || strings.Contains(bodyHTML, "Cycle ") {
			t.Errorf("overview HTML with AttemptCycle=1 must not render cycle badge")
		}
	}

	idx2015 := strings.Index(html, `href="/years/2015"`)
	idx2025 := strings.Index(html, `href="/years/2025"`)
	if idx2015 < 0 || idx2025 < 0 || idx2015 >= idx2025 {
		t.Errorf("expected /years/2015 before /years/2025 (idx2015=%d, idx2025=%d)", idx2015, idx2025)
	}
}

func TestRenderOverview_IdleColdStart(t *testing.T) {
	r := DefaultRenderer()
	summary := SummaryView{
		Overall: OverallSummaryView{
			StarsEarned:         0,
			MaxStars:            524,
			CompletionPct:       0.0,
			TotalRuntimeDisplay: "—",
		},
		Pipeline: PipelineView{
			ActiveIssue: ActiveIssueView{HasActive: false},
			Solver: SolverView{
				Registered: false,
				Healthy:    false,
				Status:     "unregistered",
			},
			Session: SessionView{
				State: "unconfigured",
			},
		},
		Years: []YearSummaryView{
			{
				Year:                2015,
				DaysInYear:          25,
				StarsEarned:         0,
				MaxStars:            50,
				CompletionPct:       0.0,
				TotalRuntimeDisplay: "—",
				URL:                 "/years/2015",
			},
		},
	}

	raw, err := r.RenderOverview(summary)
	if err != nil {
		t.Fatalf("RenderOverview() cold start error: %v", err)
	}
	html := string(raw)
	assertSafeRenderedHTML(t, html)

	for _, want := range []string{"Idle", "Unregistered", "Unconfigured", "0 / 524", "0.0%", "—"} {
		if !strings.Contains(html, want) {
			t.Errorf("cold-start overview HTML missing %q", want)
		}
	}
	if strings.Contains(html, "Cooldown") {
		t.Errorf("cold-start overview HTML should omit cooldown badge")
	}
	if strings.Contains(html, "UTC") {
		t.Errorf("cold-start overview HTML must not contain visible UTC")
	}
}

func TestRenderYear_2015And2025Boundaries(t *testing.T) {
	r := DefaultRenderer()
	nav := NavMeta{ControllerVersion: "v2.0.0", SolverVersion: "v1.0.0"}

	t.Run("2015_25_days_all_statuses", func(t *testing.T) {
		days := make([]DayView, 0, 25)
		for d := int32(1); d <= 25; d++ {
			p1 := PartView{Part: 1, Status: PartStatusUnsolved, DurationDisplay: "—"}
			p2 := PartView{Part: 2, Status: PartStatusUnsolved, DurationDisplay: "—"}

			switch d {
			case 1:
				p1 = PartView{
					Part:            1,
					Status:          PartStatusSolved,
					DurationUs:      testInt64Ptr(142),
					DurationDisplay: "142µs",
					BarPct:          5.0,
					Tier:            RuntimeTierFast,
					BuildVersion:    "v0.10.0",
					SolvedAtUnix:    1765000000,
					SourceURL:       "https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day01.go",
				}
				p2 = PartView{
					Part:            2,
					Status:          PartStatusSolved,
					DurationUs:      testInt64Ptr(1200),
					DurationDisplay: "1.2ms",
					BarPct:          45.0,
					Tier:            RuntimeTierMedium,
					BuildVersion:    "v0.10.1",
					SolvedAtUnix:    1765000100,
					SourceURL:       "https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day01.go",
				}
			case 2:
				p1 = PartView{
					Part:            1,
					Status:          PartStatusSolved,
					DurationUs:      testInt64Ptr(2800),
					DurationDisplay: "2.8ms",
					BarPct:          100.0,
					Tier:            RuntimeTierSlow,
					BuildVersion:    "v0.10.2",
					SolvedAtUnix:    1765000200,
					SourceURL:       "https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day02.go",
				}
				p2 = PartView{
					Part:     2,
					Status:   PartStatusActive,
					Phase:    "validating",
					IssueID:  501,
					IssueURL: "https://github.com/brotherlogic/adventofcode-agentic/issues/501",
					DurationDisplay: "—",
				}
			case 3:
				p1 = PartView{
					Part:          1,
					Status:        PartStatusStuck,
					FailureReason: "wrong answer twice",
					IssueID:       502,
					IssueURL:      "https://github.com/brotherlogic/adventofcode-agentic/issues/502",
					DurationDisplay: "—",
				}
				p2 = PartView{
					Part:            2,
					Status:          PartStatusUnreleased,
					DurationDisplay: "—",
				}
			case 25:
				p2 = PartView{
					Part:            2,
					Status:          PartStatusAutoClaimed,
					DurationUs:      testInt64Ptr(0),
					DurationDisplay: "auto-claimed",
					BarPct:          0.0,
					Tier:            RuntimeTierFast,
					BuildVersion:    "auto-claim",
					SolvedAtUnix:    1765000300,
				}
			}

			days = append(days, DayView{Day: d, Part1: p1, Part2: p2})
		}

		yv := YearView{
			Year:          2015,
			DaysInYear:    25,
			StarsEarned:   4,
			MaxStars:      50,
			CompletionPct: 8.0,
			StuckCount:    1,
			PrevYear:      nil,
			NextYear:      testInt32Ptr(2016),
			RuntimeStats: RuntimeStatsView{
				TotalUs:          testInt64Ptr(4142),
				TotalDisplay:     "4.1ms",
				SlowestUs:        testInt64Ptr(2800),
				SlowestDisplay:   "2.8ms",
				AverageUs:        testInt64Ptr(1035),
				AverageDisplay:   "1.0ms",
				MedianUs:         testInt64Ptr(671),
				MedianDisplay:    "671µs",
				CountedSolutions: 4,
			},
			Days: days,
		}

		raw, err := r.RenderYear(yv, nav)
		if err != nil {
			t.Fatalf("RenderYear(2015) error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for d := 1; d <= 25; d++ {
			label := fmt.Sprintf("Day %d", d)
			if !strings.Contains(html, label) {
				t.Errorf("2015 HTML missing %q", label)
			}
		}

		if strings.Contains(html, `href="/years/2014"`) {
			t.Errorf("2015 HTML should not link to /years/2014")
		}
		for _, want := range []string{
			`href="/"`,
			`href="/years/2016"`,
			"4 / 50",
			"8.0%",
			"4.1ms",
			"2.8ms",
			"1.0ms",
			"671µs",
			"Solved",
			"Auto-claimed",
			"Active",
			"Validating",
			"#501",
			"Stuck",
			"wrong answer twice",
			"#502",
			"Unreleased",
			"Unsolved",
			"tier-fast",
			"tier-medium",
			"tier-slow",
			"https://github.com/brotherlogic/adventofcode-agentic/blob/main/solver/puzzles/y2015/day01.go",
			"<time",
			"2025-12-05 21:46:40 PST",
			"Z\"",
		} {
			if !strings.Contains(html, want) {
				t.Errorf("2015 HTML missing %q", want)
			}
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("2015 year HTML must not contain visible UTC")
		}
	})

	t.Run("2025_12_days_upper_boundary", func(t *testing.T) {
		days := make([]DayView, 0, 12)
		for d := int32(1); d <= 12; d++ {
			days = append(days, DayView{
				Day:   d,
				Part1: PartView{Part: 1, Status: PartStatusUnsolved, DurationDisplay: "—"},
				Part2: PartView{Part: 2, Status: PartStatusUnsolved, DurationDisplay: "—"},
			})
		}

		yv := YearView{
			Year:          2025,
			DaysInYear:    12,
			StarsEarned:   0,
			MaxStars:      24,
			CompletionPct: 0.0,
			PrevYear:      testInt32Ptr(2024),
			NextYear:      nil,
			RuntimeStats: RuntimeStatsView{
				TotalDisplay:   "—",
				SlowestDisplay: "—",
				AverageDisplay: "—",
				MedianDisplay:  "—",
			},
			Days: days,
		}

		raw, err := r.RenderYear(yv, nav)
		if err != nil {
			t.Fatalf("RenderYear(2025) error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for d := 1; d <= 12; d++ {
			if !strings.Contains(html, fmt.Sprintf("Day %d", d)) {
				t.Errorf("2025 HTML missing Day %d", d)
			}
		}
		if strings.Contains(html, "Day 13") {
			t.Errorf("2025 HTML should not render Day 13")
		}
		if !strings.Contains(html, `href="/years/2024"`) {
			t.Errorf("2025 HTML missing prev link /years/2024")
		}
		if strings.Contains(html, `href="/years/2026"`) {
			t.Errorf("2025 HTML should not link to /years/2026")
		}
		if !strings.Contains(html, "0 / 24") {
			t.Errorf("2025 HTML missing 0 / 24 max stars")
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("2025 year HTML must not contain visible UTC")
		}
	})
}

func TestRenderError_404And405(t *testing.T) {
	r := DefaultRenderer()
	for _, tc := range []struct {
		code  int
		title string
		msg   string
	}{
		{code: 404, title: "Not Found", msg: "Requested AoC year or route was not found."},
		{code: 405, title: "Method Not Allowed", msg: "Only GET and HEAD requests are supported."},
	} {
		raw, err := r.RenderError(ErrorPageData{
			StatusCode: tc.code,
			Title:      tc.title,
			Message:    tc.msg,
			Nav:        NavMeta{ControllerVersion: "v1.0.0", SolverVersion: "v1.0.0"},
		})
		if err != nil {
			t.Fatalf("RenderError(%d) error: %v", tc.code, err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for _, want := range []string{fmt.Sprintf("%d", tc.code), tc.title, tc.msg, `href="/"`, "--bg: #0f0f23"} {
			if !strings.Contains(html, want) {
				t.Errorf("error(%d) HTML missing %q", tc.code, want)
			}
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("error(%d) HTML must not contain visible UTC", tc.code)
		}
	}
}

func TestRenderYear_EscapesXSSPayloads(t *testing.T) {
	r := DefaultRenderer()
	xss := `<script>alert(1)</script>`
	escaped := `&lt;script&gt;alert(1)&lt;/script&gt;`

	yv := YearView{
		Year:       2015,
		DaysInYear: 1,
		MaxStars:   50,
		RuntimeStats: RuntimeStatsView{
			TotalDisplay:   "—",
			SlowestDisplay: "—",
			AverageDisplay: "—",
			MedianDisplay:  "—",
		},
		Days: []DayView{
			{
				Day: 1,
				Part1: PartView{
					Part:            1,
					Status:          PartStatusSolved,
					DurationUs:      testInt64Ptr(100),
					DurationDisplay: "100µs",
					Tier:            RuntimeTierFast,
					BuildVersion:    xss,
				},
				Part2: PartView{
					Part:            2,
					Status:          PartStatusStuck,
					FailureReason:   xss,
					DurationDisplay: "—",
				},
			},
		},
	}

	raw, err := r.RenderYear(yv, NavMeta{ControllerVersion: xss, SolverVersion: xss})
	if err != nil {
		t.Fatalf("RenderYear XSS test error: %v", err)
	}
	html := string(raw)
	assertSafeRenderedHTML(t, html)
	if !strings.Contains(html, escaped) {
		t.Fatalf("expected escaped XSS payload %q in year HTML", escaped)
	}

	ovRaw, err := r.RenderOverview(SummaryView{
		ControllerBuildVersion: xss,
		Pipeline: PipelineView{
			Solver: SolverView{Status: "healthy", BuildVersion: xss},
		},
	})
	if err != nil {
		t.Fatalf("RenderOverview XSS test error: %v", err)
	}
	ovHTML := string(ovRaw)
	assertSafeRenderedHTML(t, ovHTML)
	if !strings.Contains(ovHTML, escaped) {
		t.Fatalf("expected escaped XSS payload %q in overview HTML", escaped)
	}
}

func TestRenderOverviewAndYear_SummerPDT(t *testing.T) {
	r := DefaultRenderer()

	const (
		lastSyncedSummer = int64(1783545453) // 2026-07-08 21:17:33 UTC -> 2026-07-08 14:17:33 PDT
		cooldownSummer   = int64(1783545753) // 2026-07-08 21:22:33 UTC -> 2026-07-08 14:22:33 PDT
	)

	ovRaw, err := r.RenderOverview(SummaryView{
		ControllerBuildVersion: "v2.3.4",
		Pipeline: PipelineView{
			Solver:                SolverView{Status: "healthy", BuildVersion: "v1.2.3"},
			Session:               SessionView{State: "valid"},
			NextSubmitAllowedUnix: cooldownSummer,
			LastSyncedUnix:        lastSyncedSummer,
		},
	})
	if err != nil {
		t.Fatalf("RenderOverview() summer PDT error: %v", err)
	}
	ovHTML := string(ovRaw)
	assertSafeRenderedHTML(t, ovHTML)
	for _, want := range []string{
		"2026-07-08 14:22:33 PDT",
		`datetime="2026-07-08T21:22:33Z"`,
		"2026-07-08 14:17:33 PDT",
		`datetime="2026-07-08T21:17:33Z"`,
	} {
		if !strings.Contains(ovHTML, want) {
			t.Errorf("summer overview HTML missing %q", want)
		}
	}
	if strings.Contains(ovHTML, "UTC") {
		t.Errorf("summer overview HTML must not contain visible UTC")
	}

	yrRaw, err := r.RenderYear(YearView{
		Year:       2025,
		DaysInYear: 1,
		MaxStars:   2,
		RuntimeStats: RuntimeStatsView{
			TotalDisplay:   "—",
			SlowestDisplay: "—",
			AverageDisplay: "—",
			MedianDisplay:  "—",
		},
		Days: []DayView{
			{
				Day: 1,
				Part1: PartView{
					Part:            1,
					Status:          PartStatusSolved,
					DurationUs:      testInt64Ptr(150),
					DurationDisplay: "150µs",
					Tier:            RuntimeTierFast,
					SolvedAtUnix:    lastSyncedSummer,
				},
				Part2: PartView{Part: 2, Status: PartStatusUnsolved, DurationDisplay: "—"},
			},
		},
	}, NavMeta{ControllerVersion: "v2.3.4", SolverVersion: "v1.2.3"})
	if err != nil {
		t.Fatalf("RenderYear() summer PDT error: %v", err)
	}
	yrHTML := string(yrRaw)
	assertSafeRenderedHTML(t, yrHTML)
	for _, want := range []string{
		"2026-07-08 14:17:33 PDT",
		`datetime="2026-07-08T21:17:33Z"`,
	} {
		if !strings.Contains(yrHTML, want) {
			t.Errorf("summer year HTML missing %q", want)
		}
	}
	if strings.Contains(yrHTML, "UTC") {
		t.Errorf("summer year HTML must not contain visible UTC")
	}
}

func TestRenderOverview_PredictedCompletionAndPace(t *testing.T) {
	r := DefaultRenderer()

	t.Run("projected_date_and_pace", func(t *testing.T) {
		summary := SummaryView{
			Overall: OverallSummaryView{
				StarsEarned:                142,
				MaxStars:                   524,
				CompletionPct:              27.1,
				TotalRuntimeUs:             testInt64Ptr(12400),
				TotalRuntimeDisplay:        "12.4ms",
				CountedSolutions:           70,
				PaceSeconds:                testInt64Ptr(8100),
				PaceDisplay:                "2h 15m/star",
				PredictedCompletionUnix:    testInt64Ptr(1807800000),
				PredictedCompletionDisplay: "2027-04-15",
			},
		}

		raw, err := r.RenderOverview(summary)
		if err != nil {
			t.Fatalf("RenderOverview() error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for _, want := range []string{
			"Predicted Completion",
			"Avg Pace (Last 20)",
			`<time datetime="2027-04-15">2027-04-15</time>`,
			"2h 15m/star",
		} {
			if !strings.Contains(html, want) {
				t.Errorf("overview HTML missing %q", want)
			}
		}

		idxCompletion := strings.Index(html, "Completion")
		idxPredicted := strings.Index(html, "Predicted Completion")
		idxPace := strings.Index(html, "Avg Pace (Last 20)")
		idxRuntime := strings.Index(html, "Aggregate Runtime")
		if idxCompletion < 0 || idxPredicted <= idxCompletion || idxPace <= idxPredicted || idxRuntime <= idxPace {
			t.Errorf("unexpected stat-block ordering: completion=%d predicted=%d pace=%d runtime=%d",
				idxCompletion, idxPredicted, idxPace, idxRuntime)
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("overview HTML must not contain visible UTC")
		}
	})

	t.Run("complete_state", func(t *testing.T) {
		summary := SummaryView{
			Overall: OverallSummaryView{
				StarsEarned:                524,
				MaxStars:                   524,
				CompletionPct:              100.0,
				TotalRuntimeDisplay:        "1.23s",
				PaceSeconds:                testInt64Ptr(2700),
				PaceDisplay:                "45m/star",
				PredictedCompletionUnix:    nil,
				PredictedCompletionDisplay: "Complete",
			},
		}

		raw, err := r.RenderOverview(summary)
		if err != nil {
			t.Fatalf("RenderOverview() complete error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		if !strings.Contains(html, `<span class="stat-value mono star-gold">Complete</span>`) {
			t.Errorf("complete overview HTML missing gold Complete span")
		}
		if !strings.Contains(html, "45m/star") {
			t.Errorf("complete overview HTML missing 45m/star pace")
		}
		if strings.Contains(html, "<time datetime=\"Complete\"") {
			t.Errorf("complete overview HTML must not wrap Complete in <time>")
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("complete overview HTML must not contain visible UTC")
		}
	})

	t.Run("zero_value_fallback", func(t *testing.T) {
		raw, err := r.RenderOverview(SummaryView{})
		if err != nil {
			t.Fatalf("RenderOverview(zero) error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for _, label := range []string{"Predicted Completion", "Avg Pace (Last 20)"} {
			idx := strings.Index(html, label)
			if idx < 0 {
				t.Fatalf("zero-value overview HTML missing label %q", label)
			}
			blockEnd := strings.Index(html[idx:], "</div>")
			if blockEnd < 0 {
				t.Fatalf("missing closing div after %q", label)
			}
			block := html[idx : idx+blockEnd]
			if !strings.Contains(block, `<span class="stat-value mono">—</span>`) {
				t.Errorf("%s stat block did not render fallback em-dash: %s", label, block)
			}
		}
		if strings.Contains(html, "UTC") {
			t.Errorf("zero-value overview HTML must not contain visible UTC")
		}
	})
}

func TestRenderer_ConcurrentRenderRace(t *testing.T) {
	r := DefaultRenderer()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.RenderOverview(SummaryView{}); err != nil {
				t.Errorf("concurrent RenderOverview error: %v", err)
			}
			if _, err := r.RenderYear(YearView{Year: 2015, DaysInYear: 1, MaxStars: 50}, NavMeta{}); err != nil {
				t.Errorf("concurrent RenderYear error: %v", err)
			}
			if _, err := r.RenderError(ErrorPageData{StatusCode: 404, Title: "Not Found"}); err != nil {
				t.Errorf("concurrent RenderError error: %v", err)
			}
		}()
	}
	wg.Wait()
}

func TestRenderOverview_AttemptCycleBadge(t *testing.T) {
	r := DefaultRenderer()

	for _, tc := range []struct {
		name      string
		cycle     int32
		wantBadge string
	}{
		{name: "cycle_0", cycle: 0},
		{name: "cycle_1", cycle: 1},
		{name: "cycle_2", cycle: 2, wantBadge: `<span class="badge badge-cycle">Cycle 2</span>`},
		{name: "cycle_3", cycle: 3, wantBadge: `<span class="badge badge-cycle">Cycle 3</span>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary := SummaryView{
				Pipeline: PipelineView{
					ActiveIssue: ActiveIssueView{
						HasActive:             true,
						IssueID:               400,
						IssueURL:              "https://github.com/brotherlogic/adventofcode-agentic/issues/400",
						Year:                  2017,
						Day:                   14,
						Part:                  2,
						Phase:                 "coding",
						WrongAnswerRetries:    0,
						MaxWrongAnswerRetries: 8,
						RuntimeRetries:        0,
						MaxRuntimeRetries:     5,
						AttemptCycle:          tc.cycle,
					},
					Solver:  SolverView{Status: "healthy"},
					Session: SessionView{State: "valid"},
				},
			}

			raw, err := r.RenderOverview(summary)
			if err != nil {
				t.Fatalf("RenderOverview() error: %v", err)
			}
			html := string(raw)
			assertSafeRenderedHTML(t, html)

			if tc.wantBadge == "" {
				bodyHTML := html
				if idx := strings.Index(html, "</style>"); idx >= 0 {
					bodyHTML = html[idx:]
				}
				if strings.Contains(bodyHTML, "badge-cycle") || strings.Contains(bodyHTML, "Cycle ") {
					t.Errorf("AttemptCycle=%d must not render cycle badge", tc.cycle)
				}
				return
			}

			if !strings.Contains(html, tc.wantBadge) {
				t.Fatalf("AttemptCycle=%d overview HTML missing %q", tc.cycle, tc.wantBadge)
			}
			idxPhase := strings.Index(html, `<span class="badge badge-phase">Coding</span>`)
			idxCycle := strings.Index(html, tc.wantBadge)
			idxIssue := strings.Index(html, `>#400</a>`)
			if idxPhase < 0 || idxCycle <= idxPhase || idxIssue <= idxCycle {
				t.Errorf("unexpected badge ordering: phase=%d cycle=%d issue=%d", idxPhase, idxCycle, idxIssue)
			}
		})
	}
}

func TestRenderOverview_Attempts(t *testing.T) {
	r := DefaultRenderer()

	t.Run("populated", func(t *testing.T) {
		summary := SummaryView{
			Overall: OverallSummaryView{
				StarsEarned:             380,
				MaxStars:                524,
				CompletionPct:           72.5,
				TotalRuntimeUs:          testInt64Ptr(12400),
				TotalRuntimeDisplay:     "12.4ms",
				CountedSolutions:        380,
				TotalAttempts:           testInt64Ptr(412),
				TotalAttemptsDisplay:    "412 attempts",
				AttemptCountedSolutions: 380,
				FirstTryCount:           358,
				FirstTryPct:             testFloat64Ptr(94.2),
				FirstTryDisplay:         "94.2%",
			},
			Years: []YearSummaryView{
				{
					Year:                    2015,
					DaysInYear:              25,
					StarsEarned:             50,
					MaxStars:                50,
					CompletionPct:           100.0,
					SolvedCount:             50,
					TotalRuntimeUs:          testInt64Ptr(8400),
					TotalRuntimeDisplay:     "8.4ms",
					CountedSolutions:        49,
					TotalAttempts:           testInt64Ptr(54),
					TotalAttemptsDisplay:    "54 attempts",
					AttemptCountedSolutions: 49,
					URL:                     "/years/2015",
				},
				{
					Year:                    2025,
					DaysInYear:              12,
					StarsEarned:             1,
					MaxStars:                24,
					CompletionPct:           4.2,
					SolvedCount:             1,
					TotalRuntimeUs:          testInt64Ptr(1000),
					TotalRuntimeDisplay:     "1.0ms",
					CountedSolutions:        1,
					TotalAttempts:           testInt64Ptr(1),
					TotalAttemptsDisplay:    "1 attempt",
					AttemptCountedSolutions: 1,
					URL:                     "/years/2025",
				},
				{
					Year:                    2026,
					DaysInYear:              12,
					StarsEarned:             0,
					MaxStars:                24,
					CompletionPct:           0.0,
					TotalRuntimeDisplay:     "—",
					TotalAttempts:           nil,
					TotalAttemptsDisplay:    "—",
					AttemptCountedSolutions: 0,
					URL:                     "/years/2026",
				},
			},
		}

		raw, err := r.RenderOverview(summary)
		if err != nil {
			t.Fatalf("RenderOverview() error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for _, want := range []string{
			"Total Attempts",
			"412 attempts",
			"First-Try Rate",
			"94.2%",
			"Attempts",
			"54 attempts",
			"1 attempt",
		} {
			if !strings.Contains(html, want) {
				t.Errorf("overview HTML missing %q", want)
			}
		}

		idx2026 := strings.Index(html, `href="/years/2026"`)
		if idx2026 < 0 {
			t.Fatal("overview HTML missing 2026 year card")
		}
		cardEnd := strings.Index(html[idx2026:], "</a>")
		if cardEnd < 0 {
			t.Fatal("overview HTML missing closing </a> for 2026 year card")
		}
		card2026 := html[idx2026 : idx2026+cardEnd]
		if !strings.Contains(card2026, "Attempts") || !strings.Contains(card2026, "—") {
			t.Errorf("2026 year card missing Attempts em-dash fallback: %s", card2026)
		}
	})

	t.Run("zero_counted", func(t *testing.T) {
		summary := SummaryView{
			Overall: OverallSummaryView{
				TotalRuntimeDisplay:     "—",
				TotalAttemptsDisplay:    "—",
				FirstTryDisplay:         "—",
				AttemptCountedSolutions: 0,
			},
		}

		raw, err := r.RenderOverview(summary)
		if err != nil {
			t.Fatalf("RenderOverview() zero_counted error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		bodyHTML := html
		if idx := strings.Index(html, "</style>"); idx >= 0 {
			bodyHTML = html[idx:]
		}
		for _, label := range []string{"Total Attempts", "First-Try Rate"} {
			idx := strings.Index(bodyHTML, label)
			if idx < 0 {
				t.Fatalf("zero-counted overview HTML missing label %q", label)
			}
			blockEnd := strings.Index(bodyHTML[idx:], "</div>")
			if blockEnd < 0 {
				t.Fatalf("missing closing div after %q", label)
			}
			block := bodyHTML[idx : idx+blockEnd]
			if !strings.Contains(block, `<span class="stat-value mono">—</span>`) {
				t.Errorf("%s stat block did not render fallback em-dash: %s", label, block)
			}
		}
		if strings.Contains(bodyHTML, "attempts") || strings.Contains(bodyHTML, "NaN") {
			t.Errorf("zero-counted overview HTML should not contain 'attempts' or 'NaN'")
		}
	})
}

func TestRenderYear_Attempts(t *testing.T) {
	r := DefaultRenderer()
	nav := NavMeta{ControllerVersion: "v2.0.0", SolverVersion: "v1.0.0"}

	t.Run("populated_and_edge_cases", func(t *testing.T) {
		yv := YearView{
			Year:          2015,
			DaysInYear:    3,
			StarsEarned:   4,
			MaxStars:      50,
			CompletionPct: 8.0,
			RuntimeStats: RuntimeStatsView{
				TotalDisplay:   "1.5ms",
				SlowestDisplay: "1.0ms",
				AverageDisplay: "500µs",
				MedianDisplay:  "500µs",
			},
			AttemptStats: AttemptStatsView{
				TotalAttempts:    testInt64Ptr(4),
				TotalDisplay:     "4 attempts",
				AverageAttempts:  testFloat64Ptr(2.0),
				AverageDisplay:   "2.00",
				FirstTryCount:    1,
				FirstTryPct:      testFloat64Ptr(50.0),
				FirstTryDisplay:  "50.0%",
				CountedSolutions: 2,
			},
			Days: []DayView{
				{
					Day: 1,
					Part1: PartView{
						Part:            1,
						Status:          PartStatusSolved,
						DurationUs:      testInt64Ptr(500),
						DurationDisplay: "500µs",
						Attempts:        testInt32Ptr(1),
						AttemptsDisplay: "1 attempt",
						Tier:            RuntimeTierFast,
					},
					Part2: PartView{
						Part:            2,
						Status:          PartStatusSolved,
						DurationUs:      testInt64Ptr(1000),
						DurationDisplay: "1.0ms",
						Attempts:        testInt32Ptr(3),
						AttemptsDisplay: "3 attempts",
						Tier:            RuntimeTierMedium,
					},
				},
				{
					Day: 2,
					Part1: PartView{
						Part:            1,
						Status:          PartStatusSolved,
						DurationDisplay: "—",
						Attempts:        nil,
						AttemptsDisplay: "—",
					},
					Part2: PartView{
						Part:            2,
						Status:          PartStatusUnsolved,
						DurationDisplay: "—",
						Attempts:        nil,
						AttemptsDisplay: "—",
					},
				},
				{
					Day: 25,
					Part1: PartView{
						Part:            1,
						Status:          PartStatusUnsolved,
						DurationDisplay: "—",
						Attempts:        nil,
						AttemptsDisplay: "—",
					},
					Part2: PartView{
						Part:            2,
						Status:          PartStatusAutoClaimed,
						DurationDisplay: "—",
						Attempts:        nil,
						AttemptsDisplay: "—",
					},
				},
			},
		}

		raw, err := r.RenderYear(yv, nav)
		if err != nil {
			t.Fatalf("RenderYear() error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		for _, want := range []string{
			"Total Attempts",
			"4 attempts",
			"Average Attempts",
			"2.00",
			`<span class="badge badge-attempts mono">1 attempt</span>`,
			`<span class="badge badge-attempts mono">3 attempts</span>`,
			`<span class="badge badge-attempts mono">—</span>`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("year HTML missing %q", want)
			}
		}
	})

	t.Run("zero_counted", func(t *testing.T) {
		yv := YearView{
			Year:       2026,
			DaysInYear: 1,
			MaxStars:   24,
			RuntimeStats: RuntimeStatsView{
				TotalDisplay:   "—",
				SlowestDisplay: "—",
				AverageDisplay: "—",
				MedianDisplay:  "—",
			},
			AttemptStats: AttemptStatsView{
				TotalDisplay:     "—",
				AverageDisplay:   "—",
				FirstTryDisplay:  "—",
				CountedSolutions: 0,
			},
			Days: []DayView{
				{
					Day:   1,
					Part1: PartView{Part: 1, Status: PartStatusUnsolved, DurationDisplay: "—", AttemptsDisplay: "—"},
					Part2: PartView{Part: 2, Status: PartStatusUnsolved, DurationDisplay: "—", AttemptsDisplay: "—"},
				},
			},
		}

		raw, err := r.RenderYear(yv, nav)
		if err != nil {
			t.Fatalf("RenderYear() zero_counted error: %v", err)
		}
		html := string(raw)
		assertSafeRenderedHTML(t, html)

		bodyHTML := html
		if idx := strings.Index(html, "</style>"); idx >= 0 {
			bodyHTML = html[idx:]
		}
		for _, label := range []string{"Total Attempts", "Average Attempts"} {
			idx := strings.Index(bodyHTML, label)
			if idx < 0 {
				t.Fatalf("zero-counted year HTML missing label %q", label)
			}
			blockEnd := strings.Index(bodyHTML[idx:], "</div>")
			if blockEnd < 0 {
				t.Fatalf("missing closing div after %q", label)
			}
			block := bodyHTML[idx : idx+blockEnd]
			if !strings.Contains(block, `<span class="runtime-value">—</span>`) {
				t.Errorf("%s stat pill did not render fallback em-dash: %s", label, block)
			}
		}
		if strings.Contains(bodyHTML, " attempts") || strings.Contains(bodyHTML, "1 attempt") || strings.Contains(bodyHTML, "0 attempt") {
			t.Errorf("zero-counted year HTML body should not contain numeric attempt text")
		}
	})
}

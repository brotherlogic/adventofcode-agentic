package web

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// Part completion statuses ordered by deterministic precedence.
const (
	PartStatusAutoClaimed = "auto_claimed"
	PartStatusSolved      = "solved"
	PartStatusActive      = "active"
	PartStatusStuck       = "stuck"
	PartStatusUnreleased  = "unreleased"
	PartStatusUnsolved    = "unsolved"
)

// Relative runtime tier labels for year drill-down duration bars.
const (
	RuntimeTierFast   = "fast"
	RuntimeTierMedium = "medium"
	RuntimeTierSlow   = "slow"
)

// VaultSnapshotProvider reads lock-safe, credential-free vault dashboard state.
type VaultSnapshotProvider interface {
	DashboardSnapshot() vault.DashboardSnapshot
}

// ReconcilerSnapshotProvider reads lock-safe, answer-free reconciler dashboard state.
type ReconcilerSnapshotProvider interface {
	DashboardSnapshot() reconciler.DashboardSnapshot
}

// SolverSnapshotProvider reads lock-safe Super Solver registration state.
type SolverSnapshotProvider interface {
	Status() state.Snapshot
}

// Config configures the dashboard view-model Builder.
type Config struct {
	Vault                  VaultSnapshotProvider
	Reconciler             ReconcilerSnapshotProvider
	Solver                 SolverSnapshotProvider
	ControllerBuildVersion string
	GitHubOwner            string
	GitHubRepo             string
	Now                    func() time.Time
}

// Builder assembles overview and per-year dashboard DTOs from atomic snapshots.
type Builder struct {
	cfg Config
}

// NewBuilder constructs a Builder, defaulting Now to time.Now if nil.
func NewBuilder(cfg Config) *Builder {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	cfg.GitHubOwner = strings.TrimSpace(cfg.GitHubOwner)
	cfg.GitHubRepo = strings.TrimSpace(cfg.GitHubRepo)
	return &Builder{cfg: cfg}
}

// SummaryView is the privacy-safe DTO backing GET / and GET /api/summary.
type SummaryView struct {
	ControllerBuildVersion string             `json:"controller_build_version"`
	Overall                OverallSummaryView `json:"overall"`
	Pipeline               PipelineView       `json:"pipeline"`
	Years                  []YearSummaryView  `json:"years"`
}

// OverallSummaryView summarizes cumulative stars, runtime, and attempts across all years.
type OverallSummaryView struct {
	StarsEarned                int32    `json:"stars_earned"`
	MaxStars                   int32    `json:"max_stars"`
	CompletionPct              float64  `json:"completion_pct"`
	TotalRuntimeUs             *int64   `json:"total_runtime_us"`
	TotalRuntimeDisplay        string   `json:"total_runtime_display"`
	CountedSolutions           int      `json:"counted_solutions"`
	TotalAttempts              *int64   `json:"total_attempts"`
	TotalAttemptsDisplay       string   `json:"total_attempts_display"`
	AttemptCountedSolutions    int      `json:"attempt_counted_solutions"`
	FirstTryCount              int      `json:"first_try_count"`
	FirstTryPct                *float64 `json:"first_try_pct"`
	FirstTryDisplay            string   `json:"first_try_display"`
	PaceSeconds                *int64   `json:"pace_seconds"`
	PaceDisplay                string   `json:"pace_display"`
	PredictedCompletionUnix    *int64   `json:"predicted_completion_unix"`
	PredictedCompletionDisplay string   `json:"predicted_completion_display"`
}

const paceWindowIntervals = 20

// PipelineView summarizes live controller, solver, session, and queue health.
type PipelineView struct {
	ActiveIssue           ActiveIssueView `json:"active_issue"`
	Solver                SolverView      `json:"solver"`
	Session               SessionView     `json:"session"`
	DryRunSubmit          bool            `json:"dry_run_submit"`
	NextSubmitAllowedUnix int64           `json:"next_submit_allowed_unix"`
	StuckCount            int             `json:"stuck_count"`
	LastSyncedUnix        int64           `json:"last_synced_unix"`
}

// ActiveIssueView describes the currently active puzzle-solving issue, if any.
type ActiveIssueView struct {
	HasActive             bool    `json:"has_active"`
	IssueID               int64   `json:"issue_id"`
	IssueURL              string  `json:"issue_url,omitempty"`
	Year                  int32   `json:"year"`
	Day                   int32   `json:"day"`
	Part                  int32   `json:"part"`
	Phase                 string  `json:"phase"`
	OpenedAtUnix          int64   `json:"opened_at_unix"`
	AgeSeconds            float64 `json:"age_seconds"`
	WrongAnswerRetries    int32   `json:"wrong_answer_retries"`
	MaxWrongAnswerRetries int32   `json:"max_wrong_answer_retries"`
	RuntimeRetries        int32   `json:"runtime_retries"`
	MaxRuntimeRetries     int32   `json:"max_runtime_retries"`
	AttemptCycle          int32   `json:"attempt_cycle"`
	LastTestedVersion     string  `json:"last_tested_version"`
	LastDryRunVersion     string  `json:"last_dry_run_version"`
}

// SolverView describes Super Solver registration and heartbeat health.
type SolverView struct {
	Registered          bool    `json:"registered"`
	Healthy             bool    `json:"healthy"`
	Status              string  `json:"status"`
	BuildVersion        string  `json:"build_version"`
	LastHeartbeatUnix   int64   `json:"last_heartbeat_unix"`
	HeartbeatAgeSeconds float64 `json:"heartbeat_age_seconds"`
	CapabilityCount     int     `json:"capability_count"`
}

// SessionView describes the AoC session status without exposing the cookie token.
type SessionView struct {
	State         string `json:"state"`
	AlertIssueID  int64  `json:"alert_issue_id"`
	AlertIssueURL string `json:"alert_issue_url,omitempty"`
	UpdatedAtUnix int64  `json:"updated_at_unix"`
}

// YearSummaryView summarizes a single AoC year for the overview grid.
type YearSummaryView struct {
	Year                    int32   `json:"year"`
	DaysInYear              int32   `json:"days_in_year"`
	StarsEarned             int32   `json:"stars_earned"`
	MaxStars                int32   `json:"max_stars"`
	CompletionPct           float64 `json:"completion_pct"`
	SolvedCount             int32   `json:"solved_count"`
	ActiveCount             int32   `json:"active_count"`
	StuckCount              int32   `json:"stuck_count"`
	TotalRuntimeUs          *int64  `json:"total_runtime_us"`
	TotalRuntimeDisplay     string  `json:"total_runtime_display"`
	CountedSolutions        int     `json:"counted_solutions"`
	TotalAttempts           *int64  `json:"total_attempts"`
	TotalAttemptsDisplay    string  `json:"total_attempts_display"`
	AttemptCountedSolutions int     `json:"attempt_counted_solutions"`
	URL                     string  `json:"url"`
}

// YearView is the privacy-safe DTO backing GET /years/{year} and GET /api/years/{year}.
type YearView struct {
	Year          int32            `json:"year"`
	DaysInYear    int32            `json:"days_in_year"`
	StarsEarned   int32            `json:"stars_earned"`
	MaxStars      int32            `json:"max_stars"`
	CompletionPct float64          `json:"completion_pct"`
	StuckCount    int32            `json:"stuck_count"`
	PrevYear      *int32           `json:"prev_year,omitempty"`
	NextYear      *int32           `json:"next_year,omitempty"`
	RuntimeStats  RuntimeStatsView `json:"runtime_stats"`
	AttemptStats  AttemptStatsView `json:"attempt_stats"`
	Days          []DayView        `json:"days"`
}

// AttemptStatsView holds aggregate AoC submission attempt metrics for a year.
type AttemptStatsView struct {
	TotalAttempts    *int64   `json:"total_attempts"`
	TotalDisplay     string   `json:"total_display"`
	AverageAttempts  *float64 `json:"average_attempts"`
	AverageDisplay   string   `json:"average_display"`
	FirstTryCount    int      `json:"first_try_count"`
	FirstTryPct      *float64 `json:"first_try_pct"`
	FirstTryDisplay  string   `json:"first_try_display"`
	CountedSolutions int      `json:"counted_solutions"`
}

// RuntimeStatsView holds aggregate microsecond timing metrics for a year.
type RuntimeStatsView struct {
	TotalUs          *int64 `json:"total_us"`
	TotalDisplay     string `json:"total_display"`
	SlowestUs        *int64 `json:"slowest_us"`
	SlowestDisplay   string `json:"slowest_display"`
	AverageUs        *int64 `json:"average_us"`
	AverageDisplay   string `json:"average_display"`
	MedianUs         *int64 `json:"median_us"`
	MedianDisplay    string `json:"median_display"`
	CountedSolutions int    `json:"counted_solutions"`
}

// DayView holds the independent Part 1 and Part 2 state for one day.
type DayView struct {
	Day   int32    `json:"day"`
	Part1 PartView `json:"part1"`
	Part2 PartView `json:"part2"`
}

// PartView describes one puzzle part's status, runtime, attempts, metadata, and links.
type PartView struct {
	Part            int32   `json:"part"`
	Status          string  `json:"status"`
	DurationUs      *int64  `json:"duration_us"`
	DurationDisplay string  `json:"duration_display"`
	Attempts        *int32  `json:"attempts"`
	AttemptsDisplay string  `json:"attempts_display"`
	BarPct          float64 `json:"bar_pct"`
	Tier            string  `json:"tier"`
	BuildVersion    string  `json:"build_version,omitempty"`
	SolvedAtUnix    int64   `json:"solved_at_unix,omitempty"`
	Phase           string  `json:"phase,omitempty"`
	IssueID         int64   `json:"issue_id,omitempty"`
	IssueURL        string  `json:"issue_url,omitempty"`
	FailureReason   string  `json:"failure_reason,omitempty"`
	ParkedAtUnix    int64   `json:"parked_at_unix,omitempty"`
	SourceURL       string  `json:"source_url,omitempty"`
}

type capturedState struct {
	now         time.Time
	latestYear  int32
	vault       vault.DashboardSnapshot
	reconciler  reconciler.DashboardSnapshot
	solver      state.Snapshot
	activeKey   string
	stuckByKey  map[string]*pb.StuckEntry
	stuckCount  int
	capSet      map[string]bool
}

func (b *Builder) captureState() capturedState {
	now := b.cfg.Now()
	latestYear := puzzle.LatestEligibleYear(now)

	var vSnap vault.DashboardSnapshot
	if b.cfg.Vault != nil {
		vSnap = b.cfg.Vault.DashboardSnapshot()
	}

	var rSnap reconciler.DashboardSnapshot
	if b.cfg.Reconciler != nil {
		rSnap = b.cfg.Reconciler.DashboardSnapshot()
	}

	var sSnap state.Snapshot
	if b.cfg.Solver != nil {
		sSnap = b.cfg.Solver.Status()
	}

	var activeKey string
	if ai := rSnap.ActiveIssue; ai != nil && ai.GetHasActive() {
		p := ai.GetPuzzle()
		if p != nil && puzzle.ValidateAoCKey(p.GetYear(), p.GetDay(), p.GetPart()) == nil {
			activeKey = puzzle.KeyString(p.GetYear(), p.GetDay(), p.GetPart())
		}
	}

	stuckByKey := make(map[string]*pb.StuckEntry, len(vSnap.StuckEntries))
	for _, entry := range vSnap.StuckEntries {
		if entry == nil || entry.GetPuzzle() == nil {
			continue
		}
		p := entry.GetPuzzle()
		if puzzle.ValidateAoCKey(p.GetYear(), p.GetDay(), p.GetPart()) != nil {
			continue
		}
		k := puzzle.KeyString(p.GetYear(), p.GetDay(), p.GetPart())
		stuckByKey[k] = entry
	}

	capSet := make(map[string]bool, len(sSnap.Capabilities))
	for _, k := range sSnap.Capabilities {
		if k == nil || puzzle.ValidateAoCKey(k.GetYear(), k.GetDay(), k.GetPart()) != nil {
			continue
		}
		capSet[puzzle.KeyString(k.GetYear(), k.GetDay(), k.GetPart())] = true
	}

	return capturedState{
		now:        now,
		latestYear: latestYear,
		vault:      vSnap,
		reconciler: rSnap,
		solver:     sSnap,
		activeKey:  activeKey,
		stuckByKey: stuckByKey,
		stuckCount: len(stuckByKey),
		capSet:     capSet,
	}
}

// BuildSummary builds the complete overview DTO from a single snapshot pass.
func (b *Builder) BuildSummary() SummaryView {
	cs := b.captureState()

	yearCount := max(0, int(cs.latestYear-puzzle.FirstAoCYear+1))
	years := make([]YearSummaryView, 0, yearCount)

	var totalStars, totalMaxStars int32
	var totalRuntimeUs int64
	var totalCounted int
	var totalAttempts int64
	var totalAttemptCounted, totalFirstTry int
	var solvedTimestamps []int64

	for year := puzzle.FirstAoCYear; year <= cs.latestYear; year++ {
		yv := b.buildYearFromState(cs, year)
		var solvedCount, activeCount int32
		for _, d := range yv.Days {
			for _, p := range [2]PartView{d.Part1, d.Part2} {
				switch p.Status {
				case PartStatusSolved, PartStatusAutoClaimed:
					solvedCount++
					if p.SolvedAtUnix > 0 {
						solvedTimestamps = append(solvedTimestamps, p.SolvedAtUnix)
					}
				case PartStatusActive:
					activeCount++
				}
			}
		}

		totalStars += yv.StarsEarned
		totalMaxStars += yv.MaxStars
		if yv.RuntimeStats.CountedSolutions > 0 && yv.RuntimeStats.TotalUs != nil {
			totalRuntimeUs += *yv.RuntimeStats.TotalUs
			totalCounted += yv.RuntimeStats.CountedSolutions
		}
		if yv.AttemptStats.CountedSolutions > 0 && yv.AttemptStats.TotalAttempts != nil {
			totalAttempts += *yv.AttemptStats.TotalAttempts
			totalAttemptCounted += yv.AttemptStats.CountedSolutions
			totalFirstTry += yv.AttemptStats.FirstTryCount
		}

		years = append(years, YearSummaryView{
			Year:                    yv.Year,
			DaysInYear:              yv.DaysInYear,
			StarsEarned:             yv.StarsEarned,
			MaxStars:                yv.MaxStars,
			CompletionPct:           yv.CompletionPct,
			SolvedCount:             solvedCount,
			ActiveCount:             activeCount,
			StuckCount:              yv.StuckCount,
			TotalRuntimeUs:          yv.RuntimeStats.TotalUs,
			TotalRuntimeDisplay:     yv.RuntimeStats.TotalDisplay,
			CountedSolutions:        yv.RuntimeStats.CountedSolutions,
			TotalAttempts:           yv.AttemptStats.TotalAttempts,
			TotalAttemptsDisplay:    yv.AttemptStats.TotalDisplay,
			AttemptCountedSolutions: yv.AttemptStats.CountedSolutions,
			URL:                     fmt.Sprintf("/years/%d", year),
		})
	}

	var overallPct float64
	if totalMaxStars > 0 {
		overallPct = (float64(totalStars) / float64(totalMaxStars)) * 100.0
	}

	remainingStars := max(int32(0), totalMaxStars-totalStars)
	paceSec, paceDisplay, predUnix, predDisplay := computePaceAndPrediction(solvedTimestamps, totalMaxStars, remainingStars, cs.now)

	overall := OverallSummaryView{
		StarsEarned:                totalStars,
		MaxStars:                   totalMaxStars,
		CompletionPct:              overallPct,
		TotalRuntimeDisplay:        "—",
		CountedSolutions:           totalCounted,
		TotalAttemptsDisplay:       "—",
		AttemptCountedSolutions:    totalAttemptCounted,
		FirstTryCount:              totalFirstTry,
		FirstTryDisplay:            "—",
		PaceSeconds:                paceSec,
		PaceDisplay:                paceDisplay,
		PredictedCompletionUnix:    predUnix,
		PredictedCompletionDisplay: predDisplay,
	}
	if totalCounted > 0 {
		overall.TotalRuntimeUs = int64Ptr(totalRuntimeUs)
		overall.TotalRuntimeDisplay = FormatDurationUs(totalRuntimeUs)
	}
	if totalAttemptCounted > 0 {
		overall.TotalAttempts = int64Ptr(totalAttempts)
		overall.TotalAttemptsDisplay = FormatAttempts(totalAttempts)
		pct := (float64(totalFirstTry) / float64(totalAttemptCounted)) * 100.0
		overall.FirstTryPct = float64Ptr(pct)
		overall.FirstTryDisplay = FormatFirstTryPct(pct)
	}

	return SummaryView{
		ControllerBuildVersion: b.cfg.ControllerBuildVersion,
		Overall:                overall,
		Pipeline:               b.buildPipelineView(cs),
		Years:                  years,
	}
}

// computePaceAndPrediction computes the rolling-average per-star pace across up
// to the last paceWindowIntervals completion intervals and projects the full
// completion date forward from now.
func computePaceAndPrediction(solvedTimestamps []int64, totalMaxStars, remainingStars int32, now time.Time) (*int64, string, *int64, string) {
	if remainingStars < 0 {
		remainingStars = 0
	}

	paceDisplay := "—"
	predDisplay := "—"
	var paceSec *int64
	var predUnix *int64

	ts := make([]int64, 0, len(solvedTimestamps))
	for _, t := range solvedTimestamps {
		if t > 0 {
			ts = append(ts, t)
		}
	}
	slices.Sort(ts)

	var paceFloat float64
	var validPace bool
	if m := len(ts); m >= 2 {
		intervals := m - 1
		startIdx := 0
		if m >= paceWindowIntervals+1 {
			intervals = paceWindowIntervals
			startIdx = m - 1 - paceWindowIntervals
		}
		if span := ts[m-1] - ts[startIdx]; span > 0 {
			paceFloat = float64(span) / float64(intervals)
			if !math.IsNaN(paceFloat) && !math.IsInf(paceFloat, 0) && paceFloat > 0 {
				validPace = true
				paceDisplay = FormatPace(paceFloat)
				if paceFloat < float64(math.MaxInt64) {
					paceSec = int64Ptr(max(int64(1), int64(math.Round(paceFloat))))
				}
			}
		}
	}

	switch {
	case totalMaxStars > 0 && remainingStars == 0:
		predDisplay = "Complete"
	case remainingStars > 0 && validPace:
		nowUnix := now.Unix()
		// Project in float64 seconds to avoid time.Duration's ~292-year cap and overflow.
		projectedFloat := float64(nowUnix) + math.Ceil(float64(remainingStars)*paceFloat)
		if !math.IsNaN(projectedFloat) && !math.IsInf(projectedFloat, 0) &&
			projectedFloat >= float64(nowUnix) && projectedFloat <= float64(maxPredictedUnix) {
			proj := int64(projectedFloat)
			if proj > 0 {
				predUnix = int64Ptr(proj)
				predDisplay = FormatUnixPacificDate(proj)
			}
		}
	}

	return paceSec, paceDisplay, predUnix, predDisplay
}

// BuildYear builds the drill-down DTO for year, returning false when year is
// before 2015 or newer than puzzle.LatestEligibleYear(now).
func (b *Builder) BuildYear(year int32) (YearView, bool) {
	cs := b.captureState()
	if year < puzzle.FirstAoCYear || year > cs.latestYear {
		return YearView{}, false
	}
	return b.buildYearFromState(cs, year), true
}

func (b *Builder) buildYearFromState(cs capturedState, year int32) YearView {
	daysInYear := puzzle.DaysInYear(year)
	maxStars := puzzle.MaxStarsInYear(year)
	dayStars := cs.vault.Calendars[year].DayStars

	days := make([]DayView, 0, daysInYear)
	samples := make([]int64, 0, daysInYear*2)
	attemptSamples := make([]int32, 0, daysInYear*2)

	var starsEarned, stuckCount int32
	for day := int32(1); day <= daysInYear; day++ {
		p1 := b.buildPartView(cs, year, day, 1, dayStars[day])
		p2 := b.buildPartView(cs, year, day, 2, dayStars[day])

		for _, p := range [2]PartView{p1, p2} {
			if p.Status == PartStatusSolved || p.Status == PartStatusAutoClaimed {
				starsEarned++
			} else if p.Status == PartStatusStuck {
				stuckCount++
			}
			if p.DurationUs != nil {
				samples = append(samples, *p.DurationUs)
			}
			if p.Attempts != nil {
				attemptSamples = append(attemptSamples, *p.Attempts)
			}
		}

		days = append(days, DayView{
			Day:   day,
			Part1: p1,
			Part2: p2,
		})
	}

	stats := computeRuntimeStats(samples)
	attemptStats := computeAttemptStats(attemptSamples)
	var slowestUs int64
	if stats.SlowestUs != nil {
		slowestUs = *stats.SlowestUs
	}
	for i := range days {
		if days[i].Part1.DurationUs != nil {
			days[i].Part1.BarPct, days[i].Part1.Tier = computeRelativeBar(*days[i].Part1.DurationUs, slowestUs)
		}
		if days[i].Part2.DurationUs != nil {
			days[i].Part2.BarPct, days[i].Part2.Tier = computeRelativeBar(*days[i].Part2.DurationUs, slowestUs)
		}
	}

	var prevYear, nextYear *int32
	if year > puzzle.FirstAoCYear {
		py := year - 1
		prevYear = &py
	}
	if year < cs.latestYear {
		ny := year + 1
		nextYear = &ny
	}

	var pct float64
	if maxStars > 0 {
		pct = (float64(starsEarned) / float64(maxStars)) * 100.0
	}

	return YearView{
		Year:          year,
		DaysInYear:    daysInYear,
		StarsEarned:   starsEarned,
		MaxStars:      maxStars,
		CompletionPct: pct,
		StuckCount:    stuckCount,
		PrevYear:      prevYear,
		NextYear:      nextYear,
		RuntimeStats:  stats,
		AttemptStats:  attemptStats,
		Days:          days,
	}
}

func (b *Builder) buildPartView(cs capturedState, year, day, part, calDayStars int32) PartView {
	keyStr := puzzle.KeyString(year, day, part)
	sol, hasSol := cs.reconciler.Solutions[keyStr]
	solvedInCal := calDayStars >= part
	autoClaimed := IsAutoClaimBuildVersion(sol.BuildVersion)

	pv := PartView{
		Part:            part,
		DurationDisplay: "—",
		AttemptsDisplay: "—",
		Tier:            RuntimeTierFast,
	}
	if cs.capSet[keyStr] || (hasSol && !autoClaimed) {
		pv.SourceURL = b.solverSourceURL(year, day)
	}

	switch {
	case (solvedInCal || hasSol) && autoClaimed:
		pv.Status = PartStatusAutoClaimed
		pv.DurationDisplay = "auto-claimed"
		pv.DurationUs = int64Ptr(0)
		pv.BuildVersion = sol.BuildVersion
		pv.SolvedAtUnix = sol.SolvedAtUnix

	case solvedInCal || hasSol:
		pv.Status = PartStatusSolved
		if hasSol {
			pv.BuildVersion = sol.BuildVersion
			pv.SolvedAtUnix = sol.SolvedAtUnix
			if sol.Attempts > 0 {
				pv.Attempts = int32Ptr(sol.Attempts)
				pv.AttemptsDisplay = FormatAttempts(int64(sol.Attempts))
			}
			switch {
			case sol.DurationUs > 0:
				pv.DurationUs = int64Ptr(sol.DurationUs)
				pv.DurationDisplay = FormatDurationUs(sol.DurationUs)
			case sol.DurationMs > 0:
				pv.DurationUs = int64Ptr(sol.DurationMs * 1000)
				pv.DurationDisplay = FormatLegacyDurationMs(sol.DurationMs)
			default:
				pv.DurationUs = int64Ptr(1000)
				pv.DurationDisplay = "<1ms"
			}
		}

	case cs.activeKey == keyStr:
		ai := cs.reconciler.ActiveIssue
		pv.Status = PartStatusActive
		pv.Phase = formatActiveIssuePhase(ai.GetPhase())
		pv.IssueID = ai.GetIssueId()
		pv.IssueURL = b.issueURL(ai.GetIssueId())

	case cs.stuckByKey[keyStr] != nil:
		st := cs.stuckByKey[keyStr]
		pv.Status = PartStatusStuck
		pv.IssueID = st.GetIssueId()
		pv.IssueURL = b.issueURL(st.GetIssueId())
		pv.FailureReason = st.GetReason()
		pv.ParkedAtUnix = st.GetParkedAtUnix()

	case !puzzle.IsEligibleAt(year, day, cs.now):
		pv.Status = PartStatusUnreleased

	default:
		pv.Status = PartStatusUnsolved
	}

	return pv
}

func (b *Builder) buildPipelineView(cs capturedState) PipelineView {
	var active ActiveIssueView
	if ai := cs.reconciler.ActiveIssue; ai != nil && ai.GetHasActive() {
		p := ai.GetPuzzle()
		active = ActiveIssueView{
			HasActive:             true,
			IssueID:               ai.GetIssueId(),
			IssueURL:              b.issueURL(ai.GetIssueId()),
			Year:                  p.GetYear(),
			Day:                   p.GetDay(),
			Part:                  p.GetPart(),
			Phase:                 formatActiveIssuePhase(ai.GetPhase()),
			OpenedAtUnix:          ai.GetOpenedAtUnix(),
			AgeSeconds:            ai.GetAgeSeconds(),
			WrongAnswerRetries:    ai.GetWrongAnswerRetries(),
			MaxWrongAnswerRetries: ai.GetMaxWrongAnswerRetries(),
			RuntimeRetries:        ai.GetRuntimeRetries(),
			MaxRuntimeRetries:     ai.GetMaxRuntimeRetries(),
			AttemptCycle:          ai.GetAttemptCycle(),
			LastTestedVersion:     ai.GetLastTestedVersion(),
			LastDryRunVersion:     ai.GetLastDryRunVersion(),
		}
	}

	solverStatus := "unregistered"
	if cs.solver.Registered {
		if cs.solver.Healthy {
			solverStatus = "healthy"
		} else {
			solverStatus = "unhealthy"
		}
	}
	var lastHeartbeatUnix int64
	if cs.solver.Registered && !cs.solver.LastSeen.IsZero() {
		lastHeartbeatUnix = cs.solver.LastSeen.Unix()
	}

	solver := SolverView{
		Registered:          cs.solver.Registered,
		Healthy:             cs.solver.Healthy,
		Status:              solverStatus,
		BuildVersion:        cs.solver.BuildVersion,
		LastHeartbeatUnix:   lastHeartbeatUnix,
		HeartbeatAgeSeconds: cs.solver.HeartbeatAge.Seconds(),
		CapabilityCount:     len(cs.capSet),
	}

	session := SessionView{
		State: formatSessionState(cs.vault.Session.GetState()),
	}
	if cs.vault.Session != nil {
		session.AlertIssueID = cs.vault.Session.GetAlertIssueId()
		session.AlertIssueURL = b.issueURL(session.AlertIssueID)
		session.UpdatedAtUnix = cs.vault.Session.GetUpdatedAtUnix()
	}

	return PipelineView{
		ActiveIssue:           active,
		Solver:                solver,
		Session:               session,
		DryRunSubmit:          cs.reconciler.DryRunSubmit,
		NextSubmitAllowedUnix: cs.reconciler.NextSubmitAllowedUnix,
		StuckCount:            cs.stuckCount,
		LastSyncedUnix:        cs.vault.LastSyncedUnix,
	}
}

func (b *Builder) issueURL(issueID int64) string {
	if issueID <= 0 || b.cfg.GitHubOwner == "" || b.cfg.GitHubRepo == "" {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/%s/issues/%d", b.cfg.GitHubOwner, b.cfg.GitHubRepo, issueID)
}

func (b *Builder) solverSourceURL(year, day int32) string {
	if b.cfg.GitHubOwner == "" || b.cfg.GitHubRepo == "" {
		return ""
	}
	return fmt.Sprintf("https://github.com/%s/%s/blob/main/solver/puzzles/y%04d/day%02d.go", b.cfg.GitHubOwner, b.cfg.GitHubRepo, year, day)
}

func formatSessionState(st pb.SessionState) string {
	switch st {
	case pb.SessionState_SESSION_STATE_VALID:
		return "valid"
	case pb.SessionState_SESSION_STATE_EXPIRED:
		return "expired"
	default:
		return "unconfigured"
	}
}

func formatActiveIssuePhase(phase pb.ActiveIssuePhase) string {
	switch phase {
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING:
		return "coding"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_FOR_DEPLOY:
		return "waiting_for_deploy"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_WAITING_COOLDOWN:
		return "waiting_cooldown"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING:
		return "validating"
	case pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_MANUAL_FOLLOWUP:
		return "manual_followup"
	default:
		return "unknown"
	}
}

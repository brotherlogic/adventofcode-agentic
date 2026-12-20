package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func mustMarshalProto(t *testing.T, msg proto.Message) []byte {
	t.Helper()
	b, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal(%T): %v", msg, err)
	}
	return b
}

func TestEndToEndPrivacyCanaries(t *testing.T) {
	const (
		canaryCookie = "CANARY_AOC_SESSION_COOKIE_TOKEN_9F2A"
		canaryProse  = "CANARY_PUZZLE_PROSE_BODY_7B4E"
		canaryInput  = "CANARY_RAW_PUZZLE_INPUT_LINES_3C8D"
		canaryAnswer         = "CANARY_VERIFIED_SOLUTION_ANSWER_6E1F"
		canaryRejectedAnswer = "CANARY_REJECTED_ATTEMPT_ANSWER_4D9C"
	)

	now := time.Date(2025, time.December, 15, 18, 0, 0, 0, time.UTC)
	fixedNow := func() time.Time { return now }
	ctx := context.Background()

	mem := store.NewMemoryStore()

	if err := mem.Write(ctx, vault.KeyAuthCookie, mustMarshalProto(t, &pb.StoredCookieState{
		State:         pb.SessionState_SESSION_STATE_VALID,
		Session:       canaryCookie,
		UpdatedAtUnix: now.Unix(),
	})); err != nil {
		t.Fatalf("write auth cookie: %v", err)
	}
	if err := mem.Write(ctx, vault.KeyCalendar(2015), mustMarshalProto(t, &pb.StoredStarCalendar{
		Year:           2015,
		DayStars:       map[int32]int32{1: 2, 2: 1},
		TotalStars:     3,
		LastSyncedUnix: now.Unix(),
	})); err != nil {
		t.Fatalf("write calendar: %v", err)
	}
	if err := mem.Write(ctx, vault.KeyStuck, mustMarshalProto(t, &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			"2015-3-1": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
				Reason:       "wrong answer limit",
				IssueId:      77,
				ParkedAtUnix: now.Unix(),
			},
		},
	})); err != nil {
		t.Fatalf("write stuck map: %v", err)
	}
	if err := mem.Write(ctx, vault.KeySpec(2015, 1, 1), []byte(canaryProse)); err != nil {
		t.Fatalf("write puzzle spec: %v", err)
	}
	if err := mem.Write(ctx, vault.KeyInput(2015, 1), []byte(canaryInput)); err != nil {
		t.Fatalf("write puzzle input: %v", err)
	}
	if err := mem.Write(ctx, vault.KeySolutions, mustMarshalProto(t, &pb.StoredSolutionsMap{
		Entries: map[string]*pb.VerifiedSolution{
			"2015-1-1": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				Answer:       canaryAnswer,
				SolvedAtUnix: now.Unix(),
				BuildVersion: "v1.2.3",
				DurationMs:   5,
				DurationUs:   5123,
				Attempts:     1,
			},
			"2015-1-2": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
				Answer:       canaryAnswer,
				SolvedAtUnix: now.Add(-1 * time.Hour).Unix(),
				BuildVersion: "v1.2.3",
				DurationMs:   3,
				DurationUs:   3100,
				Attempts:     3,
			},
		},
	})); err != nil {
		t.Fatalf("write solutions map: %v", err)
	}
	if err := mem.Write(ctx, vault.KeyActiveIssue, mustMarshalProto(t, &pb.StoredActiveIssue{
		IssueId:      88,
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2},
		Phase:        pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		OpenedAtUnix: now.Add(-10 * time.Minute).Unix(),
	})); err != nil {
		t.Fatalf("write active issue: %v", err)
	}
	if err := mem.Write(ctx, vault.KeyAttempts(2015, 2, 2), mustMarshalProto(t, &pb.StoredPuzzleAttempts{
		Puzzle:          &pb.PuzzleKey{Year: 2015, Day: 2, Part: 2},
		IssueId:         88,
		Cycle:           2,
		RejectedAnswers: map[string]string{canaryRejectedAnswer: "too_high"},
		UpdatedAtUnix:   now.Unix(),
	})); err != nil {
		t.Fatalf("write puzzle attempts: %v", err)
	}

	vaultMgr := vault.NewManager(mem, nil, nil, fixedNow)
	if err := vaultMgr.Hydrate(ctx); err != nil {
		t.Fatalf("vaultMgr.Hydrate: %v", err)
	}

	// Prove the prose and input canaries are genuinely loaded by vault.Manager.
	gotSpec, _, err := vaultMgr.GetPuzzleSpec(ctx, 2015, 1, 1)
	if err != nil || gotSpec != canaryProse {
		t.Fatalf("vaultMgr.GetPuzzleSpec = (%q, %v), want %q", gotSpec, err, canaryProse)
	}
	gotInput, err := vaultMgr.GetPuzzleInput(ctx, 2015, 1)
	if err != nil || string(gotInput) != canaryInput {
		t.Fatalf("vaultMgr.GetPuzzleInput = (%q, %v), want %q", string(gotInput), err, canaryInput)
	}

	tracker := state.NewTracker(state.DefaultStalenessThreshold, fixedNow)
	tracker.Register("v1.2.3", []*pb.PuzzleKey{{Year: 2015, Day: 1, Part: 1}})

	rec := reconciler.New(reconciler.Deps{
		Store:   mem,
		Vault:   vaultMgr,
		Tracker: tracker,
	}, reconciler.Config{
		Now: fixedNow,
	})
	if err := rec.Hydrate(ctx); err != nil {
		t.Fatalf("rec.Hydrate: %v", err)
	}

	// Prove reconciler.Reconciler hydrated the solution record that held canaryAnswer.
	solSnap := rec.DashboardSnapshot().Solutions["2015-1-1"]
	if solSnap.BuildVersion != "v1.2.3" {
		t.Fatalf("reconciler snapshot solution BuildVersion = %q, want v1.2.3", solSnap.BuildVersion)
	}
	if solSnap.Attempts != 1 {
		t.Fatalf("reconciler snapshot solution Attempts = %d, want 1", solSnap.Attempts)
	}

	h := NewHandler(Config{
		Vault:                  vaultMgr,
		Reconciler:             rec,
		Solver:                 tracker,
		ControllerBuildVersion: "v0.170.0",
		GitHubOwner:            "brotherlogic",
		GitHubRepo:             "adventofcode-agentic",
		Now:                    fixedNow,
	})

	canaries := []struct {
		name  string
		value string
	}{
		{name: "session_cookie", value: canaryCookie},
		{name: "puzzle_prose", value: canaryProse},
		{name: "puzzle_input", value: canaryInput},
		{name: "verified_answer", value: canaryAnswer},
		{name: "rejected_answer", value: canaryRejectedAnswer},
	}

	requests := []struct {
		method     string
		path       string
		wantStatus int
	}{
		{method: http.MethodGet, path: "/", wantStatus: http.StatusOK},
		{method: http.MethodHead, path: "/", wantStatus: http.StatusOK},
		{method: http.MethodGet, path: "/years/2015", wantStatus: http.StatusOK},
		{method: http.MethodHead, path: "/years/2015", wantStatus: http.StatusOK},
		{method: http.MethodGet, path: "/api/summary", wantStatus: http.StatusOK},
		{method: http.MethodHead, path: "/api/summary", wantStatus: http.StatusOK},
		{method: http.MethodGet, path: "/api/years/2015", wantStatus: http.StatusOK},
		{method: http.MethodHead, path: "/api/years/2015", wantStatus: http.StatusOK},
		{method: http.MethodGet, path: "/unknown", wantStatus: http.StatusNotFound},
		{method: http.MethodHead, path: "/unknown", wantStatus: http.StatusNotFound},
		{method: http.MethodGet, path: "/api/unknown", wantStatus: http.StatusNotFound},
		{method: http.MethodHead, path: "/api/unknown", wantStatus: http.StatusNotFound},
		{method: http.MethodPost, path: "/", wantStatus: http.StatusMethodNotAllowed},
		{method: http.MethodPost, path: "/api/summary", wantStatus: http.StatusMethodNotAllowed},
	}

	for _, reqSpec := range requests {
		t.Run(reqSpec.method+"_"+reqSpec.path, func(t *testing.T) {
			req := httptest.NewRequest(reqSpec.method, reqSpec.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != reqSpec.wantStatus {
				t.Fatalf("%s %s status = %d, want %d", reqSpec.method, reqSpec.path, rec.Code, reqSpec.wantStatus)
			}

			body := rec.Body.String()
			bodyLower := strings.ToLower(body)
			for _, c := range canaries {
				if strings.Contains(body, c.value) || strings.Contains(bodyLower, strings.ToLower(c.value)) {
					t.Fatalf("%s %s body leaked %s canary", reqSpec.method, reqSpec.path, c.name)
				}
				for hk, vals := range rec.Header() {
					hkLower := strings.ToLower(hk)
					cLower := strings.ToLower(c.value)
					if strings.Contains(hkLower, cLower) {
						t.Fatalf("%s %s header key %q leaked %s canary", reqSpec.method, reqSpec.path, hk, c.name)
					}
					for _, hv := range vals {
						if strings.Contains(hv, c.value) || strings.Contains(strings.ToLower(hv), cLower) {
							t.Fatalf("%s %s header %s=%q leaked %s canary", reqSpec.method, reqSpec.path, hk, hv, c.name)
						}
					}
				}
			}

			if reqSpec.method == http.MethodGet && (reqSpec.path == "/years/2015" || reqSpec.path == "/api/years/2015") {
				if !strings.Contains(body, "v1.2.3") {
					t.Fatalf("GET %s missing expected non-sensitive build_version v1.2.3", reqSpec.path)
				}
			}
			if reqSpec.method == http.MethodGet && reqSpec.path == "/years/2015" {
				for _, want := range []string{
					"Total Attempts",
					"4 attempts",
					"Average Attempts",
					"2.00",
					"1 attempt",
					"3 attempts",
					`<span class="badge badge-attempts mono">—</span>`,
				} {
					if !strings.Contains(body, want) {
						t.Fatalf("GET /years/2015 missing expected attempt marker %q", want)
					}
				}
			}
			if reqSpec.method == http.MethodGet && reqSpec.path == "/" {
				for _, want := range []string{
					"Predicted Completion",
					"Avg Pace (Last 20)",
					`<time datetime="`,
					`<span class="badge badge-cycle">Cycle 2</span>`,
					"Total Attempts",
					"4 attempts",
					"First-Try Rate",
					"50.0%",
				} {
					if !strings.Contains(body, want) {
						t.Fatalf("GET / missing populated pace/prediction/cycle/attempt marker %q", want)
					}
				}
			}
			if reqSpec.method == http.MethodGet && reqSpec.path == "/api/summary" {
				var summary SummaryView
				if err := json.Unmarshal(rec.Body.Bytes(), &summary); err != nil {
					t.Fatalf("decode /api/summary: %v", err)
				}
				if summary.Overall.PaceSeconds == nil || summary.Overall.PredictedCompletionUnix == nil {
					t.Fatalf("/api/summary expected non-nil pace_seconds and predicted_completion_unix, got pace=%v pred=%v",
						summary.Overall.PaceSeconds, summary.Overall.PredictedCompletionUnix)
				}
				if summary.Pipeline.ActiveIssue.AttemptCycle != 2 {
					t.Fatalf("/api/summary active_issue.attempt_cycle = %d, want 2", summary.Pipeline.ActiveIssue.AttemptCycle)
				}
				if summary.Overall.TotalAttempts == nil || *summary.Overall.TotalAttempts != 4 {
					t.Fatalf("/api/summary overall.total_attempts = %v, want 4", summary.Overall.TotalAttempts)
				}
				if summary.Overall.TotalAttemptsDisplay != "4 attempts" {
					t.Fatalf("/api/summary overall.total_attempts_display = %q, want %q", summary.Overall.TotalAttemptsDisplay, "4 attempts")
				}
				if summary.Overall.AttemptCountedSolutions != 2 || summary.Overall.FirstTryCount != 1 {
					t.Fatalf("/api/summary overall attempt counts = (%d, %d), want (2, 1)", summary.Overall.AttemptCountedSolutions, summary.Overall.FirstTryCount)
				}
				if summary.Overall.FirstTryPct == nil || *summary.Overall.FirstTryPct != 50.0 || summary.Overall.FirstTryDisplay != "50.0%" {
					t.Fatalf("/api/summary overall first_try = (%v, %q), want (50.0, %q)", summary.Overall.FirstTryPct, summary.Overall.FirstTryDisplay, "50.0%")
				}
			}
			if reqSpec.method == http.MethodGet && reqSpec.path == "/api/years/2015" {
				var yearView YearView
				if err := json.Unmarshal(rec.Body.Bytes(), &yearView); err != nil {
					t.Fatalf("decode /api/years/2015: %v", err)
				}
				if yearView.AttemptStats.TotalAttempts == nil || *yearView.AttemptStats.TotalAttempts != 4 {
					t.Fatalf("/api/years/2015 attempt_stats.total_attempts = %v, want 4", yearView.AttemptStats.TotalAttempts)
				}
				if yearView.AttemptStats.CountedSolutions != 2 {
					t.Fatalf("/api/years/2015 attempt_stats.counted_solutions = %d, want 2", yearView.AttemptStats.CountedSolutions)
				}
				if yearView.AttemptStats.AverageAttempts == nil || *yearView.AttemptStats.AverageAttempts != 2.0 {
					t.Fatalf("/api/years/2015 attempt_stats.average_attempts = %v, want 2.0", yearView.AttemptStats.AverageAttempts)
				}
				if yearView.Days[0].Part1.Attempts == nil || *yearView.Days[0].Part1.Attempts != 1 || yearView.Days[0].Part1.AttemptsDisplay != "1 attempt" {
					t.Fatalf("/api/years/2015 day1 part1 attempts = (%v, %q), want (1, %q)",
						yearView.Days[0].Part1.Attempts, yearView.Days[0].Part1.AttemptsDisplay, "1 attempt")
				}
				if yearView.Days[0].Part2.Attempts == nil || *yearView.Days[0].Part2.Attempts != 3 || yearView.Days[0].Part2.AttemptsDisplay != "3 attempts" {
					t.Fatalf("/api/years/2015 day1 part2 attempts = (%v, %q), want (3, %q)",
						yearView.Days[0].Part2.Attempts, yearView.Days[0].Part2.AttemptsDisplay, "3 attempts")
				}
				if yearView.Days[1].Part1.Attempts != nil || yearView.Days[1].Part2.Attempts != nil || yearView.Days[2].Part1.Attempts != nil {
					t.Fatalf("/api/years/2015 expected nil attempts for calendar-only/active/stuck parts, got (%v, %v, %v)",
						yearView.Days[1].Part1.Attempts, yearView.Days[1].Part2.Attempts, yearView.Days[2].Part1.Attempts)
				}
			}
		})
	}
}

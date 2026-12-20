package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/reconciler"
	"github.com/brotherlogic/adventofcode-agentic/controller/state"
	"github.com/brotherlogic/adventofcode-agentic/controller/vault"
	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const wantCSP = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var testFixedNow = time.Date(2025, time.December, 15, 18, 0, 0, 0, time.UTC)

func assertSecurityHeaders(t *testing.T, h http.Header) {
	t.Helper()
	checks := map[string]string{
		"Cache-Control":           "no-store",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Content-Security-Policy": wantCSP,
	}
	for k, want := range checks {
		if got := h.Get(k); got != want {
			t.Errorf("header %s = %q, want %q", k, got, want)
		}
	}
}

func newTestHandlerConfig() Config {
	solvedAt := time.Date(2025, time.December, 10, 12, 0, 0, 0, time.UTC).Unix()
	return Config{
		Vault: stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Session: &pb.SessionStatus{
					State:         pb.SessionState_SESSION_STATE_VALID,
					UpdatedAtUnix: solvedAt,
				},
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2015: {
						Year:           2015,
						DayStars:       map[int32]int32{1: 2},
						TotalStars:     2,
						LastSyncedUnix: solvedAt,
					},
					2025: {
						Year:           2025,
						DayStars:       map[int32]int32{1: 1},
						TotalStars:     1,
						LastSyncedUnix: solvedAt,
					},
				},
				LastSyncedUnix: solvedAt,
			},
		},
		Reconciler: stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				Solutions: map[string]reconciler.SolutionSummary{
					"2015-1-1": {
						Year:         2015,
						Day:          1,
						Part:         1,
						SolvedAtUnix: solvedAt,
						BuildVersion: "v0.100.0",
						DurationMs:   2,
						DurationUs:   2150,
					},
				},
			},
		},
		Solver: stubSolverProvider{
			snap: state.Snapshot{
				Registered:   true,
				Healthy:      true,
				BuildVersion: "v0.100.0",
				LastSeen:     testFixedNow,
			},
		},
		ControllerBuildVersion: "v0.169.0",
		GitHubOwner:            "brotherlogic",
		GitHubRepo:             "adventofcode-agentic",
		Now:                    func() time.Time { return testFixedNow },
	}
}

func TestHandlerRoutesGETAndHEAD(t *testing.T) {
	h := NewHandler(newTestHandlerConfig())

	tests := []struct {
		path            string
		wantContentType string
		isJSON          bool
		wantYear        int32
		wantDaysInYear  int32
	}{
		{
			path:            "/",
			wantContentType: "text/html; charset=utf-8",
		},
		{
			path:            "/years/2015",
			wantContentType: "text/html; charset=utf-8",
		},
		{
			path:            "/years/2025",
			wantContentType: "text/html; charset=utf-8",
		},
		{
			path:            "/api/summary",
			wantContentType: "application/json; charset=utf-8",
			isJSON:          true,
		},
		{
			path:            "/api/years/2015",
			wantContentType: "application/json; charset=utf-8",
			isJSON:          true,
			wantYear:        2015,
			wantDaysInYear:  25,
		},
		{
			path:            "/api/years/2025",
			wantContentType: "application/json; charset=utf-8",
			isJSON:          true,
			wantYear:        2025,
			wantDaysInYear:  12,
		},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			getReq := httptest.NewRequest(http.MethodGet, tc.path, nil)
			getRec := httptest.NewRecorder()
			h.ServeHTTP(getRec, getReq)

			if getRec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200; body=%s", tc.path, getRec.Code, getRec.Body.String())
			}
			assertSecurityHeaders(t, getRec.Header())
			if gotCT := getRec.Header().Get("Content-Type"); gotCT != tc.wantContentType {
				t.Errorf("GET %s Content-Type = %q, want %q", tc.path, gotCT, tc.wantContentType)
			}
			if getRec.Body.Len() == 0 {
				t.Fatalf("GET %s returned empty body", tc.path)
			}

			if tc.isJSON {
				if tc.path == "/api/summary" {
					var summary SummaryView
					if err := json.Unmarshal(getRec.Body.Bytes(), &summary); err != nil {
						t.Fatalf("decode /api/summary: %v", err)
					}
					if summary.ControllerBuildVersion != "v0.169.0" {
						t.Errorf("summary.ControllerBuildVersion = %q, want v0.169.0", summary.ControllerBuildVersion)
					}
					if len(summary.Years) != 11 {
						t.Errorf("len(summary.Years) = %d, want 11 (2015..2025)", len(summary.Years))
					}
				} else {
					var yearView YearView
					if err := json.Unmarshal(getRec.Body.Bytes(), &yearView); err != nil {
						t.Fatalf("decode %s: %v", tc.path, err)
					}
					if yearView.Year != tc.wantYear {
						t.Errorf("yearView.Year = %d, want %d", yearView.Year, tc.wantYear)
					}
					if yearView.DaysInYear != tc.wantDaysInYear {
						t.Errorf("yearView.DaysInYear = %d, want %d", yearView.DaysInYear, tc.wantDaysInYear)
					}
				}
			}

			headReq := httptest.NewRequest(http.MethodHead, tc.path, nil)
			headRec := httptest.NewRecorder()
			h.ServeHTTP(headRec, headReq)

			if headRec.Code != http.StatusOK {
				t.Fatalf("HEAD %s status = %d, want 200", tc.path, headRec.Code)
			}
			if headRec.Body.Len() != 0 {
				t.Fatalf("HEAD %s returned non-empty body (%d bytes)", tc.path, headRec.Body.Len())
			}
			assertSecurityHeaders(t, headRec.Header())
			for _, hdr := range []string{
				"Content-Type",
				"Content-Length",
				"Cache-Control",
				"X-Content-Type-Options",
				"X-Frame-Options",
				"Referrer-Policy",
				"Content-Security-Policy",
			} {
				if got, want := headRec.Header().Get(hdr), getRec.Header().Get(hdr); got != want {
					t.Errorf("HEAD %s header %s = %q, want %q (matching GET)", tc.path, hdr, got, want)
				}
			}
		})
	}
}

func TestHandlerNotFound(t *testing.T) {
	h := NewHandler(newTestHandlerConfig())

	tests := []struct {
		path  string
		isAPI bool
	}{
		{path: "/foo", isAPI: false},
		{path: "/api", isAPI: true},
		{path: "/api/foo", isAPI: true},
		{path: "/years/abc", isAPI: false},
		{path: "/years/2014", isAPI: false},
		{path: "/years/9999", isAPI: false},
		{path: "/years/2015/", isAPI: false},
		{path: "/years/+2015", isAPI: false},
		{path: "/years/02015", isAPI: false},
		{path: "/api/years/abc", isAPI: true},
		{path: "/api/years/2014", isAPI: true},
		{path: "/api/years/9999", isAPI: true},
		{path: "/api/years/2015/", isAPI: true},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want 404; body=%s", tc.path, rec.Code, rec.Body.String())
			}
			assertSecurityHeaders(t, rec.Header())

			if tc.isAPI {
				if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
					t.Errorf("GET %s Content-Type = %q, want application/json; charset=utf-8", tc.path, got)
				}
				var errBody struct {
					Error   string `json:"error"`
					Message string `json:"message"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
					t.Fatalf("decode 404 JSON for %s: %v", tc.path, err)
				}
				if errBody.Error != "not_found" {
					t.Errorf("error = %q, want not_found", errBody.Error)
				}
				if errBody.Message == "" {
					t.Errorf("expected non-empty error message for %s", tc.path)
				}
			} else {
				if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
					t.Errorf("GET %s Content-Type = %q, want text/html; charset=utf-8", tc.path, got)
				}
				body := rec.Body.String()
				if !strings.Contains(body, "404") || !strings.Contains(body, `href="/"`) {
					t.Errorf("GET %s HTML 404 body missing expected markers", tc.path)
				}
			}

			headReq := httptest.NewRequest(http.MethodHead, tc.path, nil)
			headRec := httptest.NewRecorder()
			h.ServeHTTP(headRec, headReq)

			if headRec.Code != http.StatusNotFound {
				t.Fatalf("HEAD %s status = %d, want 404", tc.path, headRec.Code)
			}
			if headRec.Body.Len() != 0 {
				t.Fatalf("HEAD %s returned non-empty body (%d bytes)", tc.path, headRec.Body.Len())
			}
			assertSecurityHeaders(t, headRec.Header())
		})
	}
}

func TestHandlerMethodNotAllowed(t *testing.T) {
	h := NewHandler(newTestHandlerConfig())

	methods := []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete}
	paths := []struct {
		path  string
		isAPI bool
	}{
		{path: "/", isAPI: false},
		{path: "/years/2015", isAPI: false},
		{path: "/unknown", isAPI: false},
		{path: "/api/summary", isAPI: true},
		{path: "/api/years/2015", isAPI: true},
		{path: "/api/unknown", isAPI: true},
	}

	for _, method := range methods {
		for _, p := range paths {
			t.Run(method+"_"+p.path, func(t *testing.T) {
				req := httptest.NewRequest(method, p.path, nil)
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)

				if rec.Code != http.StatusMethodNotAllowed {
					t.Fatalf("%s %s status = %d, want 405", method, p.path, rec.Code)
				}
				if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
					t.Errorf("%s %s Allow = %q, want %q", method, p.path, got, "GET, HEAD")
				}
				assertSecurityHeaders(t, rec.Header())

				if p.isAPI {
					if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
						t.Errorf("%s %s Content-Type = %q, want application/json; charset=utf-8", method, p.path, got)
					}
					var errBody struct {
						Error   string `json:"error"`
						Message string `json:"message"`
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
						t.Fatalf("decode 405 JSON: %v", err)
					}
					if errBody.Error != "method_not_allowed" || errBody.Message == "" {
						t.Errorf("unexpected 405 JSON body: %+v", errBody)
					}
				} else {
					if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
						t.Errorf("%s %s Content-Type = %q, want text/html; charset=utf-8", method, p.path, got)
					}
					if !strings.Contains(rec.Body.String(), "405") {
						t.Errorf("%s %s HTML 405 body missing 405 marker", method, p.path)
					}
				}
			})
		}
	}
}

func TestHandlerXSSEscaping(t *testing.T) {
	const xssPayload = `<script>alert(1)</script>`
	const escapedPayload = `&lt;script&gt;alert(1)&lt;/script&gt;`

	cfg := Config{
		Vault: stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2015: {
						Year:       2015,
						DayStars:   map[int32]int32{1: 1},
						TotalStars: 1,
					},
				},
				StuckEntries: []*pb.StuckEntry{
					{
						Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
						Reason: "bad output: " + xssPayload,
					},
				},
			},
		},
		Reconciler: stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				Solutions: map[string]reconciler.SolutionSummary{
					"2015-1-1": {
						Year:         2015,
						Day:          1,
						Part:         1,
						BuildVersion: xssPayload,
						DurationUs:   500,
					},
				},
			},
		},
		Solver: stubSolverProvider{
			snap: state.Snapshot{
				Registered:   true,
				Healthy:      true,
				BuildVersion: xssPayload,
				LastSeen:     testFixedNow,
			},
		},
		ControllerBuildVersion: xssPayload,
		Now:                    func() time.Time { return testFixedNow },
	}

	h := NewHandler(cfg)

	for _, path := range []string{"/", "/years/2015"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, xssPayload) {
			t.Fatalf("GET %s contained unescaped XSS payload %q", path, xssPayload)
		}
		if !strings.Contains(body, escapedPayload) {
			t.Fatalf("GET %s missing escaped payload %q", path, escapedPayload)
		}
	}
}

type failingRenderer struct{}

func (failingRenderer) RenderOverview(SummaryView) ([]byte, error) {
	return nil, errors.New("boom overview")
}

func (failingRenderer) RenderYear(YearView, NavMeta) ([]byte, error) {
	return nil, errors.New("boom year")
}

func (failingRenderer) RenderError(ErrorPageData) ([]byte, error) {
	return nil, errors.New("boom error")
}

func TestHandlerBufferedRenderErrors(t *testing.T) {
	h := newHandler(NewBuilder(newTestHandlerConfig()), failingRenderer{})

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		for _, path := range []string{"/", "/years/2015"} {
			req := httptest.NewRequest(method, path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("%s %s status = %d, want 500", method, path, rec.Code)
			}
			assertSecurityHeaders(t, rec.Header())
			if method == http.MethodHead {
				if rec.Body.Len() != 0 {
					t.Fatalf("HEAD %s 500 returned non-empty body (%d bytes)", path, rec.Body.Len())
				}
			} else {
				body := rec.Body.String()
				if strings.Contains(body, "<!DOCTYPE") {
					t.Fatalf("GET %s 500 leaked partial HTML: %s", path, body)
				}
				if !strings.Contains(body, "500") {
					t.Fatalf("GET %s 500 body = %q, expected clean 500 message", path, body)
				}
			}
		}
	}
}

func TestHandlerOverviewAndSummaryPaceAndPrediction(t *testing.T) {
	solvedAt := time.Date(2025, time.December, 10, 12, 0, 0, 0, time.UTC).Unix()

	makeCompleteCalendars := func() map[int32]vault.YearCalendarSnapshot {
		cals := make(map[int32]vault.YearCalendarSnapshot)
		for y := puzzle.FirstAoCYear; y <= 2025; y++ {
			days := puzzle.DaysInYear(y)
			dayStars := make(map[int32]int32, days)
			for d := int32(1); d <= days; d++ {
				dayStars[d] = 2
			}
			cals[y] = vault.YearCalendarSnapshot{
				Year:           y,
				DayStars:       dayStars,
				TotalStars:     days * 2,
				LastSyncedUnix: solvedAt,
			}
		}
		return cals
	}

	makeTwoSolutions := func() map[string]reconciler.SolutionSummary {
		return map[string]reconciler.SolutionSummary{
			"2015-1-1": {
				Year:         2015,
				Day:          1,
				Part:         1,
				SolvedAtUnix: solvedAt,
				BuildVersion: "v0.100.0",
				DurationUs:   2150,
			},
			"2015-1-2": {
				Year:         2015,
				Day:          1,
				Part:         2,
				SolvedAtUnix: solvedAt + 3600,
				BuildVersion: "v0.100.1",
				DurationUs:   3100,
			},
		}
	}

	t.Run("projected", func(t *testing.T) {
		cfg := newTestHandlerConfig()
		cfg.Reconciler = stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				Solutions: makeTwoSolutions(),
			},
		}
		h := NewHandler(cfg)

		apiReq := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
		apiRec := httptest.NewRecorder()
		h.ServeHTTP(apiRec, apiReq)
		if apiRec.Code != http.StatusOK {
			t.Fatalf("GET /api/summary status = %d, want 200", apiRec.Code)
		}
		assertSecurityHeaders(t, apiRec.Header())

		var raw map[string]any
		if err := json.Unmarshal(apiRec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode raw /api/summary: %v", err)
		}
		overallMap, ok := raw["overall"].(map[string]any)
		if !ok {
			t.Fatalf("missing overall object in /api/summary JSON")
		}
		for _, key := range []string{"pace_seconds", "pace_display", "predicted_completion_unix", "predicted_completion_display"} {
			if _, exists := overallMap[key]; !exists {
				t.Fatalf("overall JSON missing key %q", key)
			}
		}

		var summary SummaryView
		if err := json.Unmarshal(apiRec.Body.Bytes(), &summary); err != nil {
			t.Fatalf("decode SummaryView: %v", err)
		}
		if summary.Overall.PaceSeconds == nil || *summary.Overall.PaceSeconds != 3600 {
			t.Fatalf("PaceSeconds = %v, want 3600", summary.Overall.PaceSeconds)
		}
		if summary.Overall.PaceDisplay != "1h 0m/star" {
			t.Fatalf("PaceDisplay = %q, want %q", summary.Overall.PaceDisplay, "1h 0m/star")
		}
		if summary.Overall.PredictedCompletionUnix == nil || *summary.Overall.PredictedCompletionUnix <= testFixedNow.Unix() {
			t.Fatalf("PredictedCompletionUnix = %v, want > %d", summary.Overall.PredictedCompletionUnix, testFixedNow.Unix())
		}
		if len(summary.Overall.PredictedCompletionDisplay) != len("2006-01-02") {
			t.Fatalf("PredictedCompletionDisplay = %q, want YYYY-MM-DD", summary.Overall.PredictedCompletionDisplay)
		}

		htmlReq := httptest.NewRequest(http.MethodGet, "/", nil)
		htmlRec := httptest.NewRecorder()
		h.ServeHTTP(htmlRec, htmlReq)
		if htmlRec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", htmlRec.Code)
		}
		assertSecurityHeaders(t, htmlRec.Header())
		body := htmlRec.Body.String()
		assertSafeRenderedHTML(t, body)

		wantDateElem := `<time datetime="` + summary.Overall.PredictedCompletionDisplay + `">` + summary.Overall.PredictedCompletionDisplay + `</time>`
		for _, want := range []string{"Predicted Completion", "Avg Pace (Last 20)", wantDateElem, summary.Overall.PaceDisplay} {
			if !strings.Contains(body, want) {
				t.Errorf("GET / HTML missing %q", want)
			}
		}
		if strings.Contains(body, "UTC") {
			t.Errorf("GET / HTML must not contain visible UTC")
		}
	})

	t.Run("complete", func(t *testing.T) {
		cfg := newTestHandlerConfig()
		cfg.Vault = stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Session: &pb.SessionStatus{
					State:         pb.SessionState_SESSION_STATE_VALID,
					UpdatedAtUnix: solvedAt,
				},
				Calendars:      makeCompleteCalendars(),
				LastSyncedUnix: solvedAt,
			},
		}
		cfg.Reconciler = stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				Solutions: makeTwoSolutions(),
			},
		}
		h := NewHandler(cfg)

		apiReq := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
		apiRec := httptest.NewRecorder()
		h.ServeHTTP(apiRec, apiReq)
		if apiRec.Code != http.StatusOK {
			t.Fatalf("GET /api/summary status = %d, want 200", apiRec.Code)
		}
		assertSecurityHeaders(t, apiRec.Header())

		var raw map[string]any
		if err := json.Unmarshal(apiRec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode raw /api/summary: %v", err)
		}
		overallMap := raw["overall"].(map[string]any)
		if overallMap["predicted_completion_unix"] != nil {
			t.Fatalf("predicted_completion_unix = %v, want null when complete", overallMap["predicted_completion_unix"])
		}

		var summary SummaryView
		if err := json.Unmarshal(apiRec.Body.Bytes(), &summary); err != nil {
			t.Fatalf("decode SummaryView: %v", err)
		}
		if summary.Overall.PredictedCompletionDisplay != "Complete" {
			t.Fatalf("PredictedCompletionDisplay = %q, want Complete", summary.Overall.PredictedCompletionDisplay)
		}
		if summary.Overall.PaceSeconds == nil || *summary.Overall.PaceSeconds != 3600 {
			t.Fatalf("PaceSeconds = %v, want 3600", summary.Overall.PaceSeconds)
		}
		if summary.Overall.PaceDisplay != "1h 0m/star" {
			t.Fatalf("PaceDisplay = %q, want 1h 0m/star", summary.Overall.PaceDisplay)
		}

		htmlReq := httptest.NewRequest(http.MethodGet, "/", nil)
		htmlRec := httptest.NewRecorder()
		h.ServeHTTP(htmlRec, htmlReq)
		if htmlRec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", htmlRec.Code)
		}
		assertSecurityHeaders(t, htmlRec.Header())
		body := htmlRec.Body.String()
		assertSafeRenderedHTML(t, body)

		for _, want := range []string{"Predicted Completion", "Avg Pace (Last 20)", `<span class="stat-value mono star-gold">Complete</span>`, "1h 0m/star"} {
			if !strings.Contains(body, want) {
				t.Errorf("GET / HTML missing %q", want)
			}
		}
		if strings.Contains(body, "UTC") {
			t.Errorf("GET / HTML must not contain visible UTC")
		}
	})

	t.Run("unavailable", func(t *testing.T) {
		h := NewHandler(newTestHandlerConfig())

		apiReq := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
		apiRec := httptest.NewRecorder()
		h.ServeHTTP(apiRec, apiReq)
		if apiRec.Code != http.StatusOK {
			t.Fatalf("GET /api/summary status = %d, want 200", apiRec.Code)
		}
		assertSecurityHeaders(t, apiRec.Header())

		var raw map[string]any
		if err := json.Unmarshal(apiRec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decode raw /api/summary: %v", err)
		}
		overallMap := raw["overall"].(map[string]any)
		if overallMap["pace_seconds"] != nil {
			t.Fatalf("pace_seconds = %v, want null when unavailable", overallMap["pace_seconds"])
		}
		if overallMap["predicted_completion_unix"] != nil {
			t.Fatalf("predicted_completion_unix = %v, want null when unavailable", overallMap["predicted_completion_unix"])
		}

		var summary SummaryView
		if err := json.Unmarshal(apiRec.Body.Bytes(), &summary); err != nil {
			t.Fatalf("decode SummaryView: %v", err)
		}
		if summary.Overall.PaceDisplay != "—" {
			t.Fatalf("PaceDisplay = %q, want —", summary.Overall.PaceDisplay)
		}
		if summary.Overall.PredictedCompletionDisplay != "—" {
			t.Fatalf("PredictedCompletionDisplay = %q, want —", summary.Overall.PredictedCompletionDisplay)
		}

		htmlReq := httptest.NewRequest(http.MethodGet, "/", nil)
		htmlRec := httptest.NewRecorder()
		h.ServeHTTP(htmlRec, htmlReq)
		if htmlRec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", htmlRec.Code)
		}
		assertSecurityHeaders(t, htmlRec.Header())
		body := htmlRec.Body.String()
		assertSafeRenderedHTML(t, body)

		for _, label := range []string{"Predicted Completion", "Avg Pace (Last 20)"} {
			idx := strings.Index(body, label)
			if idx < 0 {
				t.Fatalf("GET / HTML missing %q", label)
			}
			blockEnd := strings.Index(body[idx:], "</div>")
			if blockEnd < 0 {
				t.Fatalf("GET / HTML missing closing div for %q", label)
			}
			if !strings.Contains(body[idx:idx+blockEnd], `<span class="stat-value mono">—</span>`) {
				t.Errorf("%s block did not render —: %s", label, body[idx:idx+blockEnd])
			}
		}
		if strings.Contains(body, "UTC") {
			t.Errorf("GET / HTML must not contain visible UTC")
		}
	})
}

func TestHandlerAttemptsJSON(t *testing.T) {
	solvedAt := time.Date(2025, time.December, 10, 12, 0, 0, 0, time.UTC).Unix()

	t.Run("populated", func(t *testing.T) {
		cfg := newTestHandlerConfig()
		cfg.Vault = stubVaultProvider{
			snap: vault.DashboardSnapshot{
				Session: &pb.SessionStatus{
					State:         pb.SessionState_SESSION_STATE_VALID,
					UpdatedAtUnix: solvedAt,
				},
				Calendars: map[int32]vault.YearCalendarSnapshot{
					2015: {Year: 2015, DayStars: map[int32]int32{1: 2, 2: 2, 25: 2}, TotalStars: 6, LastSyncedUnix: solvedAt},
				},
				StuckEntries: []*pb.StuckEntry{
					{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 3, Part: 2}, IssueId: 77, Reason: "stuck"},
				},
				LastSyncedUnix: solvedAt,
			},
		}
		cfg.Reconciler = stubReconcilerProvider{
			snap: reconciler.DashboardSnapshot{
				ActiveIssue: &pb.ActiveIssueStatus{
					HasActive: true,
					IssueId:   88,
					Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1},
					Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
				},
				Solutions: map[string]reconciler.SolutionSummary{
					"2015-1-1":  {Year: 2015, Day: 1, Part: 1, SolvedAtUnix: solvedAt, BuildVersion: "v1.0.0", DurationUs: 100, Attempts: 1},
					"2015-1-2":  {Year: 2015, Day: 1, Part: 2, SolvedAtUnix: solvedAt, BuildVersion: "v1.0.0", DurationUs: 200, Attempts: 3},
					"2015-2-1":  {Year: 2015, Day: 2, Part: 1, SolvedAtUnix: solvedAt, BuildVersion: "v1.0.0", DurationUs: 300, Attempts: 0},
					"2015-25-2": {Year: 2015, Day: 25, Part: 2, SolvedAtUnix: solvedAt, BuildVersion: "auto-claim", Attempts: 0},
				},
			},
		}
		h := NewHandler(cfg)

		// /api/summary
		sumReq := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
		sumRec := httptest.NewRecorder()
		h.ServeHTTP(sumRec, sumReq)
		if sumRec.Code != http.StatusOK {
			t.Fatalf("GET /api/summary status = %d, want 200", sumRec.Code)
		}
		var sumRaw map[string]any
		if err := json.Unmarshal(sumRec.Body.Bytes(), &sumRaw); err != nil {
			t.Fatalf("decode raw /api/summary: %v", err)
		}
		overall := sumRaw["overall"].(map[string]any)
		for _, k := range []string{
			"total_attempts", "total_attempts_display", "attempt_counted_solutions",
			"first_try_count", "first_try_pct", "first_try_display",
		} {
			if _, ok := overall[k]; !ok {
				t.Fatalf("/api/summary overall missing key %q", k)
			}
		}
		if overall["total_attempts"] != float64(4) || overall["total_attempts_display"] != "4 attempts" {
			t.Fatalf("overall total_attempts = (%v, %v), want (4, %q)", overall["total_attempts"], overall["total_attempts_display"], "4 attempts")
		}
		if overall["attempt_counted_solutions"] != float64(2) || overall["first_try_count"] != float64(1) {
			t.Fatalf("overall counts = (%v, %v), want (2, 1)", overall["attempt_counted_solutions"], overall["first_try_count"])
		}
		if overall["first_try_pct"] != float64(50) || overall["first_try_display"] != "50.0%" {
			t.Fatalf("overall first_try = (%v, %v), want (50, %q)", overall["first_try_pct"], overall["first_try_display"], "50.0%")
		}

		years := sumRaw["years"].([]any)
		y2015Summary := years[0].(map[string]any)
		for _, k := range []string{"total_attempts", "total_attempts_display", "attempt_counted_solutions"} {
			if _, ok := y2015Summary[k]; !ok {
				t.Fatalf("/api/summary years[0] missing key %q", k)
			}
		}
		if y2015Summary["total_attempts"] != float64(4) || y2015Summary["total_attempts_display"] != "4 attempts" || y2015Summary["attempt_counted_solutions"] != float64(2) {
			t.Fatalf("years[0] attempts = %+v", y2015Summary)
		}
		y2016Summary := years[1].(map[string]any)
		if v, ok := y2016Summary["total_attempts"]; !ok || v != nil {
			t.Fatalf("years[1].total_attempts = (%v, exists=%v), want (nil, true)", v, ok)
		}
		if y2016Summary["total_attempts_display"] != "—" || y2016Summary["attempt_counted_solutions"] != float64(0) {
			t.Fatalf("years[1] attempts = (%v, %v), want (—, 0)", y2016Summary["total_attempts_display"], y2016Summary["attempt_counted_solutions"])
		}

		// /api/years/2015
		yrReq := httptest.NewRequest(http.MethodGet, "/api/years/2015", nil)
		yrRec := httptest.NewRecorder()
		h.ServeHTTP(yrRec, yrReq)
		if yrRec.Code != http.StatusOK {
			t.Fatalf("GET /api/years/2015 status = %d, want 200", yrRec.Code)
		}
		var yrRaw map[string]any
		if err := json.Unmarshal(yrRec.Body.Bytes(), &yrRaw); err != nil {
			t.Fatalf("decode raw /api/years/2015: %v", err)
		}
		stats, ok := yrRaw["attempt_stats"].(map[string]any)
		if !ok {
			t.Fatalf("/api/years/2015 missing attempt_stats object")
		}
		for _, k := range []string{
			"total_attempts", "total_display", "average_attempts", "average_display",
			"first_try_count", "first_try_pct", "first_try_display", "counted_solutions",
		} {
			if _, exists := stats[k]; !exists {
				t.Fatalf("attempt_stats missing key %q", k)
			}
		}
		if stats["total_attempts"] != float64(4) || stats["total_display"] != "4 attempts" ||
			stats["average_attempts"] != float64(2) || stats["average_display"] != "2.00" ||
			stats["first_try_count"] != float64(1) || stats["first_try_pct"] != float64(50) ||
			stats["first_try_display"] != "50.0%" || stats["counted_solutions"] != float64(2) {
			t.Fatalf("unexpected attempt_stats: %+v", stats)
		}

		days := yrRaw["days"].([]any)
		d1p1 := days[0].(map[string]any)["part1"].(map[string]any)
		d1p2 := days[0].(map[string]any)["part2"].(map[string]any)
		d2p1 := days[1].(map[string]any)["part1"].(map[string]any)
		d2p2 := days[1].(map[string]any)["part2"].(map[string]any)
		d3p1 := days[2].(map[string]any)["part1"].(map[string]any)
		d3p2 := days[2].(map[string]any)["part2"].(map[string]any)
		d4p1 := days[3].(map[string]any)["part1"].(map[string]any)
		d25p2 := days[24].(map[string]any)["part2"].(map[string]any)

		if d1p1["attempts"] != float64(1) || d1p1["attempts_display"] != "1 attempt" {
			t.Fatalf("d1p1 attempts = (%v, %v), want (1, %q)", d1p1["attempts"], d1p1["attempts_display"], "1 attempt")
		}
		if d1p2["attempts"] != float64(3) || d1p2["attempts_display"] != "3 attempts" {
			t.Fatalf("d1p2 attempts = (%v, %v), want (3, %q)", d1p2["attempts"], d1p2["attempts_display"], "3 attempts")
		}
		for name, part := range map[string]map[string]any{
			"d2p1_zero":      d2p1,
			"d2p2_untracked": d2p2,
			"d3p1_active":    d3p1,
			"d3p2_stuck":     d3p2,
			"d4p1_unsolved":  d4p1,
			"d25p2_auto":     d25p2,
		} {
			v, exists := part["attempts"]
			if !exists || v != nil {
				t.Fatalf("%s attempts = (%v, exists=%v), want (null, true)", name, v, exists)
			}
			if part["attempts_display"] != "—" {
				t.Fatalf("%s attempts_display = %v, want —", name, part["attempts_display"])
			}
		}
	})

	t.Run("zero_counted_nulls", func(t *testing.T) {
		h := NewHandler(newTestHandlerConfig())

		sumReq := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
		sumRec := httptest.NewRecorder()
		h.ServeHTTP(sumRec, sumReq)
		if sumRec.Code != http.StatusOK {
			t.Fatalf("GET /api/summary status = %d, want 200", sumRec.Code)
		}
		var sumRaw map[string]any
		if err := json.Unmarshal(sumRec.Body.Bytes(), &sumRaw); err != nil {
			t.Fatalf("decode raw /api/summary: %v", err)
		}
		overall := sumRaw["overall"].(map[string]any)
		for _, nullKey := range []string{"total_attempts", "first_try_pct"} {
			if v, exists := overall[nullKey]; !exists || v != nil {
				t.Fatalf("overall.%s = (%v, exists=%v), want (null, true)", nullKey, v, exists)
			}
		}
		if overall["total_attempts_display"] != "—" || overall["first_try_display"] != "—" {
			t.Fatalf("overall displays = (%v, %v), want (—, —)", overall["total_attempts_display"], overall["first_try_display"])
		}
		if overall["attempt_counted_solutions"] != float64(0) || overall["first_try_count"] != float64(0) {
			t.Fatalf("overall counts = (%v, %v), want (0, 0)", overall["attempt_counted_solutions"], overall["first_try_count"])
		}

		yrReq := httptest.NewRequest(http.MethodGet, "/api/years/2015", nil)
		yrRec := httptest.NewRecorder()
		h.ServeHTTP(yrRec, yrReq)
		if yrRec.Code != http.StatusOK {
			t.Fatalf("GET /api/years/2015 status = %d, want 200", yrRec.Code)
		}
		var yrRaw map[string]any
		if err := json.Unmarshal(yrRec.Body.Bytes(), &yrRaw); err != nil {
			t.Fatalf("decode raw /api/years/2015: %v", err)
		}
		stats := yrRaw["attempt_stats"].(map[string]any)
		for _, nullKey := range []string{"total_attempts", "average_attempts", "first_try_pct"} {
			if v, exists := stats[nullKey]; !exists || v != nil {
				t.Fatalf("attempt_stats.%s = (%v, exists=%v), want (null, true)", nullKey, v, exists)
			}
		}
		if stats["total_display"] != "—" || stats["average_display"] != "—" || stats["first_try_display"] != "—" {
			t.Fatalf("attempt_stats displays = (%v, %v, %v), want all —",
				stats["total_display"], stats["average_display"], stats["first_try_display"])
		}
		if stats["counted_solutions"] != float64(0) || stats["first_try_count"] != float64(0) {
			t.Fatalf("attempt_stats counts = (%v, %v), want (0, 0)", stats["counted_solutions"], stats["first_try_count"])
		}
	})
}

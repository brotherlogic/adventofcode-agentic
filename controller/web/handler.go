package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

const (
	contentTypeHTML       = "text/html; charset=utf-8"
	contentTypeJSON       = "application/json; charset=utf-8"
	contentTypeText       = "text/plain; charset=utf-8"
	contentSecurityPolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

type pageRenderer interface {
	RenderOverview(summary SummaryView) ([]byte, error)
	RenderYear(year YearView, nav NavMeta) ([]byte, error)
	RenderError(data ErrorPageData) ([]byte, error)
}

type apiErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type handler struct {
	builder  *Builder
	renderer pageRenderer
}

// NewHandler returns a strictly read-only http.Handler serving the embedded
// HTML dashboard and JSON API routes.
func NewHandler(cfg Config) http.Handler {
	return newHandler(NewBuilder(cfg), DefaultRenderer())
}

func newHandler(builder *Builder, renderer pageRenderer) http.Handler {
	if builder == nil {
		builder = NewBuilder(Config{})
	}
	if renderer == nil {
		renderer = DefaultRenderer()
	}

	h := &handler{
		builder:  builder,
		renderer: renderer,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", h.handleOverviewHTML)
	mux.HandleFunc("/years/{year}", h.handleYearHTML)
	mux.HandleFunc("/api/summary", h.handleSummaryJSON)
	mux.HandleFunc("/api/years/{year}", h.handleYearJSON)
	mux.HandleFunc("/", h.handleNotFound)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w.Header())
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			h.writeMethodNotAllowed(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func setSecurityHeaders(hdr http.Header) {
	hdr.Set("Cache-Control", "no-store")
	hdr.Set("X-Content-Type-Options", "nosniff")
	hdr.Set("X-Frame-Options", "DENY")
	hdr.Set("Referrer-Policy", "no-referrer")
	hdr.Set("Content-Security-Policy", contentSecurityPolicy)
}

func (h *handler) handleOverviewHTML(w http.ResponseWriter, r *http.Request) {
	summary := h.builder.BuildSummary()
	body, err := h.renderer.RenderOverview(summary)
	if err != nil {
		h.writeHTML500(w, r)
		return
	}
	writeBufferedResponse(w, r, http.StatusOK, contentTypeHTML, body)
}

func (h *handler) handleYearHTML(w http.ResponseWriter, r *http.Request) {
	year, ok := parseStrictYear(r.PathValue("year"))
	if !ok {
		h.writeNotFound(w, r)
		return
	}
	yearView, eligible := h.builder.BuildYear(year)
	if !eligible {
		h.writeNotFound(w, r)
		return
	}

	body, err := h.renderer.RenderYear(yearView, h.navMeta())
	if err != nil {
		h.writeHTML500(w, r)
		return
	}
	writeBufferedResponse(w, r, http.StatusOK, contentTypeHTML, body)
}

func (h *handler) handleSummaryJSON(w http.ResponseWriter, r *http.Request) {
	summary := h.builder.BuildSummary()
	h.writeJSON(w, r, http.StatusOK, summary)
}

func (h *handler) handleYearJSON(w http.ResponseWriter, r *http.Request) {
	year, ok := parseStrictYear(r.PathValue("year"))
	if !ok {
		h.writeNotFound(w, r)
		return
	}
	yearView, eligible := h.builder.BuildYear(year)
	if !eligible {
		h.writeNotFound(w, r)
		return
	}
	h.writeJSON(w, r, http.StatusOK, yearView)
}

func (h *handler) handleNotFound(w http.ResponseWriter, r *http.Request) {
	h.writeNotFound(w, r)
}

func (h *handler) writeNotFound(w http.ResponseWriter, r *http.Request) {
	if isAPIPath(r.URL.Path) {
		h.writeJSON(w, r, http.StatusNotFound, apiErrorResponse{
			Error:   "not_found",
			Message: "requested resource was not found",
		})
		return
	}
	h.writeHTMLError(w, r, http.StatusNotFound, "Not Found", "The requested dashboard page could not be found.")
}

func (h *handler) writeMethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	if isAPIPath(r.URL.Path) {
		h.writeJSON(w, r, http.StatusMethodNotAllowed, apiErrorResponse{
			Error:   "method_not_allowed",
			Message: "only GET and HEAD methods are allowed",
		})
		return
	}
	h.writeHTMLError(w, r, http.StatusMethodNotAllowed, "Method Not Allowed", "This dashboard is strictly read-only; only GET and HEAD requests are supported.")
}

func (h *handler) writeHTMLError(w http.ResponseWriter, r *http.Request, statusCode int, title, message string) {
	body, err := h.renderer.RenderError(ErrorPageData{
		StatusCode: statusCode,
		Title:      title,
		Message:    message,
		Nav:        h.navMeta(),
	})
	if err != nil {
		h.writeHTML500(w, r)
		return
	}
	writeBufferedResponse(w, r, statusCode, contentTypeHTML, body)
}

func (h *handler) writeHTML500(w http.ResponseWriter, r *http.Request) {
	body, err := h.renderer.RenderError(ErrorPageData{
		StatusCode: http.StatusInternalServerError,
		Title:      "Internal Server Error",
		Message:    "An unexpected error occurred while rendering this page.",
		Nav:        h.navMeta(),
	})
	if err != nil {
		writeBufferedResponse(w, r, http.StatusInternalServerError, contentTypeText, []byte("500 Internal Server Error\n"))
		return
	}
	writeBufferedResponse(w, r, http.StatusInternalServerError, contentTypeHTML, body)
}

func (h *handler) writeJSON(w http.ResponseWriter, r *http.Request, statusCode int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		fallback, mErr := json.Marshal(apiErrorResponse{
			Error:   "internal_error",
			Message: "failed to encode response",
		})
		if mErr != nil {
			fallback = []byte(`{"error":"internal_error","message":"failed to encode response"}`)
		}
		writeBufferedResponse(w, r, http.StatusInternalServerError, contentTypeJSON, fallback)
		return
	}
	writeBufferedResponse(w, r, statusCode, contentTypeJSON, body)
}

func (h *handler) navMeta() NavMeta {
	var solverVersion string
	if h.builder.cfg.Solver != nil {
		solverVersion = h.builder.cfg.Solver.Status().BuildVersion
	}
	return NavMeta{
		ControllerVersion: h.builder.cfg.ControllerBuildVersion,
		SolverVersion:     solverVersion,
	}
}

func writeBufferedResponse(w http.ResponseWriter, r *http.Request, statusCode int, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(statusCode)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(body)
}

func parseStrictYear(raw string) (int32, bool) {
	if raw == "" || raw[0] == '0' {
		return 0, false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
	}
	parsed, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, false
	}
	return int32(parsed), true
}

func isAPIPath(path string) bool {
	return path == "/api" || strings.HasPrefix(path, "/api/")
}

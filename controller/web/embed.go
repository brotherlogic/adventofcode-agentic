package web

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strings"
	"time"
)

//go:embed templates/*.html static/style.css
var embeddedAssets embed.FS

// NavMeta carries component version strings displayed in the shared layout header.
type NavMeta struct {
	ControllerVersion string
	SolverVersion     string
}

// ErrorPageData configures the error template for 404 / 405 responses.
type ErrorPageData struct {
	StatusCode int
	Title      string
	Message    string
	Nav        NavMeta
}

// Renderer compiles and caches the embedded HTML templates and CSS stylesheet.
type Renderer struct {
	css          template.CSS
	overviewTmpl *template.Template
	yearTmpl     *template.Template
	errorTmpl    *template.Template
}

type pageHeader struct {
	Title             string
	CSS               template.CSS
	ControllerVersion string
	SolverVersion     string
}

type overviewTemplateData struct {
	pageHeader
	Summary SummaryView
}

type yearTemplateData struct {
	pageHeader
	Year YearView
}

type errorTemplateData struct {
	pageHeader
	StatusCode int
	ErrorTitle string
	Message    string
}

var defaultRenderer = mustNewRenderer()

func mustNewRenderer() *Renderer {
	r, err := NewRenderer()
	if err != nil {
		panic(fmt.Sprintf("web: failed to initialize embedded templates: %v", err))
	}
	return r
}

// DefaultRenderer returns the package-level renderer parsed once at startup.
func DefaultRenderer() *Renderer {
	return defaultRenderer
}

// NewRenderer parses all embedded template sets once and loads the AoC dark-theme CSS.
func NewRenderer() (*Renderer, error) {
	cssBytes, err := embeddedAssets.ReadFile("static/style.css")
	if err != nil {
		return nil, fmt.Errorf("read embedded stylesheet: %w", err)
	}

	funcs := templateFuncs()

	overviewTmpl, err := parseTemplateSet(funcs, "templates/layout.html", "templates/overview.html")
	if err != nil {
		return nil, fmt.Errorf("parse overview template: %w", err)
	}
	yearTmpl, err := parseTemplateSet(funcs, "templates/layout.html", "templates/year.html")
	if err != nil {
		return nil, fmt.Errorf("parse year template: %w", err)
	}
	errorTmpl, err := parseTemplateSet(funcs, "templates/layout.html", "templates/error.html")
	if err != nil {
		return nil, fmt.Errorf("parse error template: %w", err)
	}

	return &Renderer{
		css:          template.CSS(cssBytes),
		overviewTmpl: overviewTmpl,
		yearTmpl:     yearTmpl,
		errorTmpl:    errorTmpl,
	}, nil
}

func parseTemplateSet(funcs template.FuncMap, files ...string) (*template.Template, error) {
	return template.New("layout.html").Funcs(funcs).ParseFS(embeddedAssets, files...)
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"formatPct":         formatPct,
		"pctCSS":            pctCSS,
		"formatUnixUTC":     formatUnixUTC,
		"formatUnixISO":     formatUnixISO,
		"formatAge":         formatAge,
		"statusLabel":       statusLabel,
		"phaseLabel":        phaseLabel,
		"sessionLabel":      sessionLabel,
		"solverStatusLabel": solverStatusLabel,
		"derefInt32":        derefInt32,
		"hasDuration":       hasDuration,
		"versionOrDash":     versionOrDash,
		"safeClass":         safeClass,
	}
}

// CSS returns the embedded AoC dark-theme stylesheet.
func (r *Renderer) CSS() template.CSS {
	return r.css
}

// RenderOverview renders the overview page into a buffer before returning bytes.
func (r *Renderer) RenderOverview(summary SummaryView) ([]byte, error) {
	data := overviewTemplateData{
		pageHeader: pageHeader{
			Title:             "Advent of Code Agentic — Dashboard",
			CSS:               r.css,
			ControllerVersion: summary.ControllerBuildVersion,
			SolverVersion:     summary.Pipeline.Solver.BuildVersion,
		},
		Summary: summary,
	}
	return executeBuffered(r.overviewTmpl, data)
}

// RenderYear renders the year drill-down page into a buffer before returning bytes.
func (r *Renderer) RenderYear(year YearView, nav NavMeta) ([]byte, error) {
	data := yearTemplateData{
		pageHeader: pageHeader{
			Title:             fmt.Sprintf("Year %d — Advent of Code Agentic", year.Year),
			CSS:               r.css,
			ControllerVersion: nav.ControllerVersion,
			SolverVersion:     nav.SolverVersion,
		},
		Year: year,
	}
	return executeBuffered(r.yearTmpl, data)
}

// RenderError renders an HTTP error page (such as 404 or 405) into a buffer.
func (r *Renderer) RenderError(data ErrorPageData) ([]byte, error) {
	title := strings.TrimSpace(data.Title)
	if title == "" {
		title = "Error"
	}
	tplData := errorTemplateData{
		pageHeader: pageHeader{
			Title:             fmt.Sprintf("%d %s — Advent of Code Agentic", data.StatusCode, title),
			CSS:               r.css,
			ControllerVersion: data.Nav.ControllerVersion,
			SolverVersion:     data.Nav.SolverVersion,
		},
		StatusCode: data.StatusCode,
		ErrorTitle: title,
		Message:    data.Message,
	}
	return executeBuffered(r.errorTmpl, tplData)
}

// RenderOverview renders the overview page using DefaultRenderer.
func RenderOverview(summary SummaryView) ([]byte, error) {
	return defaultRenderer.RenderOverview(summary)
}

// RenderYear renders a year drill-down page using DefaultRenderer.
func RenderYear(year YearView, nav NavMeta) ([]byte, error) {
	return defaultRenderer.RenderYear(year, nav)
}

// RenderError renders an error page using DefaultRenderer.
func RenderError(data ErrorPageData) ([]byte, error) {
	return defaultRenderer.RenderError(data)
}

func executeBuffered(tmpl *template.Template, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func formatPct(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}

func pctCSS(v float64) template.CSS {
	clamped := max(0.0, min(v, 100.0))
	return template.CSS(fmt.Sprintf("%.2f%%", clamped))
}

func formatUnixUTC(unixSec int64) string {
	if unixSec <= 0 {
		return "—"
	}
	return time.Unix(unixSec, 0).UTC().Format("2006-01-02 15:04:05 UTC")
}

func formatUnixISO(unixSec int64) string {
	if unixSec <= 0 {
		return ""
	}
	return time.Unix(unixSec, 0).UTC().Format(time.RFC3339)
}

func formatAge(seconds float64) string {
	if seconds <= 0 {
		return "0s"
	}
	total := int64(seconds)
	if total < 60 {
		return fmt.Sprintf("%ds", total)
	}
	if total < 3600 {
		return fmt.Sprintf("%dm %ds", total/60, total%60)
	}
	if total < 86400 {
		return fmt.Sprintf("%dh %dm", total/3600, (total%3600)/60)
	}
	return fmt.Sprintf("%dd %dh", total/86400, (total%86400)/3600)
}

func statusLabel(s string) string {
	switch s {
	case PartStatusSolved:
		return "Solved"
	case PartStatusAutoClaimed:
		return "Auto-claimed"
	case PartStatusActive:
		return "Active"
	case PartStatusStuck:
		return "Stuck"
	case PartStatusUnreleased:
		return "Unreleased"
	case PartStatusUnsolved:
		return "Unsolved"
	default:
		return s
	}
}

func phaseLabel(p string) string {
	switch p {
	case "coding":
		return "Coding"
	case "waiting_for_deploy":
		return "Waiting for Deploy"
	case "waiting_cooldown":
		return "Waiting Cooldown"
	case "validating":
		return "Validating"
	case "manual_followup":
		return "Manual Follow-up"
	default:
		return p
	}
}

func sessionLabel(s string) string {
	switch s {
	case "valid":
		return "Valid"
	case "expired":
		return "Expired"
	case "unconfigured":
		return "Unconfigured"
	default:
		return s
	}
}

func solverStatusLabel(s string) string {
	switch s {
	case "healthy":
		return "Healthy"
	case "unhealthy":
		return "Unhealthy"
	case "unregistered":
		return "Unregistered"
	default:
		return s
	}
}

func derefInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

func hasDuration(p *int64) bool {
	return p != nil
}

func versionOrDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "—"
	}
	return v
}

func safeClass(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

package aoc

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
)

const (
	// DefaultBaseURL is the default Advent of Code origin.
	DefaultBaseURL = "https://adventofcode.com"
	// DefaultContact is the default maintainer contact embedded in User-Agent.
	DefaultContact = "brotherlogic@gmail.com"
	// DefaultHTTPTimeout is the default timeout for outbound AoC HTTP requests.
	DefaultHTTPTimeout = 30 * time.Second

	maxResponseBytes = 16 << 20 // 16 MiB safety cap per AoC response
)

// HTTPConfig configures the Advent of Code HTTPClient.
type HTTPConfig struct {
	BaseURL    string
	Contact    string
	UserAgent  string
	HTTPClient *http.Client
	Throttle   *Throttle
}

// HTTPClient is the rate-limited AoCClient backed by net/http and DOM HTML parsers.
type HTTPClient struct {
	baseURL   string
	userAgent string
	client    *http.Client
	throttle  *Throttle
}

var _ AoCClient = (*HTTPClient)(nil)

// NewHTTPClient constructs an AoCClient using cfg with safe defaults and a
// non-redirecting CheckRedirect policy for direct login-redirect detection.
func NewHTTPClient(cfg HTTPConfig) *HTTPClient {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	contact := strings.TrimSpace(cfg.Contact)
	if contact == "" {
		contact = DefaultContact
	}
	ua := strings.TrimSpace(cfg.UserAgent)
	if ua == "" {
		ua = fmt.Sprintf("github.com/brotherlogic/adventofcode-agentic by %s", contact)
	}

	var hc http.Client
	if cfg.HTTPClient != nil {
		hc = *cfg.HTTPClient
	}
	if hc.Timeout <= 0 {
		hc.Timeout = DefaultHTTPTimeout
	}
	hc.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	return &HTTPClient{
		baseURL:   baseURL,
		userAgent: ua,
		client:    &hc,
		throttle:  cfg.Throttle,
	}
}

// FetchEvents retrieves and parses /events for the authenticated session.
func (c *HTTPClient) FetchEvents(ctx context.Context, session string) (*EventSummary, error) {
	status, body, err := c.doGet(ctx, session, "/events")
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("aoc: unexpected HTTP %d for /events", status)
	}
	return ParseEventsHTML(body)
}

// FetchSpec retrieves and parses the requested part of /{year}/day/{day}.
func (c *HTTPClient) FetchSpec(ctx context.Context, session string, year, day, part int32) (*Spec, error) {
	reqPath := fmt.Sprintf("/%d/day/%d", year, day)
	status, body, err := c.doGet(ctx, session, reqPath)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("aoc: unexpected HTTP %d for %s", status, reqPath)
	}
	return ParseSpecHTML(year, day, part, body)
}

// FetchInput retrieves /{year}/day/{day}/input verbatim without trimming.
func (c *HTTPClient) FetchInput(ctx context.Context, session string, year, day int32) ([]byte, error) {
	reqPath := fmt.Sprintf("/%d/day/%d/input", year, day)
	status, body, err := c.doGet(ctx, session, reqPath)
	if err != nil {
		return nil, err
	}
	if status == http.StatusBadRequest || status == http.StatusOK {
		if isUnauthenticatedInputBody(body) {
			return nil, ErrAuthExpired
		}
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("aoc: unexpected HTTP %d for %s", status, reqPath)
	}
	return body, nil
}

// FetchStars retrieves and parses /{year} calendar stars.
func (c *HTTPClient) FetchStars(ctx context.Context, session string, year int32) (*StarCalendar, error) {
	if puzzle.DaysInYear(year) <= 0 {
		return nil, fmt.Errorf("%w: invalid AoC year %d", ErrParseFailed, year)
	}
	reqPath := fmt.Sprintf("/%d", year)
	status, body, err := c.doGet(ctx, session, reqPath)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("aoc: unexpected HTTP %d for %s", status, reqPath)
	}
	return ParseCalendarHTML(year, body)
}

// SubmitAnswer submits an answer to POST /{year}/day/{day}/answer with
// request throttling, session sanitization, and HTML outcome classification.
func (c *HTTPClient) SubmitAnswer(ctx context.Context, session string, year, day, part int32, answer string) (*SubmitResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := puzzle.ValidateAoCKey(year, day, part); err != nil {
		return nil, err
	}
	trimmedSession := strings.TrimSpace(session)
	if trimmedSession == "" {
		return nil, ErrAuthExpired
	}
	trimmedAnswer := strings.TrimSpace(answer)
	if trimmedAnswer == "" {
		return nil, errors.New("aoc: answer must not be empty")
	}

	reqPath := fmt.Sprintf("/%d/day/%d/answer", year, day)
	formBody := fmt.Sprintf("level=%d&answer=%s", part, url.QueryEscape(trimmedAnswer))
	status, body, err := c.doRequest(
		ctx,
		http.MethodPost,
		trimmedSession,
		reqPath,
		"application/x-www-form-urlencoded",
		[]byte(formBody),
	)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("aoc: unexpected HTTP %d for %s", status, reqPath)
	}
	return ParseSubmitHTML(body)
}

func (c *HTTPClient) doGet(ctx context.Context, session, reqPath string) (int, []byte, error) {
	return c.doRequest(ctx, http.MethodGet, session, reqPath, "", nil)
}

func (c *HTTPClient) doRequest(ctx context.Context, method, session, reqPath, contentType string, reqBody []byte) (int, []byte, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}
	trimmedSession := strings.TrimSpace(session)
	if trimmedSession == "" {
		return 0, nil, ErrAuthExpired
	}

	if c.throttle != nil {
		if err := c.throttle.Wait(ctx); err != nil {
			return 0, nil, sanitizeSessionError(err, trimmedSession)
		}
	}

	var bodyReader io.Reader
	if reqBody != nil {
		bodyReader = bytes.NewReader(reqBody)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+reqPath, bodyReader)
	if err != nil {
		return 0, nil, sanitizeSessionError(fmt.Errorf("aoc: build request for %s: %w", reqPath, err), trimmedSession)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Cookie", "session="+trimmedSession)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, nil, sanitizeSessionError(fmt.Errorf("aoc: %s %s: %w", method, reqPath, err), trimmedSession)
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if readErr != nil {
		return resp.StatusCode, nil, sanitizeSessionError(fmt.Errorf("aoc: read body for %s: %w", reqPath, readErr), trimmedSession)
	}

	switch resp.StatusCode {
	case http.StatusMovedPermanently,
		http.StatusFound,
		http.StatusSeeOther,
		http.StatusTemporaryRedirect,
		http.StatusPermanentRedirect:
		loc := strings.ToLower(resp.Header.Get("Location"))
		if strings.Contains(loc, "/auth/") {
			return resp.StatusCode, body, ErrAuthExpired
		}
		return resp.StatusCode, body, fmt.Errorf("aoc: unexpected redirect HTTP %d for %s", resp.StatusCode, reqPath)
	case http.StatusNotFound:
		return resp.StatusCode, body, fmt.Errorf("%w: %s", ErrNotFound, reqPath)
	case http.StatusTooManyRequests:
		return resp.StatusCode, body, ErrRateLimited
	}

	if resp.StatusCode >= http.StatusInternalServerError {
		return resp.StatusCode, body, fmt.Errorf("aoc: upstream server error HTTP %d for %s", resp.StatusCode, reqPath)
	}

	return resp.StatusCode, body, nil
}

func isUnauthenticatedInputBody(body []byte) bool {
	return bytes.Contains(body, []byte("Please log in")) ||
		bytes.Contains(body, []byte("Puzzle inputs differ by user"))
}

func sanitizeSessionError(err error, session string) error {
	if err == nil || session == "" {
		return err
	}
	msg := err.Error()
	if !strings.Contains(msg, session) {
		return err
	}
	return fmt.Errorf("%s", strings.ReplaceAll(msg, session, "[REDACTED]"))
}

// Package aoc defines the Advent of Code HTTP client boundary for the controller.
package aoc

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotImplemented is returned by the M1 HTTP stub placeholder before M2 lands.
	ErrNotImplemented = errors.New("aoc: live HTTP client not implemented in M1")
	// ErrNotFound is returned when a requested AoC resource is not present.
	ErrNotFound = errors.New("aoc: resource not found")
	// ErrAuthExpired is returned when the AoC session cookie is missing, expired, or invalid.
	ErrAuthExpired = errors.New("aoc: session cookie expired or invalid")
	// ErrPart2Locked is returned when Part 2 has not yet been unlocked on AoC.
	ErrPart2Locked = errors.New("aoc: part 2 is not yet unlocked")
	// ErrRateLimited is returned when AoC responds with HTTP 429 Too Many Requests.
	ErrRateLimited = errors.New("aoc: upstream rate limited (HTTP 429)")
	// ErrParseFailed is returned when an AoC HTML response cannot be parsed.
	ErrParseFailed = errors.New("aoc: failed to parse HTML response")
)

// SubmitOutcome classifies the result of an Advent of Code answer submission.
type SubmitOutcome string

const (
	OutcomeCorrect       SubmitOutcome = "correct"
	OutcomeTooHigh       SubmitOutcome = "too_high"
	OutcomeTooLow        SubmitOutcome = "too_low"
	OutcomeWrong         SubmitOutcome = "wrong"
	OutcomeRateLimited   SubmitOutcome = "rate_limited"
	OutcomeAlreadySolved SubmitOutcome = "already_solved"
	OutcomeAuthExpired   SubmitOutcome = "auth_expired"
)

// Spec holds extracted puzzle specification prose for a single (year, day, part).
type Spec struct {
	Year  int32
	Day   int32
	Part  int32
	Prose string
}

// EventSummary holds total earned stars per AoC event year.
type EventSummary struct {
	YearStars map[int32]int32
}

// StarCalendar holds earned stars (0, 1, or 2) indexed by day for a year.
type StarCalendar struct {
	Year  int32
	Stars map[int32]int32
}

// SubmitResult captures the parsed outcome of an answer submission to AoC.
type SubmitResult struct {
	Outcome      SubmitOutcome
	WaitDuration time.Duration
	RawMessage   string
}

// AoCClient is the narrow Advent of Code boundary used by the controller.
type AoCClient interface {
	FetchEvents(ctx context.Context, session string) (*EventSummary, error)
	FetchSpec(ctx context.Context, session string, year, day, part int32) (*Spec, error)
	FetchInput(ctx context.Context, session string, year, day int32) ([]byte, error)
	FetchStars(ctx context.Context, session string, year int32) (*StarCalendar, error)
	SubmitAnswer(ctx context.Context, session string, year, day, part int32, answer string) (*SubmitResult, error)
}

// HTTPConfig configures the Advent of Code HTTP client (wired in M2).
type HTTPConfig struct {
	BaseURL       string
	UserAgent     string
	SessionCookie string
}

// StubHTTPClient is the M1 placeholder for the real AoC HTTP client.
type StubHTTPClient struct {
	cfg HTTPConfig
}

// NewHTTPClient constructs an M1 stub AoCClient that performs no network traffic.
func NewHTTPClient(cfg HTTPConfig) *StubHTTPClient {
	return &StubHTTPClient{cfg: cfg}
}

func (s *StubHTTPClient) FetchEvents(ctx context.Context, _ string) (*EventSummary, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) FetchSpec(ctx context.Context, _ string, _, _, _ int32) (*Spec, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) FetchInput(ctx context.Context, _ string, _, _ int32) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) FetchStars(ctx context.Context, _ string, _ int32) (*StarCalendar, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) SubmitAnswer(ctx context.Context, _ string, _, _, _ int32, _ string) (*SubmitResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

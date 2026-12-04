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
	FetchSpec(ctx context.Context, year, day, part int32) (*Spec, error)
	FetchInput(ctx context.Context, year, day int32) ([]byte, error)
	FetchStars(ctx context.Context, year int32) (*StarCalendar, error)
	SubmitAnswer(ctx context.Context, year, day, part int32, answer string) (*SubmitResult, error)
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

func (s *StubHTTPClient) FetchSpec(ctx context.Context, _, _, _ int32) (*Spec, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) FetchInput(ctx context.Context, _, _ int32) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) FetchStars(ctx context.Context, _ int32) (*StarCalendar, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

func (s *StubHTTPClient) SubmitAnswer(ctx context.Context, _, _, _ int32, _ string) (*SubmitResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, ErrNotImplemented
}

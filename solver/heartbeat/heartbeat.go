// Package heartbeat manages initial Controller registration with capped
// exponential backoff and periodic heartbeats for the Go Super Solver.
package heartbeat

import (
	"context"
	"log/slog"
	"time"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// DefaultInterval is used when a non-positive heartbeat interval is provided.
const DefaultInterval = 30 * time.Second

const defaultInitialBackoff = time.Second

// NextBackoff doubles current and caps the result at maxInterval.
func NextBackoff(current, maxInterval time.Duration) time.Duration {
	if current <= 0 {
		return maxInterval
	}
	if maxInterval > 0 && current >= maxInterval {
		return maxInterval
	}
	next := current * 2
	if maxInterval > 0 && (next <= 0 || next > maxInterval) {
		return maxInterval
	}
	return next
}

// Run immediately attempts Controller registration, retries initial failures
// with capped exponential backoff starting at 1s up to interval, and then sends
// periodic RegisterSolver heartbeats every interval until ctx is canceled.
func Run(
	ctx context.Context,
	registerFn func(context.Context, *pb.RegisterSolverRequest) error,
	buildVersion string,
	caps []*pb.PuzzleKey,
	interval time.Duration,
) {
	RunWithInitialBackoff(ctx, registerFn, buildVersion, caps, interval, defaultInitialBackoff)
}

// RunWithInitialBackoff behaves like Run while allowing callers (such as unit
// tests) to inject a custom initial retry backoff duration.
func RunWithInitialBackoff(
	ctx context.Context,
	registerFn func(context.Context, *pb.RegisterSolverRequest) error,
	buildVersion string,
	caps []*pb.PuzzleKey,
	interval time.Duration,
	initialBackoff time.Duration,
) {
	if registerFn == nil {
		slog.Warn("heartbeat loop skipped: registerFn is nil")
		return
	}
	if interval <= 0 {
		interval = DefaultInterval
	}
	if initialBackoff <= 0 {
		initialBackoff = defaultInitialBackoff
	}
	if initialBackoff > interval {
		initialBackoff = interval
	}

	// Phase 1: retry initial registration with capped exponential backoff.
	backoff := initialBackoff
	for {
		if ctx.Err() != nil {
			return
		}
		if err := registerFn(ctx, buildRequest(buildVersion, caps)); err == nil {
			break
		} else {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("initial solver registration failed, retrying",
				"error", err,
				"retry_in", backoff,
			)
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff = NextBackoff(backoff, interval)
	}

	// Phase 2: send periodic heartbeats so Controller restarts heal automatically.
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := registerFn(ctx, buildRequest(buildVersion, caps)); err != nil {
				if ctx.Err() != nil {
					return
				}
				slog.Warn("solver heartbeat registration failed, will retry on next tick",
					"error", err,
					"interval", interval,
				)
			}
		}
	}
}

func buildRequest(buildVersion string, caps []*pb.PuzzleKey) *pb.RegisterSolverRequest {
	cloned := make([]*pb.PuzzleKey, 0, len(caps))
	for _, k := range caps {
		if k == nil {
			continue
		}
		cloned = append(cloned, &pb.PuzzleKey{
			Year: k.GetYear(),
			Day:  k.GetDay(),
			Part: k.GetPart(),
		})
	}
	return &pb.RegisterSolverRequest{
		BuildVersion: buildVersion,
		Capabilities: cloned,
	}
}

// Package state tracks the live registration, capabilities, and heartbeat
// staleness of the Super Solver in Controller memory.
package state

import (
	"slices"
	"sync"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// DefaultStalenessThreshold is the default grace window (3x the 30s heartbeat
// interval) after which a registered solver without a fresh heartbeat is
// considered stale/unhealthy.
const DefaultStalenessThreshold = 90 * time.Second

// Snapshot represents a point-in-time view of the tracked Super Solver state.
type Snapshot struct {
	Registered   bool
	Healthy      bool
	BuildVersion string
	Capabilities []*pb.PuzzleKey
	LastSeen     time.Time
	HeartbeatAge time.Duration
}

// Tracker maintains thread-safe in-memory solver registration and staleness
// state using an injectable clock for deterministic testing.
type Tracker struct {
	mu                 sync.RWMutex
	stalenessThreshold time.Duration
	now                func() time.Time

	registered   bool
	buildVersion string
	capabilities []*pb.PuzzleKey
	lastSeen     time.Time
}

// NewTracker constructs a Tracker with the given staleness threshold and clock.
// Non-positive thresholds fall back to DefaultStalenessThreshold and a nil
// clock defaults to time.Now.
func NewTracker(stalenessThreshold time.Duration, now func() time.Time) *Tracker {
	if stalenessThreshold <= 0 {
		stalenessThreshold = DefaultStalenessThreshold
	}
	if now == nil {
		now = time.Now
	}
	return &Tracker{
		stalenessThreshold: stalenessThreshold,
		now:                now,
	}
}

// Register atomically replaces the active solver version and normalized
// capability list, recording lastSeen from the tracker's clock.
func (t *Tracker) Register(buildVersion string, caps []*pb.PuzzleKey) time.Time {
	normalized := normalizeCapabilities(caps)

	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	t.registered = true
	t.buildVersion = buildVersion
	t.capabilities = normalized
	t.lastSeen = now
	return now
}

// Status returns an atomic snapshot of the solver's registration state,
// computed heartbeat age, and current health.
func (t *Tracker) Status() Snapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if !t.registered {
		return Snapshot{
			Capabilities: []*pb.PuzzleKey{},
		}
	}

	age := max(t.now().Sub(t.lastSeen), 0)
	return Snapshot{
		Registered:   true,
		Healthy:      age <= t.stalenessThreshold,
		BuildVersion: t.buildVersion,
		Capabilities: cloneCapabilities(t.capabilities),
		LastSeen:     t.lastSeen,
		HeartbeatAge: age,
	}
}

func normalizeCapabilities(caps []*pb.PuzzleKey) []*pb.PuzzleKey {
	if normalized, err := puzzle.NormalizeKeys(caps); err == nil {
		return normalized
	}

	out := make([]*pb.PuzzleKey, 0, len(caps))
	for _, k := range caps {
		if k == nil {
			continue
		}
		out = append(out, &pb.PuzzleKey{
			Year: k.GetYear(),
			Day:  k.GetDay(),
			Part: k.GetPart(),
		})
	}
	slices.SortFunc(out, puzzle.CompareKeys)
	out = slices.CompactFunc(out, func(a, b *pb.PuzzleKey) bool {
		return puzzle.CompareKeys(a, b) == 0
	})
	return out
}

func cloneCapabilities(caps []*pb.PuzzleKey) []*pb.PuzzleKey {
	out := make([]*pb.PuzzleKey, len(caps))
	for i, k := range caps {
		out[i] = &pb.PuzzleKey{
			Year: k.GetYear(),
			Day:  k.GetDay(),
			Part: k.GetPart(),
		}
	}
	return out
}

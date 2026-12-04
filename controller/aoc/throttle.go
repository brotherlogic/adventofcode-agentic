package aoc

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/controller/store"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/protobuf/proto"
)

const (
	// ThrottleKey is the pstore key used to persist AoC outbound request timing across restarts.
	ThrottleKey = "adventofcode-agentic/aoc/throttle"
	// DefaultMinInterval is the default minimum spacing enforced between outbound AoC requests.
	DefaultMinInterval = 5 * time.Second
)

// Throttle serializes outbound AoC requests and enforces a restart-persistent
// minimum interval backed by store.Store.
type Throttle struct {
	mu          sync.Mutex
	store       store.Store
	minInterval time.Duration
	now         func() time.Time
	sleep       func(context.Context, time.Duration) error
}

// NewThrottle constructs a persistent rate limiter using st, minInterval
// (defaulting to DefaultMinInterval when <= 0), and now (defaulting to time.Now when nil).
func NewThrottle(st store.Store, minInterval time.Duration, now func() time.Time) *Throttle {
	if minInterval <= 0 {
		minInterval = DefaultMinInterval
	}
	if now == nil {
		now = time.Now
	}
	return &Throttle{
		store:       st,
		minInterval: minInterval,
		now:         now,
		sleep:       defaultSleep,
	}
}

func defaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Wait blocks until the minimum request interval has elapsed since the last recorded
// AoC request, persisting the updated timestamp before returning.
func (t *Throttle) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	if t.store == nil {
		return errors.New("aoc: throttle store is nil")
	}

	state := &pb.StoredThrottleState{}
	raw, err := t.store.Read(ctx, ThrottleKey)
	if err == nil {
		if uerr := proto.Unmarshal(raw, state); uerr != nil {
			return fmt.Errorf("aoc: unmarshal throttle state: %w", uerr)
		}
	} else if !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("aoc: read throttle state: %w", err)
	}

	if lastNano := state.GetLastRequestUnixNano(); lastNano > 0 {
		until := time.Unix(0, lastNano).Add(t.minInterval)
		if remaining := until.Sub(t.now()); remaining > 0 {
			if err := t.sleep(ctx, remaining); err != nil {
				return err
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	state.LastRequestUnixNano = t.now().UnixNano()
	data, err := proto.Marshal(state)
	if err != nil {
		return fmt.Errorf("aoc: marshal throttle state: %w", err)
	}
	if err := t.store.Write(ctx, ThrottleKey, data); err != nil {
		return fmt.Errorf("aoc: write throttle state: %w", err)
	}
	return nil
}

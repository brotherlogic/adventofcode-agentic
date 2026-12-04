package vault

import (
	"context"
	"fmt"
	"sync"
)

// Singleflight coalesces concurrent operations on the same key while isolating
// each caller's context cancellation from other active waiters.
type Singleflight struct {
	mu    sync.Mutex
	calls map[string]*flightCall
}

type flightGroup = Singleflight

type flightCall struct {
	done     chan struct{}
	val      any
	err      error
	waiters  int
	finished bool
	cancel   context.CancelFunc
}

// Do executes fn at most once concurrently per key. Concurrent callers with the
// same key share the in-flight execution; distinct keys run in parallel.
// Canceling a caller's ctx unblocks that caller with ctx.Err() without aborting
// the shared fn unless all waiters have canceled before completion.
func (g *Singleflight) Do(ctx context.Context, key string, fn func(context.Context) (any, error)) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*flightCall)
	}
	call, ok := g.calls[key]
	if ok {
		call.waiters++
		g.mu.Unlock()
	} else {
		flightCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		call = &flightCall{
			done:    make(chan struct{}),
			waiters: 1,
			cancel:  cancel,
		}
		g.calls[key] = call
		g.mu.Unlock()

		go func() {
			defer cancel()
			var val any
			var err error
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("vault: singleflight panic: %v", r)
				}
				g.mu.Lock()
				call.val = val
				call.err = err
				call.finished = true
				if g.calls[key] == call {
					delete(g.calls, key)
				}
				close(call.done)
				g.mu.Unlock()
			}()
			val, err = fn(flightCtx)
		}()
	}

	select {
	case <-call.done:
		return call.val, call.err
	case <-ctx.Done():
		g.mu.Lock()
		call.waiters--
		if call.waiters == 0 && !call.finished {
			if g.calls[key] == call {
				delete(g.calls, key)
			}
			call.cancel()
		}
		g.mu.Unlock()
		return nil, ctx.Err()
	}
}

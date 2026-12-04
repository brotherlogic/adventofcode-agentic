// Package registry provides a thread-safe puzzle solver registry keyed by
// (Year, Day, Part) coordinates.
package registry

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
)

// SolveFunc executes a puzzle solver for the given input and returns its answer.
type SolveFunc func(ctx context.Context, input string) (string, error)

// Key uniquely identifies an Advent of Code puzzle coordinate.
type Key struct {
	Year int32
	Day  int32
	Part int32
}

// Registry stores puzzle solvers indexed by Key in a thread-safe map.
type Registry struct {
	mu      sync.RWMutex
	solvers map[Key]SolveFunc
}

var defaultRegistry = New()

// New returns an initialized empty Registry.
func New() *Registry {
	return &Registry{
		solvers: make(map[Key]SolveFunc),
	}
}

// Default returns the package-level default Registry used by self-registering
// puzzle packages.
func Default() *Registry {
	return defaultRegistry
}

// Register adds a solver function to the package-level default Registry.
// It panics if fn is nil or if the key is already registered.
func Register(year, day, part int32, fn SolveFunc) {
	defaultRegistry.Register(year, day, part, fn)
}

// Register adds a solver function for (year, day, part) to the registry.
// It panics on nil fn or duplicate key registration so collisions fail fast
// during init() or test setup.
func (r *Registry) Register(year, day, part int32, fn SolveFunc) {
	if fn == nil {
		panic(fmt.Sprintf("registry: nil solve function for (%d, %d, %d)", year, day, part))
	}

	key := Key{Year: year, Day: day, Part: part}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.solvers == nil {
		r.solvers = make(map[Key]SolveFunc)
	}
	if _, exists := r.solvers[key]; exists {
		panic(fmt.Sprintf("registry: duplicate puzzle registration for (%d, %d, %d)", year, day, part))
	}
	r.solvers[key] = fn
}

// Lookup returns the registered SolveFunc for key, if present.
func (r *Registry) Lookup(key Key) (SolveFunc, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	fn, ok := r.solvers[key]
	return fn, ok
}

// Capabilities returns all registered puzzle keys sorted deterministically by
// (Year, Day, Part).
func (r *Registry) Capabilities() []Key {
	r.mu.RLock()
	keys := make([]Key, 0, len(r.solvers))
	for k := range r.solvers {
		keys = append(keys, k)
	}
	r.mu.RUnlock()

	slices.SortFunc(keys, func(a, b Key) int {
		if c := cmp.Compare(a.Year, b.Year); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Day, b.Day); c != 0 {
			return c
		}
		return cmp.Compare(a.Part, b.Part)
	})
	return keys
}

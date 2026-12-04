package registry

import (
	"context"
	"slices"
	"sync"
	"testing"
)

func TestRegistryLookupHitAndMiss(t *testing.T) {
	r := New()

	if fn, ok := r.Lookup(Key{Year: 0, Day: 0, Part: 1}); ok || fn != nil {
		t.Fatalf("expected miss on empty registry, got (%v, %v)", fn, ok)
	}

	r.Register(2024, 1, 1, func(_ context.Context, input string) (string, error) {
		return "2024:" + input, nil
	})
	r.Register(0, 0, 1, func(_ context.Context, _ string) (string, error) {
		return "123", nil
	})

	fn, ok := r.Lookup(Key{Year: 2024, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected hit for (2024, 1, 1), got (%v, %v)", fn, ok)
	}
	got, err := fn(context.Background(), "abc")
	if err != nil || got != "2024:abc" {
		t.Fatalf("unexpected result from (2024, 1, 1): got (%q, %v)", got, err)
	}

	fn0, ok := r.Lookup(Key{Year: 0, Day: 0, Part: 1})
	if !ok || fn0 == nil {
		t.Fatalf("expected hit for (0, 0, 1), got (%v, %v)", fn0, ok)
	}
	got0, err := fn0(context.Background(), "")
	if err != nil || got0 != "123" {
		t.Fatalf("unexpected result from (0, 0, 1): got (%q, %v)", got0, err)
	}

	if fnMiss, ok := r.Lookup(Key{Year: 2024, Day: 1, Part: 2}); ok || fnMiss != nil {
		t.Fatalf("expected miss for unregistered (2024, 1, 2), got (%v, %v)", fnMiss, ok)
	}
}

func TestRegistryCapabilitiesDeterministicOrder(t *testing.T) {
	r := New()
	noop := func(_ context.Context, _ string) (string, error) { return "", nil }

	r.Register(2024, 2, 1, noop)
	r.Register(0, 0, 1, noop)
	r.Register(2023, 25, 2, noop)
	r.Register(2024, 1, 2, noop)
	r.Register(2024, 1, 1, noop)

	want := []Key{
		{Year: 0, Day: 0, Part: 1},
		{Year: 2023, Day: 25, Part: 2},
		{Year: 2024, Day: 1, Part: 1},
		{Year: 2024, Day: 1, Part: 2},
		{Year: 2024, Day: 2, Part: 1},
	}

	got := r.Capabilities()
	if !slices.Equal(got, want) {
		t.Fatalf("Capabilities() = %v, want %v", got, want)
	}

	// Mutating returned slice must not affect subsequent calls.
	got[0] = Key{Year: 9999, Day: 99, Part: 9}
	gotAgain := r.Capabilities()
	if !slices.Equal(gotAgain, want) {
		t.Fatalf("Capabilities() after external mutation = %v, want %v", gotAgain, want)
	}
}

func TestRegistryDuplicatePanics(t *testing.T) {
	r := New()
	noop := func(_ context.Context, _ string) (string, error) { return "", nil }
	r.Register(0, 0, 1, noop)

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on duplicate key registration, got none")
		}
	}()
	r.Register(0, 0, 1, noop)
}

func TestRegistryNilFuncPanics(t *testing.T) {
	r := New()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on nil solve function, got none")
		}
	}()
	r.Register(0, 0, 1, nil)
}

func TestDefaultRegistryHelpers(t *testing.T) {
	def := Default()
	if def == nil {
		t.Fatal("Default() returned nil")
	}

	testKey := Key{Year: 9999, Day: 1, Part: 1}
	Register(testKey.Year, testKey.Day, testKey.Part, func(_ context.Context, _ string) (string, error) {
		return "ok", nil
	})

	fn, ok := def.Lookup(testKey)
	if !ok || fn == nil {
		t.Fatalf("expected Default().Lookup(%v) to succeed", testKey)
	}
	got, err := fn(context.Background(), "")
	if err != nil || got != "ok" {
		t.Fatalf("Default() registered solver returned (%q, %v), want (\"ok\", nil)", got, err)
	}
}

func TestRegistryConcurrentAccess(t *testing.T) {
	r := New()
	r.Register(0, 0, 1, func(_ context.Context, _ string) (string, error) {
		return "123", nil
	})

	const workers = 16
	const iterations = 100
	var wg sync.WaitGroup
	wg.Add(workers * 3)

	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				fn, ok := r.Lookup(Key{Year: 0, Day: 0, Part: 1})
				if !ok || fn == nil {
					t.Errorf("concurrent Lookup failed")
					return
				}
			}
		}()

		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				caps := r.Capabilities()
				if len(caps) == 0 {
					t.Errorf("concurrent Capabilities returned empty")
					return
				}
			}
		}()

		go func(id int) {
			defer wg.Done()
			r.Register(int32(2000+id), 1, 1, func(_ context.Context, _ string) (string, error) {
				return "done", nil
			})
		}(w)
	}

	wg.Wait()
}

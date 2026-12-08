package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1ParseDoorID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain", input: "abc", want: "abc"},
		{name: "trailing_newline", input: "abc\n", want: "abc"},
		{name: "surrounding_whitespace_crlf", input: "  abc\r\n", want: "abc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDay05DoorID(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 1) to be registered")
	}

	t.Run("sample_abc_full", func(t *testing.T) {
		got, err := fn(context.Background(), "abc")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "18f47a30" {
			t.Fatalf("got %q, want %q", got, "18f47a30")
		}
	})

	t.Run("sample_abc_first_three", func(t *testing.T) {
		got, err := mineDay05Part1(context.Background(), "abc", 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "18f" {
			t.Fatalf("got %q, want %q", got, "18f")
		}
	})

	t.Run("prefix_fast_match", func(t *testing.T) {
		got, err := mineDay05Part1(context.Background(), "abc323192", 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})
}

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 2) to be registered")
	}

	t.Run("sample_abc_full", func(t *testing.T) {
		got, err := fn(context.Background(), "abc")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "05ace8e3" {
			t.Fatalf("got %q, want %q", got, "05ace8e3")
		}
	})

	t.Run("sample_abc_pos1_and_pos4", func(t *testing.T) {
		got, err := mineDay05Part2Mask(context.Background(), "abc", (1<<1)|(1<<4))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "_5__e___" {
			t.Fatalf("got %q, want %q", got, "_5__e___")
		}
	})

	t.Run("prefix_fast_match", func(t *testing.T) {
		got, err := mineDay05Part2Mask(context.Background(), "abc323192", 1<<1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "_5______" {
			t.Fatalf("got %q, want %q", got, "_5______")
		}
	})
}

func TestDay05Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "abc")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

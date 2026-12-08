package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample_impossible", input: "5 10 25", want: "0"},
		{name: "single_valid", input: "3 4 5", want: "1"},
		{name: "degenerate_equality_all_permutations", input: "5 5 10\n10 5 5\n5 10 5", want: "0"},
		{name: "impossible_all_orderings", input: "5 10 25\n25 5 10\n5 25 10", want: "0"},
		{name: "mixed_whitespace_crlf_blank_lines", input: "  5  10  25 \r\n\n  3   4   5\r\n\t7 10 5\n  1 2 3\n", want: "2"},
		{name: "non_positive_sides_impossible", input: "0 5 5\n-3 4 5\n3 4 5", want: "1"},
		{name: "equilateral", input: "10 10 10", want: "1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "too_few_sides", input: "3 4"},
		{name: "too_many_sides", input: "3 4 5 6"},
		{name: "non_integer_token", input: "3 four 5"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3 4 5")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

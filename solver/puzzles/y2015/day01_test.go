package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: "0"},
		{name: "balanced_nested", input: "(())", want: "0"},
		{name: "balanced_pairs", input: "()()", want: "0"},
		{name: "three_up", input: "(((", want: "3"},
		{name: "mixed_three_up", input: "(()(()(", want: "3"},
		{name: "basement_then_three_up", input: "))(((((", want: "3"},
		{name: "basement_one", input: "())", want: "-1"},
		{name: "basement_one_alt", input: "))(", want: "-1"},
		{name: "basement_three", input: ")))", want: "-3"},
		{name: "basement_three_mixed", input: ")())())", want: "-3"},
		{name: "trailing_crlf", input: "(((\r\n", want: "3"},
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

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "(((")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

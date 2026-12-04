package y0000

import (
	"context"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay00Part1Registered(t *testing.T) {
	key := registry.Key{Year: 0, Day: 0, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (0, 0, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay00Part1DeterministicInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 0, Day: 0, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (0, 0, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace", input: "   \t\n  "},
		{name: "multiline", input: "line 1\nline 2\nline 3\n"},
		{name: "binary_non_utf8", input: string([]byte{0x00, 0xff, 0xfe, 0x80, 0x01})},
		{name: "arbitrary_text", input: "hello advent of code 2025"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "123" {
				t.Fatalf("got %q, want %q", got, "123")
			}
		})
	}
}

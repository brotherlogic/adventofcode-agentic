package y2026

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestSolveDay02Part1Samples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "obbvb", input: "obbvb\n", want: "16"},
		{name: "roygbv", input: "roygbv\n", want: "11"},
		{name: "vbgyor", input: "vbgyor\n", want: "30"},
		{name: "vvvvvv", input: "vvvvvv\n", want: "35"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay02Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay02Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single r", input: "r", want: "6"},
		{name: "single o", input: "o", want: "1"},
		{name: "single y", input: "y", want: "2"},
		{name: "single g", input: "g", want: "3"},
		{name: "single b", input: "b", want: "4"},
		{name: "single v", input: "v", want: "5"},
		{name: "repeated same color", input: "rr", want: "12"},
		{name: "whitespace crlf and multiline", input: "  obb\r\nvb \n", want: "16"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay02Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay02Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \t\r\n "},
		{name: "unknown letter", input: "obxvb"},
		{name: "uppercase letter", input: "Obbvb"},
		{name: "digit", input: "obb1b"},
		{name: "punctuation", input: "obb,vb"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay02Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay02Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay02Part1(ctx, "obbvb"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay02Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 2, 1) to be registered")
	}

	got, err := fn(context.Background(), "obbvb")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestSolveDay02Part2Samples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "rybryb", input: "rybryb\n", want: "32"},
		{name: "vrvbvg", input: "vrvbvg\n", want: "33"},
		{name: "groovyyoyo", input: "groovyyoyo\n", want: "55"},
		{name: "roygbvroygbvroygbv", input: "roygbvroygbvroygbv\n", want: "103"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay02Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay02Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single r", input: "r", want: "6"},
		{name: "single o", input: "o", want: "1"},
		{name: "single y", input: "y", want: "2"},
		{name: "single g", input: "g", want: "3"},
		{name: "single b", input: "b", want: "4"},
		{name: "single v", input: "v", want: "5"},
		{name: "no red oy", input: "oy", want: "7"},
		{name: "no red oob", input: "oob", want: "13"},
		{name: "no red vvvvvv", input: "vvvvvv", want: "35"},
		{name: "repeated same color", input: "rr", want: "12"},
		{name: "whitespace crlf and multiline", input: "  ryb\r\nryb \n", want: "32"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay02Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay02Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \t\r\n "},
		{name: "unknown letter", input: "ryxryb"},
		{name: "uppercase letter", input: "Rybryb"},
		{name: "digit", input: "ryb1b"},
		{name: "punctuation", input: "ryb,ryb"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay02Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay02Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay02Part2(ctx, "rybryb"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 2, 2) to be registered")
	}

	got, err := fn(context.Background(), "rybryb")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "32" {
		t.Fatalf("got %q, want %q", got, "32")
	}
}

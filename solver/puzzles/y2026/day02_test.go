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

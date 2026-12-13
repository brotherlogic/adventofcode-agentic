package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17SampleInput = ">>><<><>><<<>><>>><<<>>><<<><<<>><>><<>>"

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part1Sample(t *testing.T) {
	got, err := solveDay17Part1(context.Background(), day17SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3068" {
		t.Fatalf("got %q, want %q", got, "3068")
	}
}

func TestDay17Part1SampleProgression(t *testing.T) {
	cases := []struct {
		rocks int
		want  int
	}{
		{rocks: 0, want: 0},
		{rocks: 1, want: 1},
		{rocks: 2, want: 4},
		{rocks: 3, want: 6},
		{rocks: 4, want: 7},
		{rocks: 5, want: 9},
		{rocks: 6, want: 10},
		{rocks: 7, want: 13},
		{rocks: 8, want: 15},
		{rocks: 9, want: 17},
		{rocks: 10, want: 17},
		{rocks: 2022, want: 3068},
	}

	for _, tc := range cases {
		got, err := simulateDay17(context.Background(), day17SampleInput, tc.rocks)
		if err != nil {
			t.Fatalf("simulateDay17(%d) unexpected error: %v", tc.rocks, err)
		}
		if got != tc.want {
			t.Fatalf("simulateDay17(%d) = %d, want %d", tc.rocks, got, tc.want)
		}
	}
}

func TestDay17Part1EdgeCases(t *testing.T) {
	t.Run("surrounding whitespace and CRLF", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), "  \r\n"+day17SampleInput+"\r\n  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3068" {
			t.Fatalf("got %q, want %q", got, "3068")
		}
	})

	t.Run("single rock height", func(t *testing.T) {
		for _, jets := range []string{"<", ">"} {
			got, err := simulateDay17(context.Background(), jets, 1)
			if err != nil {
				t.Fatalf("simulateDay17(%q, 1) unexpected error: %v", jets, err)
			}
			if got != 1 {
				t.Fatalf("simulateDay17(%q, 1) = %d, want 1", jets, got)
			}
		}
	})

	t.Run("two rocks against left or right wall", func(t *testing.T) {
		for _, jets := range []string{"<", ">"} {
			got, err := simulateDay17(context.Background(), jets, 2)
			if err != nil {
				t.Fatalf("simulateDay17(%q, 2) unexpected error: %v", jets, err)
			}
			if got != 4 {
				t.Fatalf("simulateDay17(%q, 2) = %d, want 4", jets, got)
			}
		}
	})
}

func TestDay17Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
		rocks int
	}{
		{
			name:  "empty input",
			input: "",
			rocks: 2022,
		},
		{
			name:  "whitespace only",
			input: " \n\t\r\n ",
			rocks: 2022,
		},
		{
			name:  "invalid letter in jets",
			input: ">>x<<",
			rocks: 2022,
		},
		{
			name:  "space inside jets",
			input: ">> <<",
			rocks: 2022,
		},
		{
			name:  "newline inside jets",
			input: ">\n<",
			rocks: 2022,
		},
		{
			name:  "negative rock count",
			input: "<>",
			rocks: -1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := simulateDay17(context.Background(), tc.input, tc.rocks); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay17Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part1(ctx, day17SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

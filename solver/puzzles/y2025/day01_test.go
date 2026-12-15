package y2025

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day01SampleInput = `L68
L30
R48
L5
R60
L55
L1
L99
R14
L82
`

func TestSolveDay01Part1Sample(t *testing.T) {
	got, err := solveDay01Part1(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestSolveDay01Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "left exact to zero",
			input: "L50\n",
			want:  "1",
		},
		{
			name:  "right exact to zero",
			input: "R50\n",
			want:  "1",
		},
		{
			name:  "wrap left past zero and right back to zero",
			input: "L51\nR1\n",
			want:  "1",
		},
		{
			name:  "wrap right past 99 and left back to zero",
			input: "R51\nL1\n",
			want:  "1",
		},
		{
			name:  "full circles stay at start 50",
			input: "R100\nL100\nR200\nL300\n",
			want:  "0",
		},
		{
			name:  "multi-turn hits zero repeatedly",
			input: "R150\nL200\nR300\nL250\n",
			want:  "3",
		},
		{
			name:  "large distances modulo 100",
			input: "R1000000000050\nL1000000000000\nL1000000000050\nR1000000000050\n",
			want:  "3",
		},
		{
			name:  "zero distance at non-zero and at zero",
			input: "L0\nR0\nL50\nL0\nR0\n",
			want:  "3",
		},
		{
			name:  "crlf cr blank lines and whitespace",
			input: "\r\n  L50  \r\n\r\n\tR100\t\rL100\r\n\n",
			want:  "3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay01Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay01Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n "},
		{name: "single char direction only", input: "L\n"},
		{name: "unknown direction uppercase", input: "U10\n"},
		{name: "lowercase direction", input: "l10\n"},
		{name: "negative distance", input: "L-5\n"},
		{name: "plus sign distance", input: "R+5\n"},
		{name: "non-numeric distance", input: "Rabc\n"},
		{name: "underscore in distance", input: "R1_0\n"},
		{name: "extra whitespace token", input: "R 10\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay01Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay01Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay01Part1(ctx, day01SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay01Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 1, 1) to be registered")
	}
	got, err := fn(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

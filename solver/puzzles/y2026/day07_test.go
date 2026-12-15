package y2026

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestSolveDay07Part1Sample(t *testing.T) {
	got, err := solveDay07Part1(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

func TestSolveDay07Part1EdgeCases(t *testing.T) {
	bigChain := func() string {
		const steps = 5000
		// Build valid uppercase names using base-26 encoding.
		nameOf := func(idx int) string {
			var buf [6]byte
			v := idx
			for p := 5; p >= 0; p-- {
				buf[p] = byte('A' + (v % 26))
				v /= 26
			}
			return string(buf[:])
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "%s is at 10,-20\n", nameOf(0))
		for i := 1; i < steps; i++ {
			fmt.Fprintf(&sb, "%s is +1,-2 from %s\n", nameOf(i), nameOf(i-1))
		}
		fmt.Fprintf(&sb, "SHOVEL is +1,-2 from %s\n", nameOf(steps-1))
		return sb.String()
	}()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "direct origin",
			input: "SHOVEL is at 0,0\n",
			want:  "0,0",
		},
		{
			name:  "direct negative coordinates",
			input: "SHOVEL is at -5,-10\n",
			want:  "-5,-10",
		},
		{
			name:  "reverse offset deduction",
			input: "A is at 10,20\nA is +2,-3 from SHOVEL\n",
			want:  "8,23",
		},
		{
			name:  "reverse midpoint deduction",
			input: "M is between SHOVEL and A\nM is at 10,20\nA is at 4,6\n",
			want:  "16,34",
		},
		{
			name:  "degenerate midpoint both refs same",
			input: "SHOVEL is between A and A\nA is at 7,-9\n",
			want:  "7,-9",
		},
		{
			name:  "degenerate midpoint target equals ref",
			input: "A is between A and SHOVEL\nA is at 7,-9\n",
			want:  "7,-9",
		},
		{
			name:  "intermediate half-integer resolving to integer shovel",
			input: "A is at 0,0\nB is at 1,0\nC is at 2,0\nP is between A and B\nQ is between B and C\nSHOVEL is between P and Q\n",
			want:  "1,0",
		},
		{
			name:  "coupled linear system requiring RREF",
			input: "A is at 0,0\nB is at 30,60\nSHOVEL is between A and X\nX is between SHOVEL and B\n",
			want:  "10,20",
		},
		{
			name:  "coupled linear system with attached free variable",
			input: "A is at 0,0\nB is at 30,60\nSHOVEL is between A and X\nX is between SHOVEL and B\nW is between SHOVEL and FREE\n",
			want:  "10,20",
		},
		{
			name:  "large coordinates exceeding int64 and uint64",
			input: "A is at 100000000000000000000,-100000000000000000000\nSHOVEL is +1,-2 from A\n",
			want:  "100000000000000000001,-100000000000000000002",
		},
		{
			name:  "unrelated dangling and cyclic components ignored",
			input: "G is +0,-0 from H\nU is +1,+1 from V\nV is +1,+1 from U\nSHOVEL is at 42,99\n",
			want:  "42,99",
		},
		{
			name:  "deep iterative chain",
			input: bigChain,
			want:  "5010,-10020",
		},
		{
			name:  "crlf cr blank lines and extra spaces",
			input: "\r\n  A   is  at   10,20 \r\n\r\n\tSHOVEL is -3,+4 from A\r\n\n",
			want:  "7,24",
		},
		{
			name:  "self-consistent redundant constraints",
			input: "SHOVEL is +0,-0 from SHOVEL\nSHOVEL is at 5,6\nSHOVEL is at +5,+6\n",
			want:  "5,6",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay07Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \n\t\r\n "},
		{name: "missing SHOVEL", input: "A is at 1,2\nB is +3,+4 from A\n"},
		{name: "underdetermined offset", input: "SHOVEL is +1,+2 from MISSING\n"},
		{name: "underdetermined midpoint", input: "A is at 1,2\nSHOVEL is between A and MISSING\n"},
		{name: "non-integer final coordinate", input: "A is at 0,0\nB is at 1,0\nSHOVEL is between A and B\n"},
		{name: "conflicting direct positions", input: "SHOVEL is at 1,2\nSHOVEL is at 3,4\n"},
		{name: "conflicting offsets", input: "A is at 0,0\nSHOVEL is +1,+1 from A\nSHOVEL is +2,+2 from A\n"},
		{name: "inconsistent self-offset", input: "SHOVEL is +1,+0 from SHOVEL\n"},
		{name: "inconsistent linear cycle", input: "SHOVEL is between A and B\nA is +2,+0 from B\nB is +2,+0 from A\n"},
		{name: "lowercase location name", input: "shovel is at 1,2\n"},
		{name: "digits in location name", input: "A1 is at 1,2\nSHOVEL is +0,+0 from A1\n"},
		{name: "missing comma in coords", input: "SHOVEL is at 1 2\n"},
		{name: "extra comma in coords", input: "SHOVEL is at 1,2,3\n"},
		{name: "space around comma in coords", input: "SHOVEL is at 1, 2\n"},
		{name: "non-numeric coord", input: "SHOVEL is at 1,abc\n"},
		{name: "underscore in coord", input: "SHOVEL is at 1_000,2\n"},
		{name: "wrong keyword", input: "SHOVEL are at 1,2\n"},
		{name: "wrong field count for at", input: "SHOVEL is at 1,2 extra\n"},
		{name: "wrong field count for from", input: "SHOVEL is +1,+2 to A\n"},
		{name: "wrong keyword for between", input: "SHOVEL is between A or B\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay07Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay07Part1(ctx, day07SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay07Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 7, 1) to be registered")
	}
	got, err := fn(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

package y2025

import (
	"context"
	"errors"
	"strconv"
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

func TestSolveDay01Part2Sample(t *testing.T) {
	got, err := solveDay01Part2(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestSolveDay01Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "multi-turn right 1000 from 50",
			input: "R1000\n",
			want:  "10",
		},
		{
			name:  "multi-turn left 1000 from 50",
			input: "L1000\n",
			want:  "10",
		},
		{
			name:  "multi-turn right 1050 from 50",
			input: "R1050\n",
			want:  "11",
		},
		{
			name:  "multi-turn right 1049 from 50",
			input: "R1049\n",
			want:  "10",
		},
		{
			name:  "multi-turn right 1051 from 50",
			input: "R1051\n",
			want:  "11",
		},
		{
			name:  "multi-turn left 1050 from 50",
			input: "L1050\n",
			want:  "11",
		},
		{
			name:  "multi-turn left 1049 from 50",
			input: "L1049\n",
			want:  "10",
		},
		{
			name:  "multi-turn left 1051 from 50",
			input: "L1051\n",
			want:  "11",
		},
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
			name:  "left near miss from 50",
			input: "L49\n",
			want:  "0",
		},
		{
			name:  "right near miss from 50",
			input: "R49\n",
			want:  "0",
		},
		{
			name:  "start at zero then left 1",
			input: "L50\nL1\n",
			want:  "1",
		},
		{
			name:  "start at zero then right 1",
			input: "L50\nR1\n",
			want:  "1",
		},
		{
			name:  "start at zero then left 99",
			input: "L50\nL99\n",
			want:  "1",
		},
		{
			name:  "start at zero then right 99",
			input: "L50\nR99\n",
			want:  "1",
		},
		{
			name:  "start at zero then left 100",
			input: "L50\nL100\n",
			want:  "2",
		},
		{
			name:  "start at zero then right 100",
			input: "L50\nR100\n",
			want:  "2",
		},
		{
			name:  "start at zero then left 200",
			input: "L50\nL200\n",
			want:  "3",
		},
		{
			name:  "start at zero then right 200",
			input: "L50\nR200\n",
			want:  "3",
		},
		{
			name:  "zero distance at non-zero",
			input: "L0\nR0\n",
			want:  "0",
		},
		{
			name:  "zero distance while resting at zero",
			input: "L50\nL0\nR0\n",
			want:  "1",
		},
		{
			name:  "large distances without overflow",
			input: "R1000000000050\nL1000000000000\n",
			want:  "20000000001",
		},
		{
			name:  "max uint64 distance without overflow",
			input: "R18446744073709551615\n",
			want:  "184467440737095516",
		},
		{
			name:  "max uint64 boundary hitting zero on remainder",
			input: "R18446744073709551550\n",
			want:  "184467440737095516",
		},
		{
			name:  "crlf cr blank lines and whitespace",
			input: "\r\n  L50  \r\n\r\n\tR100\t\rL100\r\n\n",
			want:  "3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay01Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay01Part2MatchesBruteForce(t *testing.T) {
	bruteForce := func(rotations []day01Rotation) uint64 {
		pos := 50
		var hits uint64
		for _, r := range rotations {
			for step := uint64(0); step < r.dist; step++ {
				if r.dir == 'R' {
					pos = (pos + 1) % 100
				} else {
					pos = (pos + 99) % 100
				}
				if pos == 0 {
					hits++
				}
			}
		}
		return hits
	}

	sequences := []string{
		day01SampleInput,
		"L50\nL0\nR0\nL1\nR1\nL100\nR100\nL350\nR350\n",
		"R49\nR1\nR1\nL2\nL99\nL1\nR250\nL250\n",
	}

	for _, seq := range sequences {
		rots, err := parseDay01Rotations(context.Background(), seq)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		want := bruteForce(rots)
		got, err := solveDay01Part2(context.Background(), seq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		wantStr := strconv.FormatUint(want, 10)
		if got != wantStr {
			t.Fatalf("for seq %q: got %q, want %q", seq, got, wantStr)
		}
	}

	for _, dir := range []byte{'L', 'R'} {
		for dist := 0; dist <= 350; dist++ {
			for _, prefix := range []string{"", "L50\n", "L49\n", "R49\n"} {
				input := prefix + string(dir) + strconv.Itoa(dist) + "\n"
				rots, err := parseDay01Rotations(context.Background(), input)
				if err != nil {
					t.Fatalf("parse error: %v", err)
				}
				want := bruteForce(rots)
				got, err := solveDay01Part2(context.Background(), input)
				if err != nil {
					t.Fatalf("unexpected error for %q: %v", input, err)
				}
				wantStr := strconv.FormatUint(want, 10)
				if got != wantStr {
					t.Fatalf("for input %q: got %q, want %q", input, got, wantStr)
				}
			}
		}
	}
}

func TestSolveDay01Part2InvalidInputs(t *testing.T) {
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
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay01Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay01Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay01Part2(ctx, day01SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 1, 2) to be registered")
	}
	got, err := fn(context.Background(), day01SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

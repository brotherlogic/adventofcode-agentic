package y2023

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day10SquareCleanSample = "" +
	".....\n" +
	".S-7.\n" +
	".|.|.\n" +
	".L-J.\n" +
	".....\n"

const day10SquareNoisySample = "" +
	"-L|F7\n" +
	"7S-7|\n" +
	"L|7||\n" +
	"-L-J|\n" +
	"L|-JF\n"

const day10ComplexCleanSample = "" +
	"..F7.\n" +
	".FJ|.\n" +
	"SJ.L7\n" +
	"|F--J\n" +
	"LJ...\n"

const day10ComplexNoisySample = "" +
	"7-F7-\n" +
	".FJ|7\n" +
	"SJLL7\n" +
	"|F--J\n" +
	"LJ.LJ\n"

func TestDay10Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 10, 1) solver to be registered")
	}
}

func TestSolveDay10Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "square loop clean",
			input: day10SquareCleanSample,
			want:  "4",
		},
		{
			name:  "square loop with unconnected pipes",
			input: day10SquareNoisySample,
			want:  "4",
		},
		{
			name:  "complex loop clean",
			input: day10ComplexCleanSample,
			want:  "8",
		},
		{
			name:  "complex loop with unconnected pipes",
			input: day10ComplexNoisySample,
			want:  "8",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				".....\r\n" +
				".S-7.\r\n" +
				".|.|.\r\n" +
				".L-J.\r\n" +
				".....\r\n\r\n",
			want: "4",
		},
		{
			name:  "inferred S as vertical pipe",
			input: "F7\nS|\nLJ\n",
			want:  "3",
		},
		{
			name:  "inferred S as horizontal pipe",
			input: "FS7\nL-J\n",
			want:  "3",
		},
		{
			name:  "inferred S as L bend",
			input: "F7\nSJ\n",
			want:  "2",
		},
		{
			name:  "inferred S as J bend",
			input: "F7\nLS\n",
			want:  "2",
		},
		{
			name:  "inferred S as 7 bend",
			input: "FS\nLJ\n",
			want:  "2",
		},
		{
			name:  "inferred S as F bend",
			input: "S7\nLJ\n",
			want:  "2",
		},
		{
			name:  "stray pipe pointing at S",
			input: "-S7\n.LJ\n",
			want:  "2",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay10Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay10Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "ragged rows", input: "S7\nLJ.\n"},
		{name: "invalid character", input: "S7\nLX\n"},
		{name: "missing start", input: "F7\nLJ\n"},
		{name: "multiple starts", input: "S7\nLS\n"},
		{name: "isolated start", input: "...\n.S.\n...\n"},
		{name: "fewer than two connecting pipes", input: "S-\n..\n"},
		{name: "unclosed loop", input: "S-7\n|..\nL-J\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part1(ctx, day10SquareCleanSample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

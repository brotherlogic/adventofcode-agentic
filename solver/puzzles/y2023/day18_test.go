package y2023

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18Sample = "" +
	"R 6 (#70c710)\n" +
	"D 5 (#0dc571)\n" +
	"L 2 (#5713f0)\n" +
	"D 2 (#d2c081)\n" +
	"R 2 (#59c680)\n" +
	"D 2 (#411b91)\n" +
	"L 5 (#8ceee2)\n" +
	"U 2 (#caa173)\n" +
	"L 1 (#1b58a2)\n" +
	"U 2 (#caa171)\n" +
	"R 2 (#7807d2)\n" +
	"U 3 (#a77fa3)\n" +
	"L 2 (#015232)\n" +
	"U 2 (#7a21e3)\n"

func TestDay18Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 18, 1) solver to be registered")
	}
}

func TestSolveDay18Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day18Sample,
			want:  "62",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				"R 6 (#70c710)\r\n" +
				"D 5 (#0dc571)\r\n" +
				"L 2 (#5713f0)\r\n" +
				"D 2 (#d2c081)\r\n" +
				"R 2 (#59c680)\r\n" +
				"D 2 (#411b91)\r\n" +
				"L 5 (#8ceee2)\r\n" +
				"U 2 (#caa173)\r\n" +
				"L 1 (#1b58a2)\r\n" +
				"U 2 (#caa171)\r\n" +
				"R 2 (#7807d2)\r\n" +
				"U 3 (#a77fa3)\r\n" +
				"L 2 (#015232)\r\n" +
				"U 2 (#7a21e3)\r\n\r\n",
			want: "62",
		},
		{
			name: "minimal 2x2 square",
			input: "" +
				"R 1 (#000000)\n" +
				"D 1 (#000000)\n" +
				"L 1 (#000000)\n" +
				"U 1 (#000000)\n",
			want: "4",
		},
		{
			name: "4x3 rectangle clockwise",
			input: "" +
				"R 3 (#000000)\n" +
				"D 2 (#000000)\n" +
				"L 3 (#000000)\n" +
				"U 2 (#000000)\n",
			want: "12",
		},
		{
			name: "4x3 rectangle counter-clockwise",
			input: "" +
				"D 2 (#000000)\n" +
				"R 3 (#000000)\n" +
				"U 2 (#000000)\n" +
				"L 3 (#000000)\n",
			want: "12",
		},
		{
			name: "concave L-shape",
			input: "" +
				"R 4 (#000000)\n" +
				"D 2 (#000000)\n" +
				"L 2 (#000000)\n" +
				"D 2 (#000000)\n" +
				"L 2 (#000000)\n" +
				"U 4 (#000000)\n",
			want: "21",
		},
		{
			name: "uppercase hex digits in color code",
			input: "" +
				"R 1 (#ABCDEF)\n" +
				"D 1 (#012345)\n" +
				"L 1 (#6789AB)\n" +
				"U 1 (#CDEF01)\n",
			want: "4",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay18Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay18Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay18Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace and newlines only",
			input: "  \r\n\t\n  ",
		},
		{
			name:  "missing color field",
			input: "R 2\n",
		},
		{
			name:  "extra trailing field",
			input: "R 2 (#000000) extra\n",
		},
		{
			name:  "invalid direction letter",
			input: "X 2 (#000000)\n",
		},
		{
			name:  "multi-character direction",
			input: "RR 2 (#000000)\n",
		},
		{
			name:  "non-numeric distance",
			input: "R abc (#000000)\n",
		},
		{
			name:  "zero distance",
			input: "R 0 (#000000)\n",
		},
		{
			name:  "negative distance",
			input: "R -3 (#000000)\n",
		},
		{
			name:  "color missing parentheses",
			input: "R 2 #000000\n",
		},
		{
			name:  "color too short",
			input: "R 2 (#12345)\n",
		},
		{
			name:  "color non-hex character",
			input: "R 2 (#gggggg)\n",
		},
		{
			name:  "unclosed dig plan",
			input: "R 2 (#000000)\nD 2 (#000000)\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay18Part1(ctx, day18Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay18Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 18, 2) solver to be registered")
	}
}

func TestSolveDay18Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day18Sample,
			want:  "952408144115",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				"R 6 (#70c710)\r\n" +
				"D 5 (#0dc571)\r\n" +
				"L 2 (#5713f0)\r\n" +
				"D 2 (#d2c081)\r\n" +
				"R 2 (#59c680)\r\n" +
				"D 2 (#411b91)\r\n" +
				"L 5 (#8ceee2)\r\n" +
				"U 2 (#caa173)\r\n" +
				"L 1 (#1b58a2)\r\n" +
				"U 2 (#caa171)\r\n" +
				"R 2 (#7807d2)\r\n" +
				"U 3 (#a77fa3)\r\n" +
				"L 2 (#015232)\r\n" +
				"U 2 (#7a21e3)\r\n\r\n",
			want: "952408144115",
		},
		{
			name: "minimal 2x2 square",
			input: "" +
				"R 1 (#000010)\n" +
				"D 1 (#000011)\n" +
				"L 1 (#000012)\n" +
				"U 1 (#000013)\n",
			want: "4",
		},
		{
			name: "uppercase hex digits",
			input: "" +
				"R 1 (#0000A0)\n" +
				"D 1 (#0000B1)\n" +
				"L 1 (#0000A2)\n" +
				"U 1 (#0000B3)\n",
			want: "132",
		},
		{
			name: "counter-clockwise rectangle",
			input: "" +
				"D 1 (#000021)\n" +
				"R 1 (#000030)\n" +
				"U 1 (#000023)\n" +
				"L 1 (#000032)\n",
			want: "12",
		},
		{
			name: "large 5-hex-digit square",
			input: "" +
				"R 1 (#fffff0)\n" +
				"D 1 (#fffff1)\n" +
				"L 1 (#fffff2)\n" +
				"U 1 (#fffff3)\n",
			want: "1099511627776",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay18Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay18Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay18Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace and newlines only",
			input: "  \r\n\t\n  ",
		},
		{
			name:  "missing color field",
			input: "R 2\n",
		},
		{
			name:  "extra trailing field",
			input: "R 2 (#000010) extra\n",
		},
		{
			name:  "color missing parentheses",
			input: "R 2 #000010\n",
		},
		{
			name:  "color too short",
			input: "R 2 (#12345)\n",
		},
		{
			name:  "color non-hex character",
			input: "R 2 (#ggggg0)\n",
		},
		{
			name:  "invalid encoded direction 4",
			input: "R 2 (#000014)\n",
		},
		{
			name:  "invalid encoded direction f",
			input: "R 2 (#00001f)\n",
		},
		{
			name:  "zero encoded distance",
			input: "R 2 (#000000)\n",
		},
		{
			name:  "unclosed dig plan",
			input: "R 2 (#000010)\nD 2 (#000011)\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay18Part2(ctx, day18Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

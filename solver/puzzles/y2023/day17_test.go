package y2023

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17Sample = "" +
	"2413432311323\n" +
	"3215453535623\n" +
	"3255245654254\n" +
	"3446585845452\n" +
	"4546657867536\n" +
	"1438598798454\n" +
	"4457876987766\n" +
	"3637877979653\n" +
	"4654967986887\n" +
	"4564679986453\n" +
	"1224686865563\n" +
	"2546548887735\n" +
	"4322674655533\n"

const day17Part2Sample2 = "" +
	"111111111111\n" +
	"999999999991\n" +
	"999999999991\n" +
	"999999999991\n" +
	"999999999991\n"

func TestDay17Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 17, 1) solver to be registered")
	}
}

func TestSolveDay17Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day17Sample,
			want:  "102",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				"2413432311323\r\n" +
				"3215453535623\r\n" +
				"3255245654254\r\n" +
				"3446585845452\r\n" +
				"4546657867536\r\n" +
				"1438598798454\r\n" +
				"4457876987766\r\n" +
				"3637877979653\r\n" +
				"4654967986887\r\n" +
				"4564679986453\r\n" +
				"1224686865563\r\n" +
				"2546548887735\r\n" +
				"4322674655533\r\n\r\n",
			want: "102",
		},
		{
			name:  "1x1 grid start equals destination",
			input: "9",
			want:  "0",
		},
		{
			name:  "1x2 grid single step right",
			input: "95",
			want:  "5",
		},
		{
			name:  "1x4 grid max 3 steps right",
			input: "9123",
			want:  "6",
		},
		{
			name:  "4x1 grid max 3 steps down",
			input: "9\n1\n2\n3",
			want:  "6",
		},
		{
			name:  "2x5 grid turns before fourth straight step",
			input: "91111\n11111",
			want:  "5",
		},
		{
			name:  "2x5 grid forced detour around straight limit",
			input: "91111\n99921",
			want:  "6",
		},
		{
			name:  "zero heat loss digits supported",
			input: "900\n000",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay17Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay17Part1Errors(t *testing.T) {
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
			name:  "ragged rows",
			input: "123\n45",
		},
		{
			name:  "invalid non-digit character",
			input: "12a\n345",
		},
		{
			name:  "unreachable destination on 1x5 grid",
			input: "12345",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay17Part1(ctx, day17Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay17Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 17, 2) solver to be registered")
	}
}

func TestSolveDay17Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample 1",
			input: day17Sample,
			want:  "94",
		},
		{
			name:  "official sample 2",
			input: day17Part2Sample2,
			want:  "71",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n" +
				"111111111111\r\n" +
				"999999999991\r\n" +
				"999999999991\r\n" +
				"999999999991\r\n" +
				"999999999991\r\n\r\n",
			want: "71",
		},
		{
			name:  "1x1 grid start equals destination",
			input: "9",
			want:  "0",
		},
		{
			name:  "1x5 grid exact min 4 steps right",
			input: "91234",
			want:  "10",
		},
		{
			name:  "5x1 grid exact min 4 steps down",
			input: "9\n1\n2\n3\n4",
			want:  "10",
		},
		{
			name:  "1x11 grid exact max 10 steps right",
			input: "91111111111",
			want:  "10",
		},
		{
			name:  "5x5 grid 4 right then 4 down",
			input: "91111\n99991\n99991\n99991\n99991",
			want:  "8",
		},
		{
			name:  "zero heat loss digits supported",
			input: "90000\n00000\n00000\n00000\n00000",
			want:  "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay17Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay17Part2Errors(t *testing.T) {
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
			name:  "ragged rows",
			input: "12345\n1234",
		},
		{
			name:  "invalid non-digit character",
			input: "1234a\n12345",
		},
		{
			name:  "unreachable destination on 1x4 grid",
			input: "9123",
		},
		{
			name:  "unreachable destination on 4x4 grid",
			input: "1111\n1111\n1111\n1111",
		},
		{
			name:  "unreachable destination on 1x12 grid",
			input: "911111111111",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay17Part2(ctx, day17Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

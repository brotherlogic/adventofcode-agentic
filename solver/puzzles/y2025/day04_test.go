package y2025

import (
	"context"
	"errors"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day04SampleInput = `..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.
`

func TestSolveDay04Part1Sample(t *testing.T) {
	got, err := solveDay04Part1(context.Background(), day04SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestSolveDay04Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  ..@@.@@@@.  \r\n\r" +
		"\t@@@.@.@.@@\t\r\n" +
		"@@@@@.@.@@\r" +
		"  @.@@@@..@.\n\n" +
		"@@.@@@@.@@\r\n" +
		".@@@@@@@.@\r\n" +
		".@.@.@.@@@\n" +
		"@.@@@.@@@@\r" +
		".@@@@@@@@.\r\n" +
		"  @.@.@@@.@.  \n\n"

	got, err := solveDay04Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestSolveDay04Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "1x1 empty",
			input: ".",
			want:  "0",
		},
		{
			name:  "1x1 single roll",
			input: "@",
			want:  "1",
		},
		{
			name:  "1x5 row of rolls",
			input: "@@@@@",
			want:  "5",
		},
		{
			name:  "5x1 column of rolls",
			input: "@\n@\n@\n@\n@",
			want:  "5",
		},
		{
			name:  "2x2 all rolls",
			input: "@@\n@@",
			want:  "4",
		},
		{
			name:  "3x3 all rolls",
			input: "@@@\n@@@\n@@@",
			want:  "4",
		},
		{
			name:  "center roll with exactly 3 neighbors is accessible",
			input: ".@.\n@@.\n.@.",
			want:  "4",
		},
		{
			name:  "center roll with exactly 4 neighbors is not accessible",
			input: ".@.\n@@@\n.@.",
			want:  "4",
		},
		{
			name:  "all empty grid",
			input: "...\n...\n...",
			want:  "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\t\r\n ",
		},
		{
			name:  "ragged row widths",
			input: "..@\n.@\n",
		},
		{
			name:  "invalid character",
			input: "..x\n.@.\n",
		},
		{
			name:  "space inside row",
			input: "..@\n. @\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay04Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay04Part1(ctx, day04SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay04Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 4, 1) to be registered")
	}

	got, err := fn(context.Background(), day04SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestSolveDay04Part2Sample(t *testing.T) {
	got, err := solveDay04Part2(context.Background(), day04SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "43" {
		t.Fatalf("got %q, want %q", got, "43")
	}
}

func TestSolveDay04Part2WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  ..@@.@@@@.  \r\n\r" +
		"\t@@@.@.@.@@\t\r\n" +
		"@@@@@.@.@@\r" +
		"  @.@@@@..@.\n\n" +
		"@@.@@@@.@@\r\n" +
		".@@@@@@@.@\r\n" +
		".@.@.@.@@@\n" +
		"@.@@@.@@@@\r" +
		".@@@@@@@@.\r\n" +
		"  @.@.@@@.@.  \n\n"

	got, err := solveDay04Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "43" {
		t.Fatalf("got %q, want %q", got, "43")
	}
}

func TestSolveDay04Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "1x1 empty",
			input: ".",
			want:  "0",
		},
		{
			name:  "1x1 single roll",
			input: "@",
			want:  "1",
		},
		{
			name:  "1x5 row of rolls",
			input: "@@@@@",
			want:  "5",
		},
		{
			name:  "5x1 column of rolls",
			input: "@\n@\n@\n@\n@",
			want:  "5",
		},
		{
			name:  "2x2 all rolls",
			input: "@@\n@@",
			want:  "4",
		},
		{
			name:  "3x3 all rolls cascade",
			input: "@@@\n@@@\n@@@",
			want:  "9",
		},
		{
			name:  "3x4 all rolls full cascade",
			input: "@@@@\n@@@@\n@@@@",
			want:  "12",
		},
		{
			name:  "4x4 all rolls leaves stable 4-core",
			input: "@@@@\n@@@@\n@@@@\n@@@@",
			want:  "4",
		},
		{
			name:  "all empty grid",
			input: "...\n...\n...",
			want:  "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "  \n\t\r\n ",
		},
		{
			name:  "ragged row widths",
			input: "..@\n.@\n",
		},
		{
			name:  "invalid character",
			input: "..x\n.@.\n",
		},
		{
			name:  "space inside row",
			input: "..@\n. @\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay04Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay04Part2(ctx, day04SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 4, 2) to be registered")
	}

	got, err := fn(context.Background(), day04SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "43" {
		t.Fatalf("got %q, want %q", got, "43")
	}
}

package y2025

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = `.......S.......
...............
.......^.......
...............
......^.^......
...............
.....^.^.^.....
...............
....^.^...^....
...............
...^.^...^.^...
...............
..^...^.....^..
...............
.^.^.^.^.^...^.
...............
`

func TestSolveDay07Part1Sample(t *testing.T) {
	got, err := solveDay07Part1(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestSolveDay07Part1WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  .......S.......  \r\n\r" +
		"\t...............\t\r\n" +
		".......^.......\r" +
		"  ...............\n\n" +
		"......^.^......\r\n" +
		"...............\r\n" +
		".....^.^.^.....\n" +
		"...............\r" +
		"....^.^...^....\r\n" +
		"...............\n" +
		"...^.^...^.^...\r\n" +
		"...............\r\n" +
		"..^...^.....^..\n" +
		"...............\r\n" +
		".^.^.^.^.^...^.\r\n" +
		"  ...............  \n\n"

	got, err := solveDay07Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestSolveDay07Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no splitters",
			input: "S\n.\n.",
			want:  "0",
		},
		{
			name:  "single row",
			input: "..S..",
			want:  "0",
		},
		{
			name:  "unreachable splitters off beam path",
			input: ".S.\n^.^",
			want:  "0",
		},
		{
			name:  "merged beams hitting downstream splitter count once",
			input: "..S..\n..^..\n.^.^.\n..^..",
			want:  "4",
		},
		{
			name:  "splitter at left and right boundaries",
			input: "S.\n^.\n.^",
			want:  "2",
		},
		{
			name:  "single column splitter at both boundaries",
			input: "S\n^",
			want:  "1",
		},
		{
			name:  "start not on row zero",
			input: "...\n.S.\n.^.",
			want:  "1",
		},
		{
			name:  "adjacent splitters on same row",
			input: "..S..\n..^^.\n.....",
			want:  "2",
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
			input: "..S..\n.^.\n",
		},
		{
			name:  "invalid character",
			input: "..S..\n..X..\n",
		},
		{
			name:  "missing start",
			input: "...\n.^.\n",
		},
		{
			name:  "multiple starts",
			input: "S..\n..S\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay07Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay07Part1(ctx, day07SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay07Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 7, 1) to be registered")
	}

	got, err := fn(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestSolveDay07Part2Sample(t *testing.T) {
	got, err := solveDay07Part2(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestSolveDay07Part2WhitespaceAndLineEndings(t *testing.T) {
	input := "\r\n  .......S.......  \r\n\r" +
		"\t...............\t\r\n" +
		".......^.......\r" +
		"  ...............\n\n" +
		"......^.^......\r\n" +
		"...............\r\n" +
		".....^.^.^.....\n" +
		"...............\r" +
		"....^.^...^....\r\n" +
		"...............\n" +
		"...^.^...^.^...\r\n" +
		"...............\r\n" +
		"..^...^.....^..\n" +
		"...............\r\n" +
		".^.^.^.^.^...^.\r\n" +
		"  ...............  \n\n"

	got, err := solveDay07Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestSolveDay07Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "no splitters",
			input: "S\n.\n.",
			want:  "1",
		},
		{
			name:  "single row",
			input: "..S..",
			want:  "1",
		},
		{
			name:  "unreachable splitters off beam path",
			input: ".S.\n^.^",
			want:  "1",
		},
		{
			name:  "merged timelines hitting downstream splitter",
			input: "..S..\n..^..\n.^.^.\n..^..",
			want:  "6",
		},
		{
			name:  "splitter at left and right boundaries",
			input: "S.\n^.\n.^",
			want:  "3",
		},
		{
			name:  "single column splitter at both boundaries",
			input: "S\n^",
			want:  "2",
		},
		{
			name:  "start not on row zero",
			input: "...\n.S.\n.^.",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay07Part2LargeCountExceedsUint64(t *testing.T) {
	const rows = 71
	const cols = 141
	const startCol = 70

	var sb strings.Builder
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch {
			case r == 0 && c == startCol:
				sb.WriteByte('S')
			case r == 0:
				sb.WriteByte('.')
			case (c+r)%2 == 1:
				sb.WriteByte('^')
			default:
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}

	got, err := solveDay07Part2(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	const want = "1180591620717411303424"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay07Part2InvalidInputs(t *testing.T) {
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
			input: "..S..\n.^.\n",
		},
		{
			name:  "invalid character",
			input: "..S..\n..X..\n",
		},
		{
			name:  "missing start",
			input: "...\n.^.\n",
		},
		{
			name:  "multiple starts",
			input: "S..\n..S\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay07Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay07Part2(ctx, day07SampleInput); !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestDay07Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2025, 7, 2) to be registered")
	}

	got, err := fn(context.Background(), day07SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

package y2023

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14Sample = "" +
		"O....#....\n" +
		"O.OO#....#\n" +
		".....##...\n" +
		"OO.#O....O\n" +
		".O.....O#.\n" +
		"O.#..O.#.#\n" +
		"..O..#O..O\n" +
		".......O..\n" +
		"#....###..\n" +
		"#OO..#....\n"

	day14SampleTiltedNorth = "" +
		"OOOO.#.O..\n" +
		"OO..#....#\n" +
		"OO..O##..O\n" +
		"O..#.OO...\n" +
		"........#.\n" +
		"..#....#.#\n" +
		"..O..#.O.O\n" +
		"..O.......\n" +
		"#....###..\n" +
		"#....#....\n"

	day14SampleAfter1Cycle = "" +
		".....#....\n" +
		"....#...O#\n" +
		"...OO##...\n" +
		".OO#......\n" +
		".....OOO#.\n" +
		".O#...O#.#\n" +
		"....O#....\n" +
		"......OOOO\n" +
		"#...O###..\n" +
		"#..OO#....\n"

	day14SampleAfter2Cycles = "" +
		".....#....\n" +
		"....#...O#\n" +
		".....##...\n" +
		"..O#......\n" +
		".....OOO#.\n" +
		".O#...O#.#\n" +
		"....O#...O\n" +
		".......OOO\n" +
		"#..OO###..\n" +
		"#.OOO#...O\n"

	day14SampleAfter3Cycles = "" +
		".....#....\n" +
		"....#...O#\n" +
		".....##...\n" +
		"..O#......\n" +
		".....OOO#.\n" +
		".O#...O#.#\n" +
		"....O#...O\n" +
		".......OOO\n" +
		"#...O###.O\n" +
		"#.OOO#...O\n"
)

func TestDay14Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 14, 1) solver to be registered")
	}
}

func TestTiltDay14NorthSample(t *testing.T) {
	grid, err := parseDay14Grid(context.Background(), day14Sample)
	if err != nil {
		t.Fatalf("parseDay14Grid unexpected error: %v", err)
	}
	if err := tiltDay14North(context.Background(), grid); err != nil {
		t.Fatalf("tiltDay14North unexpected error: %v", err)
	}

	var sb strings.Builder
	for _, row := range grid {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	if got := sb.String(); got != day14SampleTiltedNorth {
		t.Fatalf("tilted grid mismatch:\ngot:\n%s\nwant:\n%s", got, day14SampleTiltedNorth)
	}
}

func TestSolveDay14Part1SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official 10x10 sample",
			input: day14Sample,
			want:  "136",
		},
		{
			name:  "already tilted sample idempotence",
			input: day14SampleTiltedNorth,
			want:  "136",
		},
		{
			name:  "no rounded rocks",
			input: "...#\n#...\n",
			want:  "0",
		},
		{
			name:  "single rounded rock",
			input: "O\n",
			want:  "1",
		},
		{
			name:  "single rounded rock rolls to top",
			input: ".\n.\nO\n",
			want:  "3",
		},
		{
			name:  "rounded rock stopped below cube rock",
			input: "#\n.\nO\n",
			want:  "2",
		},
		{
			name:  "stacked rounded rocks above and below cube rock",
			input: "O\n.\nO\n#\n.\nO\nO\n",
			want:  "18",
		},
		{
			name: "crlf and leading/trailing blank lines",
			input: "\r\n  \r\n" +
				strings.ReplaceAll(day14Sample, "\n", "\r\n") +
				"\r\n  \r\n",
			want: "136",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part1 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay14Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n  ",
		},
		{
			name:  "ragged grid",
			input: "O.#\nO.\n",
		},
		{
			name:  "invalid tile",
			input: "O.X\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay14Part1(ctx, day14Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func formatDay14Grid(grid [][]byte) string {
	var sb strings.Builder
	for _, row := range grid {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestDay14Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 14, 2) solver to be registered")
	}
}

func TestSpinCycleDay14SampleFirstThreeCycles(t *testing.T) {
	grid, err := parseDay14Grid(context.Background(), day14Sample)
	if err != nil {
		t.Fatalf("parseDay14Grid unexpected error: %v", err)
	}

	wants := []string{
		day14SampleAfter1Cycle,
		day14SampleAfter2Cycles,
		day14SampleAfter3Cycles,
	}

	for i, want := range wants {
		if err := spinCycleDay14(context.Background(), grid); err != nil {
			t.Fatalf("spinCycleDay14 cycle %d unexpected error: %v", i+1, err)
		}
		if got := formatDay14Grid(grid); got != want {
			t.Fatalf("after %d cycles mismatch:\ngot:\n%s\nwant:\n%s", i+1, got, want)
		}
	}
}

func TestNorthLoadAfterDay14CyclesMatchesBruteForce(t *testing.T) {
	ctx := context.Background()
	for n := int64(0); n <= 40; n++ {
		gridFast, err := parseDay14Grid(ctx, day14Sample)
		if err != nil {
			t.Fatalf("parseDay14Grid unexpected error: %v", err)
		}
		got, err := northLoadAfterDay14Cycles(ctx, gridFast, n)
		if err != nil {
			t.Fatalf("northLoadAfterDay14Cycles(%d) unexpected error: %v", n, err)
		}

		gridBrute, err := parseDay14Grid(ctx, day14Sample)
		if err != nil {
			t.Fatalf("parseDay14Grid unexpected error: %v", err)
		}
		for c := int64(0); c < n; c++ {
			if err := spinCycleDay14(ctx, gridBrute); err != nil {
				t.Fatalf("spinCycleDay14 unexpected error: %v", err)
			}
		}
		want := northLoadDay14(gridBrute)
		if got != want {
			t.Fatalf("cycles=%d: got %d, want %d", n, got, want)
		}
	}
}

func TestSolveDay14Part2SamplesAndBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official 10x10 sample",
			input: day14Sample,
			want:  "64",
		},
		{
			name:  "no rounded rocks",
			input: "...#\n#...\n",
			want:  "0",
		},
		{
			name:  "single rounded rock",
			input: "O\n",
			want:  "1",
		},
		{
			name:  "single column rock rolls to bottom after cycle",
			input: "O\n.\n.\n",
			want:  "1",
		},
		{
			name: "crlf and leading/trailing blank lines",
			input: "\r\n  \r\n" +
				strings.ReplaceAll(day14Sample, "\n", "\r\n") +
				"\r\n  \r\n",
			want: "64",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part2 unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay14Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n  ",
		},
		{
			name:  "ragged grid",
			input: "O.#\nO.\n",
		},
		{
			name:  "invalid tile",
			input: "O.X\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay14Part2(ctx, day14Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

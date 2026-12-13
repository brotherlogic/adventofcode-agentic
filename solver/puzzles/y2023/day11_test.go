package y2023

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11Sample = "" +
	"...#......\n" +
	".......#..\n" +
	"#.........\n" +
	"..........\n" +
	"......#...\n" +
	".#........\n" +
	".........#\n" +
	"..........\n" +
	".......#..\n" +
	"#...#.....\n"

func TestDay11Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 11, 1) solver to be registered")
	}
}

func TestDay11Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 11, 2) solver to be registered")
	}
}

func TestSolveDay11Part1Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day11Sample,
			want:  "374",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				strings.ReplaceAll(day11Sample, "\n", "\r\n") +
				"\r\n",
			want: "374",
		},
		{
			name:  "no galaxies",
			input: "...\n...\n",
			want:  "0",
		},
		{
			name:  "single galaxy",
			input: "...\n.#.\n...\n",
			want:  "0",
		},
		{
			name:  "two adjacent galaxies",
			input: "##\n",
			want:  "1",
		},
		{
			name:  "two galaxies separated by empty row and empty col",
			input: "#..\n...\n..#\n",
			want:  "6",
		},
		{
			name:  "multiple galaxies in same row and col with multiple empty gaps",
			input: "#...#\n.....\n.....\n#...#\n",
			want:  "48",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			refGot, err := sumDay11NaiveReference(tc.input, 2)
			if err != nil {
				t.Fatalf("reference helper error: %v", err)
			}
			if got != refGot {
				t.Fatalf("solver %q disagreed with naive reference %q", got, refGot)
			}
		})
	}
}

func TestSolveDay11WithExpansionFactors(t *testing.T) {
	cases := []struct {
		name            string
		input           string
		expansionFactor int64
		want            string
	}{
		{
			name:            "sample unexpanded factor 1",
			input:           day11Sample,
			expansionFactor: 1,
			want:            "292",
		},
		{
			name:            "sample expanded factor 2",
			input:           day11Sample,
			expansionFactor: 2,
			want:            "374",
		},
		{
			name:            "sample expanded factor 10",
			input:           day11Sample,
			expansionFactor: 10,
			want:            "1030",
		},
		{
			name:            "sample expanded factor 100",
			input:           day11Sample,
			expansionFactor: 100,
			want:            "8410",
		},
		{
			name:            "sample expanded factor 1000000",
			input:           day11Sample,
			expansionFactor: 1_000_000,
			want:            "82000210",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11WithExpansion(context.Background(), tc.input, tc.expansionFactor)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			refGot, err := sumDay11NaiveReference(tc.input, tc.expansionFactor)
			if err != nil {
				t.Fatalf("reference helper error: %v", err)
			}
			if got != refGot {
				t.Fatalf("solver %q disagreed with naive reference %q", got, refGot)
			}
		})
	}
}

func sumDay11NaiveReference(input string, expansionFactor int64) (string, error) {
	var grid []string
	for _, rawLine := range strings.Split(input, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		grid = append(grid, line)
	}
	if len(grid) == 0 {
		return "0", nil
	}

	rows := len(grid)
	cols := len(grid[0])
	emptyRow := make([]bool, rows)
	emptyCol := make([]bool, cols)
	for r := 0; r < rows; r++ {
		emptyRow[r] = true
	}
	for c := 0; c < cols; c++ {
		emptyCol[c] = true
	}

	type point struct {
		r, c int
	}
	var galaxies []point
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				emptyRow[r] = false
				emptyCol[c] = false
				galaxies = append(galaxies, point{r: r, c: c})
			}
		}
	}

	rowCoord := make([]int64, rows)
	var curR int64
	for r := 0; r < rows; r++ {
		rowCoord[r] = curR
		if emptyRow[r] {
			curR += expansionFactor
		} else {
			curR++
		}
	}

	colCoord := make([]int64, cols)
	var curC int64
	for c := 0; c < cols; c++ {
		colCoord[c] = curC
		if emptyCol[c] {
			curC += expansionFactor
		} else {
			curC++
		}
	}

	var total int64
	for i := 0; i < len(galaxies); i++ {
		for j := i + 1; j < len(galaxies); j++ {
			dr := rowCoord[galaxies[j].r] - rowCoord[galaxies[i].r]
			if dr < 0 {
				dr = -dr
			}
			dc := colCoord[galaxies[j].c] - colCoord[galaxies[i].c]
			if dc < 0 {
				dc = -dc
			}
			total += dr + dc
		}
	}

	return strconv.FormatInt(total, 10), nil
}

func TestSolveDay11Part1Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "ragged rows", input: "#..\n..\n"},
		{name: "invalid character", input: "#.\n.X\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("invalid expansion factor", func(t *testing.T) {
		if _, err := solveDay11WithExpansion(context.Background(), day11Sample, 0); err == nil {
			t.Fatalf("expected error for non-positive expansion factor, got nil")
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay11Part1(ctx, day11Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestSolveDay11Part2Samples(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official sample",
			input: day11Sample,
			want:  "82000210",
		},
		{
			name: "crlf and blank lines",
			input: "\r\n   \r\n" +
				strings.ReplaceAll(day11Sample, "\n", "\r\n") +
				"\r\n",
			want: "82000210",
		},
		{
			name:  "no galaxies",
			input: "...\n...\n",
			want:  "0",
		},
		{
			name:  "single galaxy",
			input: "...\n.#.\n...\n",
			want:  "0",
		},
		{
			name:  "two adjacent galaxies",
			input: "##\n",
			want:  "1",
		},
		{
			name:  "two galaxies separated by empty row and empty col",
			input: "#..\n...\n..#\n",
			want:  "2000002",
		},
		{
			name:  "multiple galaxies in same row and col with multiple empty gaps",
			input: "#...#\n.....\n.....\n#...#\n",
			want:  "20000008",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay11Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			refGot, err := sumDay11NaiveReference(tc.input, 1_000_000)
			if err != nil {
				t.Fatalf("reference helper error: %v", err)
			}
			if got != refGot {
				t.Fatalf("solver %q disagreed with naive reference %q", got, refGot)
			}
		})
	}
}

func TestSolveDay11Part2Errors(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n"},
		{name: "ragged rows", input: "#..\n..\n"},
		{name: "invalid character", input: "#.\n.X\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay11Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay11Part2(ctx, day11Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

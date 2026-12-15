package y2026

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func bruteForceSquares(grid []string) int64 {
	rows := len(grid)
	if rows < 2 {
		return 0
	}
	cols := len(grid[0])
	if cols < 2 {
		return 0
	}

	maxSide := rows
	if cols < maxSide {
		maxSide = cols
	}

	var count int64
	for s := 1; s < maxSide; s++ {
		for r := 0; r+s < rows; r++ {
			for c := 0; c+s < cols; c++ {
				if grid[r][c] == '#' &&
					grid[r][c+s] == '#' &&
					grid[r+s][c] == '#' &&
					grid[r+s][c+s] == '#' {
					count++
				}
			}
		}
	}
	return count
}

func TestSolveDay03Part1Samples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "outer 5x5 corners",
			input: "#...#\n.....\n.....\n.....\n#...#\n",
			want:  "1",
		},
		{
			name:  "offset 4x4 corners",
			input: ".#..#\n.....\n.....\n.#..#\n.....\n",
			want:  "1",
		},
		{
			name:  "small 2x2",
			input: ".....\n.....\n.##..\n.##..\n.....\n",
			want:  "1",
		},
		{
			name:  "dense with noise and tilted square",
			input: "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n",
			want:  "1",
		},
		{
			name:  "concentric squares",
			input: "#..#\n.##.\n.##.\n#..#\n",
			want:  "2",
		},
		{
			name:  "shared corner",
			input: "#...#\n.....\n..#.#\n.....\n#.#.#\n",
			want:  "2",
		},
		{
			name:  "overlapping 7x7",
			input: "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#\n",
			want:  "2",
		},
		{
			name:  "two 2x2 squares with extra trees",
			input: ".##..\n.##.#\n.....\n#.##.\n..##.\n",
			want:  "2",
		},
		{
			name:  "sparse 3x3 lattice",
			input: "#.#.#\n.....\n#.#.#\n.....\n#.#.#\n",
			want:  "5",
		},
		{
			name:  "all trees 5x5",
			input: "#####\n#####\n#####\n#####\n#####\n",
			want:  "30",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay03Part1EdgeCases(t *testing.T) {
	makeFullGrid := func(n int) string {
		row := strings.Repeat("#", n)
		lines := make([]string, n)
		for i := range lines {
			lines[i] = row
		}
		return strings.Join(lines, "\n") + "\n"
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single ground cell", input: ".", want: "0"},
		{name: "single tree cell", input: "#", want: "0"},
		{name: "single row", input: "#####\n", want: "0"},
		{name: "single column", input: "#\n#\n#\n#\n", want: "0"},
		{name: "all ground 5x5", input: ".....\n.....\n.....\n.....\n.....\n", want: "0"},
		{name: "non-square rectangle only", input: "#..#\n....\n#..#\n", want: "0"},
		{name: "tilted diamond only", input: ".#.\n#.#\n.#.\n", want: "0"},
		{name: "full 2x2", input: makeFullGrid(2), want: "1"},
		{name: "full 3x3", input: makeFullGrid(3), want: "5"},
		{name: "full 4x4", input: makeFullGrid(4), want: "14"},
		{name: "full 10x10", input: makeFullGrid(10), want: "285"},
		{
			name:  "crlf blank lines and whitespace",
			input: "\r\n  #..#  \r\n\r\n .##. \r\n .##. \n  #..#\t\r\n\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay03Part1MultiWordCrossCheck(t *testing.T) {
	buildDeterministicGrid := func(rows, cols int, seed uint64) []string {
		grid := make([]string, rows)
		state := seed
		for r := 0; r < rows; r++ {
			buf := make([]byte, cols)
			for c := 0; c < cols; c++ {
				state ^= state << 13
				state ^= state >> 7
				state ^= state << 17
				if state%3 != 0 {
					buf[c] = '#'
				} else {
					buf[c] = '.'
				}
			}
			grid[r] = string(buf)
		}
		return grid
	}

	buildWordBoundaryTargetedGrid := func() []string {
		const rows, cols = 135, 135
		bytesGrid := make([][]byte, rows)
		for r := 0; r < rows; r++ {
			bytesGrid[r] = []byte(strings.Repeat(".", cols))
		}
		// Place squares with side lengths 63, 64, 65, and 128 crossing 64-bit word boundaries.
		placements := [][3]int{
			{0, 1, 63},
			{1, 0, 64},
			{2, 2, 65},
			{3, 3, 128},
			{64, 64, 64},
		}
		for _, p := range placements {
			r, c, s := p[0], p[1], p[2]
			bytesGrid[r][c] = '#'
			bytesGrid[r][c+s] = '#'
			bytesGrid[r+s][c] = '#'
			bytesGrid[r+s][c+s] = '#'
		}
		grid := make([]string, rows)
		for r := 0; r < rows; r++ {
			grid[r] = string(bytesGrid[r])
		}
		return grid
	}

	cases := []struct {
		name string
		grid []string
	}{
		{name: "64x64", grid: buildDeterministicGrid(64, 64, 0x123456789abcdef1)},
		{name: "65x65", grid: buildDeterministicGrid(65, 65, 0x0fedcba987654321)},
		{name: "70x130", grid: buildDeterministicGrid(70, 130, 0xdeadbeefcafebabe)},
		{name: "130x70", grid: buildDeterministicGrid(130, 70, 0x0102030405060708)},
		{name: "128x128", grid: buildDeterministicGrid(128, 128, 0x9988776655443322)},
		{name: "135x135", grid: buildDeterministicGrid(135, 135, 0xabcdef0123456789)},
		{name: "word boundary targeted", grid: buildWordBoundaryTargetedGrid()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(tc.grid, "\n") + "\n"
			got, err := solveDay03Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := bruteForceSquares(tc.grid)
			if got != strings.TrimSpace(got) || got != formatInt64ForTest(want) {
				t.Fatalf("got %q, want %d", got, want)
			}
		})
	}
}

func formatInt64ForTest(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func TestSolveDay03Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: " \t\r\n "},
		{name: "ragged rows", input: "##\n#\n"},
		{name: "invalid at symbol", input: "#.\n@.\n"},
		{name: "invalid letter", input: "#.\na.\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay03Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay03Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay03Part1(ctx, "##\n##\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay03Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 3, 1) to be registered")
	}

	got, err := fn(context.Background(), "#####\n#####\n#####\n#####\n#####\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "30" {
		t.Fatalf("got %q, want %q", got, "30")
	}
}

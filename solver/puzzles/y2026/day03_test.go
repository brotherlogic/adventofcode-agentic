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

func bruteForceRotatedSquares(grid []string) int64 {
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
	for l := 1; l < maxSide; l++ {
		for a := 0; a < l; a++ {
			b := l - a
			for r := 0; r+l < rows; r++ {
				for c := 0; c+l < cols; c++ {
					if grid[r][c+a] == '#' &&
						grid[r+a][c+l] == '#' &&
						grid[r+l][c+b] == '#' &&
						grid[r+b][c] == '#' {
						count++
					}
				}
			}
		}
	}
	return count
}

func TestSolveDay03Part2Samples(t *testing.T) {
	full7x7 := strings.Repeat("#######\n", 7)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "outer 5x5 axis-aligned",
			input: "#...#\n.....\n.....\n.....\n#...#\n",
			want:  "1",
		},
		{
			name:  "tilted 5x5 clockwise",
			input: ".#...\n....#\n.....\n#....\n...#.\n",
			want:  "1",
		},
		{
			name:  "diamond 5x5",
			input: "..#..\n.....\n#...#\n.....\n..#..\n",
			want:  "1",
		},
		{
			name:  "tilted 7x7",
			input: "....#..\n.......\n#......\n.......\n......#\n.......\n..#....\n",
			want:  "1",
		},
		{
			name:  "sparse 3x3 lattice with rotated squares",
			input: "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#\n",
			want:  "6",
		},
		{
			name:  "tilted 3x3 lattice",
			input: "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..\n",
			want:  "6",
		},
		{
			name:  "dense 5x5 with rotated squares",
			input: "#.###\n.##.#\n##.##\n.#.#.\n.##.#\n",
			want:  "5",
		},
		{
			name:  "all trees 7x7",
			input: full7x7,
			want:  "196",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay03Part2EdgeCases(t *testing.T) {
	makeFullGrid := func(rows, cols int) string {
		row := strings.Repeat("#", cols)
		lines := make([]string, rows)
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
		{name: "tilted diamond only", input: ".#.\n#.#\n.#.\n", want: "1"},
		{name: "full 2x2", input: makeFullGrid(2, 2), want: "1"},
		{name: "full 3x3", input: makeFullGrid(3, 3), want: "6"},
		{name: "full 4x4", input: makeFullGrid(4, 4), want: "20"},
		{name: "full 5x5", input: makeFullGrid(5, 5), want: "50"},
		{name: "full 6x6", input: makeFullGrid(6, 6), want: "105"},
		{name: "full 7x7", input: makeFullGrid(7, 7), want: "196"},
		{name: "full 10x10", input: makeFullGrid(10, 10), want: "825"},
		{name: "full 3x5 rectangle", input: makeFullGrid(3, 5), want: "14"},
		{
			name:  "crlf blank lines and whitespace",
			input: "\r\n  .#.  \r\n\r\n #.# \n  .#.\t\r\n\n",
			want:  "1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay03Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay03Part2AlgorithmCrossCheck(t *testing.T) {
	buildDeterministicGrid := func(rows, cols int, seed uint64, mod uint64) []string {
		grid := make([]string, rows)
		state := seed
		for r := 0; r < rows; r++ {
			buf := make([]byte, cols)
			for c := 0; c < cols; c++ {
				state ^= state << 13
				state ^= state >> 7
				state ^= state << 17
				if state%mod != 0 {
					buf[c] = '#'
				} else {
					buf[c] = '.'
				}
			}
			grid[r] = string(buf)
		}
		return grid
	}

	buildSparseDeterministicGrid := func(rows, cols int, seed uint64, mod uint64) []string {
		grid := make([]string, rows)
		state := seed
		for r := 0; r < rows; r++ {
			buf := make([]byte, cols)
			for c := 0; c < cols; c++ {
				state ^= state << 13
				state ^= state >> 7
				state ^= state << 17
				if state%mod == 0 {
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
		// Place axis-aligned and rotated squares spanning 64-bit word boundaries.
		placements := [][4]int{
			{0, 1, 63, 0},
			{1, 0, 64, 17},
			{2, 2, 65, 64},
			{3, 3, 127, 63},
			{4, 2, 128, 65},
			{64, 64, 64, 32},
		}
		for _, p := range placements {
			r, c, l, a := p[0], p[1], p[2], p[3]
			b := l - a
			bytesGrid[r][c+a] = '#'
			bytesGrid[r+a][c+l] = '#'
			bytesGrid[r+l][c+b] = '#'
			bytesGrid[r+b][c] = '#'
		}
		grid := make([]string, rows)
		for r := 0; r < rows; r++ {
			grid[r] = string(bytesGrid[r])
		}
		return grid
	}

	smallOracleCases := []struct {
		name string
		grid []string
	}{
		{name: "15x15 dense", grid: buildDeterministicGrid(15, 15, 0x1122334455667788, 3)},
		{name: "15x15 sparse", grid: buildSparseDeterministicGrid(15, 15, 0x8877665544332211, 5)},
		{name: "20x35 dense", grid: buildDeterministicGrid(20, 35, 0xdeadbeefcafebabe, 2)},
		{name: "35x20 sparse", grid: buildSparseDeterministicGrid(35, 20, 0x0102030405060708, 4)},
		{name: "40x40 dense", grid: buildDeterministicGrid(40, 40, 0xabcdef0123456789, 3)},
	}

	for _, tc := range smallOracleCases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(tc.grid, "\n") + "\n"
			grid, numRows, numCols, err := parseDay03Grid(context.Background(), input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			var treeCount int
			for _, row := range grid {
				for _, w := range row {
					for x := w; x != 0; x &= x - 1 {
						treeCount++
					}
				}
			}

			want := bruteForceRotatedSquares(tc.grid)
			gotBitset, err := countRotatedSquaresBitset(context.Background(), grid, numRows, numCols)
			if err != nil {
				t.Fatalf("bitset error: %v", err)
			}
			gotPairs, err := countRotatedSquaresPairs(context.Background(), grid, numRows, numCols, treeCount)
			if err != nil {
				t.Fatalf("pairs error: %v", err)
			}
			gotSolve, err := solveDay03Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("solve error: %v", err)
			}

			if gotBitset != want {
				t.Fatalf("bitset got %d, want %d", gotBitset, want)
			}
			if gotPairs != want {
				t.Fatalf("pairs got %d, want %d", gotPairs, want)
			}
			if gotSolve != formatInt64ForTest(want) {
				t.Fatalf("solve got %q, want %d", gotSolve, want)
			}
		})
	}

	largeMultiWordCases := []struct {
		name string
		grid []string
	}{
		{name: "64x64 sparse", grid: buildSparseDeterministicGrid(64, 64, 0x123456789abcdef1, 5)},
		{name: "65x65 dense", grid: buildDeterministicGrid(65, 65, 0x0fedcba987654321, 3)},
		{name: "70x130 sparse", grid: buildSparseDeterministicGrid(70, 130, 0xdeadbeefcafebabe, 6)},
		{name: "130x70 dense", grid: buildDeterministicGrid(130, 70, 0x0102030405060708, 4)},
		{name: "word boundary targeted 135x135", grid: buildWordBoundaryTargetedGrid()},
	}

	for _, tc := range largeMultiWordCases {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Join(tc.grid, "\n") + "\n"
			grid, numRows, numCols, err := parseDay03Grid(context.Background(), input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			var treeCount int
			for _, row := range grid {
				for _, w := range row {
					for x := w; x != 0; x &= x - 1 {
						treeCount++
					}
				}
			}

			gotBitset, err := countRotatedSquaresBitset(context.Background(), grid, numRows, numCols)
			if err != nil {
				t.Fatalf("bitset error: %v", err)
			}
			gotPairs, err := countRotatedSquaresPairs(context.Background(), grid, numRows, numCols, treeCount)
			if err != nil {
				t.Fatalf("pairs error: %v", err)
			}
			gotSolve, err := solveDay03Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("solve error: %v", err)
			}

			if gotBitset != gotPairs {
				t.Fatalf("bitset (%d) != pairs (%d)", gotBitset, gotPairs)
			}
			if gotSolve != formatInt64ForTest(gotBitset) {
				t.Fatalf("solve got %q, want %d", gotSolve, gotBitset)
			}
		})
	}
}

func TestSolveDay03Part2InvalidInputs(t *testing.T) {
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
			if _, err := solveDay03Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay03Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay03Part2(ctx, "##\n##\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("solveDay03Part2 got error %v, want context.Canceled", err)
	}

	grid, numRows, numCols, err := parseDay03Grid(context.Background(), "##\n##\n")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if _, err := countRotatedSquaresBitset(ctx, grid, numRows, numCols); !errors.Is(err, context.Canceled) {
		t.Fatalf("countRotatedSquaresBitset got error %v, want context.Canceled", err)
	}
	if _, err := countRotatedSquaresPairs(ctx, grid, numRows, numCols, 4); !errors.Is(err, context.Canceled) {
		t.Fatalf("countRotatedSquaresPairs got error %v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 3, 2) to be registered")
	}

	got, err := fn(context.Background(), strings.Repeat("#######\n", 7))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "196" {
		t.Fatalf("got %q, want %q", got, "196")
	}
}

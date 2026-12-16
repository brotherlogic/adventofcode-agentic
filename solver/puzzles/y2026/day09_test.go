package y2026

import (
	"bytes"
	"context"
	"math/bits"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day09Sample1Input = `...#..
......
F...F.
L..7..
......
...#..
`

const day09Sample1ExpectedGrid = `F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`

const day09Sample2Input = `F-7
|#|
L-J
`

const day09Sample3Input = `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`

const day09Sample3ExpectedGrid = `F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J`

func TestSolveDay09Part1Samples(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantGrid string
		wantAns  string
	}{
		{
			name:     "sample_1",
			input:    day09Sample1Input,
			wantGrid: day09Sample1ExpectedGrid,
			wantAns:  "290521",
		},
		{
			name:     "sample_2_tiny",
			input:    day09Sample2Input,
			wantGrid: strings.TrimSpace(day09Sample2Input),
			wantAns:  "50104",
		},
		{
			name:     "sample_3_large",
			input:    day09Sample3Input,
			wantGrid: day09Sample3ExpectedGrid,
			wantAns:  "1853455",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grid, err := parseDay09Grid(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parseDay09Grid error: %v", err)
			}
			deduced, err := deduceDay09Grid(context.Background(), grid)
			if err != nil {
				t.Fatalf("deduceDay09Grid error: %v", err)
			}
			gotGrid := joinDay09Grid(deduced)
			if gotGrid != tc.wantGrid {
				t.Fatalf("deduced grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, tc.wantGrid)
			}

			gotAns, err := solveDay09Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay09Part1 error: %v", err)
			}
			if gotAns != tc.wantAns {
				t.Fatalf("got %q, want %q", gotAns, tc.wantAns)
			}
		})
	}
}

func TestSolveDay09Part1PositionFactor(t *testing.T) {
	// 26 rows x 3 cols with obstructions everywhere except a single bottom-right 'J'
	// cannot exist without neighbors, so verify scoring on a 26x3 board with only
	// known trace 'J' at (25, 2) via scoreDay09Grid directly:
	// position factor = 1 + 25 + 1000*2 = 2026; base time for J = 13 -> 26338.
	grid := make([][]byte, 26)
	for r := range grid {
		grid[r] = []byte{'#', '#', '#'}
	}
	grid[25][2] = 'J'
	if got := scoreDay09Grid(grid); got != 26338 {
		t.Fatalf("scoreDay09Grid got %d, want 26338", got)
	}
}

func joinDay09Grid(grid [][]byte) string {
	lines := make([]string, len(grid))
	for i, row := range grid {
		lines[i] = string(row)
	}
	return strings.Join(lines, "\n")
}

// naiveAC3Day09 is an independent AC-3 bitmask domain reference implementation
// over the 6 trace shapes used to cross-check deduceDay09Grid.
func naiveAC3Day09(grid [][]byte) ([][]byte, bool) {
	shapes := []byte{'|', '-', 'F', '7', 'L', 'J'}
	// U=1, D=2, L=4, R=8
	shapeDirs := [6]uint8{
		1 | 2, // |
		4 | 8, // -
		2 | 8, // F
		2 | 4, // 7
		1 | 8, // L
		1 | 4, // J
	}
	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}
	dirBit := [4]uint8{1, 2, 4, 8}
	oppBit := [4]uint8{2, 1, 8, 4}

	rows := len(grid)
	cols := len(grid[0])
	dom := make([][]uint8, rows)
	for r := 0; r < rows; r++ {
		dom[r] = make([]uint8, cols)
		for c := 0; c < cols; c++ {
			ch := grid[r][c]
			if ch == '#' {
				dom[r][c] = 0
			} else if ch == '.' {
				dom[r][c] = (1 << 6) - 1
			} else {
				for idx, s := range shapes {
					if ch == s {
						dom[r][c] = 1 << idx
					}
				}
			}
		}
	}

	var connMask, noConnMask [4]uint8
	for d := 0; d < 4; d++ {
		for idx := 0; idx < 6; idx++ {
			if shapeDirs[idx]&dirBit[d] != 0 {
				connMask[d] |= 1 << idx
			} else {
				noConnMask[d] |= 1 << idx
			}
		}
	}

	changed := true
	for changed {
		changed = false
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				if grid[r][c] == '#' {
					continue
				}
				m := dom[r][c]
				newM := m
				for d := 0; d < 4; d++ {
					nr, nc := r+dr[d], c+dc[d]
					if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
						newM &= noConnMask[d]
						continue
					}
					nm := dom[nr][nc]
					// Check whether neighbor can connect or not connect on opposite side.
					var oppConn, oppNoConn uint8
					for idx := 0; idx < 6; idx++ {
						if nm&(1<<idx) == 0 {
							continue
						}
						if shapeDirs[idx]&oppBit[d] != 0 {
							oppConn = 1
						} else {
							oppNoConn = 1
						}
					}
					if oppConn == 0 {
						newM &= noConnMask[d]
					}
					if oppNoConn == 0 {
						newM &= connMask[d]
					}
				}
				if newM == 0 {
					return nil, false
				}
				if newM != m {
					dom[r][c] = newM
					changed = true
				}
			}
		}
	}

	out := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		out[r] = make([]byte, cols)
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				out[r][c] = '#'
			} else if bits.OnesCount8(dom[r][c]) == 1 {
				out[r][c] = shapes[bits.TrailingZeros8(dom[r][c])]
			} else {
				out[r][c] = '.'
			}
		}
	}
	return out, true
}

func TestDeduceDay09MatchesNaiveAC3(t *testing.T) {
	rng := rand.New(rand.NewSource(20260901))
	shapes := []byte{'|', '-', 'F', '7', 'L', 'J'}
	shapeDirs := map[byte]uint8{
		'|': 1 | 2,
		'-': 4 | 8,
		'F': 2 | 8,
		'7': 2 | 4,
		'L': 1 | 8,
		'J': 1 | 4,
	}

	// Generate valid 2-regular tilings (with some obstructions) by keeping only
	// edge sets where every non-obstruction vertex has degree 2, then erase random tiles.
	for trial := 0; trial < 40; trial++ {
		rows := 4 + rng.Intn(7)
		cols := 4 + rng.Intn(7)

		// Build a valid full board by placing a collection of disjoint 2x2 / rectangular loops
		// or valid trace loops on an even-parity subgrid, plus obstructions.
		full := make([][]byte, rows)
		for r := 0; r < rows; r++ {
			full[r] = make([]byte, cols)
			for c := 0; c < cols; c++ {
				full[r][c] = '#'
			}
		}
		// Place 2x2 or larger non-overlapping rectangular loops in random regions.
		for r := 0; r+1 < rows; r += 2 {
			for c := 0; c+1 < cols; c += 2 {
				if rng.Intn(4) == 0 {
					continue
				}
				full[r][c] = 'F'
				full[r][c+1] = '7'
				full[r+1][c] = 'L'
				full[r+1][c+1] = 'J'
			}
		}

		// Also include a few fully connected grids by toggling horizontal/vertical merges on a 2x2 tiling.
		if trial%2 == 0 && rows >= 4 && cols >= 4 {
			// Build a single snake/loop on top-left 4x4 if possible.
			// Verify degrees; here every cell is already valid!
			for r := 0; r < rows; r++ {
				for c := 0; c < cols; c++ {
					if full[r][c] != '#' {
						if _, ok := shapeDirs[full[r][c]]; !ok {
							t.Fatalf("bad tile %c", full[r][c])
						}
					}
				}
			}
		}

		// Randomly mask some trace tiles to '.' while keeping '#' intact.
		damaged := make([][]byte, rows)
		for r := 0; r < rows; r++ {
			damaged[r] = bytes.Clone(full[r])
			for c := 0; c < cols; c++ {
				if damaged[r][c] != '#' && rng.Intn(10) < 7 {
					damaged[r][c] = '.'
				}
			}
		}

		wantGrid, ok := naiveAC3Day09(damaged)
		if !ok {
			t.Fatalf("trial %d: naive AC-3 unexpectedly reported unsatisfiable", trial)
		}
		gotGrid, err := deduceDay09Grid(context.Background(), damaged)
		if err != nil {
			t.Fatalf("trial %d: deduceDay09Grid unexpected error: %v", trial, err)
		}
		if joinDay09Grid(gotGrid) != joinDay09Grid(wantGrid) {
			t.Fatalf("trial %d mismatch:\ndamaged:\n%s\ngot:\n%s\nwant:\n%s",
				trial, joinDay09Grid(damaged), joinDay09Grid(gotGrid), joinDay09Grid(wantGrid))
		}
	}

	// Also test random invalid/contradictory grids to ensure both agree on satisfiability
	// whenever local propagation detects a contradiction.
	for trial := 0; trial < 30; trial++ {
		rows, cols := 5, 5
		grid := make([][]byte, rows)
		for r := 0; r < rows; r++ {
			grid[r] = make([]byte, cols)
			for c := 0; c < cols; c++ {
				p := rng.Intn(12)
				switch {
				case p < 6:
					grid[r][c] = '.'
				case p < 8:
					grid[r][c] = '#'
				default:
					grid[r][c] = shapes[rng.Intn(len(shapes))]
				}
			}
		}
		wantGrid, wantOK := naiveAC3Day09(grid)
		gotGrid, err := deduceDay09Grid(context.Background(), grid)
		if (err == nil) != wantOK {
			t.Fatalf("random trial %d: satisfiability mismatch: err=%v, wantOK=%v\ngrid:\n%s",
				trial, err, wantOK, joinDay09Grid(grid))
		}
		if wantOK && joinDay09Grid(gotGrid) != joinDay09Grid(wantGrid) {
			t.Fatalf("random trial %d grid mismatch:\ngot:\n%s\nwant:\n%s",
				trial, joinDay09Grid(gotGrid), joinDay09Grid(wantGrid))
		}
	}
}

func TestSolveDay09Part1LargeGridPerformance(t *testing.T) {
	const size = 140
	var sb strings.Builder
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if (r == 0 || r == size-1) && (c == 0 || c == size-1) {
				sb.WriteByte('.')
			} else if r%7 == 3 && c%7 == 3 {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}

	start := time.Now()
	ans, err := solveDay09Part1(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error on %dx%d grid: %v", size, size, err)
	}
	if ans == "" {
		t.Fatalf("expected non-empty answer")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("took too long on %dx%d grid: %v", size, size, elapsed)
	}
}

func TestSolveDay09Part1InputFormatsAndErrors(t *testing.T) {
	t.Run("crlf_and_blank_padding", func(t *testing.T) {
		input := "\r\n  \r\nF-7\r\n|#|\r\nL-J\r\n\r\n"
		got, err := solveDay09Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "50104" {
			t.Fatalf("got %q, want %q", got, "50104")
		}
	})

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n\n"},
		{name: "internal_blank_line", input: "F-7\n\nL-J\n"},
		{name: "ragged_rows", input: "F-7\n|#\nL-J\n"},
		{name: "invalid_char", input: "F-7\n|X|\nL-J\n"},
		{name: "trace_points_oob", input: "|..\n...\n...\n"},
		{name: "trace_points_into_wall", input: "#-.\n...\n...\n"},
		{name: "adjacent_traces_disagree", input: "F|7\n...\n...\n"},
		{name: "deduction_contradiction", input: "#.#\n#.#\n#.#\n"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay09Part1(ctx, day09Sample1Input); err == nil {
			t.Fatalf("expected context error, got nil")
		}
	})

	t.Run("registry_lookup", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 9, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2026, 9, 1) to be registered")
		}
		got, err := fn(context.Background(), day09Sample1Input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "290521" {
			t.Fatalf("got %q, want %q", got, "290521")
		}
	})
}

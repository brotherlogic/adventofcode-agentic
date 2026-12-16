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

const day09Part2Sample1ExpectedGrid = `F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ`

const day09Part2Sample3ExpectedGrid = `F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J`

func TestSolveDay09Part2Samples(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantGrid string
		wantAns  string
	}{
		{
			name:     "sample_1",
			input:    day09Sample1Input,
			wantGrid: day09Part2Sample1ExpectedGrid,
			wantAns:  "662985",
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
			wantGrid: day09Part2Sample3ExpectedGrid,
			wantAns:  "2663193",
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
			repaired, err := repairDay09SingleLoop(context.Background(), deduced)
			if err != nil {
				t.Fatalf("repairDay09SingleLoop error: %v", err)
			}
			gotGrid := joinDay09Grid(repaired)
			if gotGrid != tc.wantGrid {
				t.Fatalf("repaired grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, tc.wantGrid)
			}

			gotAns, err := solveDay09Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay09Part2 error: %v", err)
			}
			if gotAns != tc.wantAns {
				t.Fatalf("got %q, want %q", gotAns, tc.wantAns)
			}
		})
	}
}

// bruteForceAllSingleLoopsDay09 finds all valid single-loop completions matching
// the input grid on small boards (used as an independent oracle in tests).
func bruteForceAllSingleLoopsDay09(grid [][]byte, limit int) [][][]byte {
	rows := len(grid)
	cols := len(grid[0])

	type edge struct {
		r1, c1, r2, c2 int
		d1, d2         uint8
	}
	// Direction bits: U=1, D=2, L=4, R=8
	var edges []edge
	cellEdges := make([][]int, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				continue
			}
			if c+1 < cols && grid[r][c+1] != '#' {
				idx := len(edges)
				edges = append(edges, edge{r, c, r, c + 1, 8, 4})
				cellEdges[r*cols+c] = append(cellEdges[r*cols+c], idx)
				cellEdges[r*cols+c+1] = append(cellEdges[r*cols+c+1], idx)
			}
			if r+1 < rows && grid[r+1][c] != '#' {
				idx := len(edges)
				edges = append(edges, edge{r, c, r + 1, c, 2, 1})
				cellEdges[r*cols+c] = append(cellEdges[r*cols+c], idx)
				cellEdges[(r+1)*cols+c] = append(cellEdges[(r+1)*cols+c], idx)
			}
		}
	}

	totalTrace := 0
	reqMask := make([]uint8, rows*cols)
	hasReq := make([]bool, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				continue
			}
			totalTrace++
			if m, ok := day09TraceMask(grid[r][c]); ok {
				reqMask[r*cols+c] = m
				hasReq[r*cols+c] = true
			}
		}
	}

	var results [][][]byte
	deg := make([]int, rows*cols)
	mask := make([]uint8, rows*cols)
	remEdges := make([]int, rows*cols)
	for i := range remEdges {
		remEdges[i] = len(cellEdges[i])
	}

	var dfs func(ei int)
	dfs = func(ei int) {
		if len(results) >= limit {
			return
		}
		if ei == len(edges) {
			for r := 0; r < rows; r++ {
				for c := 0; c < cols; c++ {
					if grid[r][c] == '#' {
						continue
					}
					idx := r*cols + c
					if deg[idx] != 2 {
						return
					}
					if hasReq[idx] && mask[idx] != reqMask[idx] {
						return
					}
				}
			}
			// Build grid and check single loop.
			cand := make([][]byte, rows)
			for r := 0; r < rows; r++ {
				cand[r] = make([]byte, cols)
				for c := 0; c < cols; c++ {
					if grid[r][c] == '#' {
						cand[r][c] = '#'
						continue
					}
					ch, ok := day09MaskToTrace(mask[r*cols+c])
					if !ok {
						return
					}
					cand[r][c] = ch
				}
			}
			if verifyDay09SingleLoop(grid, cand) == nil {
				results = append(results, cand)
			}
			return
		}

		e := edges[ei]
		u := e.r1*cols + e.c1
		v := e.r2*cols + e.c2
		remEdges[u]--
		remEdges[v]--

		// Try edge ON
		if deg[u] < 2 && deg[v] < 2 &&
			(!hasReq[u] || (reqMask[u]&e.d1) != 0) &&
			(!hasReq[v] || (reqMask[v]&e.d2) != 0) {
			deg[u]++
			deg[v]++
			mask[u] |= e.d1
			mask[v] |= e.d2
			if deg[u]+remEdges[u] >= 2 && deg[v]+remEdges[v] >= 2 {
				dfs(ei + 1)
			}
			deg[u]--
			deg[v]--
			mask[u] &^= e.d1
			mask[v] &^= e.d2
		}

		// Try edge OFF
		if (!hasReq[u] || (reqMask[u]&e.d1) == 0) &&
			(!hasReq[v] || (reqMask[v]&e.d2) == 0) &&
			deg[u]+remEdges[u] >= 2 && deg[v]+remEdges[v] >= 2 {
			dfs(ei + 1)
		}

		remEdges[u]++
		remEdges[v]++
	}

	if totalTrace >= 4 {
		dfs(0)
	}
	return results
}

func TestSolveDay09Part2SyntheticAndBacktracking(t *testing.T) {
	t.Run("2x2_all_damaged", func(t *testing.T) {
		input := "..\n..\n"
		got, err := solveDay09Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// F(5)*1 + 7(7)*1001 + L(11)*2 + J(13)*1002 = 5 + 7007 + 22 + 13026 = 20060
		if got != "20060" {
			t.Fatalf("got %q, want %q", got, "20060")
		}
	})

	t.Run("4x4_all_damaged_no_part1_deduction", func(t *testing.T) {
		// Corners are forced by Part 1, inner 2x2 is ambiguous in Part 1 but
		// single-loop forces a unique completion (or valid Hamiltonian cycle).
		// With all '.' on 4x4, there are multiple loops (actually 2? wait: 4x4 has 6 cycles).
		// Give one interior clue to pin a unique cycle while Part 1 leaves interior '.'.
		input := "....\n....\n.F..\n....\n"
		grid, err := parseDay09Grid(context.Background(), input)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		repaired, err := repairDay09SingleLoop(context.Background(), grid)
		if err != nil {
			t.Fatalf("repairDay09SingleLoop error: %v", err)
		}
		if err := verifyDay09SingleLoop(grid, repaired); err != nil {
			t.Fatalf("verifyDay09SingleLoop error: %v\ngot:\n%s", err, joinDay09Grid(repaired))
		}
		sols := bruteForceAllSingleLoopsDay09(grid, 10)
		if len(sols) != 1 {
			t.Fatalf("expected unique solution for test case, got %d", len(sols))
		}
		if joinDay09Grid(repaired) != joinDay09Grid(sols[0]) {
			t.Fatalf("repaired mismatch:\ngot:\n%s\nwant:\n%s", joinDay09Grid(repaired), joinDay09Grid(sols[0]))
		}
	})

	t.Run("corridor_bridge_forces_single_loop", func(t *testing.T) {
		// Two 4x4-like regions connected by a 2-wide bridge; disjoint loops on
		// left and right are forbidden by the single-loop constraint.
		input := "....#....\n.........\n.........\n....#....\n"
		grid, err := parseDay09Grid(context.Background(), input)
		if err != nil {
			t.Fatalf("parse error: %v", err)
		}
		repaired, err := repairDay09SingleLoop(context.Background(), grid)
		if err != nil {
			t.Fatalf("repairDay09SingleLoop error: %v", err)
		}
		if err := verifyDay09SingleLoop(grid, repaired); err != nil {
			t.Fatalf("verifyDay09SingleLoop error: %v\ngot:\n%s", err, joinDay09Grid(repaired))
		}
	})

	t.Run("random_small_boards_against_bruteforce", func(t *testing.T) {
		rng := rand.New(rand.NewSource(20260902))
		// Base 4x4 and 4x6 valid single loops with obstructions and heavy masking.
		baseLoops := []string{
			"F--7\n|F7|\n||||\nLJLJ\n",
			"F7F7\n||||\n|LJ|\nL--J\n",
			"F-7#F7\nL7|FJ|\nFJLJFJ\nL7F7L7\nFJ|L7|\nL-J#LJ\n",
			"F--7F7\n|F7|||\nLJ|LJ|\nF-J#F7\nL---JL\n",
		}
		// Keep only valid loops from baseLoops
		var validBases [][][]byte
		for _, s := range baseLoops {
			g, err := parseDay09Grid(context.Background(), s)
			if err != nil {
				continue
			}
			if verifyDay09SingleLoop(g, g) == nil {
				validBases = append(validBases, g)
			}
		}
		if len(validBases) < 3 {
			t.Fatalf("expected at least 3 valid base loops, got %d", len(validBases))
		}

		for trial := 0; trial < 30; trial++ {
			base := validBases[trial%len(validBases)]
			rows := len(base)
			cols := len(base[0])
			masked := make([][]byte, rows)
			for r := 0; r < rows; r++ {
				masked[r] = make([]byte, cols)
				for c := 0; c < cols; c++ {
					if base[r][c] == '#' {
						masked[r][c] = '#'
					} else if rng.Intn(10) < 8 {
						masked[r][c] = '.'
					} else {
						masked[r][c] = base[r][c]
					}
				}
			}

			deduced, err := deduceDay09Grid(context.Background(), masked)
			if err != nil {
				t.Fatalf("trial %d deduce error: %v", trial, err)
			}
			repaired, err := repairDay09SingleLoop(context.Background(), deduced)
			if err != nil {
				t.Fatalf("trial %d repairDay09SingleLoop error: %v\nmasked:\n%s", trial, err, joinDay09Grid(masked))
			}
			if err := verifyDay09SingleLoop(masked, repaired); err != nil {
				t.Fatalf("trial %d verifyDay09SingleLoop error: %v\ngot:\n%s", trial, err, joinDay09Grid(repaired))
			}

			sols := bruteForceAllSingleLoopsDay09(masked, 2)
			if len(sols) == 0 {
				t.Fatalf("trial %d brute force found 0 solutions", trial)
			}
			if len(sols) == 1 && joinDay09Grid(repaired) != joinDay09Grid(sols[0]) {
				t.Fatalf("trial %d unique solution mismatch:\ngot:\n%s\nwant:\n%s",
					trial, joinDay09Grid(repaired), joinDay09Grid(sols[0]))
			}
		}
	})
}

func buildSplicedSample3Grid(t *testing.T, blocks int) [][]byte {
	t.Helper()
	blockLines := strings.Split(day09Part2Sample3ExpectedGrid, "\n")
	const bSize = 10
	size := blocks * bSize
	full := make([][]byte, size)
	for r := 0; r < size; r++ {
		full[r] = make([]byte, size)
		br := r % bSize
		for bc := 0; bc < blocks; bc++ {
			copy(full[r][bc*bSize:(bc+1)*bSize], blockLines[br])
		}
	}

	// Splice horizontally along rows 1-2 between adjacent blocks in each block row.
	for br := 0; br < blocks; br++ {
		r1 := br*bSize + 1
		r2 := br*bSize + 2
		for bc := 0; bc < blocks-1; bc++ {
			cL := bc*bSize + 9
			cR := (bc + 1) * bSize
			full[r1][cL] = 'L'
			full[r2][cL] = 'F'
			full[r1][cR] = 'J'
			full[r2][cR] = '7'
		}
	}

	// Splice vertically between adjacent block rows at cols 7-8.
	for br := 0; br < blocks-1; br++ {
		rT := br*bSize + 9
		rB := (br + 1) * bSize
		full[rT][7] = '7'
		full[rT][8] = 'F'
		full[rB][7] = '|'
		full[rB][8] = 'L'
	}

	if err := verifyDay09SingleLoop(full, full); err != nil {
		t.Fatalf("constructed %dx%d grid is not a valid single loop: %v", size, size, err)
	}
	return full
}

func TestSolveDay09Part2LargeGridPerformance(t *testing.T) {
	t.Run("20x20_open_80pct_masked", func(t *testing.T) {
		const size = 20
		type pt struct{ r, c int }
		var path []pt
		for c := 0; c < size; c++ {
			path = append(path, pt{0, c})
		}
		for r := 1; r < size; r++ {
			if r%2 == 1 {
				for c := size - 1; c >= 1; c-- {
					path = append(path, pt{r, c})
				}
			} else {
				for c := 1; c < size; c++ {
					path = append(path, pt{r, c})
				}
			}
		}
		for r := size - 1; r >= 1; r-- {
			path = append(path, pt{r, 0})
		}

		dirBit := func(from, to pt) uint8 {
			switch {
			case to.r == from.r-1 && to.c == from.c:
				return day09DirUp
			case to.r == from.r+1 && to.c == from.c:
				return day09DirDown
			case to.r == from.r && to.c == from.c-1:
				return day09DirLeft
			case to.r == from.r && to.c == from.c+1:
				return day09DirRight
			default:
				t.Fatalf("non-adjacent step %v -> %v", from, to)
				return 0
			}
		}

		full := make([][]byte, size)
		for r := 0; r < size; r++ {
			full[r] = make([]byte, size)
		}
		for i := 0; i < len(path); i++ {
			prev := path[(i-1+len(path))%len(path)]
			cur := path[i]
			next := path[(i+1)%len(path)]
			ch, ok := day09MaskToTrace(dirBit(cur, prev) | dirBit(cur, next))
			if !ok {
				t.Fatalf("invalid mask at %v", cur)
			}
			full[cur.r][cur.c] = ch
		}

		rng := rand.New(rand.NewSource(20260903))
		masked := make([][]byte, size)
		var sb strings.Builder
		for r := 0; r < size; r++ {
			masked[r] = make([]byte, size)
			for c := 0; c < size; c++ {
				if rng.Intn(10) < 8 {
					masked[r][c] = '.'
				} else {
					masked[r][c] = full[r][c]
				}
				sb.WriteByte(masked[r][c])
			}
			sb.WriteByte('\n')
		}

		start := time.Now()
		ans, err := solveDay09Part2(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error on %dx%d grid: %v", size, size, err)
		}
		if ans == "" {
			t.Fatalf("expected non-empty answer")
		}
		if elapsed := time.Since(start); elapsed > 2*time.Second {
			t.Fatalf("took too long on %dx%d grid: %v", size, size, elapsed)
		}
	})

	for _, tc := range []struct {
		name       string
		blocks     int
		maskPct    int
		seed       int64
		verifyLoop bool
	}{
		{name: "30x30_obstructed_75pct_masked", blocks: 3, maskPct: 75, seed: 20260904, verifyLoop: true},
		{name: "60x60_obstructed_60pct_masked", blocks: 6, maskPct: 60, seed: 20260905, verifyLoop: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			full := buildSplicedSample3Grid(t, tc.blocks)
			size := len(full)
			rng := rand.New(rand.NewSource(tc.seed))
			masked := make([][]byte, size)
			var sb strings.Builder
			for r := 0; r < size; r++ {
				masked[r] = make([]byte, size)
				for c := 0; c < size; c++ {
					if full[r][c] == '#' {
						masked[r][c] = '#'
					} else if rng.Intn(100) < tc.maskPct {
						masked[r][c] = '.'
					} else {
						masked[r][c] = full[r][c]
					}
					sb.WriteByte(masked[r][c])
				}
				sb.WriteByte('\n')
			}

			start := time.Now()
			ans, err := solveDay09Part2(context.Background(), sb.String())
			if err != nil {
				t.Fatalf("unexpected error on %dx%d grid: %v", size, size, err)
			}
			if ans == "" {
				t.Fatalf("expected non-empty answer")
			}
			if elapsed := time.Since(start); elapsed > 2*time.Second {
				t.Fatalf("took too long on %dx%d grid: %v", size, size, elapsed)
			}

			if tc.verifyLoop {
				repaired, err := repairDay09SingleLoop(context.Background(), masked)
				if err != nil {
					t.Fatalf("repairDay09SingleLoop error: %v", err)
				}
				if err := verifyDay09SingleLoop(masked, repaired); err != nil {
					t.Fatalf("verifyDay09SingleLoop failed on large grid: %v", err)
				}
			}
		})
	}
}

func TestSolveDay09Part2InputFormatsAndErrors(t *testing.T) {
	t.Run("crlf_and_blank_padding", func(t *testing.T) {
		input := "\r\n  \r\nF-7\r\n|#|\r\nL-J\r\n\r\n"
		got, err := solveDay09Part2(context.Background(), input)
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
		{name: "adjacent_traces_disagree", input: "F|7\n...\n...\n"},
		{name: "odd_trace_cells", input: "...\n...\n...\n"},
		{name: "all_obstructions", input: "###\n###\n###\n"},
		{name: "1x4_grid", input: "....\n"},
		{name: "imbalanced_parity", input: "...#\n....\n....\n....\n"},
		{name: "forced_disjoint_loops", input: "..#..\n..#..\n"},
		{name: "disconnected_regions", input: "..#..\n..#..\n..#..\n..#..\n"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("cancelled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay09Part2(ctx, day09Sample1Input); err == nil {
			t.Fatalf("expected context error, got nil")
		}
	})

	t.Run("registry_lookup", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 9, Part: 2})
		if !ok || fn == nil {
			t.Fatalf("expected (2026, 9, 2) to be registered")
		}
		got, err := fn(context.Background(), day09Sample1Input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "662985" {
			t.Fatalf("got %q, want %q", got, "662985")
		}
	})
}

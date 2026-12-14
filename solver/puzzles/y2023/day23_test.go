package y2023

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23Sample = "" +
	"#.#####################\n" +
	"#.......#########...###\n" +
	"#######.#########.#.###\n" +
	"###.....#.>.>.###.#.###\n" +
	"###v#####.#v#.###.#.###\n" +
	"###.>...#.#.#.....#...#\n" +
	"###v###.#.#.#########.#\n" +
	"###...#.#.#.......#...#\n" +
	"#####.#.#.#######.#.###\n" +
	"#.....#.#.#.......#...#\n" +
	"#.#####.#.#.#########v#\n" +
	"#.#...#...#...###...>.#\n" +
	"#.#.#v#######v###.###v#\n" +
	"#...#.>.#...>.>.#.###.#\n" +
	"#####v#.#.###v#.#.###.#\n" +
	"#.....#...#...#.#.#...#\n" +
	"#.#########.###.#.#.###\n" +
	"#...###...#...#...#.###\n" +
	"###.###.#.###v#####v###\n" +
	"#...#...#.#.>.>.#.>.###\n" +
	"#.###.###.#.###.#.#v###\n" +
	"#.....###...###...#...#\n" +
	"#####################.#\n"

// bruteForceDay23LongestPath performs an exhaustive tile-level DFS directly on
// the parsed grid without graph contraction or DAG DP.
func bruteForceDay23LongestPath(g day23Grid, ignoreSlopes bool) (int, bool) {
	if g.startIdx == g.endIdx {
		return 0, true
	}

	visited := make([]bool, len(g.cells))
	visited[g.startIdx] = true
	best := -1

	var dfs func(idx, steps int)
	dfs = func(idx, steps int) {
		if idx == g.endIdx {
			if steps > best {
				best = steps
			}
			return
		}

		var buf [4]int
		var n int
		if ignoreSlopes {
			n = day23UndirNeighbors(g, idx, &buf)
		} else {
			n = day23OutNeighbors(g, idx, &buf)
		}
		for i := 0; i < n; i++ {
			next := buf[i]
			if visited[next] {
				continue
			}
			visited[next] = true
			dfs(next, steps+1)
			visited[next] = false
		}
	}

	dfs(g.startIdx, 0)
	if best < 0 {
		return 0, false
	}
	return best, true
}

func TestDay23Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 23, 1) solver to be registered")
	}
}

func TestSolveDay23Part1Sample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "94" {
		t.Fatalf("got %q, want %q", got, "94")
	}
}

func TestSolveDay23Part1Cases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single row grid",
			input: "#.#\n",
			want:  "0",
		},
		{
			name: "straight corridor with downhill slopes",
			input: "" +
				"#.#\n" +
				"#v#\n" +
				"#.#\n" +
				"#v#\n" +
				"#.#\n",
			want: "4",
		},
		{
			name: "opposing slope forces longer detour",
			input: "" +
				"#.#####\n" +
				"#.....#\n" +
				"#^###.#\n" +
				"#.###.#\n" +
				"#.....#\n" +
				"#.#####\n",
			want: "13",
		},
		{
			name: "perpendicular entry onto slope must continue downhill",
			input: "" +
				"#.###\n" +
				"#.>.#\n" +
				"#.#.#\n" +
				"#...#\n" +
				"###.#\n",
			want: "6",
		},
		{
			name: "parallel corridors between two junctions picks longer path",
			input: "" +
				"#.#######\n" +
				"#.......#\n" +
				"#v#####.#\n" +
				"#.#...#.#\n" +
				"#.#.#.#.#\n" +
				"#...#...#\n" +
				"#######.#\n",
			want: "16",
		},
		{
			name: "cyclic slope-free grid",
			input: "" +
				"#.###\n" +
				"#...#\n" +
				"#.#.#\n" +
				"#...#\n" +
				"#.###\n",
			want: "8",
		},
		{
			name: "CRLF and leading/trailing blank lines",
			input: "\r\n" +
				"#.###\r\n" +
				"#...#\r\n" +
				"###.#\r\n\r\n",
			want: "4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay23Part1BruteForceCrossCheck(t *testing.T) {
	sampleGrid, err := parseDay23Input(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	wantSample, ok := bruteForceDay23LongestPath(sampleGrid, false)
	if !ok || wantSample != 94 {
		t.Fatalf("brute force sample got (%d, %v), want (94, true)", wantSample, ok)
	}

	const size = 6
	slopes := []byte{'^', '>', 'v', '<'}

	for seed := int64(1); seed <= 24; seed++ {
		withSlopes := seed <= 12
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed * 131))
			// Generate random small grids until a solvable one is produced.
			for attempt := 0; attempt < 200; attempt++ {
				grid := make([][]byte, size)
				for r := 0; r < size; r++ {
					row := make([]byte, size)
					for c := 0; c < size; c++ {
						if r == 0 || r == size-1 || c == 0 || c == size-1 {
							row[c] = '#'
							continue
						}
						roll := rng.Intn(100)
						switch {
						case roll < 28:
							row[c] = '#'
						case withSlopes && roll < 44:
							row[c] = slopes[rng.Intn(len(slopes))]
						default:
							row[c] = '.'
						}
					}
					grid[r] = row
				}
				startCol := 1 + rng.Intn(size-2)
				endCol := 1 + rng.Intn(size-2)
				grid[0][startCol] = '.'
				grid[size-1][endCol] = '.'

				var sb strings.Builder
				for r := 0; r < size; r++ {
					sb.Write(grid[r])
					sb.WriteByte('\n')
				}
				input := sb.String()

				g, err := parseDay23Input(context.Background(), input)
				if err != nil {
					t.Fatalf("parse generated grid: %v", err)
				}
				want, solvable := bruteForceDay23LongestPath(g, false)
				if !solvable {
					continue
				}

				got, err := solveDay23Part1(context.Background(), input)
				if err != nil {
					t.Fatalf("solveDay23Part1 error on solvable grid: %v\n%s", err, input)
				}
				if got != strconv.Itoa(want) {
					t.Fatalf("seed %d attempt %d: got %q, want %d\n%s", seed, attempt, got, want, input)
				}
				return
			}
			t.Fatalf("failed to generate a solvable grid for seed %d", seed)
		})
	}
}

func TestSolveDay23Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{
			name: "non-rectangular rows",
			input: "" +
				"#.###\n" +
				"#..#\n" +
				"###.#\n",
		},
		{
			name: "invalid tile character",
			input: "" +
				"#.###\n" +
				"#x..#\n" +
				"###.#\n",
		},
		{
			name: "missing start path in top row",
			input: "" +
				"#####\n" +
				"#...#\n" +
				"###.#\n",
		},
		{
			name: "multiple start paths in top row",
			input: "" +
				"#.#.#\n" +
				"#...#\n" +
				"###.#\n",
		},
		{
			name: "missing end path in bottom row",
			input: "" +
				"#.###\n" +
				"#...#\n" +
				"#####\n",
		},
		{
			name: "multiple end paths in bottom row",
			input: "" +
				"#.###\n" +
				"#...#\n" +
				"#.#.#\n",
		},
		{
			name: "unreachable end blocked by forest",
			input: "" +
				"#.###\n" +
				"#####\n" +
				"###.#\n",
		},
		{
			name: "unreachable end blocked by opposing slope",
			input: "" +
				"#.###\n" +
				"#^..#\n" +
				"###.#\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay23Part1(ctx, day23Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay23Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 23, 2) solver to be registered")
	}
}

func TestSolveDay23Part2Sample(t *testing.T) {
	got, err := solveDay23Part2(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "154" {
		t.Fatalf("got %q, want %q", got, "154")
	}
}

func TestSolveDay23Part2Cases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single row grid",
			input: "#.#\n",
			want:  "0",
		},
		{
			name: "uphill slopes traversable in both directions",
			input: "" +
				"#.#\n" +
				"#^#\n" +
				"#.#\n" +
				"#^#\n" +
				"#.#\n",
			want: "4",
		},
		{
			name: "opposing slopes still allow longer loop",
			input: "" +
				"#.#####\n" +
				"#..<..#\n" +
				"#v###^#\n" +
				"#.###.#\n" +
				"#..>..#\n" +
				"#.#####\n",
			want: "13",
		},
		{
			name: "parallel corridors between junctions picks longer path",
			input: "" +
				"#.#######\n" +
				"#.......#\n" +
				"#v#####.#\n" +
				"#.#...#.#\n" +
				"#.#.#.#.#\n" +
				"#...#...#\n" +
				"#######.#\n",
			want: "16",
		},
		{
			name: "dead-end branches off junctions and post-prune degree-2 chain",
			input: "" +
				"#.#####\n" +
				"#.....#\n" +
				"#.#.#.#\n" +
				"#.#...#\n" +
				"###.###\n",
			want: "10",
		},
		{
			name: "cyclic multi-loop grid",
			input: "" +
				"#.#####\n" +
				"#.....#\n" +
				"#.#.#.#\n" +
				"#.....#\n" +
				"#####.#\n",
			want: "12",
		},
		{
			name: "CRLF and leading/trailing blank lines",
			input: "\r\n" +
				"#.###\r\n" +
				"#...#\r\n" +
				"###.#\r\n\r\n",
			want: "4",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay23Part2BruteForceCrossCheck(t *testing.T) {
	sampleGrid, err := parseDay23Input(context.Background(), day23Sample)
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	wantSample, ok := bruteForceDay23LongestPath(sampleGrid, true)
	if !ok || wantSample != 154 {
		t.Fatalf("brute force sample got (%d, %v), want (154, true)", wantSample, ok)
	}

	const size = 6
	slopes := []byte{'^', '>', 'v', '<'}

	for seed := int64(1); seed <= 24; seed++ {
		t.Run(fmt.Sprintf("seed_%d", seed), func(t *testing.T) {
			rng := rand.New(rand.NewSource(seed * 257))
			for attempt := 0; attempt < 200; attempt++ {
				grid := make([][]byte, size)
				for r := 0; r < size; r++ {
					row := make([]byte, size)
					for c := 0; c < size; c++ {
						if r == 0 || r == size-1 || c == 0 || c == size-1 {
							row[c] = '#'
							continue
						}
						roll := rng.Intn(100)
						switch {
						case roll < 28:
							row[c] = '#'
						case roll < 52:
							row[c] = slopes[rng.Intn(len(slopes))]
						default:
							row[c] = '.'
						}
					}
					grid[r] = row
				}
				startCol := 1 + rng.Intn(size-2)
				endCol := 1 + rng.Intn(size-2)
				grid[0][startCol] = '.'
				grid[size-1][endCol] = '.'

				var sb strings.Builder
				for r := 0; r < size; r++ {
					sb.Write(grid[r])
					sb.WriteByte('\n')
				}
				input := sb.String()

				g, err := parseDay23Input(context.Background(), input)
				if err != nil {
					t.Fatalf("parse generated grid: %v", err)
				}
				want, solvable := bruteForceDay23LongestPath(g, true)
				if !solvable {
					continue
				}

				got, err := solveDay23Part2(context.Background(), input)
				if err != nil {
					t.Fatalf("solveDay23Part2 error on solvable grid: %v\n%s", err, input)
				}
				if got != strconv.Itoa(want) {
					t.Fatalf("seed %d attempt %d: got %q, want %d\n%s", seed, attempt, got, want, input)
				}
				return
			}
			t.Fatalf("failed to generate a solvable grid for seed %d", seed)
		})
	}
}

func TestSolveDay23Part2GridScalePerformance(t *testing.T) {
	// Build a deterministic 6x6 junction grid (36 interior junctions plus start/end)
	// with varied corridor weights via uneven spacing.
	rowPos := []int{1, 4, 8, 13, 17, 22}
	colPos := []int{1, 5, 9, 14, 19, 23}
	rows := rowPos[len(rowPos)-1] + 2
	cols := colPos[len(colPos)-1] + 2

	grid := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		grid[r] = make([]byte, cols)
		for c := 0; c < cols; c++ {
			grid[r][c] = '#'
		}
	}

	// Carve horizontal corridors along junction rows and vertical corridors along junction cols.
	for _, r := range rowPos {
		for c := colPos[0]; c <= colPos[len(colPos)-1]; c++ {
			grid[r][c] = '.'
		}
	}
	for _, c := range colPos {
		for r := rowPos[0]; r <= rowPos[len(rowPos)-1]; r++ {
			grid[r][c] = '.'
		}
	}
	// Connect start and end tiles on top and bottom borders.
	grid[0][colPos[0]] = '.'
	grid[rows-1][colPos[len(colPos)-1]] = '.'

	var sb strings.Builder
	for r := 0; r < rows; r++ {
		sb.Write(grid[r])
		sb.WriteByte('\n')
	}

	got, err := solveDay23Part2(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("solveDay23Part2 failed on 6x6 junction grid: %v", err)
	}
	val, err := strconv.Atoi(got)
	if err != nil || val <= 0 {
		t.Fatalf("expected positive integer answer, got %q (err=%v)", got, err)
	}
}

func TestSolveDay23Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{
			name: "non-rectangular rows",
			input: "" +
				"#.###\n" +
				"#..#\n" +
				"###.#\n",
		},
		{
			name: "invalid tile character",
			input: "" +
				"#.###\n" +
				"#x..#\n" +
				"###.#\n",
		},
		{
			name: "missing start path in top row",
			input: "" +
				"#####\n" +
				"#...#\n" +
				"###.#\n",
		},
		{
			name: "multiple start paths in top row",
			input: "" +
				"#.#.#\n" +
				"#...#\n" +
				"###.#\n",
		},
		{
			name: "missing end path in bottom row",
			input: "" +
				"#.###\n" +
				"#...#\n" +
				"#####\n",
		},
		{
			name: "multiple end paths in bottom row",
			input: "" +
				"#.###\n" +
				"#...#\n" +
				"#.#.#\n",
		},
		{
			name: "unreachable end blocked by forest",
			input: "" +
				"#.###\n" +
				"#####\n" +
				"###.#\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay23Part2(ctx, day23Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

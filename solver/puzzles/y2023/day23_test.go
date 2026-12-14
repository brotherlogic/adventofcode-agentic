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
func bruteForceDay23LongestPath(g day23Grid) (int, bool) {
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
		n := day23OutNeighbors(g, idx, &buf)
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
	wantSample, ok := bruteForceDay23LongestPath(sampleGrid)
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
				want, solvable := bruteForceDay23LongestPath(g)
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

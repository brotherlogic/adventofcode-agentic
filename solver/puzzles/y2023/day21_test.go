package y2023

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21Sample = "" +
	"...........\n" +
	".....###.#.\n" +
	".###.##..#.\n" +
	"..#.#...#..\n" +
	"....#.#....\n" +
	".##..S####.\n" +
	".##..#...#.\n" +
	".......##..\n" +
	".##.#.####.\n" +
	".##..##.##.\n" +
	"...........\n"

const day21Open5x5 = "" +
	".....\n" +
	".....\n" +
	"..S..\n" +
	".....\n" +
	".....\n"

func bruteForceDay21Reachable(g day21Grid, steps int) int {
	total := g.rows * g.cols
	curr := make([]bool, total)
	next := make([]bool, total)
	curr[g.startR*g.cols+g.startC] = true

	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for s := 0; s < steps; s++ {
		clear(next)
		for idx, active := range curr {
			if !active {
				continue
			}
			r := idx / g.cols
			c := idx % g.cols
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr < 0 || nr >= g.rows || nc < 0 || nc >= g.cols {
					continue
				}
				nidx := nr*g.cols + nc
				if !g.rocks[nidx] {
					next[nidx] = true
				}
			}
		}
		curr, next = next, curr
	}

	count := 0
	for _, active := range curr {
		if active {
			count++
		}
	}
	return count
}

func TestDay21Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 21, 1) solver to be registered")
	}
}

func TestCountDay21ReachableSamples(t *testing.T) {
	g, err := parseDay21Input(context.Background(), day21Sample)
	if err != nil {
		t.Fatalf("parseDay21Input unexpected error: %v", err)
	}

	cases := []struct {
		steps int
		want  int
	}{
		{steps: 0, want: 1},
		{steps: 1, want: 2},
		{steps: 2, want: 4},
		{steps: 3, want: 6},
		{steps: 6, want: 16},
	}

	for _, tc := range cases {
		got, err := countDay21Reachable(context.Background(), g, tc.steps)
		if err != nil {
			t.Fatalf("countDay21Reachable(steps=%d) unexpected error: %v", tc.steps, err)
		}
		if got != tc.want {
			t.Fatalf("countDay21Reachable(steps=%d) = %d, want %d", tc.steps, got, tc.want)
		}
	}
}

func TestCountDay21ReachableMatchesBruteForce(t *testing.T) {
	disconnectedPocket := "" +
		"S.#..\n" +
		"..#..\n" +
		"#####\n" +
		".....\n"

	cases := []struct {
		name     string
		input    string
		steps    []int
		explicit map[int]int
	}{
		{
			name:  "official 11x11 sample",
			input: day21Sample,
			steps: []int{0, 1, 2, 3, 6, 15, 64},
			explicit: map[int]int{
				0: 1,
				1: 2,
				2: 4,
				3: 6,
				6: 16,
			},
		},
		{
			name:  "isolated S surrounded by rocks",
			input: "###\n#S#\n###\n",
			steps: []int{0, 1, 2, 64},
			explicit: map[int]int{
				0:  1,
				1:  0,
				2:  0,
				64: 0,
			},
		},
		{
			name:  "1x1 grid",
			input: "S\n",
			steps: []int{0, 1, 64},
			explicit: map[int]int{
				0:  1,
				1:  0,
				64: 0,
			},
		},
		{
			name:  "1x2 corridor",
			input: "S.\n",
			steps: []int{0, 1, 2, 64},
			explicit: map[int]int{
				0:  1,
				1:  1,
				2:  1,
				64: 1,
			},
		},
		{
			name:  "open 5x5 grid",
			input: day21Open5x5,
			steps: []int{0, 1, 2, 3, 64},
			explicit: map[int]int{
				64: 13,
			},
		},
		{
			name:  "disconnected open pocket",
			input: disconnectedPocket,
			steps: []int{0, 1, 2, 3, 64},
			explicit: map[int]int{
				64: 2,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := parseDay21Input(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parseDay21Input unexpected error: %v", err)
			}
			for _, s := range tc.steps {
				want := bruteForceDay21Reachable(g, s)
				if exp, ok := tc.explicit[s]; ok && want != exp {
					t.Fatalf("bruteForce(steps=%d) = %d, expected explicit %d", s, want, exp)
				}
				got, err := countDay21Reachable(context.Background(), g, s)
				if err != nil {
					t.Fatalf("countDay21Reachable(steps=%d) unexpected error: %v", s, err)
				}
				if got != want {
					t.Fatalf("countDay21Reachable(steps=%d) = %d, want %d", s, got, want)
				}
			}
		})
	}
}

func TestSolveDay21Part1Formatting(t *testing.T) {
	sampleGrid, err := parseDay21Input(context.Background(), day21Sample)
	if err != nil {
		t.Fatalf("parseDay21Input unexpected error: %v", err)
	}
	wantSample64 := bruteForceDay21Reachable(sampleGrid, day21Part1Steps)

	crlfSample := "\r\n\r\n" + strings.ReplaceAll(day21Sample, "\n", "\r\n\r\n") + "\r\n"
	gotSample, err := solveDay21Part1(context.Background(), crlfSample)
	if err != nil {
		t.Fatalf("solveDay21Part1(sample) unexpected error: %v", err)
	}
	if wantStr := strconv.Itoa(wantSample64); gotSample != wantStr {
		t.Fatalf("solveDay21Part1(sample) = %q, want %q", gotSample, wantStr)
	}

	crlf5x5 := "\r\n" + strings.ReplaceAll(day21Open5x5, "\n", "\r\n") + "\r\n\r\n"
	got5x5, err := solveDay21Part1(context.Background(), crlf5x5)
	if err != nil {
		t.Fatalf("solveDay21Part1(5x5) unexpected error: %v", err)
	}
	if got5x5 != "13" {
		t.Fatalf("solveDay21Part1(5x5) = %q, want %q", got5x5, "13")
	}
}

func TestSolveDay21Part1Errors(t *testing.T) {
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
			name:  "ragged rows",
			input: "..S\n..\n",
		},
		{
			name:  "invalid character",
			input: "..S\n.X.\n",
		},
		{
			name:  "missing S",
			input: "...\n.#.\n...\n",
		},
		{
			name:  "duplicate S",
			input: "S..\n..S\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("negative steps", func(t *testing.T) {
		g, err := parseDay21Input(context.Background(), day21Open5x5)
		if err != nil {
			t.Fatalf("parseDay21Input unexpected error: %v", err)
		}
		if _, err := countDay21Reachable(context.Background(), g, -1); err == nil {
			t.Fatalf("expected error for negative steps, got nil")
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay21Part1(ctx, day21Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func directInfiniteDay21Reachable(g day21Grid, steps int) int64 {
	if steps == 0 {
		return 1
	}

	type pos struct {
		r, c int
	}

	visited := map[pos]struct{}{{0, 0}: {}}
	curr := []pos{{0, 0}}
	counts := [2]int64{1, 0}
	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for d := 1; d <= steps; d++ {
		next := make([]pos, 0, len(curr))
		for _, u := range curr {
			for _, dir := range dirs {
				nr := u.r + dir[0]
				nc := u.c + dir[1]
				p := pos{nr, nc}
				if _, seen := visited[p]; seen {
					continue
				}
				gr := ((g.startR+nr)%g.rows + g.rows) % g.rows
				gc := ((g.startC+nc)%g.cols + g.cols) % g.cols
				if g.rocks[gr*g.cols+gc] {
					continue
				}
				visited[p] = struct{}{}
				next = append(next, p)
			}
		}
		counts[d&1] += int64(len(next))
		curr = next
		if len(curr) == 0 {
			if counts[1] == 0 {
				return 0
			}
			return counts[steps&1]
		}
	}

	return counts[steps&1]
}

func makeSyntheticDay21Grid(size int) string {
	mid := size / 2
	var sb strings.Builder
	sb.Grow(size * (size + 1))
	state := uint64(42)
	for r := 0; r < size; r++ {
		for c := 0; c < size; c++ {
			if r == mid && c == mid {
				sb.WriteByte('S')
				continue
			}
			if r == 0 || r == mid || r == size-1 || c == 0 || c == mid || c == size-1 {
				sb.WriteByte('.')
				continue
			}
			// Deterministic xorshift64 ~18% rock density.
			state ^= state << 13
			state ^= state >> 7
			state ^= state << 17
			if state%100 < 18 {
				sb.WriteByte('#')
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func TestDay21Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 21, 2) solver to be registered")
	}
}

func TestCountDay21InfiniteReachableOfficialSamples(t *testing.T) {
	g, err := parseDay21Input(context.Background(), day21Sample)
	if err != nil {
		t.Fatalf("parseDay21Input unexpected error: %v", err)
	}

	cases := []struct {
		steps int64
		want  int64
	}{
		{steps: 6, want: 16},
		{steps: 10, want: 50},
		{steps: 50, want: 1594},
		{steps: 100, want: 6536},
		{steps: 500, want: 167004},
		{steps: 1000, want: 668697},
		{steps: 5000, want: 16733044},
	}

	for _, tc := range cases {
		got, err := countDay21InfiniteReachable(context.Background(), g, tc.steps)
		if err != nil {
			t.Fatalf("countDay21InfiniteReachable(steps=%d) unexpected error: %v", tc.steps, err)
		}
		if got != tc.want {
			t.Fatalf("countDay21InfiniteReachable(steps=%d) = %d, want %d", tc.steps, got, tc.want)
		}
	}
}

func TestCountDay21InfiniteReachableMatchesDirectBFS(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		steps    []int64
		explicit map[int64]int64
	}{
		{
			name:  "official 11x11 sample",
			input: day21Sample,
			steps: []int64{0, 1, 2, 3, 6, 10, 50, 100, 137, 160},
		},
		{
			name:  "1x1 open grid",
			input: "S\n",
			steps: []int64{0, 1, 2, 10, 26501365},
			explicit: map[int64]int64{
				0:        1,
				1:        4,
				2:        9,
				10:       121,
				26501365: 702322399865956,
			},
		},
		{
			name:  "2x2 open grid",
			input: "..\nS.\n",
			steps: []int64{0, 1, 2, 7, 26501365},
			explicit: map[int64]int64{
				0:        1,
				1:        4,
				2:        9,
				7:        64,
				26501365: 702322399865956,
			},
		},
		{
			name:  "2x2 asymmetric parity grid",
			input: ".#\nS.\n",
			steps: []int64{0, 1, 2, 3, 20, 21, 50, 51},
		},
		{
			name:  "4x5 even-odd grid with clear border",
			input: ".....\n.#.#.\n.S#..\n.....\n",
			steps: []int64{0, 1, 20, 40, 80, 100, 121},
		},
		{
			name:  "5x7 odd-odd grid with clear border",
			input: ".......\n.#.#...\n...S.#.\n.#...#.\n.......\n",
			steps: []int64{0, 12, 47, 82, 152},
		},
		{
			name:  "6x6 even-even grid with clear border",
			input: "......\n.#....\n..S.#.\n...#..\n.#..#.\n......\n",
			steps: []int64{0, 3, 9, 33, 63},
		},
		{
			name:  "isolated S",
			input: "###\n#S#\n###\n",
			steps: []int64{0, 1, 26501365},
			explicit: map[int64]int64{
				0:        1,
				1:        0,
				26501365: 0,
			},
		},
		{
			name:  "enclosed finite pocket",
			input: "####\n#S.#\n####\n",
			steps: []int64{0, 1, 2, 26501365},
			explicit: map[int64]int64{
				0:        1,
				1:        1,
				2:        1,
				26501365: 1,
			},
		},
		{
			name:  "1D horizontal corridor",
			input: "#####\n..S..\n#####\n",
			steps: []int64{0, 1, 10, 50, 26501365},
			explicit: map[int64]int64{
				0:        1,
				1:        2,
				10:       11,
				50:       51,
				26501365: 26501366,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := parseDay21Input(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parseDay21Input unexpected error: %v", err)
			}
			for _, s := range tc.steps {
				got, err := countDay21InfiniteReachable(context.Background(), g, s)
				if err != nil {
					t.Fatalf("countDay21InfiniteReachable(steps=%d) unexpected error: %v", s, err)
				}
				if exp, ok := tc.explicit[s]; ok {
					if got != exp {
						t.Fatalf("countDay21InfiniteReachable(steps=%d) = %d, want explicit %d", s, got, exp)
					}
					continue
				}
				want := directInfiniteDay21Reachable(g, int(s))
				if got != want {
					t.Fatalf("countDay21InfiniteReachable(steps=%d) = %d, want directBFS %d", s, got, want)
				}
			}
		})
	}

	t.Run("synthetic 131x131 AoC-like grid", func(t *testing.T) {
		synth := makeSyntheticDay21Grid(131)
		g, err := parseDay21Input(context.Background(), synth)
		if err != nil {
			t.Fatalf("parseDay21Input unexpected error: %v", err)
		}

		// Verify s = 65 + 4*131 = 589 against direct BFS.
		got589, err := countDay21InfiniteReachable(context.Background(), g, 589)
		if err != nil {
			t.Fatalf("countDay21InfiniteReachable(589) unexpected error: %v", err)
		}
		want589 := directInfiniteDay21Reachable(g, 589)
		if got589 != want589 {
			t.Fatalf("countDay21InfiniteReachable(589) = %d, want %d", got589, want589)
		}

		// Verify solveDay21Part2 matches manual quadratic extrapolation from 65, 196, 327, 458.
		y0 := directInfiniteDay21Reachable(g, 65)
		y1 := directInfiniteDay21Reachable(g, 196)
		y2 := directInfiniteDay21Reachable(g, 327)
		y3 := directInfiniteDay21Reachable(g, 458)
		d2a := y2 - 2*y1 + y0
		d2b := y3 - 2*y2 + y1
		if d2a != d2b {
			t.Fatalf("expected synthetic 131x131 second differences to match: %d vs %d", d2a, d2b)
		}
		n := int64(26501365 / 131)
		wantPart2 := y0 + n*(y1-y0) + (n*(n-1)/2)*d2a

		gotStr, err := solveDay21Part2(context.Background(), synth)
		if err != nil {
			t.Fatalf("solveDay21Part2 unexpected error: %v", err)
		}
		if gotStr != strconv.FormatInt(wantPart2, 10) {
			t.Fatalf("solveDay21Part2 = %q, want %q", gotStr, strconv.FormatInt(wantPart2, 10))
		}
	})
}

func TestSolveDay21Part2FormattingAndErrors(t *testing.T) {
	crlf5x5 := "\r\n" + strings.ReplaceAll(day21Open5x5, "\n", "\r\n") + "\r\n\r\n"
	got5x5, err := solveDay21Part2(context.Background(), crlf5x5)
	if err != nil {
		t.Fatalf("solveDay21Part2(5x5) unexpected error: %v", err)
	}
	if got5x5 != "702322399865956" {
		t.Fatalf("solveDay21Part2(5x5) = %q, want %q", got5x5, "702322399865956")
	}

	errCases := []struct {
		name  string
		input string
	}{
		{name: "empty input", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n  "},
		{name: "ragged rows", input: "..S\n..\n"},
		{name: "invalid character", input: "..S\n.X.\n"},
		{name: "missing S", input: "...\n.#.\n...\n"},
		{name: "duplicate S", input: "S..\n..S\n"},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("negative steps", func(t *testing.T) {
		g, err := parseDay21Input(context.Background(), day21Open5x5)
		if err != nil {
			t.Fatalf("parseDay21Input unexpected error: %v", err)
		}
		if _, err := countDay21InfiniteReachable(context.Background(), g, -1); err == nil {
			t.Fatalf("expected error for negative steps, got nil")
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay21Part2(ctx, day21Sample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

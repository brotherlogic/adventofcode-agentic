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

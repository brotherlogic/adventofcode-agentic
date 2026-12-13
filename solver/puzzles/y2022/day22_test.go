package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22SampleInput = "" +
	"        ...#\n" +
	"        .#..\n" +
	"        #...\n" +
	"        ....\n" +
	"...#.......#\n" +
	"........#...\n" +
	"..#....#....\n" +
	"..........#.\n" +
	"        ...#....\n" +
	"        .....#..\n" +
	"        .#......\n" +
	"        ......#.\n" +
	"\n" +
	"10R5L5R10L4R5L5\n"

func TestDay22Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 22, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 22, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay22Part1Sample(t *testing.T) {
	got, err := solveDay22Part1(context.Background(), day22SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6032" {
		t.Fatalf("got %q, want %q", got, "6032")
	}
}

func TestSolveDay22Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "top row starts with walls before leftmost open tile",
			input: strings.Join([]string{
				"  ##..",
				"  ....",
				"",
				"1",
			}, "\n"),
			// Start at row 1, col 5 (1-based: 1,5), move right 1 -> col 6 -> 1000*1 + 4*6 + 0 = 1024
			want: "1024",
		},
		{
			name: "wrap right onto open tile and blocked by opposite wall",
			input: strings.Join([]string{
				"...",
				"#..",
				"",
				"4R1L5",
			}, "\n"),
			// Start (1,1) facing R -> 4 steps wraps to (1,2); R -> D, 1 step to (2,2);
			// L -> R, 5 steps -> (2,3), next wraps to (2,1)='#' -> blocked at (2,3).
			// 1000*2 + 4*3 + 0 = 2012
			want: "2012",
		},
		{
			name: "wrap blocked by wall on opposite edge in all 4 directions",
			input: strings.Join([]string{
				" #..#",
				" .#..",
				" ....",
				" #...",
				"",
				"5R5R5R5",
			}, "\n"),
			// Start at (1,3) facing R:
			// 5 right: (1,3)->(1,4) then (1,5) is '#' -> stop at (1,4), facing R
			// R -> facing D (1), 5 down: (1,4)->(2,4)->(3,4)->(4,4)->wrap to (1,4)->(2,4)
			// R -> facing L (2), 5 left: (2,3) is '#' -> stop at (2,4)
			// R -> facing U (3), 5 up: (2,4)->(1,4)->wrap to (4,4)->(3,4)->(2,4)->(1,4)
			// Final: row 1, col 4, facing U (3) -> 1000*1 + 4*4 + 3 = 1019
			want: "1019",
		},
		{
			name: "wrap left and up blocked by opposite edge wall",
			input: strings.Join([]string{
				" ..#",
				" ...",
				" #..",
				"",
				"LL1R1",
			}, "\n"),
			// Start (1,2) facing R:
			// LL -> facing L (2)
			// 1 left -> (1,2) wraps? No, (1,2) is col 2 (1-based) and col 1 is ' '.
			// Wait: row 1 is " ..#", so col 1=' ', col 2='.', col 3='.', col 4='#' (1-based).
			// Left from (1,2) wraps to rightmost of row 1 which is (1,4)='#' -> blocked! Stays at (1,2).
			// R -> facing U (3)
			// 1 up from (1,2) wraps to bottommost of col 2: row 3 col 2 is '#' -> blocked! Stays at (1,2).
			// Final: row 1, col 2, facing U (3) -> 1000*1 + 4*2 + 3 = 1011
			want: "1011",
		},
		{
			name: "wrap down blocked by wall on top edge after moving off start column",
			input: strings.Join([]string{
				".#.",
				"...",
				"",
				"R1L1R5",
			}, "\n"),
			// Start (1,1) facing R:
			// R -> D, 1 -> (2,1)
			// L -> R, 1 -> (2,2)
			// R -> D, 5 -> wraps to (1,2) which is '#' -> blocked at (2,2), facing D (1)
			// Final: 1000*2 + 4*2 + 1 = 2009
			want: "2009",
		},
		{
			name: "path starting and ending with turns consecutive turns and zero steps",
			input: strings.Join([]string{
				"...",
				"...",
				"",
				"L0RR1LL0R",
			}, "\n"),
			// Start (1,1) facing R (0):
			// L -> U (3), 0 -> stay, R -> R (0), R -> D (1), 1 -> (2,1), L -> R (0), L -> U (3), 0 -> stay, R -> R (0)
			// Final: (2,1), facing 0 -> 2004
			want: "2004",
		},
		{
			name: "huge step count reduces by cycle length",
			input: strings.Join([]string{
				"  ...",
				"  ...",
				"",
				"1000000000",
			}, "\n"),
			// Row width 3, 1000000000 % 3 == 1, start (1,3) -> (1,4), facing R (0) -> 1000*1 + 4*4 + 0 = 1016
			want: "1016",
		},
		{
			name: "CRLF trailing spaces on map rows and trailing blank lines",
			input: "        ...#   \r\n" +
				"        .#..\r\n" +
				"        #...  \r\n" +
				"        ....\r\n" +
				"...#.......#\r\n" +
				"........#...\r\n" +
				"..#....#....\r\n" +
				"..........#.\r\n" +
				"        ...#....\r\n" +
				"        .....#..\r\n" +
				"        .#......\r\n" +
				"        ......#.\r\n" +
				"\r\n" +
				"10R5L5R10L4R5L5\r\n\r\n",
			want: "6032",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay22Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\n  \t \n",
		},
		{
			name: "missing path",
			input: strings.Join([]string{
				"...",
				"...",
			}, "\n"),
		},
		{
			name: "missing path after blank line",
			input: strings.Join([]string{
				"...",
				"",
				"   ",
			}, "\n"),
		},
		{
			name: "extra line after path",
			input: strings.Join([]string{
				"...",
				"",
				"10R",
				"5L",
			}, "\n"),
		},
		{
			name: "invalid map character",
			input: strings.Join([]string{
				".x.",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "no open tile on top row",
			input: strings.Join([]string{
				"###",
				"...",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "invalid path character",
			input: strings.Join([]string{
				"...",
				"",
				"10X5",
			}, "\n"),
		},
		{
			name: "integer overflow in path",
			input: strings.Join([]string{
				"...",
				"",
				"999999999999999999999999999999",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay22Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part1(ctx, day22SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want %v", err, context.Canceled)
	}
}

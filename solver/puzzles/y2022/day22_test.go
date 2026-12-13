package y2022

import (
	"context"
	"errors"
	"fmt"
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

func TestDay22Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 22, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 22, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay22Part2Sample(t *testing.T) {
	got, err := solveDay22Part2(context.Background(), day22SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5031" {
		t.Fatalf("got %q, want %q", got, "5031")
	}
}

func TestSolveDay22Part2SeamTransitions(t *testing.T) {
	// Use the sample board layout (4x4 faces) to verify specific seam transitions:
	// Face 1: rows 0..3, cols 8..11
	// Face 2: rows 4..7, cols 0..3
	// Face 3: rows 4..7, cols 4..7
	// Face 4: rows 4..7, cols 8..11
	// Face 5: rows 8..11, cols 8..11
	// Face 6: rows 8..11, cols 12..15
	board, err := parseDay22Input(context.Background(), day22SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	cube, err := buildDay22Cube(context.Background(), board)
	if err != nil {
		t.Fatalf("unexpected cube build error: %v", err)
	}

	// Right off Face 4 at (5, 11) (1-based: row 6, col 12) -> Face 6 at (8, 14) (1-based: row 9, col 15) facing down (1).
	nr, nc, nf := cube.step(board, 5, 11, 0)
	if nr != 8 || nc != 14 || nf != 1 {
		t.Fatalf("Face 4->6 transition: got (%d,%d,facing=%d), want (8,14,facing=1)", nr, nc, nf)
	}

	// Down off Face 5 at (11, 10) (1-based: row 12, col 11) -> Face 2 at (7, 1) (1-based: row 8, col 2) facing up (3).
	nr, nc, nf = cube.step(board, 11, 10, 1)
	if nr != 7 || nc != 1 || nf != 3 {
		t.Fatalf("Face 5->2 transition: got (%d,%d,facing=%d), want (7,1,facing=3)", nr, nc, nf)
	}

	// Up off Face 3 at (4, 6) (1-based: row 5, col 7) -> Face 1 at (2, 8) (1-based: row 3, col 9), which is '#' in sample.
	nr, nc, nf = cube.step(board, 4, 6, 3)
	if nr != 2 || nc != 8 || nf != 0 {
		t.Fatalf("Face 3->1 transition: got (%d,%d,facing=%d), want (2,8,facing=0)", nr, nc, nf)
	}
	if board.grid[nr][nc] != '#' {
		t.Fatalf("expected (2,8) in sample to be '#', got %q", board.grid[nr][nc])
	}
}

func makeOpenCubeBoardInput(blocks [6][2]int, size int, path string) string {
	maxBR, maxBC := 0, 0
	occupied := make(map[[2]int]bool)
	for _, b := range blocks {
		occupied[b] = true
		if b[0] > maxBR {
			maxBR = b[0]
		}
		if b[1] > maxBC {
			maxBC = b[1]
		}
	}

	var sb strings.Builder
	for br := 0; br <= maxBR; br++ {
		for lr := 0; lr < size; lr++ {
			var line strings.Builder
			for bc := 0; bc <= maxBC; bc++ {
				ch := byte(' ')
				if occupied[[2]int{br, bc}] {
					ch = '.'
				}
				for lc := 0; lc < size; lc++ {
					line.WriteByte(ch)
				}
			}
			sb.WriteString(strings.TrimRight(line.String(), " "))
			sb.WriteByte('\n')
		}
	}
	sb.WriteByte('\n')
	sb.WriteString(path)
	sb.WriteByte('\n')
	return sb.String()
}

func TestSolveDay22Part2AllElevenCubeNets(t *testing.T) {
	nets := []struct {
		name   string
		blocks [6][2]int
		size   int
	}{
		// All 11 distinct hexomino cube nets:
		{name: "1-4-1 (0,0)-(2,0)", blocks: [6][2]int{{0, 0}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 0}}, size: 4},
		{name: "1-4-1 (0,0)-(2,1)", blocks: [6][2]int{{0, 0}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 1}}, size: 4},
		{name: "1-4-1 (0,0)-(2,2)", blocks: [6][2]int{{0, 0}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 2}}, size: 4},
		{name: "1-4-1 (0,0)-(2,3)", blocks: [6][2]int{{0, 0}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 3}}, size: 4},
		{name: "1-4-1 (0,1)-(2,1) cross", blocks: [6][2]int{{0, 1}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 1}}, size: 4},
		{name: "1-4-1 (0,1)-(2,2)", blocks: [6][2]int{{0, 1}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 2}}, size: 4},
		{name: "2-3-1 (2,1)", blocks: [6][2]int{{0, 0}, {0, 1}, {1, 1}, {1, 2}, {1, 3}, {2, 1}}, size: 4},
		{name: "2-3-1 (2,2)", blocks: [6][2]int{{0, 0}, {0, 1}, {1, 1}, {1, 2}, {1, 3}, {2, 2}}, size: 4},
		{name: "2-3-1 (2,3)", blocks: [6][2]int{{0, 0}, {0, 1}, {1, 1}, {1, 2}, {1, 3}, {2, 3}}, size: 4},
		{name: "2-2-2 staircase", blocks: [6][2]int{{0, 0}, {0, 1}, {1, 1}, {1, 2}, {2, 2}, {2, 3}}, size: 4},
		{name: "3-3", blocks: [6][2]int{{0, 0}, {0, 1}, {0, 2}, {1, 2}, {1, 3}, {1, 4}}, size: 4},
		// Standard AoC 50x50 layout shape at S=4 and S=50:
		{name: "standard AoC layout S=4", blocks: [6][2]int{{0, 1}, {0, 2}, {1, 1}, {2, 0}, {2, 1}, {3, 0}}, size: 4},
		{name: "standard AoC layout S=50", blocks: [6][2]int{{0, 1}, {0, 2}, {1, 1}, {2, 0}, {2, 1}, {3, 0}}, size: 50},
	}

	dr := [4]int{0, 1, 0, -1}
	dc := [4]int{1, 0, -1, 0}

	for _, tc := range nets {
		t.Run(tc.name, func(t *testing.T) {
			input := makeOpenCubeBoardInput(tc.blocks, tc.size, "1")
			board, err := parseDay22Input(context.Background(), input)
			if err != nil {
				t.Fatalf("parseDay22Input failed: %v", err)
			}
			cube, err := buildDay22Cube(context.Background(), board)
			if err != nil {
				t.Fatalf("buildDay22Cube failed: %v", err)
			}

			// Verify every boundary step is an involution and every 4*S great-circle walk closes.
			for _, f := range cube.faces {
				for lr := 0; lr < cube.size; lr++ {
					for lc := 0; lc < cube.size; lc++ {
						// Check interior tiles only at a sample subset for S=50, all boundary tiles always.
						isBoundary := lr == 0 || lr == cube.size-1 || lc == 0 || lc == cube.size-1
						if !isBoundary && tc.size > 4 && (lr != 1 || lc != 1) {
							continue
						}
						r0, c0 := f.r0+lr, f.c0+lc
						for facing := 0; facing < 4; facing++ {
							nr := r0 + dr[facing]
							nc := c0 + dc[facing]
							offBoard := nr < 0 || nr >= board.height || nc < 0 || nc >= board.width || board.grid[nr][nc] == ' '
							if offBoard {
								sr, sc, sf := cube.step(board, r0, c0, facing)
								if sr < 0 || sr >= board.height || sc < 0 || sc >= board.width || board.grid[sr][sc] == ' ' {
									t.Fatalf("step from (%d,%d,f=%d) landed off-board at (%d,%d)", r0, c0, facing, sr, sc)
								}
								rr, rc, rf := cube.step(board, sr, sc, (sf+2)%4)
								if rr != r0 || rc != c0 || rf != (facing+2)%4 {
									t.Fatalf("involution failed for (%d,%d,f=%d) -> (%d,%d,f=%d) -> (%d,%d,f=%d)",
										r0, c0, facing, sr, sc, sf, rr, rc, rf)
								}
							}

							// Walk 4*S straight steps around the cube great circle.
							cr, cc, cf := r0, c0, facing
							for s := 0; s < 4*cube.size; s++ {
								cr, cc, cf = cube.step(board, cr, cc, cf)
							}
							if cr != r0 || cc != c0 || cf != facing {
								t.Fatalf("4*S walk from (%d,%d,f=%d) ended at (%d,%d,f=%d)",
									r0, c0, facing, cr, cc, cf)
							}
						}
					}
				}
			}

			if tc.size == 50 {
				// 4*50 = 200 steps straight right returns to start (row 1, col 51, facing 0 -> 1000*1 + 4*51 + 0 = 1204).
				fullLoopInput := makeOpenCubeBoardInput(tc.blocks, 50, fmt.Sprintf("%d", 4*50))
				got, err := solveDay22Part2(context.Background(), fullLoopInput)
				if err != nil {
					t.Fatalf("solveDay22Part2 failed on S=50 net: %v", err)
				}
				if got != "1204" {
					t.Fatalf("S=50 4*S walk got %q, want %q", got, "1204")
				}
			}
		})
	}
}

func TestSolveDay22Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "S=1 minimal 6-tile cross cube net",
			input: strings.Join([]string{
				" .",
				"....",
				" .",
				"",
				"4R1",
			}, "\n"),
			// Start (0,1) facing R(0):
			// Step 1: right off (0,1) -> (1,2) facing D(1)
			// Step 2: down from (1,2) -> (2,1) facing L(2)
			// Step 3: left from (2,1) -> (1,0) facing U(3)
			// Step 4: up from (1,0) -> (0,1) facing R(0) (back to start!)
			// Turn R -> facing D(1), step 1 -> (1,1) facing D(1)
			// Final (1-based): row 2, col 2, facing 1 -> 1000*2 + 4*2 + 1 = 2009
			want: "2009",
		},
		{
			name: "huge step count fast-forwards full 4*S cycle including facing",
			input: makeOpenCubeBoardInput(
				[6][2]int{{0, 1}, {1, 0}, {1, 1}, {1, 2}, {1, 3}, {2, 1}},
				4,
				"1000000001",
			),
			// 4*4 = 16 cycle length; 1000000001 % 16 == 1 -> start (0,4) + 1 right -> (0,5) (1-based: row 1, col 6, facing 0)
			// 1000*1 + 4*6 + 0 = 1024
			want: "1024",
		},
		{
			name: "CRLF trailing spaces and trailing blank lines on sample",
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
			want: "5031",
		},
		{
			name: "uniformly indented cube net",
			input: strings.Join([]string{
				"   .",
				"  ....",
				"   .",
				"",
				"1",
			}, "\n"),
			// Start at (0,3) (1-based row 1, col 4) facing R(0), 1 step wraps to (1,4) (1-based row 2, col 5) facing D(1).
			// 1000*2 + 4*5 + 1 = 2021
			want: "2021",
		},
		{
			name: "wall immediately across cube seam does not change facing",
			input: strings.Join([]string{
				"        ...#",
				"        .#..",
				"        #...",
				"        ....",
				"...#.......#",
				"........#...",
				"..#....#....",
				"..........#.",
				"        ...#....",
				"        .....#..",
				"        .#......",
				"        ......#.",
				"",
				"R1R1L1L2",
			}, "\n"),
			// Start (0,8) R -> R->D(1), 1 -> (1,8), R->L(2), 1 -> off left of Face 1? Wait: col 8 is left edge of Face 1.
			// Let's trace on sample directly:
			// Start (0,8) facing R(0):
			// R -> D(1), 1 -> (1,8)
			// R -> L(2), 1 -> wraps to Face 3 (4,5) facing D(1)
			// L -> R(0), 1 -> (4,6)
			// L -> U(3), 2 -> tries to step up from (4,6) onto Face 1 (2,8) which is '#'!
			// Must stay at (4,6) with facing U(3) (NOT changed to R(0)).
			// 1-based: row 5, col 7, facing 3 -> 1000*5 + 4*7 + 3 = 5031
			want: "5031",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay22Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name: "missing path",
			input: strings.Join([]string{
				" .",
				"....",
				" .",
			}, "\n"),
		},
		{
			name: "invalid map character",
			input: strings.Join([]string{
				" .",
				"..x.",
				" .",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "invalid path character",
			input: strings.Join([]string{
				" .",
				"....",
				" .",
				"",
				"1Z2",
			}, "\n"),
		},
		{
			name: "no open tile on top row",
			input: strings.Join([]string{
				" #",
				"....",
				" .",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "tile count not divisible by 6",
			input: strings.Join([]string{
				"...",
				"....",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "face area not a perfect square",
			input: strings.Join([]string{
				"....",
				"....",
				"....",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "partially filled face blocks",
			input: strings.Join([]string{
				" ..",
				"...",
				" ..",
				"...",
				"....",
				"....",
				"....",
				"....",
				"  ..",
				"  ..",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "non-foldable 2x3 hexomino",
			input: strings.Join([]string{
				"...",
				"...",
				"",
				"1",
			}, "\n"),
		},
		{
			name: "disconnected 6 faces",
			input: strings.Join([]string{
				"...   ...",
				"",
				"1",
			}, "\n"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay22Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay22Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay22Part2(ctx, day22SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want %v", err, context.Canceled)
	}
}

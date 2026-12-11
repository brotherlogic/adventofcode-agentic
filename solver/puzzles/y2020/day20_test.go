package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20SampleInput = `Tile 2311:
..##.#..#.
##..#.....
#...##..#.
####.#...#
##.##.###.
##...#.###
.#.#.#..##
..#....#..
###...#.#.
..###..###

Tile 1951:
#.##...##.
#.####...#
.....#..##
#...######
.##.#....#
.###.#####
###.##.##.
.###....#.
..#.#..#.#
#...##.#..

Tile 1171:
####...##.
#..##.#..#
##.#..#.#.
.###.####.
..###.####
.##....##.
.#...####.
#.##.####.
####..#...
.....##...

Tile 1427:
###.##.#..
.#..#.##..
.#.##.#..#
#.#.#.##.#
....#...##
...##..##.
...#.#####
.#.####.#.
..#..###.#
..##.#..#.

Tile 1489:
##.#.#....
..##...#..
.##..##...
..#...#...
#####...#.
#..#.#.#.#
...#.#.#..
##.#...##.
..##.##.##
###.##.#..

Tile 2473:
#....####.
#..#.##...
#.##..#...
######.#.#
.#...#.#.#
.#########
.###.#..#.
########.#
##...##.#.
..###.#.#.

Tile 2971:
..#.#....#
#...###...
#.#.###...
##.##..#..
.#####..##
.#..####.#
#..#.#..#.
..####.###
..#.#.###.
...#.#.#.#

Tile 2729:
...#.#.#.#
####.#....
..#.#.....
....#..#.#
.##..##.#.
.#.####...
####.#.#..
##.####...
##..#.##..
#.##...##.

Tile 3079:
#.#.#####.
.#..######
..#.......
######....
####.#..#.
.#...#.##.
#.#####.##
..#.###...
..#.......
..#.###...
`

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 20, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 20, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestSolveDay20Part1Sample(t *testing.T) {
	got, err := solveDay20Part1(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20899048083289" {
		t.Fatalf("got %q, want %q", got, "20899048083289")
	}
}

func TestSolveDay20Part1CRLFAndExtraBlankLines(t *testing.T) {
	normalized := strings.ReplaceAll(day20SampleInput, "\n\n", "\n\n\n")
	crlfInput := "\r\n\r\n" + strings.ReplaceAll(normalized, "\n", "\r\n") + "\r\n"

	got, err := solveDay20Part1(context.Background(), crlfInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20899048083289" {
		t.Fatalf("got %q, want %q", got, "20899048083289")
	}
}

func TestSolveDay20Part1Synthetic2x2AmbiguousOuterEdge(t *testing.T) {
	// Ground-truth 2x2 grid:
	//   101 | 102
	//   ----+----
	//   103 | 104
	// Tile 104's outer edges intentionally match edges present elsewhere so a naive
	// "corner == 2 unique borders" heuristic cannot classify corners without assembling.
	// Tiles below are shuffled and rotated/flipped from the ground-truth orientation.
	input := `Tile 104:
#..#
...#
...#
#.#.

Tile 101:
#..#
#...
....
.##.

Tile 103:
..##
..##
#..#
.##.

Tile 102:
####
.#..
#...
#.#.
`
	// Note: verify orientation of 103 (flipped vertically from ground truth -> D4 includes flipH+rot180)
	// and 102 (flipped horizontally) and 104 (rotated 180 deg).
	got, err := solveDay20Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "110355024" {
		t.Fatalf("got %q, want %q", got, "110355024")
	}
}

func TestSolveDay20Part1LargeIDProduct(t *testing.T) {
	// 2x2 grid whose corner IDs exceed int64 when multiplied:
	// 1000001 * 1000002 * 1000003 * 1000004 = 1000010000035000050000024
	input := `Tile 1000001:
....
...#
....
.#..

Tile 1000002:
....
#...
....
..#.

Tile 1000003:
.#..
...#
....
....

Tile 1000004:
..#.
#...
....
....
`
	got, err := solveDay20Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1000010000035000050000024"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay20Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part1(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", err)
	}
}

func TestSolveDay20Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespace only",
			input: "   \n\t\n",
		},
		{
			name: "fewer than 4 tiles",
			input: `Tile 1:
##
..
`,
		},
		{
			name: "non-square tile count (3 tiles)",
			input: `Tile 1:
##
..

Tile 2:
#.
.#

Tile 3:
..
##
`,
		},
		{
			name: "non-square tile count (5 tiles)",
			input: `Tile 1:
##
..

Tile 2:
#.
.#

Tile 3:
..
##

Tile 4:
.#
#.

Tile 5:
##
#.
`,
		},
		{
			name: "missing Tile prefix",
			input: `1:
##
..

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "missing colon in header",
			input: `Tile 1
##
..

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "non-numeric tile id",
			input: `Tile abc:
##
..

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "non-positive tile id",
			input: `Tile 0:
##
..

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "duplicate tile id",
			input: `Tile 1:
##
..

Tile 1:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "empty tile body",
			input: `Tile 1:

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "tile size less than 2",
			input: `Tile 1:
#

Tile 2:
#

Tile 3:
#

Tile 4:
#
`,
		},
		{
			name: "non-square tile rows",
			input: `Tile 1:
###
...

Tile 2:
###
...

Tile 3:
###
...

Tile 4:
###
...
`,
		},
		{
			name: "inconsistent row widths",
			input: `Tile 1:
##
...

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "mismatched tile dimensions across tiles",
			input: `Tile 1:
##
..

Tile 2:
###
...
###

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "invalid character in tile grid",
			input: `Tile 1:
#X
..

Tile 2:
##
..

Tile 3:
##
..

Tile 4:
##
..
`,
		},
		{
			name: "unsolvable tile set",
			input: `Tile 1:
####
####
####
####

Tile 2:
....
....
....
....

Tile 3:
####
####
####
####

Tile 4:
....
....
....
....
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

package y2019

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const day24SampleInitial = `....#
#..#.
#..##
..#..
#....`

func TestDay24Part1MinuteSteps(t *testing.T) {
	grid, err := parseDay24Grid(day24SampleInitial)
	if err != nil {
		t.Fatalf("parseDay24Grid(initial) unexpected error: %v", err)
	}

	expected := []string{
		`#..#.
####.
###.#
##.##
.##..`,
		`#####
....#
....#
...#.
#.###`,
		`#....
####.
...##
#.##.
.##.#`,
		`####.
....#
##..#
.....
##...`,
	}

	for i, wantLayout := range expected {
		grid = stepDay24Grid(grid)
		wantGrid, err := parseDay24Grid(wantLayout)
		if err != nil {
			t.Fatalf("parseDay24Grid(minute %d) unexpected error: %v", i+1, err)
		}
		if grid != wantGrid {
			t.Fatalf("after minute %d: got %025b, want %025b", i+1, grid, wantGrid)
		}
	}
}

func TestDay24Part1SpecExample(t *testing.T) {
	repeatedLayout := `.....
.....
.....
#....
.#...`

	gotMask, err := parseDay24Grid(repeatedLayout)
	if err != nil {
		t.Fatalf("parseDay24Grid(repeatedLayout) unexpected error: %v", err)
	}
	if gotMask != uint32(2129920) {
		t.Fatalf("biodiversity rating = %d, want 2129920", gotMask)
	}

	got, err := solveDay24Part1(context.Background(), day24SampleInitial)
	if err != nil {
		t.Fatalf("solveDay24Part1 unexpected error: %v", err)
	}
	if got != "2129920" {
		t.Fatalf("solveDay24Part1 = %q, want %q", got, "2129920")
	}
}

func TestDay24Part1EdgeCases(t *testing.T) {
	t.Run("all empty grid repeats immediately", func(t *testing.T) {
		emptyGrid := ".....\n.....\n.....\n.....\n....."
		got, err := solveDay24Part1(context.Background(), emptyGrid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("full grid dies completely then repeats empty grid", func(t *testing.T) {
		fullGrid := "#####\n#####\n#####\n#####\n#####"
		got, err := solveDay24Part1(context.Background(), fullGrid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("single bug spreads and repeats", func(t *testing.T) {
		singleBug := "#....\n.....\n.....\n.....\n....."
		got, err := solveDay24Part1(context.Background(), singleBug)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "34" {
			t.Fatalf("got %q, want %q", got, "34")
		}
	})

	t.Run("crlf and surrounding whitespace", func(t *testing.T) {
		crlfInput := "\r\n" + strings.ReplaceAll(day24SampleInitial, "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay24Part1(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "2129920" {
			t.Fatalf("got %q, want %q", got, "2129920")
		}
	})

	t.Run("invalid inputs", func(t *testing.T) {
		invalidCases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace only", input: "   \n\t\n  "},
			{name: "4 rows", input: ".....\n.....\n.....\n....."},
			{name: "6 rows", input: ".....\n.....\n.....\n.....\n.....\n....."},
			{name: "row length 4", input: "....\n.....\n.....\n.....\n....."},
			{name: "row length 6", input: "......\n.....\n.....\n.....\n....."},
			{name: "invalid char", input: "....#\n#..x.\n#..##\n..#..\n#...."},
		}
		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("pre-cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay24Part1(ctx, day24SampleInitial)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay24Part2AdjacencySymmetry(t *testing.T) {
	if day24OuterMasks[day24CenterIdx] != 0 || day24SameMasks[day24CenterIdx] != 0 || day24InnerMasks[day24CenterIdx] != 0 {
		t.Fatalf("center tile must have 0 neighbors, got outer=%b same=%b inner=%b",
			day24OuterMasks[day24CenterIdx], day24SameMasks[day24CenterIdx], day24InnerMasks[day24CenterIdx])
	}

	bitAt := func(x, y int) uint32 {
		return uint32(1) << (y*day24Size + x)
	}

	// Tile 19: (3,3) -> 4 same-level neighbors: (3,2), (2,3), (4,3), (3,4)
	idx19 := 3*day24Size + 3
	wantSame19 := bitAt(3, 2) | bitAt(2, 3) | bitAt(4, 3) | bitAt(3, 4)
	if day24OuterMasks[idx19] != 0 || day24InnerMasks[idx19] != 0 || day24SameMasks[idx19] != wantSame19 {
		t.Fatalf("tile 19 masks mismatch: outer=%025b same=%025b (want %025b) inner=%025b",
			day24OuterMasks[idx19], day24SameMasks[idx19], wantSame19, day24InnerMasks[idx19])
	}

	// Tile G: (1,1) -> 4 same-level neighbors: (1,0), (0,1), (2,1), (1,2)
	idxG := 1*day24Size + 1
	wantSameG := bitAt(1, 0) | bitAt(0, 1) | bitAt(2, 1) | bitAt(1, 2)
	if day24OuterMasks[idxG] != 0 || day24InnerMasks[idxG] != 0 || day24SameMasks[idxG] != wantSameG {
		t.Fatalf("tile G masks mismatch: outer=%025b same=%025b (want %025b) inner=%025b",
			day24OuterMasks[idxG], day24SameMasks[idxG], wantSameG, day24InnerMasks[idxG])
	}

	// Tile D: (3,0) -> 3 same-level neighbors + 1 outer neighbor (2,1)
	idxD := 0*day24Size + 3
	wantSameD := bitAt(2, 0) | bitAt(4, 0) | bitAt(3, 1)
	wantOuterD := bitAt(2, 1)
	if day24OuterMasks[idxD] != wantOuterD || day24SameMasks[idxD] != wantSameD || day24InnerMasks[idxD] != 0 {
		t.Fatalf("tile D masks mismatch: outer=%025b same=%025b inner=%025b",
			day24OuterMasks[idxD], day24SameMasks[idxD], day24InnerMasks[idxD])
	}

	// Tile E: (4,0) -> 2 same-level neighbors + 2 outer neighbors (2,1), (3,2)
	idxE := 0*day24Size + 4
	wantSameE := bitAt(3, 0) | bitAt(4, 1)
	wantOuterE := bitAt(2, 1) | bitAt(3, 2)
	if day24OuterMasks[idxE] != wantOuterE || day24SameMasks[idxE] != wantSameE || day24InnerMasks[idxE] != 0 {
		t.Fatalf("tile E masks mismatch: outer=%025b same=%025b inner=%025b",
			day24OuterMasks[idxE], day24SameMasks[idxE], day24InnerMasks[idxE])
	}

	// Tile N / 14: (3,2) -> 3 same-level neighbors + 5 inner right-column neighbors (4,0..4)
	idxN := 2*day24Size + 3
	wantSameN := bitAt(3, 1) | bitAt(4, 2) | bitAt(3, 3)
	wantInnerN := bitAt(4, 0) | bitAt(4, 1) | bitAt(4, 2) | bitAt(4, 3) | bitAt(4, 4)
	if day24OuterMasks[idxN] != 0 || day24SameMasks[idxN] != wantSameN || day24InnerMasks[idxN] != wantInnerN {
		t.Fatalf("tile N masks mismatch: outer=%025b same=%025b inner=%025b",
			day24OuterMasks[idxN], day24SameMasks[idxN], day24InnerMasks[idxN])
	}

	// Symmetry checks across all tiles
	for i := 0; i < day24Size*day24Size; i++ {
		if i == day24CenterIdx {
			continue
		}
		for j := 0; j < day24Size*day24Size; j++ {
			sameIJ := (day24SameMasks[i]>>j)&1 != 0
			sameJI := (day24SameMasks[j]>>i)&1 != 0
			if sameIJ != sameJI {
				t.Fatalf("same-level asymmetry between %d and %d", i, j)
			}
			// If i has outer neighbor j, then j must have inner neighbor i.
			outerIJ := (day24OuterMasks[i]>>j)&1 != 0
			innerJI := (day24InnerMasks[j]>>i)&1 != 0
			if outerIJ != innerJI {
				t.Fatalf("outer/inner asymmetry between %d (outer) and %d (inner)", i, j)
			}
		}
	}
}

func TestDay24Part2Spec10Minutes(t *testing.T) {
	expectedDepths := map[int]string{
		-5: "..#..\n.#.#.\n..?.#\n.#.#.\n..#..",
		-4: "...#.\n...##\n..?..\n...##\n...#.",
		-3: "#.#..\n.#...\n..?..\n.#...\n#.#..",
		-2: ".#.##\n....#\n..?.#\n...##\n.###.",
		-1: "#..##\n...##\n..?..\n...#.\n.####",
		0:  ".#...\n.#.##\n.#?..\n.....\n.....",
		1:  ".##..\n#..##\n..?.#\n##.##\n#####",
		2:  "###..\n##.#.\n#.?..\n.#.##\n#.#..",
		3:  "..###\n.....\n#.?..\n#....\n#...#",
		4:  ".###.\n#..#.\n#.?..\n##.#.\n.....",
		5:  "####.\n#..#.\n#.?#.\n####.\n.....",
	}

	variants := []struct {
		name  string
		input string
	}{
		{name: "dot center", input: day24SampleInitial},
		{name: "question center", input: "....#\n#..#.\n#.?##\n..#..\n#...."},
	}

	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			grid, err := parseDay24RecursiveGrid(v.input)
			if err != nil {
				t.Fatalf("parseDay24RecursiveGrid unexpected error: %v", err)
			}

			levels, err := simulateDay24Part2(context.Background(), grid, 10)
			if err != nil {
				t.Fatalf("simulateDay24Part2 unexpected error: %v", err)
			}

			if gotCount := countDay24Bugs(levels); gotCount != 99 {
				t.Fatalf("total bugs after 10 minutes = %d, want 99", gotCount)
			}

			for d, mask := range levels {
				if d < -5 || d > 5 {
					if mask != 0 {
						t.Fatalf("unexpected non-zero grid at depth %d: %025b", d, mask)
					}
				}
			}

			for d, layout := range expectedDepths {
				want, err := parseDay24RecursiveGrid(layout)
				if err != nil {
					t.Fatalf("parseDay24RecursiveGrid(depth %d) error: %v", d, err)
				}
				if levels[d] != want {
					t.Fatalf("depth %d mismatch:\ngot:  %025b\nwant: %025b", d, levels[d], want)
				}
			}
		})
	}
}

func TestDay24Part2EdgeCases(t *testing.T) {
	t.Run("empty grid yields 0 after 200 minutes", func(t *testing.T) {
		emptyGrid := ".....\n.....\n.....\n.....\n....."
		got, err := solveDay24Part2(context.Background(), emptyGrid)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("center hash is cleared before simulation", func(t *testing.T) {
		withCenter := "....#\n#..#.\n#####\n..#..\n#....\n"
		withoutCenter := "....#\n#..#.\n##.##\n..#..\n#....\n"
		got1, err := solveDay24Part2(context.Background(), withCenter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got2, err := solveDay24Part2(context.Background(), withoutCenter)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got1 != got2 {
			t.Fatalf("center hash should be cleared: got %q vs %q", got1, got2)
		}
	})

	t.Run("crlf and surrounding whitespace", func(t *testing.T) {
		crlfInput := "\r\n" + strings.ReplaceAll(day24SampleInitial, "\n", "\r\n") + "\r\n\r\n"
		got1, err := solveDay24Part2(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got2, err := solveDay24Part2(context.Background(), day24SampleInitial)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got1 != got2 {
			t.Fatalf("crlf mismatch: got %q, want %q", got1, got2)
		}
	})

	t.Run("invalid inputs", func(t *testing.T) {
		invalidCases := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace only", input: "   \n\t\n  "},
			{name: "4 rows", input: ".....\n.....\n.....\n....."},
			{name: "6 rows", input: ".....\n.....\n.....\n.....\n.....\n....."},
			{name: "row length 4", input: "....\n.....\n.....\n.....\n....."},
			{name: "row length 6", input: "......\n.....\n.....\n.....\n....."},
			{name: "invalid char", input: "....#\n#..x.\n#..##\n..#..\n#...."},
			{name: "question mark off center", input: "?....\n.....\n.....\n.....\n....."},
		}
		for _, tc := range invalidCases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay24Part2(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("pre-cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay24Part2(ctx, day24SampleInitial)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

package y2017

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay21SampleTwoIterations(t *testing.T) {
	t.Parallel()

	sample := strings.Join([]string{
		"../.# => ##./#../...",
		".#./..#/### => #..#/..../..../#..#",
	}, "\n")

	ctx := context.Background()

	grid1, err := solveDay21Grid(ctx, sample, 1)
	if err != nil {
		t.Fatalf("iteration 1 unexpected error: %v", err)
	}
	if grid1.size != 4 {
		t.Fatalf("iteration 1 size = %d, want 4", grid1.size)
	}
	if got := grid1.pattern(); got != "#..#/..../..../#..#" {
		t.Fatalf("iteration 1 pattern = %q, want %q", got, "#..#/..../..../#..#")
	}

	grid2, err := solveDay21Grid(ctx, sample, 2)
	if err != nil {
		t.Fatalf("iteration 2 unexpected error: %v", err)
	}
	if grid2.size != 6 {
		t.Fatalf("iteration 2 size = %d, want 6", grid2.size)
	}
	wantGrid2 := "##.##./#..#../....../##.##./#..#../......"
	if got := grid2.pattern(); got != wantGrid2 {
		t.Fatalf("iteration 2 pattern = %q, want %q", got, wantGrid2)
	}

	gotCount, err := solveDay21Iterations(ctx, sample, 2)
	if err != nil {
		t.Fatalf("solveDay21Iterations(2) unexpected error: %v", err)
	}
	if gotCount != "12" {
		t.Fatalf("solveDay21Iterations(2) = %q, want %q", gotCount, "12")
	}
}

func TestDay21DihedralSymmetriesAndOutputPreservation(t *testing.T) {
	t.Parallel()

	// All 8 dihedral orientations of ".#./..#/###".
	orientations3x3 := []string{
		".#./..#/###", // identity
		"#../#.#/##.", // rot 90 CW
		"###/#../.#.", // rot 180
		".##/#.#/..#", // rot 270 CW
		".#./#../###", // horiz flip
		"##./#.#/#..", // horiz flip + rot 90 CW
		"###/..#/.#.", // horiz flip + rot 180
		"..#/#.#/.##", // horiz flip + rot 270 CW
	}
	asymmetricOut4x4 := "#.../..../..../...."

	for i, lhs := range orientations3x3 {
		input := lhs + " => " + asymmetricOut4x4
		grid, err := solveDay21Grid(context.Background(), input, 1)
		if err != nil {
			t.Fatalf("3x3 orientation %d (%s) failed: %v", i, lhs, err)
		}
		if got := grid.pattern(); got != asymmetricOut4x4 {
			t.Fatalf("3x3 orientation %d (%s) output = %q, want %q (output must never be rotated/flipped)", i, lhs, got, asymmetricOut4x4)
		}
	}

	// All 4 orientations of "../.#" tested after a 3x3 -> 4x4 step whose 2x2 quadrants are "../.#", "#./..", ".#/..", "../#.".
	orientations2x2 := []string{
		"../.#",
		"../#.",
		".#/..",
		"#./..",
	}
	asymmetricOut3x3 := "##./#../..."
	want6x6 := "##.##./#..#../....../##.##./#..#../......"

	for i, lhs2 := range orientations2x2 {
		input := strings.Join([]string{
			".#./..#/### => #..#/..../..../#..#",
			lhs2 + " => " + asymmetricOut3x3,
		}, "\n")
		grid, err := solveDay21Grid(context.Background(), input, 2)
		if err != nil {
			t.Fatalf("2x2 orientation %d (%s) failed: %v", i, lhs2, err)
		}
		if got := grid.pattern(); got != want6x6 {
			t.Fatalf("2x2 orientation %d (%s) output = %q, want %q (output must never be rotated/flipped)", i, lhs2, got, want6x6)
		}
	}
}

func TestDay21Part1FullFiveIterations(t *testing.T) {
	t.Parallel()

	// Closed 6+1 rulebook:
	// Iter 0: 3x3 (.#./..#/###) -> 5
	// Iter 1: 4x4 (#..#/..../..../#..#) -> 4
	// Iter 2: 6x6 (4 copies of .#./..#/###) -> 20
	// Iter 3: 9x9 (9 copies of .#./..#/###) -> 45
	// Iter 4: 12x12 (9 copies of #..#/..../..../#..#) -> 36
	// Iter 5: 18x18 (36 copies of .#./..#/###) -> 180
	uniformRulebook := strings.Join([]string{
		".#./..#/### => #..#/..../..../#..#",
		"../.. => .#./..#/###",
		"../.# => .#./..#/###",
		"../## => .#./..#/###",
		".#/#. => .#./..#/###",
		".#/## => .#./..#/###",
		"##/## => .#./..#/###",
	}, "\n")

	got, err := solveDay21Part1(context.Background(), uniformRulebook)
	if err != nil {
		t.Fatalf("uniform rulebook unexpected error: %v", err)
	}
	if got != "180" {
		t.Fatalf("uniform rulebook = %q, want %q", got, "180")
	}

	// Non-uniform 5-iteration rulebook exercising multiple 2x2 and 3x3 outputs:
	// Iter 1: #..#/..../..../#..# (4x4, four ../.# quadrants)
	// Iter 2: 6x6 all '#' (4 copies of ###/###/###)
	// Iter 3: 9x9 (9 copies of #../#../#..)
	// Iter 4: 12x12 (9 copies of ..../..../..../###.)
	//   Each 4x4 splits into two ../.. (0 on), one ../## (1 on), one ../.# (9 on)
	// Iter 5: 18x18 -> 9 * (0 + 0 + 1 + 9) = 90
	variedRulebook := strings.Join([]string{
		".#./..#/### => #..#/..../..../#..#",
		"../.# => ###/###/###",
		"##/## => #../#../#..",
		"#../#../#.. => ..../..../..../###.",
		"../.. => .../.../...",
		"../## => #../.../...",
	}, "\n")

	got, err = solveDay21Part1(context.Background(), variedRulebook)
	if err != nil {
		t.Fatalf("varied rulebook unexpected error: %v", err)
	}
	if got != "90" {
		t.Fatalf("varied rulebook = %q, want %q", got, "90")
	}
}

func TestDay21InputValidationAndFormatting(t *testing.T) {
	t.Parallel()

	t.Run("CRLF and blank lines", func(t *testing.T) {
		t.Parallel()
		input := "\r\n  ../.# => ##./#../... \r\n\r\n.#./..#/### => #..#/..../..../#..#\r\n\r\n"
		got, err := solveDay21Iterations(context.Background(), input, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("duplicate identical rule accepted", func(t *testing.T) {
		t.Parallel()
		input := strings.Join([]string{
			"../.# => ##./#../...",
			"#./.. => ##./#../...",
			".#./..#/### => #..#/..../..../#..#",
		}, "\n")
		got, err := solveDay21Iterations(context.Background(), input, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12" {
			t.Fatalf("got %q, want %q", got, "12")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay21Part1(ctx, ".#./..#/### => #..#/..../..../#..#")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})

	errorCases := []struct {
		name  string
		input string
		iters int
	}{
		{
			name:  "empty input",
			input: "",
			iters: 1,
		},
		{
			name:  "whitespace only",
			input: "   \n\t\r\n ",
			iters: 1,
		},
		{
			name:  "missing arrow",
			input: "../.# ##./#../...",
			iters: 1,
		},
		{
			name:  "extra arrow",
			input: "../.# => ##./#../... => #..#/..../..../#..#",
			iters: 1,
		},
		{
			name:  "wrong dimensions 2x2 to 2x2",
			input: "../.# => ##/#.",
			iters: 1,
		},
		{
			name:  "wrong dimensions 2x2 to 4x4",
			input: "../.# => ..../..../..../....",
			iters: 1,
		},
		{
			name:  "non-square pattern",
			input: "../... => .../.../...",
			iters: 1,
		},
		{
			name:  "invalid pixel character",
			input: "../.x => ##./#../...",
			iters: 1,
		},
		{
			name: "conflicting duplicate rules",
			input: strings.Join([]string{
				"../.# => ##./#../...",
				"#./.. => .../.../...",
			}, "\n"),
			iters: 1,
		},
		{
			name:  "missing 3x3 rule for initial grid",
			input: "../.# => ##./#../...",
			iters: 1,
		},
	}

	for _, tc := range errorCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := solveDay21Iterations(context.Background(), tc.input, tc.iters); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay21Registered(t *testing.T) {
	t.Parallel()

	for _, part := range []int32{1, 2} {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 21, Part: part})
		if !ok || fn == nil {
			t.Fatalf("expected (2017, 21, %d) to be registered", part)
		}
	}
}

func TestDay21Part2EighteenIterations(t *testing.T) {
	t.Parallel()

	uniformRulebook := strings.Join([]string{
		".#./..#/### => #..#/..../..../#..#",
		"../.. => .#./..#/###",
		"../.# => .#./..#/###",
		"../## => .#./..#/###",
		".#/#. => .#./..#/###",
		".#/## => .#./..#/###",
		"##/## => .#./..#/###",
	}, "\n")

	got, err := solveDay21Part2(context.Background(), uniformRulebook)
	if err != nil {
		t.Fatalf("uniform rulebook unexpected error: %v", err)
	}
	if got != "2657205" {
		t.Fatalf("uniform rulebook = %q, want %q", got, "2657205")
	}

	coupledRulebook := strings.Join([]string{
		".#./..#/### => #.../...#/..../....",
		"#../.../..# => ..../..../..../....",
		".../.../... => #..#/..../..../#..#",
		"../.# => ###/###/###",
		"../.. => .../.../...",
		"##/## => .#./..#/###",
		"../## => #../.../..#",
	}, "\n")

	got, err = solveDay21Part2(context.Background(), coupledRulebook)
	if err != nil {
		t.Fatalf("coupled rulebook unexpected error: %v", err)
	}
	if got != "1546938" {
		t.Fatalf("coupled rulebook = %q, want %q", got, "1546938")
	}

	ctx := context.Background()
	for iters := 0; iters <= 9; iters++ {
		grid, err := solveDay21Grid(ctx, coupledRulebook, iters)
		if err != nil {
			t.Fatalf("solveDay21Grid(%d) unexpected error: %v", iters, err)
		}
		want := strconv.Itoa(grid.countOn())
		gotIter, err := solveDay21Iterations(ctx, coupledRulebook, iters)
		if err != nil {
			t.Fatalf("solveDay21Iterations(%d) unexpected error: %v", iters, err)
		}
		if gotIter != want {
			t.Fatalf("solveDay21Iterations(%d) = %q, want %q", iters, gotIter, want)
		}
	}

	exactChecks := []struct {
		iters int
		want  string
	}{
		{iters: 3, want: "21"},
		{iters: 6, want: "198"},
		{iters: 9, want: "2376"},
		{iters: 12, want: "17577"},
	}
	for _, tc := range exactChecks {
		gotIter, err := solveDay21Iterations(ctx, coupledRulebook, tc.iters)
		if err != nil {
			t.Fatalf("solveDay21Iterations(%d) unexpected error: %v", tc.iters, err)
		}
		if gotIter != tc.want {
			t.Fatalf("solveDay21Iterations(%d) = %q, want %q", tc.iters, gotIter, tc.want)
		}
	}

	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := solveDay21Part2(cancelledCtx, coupledRulebook); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context error = %v, want context.Canceled", err)
	}

	if _, err := solveDay21Part2(ctx, "../.# => ##./#../..."); err == nil {
		t.Fatalf("expected error for missing 3x3 rule, got nil")
	}
}

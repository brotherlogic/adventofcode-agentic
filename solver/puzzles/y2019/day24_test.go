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

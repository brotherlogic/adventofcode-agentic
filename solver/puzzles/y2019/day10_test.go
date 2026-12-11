package y2019

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const day10SampleSmall = ".#..#\n.....\n#####\n....#\n...##"

func TestDay10Part1SpecExamples(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantPoint day10Point
		wantCount int
		wantStr   string
	}{
		{
			name:      "5x5 example",
			input:     day10SampleSmall,
			wantPoint: day10Point{x: 3, y: 4},
			wantCount: 8,
			wantStr:   "8",
		},
		{
			name: "10x10 example 1",
			input: `......#.#.
#..#.#....
..#######.
.#.#.###..
.#..#.....
..#....#.#
#..#....#.
.##.#..###
##...#..#.
.#....####
`,
			wantPoint: day10Point{x: 5, y: 8},
			wantCount: 33,
			wantStr:   "33",
		},
		{
			name: "10x10 example 2",
			input: `#.#...#.#.
.###....#.
.#....#...
##.#.#.#.#
....#.#.#.
.##..###.#
..#...##..
..##....##
......#...
.####.###.
`,
			wantPoint: day10Point{x: 1, y: 2},
			wantCount: 35,
			wantStr:   "35",
		},
		{
			name: "10x10 example 3",
			input: `.#..#..###
####.###.#
....###.#.
..###.##.#
##.##.#.#.
....###..#
..#.#..#.#
#..#.#.###
.##...##.#
.....#.#..
`,
			wantPoint: day10Point{x: 6, y: 3},
			wantCount: 41,
			wantStr:   "41",
		},
		{
			name: "20x20 example",
			input: `.#..##.###...#######
##.############..##.
.#.######.########.#
.###.#######.####.#.
#####.##.#.##.###.##
..#####..#.#########
####################
#.####....###.#.#.##
##.#################
#####.##.###..####..
..######..##.#######
####.##.####...##..#
.#####..#.######.###
##...#.##########...
#.##########.#######
.####.#.###.###.#.##
....##.##.###..#####
.#.#.###########.###
#.#.#.#####.####.###
###.##.####.##.#..##
`,
			wantPoint: day10Point{x: 11, y: 13},
			wantCount: 210,
			wantStr:   "210",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			asteroids, err := parseDay10Map(tc.input)
			if err != nil {
				t.Fatalf("parseDay10Map failed: %v", err)
			}
			gotPoint, gotCount, err := findBestDay10Station(context.Background(), asteroids)
			if err != nil {
				t.Fatalf("findBestDay10Station failed: %v", err)
			}
			if gotPoint != tc.wantPoint || gotCount != tc.wantCount {
				t.Fatalf("got (%v, %d), want (%v, %d)", gotPoint, gotCount, tc.wantPoint, tc.wantCount)
			}

			gotStr, err := solveDay10Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay10Part1 failed: %v", err)
			}
			if gotStr != tc.wantStr {
				t.Fatalf("got %q, want %q", gotStr, tc.wantStr)
			}
		})
	}
}

func TestDay10PerAsteroidCountsSmallExample(t *testing.T) {
	asteroids, err := parseDay10Map(day10SampleSmall)
	if err != nil {
		t.Fatalf("parseDay10Map failed: %v", err)
	}

	want := map[day10Point]int{
		{x: 1, y: 0}: 7,
		{x: 4, y: 0}: 7,
		{x: 0, y: 2}: 6,
		{x: 1, y: 2}: 7,
		{x: 2, y: 2}: 7,
		{x: 3, y: 2}: 7,
		{x: 4, y: 2}: 5,
		{x: 4, y: 3}: 7,
		{x: 3, y: 4}: 8,
		{x: 4, y: 4}: 7,
	}

	if len(asteroids) != len(want) {
		t.Fatalf("got %d asteroids, want %d", len(asteroids), len(want))
	}

	seen := make(map[day10Point]struct{}, len(asteroids))
	for _, a := range asteroids {
		got := countDay10Detected(a, asteroids, seen)
		expected, ok := want[a]
		if !ok {
			t.Fatalf("unexpected asteroid %v", a)
		}
		if got != expected {
			t.Errorf("asteroid %v detected %d, want %d", a, got, expected)
		}
	}
}

func TestDay10Part1NormalizationAndEdgeCases(t *testing.T) {
	t.Run("CRLF and surrounding blank lines", func(t *testing.T) {
		input := "\r\n" + strings.ReplaceAll(day10SampleSmall, "\n", "\r\n") + "\r\n\r\n"
		got, err := solveDay10Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("got %q, want %q", got, "8")
		}
	})

	t.Run("single asteroid", func(t *testing.T) {
		got, err := solveDay10Part1(context.Background(), "#\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("collinear horizontal vertical diagonal and rational slopes", func(t *testing.T) {
		// Asteroids at (0,0), (1,0), (2,0) [horizontal], (0,1), (0,2) [vertical],
		// (1,1), (2,2) [diagonal], (1,2), (2,4) [slope 1:2], (2,1), (4,2) [slope 2:1].
		// From (0,0): sees (1,0), (0,1), (1,1), (1,2), (2,1) -> 5 distinct rays.
		input := strings.Join([]string{
			"###..",
			"###..",
			"#.#.#",
			".....",
			"..#..",
		}, "\n")
		asteroids, err := parseDay10Map(input)
		if err != nil {
			t.Fatalf("parseDay10Map failed: %v", err)
		}
		seen := make(map[day10Point]struct{}, len(asteroids))
		got := countDay10Detected(day10Point{x: 0, y: 0}, asteroids, seen)
		if got != 5 {
			t.Fatalf("from (0,0) got %d, want 5", got)
		}
	})
}

func TestDay10Part1Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), "   \n\t\r\n"); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("no asteroids", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), "...\n...\n"); err == nil {
			t.Fatalf("expected error for map without asteroids")
		}
	})

	t.Run("invalid character", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), ".#.\n.x.\n"); err == nil {
			t.Fatalf("expected error for invalid character")
		}
	})

	t.Run("jagged rows", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), ".#.\n##\n"); err == nil {
			t.Fatalf("expected error for jagged rows")
		}
	})

	t.Run("blank line in middle", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), ".#.\n\n.#.\n"); err == nil {
			t.Fatalf("expected error for blank line inside map")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part1(ctx, day10SampleSmall)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

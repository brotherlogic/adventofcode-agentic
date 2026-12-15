package y2024

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day20SampleInput = `###############
#...#...#.....#
#.#.#.#.#.###.#
#S#...#.#.#...#
#######.#.#.###
#######.#.#...#
#######.#.###.#
###..E#...#...#
###.#######.###
#...###...#...#
#.#####.#.###.#
#.#...#.#.#...#
#.#.#.#.#.#.###
#...#...#...###
###############
`

func TestDay20SampleHistogramAndBaseTime(t *testing.T) {
	ctx := context.Background()
	grid, err := parseDay20Grid(ctx, day20SampleInput)
	if err != nil {
		t.Fatalf("parseDay20Grid returned unexpected error: %v", err)
	}

	hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part1MaxCheat)
	if err != nil {
		t.Fatalf("day20CheatSavingsHistogram returned unexpected error: %v", err)
	}
	if baseDist != 84 {
		t.Fatalf("baseDist = %d, want 84", baseDist)
	}

	wantHist := map[int]int{
		2:  14,
		4:  14,
		6:  2,
		8:  4,
		10: 2,
		12: 3,
		20: 1,
		36: 1,
		38: 1,
		40: 1,
		64: 1,
	}
	if !reflect.DeepEqual(hist, wantHist) {
		t.Fatalf("histogram = %v, want %v", hist, wantHist)
	}

	got, err := solveDay20Part1(ctx, day20SampleInput)
	if err != nil {
		t.Fatalf("solveDay20Part1 returned unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("solveDay20Part1(sample) = %q, want %q", got, "0")
	}
}

func buildDay20UCorridor(length int) string {
	// Builds a U-shaped track of interior length `length`:
	// Top row has S at col 1 and track across to col `length`.
	// Middle wall row connects at col `length`.
	// Bottom row has E at col 1 and track across to col `length`.
	// Shortcut (1, c) -> (3, c) saves 2*(length - c) picoseconds.
	width := length + 2
	wallRow := strings.Repeat("#", width)
	topRow := "#S" + strings.Repeat(".", length-1) + "#"
	midRow := strings.Repeat("#", length) + ".#"
	botRow := "#E" + strings.Repeat(".", length-1) + "#"
	return strings.Join([]string{wallRow, topRow, midRow, botRow, wallRow}, "\n") + "\n"
}

func TestSolveDay20Part1Threshold100(t *testing.T) {
	tests := []struct {
		name   string
		length int
		want   string
	}{
		{
			name:   "max saving 98 is below threshold",
			length: 50,
			want:   "0",
		},
		{
			name:   "exact saving 100 is counted",
			length: 51,
			want:   "1",
		},
		{
			name:   "ten cheats saving at least 100",
			length: 60,
			want:   "10",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), buildDay20UCorridor(tc.length))
			if err != nil {
				t.Fatalf("solveDay20Part1 returned unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay20Part1EdgeCases(t *testing.T) {
	t.Run("diagonal two-step cheat", func(t *testing.T) {
		input := strings.Join([]string{
			"#######",
			"#..S#E#",
			"#.##..#",
			"#....##",
			"#######",
		}, "\n")
		ctx := context.Background()
		grid, err := parseDay20Grid(ctx, input)
		if err != nil {
			t.Fatalf("parseDay20Grid error: %v", err)
		}
		hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part1MaxCheat)
		if err != nil {
			t.Fatalf("day20CheatSavingsHistogram error: %v", err)
		}
		if baseDist != 10 {
			t.Fatalf("baseDist = %d, want 10", baseDist)
		}
		want := map[int]int{
			2: 1,
			4: 1,
			6: 1,
			8: 1,
		}
		if !reflect.DeepEqual(hist, want) {
			t.Fatalf("hist = %v, want %v", hist, want)
		}
	})

	t.Run("dead ends and isolated unreachable track pocket", func(t *testing.T) {
		input := strings.Join([]string{
			"#######",
			"#S...E#",
			"#.#.###",
			"#.#.#.#",
			"#######",
		}, "\n")
		ctx := context.Background()
		grid, err := parseDay20Grid(ctx, input)
		if err != nil {
			t.Fatalf("parseDay20Grid error: %v", err)
		}
		hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part1MaxCheat)
		if err != nil {
			t.Fatalf("day20CheatSavingsHistogram error: %v", err)
		}
		if baseDist != 4 {
			t.Fatalf("baseDist = %d, want 4", baseDist)
		}
		if len(hist) != 0 {
			t.Fatalf("expected no positive savings, got %v", hist)
		}
	})

	t.Run("crlf and surrounding blank lines", func(t *testing.T) {
		input := "\r\n  \r\n" + strings.ReplaceAll(day20SampleInput, "\n", "\r\n") + "\r\n   \r\n"
		got, err := solveDay20Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay20Part1 returned unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})
}

func TestSolveDay20Part1InvalidInputs(t *testing.T) {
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
			input: "   \n\t\r\n  ",
		},
		{
			name:  "non-rectangular grid",
			input: "#####\n#S.E#\n####\n",
		},
		{
			name:  "invalid tile character",
			input: "#####\n#S?E#\n#####\n",
		},
		{
			name:  "missing start",
			input: "#####\n#..E#\n#####\n",
		},
		{
			name:  "missing end",
			input: "#####\n#S..#\n#####\n",
		},
		{
			name:  "duplicate start",
			input: "#####\n#SSE#\n#####\n",
		},
		{
			name:  "duplicate end",
			input: "#####\n#SEE#\n#####\n",
		},
		{
			name:  "unreachable end",
			input: "#####\n#S#E#\n#####\n",
		},
		{
			name:  "interior blank line",
			input: "#####\n#S.E#\n\n#####\n",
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

func TestSolveDay20Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part1(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay20Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 20, 1) to be registered")
	}

	got, err := fn(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("registered solver returned unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func TestDay20Part2SampleHistogram(t *testing.T) {
	ctx := context.Background()
	grid, err := parseDay20Grid(ctx, day20SampleInput)
	if err != nil {
		t.Fatalf("parseDay20Grid returned unexpected error: %v", err)
	}

	hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part2MaxCheat)
	if err != nil {
		t.Fatalf("day20CheatSavingsHistogram returned unexpected error: %v", err)
	}
	if baseDist != 84 {
		t.Fatalf("baseDist = %d, want 84", baseDist)
	}

	gotGe50 := make(map[int]int)
	for saving, count := range hist {
		if saving >= 50 {
			gotGe50[saving] = count
		}
	}

	wantGe50 := map[int]int{
		50: 32,
		52: 31,
		54: 29,
		56: 39,
		58: 25,
		60: 23,
		62: 20,
		64: 19,
		66: 12,
		68: 14,
		70: 12,
		72: 22,
		74: 4,
		76: 3,
	}
	if !reflect.DeepEqual(gotGe50, wantGe50) {
		t.Fatalf("histogram (>=50) = %v, want %v", gotGe50, wantGe50)
	}

	countGe50, err := day20CountCheats(ctx, grid, day20Part2MaxCheat, 50)
	if err != nil {
		t.Fatalf("day20CountCheats returned unexpected error: %v", err)
	}
	if countGe50 != 285 {
		t.Fatalf("day20CountCheats(>=50) = %d, want 285", countGe50)
	}

	got, err := solveDay20Part2(ctx, day20SampleInput)
	if err != nil {
		t.Fatalf("solveDay20Part2 returned unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("solveDay20Part2(sample) = %q, want %q", got, "0")
	}
}

func TestSolveDay20Part2Threshold100(t *testing.T) {
	tests := []struct {
		name   string
		length int
		want   string
	}{
		{
			name:   "max saving 98 is below threshold",
			length: 50,
			want:   "0",
		},
		{
			name:   "exact saving 100 is counted",
			length: 51,
			want:   "1",
		},
		{
			name:   "four cheats saving at least 100",
			length: 52,
			want:   "4",
		},
		{
			name:   "twenty-by-twenty square minus out-of-range corners",
			length: 70,
			want:   "398",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part2(context.Background(), buildDay20UCorridor(tc.length))
			if err != nil {
				t.Fatalf("solveDay20Part2 returned unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func buildDay20VerticalUTrack(height int) string {
	rows := make([]string, 0, height+3)
	rows = append(rows, "####")
	rows = append(rows, "#S.#")
	for i := 0; i < height-1; i++ {
		rows = append(rows, "##.#")
	}
	rows = append(rows, "#E.#")
	rows = append(rows, "####")
	return strings.Join(rows, "\n") + "\n"
}

func TestDay20Part2MaxCheatDurationBoundary(t *testing.T) {
	ctx := context.Background()

	t.Run("manhattan distance 20 allowed", func(t *testing.T) {
		grid, err := parseDay20Grid(ctx, buildDay20VerticalUTrack(20))
		if err != nil {
			t.Fatalf("parseDay20Grid error: %v", err)
		}
		hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part2MaxCheat)
		if err != nil {
			t.Fatalf("day20CheatSavingsHistogram error: %v", err)
		}
		if baseDist != 22 {
			t.Fatalf("baseDist = %d, want 22", baseDist)
		}
		want := map[int]int{2: 1}
		if !reflect.DeepEqual(hist, want) {
			t.Fatalf("hist = %v, want %v", hist, want)
		}
	})

	t.Run("manhattan distance 21 disallowed", func(t *testing.T) {
		grid, err := parseDay20Grid(ctx, buildDay20VerticalUTrack(21))
		if err != nil {
			t.Fatalf("parseDay20Grid error: %v", err)
		}
		hist, baseDist, err := day20CheatSavingsHistogram(ctx, grid, day20Part2MaxCheat)
		if err != nil {
			t.Fatalf("day20CheatSavingsHistogram error: %v", err)
		}
		if baseDist != 23 {
			t.Fatalf("baseDist = %d, want 23", baseDist)
		}
		if len(hist) != 0 {
			t.Fatalf("expected empty histogram, got %v", hist)
		}
	})
}

func TestSolveDay20Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "",
		},
		{
			name:  "missing start",
			input: "#####\n#..E#\n#####\n",
		},
		{
			name:  "unreachable end",
			input: "#####\n#S#E#\n#####\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay20Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay20Part2(ctx, day20SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay20Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 20, 2) to be registered")
	}

	got, err := fn(context.Background(), day20SampleInput)
	if err != nil {
		t.Fatalf("registered solver returned unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

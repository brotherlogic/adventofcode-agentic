package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18SampleInput = "" +
	".#.#...|#.\n" +
	".....#|##|\n" +
	".|..|...#.\n" +
	"..|#.....#\n" +
	"#.#|||#|#|\n" +
	"...#.||...\n" +
	".|....|...\n" +
	"||...#|.#|\n" +
	"|.||||..|.\n" +
	"...#.|..|.\n"

const day18CyclicInput = "" +
	"#.|#|#.|##\n" +
	".....#.#..\n" +
	"..|.#||..|\n" +
	"||..#|##|#\n" +
	"#.|.#...##\n" +
	"..####.|||\n" +
	"|#.#||#|||\n" +
	"#.|||..||.\n" +
	"#|.#|.####\n" +
	"|.|.|#||..\n"

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part1Sample(t *testing.T) {
	got, err := solveDay18Part1(context.Background(), day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1147" {
		t.Fatalf("solveDay18Part1(sample) = %q, want %q", got, "1147")
	}

	grid, err := parseDay18Input(day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	after, err := simulateDay18(context.Background(), grid, 10)
	if err != nil {
		t.Fatalf("unexpected simulate error: %v", err)
	}
	trees, lumberyards, value := day18ResourceValue(after)
	if trees != 37 || lumberyards != 31 || value != 1147 {
		t.Fatalf("day18ResourceValue(sample@10) = (trees=%d, lumberyards=%d, value=%d), want (37, 31, 1147)",
			trees, lumberyards, value)
	}
}

func TestDay18Part1SampleIntermediateStates(t *testing.T) {
	expected := []string{
		strings.Join([]string{
			".......##.",
			"......|###",
			".|..|...#.",
			"..|#||...#",
			"..##||.|#|",
			"...#||||..",
			"||...|||..",
			"|||||.||.|",
			"||||||||||",
			"....||..|.",
		}, "\n"),
		strings.Join([]string{
			".......#..",
			"......|#..",
			".|.|||....",
			"..##|||..#",
			"..###|||#|",
			"...#|||||.",
			"|||||||||.",
			"||||||||||",
			"||||||||||",
			".|||||||||",
		}, "\n"),
		strings.Join([]string{
			".......#..",
			"....|||#..",
			".|.||||...",
			"..###|||.#",
			"...##|||#|",
			".||##|||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			".....|.#..",
			"...||||#..",
			".|.#||||..",
			"..###||||#",
			"...###||#|",
			"|||##|||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			"....|||#..",
			"...||||#..",
			".|.##||||.",
			"..####|||#",
			".|.###||#|",
			"|||###||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			"...||||#..",
			"...||||#..",
			".|.###|||.",
			"..#.##|||#",
			"|||#.##|#|",
			"|||###||||",
			"||||#|||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			"...||||#..",
			"..||#|##..",
			".|.####||.",
			"||#..##||#",
			"||##.##|#|",
			"|||####|||",
			"|||###||||",
			"||||||||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			"..||||##..",
			"..|#####..",
			"|||#####|.",
			"||#...##|#",
			"||##..###|",
			"||##.###||",
			"|||####|||",
			"||||#|||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			"..||###...",
			".||#####..",
			"||##...##.",
			"||#....###",
			"|##....##|",
			"||##..###|",
			"||######||",
			"|||###||||",
			"||||||||||",
			"||||||||||",
		}, "\n"),
		strings.Join([]string{
			".||##.....",
			"||###.....",
			"||##......",
			"|##.....##",
			"|##.....##",
			"|##....##|",
			"||##.####|",
			"||#####|||",
			"||||#|||||",
			"||||||||||",
		}, "\n"),
	}

	grid, err := parseDay18Input(day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	for minute, want := range expected {
		gotGrid, err := simulateDay18(context.Background(), grid, minute+1)
		if err != nil {
			t.Fatalf("minute %d: unexpected error: %v", minute+1, err)
		}
		if got := gotGrid.String(); got != want {
			t.Fatalf("minute %d grid mismatch:\ngot:\n%s\nwant:\n%s", minute+1, got, want)
		}
	}
}

func TestDay18Part1EdgeCases(t *testing.T) {
	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		crlfInput := "\r\n" + strings.ReplaceAll(day18SampleInput, "\n", "\r\n") + "\r\n"
		got, err := solveDay18Part1(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1147" {
			t.Fatalf("solveDay18Part1(crlf) = %q, want %q", got, "1147")
		}
	})

	t.Run("single_cell_grids", func(t *testing.T) {
		for _, tc := range []struct {
			input string
			after string
		}{
			{input: ".", after: "."},
			{input: "|", after: "|"},
			{input: "#", after: "."},
		} {
			got, err := solveDay18Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay18Part1(%q) unexpected error: %v", tc.input, err)
			}
			if got != "0" {
				t.Fatalf("solveDay18Part1(%q) = %q, want %q", tc.input, got, "0")
			}

			g, err := parseDay18Input(tc.input)
			if err != nil {
				t.Fatalf("parseDay18Input(%q) unexpected error: %v", tc.input, err)
			}
			step1, err := simulateDay18(context.Background(), g, 1)
			if err != nil {
				t.Fatalf("simulateDay18(%q, 1) unexpected error: %v", tc.input, err)
			}
			if step1.String() != tc.after {
				t.Fatalf("simulateDay18(%q, 1) = %q, want %q", tc.input, step1.String(), tc.after)
			}
		}
	})

	t.Run("exact_thresholds_1_minute", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			want  string
		}{
			{
				name:  "open_2_trees_stays_open",
				input: "|..\n...\n|..",
				want:  "|..\n...\n|..",
			},
			{
				name:  "open_3_trees_becomes_trees",
				input: "||.\n...\n|..",
				want:  "||.\n||.\n|..",
			},
			{
				name:  "trees_2_lumberyards_stays_trees",
				input: "#..\n.|.\n#..",
				want:  "...\n.|.\n...",
			},
			{
				name:  "trees_3_lumberyards_becomes_lumberyard",
				input: "##.\n.|.\n#..",
				want:  "##.\n.#.\n...",
			},
			{
				name:  "lumberyard_1_lumberyard_0_trees_becomes_open",
				input: "#..\n.#.\n...",
				want:  "...\n...\n...",
			},
			{
				name:  "lumberyard_0_lumberyard_1_trees_becomes_open",
				input: "|..\n.#.\n...",
				want:  "|..\n...\n...",
			},
			{
				name:  "lumberyard_1_lumberyard_1_trees_remains_lumberyard",
				input: "|#.\n.#.\n...",
				want:  "|#.\n.#.\n...",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				g, err := parseDay18Input(tc.input)
				if err != nil {
					t.Fatalf("parseDay18Input failed: %v", err)
				}
				got, err := simulateDay18(context.Background(), g, 1)
				if err != nil {
					t.Fatalf("simulateDay18 failed: %v", err)
				}
				if got.String() != tc.want {
					t.Fatalf("got:\n%s\nwant:\n%s", got.String(), tc.want)
				}
			})
		}
	})

	t.Run("simultaneous_update_isolation", func(t *testing.T) {
		// Top-left cell (0,0) clears from '#' to '.' after minute 1, while center
		// cell (1,1) must still see (0,0) as '#' during minute 1 (3 adjacent '#'
		// total) so (1,1) transitions from '|' to '#'.
		input := strings.Join([]string{
			"#||",
			"||#",
			"..#",
		}, "\n")
		g, err := parseDay18Input(input)
		if err != nil {
			t.Fatalf("parseDay18Input failed: %v", err)
		}
		got, err := simulateDay18(context.Background(), g, 1)
		if err != nil {
			t.Fatalf("simulateDay18 failed: %v", err)
		}
		want := strings.Join([]string{
			".||",
			"|##",
			"..#",
		}, "\n")
		if got.String() != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got.String(), want)
		}
	})

	t.Run("non_square_rectangular_grid", func(t *testing.T) {
		input := strings.Join([]string{
			"||##",
			"|..#",
		}, "\n")
		got, err := solveDay18Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == "" {
			t.Fatalf("expected non-empty result")
		}
		g, err := parseDay18Input(input)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}
		step1, err := simulateDay18(context.Background(), g, 1)
		if err != nil {
			t.Fatalf("simulate failed: %v", err)
		}
		wantStep1 := strings.Join([]string{
			"||#.",
			"||..",
		}, "\n")
		if step1.String() != wantStep1 {
			t.Fatalf("step 1 got:\n%s\nwant:\n%s", step1.String(), wantStep1)
		}
	})

	t.Run("all_open_grid", func(t *testing.T) {
		input := "...\n...\n...\n"
		got, err := solveDay18Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("solveDay18Part1(all_open) = %q, want %q", got, "0")
		}
	})
}

func TestDay18Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "ragged_rows", input: ".#.\n.#\n.#.\n"},
		{name: "invalid_char", input: ".#.\n.X.\n.#.\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay18Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay18Part1(ctx, day18SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part2Sample(t *testing.T) {
	got, err := solveDay18Part2(context.Background(), day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("solveDay18Part2(sample) = %q, want %q", got, "0")
	}
}

func TestDay18Part2CycleDetection(t *testing.T) {
	got, err := solveDay18Part2(context.Background(), day18CyclicInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "64" {
		t.Fatalf("solveDay18Part2(cyclic) = %q, want %q", got, "64")
	}

	grid, err := parseDay18Input(day18CyclicInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	cur := make([]byte, len(grid.cells))
	copy(cur, grid.cells)
	next := make([]byte, len(grid.cells))

	wantValues := map[int]int{
		27: 80,
		28: 64,
		29: 48,
	}

	for m := 0; m <= 100; m++ {
		simGrid, err := simulateDay18(context.Background(), grid, m)
		if err != nil {
			t.Fatalf("simulateDay18(%d) unexpected error: %v", m, err)
		}
		bruteGrid := day18Grid{
			width:  grid.width,
			height: grid.height,
			cells:  cur,
		}
		if simGrid.String() != bruteGrid.String() {
			t.Fatalf("minute %d mismatch:\nsim:\n%s\nbrute:\n%s", m, simGrid.String(), bruteGrid.String())
		}

		if wantVal, ok := wantValues[m]; ok {
			_, _, val := day18ResourceValue(bruteGrid)
			if val != wantVal {
				t.Fatalf("minute %d resource value = %d, want %d", m, val, wantVal)
			}
		}

		stepDay18(cur, next, grid.width, grid.height)
		cur, next = next, cur
	}
}

func TestDay18Part2EdgeCases(t *testing.T) {
	t.Run("crlf_and_blank_lines", func(t *testing.T) {
		crlfInput := "\r\n" + strings.ReplaceAll(day18CyclicInput, "\n", "\r\n") + "\r\n"
		got, err := solveDay18Part2(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "64" {
			t.Fatalf("solveDay18Part2(crlf) = %q, want %q", got, "64")
		}
	})

	t.Run("single_cell_grids", func(t *testing.T) {
		for _, tc := range []string{".", "|", "#"} {
			got, err := solveDay18Part2(context.Background(), tc)
			if err != nil {
				t.Fatalf("solveDay18Part2(%q) unexpected error: %v", tc, err)
			}
			if got != "0" {
				t.Fatalf("solveDay18Part2(%q) = %q, want %q", tc, got, "0")
			}
		}
	})

	t.Run("all_open_grid", func(t *testing.T) {
		got, err := solveDay18Part2(context.Background(), "...\n...\n...\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("solveDay18Part2(all_open) = %q, want %q", got, "0")
		}
	})

	t.Run("simulate_zero_and_negative_minutes", func(t *testing.T) {
		grid, err := parseDay18Input(day18CyclicInput)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		zeroGrid, err := simulateDay18(context.Background(), grid, 0)
		if err != nil {
			t.Fatalf("simulateDay18(0) unexpected error: %v", err)
		}
		if zeroGrid.String() != grid.String() {
			t.Fatalf("simulateDay18(0) modified grid:\ngot:\n%s\nwant:\n%s", zeroGrid.String(), grid.String())
		}
		if _, err := simulateDay18(context.Background(), grid, -1); err == nil {
			t.Fatalf("expected error for negative minutes")
		}
	})
}

func TestDay18Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "ragged_rows", input: ".#.\n.#\n.#.\n"},
		{name: "invalid_char", input: ".#.\n.X.\n.#.\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay18Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay18Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay18Part2(ctx, day18CyclicInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

package y2024

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15SmallerExample = "" +
	"########\n" +
	"#..O.O.#\n" +
	"##@.O..#\n" +
	"#...O..#\n" +
	"#.#.O..#\n" +
	"#...O..#\n" +
	"#......#\n" +
	"########\n" +
	"\n" +
	"<^^>>>vv<v>>v<<\n"

const day15SmallerExpectedGrid = "" +
	"########\n" +
	"#....OO#\n" +
	"##.....#\n" +
	"#.....O#\n" +
	"#.#O@..#\n" +
	"#...O..#\n" +
	"#...O..#\n" +
	"########"

const day15LargerExample = "" +
	"##########\n" +
	"#..O..O.O#\n" +
	"#......O.#\n" +
	"#.OO..O.O#\n" +
	"#..O@..O.#\n" +
	"#O#..O...#\n" +
	"#O..O..O.#\n" +
	"#.OO.O.OO#\n" +
	"#....O...#\n" +
	"##########\n" +
	"\n" +
	"<vv>^<v^>v>^vv^v>v<>v^v<v<^vv<<<^><<><>>v<vvv<>^v^>^<<<><<v<<<v^vv^v>^\n" +
	"vvv<<^>^v^^><<>>><>^<<><^vv^^<>vvv<>><^^v>^>vv<>v<<<<v<^v>^<^^>>>^<v<v\n" +
	"><>vv>v^v^<>><>>>><^^>vv>v<^^^>>v^v^<^^>v^^>v^<^v>v<>>v^v^<v>v^^<^^vv<\n" +
	"<<v<^>>^^^^>>>v^<>vvv^><v<<<>^^^vv^<vvv>^>v<^^^^v<>^>vvvv><>>v^<<^^^^^\n" +
	"^><^><>>><>^^<<^^v>>><^<v>^<vv>>v>>>^v><>^v><<<<v>>v<v<v>vvv>^<><<>^><\n" +
	"^>><>^v<><^vvv<^^<><v<<<<<><^v<<<><<<^^<v<^^^><^>>^<v^><<<^>>^v<v^v<v^\n" +
	">^>>^v>vv>^<<^v<>><<><<v<<v><>v<^vv<<<>^^v^>^^>>><<^v>>v^v><^^>>^<>vv^\n" +
	"<><^^>^^^<><vvvvv^v<v<<>^v<v>v<<^><<><<><<<^^<<<^<<>><<><^^^>^^<>^>v<>\n" +
	"^^>vv<^v^v<vv>^<><v<^v>^^^>>>^^vvv^>vvv<>>>^<^>>>>>^<<^v>^vvv<>^<><<v>\n" +
	"v^^>>><<^^<>>^v^<v^vv<>v^<<>^<^v^v><^<<<><<^<v><v<>vv>>v><v^<vv<>v^<<^\n"

const day15LargerExpectedGrid = "" +
	"##########\n" +
	"#.O.O.OOO#\n" +
	"#........#\n" +
	"#OO......#\n" +
	"#OO@.....#\n" +
	"#O#.....O#\n" +
	"#O.....OO#\n" +
	"#O.....OO#\n" +
	"#OO....OO#\n" +
	"##########"

func day15GridString(w *day15Warehouse) string {
	lines := make([]string, len(w.grid))
	for i, row := range w.grid {
		lines[i] = string(row)
	}
	return strings.Join(lines, "\n")
}

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1SmallerExample(t *testing.T) {
	w, err := parseDay15Input(context.Background(), day15SmallerExample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if err := w.simulatePart1(context.Background()); err != nil {
		t.Fatalf("simulate failed: %v", err)
	}
	if gotGrid := day15GridString(w); gotGrid != day15SmallerExpectedGrid {
		t.Fatalf("final grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, day15SmallerExpectedGrid)
	}

	got, err := solveDay15Part1(context.Background(), day15SmallerExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2028" {
		t.Fatalf("got %q, want %q", got, "2028")
	}
}

func TestDay15Part1LargerExample(t *testing.T) {
	w, err := parseDay15Input(context.Background(), day15LargerExample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if err := w.simulatePart1(context.Background()); err != nil {
		t.Fatalf("simulate failed: %v", err)
	}
	if gotGrid := day15GridString(w); gotGrid != day15LargerExpectedGrid {
		t.Fatalf("final grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, day15LargerExpectedGrid)
	}

	got, err := solveDay15Part1(context.Background(), day15LargerExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10092" {
		t.Fatalf("got %q, want %q", got, "10092")
	}
}

func TestDay15Part1SingleBoxGPS(t *testing.T) {
	input := "" +
		"#######\n" +
		"#...O..\n" +
		"#@.....\n"
	got, err := solveDay15Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "104" {
		t.Fatalf("got %q, want %q", got, "104")
	}
}

func TestDay15Part1MultiBoxPushAndWallBlock(t *testing.T) {
	input := "" +
		"########\n" +
		"#@OO.O.#\n" +
		"########\n" +
		"\n" +
		">>>>\n"
	// Initial boxes at cols 2, 3, 5.
	// Move 1 (>): robot to col 2, boxes to 3, 4, 5.
	// Move 2 (>): robot to col 3, boxes to 4, 5, 6 (against wall at col 7).
	// Moves 3 & 4 (>): blocked by wall at col 7.
	// Final boxes at row 1, cols 4, 5, 6 -> 104 + 105 + 106 = 315.
	got, err := solveDay15Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "315" {
		t.Fatalf("got %q, want %q", got, "315")
	}
}

func TestDay15Part1CRLFFormattingAndMoveWhitespace(t *testing.T) {
	input := "\r\n" +
		"######\r\n" +
		"#@O..#\r\n" +
		"######\r\n" +
		"\r\n" +
		" > \r\n" +
		"\t>\r\n"
	// Box starts at (1, 2), pushed right twice to (1, 4) -> 104.
	got, err := solveDay15Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "104" {
		t.Fatalf("got %q, want %q", got, "104")
	}
}

func TestDay15Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n\n  ",
		},
		{
			name: "ragged grid",
			input: "" +
				"#####\n" +
				"#@O#\n" +
				"#####\n",
		},
		{
			name: "missing robot",
			input: "" +
				"#####\n" +
				"#..O#\n" +
				"#####\n",
		},
		{
			name: "multiple robots",
			input: "" +
				"#####\n" +
				"#@@.#\n" +
				"#####\n",
		},
		{
			name: "invalid grid char",
			input: "" +
				"#####\n" +
				"#@X.#\n" +
				"#####\n",
		},
		{
			name: "invalid move char",
			input: "" +
				"#####\n" +
				"#@O.#\n" +
				"#####\n" +
				"\n" +
				"<^x>\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay15Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay15Part1CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay15Part1(ctx, day15SmallerExample); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

const day15Part2LargerInitialWidened = "" +
	"####################\n" +
	"##....[]....[]..[]##\n" +
	"##............[]..##\n" +
	"##..[][]....[]..[]##\n" +
	"##....[]@.....[]..##\n" +
	"##[]##....[]......##\n" +
	"##[]....[]....[]..##\n" +
	"##..[][]..[]..[][]##\n" +
	"##........[]......##\n" +
	"####################"

const day15Part2LargerExpectedGrid = "" +
	"####################\n" +
	"##[].......[].[][]##\n" +
	"##[]...........[].##\n" +
	"##[]........[][][]##\n" +
	"##[]......[]....[]##\n" +
	"##..##......[]....##\n" +
	"##..[]............##\n" +
	"##..@......[].[][]##\n" +
	"##......[][]..[]..##\n" +
	"####################"

const day15Part2SmallExample = "" +
	"#######\n" +
	"#...#.#\n" +
	"#.....#\n" +
	"#..OO@#\n" +
	"#..O..#\n" +
	"#.....#\n" +
	"#######\n" +
	"\n" +
	"<vv<<^^<<^^\n"

const day15Part2SmallExpectedGrid = "" +
	"##############\n" +
	"##...[].##..##\n" +
	"##...@.[]...##\n" +
	"##....[]....##\n" +
	"##..........##\n" +
	"##..........##\n" +
	"##############"

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2Widen(t *testing.T) {
	w, err := parseDay15Input(context.Background(), day15LargerExample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	wide := w.widen()
	if gotGrid := day15GridString(wide); gotGrid != day15Part2LargerInitialWidened {
		t.Fatalf("widened grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, day15Part2LargerInitialWidened)
	}
}

func TestDay15Part2SmallExample(t *testing.T) {
	w, err := parseDay15Input(context.Background(), day15Part2SmallExample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	wide := w.widen()
	if err := wide.simulatePart2(context.Background()); err != nil {
		t.Fatalf("simulate failed: %v", err)
	}
	if gotGrid := day15GridString(wide); gotGrid != day15Part2SmallExpectedGrid {
		t.Fatalf("final grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, day15Part2SmallExpectedGrid)
	}

	got, err := solveDay15Part2(context.Background(), day15Part2SmallExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "618" {
		t.Fatalf("got %q, want %q", got, "618")
	}
}

func TestDay15Part2LargerExample(t *testing.T) {
	w, err := parseDay15Input(context.Background(), day15LargerExample)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	wide := w.widen()
	if err := wide.simulatePart2(context.Background()); err != nil {
		t.Fatalf("simulate failed: %v", err)
	}
	if gotGrid := day15GridString(wide); gotGrid != day15Part2LargerExpectedGrid {
		t.Fatalf("final grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, day15Part2LargerExpectedGrid)
	}

	got, err := solveDay15Part2(context.Background(), day15LargerExample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9021" {
		t.Fatalf("got %q, want %q", got, "9021")
	}
}

func TestDay15Part2DiamondAndPartialBlock(t *testing.T) {
	t.Run("diamond push succeeds", func(t *testing.T) {
		input := "" +
			"#######\n" +
			"#.....#\n" +
			"#..O..#\n" +
			"#@O.O.#\n" +
			"#..O..#\n" +
			"#.....#\n" +
			"#######\n" +
			"\n" +
			">>vv>>>>>>^^<vv<<<^\n"
		got, err := solveDay15Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "824" {
			t.Fatalf("got %q, want %q", got, "824")
		}
	})

	t.Run("partial branch wall block is atomic", func(t *testing.T) {
		input := "" +
			"#######\n" +
			"#.....#\n" +
			"#.#O..#\n" +
			"#@O.O.#\n" +
			"#..O..#\n" +
			"#.....#\n" +
			"#######\n" +
			"\n" +
			">>vv>>>>>>^^<vv<<<^\n"
		got, err := solveDay15Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1224" {
			t.Fatalf("got %q, want %q", got, "1224")
		}
	})

	t.Run("horizontal multi-box push left and right", func(t *testing.T) {
		input := "" +
			"########\n" +
			"#@OO.O.#\n" +
			"########\n" +
			"\n" +
			">>>>><<<<\n"
		// Widened width 16 (cols 0..15):
		// Initial: ##@.[][]..[]..##
		// Robot at 2, boxes at (4,5), (6,7), (10,11); wall at 14.
		// >>>>> (5 right moves):
		// 1: robot->3
		// 2: robot->4, boxes -> (5,6), (7,8), (10,11)
		// 3: robot->5, boxes -> (6,7), (8,9), (10,11)
		// 4: robot->6, boxes -> (7,8), (9,10), (11,12)
		// 5: robot->7, boxes -> (8,9), (10,11), (12,13) against wall at 14.
		//Wait: let's add one more '>' to test wall block, and test '<' on a separate left-blocked line:
		// With 5 '>'s: robot at 7, boxes at 8, 10, 12.
		// Then <<<< (4 left moves): robot moves left to 6, 5, 4, 3 without pulling boxes.
		got, err := solveDay15Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// 108 + 110 + 112 = 330
		if got != "330" {
			t.Fatalf("got %q, want %q", got, "330")
		}

		leftPush := "" +
			"########\n" +
			"#.O.OO@#\n" +
			"########\n" +
			"\n" +
			"<<<<<<\n"
		// Widened: ##..[]..[][].@## (robot at 12, boxes at 4,5; 8,9; 10,11; wall at 1)
		// 1 <: robot->11, boxes (10,11)->(9,10), (8,9)->(7,8)
		// 2 <: robot->10, boxes -> (8,9), (6,7)
		// 3 <: robot->9, boxes -> (7,8), (5,6), (3,4)? No, (4,5) was pushed to (3,4) on move 3!
		// 4 <: robot->8, boxes -> (6,7), (4,5), (2,3) against wall at 1.
		// 5,6 <: blocked by wall at 1.
		// Final boxes at cols 2, 4, 6 -> 102 + 104 + 106 = 312.
		gotLeft, err := solveDay15Part2(context.Background(), leftPush)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if gotLeft != "312" {
			t.Fatalf("got %q, want %q", gotLeft, "312")
		}
	})
}

func TestDay15Part2ErrorsAndCancellation(t *testing.T) {
	if _, err := solveDay15Part2(context.Background(), "   \n"); err == nil {
		t.Fatalf("expected error for empty input, got nil")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay15Part2(ctx, day15LargerExample); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

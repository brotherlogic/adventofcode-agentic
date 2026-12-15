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

package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day18SampleInput = "" +
	".#.#.#\n" +
	"...##.\n" +
	"#....#\n" +
	"..#...\n" +
	"#.#..#\n" +
	"####..\n"

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 18, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18SimulateSteps(t *testing.T) {
	grid, err := parseDay18Grid(context.Background(), day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	tests := []struct {
		name       string
		steps      int
		wantCount  int
		wantLayout string
	}{
		{
			name:      "step_0",
			steps:     0,
			wantCount: 15,
			wantLayout: strings.TrimSuffix(day18SampleInput, "\n"),
		},
		{
			name:      "step_1",
			steps:     1,
			wantCount: 11,
			wantLayout: "..##..\n..##.#\n...##.\n......\n#.....\n#.##..",
		},
		{
			name:      "step_2",
			steps:     2,
			wantCount: 8,
			wantLayout: "..###.\n......\n..###.\n......\n.#....\n.#....",
		},
		{
			name:      "step_3",
			steps:     3,
			wantCount: 4,
			wantLayout: "...#..\n......\n...#..\n..##..\n......\n......",
		},
		{
			name:      "step_4",
			steps:     4,
			wantCount: 4,
			wantLayout: "......\n......\n..##..\n..##..\n......\n......",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := simulateDay18Part1(context.Background(), grid, tc.steps)
			if err != nil {
				t.Fatalf("unexpected simulation error: %v", err)
			}
			if got.countOn() != tc.wantCount {
				t.Fatalf("countOn() = %d, want %d", got.countOn(), tc.wantCount)
			}
			if got.format() != tc.wantLayout {
				t.Fatalf("format() =\n%s\nwant:\n%s", got.format(), tc.wantLayout)
			}
		})
	}

	if _, err := simulateDay18Part1(context.Background(), grid, -1); err == nil {
		t.Fatalf("expected error for negative step count, got nil")
	}
}

func makeDay18Smoke100x100() string {
	rows := make([][]byte, 100)
	for r := range rows {
		row := make([]byte, 100)
		for c := range row {
			row[c] = '.'
		}
		rows[r] = row
	}
	// Still life 2x2 block at (10,10)
	rows[10][10], rows[10][11] = '#', '#'
	rows[11][10], rows[11][11] = '#', '#'
	// Still life 2x2 block at (50,50)
	rows[50][50], rows[50][51] = '#', '#'
	rows[51][50], rows[51][51] = '#', '#'
	// Period-2 blinker at row 80, cols 80..82
	rows[80][80], rows[80][81], rows[80][82] = '#', '#', '#'

	var b strings.Builder
	for _, row := range rows {
		b.Write(row)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestDay18Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample_100_steps",
			input: day18SampleInput,
			want:  "4",
		},
		{
			name:  "block_still_life_4x4",
			input: "....\n.##.\n.##.\n....\n",
			want:  "4",
		},
		{
			name:  "blinker_oscillator_3x3",
			input: "...\n###\n...\n",
			want:  "3",
		},
		{
			name:  "single_on_cell",
			input: "#\n",
			want:  "0",
		},
		{
			name:  "all_off_3x3",
			input: "...\n...\n...\n",
			want:  "0",
		},
		{
			name:  "rectangular_4x6_block",
			input: "......\n.##...\n.##...\n......\n",
			want:  "4",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n  .#.#.# \r\n\r\n...##.\r\n#....#\t\r\n..#...\r\n#.#..#\r\n####..\r\n\r\n",
			want:  "4",
		},
		{
			name:  "grid_100x100_smoke",
			input: makeDay18Smoke100x100(),
			want:  "11",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay18Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "invalid_char", input: ".#.\n#?#\n.#.\n"},
		{name: "ragged_rows", input: "##\n###\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay18Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day18SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 18, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part2SimulateSteps(t *testing.T) {
	grid, err := parseDay18Grid(context.Background(), day18SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	tests := []struct {
		name       string
		steps      int
		wantCount  int
		wantLayout string
	}{
		{
			name:       "step_0",
			steps:      0,
			wantCount:  17,
			wantLayout: "##.#.#\n...##.\n#....#\n..#...\n#.#..#\n####.#",
		},
		{
			name:       "step_1",
			steps:      1,
			wantCount:  18,
			wantLayout: "#.##.#\n####.#\n...##.\n......\n#...#.\n#.####",
		},
		{
			name:       "step_2",
			steps:      2,
			wantCount:  18,
			wantLayout: "#..#.#\n#....#\n.#.##.\n...##.\n.#..##\n##.###",
		},
		{
			name:       "step_3",
			steps:      3,
			wantCount:  18,
			wantLayout: "#...##\n####.#\n..##.#\n......\n##....\n####.#",
		},
		{
			name:       "step_4",
			steps:      4,
			wantCount:  14,
			wantLayout: "#.####\n#....#\n...#..\n.##...\n#.....\n#.#..#",
		},
		{
			name:       "step_5",
			steps:      5,
			wantCount:  17,
			wantLayout: "##.###\n.##..#\n.##...\n.##...\n#.#...\n##...#",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := simulateDay18Part2(context.Background(), grid, tc.steps)
			if err != nil {
				t.Fatalf("unexpected simulation error: %v", err)
			}
			if got.countOn() != tc.wantCount {
				t.Fatalf("countOn() = %d, want %d", got.countOn(), tc.wantCount)
			}
			if got.format() != tc.wantLayout {
				t.Fatalf("format() =\n%s\nwant:\n%s", got.format(), tc.wantLayout)
			}
		})
	}

	if _, err := simulateDay18Part2(context.Background(), grid, -1); err == nil {
		t.Fatalf("expected error for negative step count, got nil")
	}
}

func TestDay18Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "centered_block_6x6",
			input: "......\n......\n..##..\n..##..\n......\n......\n",
			want:  "8",
		},
		{
			name:  "all_off_3x3",
			input: "...\n...\n...\n",
			want:  "4",
		},
		{
			name:  "all_off_2x2",
			input: "..\n..\n",
			want:  "4",
		},
		{
			name:  "single_off_cell_1x1",
			input: ".\n",
			want:  "1",
		},
		{
			name:  "single_row_1x5",
			input: ".....\n",
			want:  "2",
		},
		{
			name:  "single_col_5x1",
			input: ".\n.\n.\n.\n.\n",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n  ...\r\n\r\n...\t\r\n...\r\n\r\n",
			want:  "4",
		},
		{
			name:  "grid_100x100_smoke",
			input: makeDay18Smoke100x100(),
			want:  "15",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay18Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "invalid_char", input: ".#.\n#?#\n.#.\n"},
		{name: "ragged_rows", input: "##\n###\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay18Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 18, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day18SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

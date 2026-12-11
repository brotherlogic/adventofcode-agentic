package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day03SampleGrid = `..##.......
#...#...#..
.#....#..#.
..#.#...#.#
.#...##..#.
..#.##.....
.#.#.#....#
.#........#
#.##...#...
#...##....#
.#..#...#.#
`

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day03SampleGrid,
			want:  "7",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  ..##.......  \r\n" +
				"#...#...#..\r\n\r\n" +
				".#....#..#.\r\n" +
				"..#.#...#.#\r\n" +
				".#...##..#.\r\n" +
				"..#.##.....\r\n" +
				".#.#.#....#\r\n" +
				".#........#\r\n" +
				"#.##...#...\r\n" +
				"#...##....#\r\n" +
				"  .#..#...#.#  \r\n\r\n",
			want: "7",
		},
		{
			name:  "single_row",
			input: "..##.\n",
			want:  "0",
		},
		{
			name:  "width_one_wrapping",
			input: ".\n#\n.\n#\n",
			want:  "2",
		},
		{
			name:  "no_trees",
			input: "....\n....\n....\n....\n",
			want:  "0",
		},
		{
			name:  "all_trees_after_start",
			input: ".###\n####\n####\n####\n",
			want:  "3",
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

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "inconsistent_row_widths", input: "..##\n.#.\n"},
		{name: "invalid_character", input: "..##\n.#X.\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day03SampleGrid)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2SampleSlopeCounts(t *testing.T) {
	grid, err := parseDay03Grid(context.Background(), day03SampleGrid)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	slopes := []struct {
		right int
		down  int
		want  int
	}{
		{right: 1, down: 1, want: 2},
		{right: 3, down: 1, want: 7},
		{right: 5, down: 1, want: 3},
		{right: 7, down: 1, want: 4},
		{right: 1, down: 2, want: 2},
	}

	for _, s := range slopes {
		got, err := countDay03Trees(context.Background(), grid, s.right, s.down)
		if err != nil {
			t.Fatalf("slope (%d,%d) unexpected error: %v", s.right, s.down, err)
		}
		if got != s.want {
			t.Fatalf("slope (%d,%d) got %d, want %d", s.right, s.down, got, s.want)
		}
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day03SampleGrid,
			want:  "336",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  ..##.......  \r\n" +
				"#...#...#..\r\n\r\n" +
				".#....#..#.\r\n" +
				"..#.#...#.#\r\n" +
				".#...##..#.\r\n" +
				"..#.##.....\r\n" +
				".#.#.#....#\r\n" +
				".#........#\r\n" +
				"#.##...#...\r\n" +
				"#...##....#\r\n" +
				"  .#..#...#.#  \r\n\r\n",
			want: "336",
		},
		{
			name:  "single_row",
			input: "..##.\n",
			want:  "0",
		},
		{
			name:  "two_rows_down2_skips_bottom",
			input: ".#\n##\n",
			want:  "0",
		},
		{
			name:  "all_trees_after_start",
			input: ".###\n####\n####\n####\n####\n",
			want:  "512",
		},
		{
			name:  "width_one_wrapping",
			input: ".\n#\n#\n#\n#\n",
			want:  "512",
		},
		{
			name:  "no_trees",
			input: "....\n....\n....\n....\n",
			want:  "0",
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

func TestDay03Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "inconsistent_row_widths", input: "..##\n.#.\n"},
		{name: "invalid_character", input: "..##\n.#X.\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day03SampleGrid)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

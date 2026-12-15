package y2024

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day16Example1 = "" +
	"###############\n" +
	"#.......#....E#\n" +
	"#.#.###.#.###.#\n" +
	"#.....#.#...#.#\n" +
	"#.###.#####.#.#\n" +
	"#.#.#.......#.#\n" +
	"#.#.#####.###.#\n" +
	"#...........#.#\n" +
	"###.#.#####.#.#\n" +
	"#...#.....#.#.#\n" +
	"#.#.#.###.#.#.#\n" +
	"#.....#...#.#.#\n" +
	"#.###.#.#.#.#.#\n" +
	"#S..#.....#...#\n" +
	"###############\n"

const day16Example2 = "" +
	"#################\n" +
	"#...#...#...#..E#\n" +
	"#.#.#.#.#.#.#.#.#\n" +
	"#.#.#.#...#...#.#\n" +
	"#.#.#.#.###.#.#.#\n" +
	"#...#.#.#.....#.#\n" +
	"#.#.#.#.#.#####.#\n" +
	"#.#...#.#.#.....#\n" +
	"#.#.#####.#.###.#\n" +
	"#.#.#.......#...#\n" +
	"#.#.###.#####.###\n" +
	"#.#.#...#.....#.#\n" +
	"#.#.#.#####.###.#\n" +
	"#.#.#.........#.#\n" +
	"#.#.#.#########.#\n" +
	"#S#.............#\n" +
	"#################\n"

func TestDay16Part1Examples(t *testing.T) {
	t.Run("example1", func(t *testing.T) {
		got, err := solveDay16Part1(context.Background(), day16Example1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "7036" {
			t.Fatalf("got %q, want %q", got, "7036")
		}
	})

	t.Run("example2", func(t *testing.T) {
		got, err := solveDay16Part1(context.Background(), day16Example2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "11048" {
			t.Fatalf("got %q, want %q", got, "11048")
		}
	})
}

func TestDay16Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "straight_east_no_turns",
			input: "" +
				"#######\n" +
				"#S...E#\n" +
				"#######\n",
			want: "4",
		},
		{
			name: "reverse_west_180_turn",
			input: "" +
				"######\n" +
				"#E..S#\n" +
				"######\n",
			want: "2003",
		},
		{
			name: "immediate_north_turn_at_start",
			input: "" +
				"###\n" +
				"#E#\n" +
				"#.#\n" +
				"#S#\n" +
				"###\n",
			want: "1002",
		},
		{
			name: "immediate_south_turn_at_start",
			input: "" +
				"###\n" +
				"#S#\n" +
				"#.#\n" +
				"#E#\n" +
				"###\n",
			want: "1002",
		},
		{
			name: "longer_path_fewer_turns_wins",
			input: "" +
				"########\n" +
				"##....##\n" +
				"#..##.##\n" +
				"#S.#..E#\n" +
				"#..###.#\n" +
				"#..###.#\n" +
				"#......#\n" +
				"########\n",
			want: "3011",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(day16Example1, "\n", "\r\n") + "\r\n",
			want:  "7036",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "\n  \n\t\n",
		},
		{
			name: "internal_blank_line",
			input: "" +
				"#####\n" +
				"#S.E#\n" +
				"\n" +
				"#####\n",
		},
		{
			name: "ragged_rows",
			input: "" +
				"#####\n" +
				"#S.E#\n" +
				"####\n",
		},
		{
			name: "missing_start",
			input: "" +
				"#####\n" +
				"#..E#\n" +
				"#####\n",
		},
		{
			name: "duplicate_start",
			input: "" +
				"#####\n" +
				"#SSE#\n" +
				"#####\n",
		},
		{
			name: "missing_end",
			input: "" +
				"#####\n" +
				"#S..#\n" +
				"#####\n",
		},
		{
			name: "duplicate_end",
			input: "" +
				"#####\n" +
				"#SEE#\n" +
				"#####\n",
		},
		{
			name: "invalid_character",
			input: "" +
				"#####\n" +
				"#SXE#\n" +
				"#####\n",
		},
		{
			name: "unreachable_end",
			input: "" +
				"#####\n" +
				"#S#E#\n" +
				"#####\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay16ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay16Part1(ctx, day16Example1); !errors.Is(err, context.Canceled) {
		t.Fatalf("part1 got err=%v, want %v", err, context.Canceled)
	}
	if _, err := solveDay16Part2(ctx, day16Example1); !errors.Is(err, context.Canceled) {
		t.Fatalf("part2 got err=%v, want %v", err, context.Canceled)
	}
}

func TestDay16Registered(t *testing.T) {
	t.Run("part1", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 16, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2024, 16, 1) to be registered")
		}

		got, err := fn(context.Background(), day16Example1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "7036" {
			t.Fatalf("got %q, want %q", got, "7036")
		}
	})

	t.Run("part2", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 16, Part: 2})
		if !ok || fn == nil {
			t.Fatalf("expected (2024, 16, 2) to be registered")
		}

		got, err := fn(context.Background(), day16Example1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})
}

func TestDay16Part2Examples(t *testing.T) {
	t.Run("example1", func(t *testing.T) {
		got, err := solveDay16Part2(context.Background(), day16Example1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "45" {
			t.Fatalf("got %q, want %q", got, "45")
		}
	})

	t.Run("example2", func(t *testing.T) {
		got, err := solveDay16Part2(context.Background(), day16Example2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "64" {
			t.Fatalf("got %q, want %q", got, "64")
		}
	})
}

func TestDay16Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "straight_east_no_turns",
			input: "" +
				"#######\n" +
				"#S...E#\n" +
				"#######\n",
			want: "5",
		},
		{
			name: "two_optimal_paths_different_end_directions",
			input: "" +
				"#######\n" +
				"#.....#\n" +
				"#S###E#\n" +
				"#.....#\n" +
				"#######\n",
			want: "12",
		},
		{
			name: "suboptimal_detour_excluded",
			input: "" +
				"#######\n" +
				"#S...E#\n" +
				"#.#.#.#\n" +
				"#.....#\n" +
				"#######\n",
			want: "5",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n\r\n" + strings.ReplaceAll(day16Example1, "\n", "\r\n") + "\r\n",
			want:  "45",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay16Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name: "unreachable_end",
			input: "" +
				"#####\n" +
				"#S#E#\n" +
				"#####\n",
		},
		{
			name: "invalid_character",
			input: "" +
				"#####\n" +
				"#SXE#\n" +
				"#####\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay16Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

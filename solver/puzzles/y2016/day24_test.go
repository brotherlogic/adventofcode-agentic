package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay24Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 24, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 24, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part1SampleAndExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "###########\n" +
				"#0.1.....2#\n" +
				"#.#######.#\n" +
				"#4.......3#\n" +
				"###########\n",
			want: "14",
		},
		{
			name: "single_point_zero_only",
			input: "###\n" +
				"#0#\n" +
				"###\n",
			want: "0",
		},
		{
			name:  "linear_corridor_backtracking",
			input: "#1.0..2#\n",
			want:  "7",
		},
		{
			name: "sparse_digit_labels",
			input: "#######\n" +
				"#0.3.7#\n" +
				"#######\n",
			want: "4",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n#####\r\n#0.2#\r\n#.#.#\r\n#1..#\r\n#####\r\n\r\n",
			want:  "6",
		},
		{
			name: "branching_maze_revisiting_corridor",
			input: "##########\n" +
				"#1.0..2..#\n" +
				"###.####.#\n" +
				"###.####.#\n" +
				"###....3.#\n" +
				"##########\n",
			want: "13",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "   \n\t\n",
		},
		{
			name: "missing_zero",
			input: "#####\n" +
				"#1.2#\n" +
				"#####\n",
		},
		{
			name: "duplicate_digit",
			input: "#####\n" +
				"#0.0#\n" +
				"#####\n",
		},
		{
			name: "duplicate_nonzero_digit",
			input: "#######\n" +
				"#0.2.2#\n" +
				"#######\n",
		},
		{
			name: "invalid_character",
			input: "#####\n" +
				"#0X1#\n" +
				"#####\n",
		},
		{
			name: "ragged_grid",
			input: "#####\n" +
				"#0.1#\n" +
				"####\n",
		},
		{
			name: "unreachable_digit",
			input: "#######\n" +
				"#0.#.1#\n" +
				"#######\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay24Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part1(ctx, "#####\n#0.1#\n#####\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay24Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 24, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 24, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part2SampleAndExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "###########\n" +
				"#0.1.....2#\n" +
				"#.#######.#\n" +
				"#4.......3#\n" +
				"###########\n",
			want: "20",
		},
		{
			name: "single_point_zero_only",
			input: "###\n" +
				"#0#\n" +
				"###\n",
			want: "0",
		},
		{
			name: "two_points_round_trip",
			input: "#####\n" +
				"#0.1#\n" +
				"#####\n",
			want: "4",
		},
		{
			name:  "linear_corridor_backtracking",
			input: "#1.0..2#\n",
			want:  "10",
		},
		{
			name: "sparse_digit_labels",
			input: "#######\n" +
				"#0.3.7#\n" +
				"#######\n",
			want: "8",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n#####\r\n#0.2#\r\n#.#.#\r\n#1..#\r\n#####\r\n\r\n",
			want:  "8",
		},
		{
			name: "branching_maze_revisiting_corridor",
			input: "##########\n" +
				"#1.0..2..#\n" +
				"###.####.#\n" +
				"###.####.#\n" +
				"###....3.#\n" +
				"##########\n",
			want: "20",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay24Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay24Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "   \n\t\n",
		},
		{
			name: "missing_zero",
			input: "#####\n" +
				"#1.2#\n" +
				"#####\n",
		},
		{
			name: "duplicate_digit",
			input: "#####\n" +
				"#0.0#\n" +
				"#####\n",
		},
		{
			name: "duplicate_nonzero_digit",
			input: "#######\n" +
				"#0.2.2#\n" +
				"#######\n",
		},
		{
			name: "invalid_character",
			input: "#####\n" +
				"#0X1#\n" +
				"#####\n",
		},
		{
			name: "ragged_grid",
			input: "#####\n" +
				"#0.1#\n" +
				"####\n",
		},
		{
			name: "unreachable_digit",
			input: "#######\n" +
				"#0.#.1#\n" +
				"#######\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay24Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part2(ctx, "#####\n#0.1#\n#####\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

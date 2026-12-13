package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day08SpecExample = `30373
25512
65332
33549
35390`

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day08SpecExample,
			want:  "21",
		},
		{
			name:  "single_tree_1x1",
			input: "0",
			want:  "1",
		},
		{
			name:  "single_row_1x5",
			input: "00000",
			want:  "5",
		},
		{
			name:  "single_col_5x1",
			input: "0\n0\n0\n0\n0\n",
			want:  "5",
		},
		{
			name:  "all_equal_heights_3x3",
			input: "555\n555\n555\n",
			want:  "8",
		},
		{
			name:  "all_zeros_3x3",
			input: "000\n000\n000\n",
			want:  "8",
		},
		{
			name:  "center_taller_than_zero_border",
			input: "000\n010\n000\n",
			want:  "9",
		},
		{
			name:  "non_square_3x4",
			input: "1211\n1531\n1111\n",
			want:  "12",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "30373\r\n25512\r\n65332\r\n33549\r\n35390\r\n\r\n",
			want:  "21",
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

func TestDay08Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "ragged_rows", input: "123\n45\n"},
		{name: "non_digit_char", input: "123\n4a6\n789\n"},
		{name: "internal_space", input: "1 2\n3 4\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day08SpecExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08ScenicScore(t *testing.T) {
	grid, err := parseDay08Grid(context.Background(), day08SpecExample)
	if err != nil {
		t.Fatalf("unexpected error parsing spec example: %v", err)
	}
	rows := len(grid)
	cols := len(grid[0])

	tests := []struct {
		name string
		r, c int
		want int64
	}{
		{name: "row1_col2", r: 1, c: 2, want: 4},
		{name: "row3_col2", r: 3, c: 2, want: 8},
		{name: "top_left_edge", r: 0, c: 0, want: 0},
		{name: "top_edge", r: 0, c: 2, want: 0},
		{name: "bottom_right_edge", r: 4, c: 4, want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := scenicScore(grid, rows, cols, tc.r, tc.c)
			if got != tc.want {
				t.Fatalf("scenicScore(%d, %d) = %d, want %d", tc.r, tc.c, got, tc.want)
			}
		})
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day08SpecExample,
			want:  "8",
		},
		{
			name:  "single_tree_1x1",
			input: "0",
			want:  "0",
		},
		{
			name:  "single_row_1x5",
			input: "01234",
			want:  "0",
		},
		{
			name:  "single_col_5x1",
			input: "0\n1\n2\n3\n4\n",
			want:  "0",
		},
		{
			name:  "grid_2x2",
			input: "99\n99\n",
			want:  "0",
		},
		{
			name:  "grid_3x3_all_equal",
			input: "555\n555\n555\n",
			want:  "1",
		},
		{
			name:  "grid_3x3_center_zero",
			input: "999\n909\n999\n",
			want:  "1",
		},
		{
			name:  "all_equal_heights_5x5",
			input: "55555\n55555\n55555\n55555\n55555\n",
			want:  "1",
		},
		{
			name:  "tall_center_unblocked_5x5",
			input: "00000\n00000\n00900\n00000\n00000\n",
			want:  "16",
		},
		{
			name:  "non_square_3x5",
			input: "11111\n19211\n11111\n",
			want:  "3",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "30373\r\n25512\r\n65332\r\n33549\r\n35390\r\n\r\n",
			want:  "8",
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

func TestDay08Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "ragged_rows", input: "123\n45\n"},
		{name: "non_digit_char", input: "123\n4a6\n789\n"},
		{name: "internal_space", input: "1 2\n3 4\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day08SpecExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

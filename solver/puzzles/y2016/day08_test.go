package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08SmallScreenExample(t *testing.T) {
	steps := []struct {
		name      string
		input     string
		wantGrid  string
		wantCount int
	}{
		{
			name:      "rect_3x2",
			input:     "rect 3x2\n",
			wantGrid:  "###....\n###....\n.......",
			wantCount: 6,
		},
		{
			name:      "rotate_column_1_by_1",
			input:     "rect 3x2\nrotate column x=1 by 1\n",
			wantGrid:  "#.#....\n###....\n.#.....",
			wantCount: 6,
		},
		{
			name:      "rotate_row_0_by_4",
			input:     "rect 3x2\nrotate column x=1 by 1\nrotate row y=0 by 4\n",
			wantGrid:  "....#.#\n###....\n.#.....",
			wantCount: 6,
		},
		{
			name:      "rotate_column_1_by_1_wrap",
			input:     "rect 3x2\nrotate column x=1 by 1\nrotate row y=0 by 4\nrotate column x=1 by 1\n",
			wantGrid:  ".#..#.#\n#.#....\n.#.....",
			wantCount: 6,
		},
	}

	for _, tc := range steps {
		t.Run(tc.name, func(t *testing.T) {
			screen, err := simulateDay08Screen(context.Background(), tc.input, 7, 3)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotGrid := screen.render(); gotGrid != tc.wantGrid {
				t.Fatalf("grid mismatch:\ngot:\n%s\nwant:\n%s", gotGrid, tc.wantGrid)
			}
			if gotCount := screen.litCount(); gotCount != tc.wantCount {
				t.Fatalf("got litCount %d, want %d", gotCount, tc.wantCount)
			}
		})
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "basic_example_sequence",
			input: "rect 3x2\n" +
				"rotate column x=1 by 1\n" +
				"rotate row y=0 by 4\n" +
				"rotate column x=1 by 1\n",
			want: "6",
		},
		{
			name:  "overlapping_rect_idempotent",
			input: "rect 3x2\nrect 2x2\n",
			want:  "6",
		},
		{
			name:  "rect_rotate_row_and_overlapping_rect",
			input: "rect 3x2\nrotate row y=0 by 2\nrect 2x2\n",
			want:  "8",
		},
		{
			name:  "wrap_around_with_large_shifts",
			input: "rect 2x1\nrotate row y=0 by 49\nrect 1x1\nrotate column x=0 by 7\nrect 1x1\n",
			want:  "3",
		},
		{
			name:  "full_screen_rect",
			input: "rect 50x6\n",
			want:  "300",
		},
		{
			name:  "shift_by_zero_preserves_lit_count",
			input: "rect 4x2\nrotate row y=0 by 0\nrotate column x=0 by 0\n",
			want:  "8",
		},
		{
			name:  "mixed_whitespace_crlf_blank_lines",
			input: "  rect 3x2 \r\n\n\t rotate column x=1 by 1\r\n  rotate row y=0 by 4 \n\n  rotate column x=1 by 1\r\n",
			want:  "6",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "unknown_instruction", input: "flip 1x2"},
		{name: "rect_missing_height", input: "rect 3"},
		{name: "rect_empty_height", input: "rect 3x"},
		{name: "rect_non_numeric", input: "rect ax2"},
		{name: "rect_negative_width", input: "rect -1x2"},
		{name: "rect_exceeds_width", input: "rect 51x2"},
		{name: "rect_exceeds_height", input: "rect 2x7"},
		{name: "rect_extra_tokens", input: "rect 3x2 extra"},
		{name: "rotate_invalid_target", input: "rotate diagonal x=1 by 1"},
		{name: "rotate_row_with_x", input: "rotate row x=0 by 1"},
		{name: "rotate_col_with_y", input: "rotate column y=0 by 1"},
		{name: "rotate_missing_by", input: "rotate row y=0 to 1"},
		{name: "rotate_row_out_of_bounds", input: "rotate row y=6 by 1"},
		{name: "rotate_row_negative", input: "rotate row y=-1 by 1"},
		{name: "rotate_col_out_of_bounds", input: "rotate column x=50 by 1"},
		{name: "rotate_col_negative", input: "rotate column x=-1 by 1"},
		{name: "rotate_negative_shift", input: "rotate row y=0 by -1"},
		{name: "rotate_non_numeric_shift", input: "rotate row y=0 by abc"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "rect 3x2\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

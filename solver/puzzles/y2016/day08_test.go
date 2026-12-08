package y2016

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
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

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func buildDay08ProgramForLines(t *testing.T, lines []string) string {
	t.Helper()
	if len(lines) != day08ScreenHeight {
		t.Fatalf("expected %d lines, got %d", day08ScreenHeight, len(lines))
	}

	var b strings.Builder
	for y := len(lines) - 1; y >= 0; y-- {
		if len(lines[y]) != day08ScreenWidth {
			t.Fatalf("line %d expected width %d, got %d", y, day08ScreenWidth, len(lines[y]))
		}
		for x := len(lines[y]) - 1; x >= 0; x-- {
			if x < len(lines[y])-1 {
				b.WriteString("rotate row y=0 by 1\n")
			}
			if lines[y][x] == '#' {
				b.WriteString("rect 1x1\n")
			}
		}
		if y > 0 {
			for x := 0; x < len(lines[y]); x++ {
				fmt.Fprintf(&b, "rotate column x=%d by 1\n", x)
			}
		}
	}
	return b.String()
}

func TestDay08Part2FullAlphabet(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 2) to be registered")
	}

	tests := []struct {
		name  string
		lines []string
		want  string
	}{
		{
			name: "ABCEFGHIJK",
			lines: []string{
				".##..###...##..####.####..##..#..#..###...##.#..#.",
				"#..#.#..#.#..#.#....#....#..#.#..#...#.....#.#.#..",
				"#..#.###..#....###..###..#....####...#.....#.##...",
				"####.#..#.#....#....#....#.##.#..#...#.....#.#.#..",
				"#..#.#..#.#..#.#....#....#..#.#..#...#..#..#.#.#..",
				"#..#.###...##..####.#.....###.#..#..###..##..#..#.",
			},
			want: "ABCEFGHIJK",
		},
		{
			name: "LOPRSUYZ_with_trailing_blanks",
			lines: []string{
				"#.....##..###..###...###.#..#.#...#####...........",
				"#....#..#.#..#.#..#.#....#..#.#...#...#...........",
				"#....#..#.#..#.#..#.#....#..#..#.#...#............",
				"#....#..#.###..###...##..#..#...#...#.............",
				"#....#..#.#....#.#.....#.#..#...#..#..............",
				"####..##..#....#..#.###...##....#..####...........",
			},
			want: "LOPRSUYZ",
		},
		{
			name: "centered_and_left_aligned_I",
			lines: []string{
				".###.###..........................................",
				"..#...#...........................................",
				"..#...#...........................................",
				"..#...#...........................................",
				"..#...#...........................................",
				".###.###..........................................",
			},
			want: "II",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program := buildDay08ProgramForLines(t, tc.lines)
			got, err := fn(context.Background(), program)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay08Part2AdjacentYAndCenteredI(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 2) to be registered")
	}

	lines := []string{
		"####.####.####.#...##..#.####.###..####..###...##.",
		"#....#....#....#...##.#..#....#..#.#......#.....#.",
		"###..###..###...#.#.##...###..#..#.###....#.....#.",
		"#....#....#......#..#.#..#....###..#......#.....#.",
		"#....#....#......#..#.#..#....#.#..#......#..#..#.",
		"####.#....####...#..#..#.#....#..#.#.....###..##..",
	}
	program := buildDay08ProgramForLines(t, lines)
	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "EFEYKFRFIJ" {
		t.Fatalf("got %q, want %q", got, "EFEYKFRFIJ")
	}
}

func TestDay08Part2HandcraftedProgram(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 2) to be registered")
	}

	program := "rect 4x1\n" +
		"rotate column x=1 by 5\n" +
		"rotate column x=2 by 5\n" +
		"rotate column x=3 by 5\n" +
		"rect 1x6\n"

	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "L" {
		t.Fatalf("got %q, want %q", got, "L")
	}
}

func TestDay08Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "blank_screen", input: "rect 0x0\n"},
		{name: "unrecognized_glyph", input: "rect 3x2\n"},
		{name: "empty_input", input: ""},
		{name: "unknown_instruction", input: "flip 1x2"},
		{name: "rect_exceeds_width", input: "rect 51x2"},
		{name: "rotate_row_out_of_bounds", input: "rotate row y=6 by 1"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := fn(ctx, "rect 1x6\n"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay08DecodeInvalidDimensions(t *testing.T) {
	for _, dims := range []struct {
		w int
		h int
	}{
		{w: 7, h: 3},
		{w: 7, h: 6},
	} {
		screen, err := newDay08Screen(dims.w, dims.h)
		if err != nil {
			t.Fatalf("unexpected error creating screen %dx%d: %v", dims.w, dims.h, err)
		}
		if got, err := screen.decode(); err == nil {
			t.Fatalf("expected decode error for %dx%d screen, got %q", dims.w, dims.h, got)
		}
	}
}

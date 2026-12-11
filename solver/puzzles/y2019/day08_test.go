package y2019

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestParseDay08Layers(t *testing.T) {
	t.Run("spec_example_3x2", func(t *testing.T) {
		got, err := parseDay08Layers("123456789012", 3, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{"123456", "789012"}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("trims_whitespace_and_newlines", func(t *testing.T) {
		got, err := parseDay08Layers("  123456789012\r\n", 3, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{"123456", "789012"}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	errCases := []struct {
		name   string
		input  string
		width  int
		height int
	}{
		{name: "empty", input: "", width: 3, height: 2},
		{name: "whitespace_only", input: "  \n\t ", width: 3, height: 2},
		{name: "non_digit_letter", input: "12345a", width: 3, height: 2},
		{name: "internal_space", input: "123 45", width: 3, height: 2},
		{name: "not_divisible_by_layer_size", input: "12345", width: 3, height: 2},
		{name: "zero_width", input: "123456", width: 0, height: 2},
		{name: "negative_height", input: "123456", width: 3, height: -1},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseDay08Layers(tc.input, tc.width, tc.height); err == nil {
				t.Fatalf("expected error for input=%q width=%d height=%d, got nil", tc.input, tc.width, tc.height)
			}
		})
	}
}

func TestSolveDay08Part1WithDimensions(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		width  int
		height int
		want   string
	}{
		{
			name:   "spec_example_3x2",
			input:  "123456789012",
			width:  3,
			height: 2,
			want:   "1",
		},
		{
			name:   "later_layer_has_fewer_zeros",
			input:  "001201221122",
			width:  2,
			height: 2,
			want:   "4",
		},
		{
			name:   "fewest_zeros_layer_missing_ones_or_twos",
			input:  "01233122",
			width:  2,
			height: 2,
			want:   "2",
		},
		{
			name:   "fewest_zeros_layer_has_zero_product",
			input:  "00123331",
			width:  2,
			height: 2,
			want:   "0",
		},
		{
			name:   "single_layer",
			input:  "0122",
			width:  2,
			height: 2,
			want:   "2",
		},
		{
			name:   "tie_in_min_zeros_keeps_first_layer",
			input:  "01120222",
			width:  2,
			height: 2,
			want:   "2",
		},
		{
			name:   "ignores_digits_3_through_9",
			input:  "34567890123456789112",
			width:  5,
			height: 2,
			want:   "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay08Part1WithDimensions(context.Background(), tc.input, tc.width, tc.height)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part1DefaultDimensions(t *testing.T) {
	layer1 := strings.Repeat("0", 12) + strings.Repeat("1", 10) + strings.Repeat("2", 10) + strings.Repeat("3", 118)
	layer2 := strings.Repeat("0", 3) + strings.Repeat("1", 8) + strings.Repeat("2", 9) + strings.Repeat("4", 130)
	layer3 := strings.Repeat("0", 7) + strings.Repeat("1", 20) + strings.Repeat("2", 20) + strings.Repeat("5", 103)
	input := layer1 + layer2 + layer3 + "\n"

	got, err := solveDay08Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "72" {
		t.Fatalf("got %q, want %q", got, "72")
	}
}

func TestSolveDay08Part1Errors(t *testing.T) {
	bad150 := strings.Repeat("1", 149) + "x"
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t "},
		{name: "non_digit_in_150_bytes", input: bad150},
		{name: "short_not_multiple_of_150", input: "123456789012"},
		{name: "151_digits", input: strings.Repeat("1", 151)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay08Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for test %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay08Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := strings.Repeat("1", 150)
	_, err := solveDay08Part1(ctx, input)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestCompositeDay08Image(t *testing.T) {
	t.Run("spec_example_2x2", func(t *testing.T) {
		pixels, err := compositeDay08Image(context.Background(), "0222112222120000", 2, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got := renderDay08Digits(pixels, 2, 2)
		want := "01\n10"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("multi_layer_occlusion_and_whitespace", func(t *testing.T) {
		// Layer 1: 0 2 / 2 1
		// Layer 2: 1 2 / 0 0  (occluded at (0,0) and (1,1); (1,0) stays 2; (0,1) becomes 0)
		// Layer 3: 1 1 / 1 0  (occluded everywhere except (1,0) which becomes 1)
		input := "  0221" + "1200" + "1110\r\n"
		pixels, err := compositeDay08Image(context.Background(), input, 2, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got := renderDay08Digits(pixels, 2, 2)
		want := "01\n01"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("all_transparent_position_remains_2", func(t *testing.T) {
		input := "2012" + "2102"
		pixels, err := compositeDay08Image(context.Background(), input, 2, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got := renderDay08Digits(pixels, 2, 2)
		want := "20\n12"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

func buildMultiLayerDay08Image(t *testing.T, lines []string, keepTransparent bool) string {
	t.Helper()
	if len(lines) != 6 {
		t.Fatalf("expected 6 lines, got %d", len(lines))
	}
	width := len(lines[0])
	flat := make([]byte, width*6)
	for y, line := range lines {
		if len(line) != width {
			t.Fatalf("line %d has width %d, want %d", y, len(line), width)
		}
		for x := 0; x < width; x++ {
			switch line[x] {
			case '#':
				flat[y*width+x] = '1'
			case '.':
				flat[y*width+x] = '0'
			default:
				t.Fatalf("unexpected pixel %q at (%d,%d)", line[x], x, y)
			}
		}
	}

	n := len(flat)
	layer1 := make([]byte, n)
	layer2 := make([]byte, n)
	layer3 := make([]byte, n)

	for i, px := range flat {
		// Keep a few background positions transparent across all layers when requested.
		if keepTransparent && px == '0' && i%7 == 0 {
			layer1[i] = '2'
			layer2[i] = '2'
			layer3[i] = '2'
			continue
		}

		if i%3 == 0 {
			// Visible in layer 1; occluded decoys in layers 2 and 3.
			layer1[i] = px
			if px == '1' {
				layer2[i] = '0'
				layer3[i] = '0'
			} else {
				layer2[i] = '1'
				layer3[i] = '1'
			}
		} else {
			// Transparent in layer 1; resolved in layer 2; occluded decoy in layer 3.
			layer1[i] = '2'
			layer2[i] = px
			if px == '1' {
				layer3[i] = '0'
			} else {
				layer3[i] = '1'
			}
		}
	}

	return string(layer1) + string(layer2) + string(layer3)
}

func TestSolveDay08Part2FullAlphabet(t *testing.T) {
	tests := []struct {
		name            string
		lines           []string
		want            string
		keepTransparent bool
	}{
		{
			name: "ABCEF",
			lines: []string{
				".##..###...##..####.####.",
				"#..#.#..#.#..#.#....#....",
				"#..#.###..#....###..###..",
				"####.#..#.#....#....#....",
				"#..#.#..#.#..#.#....#....",
				"#..#.###...##..####.#....",
			},
			want: "ABCEF",
		},
		{
			name: "GHIJK_centered_I",
			lines: []string{
				".##..#..#..###...##.#..#.",
				"#..#.#..#...#.....#.#.#..",
				"#....####...#.....#.##...",
				"#.##.#..#...#.....#.#.#..",
				"#..#.#..#...#..#..#.#.#..",
				".###.#..#..###..##..#..#.",
			},
			want: "GHIJK",
		},
		{
			name: "LOPRS",
			lines: []string{
				"#.....##..###..###...###.",
				"#....#..#.#..#.#..#.#....",
				"#....#..#.#..#.#..#.#....",
				"#....#..#.###..###...##..",
				"#....#..#.#....#.#.....#.",
				"####..##..#....#..#.###..",
			},
			want: "LOPRS",
		},
		{
			name: "UYZEI_left_aligned_I_and_adjacent_Y_Z",
			lines: []string{
				"#..#.#...#####.####.###..",
				"#..#.#...#...#.#.....#...",
				"#..#..#.#...#..###...#...",
				"#..#...#...#...#.....#...",
				"#..#...#..#....#.....#...",
				".##....#..####.####.###..",
			},
			want: "UYZEI",
		},
		{
			name: "YE_adjacent_Y_full_left_column_and_transparent_bg",
			lines: []string{
				"#...#####................",
				"#...##...................",
				".#.#.###.................",
				"..#..#...................",
				"..#..#...................",
				"..#..####................",
			},
			want:            "YE",
			keepTransparent: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := buildMultiLayerDay08Image(t, tc.lines, tc.keepTransparent)
			got, err := solveDay08Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay08Part2Errors(t *testing.T) {
	t.Run("default_dimension_errors", func(t *testing.T) {
		badDigit := strings.Repeat("1", 149) + "3"
		// Occluded invalid digit in layer 2 behind an opaque pixel in layer 1.
		occludedBadDigit := strings.Repeat("1", 150) + strings.Repeat("0", 149) + "9"
		unrecognizedGlyph := strings.Repeat("1", 150)

		tests := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "  \n\t "},
			{name: "not_multiple_of_150", input: "012012"},
			{name: "invalid_digit_3", input: badDigit},
			{name: "occluded_invalid_digit_9", input: occludedBadDigit},
			{name: "unrecognized_glyph", input: unrecognizedGlyph},
			{name: "all_black_no_glyphs", input: strings.Repeat("0", 150)},
			{name: "all_transparent_no_glyphs", input: strings.Repeat("2", 150)},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay08Part2(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for %s, got nil", tc.name)
				}
			})
		}
	})

	t.Run("invalid_dimensions", func(t *testing.T) {
		dimTests := []struct {
			name   string
			width  int
			height int
			input  string
		}{
			{name: "height_not_6", width: 5, height: 5, input: strings.Repeat("1", 25)},
			{name: "width_not_divisible_by_5", width: 6, height: 6, input: strings.Repeat("1", 36)},
			{name: "zero_width", width: 0, height: 6, input: "1"},
		}

		for _, tc := range dimTests {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay08Part2WithDimensions(context.Background(), tc.input, tc.width, tc.height); err == nil {
					t.Fatalf("expected error for %dx%d, got nil", tc.width, tc.height)
				}
			})
		}
	})
}

func TestSolveDay08Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	input := strings.Repeat("1", 150)
	_, err := solveDay08Part2(ctx, input)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

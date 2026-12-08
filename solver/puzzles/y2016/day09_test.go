package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain_text",
			input: "ADVENT",
			want:  "6",
		},
		{
			name:  "single_char_repeat",
			input: "A(1x5)BC",
			want:  "7",
		},
		{
			name:  "three_char_repeat",
			input: "(3x3)XYZ",
			want:  "9",
		},
		{
			name:  "two_markers",
			input: "A(2x2)BCD(2x2)EFG",
			want:  "11",
		},
		{
			name:  "nested_marker_ignored",
			input: "(6x1)(1x3)A",
			want:  "6",
		},
		{
			name:  "nested_marker_repeated_as_literal",
			input: "X(8x2)(3x3)ABCY",
			want:  "18",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay09Part1WhitespaceAndEdges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "whitespace_ignored",
			input: "  A(1x5)B \n\t C \r\n",
			want:  "7",
		},
		{
			name:  "whitespace_inside_stream",
			input: "X(8x2) (3x3)ABC Y\n",
			want:  "18",
		},
		{
			name:  "zero_repeat_drops_section",
			input: "A(2x0)BCD",
			want:  "2",
		},
		{
			name:  "zero_length_marker",
			input: "A(0x5)BC",
			want:  "3",
		},
		{
			name:  "consecutive_markers",
			input: "(2x3)AB(3x2)CDE",
			want:  "12",
		},
		{
			name:  "literal_closing_paren_outside_marker",
			input: "AB)CD(1x2)E",
			want:  "7",
		},
		{
			name:  "large_repeat_int64",
			input: "(2x5000000000)AB",
			want:  "10000000000",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay09Part1Errors(t *testing.T) {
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
			input: " \n\t\r ",
		},
		{
			name:  "unclosed_marker",
			input: "A(3x2",
		},
		{
			name:  "missing_separator",
			input: "(12)AB",
		},
		{
			name:  "extra_separator",
			input: "(1x2x3)AB",
		},
		{
			name:  "negative_length",
			input: "(-1x2)A",
		},
		{
			name:  "negative_repeat",
			input: "(1x-2)A",
		},
		{
			name:  "non_numeric_marker",
			input: "(ax2)A",
		},
		{
			name:  "plus_sign_in_marker",
			input: "(+1x2)A",
		},
		{
			name:  "length_exceeds_remaining_input",
			input: "(5x2)ABC",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.input)
			}
		})
	}
}

func TestDay09Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay09Part1(ctx, "ADVENT")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_marker_no_nested",
			input: "(3x3)XYZ",
			want:  "9",
		},
		{
			name:  "nested_double_marker",
			input: "X(8x2)(3x3)ABCY",
			want:  "20",
		},
		{
			name:  "deep_nested_a",
			input: "(27x12)(20x12)(13x14)(7x10)(1x12)A",
			want:  "241920",
		},
		{
			name:  "complex_multi_nested",
			input: "(25x3)(3x3)ABC(2x3)XY(5x2)PQRSTX(18x9)(3x2)TWO(5x7)SEVEN",
			want:  "445",
		},
		{
			name:  "plain_text",
			input: "ADVENT",
			want:  "6",
		},
		{
			name:  "single_repeat_nested",
			input: "(6x1)(1x3)A",
			want:  "3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay09Part2WhitespaceAndEdges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "whitespace_ignored",
			input: "  X(8x2) (3x3)ABC Y \n\t\r",
			want:  "20",
		},
		{
			name:  "zero_repeat_drops_section",
			input: "A(6x0)(1x3)BC",
			want:  "2",
		},
		{
			name:  "zero_length_marker",
			input: "A(0x5)BC",
			want:  "3",
		},
		{
			name:  "nested_zero_length_marker",
			input: "(5x5)(0x3)Z",
			want:  "1",
		},
		{
			name:  "large_repeat_int64",
			input: "(2x5000000000)AB",
			want:  "10000000000",
		},
		{
			name:  "literal_closing_paren_outside_marker",
			input: "AB)CD(1x2)E",
			want:  "7",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay09Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay09Part2Errors(t *testing.T) {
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
			input: " \n\t\r ",
		},
		{
			name:  "unclosed_marker",
			input: "A(3x2",
		},
		{
			name:  "malformed_inner_marker",
			input: "(5x2)(12)A",
		},
		{
			name:  "inner_marker_exceeds_enclosing_section",
			input: "(6x2)(5x2)ABC",
		},
		{
			name:  "length_exceeds_remaining_input",
			input: "(5x2)ABC",
		},
		{
			name:  "int64_multiplication_overflow",
			input: "(36x1000000)(24x1000000)(12x1000000)(1x1000000)A",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay09Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.input)
			}
		})
	}
}

func TestDay09Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay09Part2(ctx, "ADVENT")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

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

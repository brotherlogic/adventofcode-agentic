package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15SampleInput = `Butterscotch: capacity -1, durability -2, flavor 6, texture 3, calories 8
Cinnamon: capacity 2, durability 3, flavor -2, texture -1, calories 3`

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_two_ingredient_sample",
			input: day15SampleInput,
			want:  "62842880",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day15SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "62842880",
		},
		{
			name:  "single_ingredient_positive",
			input: "Sugar: capacity 1, durability 2, flavor 3, texture 4, calories 5",
			want:  "2400000000",
		},
		{
			name:  "single_ingredient_negative_clamped_to_zero",
			input: "Salt: capacity 1, durability 2, flavor -1, texture 4, calories 5",
			want:  "0",
		},
		{
			name: "all_combinations_non_positive",
			input: strings.Join([]string{
				"Alpha: capacity -1, durability 2, flavor 3, texture 4, calories 5",
				"Beta: capacity -2, durability 3, flavor 1, texture 2, calories 4",
			}, "\n"),
			want: "0",
		},
		{
			name: "four_ingredient_symmetric",
			input: strings.Join([]string{
				"A: capacity 2, durability -1, flavor 0, texture 0, calories 1",
				"B: capacity 0, durability 2, flavor -1, texture 0, calories 1",
				"C: capacity 0, durability 0, flavor 2, texture -1, calories 1",
				"D: capacity -1, durability 0, flavor 0, texture 2, calories 1",
			}, "\n"),
			want: "390625",
		},
		{
			name: "reordered_properties",
			input: strings.Join([]string{
				"Butterscotch: calories 8, texture 3, flavor 6, durability -2, capacity -1",
				"Cinnamon: flavor -2, capacity 2, calories 3, texture -1, durability 3",
			}, "\n"),
			want: "62842880",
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

func TestDay15Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_colon", input: "Butterscotch capacity -1, durability -2, flavor 6, texture 3, calories 8"},
		{name: "empty_name", input: " : capacity -1, durability -2, flavor 6, texture 3, calories 8"},
		{name: "missing_property", input: "Butterscotch: capacity -1, durability -2, flavor 6, texture 3"},
		{name: "duplicate_property", input: "Butterscotch: capacity -1, capacity -2, flavor 6, texture 3, calories 8"},
		{name: "unknown_property", input: "Butterscotch: capacity -1, durability -2, flavor 6, texture 3, sweetness 8"},
		{name: "malformed_property_missing_value", input: "Butterscotch: capacity, durability -2, flavor 6, texture 3, calories 8"},
		{name: "malformed_property_extra_token", input: "Butterscotch: capacity -1 extra, durability -2, flavor 6, texture 3, calories 8"},
		{name: "non_integer_property_value", input: "Butterscotch: capacity abc, durability -2, flavor 6, texture 3, calories 8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay15Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_two_ingredient_sample",
			input: day15SampleInput,
			want:  "57600000",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.ReplaceAll(day15SampleInput, "\n", "\r\n\r\n") + "\r\n",
			want:  "57600000",
		},
		{
			name:  "single_ingredient_exact_500_calories",
			input: "Sugar: capacity 1, durability 2, flavor 3, texture 4, calories 5",
			want:  "2400000000",
		},
		{
			name:  "single_ingredient_wrong_calories",
			input: "Sugar: capacity 1, durability 2, flavor 3, texture 4, calories 6",
			want:  "0",
		},
		{
			name:  "single_ingredient_negative_clamped_to_zero",
			input: "Salt: capacity 1, durability 2, flavor -1, texture 4, calories 5",
			want:  "0",
		},
		{
			name: "no_combination_reaches_500_calories",
			input: strings.Join([]string{
				"Alpha: capacity 1, durability 2, flavor 3, texture 4, calories 1",
				"Beta: capacity 2, durability 3, flavor 1, texture 2, calories 2",
			}, "\n"),
			want: "0",
		},
		{
			name: "calorie_constraint_selects_lower_score_recipe",
			input: strings.Join([]string{
				"A: capacity 2, durability 0, flavor 0, texture 0, calories 7",
				"B: capacity 0, durability 2, flavor 0, texture 0, calories 7",
				"C: capacity 0, durability 0, flavor 2, texture 2, calories 2",
			}, "\n"),
			want: "23040000",
		},
		{
			name: "reordered_properties",
			input: strings.Join([]string{
				"Butterscotch: calories 8, texture 3, flavor 6, durability -2, capacity -1",
				"Cinnamon: flavor -2, capacity 2, calories 3, texture -1, durability 3",
			}, "\n"),
			want: "57600000",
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

func TestDay15Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_colon", input: "Butterscotch capacity -1, durability -2, flavor 6, texture 3, calories 8"},
		{name: "empty_name", input: " : capacity -1, durability -2, flavor 6, texture 3, calories 8"},
		{name: "missing_property", input: "Butterscotch: capacity -1, durability -2, flavor 6, texture 3"},
		{name: "duplicate_property", input: "Butterscotch: capacity -1, capacity -2, flavor 6, texture 3, calories 8"},
		{name: "unknown_property", input: "Butterscotch: capacity -1, durability -2, flavor 6, texture 3, sweetness 8"},
		{name: "malformed_property_missing_value", input: "Butterscotch: capacity, durability -2, flavor 6, texture 3, calories 8"},
		{name: "malformed_property_extra_token", input: "Butterscotch: capacity -1 extra, durability -2, flavor 6, texture 3, calories 8"},
		{name: "non_integer_property_value", input: "Butterscotch: capacity abc, durability -2, flavor 6, texture 3, calories 8"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay15Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day15SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

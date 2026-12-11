package y2019

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestIsValidDay04Part1Password(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{name: "all_same_digits", n: 111111, want: true},
		{name: "adjacent_pair_and_increasing", n: 122345, want: true},
		{name: "leading_repeats_and_increasing", n: 111123, want: true},
		{name: "multiple_pairs", n: 112233, want: true},
		{name: "triple_counts_in_part1", n: 123444, want: true},
		{name: "quad_and_pair", n: 111122, want: true},
		{name: "decreasing_pair", n: 223450, want: false},
		{name: "no_adjacent_equal_digits", n: 123789, want: false},
		{name: "strictly_increasing_no_double", n: 135679, want: false},
		{name: "too_few_digits", n: 99999, want: false},
		{name: "too_many_digits", n: 1000000, want: false},
		{name: "decreases_to_zero", n: 100000, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isValidDay04Part1Password(tc.n); got != tc.want {
				t.Fatalf("isValidDay04Part1Password(%d) = %v, want %v", tc.n, got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part1ValidRanges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_valid", input: "111111-111111\n", want: "1"},
		{name: "single_invalid_decreasing", input: "223450-223450", want: "0"},
		{name: "single_invalid_no_double", input: "123789-123789", want: "0"},
		{name: "range_111110_to_111122", input: "111110-111122\n", want: "10"},
		{name: "range_123455_to_123460", input: "123455-123460", want: "1"},
		{name: "whitespace_around_bounds", input: "  111111 - 111113 \n", want: "3"},
		{name: "clamp_below_6_digits", input: "0-111112", want: "2"},
		{name: "clamp_above_6_digits", input: "999998-1000005", want: "1"},
		{name: "completely_below_6_digits", input: "10-99", want: "0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace", input: "  \n\t "},
		{name: "missing_dash", input: "111111"},
		{name: "extra_dash", input: "111111-222222-333333"},
		{name: "non_numeric_lo", input: "abc-222222"},
		{name: "non_numeric_hi", input: "111111-xyz"},
		{name: "inverted_range", input: "222222-111111"},
		{name: "negative_bound", input: "-100-200"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay04Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay04Part1(ctx, "111111-999999")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2019, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestIsValidDay04Part2Password(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want bool
	}{
		{name: "all_pairs", n: 112233, want: true},
		{name: "triple_only", n: 123444, want: false},
		{name: "quad_and_pair", n: 111122, want: true},
		{name: "pair_and_quad", n: 112222, want: true},
		{name: "triple_and_pair_and_single", n: 111223, want: true},
		{name: "single_exact_pair", n: 122345, want: true},
		{name: "all_same_digits", n: 111111, want: false},
		{name: "two_triples", n: 111222, want: false},
		{name: "quad_without_pair", n: 111123, want: false},
		{name: "decreasing_pair", n: 223450, want: false},
		{name: "no_adjacent_equal_digits", n: 123789, want: false},
		{name: "too_few_digits", n: 99999, want: false},
		{name: "too_many_digits", n: 1000000, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isValidDay04Part2Password(tc.n); got != tc.want {
				t.Fatalf("isValidDay04Part2Password(%d) = %v, want %v", tc.n, got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part2ValidRanges(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_valid_all_pairs", input: "112233-112233\n", want: "1"},
		{name: "single_invalid_triple", input: "123444-123444", want: "0"},
		{name: "single_valid_quad_and_pair", input: "111122-111122", want: "1"},
		{name: "range_111110_to_111122", input: "111110-111122\n", want: "1"},
		{name: "range_112230_to_112235", input: "112230-112235", want: "3"},
		{name: "range_123440_to_123455", input: "123440-123455", want: "6"},
		{name: "whitespace_around_bounds", input: "  112233 - 112234 \n", want: "2"},
		{name: "clamp_below_6_digits", input: "0-111122", want: "1"},
		{name: "clamp_above_6_digits", input: "999998-1000005", want: "0"},
		{name: "completely_below_6_digits", input: "10-99", want: "0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay04Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay04Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace", input: "  \n\t "},
		{name: "missing_dash", input: "111111"},
		{name: "extra_dash", input: "111111-222222-333333"},
		{name: "non_numeric_lo", input: "abc-222222"},
		{name: "non_numeric_hi", input: "111111-xyz"},
		{name: "inverted_range", input: "222222-111111"},
		{name: "negative_bound", input: "-100-200"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay04Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay04Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay04Part2(ctx, "111111-999999")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

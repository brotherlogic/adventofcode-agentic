package y2015

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 1) to be registered")
	}

	sample := strings.Join([]string{
		"London to Dublin = 464",
		"London to Belfast = 518",
		"Dublin to Belfast = 141",
	}, "\n")

	fourCityComplete := strings.Join([]string{
		"Alpha to Beta = 2",
		"Alpha to Gamma = 10",
		"Alpha to Delta = 15",
		"Beta to Gamma = 5",
		"Beta to Delta = 20",
		"Gamma to Delta = 3",
	}, "\n")

	fourCitySparse := strings.Join([]string{
		"North to East = 7",
		"East to South = 11",
		"South to West = 13",
	}, "\n")

	zeroEdge := strings.Join([]string{
		"A to B = 0",
		"B to C = 5",
		"A to C = 10",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "three_city_sample", input: sample, want: "605"},
		{name: "two_city_minimal", input: "Alpha to Beta = 42", want: "42"},
		{name: "four_city_complete_asymmetric", input: fourCityComplete, want: "10"},
		{name: "four_city_sparse_line", input: fourCitySparse, want: "31"},
		{name: "zero_distance_edge", input: zeroEdge, want: "5"},
		{
			name:  "crlf_and_blank_lines",
			input: "  London to Dublin = 464  \r\n\r\n  London to Belfast = 518\r\nDublin to Belfast = 141  \r\n",
			want:  "605",
		},
		{
			name:  "duplicate_identical_edge",
			input: "Alpha to Beta = 10\nBeta to Alpha = 10\n",
			want:  "10",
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

func TestDay09Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_equals", input: "London to Dublin 464"},
		{name: "missing_to", input: "London - Dublin = 464"},
		{name: "empty_first_location", input: " to Beta = 10"},
		{name: "empty_second_location", input: "Alpha to  = 10"},
		{name: "non_integer_distance", input: "Alpha to Beta = abc"},
		{name: "negative_distance", input: "Alpha to Beta = -5"},
		{name: "self_loop", input: "Alpha to Alpha = 10"},
		{
			name:  "conflicting_duplicate_edge",
			input: "Alpha to Beta = 10\nBeta to Alpha = 20",
		},
		{
			name:  "disconnected_graph",
			input: "Alpha to Beta = 10\nGamma to Delta = 20",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay09Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Alpha to Beta = 10\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 2) to be registered")
	}

	sample := strings.Join([]string{
		"London to Dublin = 464",
		"London to Belfast = 518",
		"Dublin to Belfast = 141",
	}, "\n")

	fourCityComplete := strings.Join([]string{
		"Alpha to Beta = 2",
		"Alpha to Gamma = 10",
		"Alpha to Delta = 15",
		"Beta to Gamma = 5",
		"Beta to Delta = 20",
		"Gamma to Delta = 3",
	}, "\n")

	fourCitySparse := strings.Join([]string{
		"North to East = 7",
		"East to South = 11",
		"South to West = 13",
	}, "\n")

	zeroEdge := strings.Join([]string{
		"A to B = 0",
		"B to C = 5",
		"A to C = 10",
	}, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "three_city_sample", input: sample, want: "982"},
		{name: "two_city_minimal", input: "Alpha to Beta = 42", want: "42"},
		{name: "four_city_complete_asymmetric", input: fourCityComplete, want: "45"},
		{name: "four_city_sparse_line", input: fourCitySparse, want: "31"},
		{name: "zero_distance_edge", input: zeroEdge, want: "15"},
		{name: "all_zero_edges", input: "A to B = 0\nB to C = 0\n", want: "0"},
		{
			name:  "crlf_and_blank_lines",
			input: "  London to Dublin = 464  \r\n\r\n  London to Belfast = 518\r\nDublin to Belfast = 141  \r\n",
			want:  "982",
		},
		{
			name:  "duplicate_identical_edge",
			input: "Alpha to Beta = 10\nBeta to Alpha = 10\n",
			want:  "10",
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

func TestDay09Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_equals", input: "London to Dublin 464"},
		{name: "missing_to", input: "London - Dublin = 464"},
		{name: "empty_first_location", input: " to Beta = 10"},
		{name: "empty_second_location", input: "Alpha to  = 10"},
		{name: "non_integer_distance", input: "Alpha to Beta = abc"},
		{name: "negative_distance", input: "Alpha to Beta = -5"},
		{name: "self_loop", input: "Alpha to Alpha = 10"},
		{
			name:  "conflicting_duplicate_edge",
			input: "Alpha to Beta = 10\nBeta to Alpha = 20",
		},
		{
			name:  "disconnected_graph",
			input: "Alpha to Beta = 10\nGamma to Delta = 20",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay09Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 9, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Alpha to Beta = 10\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

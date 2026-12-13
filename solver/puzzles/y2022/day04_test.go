package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay04Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 4, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 1) to be registered")
	}

	sample := "2-4,6-8\n" +
		"2-3,4-5\n" +
		"5-7,7-9\n" +
		"2-8,3-7\n" +
		"6-6,4-6\n" +
		"2-6,4-8\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "2",
		},
		{
			name:  "disjoint",
			input: "2-4,6-8\n",
			want:  "0",
		},
		{
			name:  "touching_endpoint",
			input: "5-7,7-9\n",
			want:  "0",
		},
		{
			name:  "partial_overlap",
			input: "2-6,4-8\n",
			want:  "0",
		},
		{
			name:  "first_contains_second",
			input: "2-8,3-7\n",
			want:  "1",
		},
		{
			name:  "second_contains_first",
			input: "6-6,4-6\n",
			want:  "1",
		},
		{
			name:  "shared_lower_bound",
			input: "4-6,4-8\n4-8,4-6\n",
			want:  "2",
		},
		{
			name:  "shared_upper_bound",
			input: "4-8,6-8\n6-8,4-8\n",
			want:  "2",
		},
		{
			name:  "identical_ranges",
			input: "5-5,5-5\n2-6,2-6\n",
			want:  "2",
		},
		{
			name:  "multi_digit_and_large_int64",
			input: "10-99,12-50\n10000000000-20000000000,15000000000-15000000000\n",
			want:  "2",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  2-4,6-8 \r\n\r\n" +
				"2-3,4-5\r\n" +
				"\t5-7,7-9\t\r\n\r\n" +
				"2-8,3-7\r\n" +
				"6-6,4-6\r\n\r\n" +
				"2-6,4-8\r\n\r\n",
			want: "2",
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

func TestDay04Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_comma", input: "2-4\n"},
		{name: "extra_comma", input: "2-4,6-8,9-10\n"},
		{name: "missing_dash", input: "2,6-8\n"},
		{name: "extra_dash", input: "2-4-5,6-8\n"},
		{name: "non_numeric", input: "a-4,6-8\n"},
		{name: "missing_start_bound", input: "-4,6-8\n"},
		{name: "missing_end_bound", input: "2-,6-8\n"},
		{name: "inverted_first_range", input: "8-2,3-7\n"},
		{name: "inverted_second_range", input: "2-4,8-6\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2-4,6-8\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay04Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 4, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay04Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 2) to be registered")
	}

	sample := "2-4,6-8\n" +
		"2-3,4-5\n" +
		"5-7,7-9\n" +
		"2-8,3-7\n" +
		"6-6,4-6\n" +
		"2-6,4-8\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "4",
		},
		{
			name:  "disjoint",
			input: "2-4,6-8\n2-3,4-5\n",
			want:  "0",
		},
		{
			name:  "touching_endpoint_left_then_right",
			input: "5-7,7-9\n",
			want:  "1",
		},
		{
			name:  "touching_endpoint_right_then_left",
			input: "7-9,5-7\n",
			want:  "1",
		},
		{
			name:  "partial_overlap_both_orders",
			input: "2-6,4-8\n4-8,2-6\n",
			want:  "2",
		},
		{
			name:  "first_contains_second",
			input: "2-8,3-7\n",
			want:  "1",
		},
		{
			name:  "second_contains_first",
			input: "6-6,4-6\n",
			want:  "1",
		},
		{
			name:  "identical_single_and_multi",
			input: "5-5,5-5\n2-6,2-6\n",
			want:  "2",
		},
		{
			name:  "adjacent_non_overlapping",
			input: "1-4,5-8\n5-8,1-4\n",
			want:  "0",
		},
		{
			name:  "multi_digit_and_large_int64",
			input: "10-99,99-150\n10000000000-20000000000,15000000000-25000000000\n",
			want:  "2",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n  2-4,6-8 \r\n\r\n" +
				"2-3,4-5\r\n" +
				"\t5-7,7-9\t\r\n\r\n" +
				"2-8,3-7\r\n" +
				"6-6,4-6\r\n\r\n" +
				"2-6,4-8\r\n\r\n",
			want: "4",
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

func TestDay04Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_comma", input: "2-4\n"},
		{name: "extra_comma", input: "2-4,6-8,9-10\n"},
		{name: "missing_dash", input: "2,6-8\n"},
		{name: "extra_dash", input: "2-4-5,6-8\n"},
		{name: "non_numeric", input: "a-4,6-8\n"},
		{name: "missing_start_bound", input: "-4,6-8\n"},
		{name: "missing_end_bound", input: "2-,6-8\n"},
		{name: "inverted_first_range", input: "8-2,3-7\n"},
		{name: "inverted_second_range", input: "2-4,8-6\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay04Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 4, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2-4,6-8\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

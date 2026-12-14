package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "3   4\n4   3\n2   5\n1   3\n3   9\n3   3\n",
			want:  "11",
		},
		{
			name:  "single_pair_left_lt_right",
			input: "3   7\n",
			want:  "4",
		},
		{
			name:  "single_pair_left_gt_right",
			input: "9   3\n",
			want:  "6",
		},
		{
			name:  "identical_lists",
			input: "5 1\n1 5\n3 3\n",
			want:  "0",
		},
		{
			name:  "duplicates_and_sorting",
			input: "3 3\n3 3\n1 9\n",
			want:  "8",
		},
		{
			name:  "crlf_tabs_blank_lines_no_trailing_newline",
			input: "\r\n  3\t4 \r\n\r\n4   3\r\n2   5\n1   3\n3   9\n3   3",
			want:  "11",
		},
		{
			name:  "large_values",
			input: "100000000000 300000000000\n200000000000 100000000000\n",
			want:  "100000000000",
		},
		{
			name:  "negative_and_zero_values",
			input: "-5 5\n0 -5\n",
			want:  "5",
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "single_column", input: "3\n"},
		{name: "three_columns", input: "3 4 5\n"},
		{name: "non_integer_left", input: "abc 4\n"},
		{name: "non_integer_right", input: "3 xyz\n"},
		{name: "mixed_valid_and_invalid", input: "3 4\n5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3   4\n4   3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "3   4\n4   3\n2   5\n1   3\n3   9\n3   3\n",
			want:  "31",
		},
		{
			name:  "no_matches",
			input: "1 4\n2 5\n3 6\n",
			want:  "0",
		},
		{
			name:  "single_match",
			input: "7   7\n",
			want:  "7",
		},
		{
			name:  "repeated_left_and_right",
			input: "3 3\n3 3\n4 3\n",
			want:  "18",
		},
		{
			name:  "crlf_tabs_blank_lines_no_trailing_newline",
			input: "\r\n  3\t4 \r\n\r\n4   3\r\n2   5\n1   3\n3   9\n3   3",
			want:  "31",
		},
		{
			name:  "large_values",
			input: "100000000000 100000000000\n100000000000 100000000000\n",
			want:  "400000000000",
		},
		{
			name:  "zero_and_negative_values",
			input: "0 0\n-5 -5\n-5 0\n",
			want:  "-10",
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

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "single_column", input: "3\n"},
		{name: "three_columns", input: "3 4 5\n"},
		{name: "non_integer_left", input: "abc 4\n"},
		{name: "non_integer_right", input: "3 xyz\n"},
		{name: "mixed_valid_and_invalid", input: "3 4\n5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3   4\n4   3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 1) to be registered")
	}

	const sample = "b inc 5 if a > 1\n" +
		"a inc 1 if b < 5\n" +
		"c dec -10 if a >= 1\n" +
		"c inc -20 if c == 10\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "1",
		},
		{
			name:  "sample_crlf_tabs_and_blank_lines",
			input: "\r\n  b\tinc\t5\tif\ta\t>\t1 \r\n\r\na inc 1 if b < 5\r\n\nc dec -10 if a >= 1\nc inc -20 if c == 10\r\n\r\n",
			want:  "1",
		},
		{
			name: "all_operators_true_and_false",
			input: "a inc 10 if a == 0\n" +
				"b inc 5 if a != 10\n" +
				"b inc 4 if a != 5\n" +
				"c inc 3 if b >= 4\n" +
				"c inc 99 if b >= 5\n" +
				"d inc 7 if c <= 3\n" +
				"d inc 99 if c <= 2\n" +
				"e inc 2 if d > 6\n" +
				"e inc 99 if d > 7\n" +
				"f inc 8 if e < 3\n" +
				"f inc 99 if e < 2\n",
			want: "10",
		},
		{
			name: "negative_deltas_and_thresholds",
			input: "a inc -5 if b >= -1\n" +
				"b dec -3 if a < -2\n" +
				"b inc -1 if b <= 3\n",
			want: "2",
		},
		{
			name:  "single_register_ending_negative",
			input: "a dec 5 if a == 0\n",
			want:  "-5",
		},
		{
			name:  "negative_modified_with_other_register_at_zero",
			input: "a dec 5 if b == 0\n",
			want:  "0",
		},
		{
			name:  "no_conditions_match",
			input: "a inc 10 if b > 0\nc dec 4 if a < 0\n",
			want:  "0",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "too_few_tokens", input: "a inc 1 if b >"},
		{name: "too_many_tokens", input: "a inc 1 if b > 0 extra"},
		{name: "wrong_if_keyword", input: "a inc 1 when b > 0"},
		{name: "invalid_op", input: "a mul 2 if b > 0"},
		{name: "non_integer_delta", input: "a inc two if b > 0"},
		{name: "invalid_comparator", input: "a inc 1 if b = 0"},
		{name: "non_integer_threshold", input: "a inc 1 if b > zero"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "a inc 1 if b == 0\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 2) to be registered")
	}

	const sample = "b inc 5 if a > 1\n" +
		"a inc 1 if b < 5\n" +
		"c dec -10 if a >= 1\n" +
		"c inc -20 if c == 10\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "10",
		},
		{
			name:  "sample_crlf_tabs_and_blank_lines",
			input: "\r\n  b\tinc\t5\tif\ta\t>\t1 \r\n\r\na inc 1 if b < 5\r\n\nc dec -10 if a >= 1\nc inc -20 if c == 10\r\n\r\n",
			want:  "10",
		},
		{
			name: "peak_exceeds_final_after_decrement",
			input: "a inc 100 if a == 0\n" +
				"a dec 98 if a == 100\n",
			want: "100",
		},
		{
			name: "all_operators_true_and_false",
			input: "a inc 10 if a == 0\n" +
				"b inc 5 if a != 10\n" +
				"b inc 4 if a != 5\n" +
				"c inc 3 if b >= 4\n" +
				"c inc 99 if b >= 5\n" +
				"d inc 7 if c <= 3\n" +
				"d inc 99 if c <= 2\n" +
				"e inc 2 if d > 6\n" +
				"e inc 99 if d > 7\n" +
				"f inc 8 if e < 3\n" +
				"f inc 99 if e < 2\n",
			want: "10",
		},
		{
			name: "negative_deltas_and_thresholds",
			input: "a inc -5 if b >= -1\n" +
				"b dec -3 if a < -2\n" +
				"b inc -1 if b <= 3\n",
			want: "3",
		},
		{
			name:  "single_register_only_decrements",
			input: "a dec 5 if a == 0\n",
			want:  "0",
		},
		{
			name:  "no_conditions_match",
			input: "a inc 10 if b > 0\nc dec 4 if a < 0\n",
			want:  "0",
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

func TestDay08Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "too_few_tokens", input: "a inc 1 if b >"},
		{name: "too_many_tokens", input: "a inc 1 if b > 0 extra"},
		{name: "wrong_if_keyword", input: "a inc 1 when b > 0"},
		{name: "invalid_op", input: "a mul 2 if b > 0"},
		{name: "non_integer_delta", input: "a inc two if b > 0"},
		{name: "invalid_comparator", input: "a inc 1 if b = 0"},
		{name: "non_integer_threshold", input: "a inc 1 if b > zero"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "a inc 1 if b == 0\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

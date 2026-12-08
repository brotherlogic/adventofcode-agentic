package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "5 1 9 5\n7 5 3\n2 4 6 8\n",
			want:  "18",
		},
		{
			name:  "tab_separated_sample",
			input: "5\t1\t9\t5\n7\t5\t3\n2\t4\t6\t8",
			want:  "18",
		},
		{
			name:  "mixed_whitespace_crlf_and_blank_lines",
			input: "\r\n  5\t1  9 5 \r\n\r\n7\t5\t3\r\n2 4 6 8\r\n\r\n",
			want:  "18",
		},
		{
			name:  "single_row_single_value",
			input: "42\n",
			want:  "0",
		},
		{
			name:  "all_equal_values",
			input: "7 7 7\n",
			want:  "0",
		},
		{
			name:  "multi_digit_values",
			input: "100\t25\t350\t40\n10\t20\n",
			want:  "335",
		},
		{
			name:  "negative_integers",
			input: "-5 2 10\n-10 -3 -1\n",
			want:  "24",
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "non_integer_token", input: "5 a 9\n"},
		{name: "decimal_value", input: "5 1.5 9\n"},
		{name: "bad_token_second_row", input: "5 1 9\n7 bad 3\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "5 1 9 5\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

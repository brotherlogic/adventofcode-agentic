package y2024

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "xmul(2,4)%&mul[3,7]!@^do_not_mul(5,5)+mul(32,64]then(mul(11,8)mul(8,5))",
			want:  "161",
		},
		{
			name:  "two_and_three_digit_examples",
			input: "mul(44,46) mul(123,4)",
			want:  "2516",
		},
		{
			name:  "max_three_digit_operands",
			input: "mul(999,999)",
			want:  "998001",
		},
		{
			name:  "zero_and_leading_zeros",
			input: "mul(0,5)mul(001,002)",
			want:  "2",
		},
		{
			name:  "invalid_corrupted_sequences_ignored",
			input: "mul(4*mul(6,9!?(12,34)mul ( 2 , 4 )mul(2, 4)mul(2 ,4)mul[3,7]mul(,5)mul(5,)mul(5)mul(-2,3)mul(+2,3)",
			want:  "0",
		},
		{
			name:  "overlong_operands_ignored",
			input: "mul(1234,5)mul(5,1234)mul(1234,5678)",
			want:  "0",
		},
		{
			name:  "nested_overlapping_and_repeated_prefix",
			input: "mul(mul(2,3))mmul(2,3)mul(1,2mul(3,4))mul(12,mul(3,4))mul(1234mul(2,5))",
			want:  "46",
		},
		{
			name:  "adjacent_and_multiline",
			input: "mul(2,4)mul(5,5)\nmul(2,3)\r\nmul(4,5)",
			want:  "59",
		},
		{
			name:  "newline_breaks_instruction",
			input: "mul(2,\n3)",
			want:  "0",
		},
		{
			name:  "empty_and_no_matches",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "   \n\t",
			want:  "0",
		},
		{
			name:  "corrupted_data_only",
			input: "corrupted data only",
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

func TestDay03Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mul(2,4)")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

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

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "xmul(2,4)&mul[3,7]!^don't()_mul(5,5)+mul(32,64](mul(11,8)undo()?mul(8,5))",
			want:  "48",
		},
		{
			name:  "enabled_initially_without_conditionals",
			input: "mul(2,4)mul(3,5)",
			want:  "23",
		},
		{
			name:  "disabled_at_start_then_enabled",
			input: "don't()mul(2,4)do()mul(3,5)",
			want:  "15",
		},
		{
			name:  "multiple_toggles_and_repeated_conditionals",
			input: "don't()don't()mul(2,3)do()do()mul(4,5)don't()mul(6,7)do()mul(1,9)",
			want:  "29",
		},
		{
			name:  "embedded_dont_after_first_operand",
			input: "mul(12,don't()mul(3,4))",
			want:  "0",
		},
		{
			name:  "embedded_dont_after_second_operand",
			input: "mul(1,2don't()mul(3,4))",
			want:  "0",
		},
		{
			name:  "embedded_do_inside_corrupted_mul",
			input: "don't()mul(12,do()mul(3,4))",
			want:  "12",
		},
		{
			name:  "corrupted_dont_does_not_disable",
			input: "don't( )mul(2,3)don't(1)mul(2,3)DON'T()mul(2,3)do_not()mul(2,3)",
			want:  "24",
		},
		{
			name:  "corrupted_do_does_not_enable",
			input: "don't()do( )mul(2,3)do(1)mul(2,3)DO()mul(2,3)do ()mul(2,3)",
			want:  "0",
		},
		{
			name:  "multiline_state_persists",
			input: "mul(2,3)\ndon't()\nmul(4,5)\nmul(6,7)\ndo()\nmul(8,9)",
			want:  "78",
		},
		{
			name:  "empty_input",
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

func TestDay03Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mul(2,4)")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

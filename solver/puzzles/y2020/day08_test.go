package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 1) to be registered")
	}

	const specSample = "nop +0\n" +
		"acc +1\n" +
		"jmp +4\n" +
		"acc +3\n" +
		"jmp -3\n" +
		"acc -99\n" +
		"acc +1\n" +
		"jmp -4\n" +
		"acc +6\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: specSample,
			want:  "5",
		},
		{
			name:  "self_loop_on_first_instruction",
			input: "jmp +0\n",
			want:  "0",
		},
		{
			name:  "negative_accumulator_before_loop",
			input: "acc -10\nacc +3\njmp -1\n",
			want:  "-7",
		},
		{
			name:  "loop_after_acc_and_nop_with_negative_jump",
			input: "nop -99\nacc +10\nacc -4\njmp -2\n",
			want:  "6",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  nop +0  \r\n\r\n" +
				"acc +1\r\n" +
				"jmp +4\r\n" +
				"\r\n" +
				"acc +3\r\n" +
				"jmp -3\r\n" +
				"acc -99\r\n" +
				"acc +1\r\n" +
				"jmp -4\r\n" +
				"  acc +6\r\n\r\n",
			want: "5",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "unknown_opcode", input: "mul +2\n"},
		{name: "missing_argument", input: "acc\n"},
		{name: "extra_token", input: "acc +1 extra\n"},
		{name: "non_numeric_argument", input: "jmp +abc\n"},
		{name: "terminates_without_loop", input: "nop +0\nacc +5\n"},
		{name: "negative_jump_out_of_bounds", input: "jmp -1\n"},
		{name: "positive_jump_past_end", input: "jmp +5\nacc +1\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "nop +0\njmp -1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 2) to be registered")
	}

	const specSample = "nop +0\n" +
		"acc +1\n" +
		"jmp +4\n" +
		"acc +3\n" +
		"jmp -3\n" +
		"acc -99\n" +
		"acc +1\n" +
		"jmp -4\n" +
		"acc +6\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: specSample,
			want:  "8",
		},
		{
			name:  "flip_nop_to_jmp_unique",
			input: "acc +3\nnop +3\njmp +0\njmp -1\nacc +4\n",
			want:  "7",
		},
		{
			name:  "flip_nop_jumps_directly_to_end",
			input: "acc +4\nnop +3\njmp +0\njmp -1\n",
			want:  "4",
		},
		{
			name:  "skips_out_of_bounds_flips",
			input: "nop -10\nnop +50\nacc +5\njmp -1\nacc +2\n",
			want:  "7",
		},
		{
			name:  "negative_accumulator",
			input: "acc -10\njmp -1\nacc +3\n",
			want:  "-7",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  nop +0  \r\n\r\n" +
				"acc +1\r\n" +
				"jmp +4\r\n" +
				"\r\n" +
				"acc +3\r\n" +
				"jmp -3\r\n" +
				"acc -99\r\n" +
				"acc +1\r\n" +
				"jmp -4\r\n" +
				"  acc +6\r\n\r\n",
			want: "8",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "unknown_opcode", input: "mul +2\n"},
		{name: "missing_argument", input: "acc\n"},
		{name: "extra_token", input: "acc +1 extra\n"},
		{name: "non_numeric_argument", input: "jmp +abc\n"},
		{name: "unrepairable_loop", input: "acc +1\njmp +0\njmp -1\n"},
		{name: "no_jmp_or_nop", input: "acc +1\nacc +2\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "nop +0\njmp -1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

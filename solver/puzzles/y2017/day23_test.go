package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func lookupDay23Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 23, 1) to be registered in default registry")
	}
	return fn
}

func TestDay23Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 23, Part: 1}
	lookupDay23Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part1Sample(t *testing.T) {
	fn := lookupDay23Part1(t)

	loopSample := "set b 5\nset c 3\nmul b c\nsub c 1\njnz c -2\n"
	loopSampleCRLF := "\r\nset b 5\r\nset c 3\r\n\r\nmul b c\r\nsub c 1\r\njnz c -2\r\n"
	nestedSample := "" +
		"set b 7\n" +
		"set c b\n" +
		"set f 1\n" +
		"set d 2\n" +
		"set e 2\n" +
		"set g d\n" +
		"mul g e\n" +
		"sub g b\n" +
		"jnz g 2\n" +
		"set f 0\n" +
		"sub e -1\n" +
		"set g e\n" +
		"sub g b\n" +
		"jnz g -8\n" +
		"sub d -1\n" +
		"set g d\n" +
		"sub g b\n" +
		"jnz g -13\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "loop_sample", input: loopSample, want: "3"},
		{name: "loop_sample_crlf_and_blank_lines", input: loopSampleCRLF, want: "3"},
		{name: "nested_coprocessor_loop", input: nestedSample, want: "25"},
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

func TestDay23Part1EdgeCases(t *testing.T) {
	fn := lookupDay23Part1(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "zero_mul_instructions",
			input: "set a 1\nsub a 1\njnz a -1\n",
			want:  "0",
		},
		{
			name:  "jnz_negative_condition_jumps",
			input: "set a -2\njnz a 2\njnz 1 4\nmul b 2\nsub a -1\njnz 1 -4\n",
			want:  "2",
		},
		{
			name:  "jnz_literal_conditions_and_register_offset",
			input: "set a 2\njnz 0 2\nmul b 1\njnz -1 a\nmul b 1\njnz 1 2\nmul b 1\nmul b 1\n",
			want:  "2",
		},
		{
			name:  "negative_jump_exits_program",
			input: "mul a 2\njnz 1 -5\nmul a 2\n",
			want:  "1",
		},
		{
			name: "large_64bit_mul_and_sub_across_registers",
			input: "set a 2147483647\n" +
				"set b 2\n" +
				"mul a b\n" +
				"sub a -1\n" +
				"set c a\n" +
				"set d c\n" +
				"sub d 4294967295\n" +
				"jnz d 3\n" +
				"mul e 1\n" +
				"mul f 1\n" +
				"set g 1\n" +
				"set h 0\n" +
				"jnz h 2\n" +
				"mul g 3\n",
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

func TestDay23Part1InvalidInputs(t *testing.T) {
	fn := lookupDay23Part1(t)

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_opcode_add", input: "add a 1\n"},
		{name: "unknown_opcode_snd", input: "snd a\n"},
		{name: "unknown_opcode_rcv", input: "rcv a\n"},
		{name: "unknown_opcode_mod", input: "mod a 2\n"},
		{name: "unknown_opcode_jgz", input: "jgz a 1\n"},
		{name: "set_missing_arg", input: "set a\n"},
		{name: "set_extra_arg", input: "set a 1 2\n"},
		{name: "sub_missing_arg", input: "sub a\n"},
		{name: "sub_extra_arg", input: "sub a 1 2\n"},
		{name: "mul_missing_arg", input: "mul a\n"},
		{name: "mul_extra_arg", input: "mul a 1 2\n"},
		{name: "jnz_missing_arg", input: "jnz a\n"},
		{name: "jnz_extra_arg", input: "jnz a 1 2\n"},
		{name: "set_non_register_target", input: "set 1 2\n"},
		{name: "sub_non_register_target", input: "sub 0 1\n"},
		{name: "mul_non_register_target", input: "mul -1 2\n"},
		{name: "set_multi_letter_target", input: "set ab 1\n"},
		{name: "jnz_invalid_operand", input: "jnz 1 foo\n"},
		{name: "overflow_int64_literal", input: "set a 99999999999999999999999\n"},
		{name: "infinite_self_jump_literal", input: "jnz 1 0\n"},
		{name: "infinite_self_jump_negative_register", input: "set a -3\njnz a 0\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay23Part1CanceledContext(t *testing.T) {
	fn := lookupDay23Part1(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "set a 1\nmul a 2\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer timeoutCancel()

	_, err = fn(timeoutCtx, "set a 1\njnz a 1\njnz a -1\n")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
	}
}

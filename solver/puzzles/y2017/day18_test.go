package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func lookupDay18Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 18, 1) to be registered in default registry")
	}
	return fn
}

func TestDay18Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 18, Part: 1}
	lookupDay18Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part1Sample(t *testing.T) {
	fn := lookupDay18Part1(t)

	sample := "set a 1\nadd a 2\nmul a a\nmod a 5\nsnd a\nset a 0\nrcv a\njgz a -1\nset a 1\njgz a -2\n"
	sampleCRLF := "\r\nset a 1\r\nadd a 2\r\n\r\nmul a a\r\nmod a 5\r\nsnd a\r\nset a 0\r\nrcv a\r\njgz a -1\r\nset a 1\r\njgz a -2\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: sample, want: "4"},
		{name: "sample_crlf_and_blank_lines", input: sampleCRLF, want: "4"},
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

func TestDay18Part1EdgeCases(t *testing.T) {
	fn := lookupDay18Part1(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "recover_zero_frequency",
			input: "snd 0\nrcv 1\n",
			want:  "0",
		},
		{
			name:  "multiple_snd_overwrites_last",
			input: "snd 10\nsnd 25\nsnd -3\nrcv 1\n",
			want:  "-3",
		},
		{
			name:  "rcv_negative_triggers_recovery_and_zero_skips",
			input: "set a 0\nrcv a\nsnd 42\nset a -5\nrcv a\n",
			want:  "42",
		},
		{
			name: "jgz_literal_conditions_and_register_offset",
			input: "set a 2\n" +
				"jgz 0 3\n" +
				"jgz -1 2\n" +
				"jgz 1 2\n" +
				"snd 999\n" +
				"snd 77\n" +
				"jgz a a\n" +
				"snd 888\n" +
				"rcv 1\n",
			want: "77",
		},
		{
			name: "large_64bit_mul_and_mod",
			input: "set a 680\n" +
				"mul a 8505\n" +
				"mod a 2147483647\n" +
				"mul a 129749\n" +
				"add a 12345\n" +
				"mod a 2147483647\n" +
				"snd a\n" +
				"rcv a\n",
			want: "918586142",
		},
		{
			name: "exceeds_32bit_int_range",
			input: "set a 2147483647\n" +
				"mul a 129749\n" +
				"snd a\n" +
				"rcv 1\n",
			want: "278633855714603",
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

func TestDay18Part1InvalidInputs(t *testing.T) {
	fn := lookupDay18Part1(t)

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_opcode", input: "sub a 1\n"},
		{name: "snd_missing_arg", input: "snd\n"},
		{name: "snd_extra_arg", input: "snd a b\n"},
		{name: "set_missing_arg", input: "set a\n"},
		{name: "set_extra_arg", input: "set a 1 2\n"},
		{name: "rcv_missing_arg", input: "rcv\n"},
		{name: "rcv_extra_arg", input: "rcv a b\n"},
		{name: "jgz_missing_arg", input: "jgz a\n"},
		{name: "jgz_extra_arg", input: "jgz a 1 2\n"},
		{name: "set_non_register_target", input: "set 1 2\n"},
		{name: "add_multi_letter_target", input: "add ab 1\n"},
		{name: "mul_negative_target", input: "mul -1 2\n"},
		{name: "mod_non_register_target", input: "mod 0 5\n"},
		{name: "snd_invalid_operand", input: "snd ab\n"},
		{name: "jgz_invalid_operand", input: "jgz 1 foo\n"},
		{name: "overflow_int64_literal", input: "set a 99999999999999999999999\n"},
		{name: "mod_by_zero_literal", input: "set a 5\nmod a 0\n"},
		{name: "mod_by_zero_register", input: "set a 5\nmod a b\n"},
		{name: "rcv_before_snd", input: "rcv 1\n"},
		{name: "terminates_without_recover", input: "snd 5\njgz 1 -5\n"},
		{name: "terminates_falling_off_end", input: "snd 5\nset a 1\n"},
		{name: "infinite_self_jump", input: "jgz 1 0\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay18Part1CanceledContext(t *testing.T) {
	fn := lookupDay18Part1(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "snd 1\nrcv 1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer timeoutCancel()

	_, err = fn(timeoutCtx, "set a 1\njgz a 1\njgz a -1\n")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
	}
}

func lookupDay18Part2(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 18, 2) to be registered in default registry")
	}
	return fn
}

func TestDay18Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 18, Part: 2}
	lookupDay18Part2(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay18Part2Sample(t *testing.T) {
	fn := lookupDay18Part2(t)

	sample := "snd 1\nsnd 2\nsnd p\nrcv a\nrcv b\nrcv c\nrcv d\n"
	sampleCRLF := "\r\nsnd 1\r\nsnd 2\r\n\r\nsnd p\r\nrcv a\r\nrcv b\r\nrcv c\r\nrcv d\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: sample, want: "3"},
		{name: "sample_crlf_and_blank_lines", input: sampleCRLF, want: "3"},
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

func TestDay18Part2EdgeCases(t *testing.T) {
	fn := lookupDay18Part2(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "both_terminate_without_rcv",
			input: "snd p\nsnd 10\n",
			want:  "2",
		},
		{
			name:  "deadlock_immediately_with_zero_sends",
			input: "rcv a\nsnd 1\n",
			want:  "0",
		},
		{
			name:  "program_0_terminates_early_program_1_continues",
			input: "jgz p 3\nsnd 10\njgz 1 99\nrcv a\nsnd a\nsnd 20\n",
			want:  "2",
		},
		{
			name:  "program_1_terminates_early_program_0_blocks",
			input: "jgz p 3\nsnd 1\nrcv a\n",
			want:  "0",
		},
		{
			name:  "program_0_terminates_early_program_1_sends_then_blocks",
			input: "jgz p 2\njgz 1 10\nsnd 1\nsnd 2\nsnd 3\nrcv a\n",
			want:  "3",
		},
		{
			name:  "negative_jump_terminates_program",
			input: "jgz p 2\njgz 1 -5\nsnd 42\n",
			want:  "1",
		},
		{
			name: "multi_round_ping_pong_with_fifo_order_and_registers",
			input: "jgz p 7\n" +
				"set a 10\n" +
				"snd a\n" +
				"add a 7\n" +
				"snd a\n" +
				"rcv x\n" +
				"jgz 1 9\n" +
				"rcv x\n" +
				"rcv y\n" +
				"mul x 10\n" +
				"add x y\n" +
				"mod x 100\n" +
				"snd x\n" +
				"snd p\n" +
				"rcv z\n" +
				"add x -16\n" +
				"jgz x 2\n" +
				"jgz 1 99\n" +
				"snd z\n" +
				"rcv y\n",
			want: "3",
		},
		{
			name: "large_64bit_values_sent_and_received",
			input: "jgz p 5\n" +
				"set a 2147483647\n" +
				"mul a 2\n" +
				"snd a\n" +
				"jgz 1 99\n" +
				"rcv b\n" +
				"jgz b 2\n" +
				"jgz 1 99\n" +
				"snd b\n",
			want: "1",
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

func TestDay18Part2InvalidInputs(t *testing.T) {
	fn := lookupDay18Part2(t)

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_opcode", input: "sub a 1\n"},
		{name: "snd_missing_arg", input: "snd\n"},
		{name: "snd_extra_arg", input: "snd a b\n"},
		{name: "set_missing_arg", input: "set a\n"},
		{name: "set_extra_arg", input: "set a 1 2\n"},
		{name: "rcv_missing_arg", input: "rcv\n"},
		{name: "rcv_extra_arg", input: "rcv a b\n"},
		{name: "rcv_non_register_positive", input: "rcv 1\n"},
		{name: "rcv_non_register_negative", input: "rcv -5\n"},
		{name: "jgz_missing_arg", input: "jgz a\n"},
		{name: "jgz_extra_arg", input: "jgz a 1 2\n"},
		{name: "set_non_register_target", input: "set 1 2\n"},
		{name: "add_multi_letter_target", input: "add ab 1\n"},
		{name: "mul_negative_target", input: "mul -1 2\n"},
		{name: "mod_non_register_target", input: "mod 0 5\n"},
		{name: "snd_invalid_operand", input: "snd ab\n"},
		{name: "jgz_invalid_operand", input: "jgz 1 foo\n"},
		{name: "overflow_int64_literal", input: "set a 99999999999999999999999\n"},
		{name: "mod_by_zero_literal", input: "set a 5\nmod a 0\n"},
		{name: "mod_by_zero_register", input: "set a 5\nmod a b\n"},
		{name: "infinite_self_jump", input: "jgz 1 0\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay18Part2CanceledContext(t *testing.T) {
	fn := lookupDay18Part2(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "snd 1\nrcv a\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}

	timeoutCtx, timeoutCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer timeoutCancel()

	_, err = fn(timeoutCtx, "set a 1\njgz a 1\njgz a -1\n")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
	}
}

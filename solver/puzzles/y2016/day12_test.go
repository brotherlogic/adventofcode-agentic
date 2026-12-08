package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1SampleAndExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "cpy 41 a\n" +
				"inc a\n" +
				"inc a\n" +
				"dec a\n" +
				"jnz a 2\n" +
				"dec a\n",
			want: "42",
		},
		{
			name: "register_copy_and_negative_literals",
			input: "cpy -5 b\n" +
				"cpy b c\n" +
				"inc c\n" +
				"cpy c a\n",
			want: "-4",
		},
		{
			name: "jnz_literal_conditions",
			input: "cpy 10 a\n" +
				"jnz 1 2\n" +
				"cpy 999 a\n" +
				"jnz 0 2\n" +
				"inc a\n",
			want: "11",
		},
		{
			name: "backward_jump_fibonacci_loop",
			input: "cpy 1 a\n" +
				"cpy 1 b\n" +
				"cpy 5 d\n" +
				"cpy a c\n" +
				"inc a\n" +
				"dec b\n" +
				"jnz b -2\n" +
				"cpy c b\n" +
				"dec d\n" +
				"jnz d -6\n",
			want: "13",
		},
		{
			name: "jnz_with_register_offset",
			input: "cpy 2 c\n" +
				"cpy 10 a\n" +
				"jnz 1 c\n" +
				"cpy 99 a\n" +
				"inc a\n",
			want: "11",
		},
		{
			name:  "crlf_blank_lines_and_extra_whitespace",
			input: "\r\n  cpy   41   a  \r\n\r\n\t inc   a \r\n\r\n",
			want:  "42",
		},
		{
			name: "jump_before_start_halts_cleanly",
			input: "cpy 7 a\n" +
				"jnz 1 -2\n",
			want: "7",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay12Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "unknown_opcode", input: "nop a\n"},
		{name: "cpy_too_few_args", input: "cpy 1\n"},
		{name: "cpy_too_many_args", input: "cpy 1 a b\n"},
		{name: "inc_too_few_args", input: "inc\n"},
		{name: "inc_too_many_args", input: "inc a b\n"},
		{name: "dec_too_few_args", input: "dec\n"},
		{name: "dec_too_many_args", input: "dec a b\n"},
		{name: "jnz_too_few_args", input: "jnz 1\n"},
		{name: "jnz_too_many_args", input: "jnz 1 2 3\n"},
		{name: "cpy_invalid_dest_integer", input: "cpy 1 2\n"},
		{name: "cpy_invalid_dest_register", input: "cpy 1 e\n"},
		{name: "inc_invalid_register_integer", input: "inc 5\n"},
		{name: "inc_invalid_register_name", input: "inc e\n"},
		{name: "dec_invalid_register_integer", input: "dec 0\n"},
		{name: "dec_invalid_register_name", input: "dec z\n"},
		{name: "cpy_invalid_source_operand", input: "cpy foo a\n"},
		{name: "jnz_invalid_cond_operand", input: "jnz foo 1\n"},
		{name: "jnz_invalid_offset_operand", input: "jnz 1 bar\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay12Part1ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay12Part1(ctx, "cpy 41 a\ninc a\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay12Part1(ctx, "jnz 1 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2SampleAndExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "initial_c_is_1",
			input: "cpy c a\n",
			want:  "1",
		},
		{
			name: "branch_taken_when_c_is_1",
			input: "cpy 10 a\n" +
				"jnz c 2\n" +
				"jnz 1 2\n" +
				"inc a\n",
			want: "11",
		},
		{
			name: "fibonacci_with_c_initialization",
			input: "cpy 1 a\n" +
				"cpy 1 b\n" +
				"cpy 5 d\n" +
				"jnz c 2\n" +
				"jnz 1 5\n" +
				"cpy 3 c\n" +
				"inc d\n" +
				"dec c\n" +
				"jnz c -2\n" +
				"cpy a c\n" +
				"inc a\n" +
				"dec b\n" +
				"jnz b -2\n" +
				"cpy c b\n" +
				"dec d\n" +
				"jnz d -6\n",
			want: "55",
		},
		{
			name: "large_fibonacci_fast_peephole",
			input: "cpy 1 a\n" +
				"cpy 1 b\n" +
				"cpy 26 d\n" +
				"jnz c 2\n" +
				"jnz 1 5\n" +
				"cpy 7 c\n" +
				"inc d\n" +
				"dec c\n" +
				"jnz c -2\n" +
				"cpy a c\n" +
				"inc a\n" +
				"dec b\n" +
				"jnz b -2\n" +
				"cpy c b\n" +
				"dec d\n" +
				"jnz d -6\n",
			want: "9227465",
		},
		{
			name: "dec_inc_add_loop",
			input: "cpy 5 a\n" +
				"cpy 7 b\n" +
				"dec b\n" +
				"inc a\n" +
				"jnz b -2\n",
			want: "12",
		},
		{
			name: "register_offset_jnz_not_misoptimized",
			input: "cpy 2 b\n" +
				"inc a\n" +
				"dec b\n" +
				"jnz b c\n",
			want: "1",
		},
		{
			name: "spec_sample_unaffected_by_c",
			input: "cpy 41 a\n" +
				"inc a\n" +
				"inc a\n" +
				"dec a\n" +
				"jnz a 2\n" +
				"dec a\n",
			want: "42",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay12Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay12Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "unknown_opcode", input: "nop a\n"},
		{name: "invalid_dest_register", input: "cpy 1 e\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay12Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay12Part2ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay12Part2(ctx, "cpy 41 a\ninc a\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay12Part2(ctx, "jnz 1 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

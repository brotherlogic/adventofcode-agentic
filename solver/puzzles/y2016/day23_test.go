package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23FactorialProg = "cpy a b\n" +
	"dec b\n" +
	"cpy a d\n" +
	"cpy 0 a\n" +
	"cpy b c\n" +
	"inc a\n" +
	"dec c\n" +
	"jnz c -2\n" +
	"dec d\n" +
	"jnz d -5\n" +
	"dec b\n" +
	"cpy b c\n" +
	"cpy c d\n" +
	"dec d\n" +
	"inc c\n" +
	"jnz d -2\n" +
	"tgl c\n" +
	"cpy -16 c\n" +
	"jnz 1 c\n" +
	"cpy 72 c\n" +
	"jnz 75 d\n" +
	"inc a\n" +
	"inc d\n" +
	"jnz d -2\n" +
	"inc c\n" +
	"jnz c -5\n"

func TestDay23Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 23, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 23, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part1SampleAndExamples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "cpy 2 a\n" +
				"tgl a\n" +
				"tgl a\n" +
				"tgl a\n" +
				"cpy 1 a\n" +
				"dec a\n" +
				"dec a\n",
			want: "3",
		},
		{
			name: "initial_register_a_is_7",
			input: "cpy a b\n" +
				"inc b\n" +
				"cpy b a\n",
			want: "8",
		},
		{
			name: "toggle_one_arg_instructions",
			input: "cpy 0 b\n" +
				"tgl 1\n" +
				"inc b\n" +
				"tgl 1\n" +
				"dec b\n" +
				"tgl 1\n" +
				"tgl b\n" +
				"tgl 2\n" +
				"tgl 1\n" +
				"inc b\n" +
				"cpy b a\n",
			want: "2",
		},
		{
			name: "toggle_two_arg_instructions",
			input: "cpy 0 a\n" +
				"cpy 2 b\n" +
				"tgl 1\n" +
				"jnz 5 a\n" +
				"tgl 1\n" +
				"cpy 1 b\n" +
				"inc a\n" +
				"tgl 2\n" +
				"tgl 1\n" +
				"jnz 0 a\n" +
				"inc a\n",
			want: "6",
		},
		{
			name: "toggle_out_of_bounds_ignored",
			input: "tgl -10\n" +
				"tgl 100\n" +
				"inc a\n",
			want: "8",
		},
		{
			name: "toggle_self_does_not_execute_immediately",
			input: "cpy 2 b\n" +
				"cpy 0 c\n" +
				"tgl c\n" +
				"dec b\n" +
				"jnz b -2\n" +
				"cpy c a\n",
			want: "1",
		},
		{
			name: "toggle_invalid_instructions_skipped",
			input: "cpy 42 a\n" +
				"tgl 1\n" +
				"jnz 1 2\n" +
				"tgl 1\n" +
				"tgl 99\n" +
				"tgl 2\n" +
				"tgl 1\n" +
				"tgl 55\n",
			want: "42",
		},
		{
			name:  "factorial_with_toggle_and_mul_peephole",
			input: day23FactorialProg,
			want:  "10440",
		},
		{
			name:  "crlf_blank_lines_and_whitespace",
			input: "\r\n  inc   a  \r\n\r\n\t dec   a \r\n\r\n  inc a\r\n",
			want:  "8",
		},
		{
			name: "negative_jump_halts_cleanly",
			input: "cpy 9 a\n" +
				"jnz 1 -5\n",
			want: "9",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("factorial_12_peephole_fast", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		got, err := solveDay23(ctx, day23FactorialProg, [4]int64{12, 0, 0, 0})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "479007000" {
			t.Fatalf("got %q, want %q", got, "479007000")
		}
	})
}

func TestDay23Part1Errors(t *testing.T) {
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
		{name: "tgl_too_few_args", input: "tgl\n"},
		{name: "tgl_too_many_args", input: "tgl a b\n"},
		{name: "cpy_invalid_dest_integer", input: "cpy 1 2\n"},
		{name: "cpy_invalid_dest_register", input: "cpy 1 e\n"},
		{name: "inc_invalid_register_integer", input: "inc 5\n"},
		{name: "inc_invalid_register_name", input: "inc e\n"},
		{name: "dec_invalid_register_integer", input: "dec 0\n"},
		{name: "dec_invalid_register_name", input: "dec z\n"},
		{name: "cpy_invalid_source_operand", input: "cpy foo a\n"},
		{name: "jnz_invalid_cond_operand", input: "jnz foo 1\n"},
		{name: "jnz_invalid_offset_operand", input: "jnz 1 bar\n"},
		{name: "tgl_invalid_operand", input: "tgl foo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay23Part1ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay23Part1(ctx, "inc a\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay23Part1(ctx, "jnz 1 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})

	t.Run("zero_counter_add_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay23Part1(ctx, "cpy 0 b\ninc a\ndec b\njnz b -2\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

func TestDay23Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 23, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 23, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part2SampleAndExamples(t *testing.T) {
	swappedFactorialProg := "cpy a b\n" +
		"dec b\n" +
		"cpy a d\n" +
		"cpy 0 a\n" +
		"cpy b c\n" +
		"dec c\n" +
		"inc a\n" +
		"jnz c -2\n" +
		"dec d\n" +
		"jnz d -5\n" +
		"dec b\n" +
		"cpy b c\n" +
		"cpy c d\n" +
		"dec d\n" +
		"inc c\n" +
		"jnz d -2\n" +
		"tgl c\n" +
		"cpy -16 c\n" +
		"jnz 1 c\n" +
		"cpy 89 c\n" +
		"jnz 77 d\n" +
		"inc a\n" +
		"inc d\n" +
		"jnz d -2\n" +
		"inc c\n" +
		"jnz c -5\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "spec_sample",
			input: "cpy 2 a\n" +
				"tgl a\n" +
				"tgl a\n" +
				"tgl a\n" +
				"cpy 1 a\n" +
				"dec a\n" +
				"dec a\n",
			want: "3",
		},
		{
			name: "initial_register_a_is_12",
			input: "cpy a b\n" +
				"inc b\n" +
				"cpy b a\n",
			want: "13",
		},
		{
			name:  "factorial_12_with_toggle_and_mul_peephole",
			input: day23FactorialProg,
			want:  "479007000",
		},
		{
			name:  "factorial_12_swapped_inner_loop_and_constants",
			input: swappedFactorialProg,
			want:  "479008453",
		},
		{
			name: "peephole_mul_aliased_source_falls_back_accurately",
			input: "cpy 4 d\n" +
				"cpy 0 a\n" +
				"cpy d c\n" +
				"inc a\n" +
				"dec c\n" +
				"jnz c -2\n" +
				"dec d\n" +
				"jnz d -5\n",
			want: "10",
		},
		{
			name:  "crlf_blank_lines_and_whitespace",
			input: "\r\n  inc   a  \r\n\r\n\t dec   a \r\n\r\n  inc a\r\n",
			want:  "13",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			got, err := solveDay23Part2(ctx, tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "unknown_opcode", input: "nop a\n"},
		{name: "cpy_invalid_dest_integer", input: "cpy 1 2\n"},
		{name: "jnz_invalid_offset_operand", input: "jnz 1 bar\n"},
		{name: "tgl_invalid_operand", input: "tgl foo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay23Part2ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay23Part2(ctx, "inc a\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay23Part2(ctx, "jnz 1 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

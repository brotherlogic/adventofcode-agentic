package y2016

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func makeDay25ClockProgram(c1, c2 int64) string {
	return fmt.Sprintf("cpy a d\n"+
		"cpy %d c\n"+
		"cpy %d b\n"+
		"inc d\n"+
		"dec b\n"+
		"jnz b -2\n"+
		"dec c\n"+
		"jnz c -5\n"+
		"cpy d a\n"+
		"jnz 0 0\n"+
		"cpy a b\n"+
		"cpy 0 a\n"+
		"cpy 2 c\n"+
		"jnz b 2\n"+
		"jnz 1 6\n"+
		"dec b\n"+
		"dec c\n"+
		"jnz c -4\n"+
		"inc a\n"+
		"jnz 1 -7\n"+
		"cpy 2 b\n"+
		"jnz c 2\n"+
		"jnz 1 4\n"+
		"dec b\n"+
		"dec c\n"+
		"jnz 1 -4\n"+
		"jnz 0 0\n"+
		"out b\n"+
		"jnz a -19\n"+
		"jnz 1 -21\n", c1, c2)
}

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 25, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 25, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay25Part1SampleAndExamples(t *testing.T) {
	swappedLoopProg := "cpy a d\n" +
		"cpy 2 c\n" +
		"cpy 3 b\n" +
		"dec b\n" +
		"inc d\n" +
		"jnz b -2\n" +
		"dec c\n" +
		"jnz c -5\n" +
		"cpy d a\n" +
		"jnz 0 0\n" +
		"cpy a b\n" +
		"cpy 0 a\n" +
		"cpy 2 c\n" +
		"jnz b 2\n" +
		"jnz 1 6\n" +
		"dec c\n" +
		"dec b\n" +
		"jnz c -4\n" +
		"inc a\n" +
		"jnz 1 -7\n" +
		"cpy 2 b\n" +
		"jnz c 2\n" +
		"jnz 1 4\n" +
		"dec b\n" +
		"dec c\n" +
		"jnz 1 -4\n" +
		"jnz 0 0\n" +
		"out b\n" +
		"jnz a -19\n" +
		"jnz 1 -21\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "clock_signal_c1_7_c2_365",
			input: makeDay25ClockProgram(7, 365),
			want:  "175",
		},
		{
			name:  "clock_signal_c1_2_c2_3",
			input: makeDay25ClockProgram(2, 3),
			want:  "4",
		},
		{
			name:  "clock_signal_c1_1_c2_1_answer_is_1",
			input: makeDay25ClockProgram(1, 1),
			want:  "1",
		},
		{
			name:  "swapped_inner_loop_order",
			input: swappedLoopProg,
			want:  "4",
		},
		{
			name: "halt_silent_loop_and_mismatch_before_valid",
			input: "cpy a b\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"jnz 1 99\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"jnz 1 0\n" +
				"dec b\n" +
				"jnz b 5\n" +
				"out 0\n" +
				"out 1\n" +
				"out 0\n" +
				"out 0\n" +
				"out 0\n" +
				"out 1\n" +
				"jnz 1 -2\n",
			want: "4",
		},
		{
			name: "literal_out_gated_on_a_equals_2",
			input: "cpy a b\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"out 1\n" +
				"out 0\n" +
				"out 1\n" +
				"jnz 1 -2\n",
			want: "2",
		},
		{
			name: "tgl_mutates_out_and_resets_per_candidate",
			input: "cpy a b\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"tgl 1\n" +
				"out 0\n" +
				"jnz a 1\n" +
				"out 1\n" +
				"jnz 1 -3\n",
			want: "2",
		},
		{
			name: "tgl_mutates_jnz_to_invalid_cpy_and_repeats",
			input: "cpy a b\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"out 1\n" +
				"dec b\n" +
				"tgl 2\n" +
				"out 0\n" +
				"jnz 1 2\n" +
				"jnz 0 0\n" +
				"out 1\n" +
				"jnz 1 -4\n",
			want: "2",
		},
		{
			name: "non_repeating_unused_register_hits_output_bound",
			input: "cpy a b\n" +
				"dec b\n" +
				"jnz b 2\n" +
				"out 1\n" +
				"out 0\n" +
				"out 1\n" +
				"inc d\n" +
				"jnz 1 -3\n",
			want: "2",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  cpy   a   b \r\n\r\n" +
				"\tdec\tb\r\n" +
				"  jnz b 2\r\n" +
				"  out 1\r\n\r\n" +
				"  out 0\r\n" +
				"  out 1\r\n" +
				"  jnz 1 -2\r\n",
			want: "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			got, err := solveDay25Part1(ctx, tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("large_constants_peephole_fast", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		got, err := solveDay25Part1(ctx, makeDay25ClockProgram(100, 100))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "922" {
			t.Fatalf("got %q, want %q", got, "922")
		}
	})
}

func TestDay25PeepholeMatchesRaw(t *testing.T) {
	prog, _, err := parseDay25Program(makeDay25ClockProgram(2, 3))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	seenPeep := make(map[day25OutState]struct{})
	seenRaw := make(map[day25OutState]struct{})
	for initA := int64(1); initA <= 6; initA++ {
		wantOK := initA == 4
		gotPeep, err := runDay25Candidate(context.Background(), prog, initA, seenPeep, true)
		if err != nil {
			t.Fatalf("peephole candidate %d error: %v", initA, err)
		}
		gotRaw, err := runDay25Candidate(context.Background(), prog, initA, seenRaw, false)
		if err != nil {
			t.Fatalf("raw candidate %d error: %v", initA, err)
		}
		if gotPeep != wantOK || gotRaw != wantOK {
			t.Fatalf("candidate %d mismatch: peep=%v raw=%v want=%v", initA, gotPeep, gotRaw, wantOK)
		}
	}
}

func TestDay25Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n "},
		{name: "missing_out_instruction", input: "inc a\n"},
		{name: "unknown_opcode", input: "nop a\nout 0\n"},
		{name: "cpy_too_few_args", input: "cpy 1\nout 0\n"},
		{name: "cpy_too_many_args", input: "cpy 1 a b\nout 0\n"},
		{name: "inc_too_few_args", input: "inc\nout 0\n"},
		{name: "inc_too_many_args", input: "inc a b\nout 0\n"},
		{name: "dec_too_few_args", input: "dec\nout 0\n"},
		{name: "dec_too_many_args", input: "dec a b\nout 0\n"},
		{name: "jnz_too_few_args", input: "jnz 1\nout 0\n"},
		{name: "jnz_too_many_args", input: "jnz 1 2 3\nout 0\n"},
		{name: "tgl_too_few_args", input: "tgl\nout 0\n"},
		{name: "tgl_too_many_args", input: "tgl a b\nout 0\n"},
		{name: "out_too_few_args", input: "out\n"},
		{name: "out_too_many_args", input: "out a b\n"},
		{name: "cpy_invalid_dest_integer", input: "cpy 1 2\nout 0\n"},
		{name: "cpy_invalid_dest_register", input: "cpy 1 e\nout 0\n"},
		{name: "inc_invalid_register_integer", input: "inc 5\nout 0\n"},
		{name: "inc_invalid_register_name", input: "inc e\nout 0\n"},
		{name: "dec_invalid_register_integer", input: "dec 0\nout 0\n"},
		{name: "dec_invalid_register_name", input: "dec z\nout 0\n"},
		{name: "cpy_invalid_source_operand", input: "cpy foo a\nout 0\n"},
		{name: "jnz_invalid_cond_operand", input: "jnz foo 1\nout 0\n"},
		{name: "jnz_invalid_offset_operand", input: "jnz 1 bar\nout 0\n"},
		{name: "tgl_invalid_operand", input: "tgl foo\nout 0\n"},
		{name: "out_invalid_operand", input: "out foo\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay25Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay25Part1ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay25Part1(ctx, "out 0\nout 1\njnz 1 -2\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("unsatisfiable_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay25Part1(ctx, "out 1\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})

	t.Run("silent_unbounded_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay25Part1(ctx, "inc b\njnz 1 -1\nout 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

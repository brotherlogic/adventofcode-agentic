package y2024

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17Example = "" +
	"Register A: 729\n" +
	"Register B: 0\n" +
	"Register C: 0\n\n" +
	"Program: 0,1,5,4,3,0\n"

func TestDay17Part1Example(t *testing.T) {
	got, err := solveDay17Part1(context.Background(), day17Example)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4,6,3,5,6,3,5,2,1,0" {
		t.Fatalf("got %q, want %q", got, "4,6,3,5,6,3,5,2,1,0")
	}
}

func TestDay17InstructionExamples(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantOut string
		check   func(t *testing.T, c *day17Computer)
	}{
		{
			name: "bst_sets_b_from_c_mod_8",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 9\n\n" +
				"Program: 2,6\n",
			wantOut: "",
			check: func(t *testing.T, c *day17Computer) {
				t.Helper()
				if c.b != 1 {
					t.Fatalf("register B = %d, want 1", c.b)
				}
			},
		},
		{
			name: "out_sequence_from_a_10",
			input: "" +
				"Register A: 10\n" +
				"Register B: 0\n" +
				"Register C: 0\n\n" +
				"Program: 5,0,5,1,5,4\n",
			wantOut: "0,1,2",
		},
		{
			name: "adv_out_jnz_loop_from_a_2024",
			input: "" +
				"Register A: 2024\n" +
				"Register B: 0\n" +
				"Register C: 0\n\n" +
				"Program: 0,1,5,4,3,0\n",
			wantOut: "4,2,5,6,7,7,7,7,3,1,0",
			check: func(t *testing.T, c *day17Computer) {
				t.Helper()
				if c.a != 0 {
					t.Fatalf("register A = %d, want 0", c.a)
				}
			},
		},
		{
			name: "bxl_xor_literal",
			input: "" +
				"Register A: 0\n" +
				"Register B: 29\n" +
				"Register C: 0\n\n" +
				"Program: 1,7\n",
			wantOut: "",
			check: func(t *testing.T, c *day17Computer) {
				t.Helper()
				if c.b != 26 {
					t.Fatalf("register B = %d, want 26", c.b)
				}
			},
		},
		{
			name: "bxc_xor_b_and_c",
			input: "" +
				"Register A: 0\n" +
				"Register B: 2024\n" +
				"Register C: 43690\n\n" +
				"Program: 4,0\n",
			wantOut: "",
			check: func(t *testing.T, c *day17Computer) {
				t.Helper()
				if c.b != 44354 {
					t.Fatalf("register B = %d, want 44354", c.b)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			comp, err := parseDay17Input(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parseDay17Input error: %v", err)
			}
			outs, err := comp.run(context.Background())
			if err != nil {
				t.Fatalf("run error: %v", err)
			}
			gotOut := formatDay17Output(outs)
			if gotOut != tc.wantOut {
				t.Fatalf("output = %q, want %q", gotOut, tc.wantOut)
			}
			if tc.check != nil {
				tc.check(t, comp)
			}
		})
	}
}

func TestDay17Part1EdgeCases(t *testing.T) {
	t.Run("bdv_and_cdv_preserve_a", func(t *testing.T) {
		comp, err := parseDay17Input(context.Background(), ""+
			"Register A: 100\n"+
			"Register B: 0\n"+
			"Register C: 0\n\n"+
			"Program: 6,2,7,3,5,5,5,6\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		outs, err := comp.run(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if comp.a != 100 {
			t.Fatalf("register A = %d, want 100", comp.a)
		}
		if comp.b != 25 || comp.c != 12 {
			t.Fatalf("registers B,C = %d,%d, want 25,12", comp.b, comp.c)
		}
		if got := formatDay17Output(outs); got != "1,4" {
			t.Fatalf("got %q, want %q", got, "1,4")
		}
	})

	t.Run("large_shift_exponent_produces_zero", func(t *testing.T) {
		for _, regB := range []string{"63", "64", "100"} {
			got, err := solveDay17Part1(context.Background(), ""+
				"Register A: 123456789\n"+
				"Register B: "+regB+"\n"+
				"Register C: 0\n\n"+
				"Program: 0,5,5,4\n")
			if err != nil {
				t.Fatalf("B=%s unexpected error: %v", regB, err)
			}
			if got != "0" {
				t.Fatalf("B=%s got %q, want %q", regB, got, "0")
			}
		}
	})

	t.Run("jnz_zero_advances_and_nonzero_jumps_without_plus_2", func(t *testing.T) {
		// Starts at ip=0: jnz 4 (A=1 -> jumps to ip=4), skips out 0 at ip=2, outputs B (3) at ip=4,
		// sets A=0 via adv 4 (A/(2^1)=0) at ip=6, jnz 0 does not jump at ip=8, halts.
		got, err := solveDay17Part1(context.Background(), ""+
			"Register A: 1\n"+
			"Register B: 3\n"+
			"Register C: 0\n\n"+
			"Program: 3,4,5,0,5,5,0,1,3,0\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})

	t.Run("bxc_ignores_operand_7", func(t *testing.T) {
		comp, err := parseDay17Input(context.Background(), ""+
			"Register A: 0\n"+
			"Register B: 5\n"+
			"Register C: 3\n\n"+
			"Program: 4,7,5,5\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		outs, err := comp.run(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if comp.b != 6 {
			t.Fatalf("register B = %d, want 6", comp.b)
		}
		if got := formatDay17Output(outs); got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("no_output_returns_empty_string", func(t *testing.T) {
		got, err := solveDay17Part1(context.Background(), ""+
			"Register A: 0\n"+
			"Register B: 1\n"+
			"Register C: 2\n\n"+
			"Program: 1,3,4,0\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "" {
			t.Fatalf("got %q, want empty string", got)
		}
	})

	t.Run("crlf_and_extra_whitespace", func(t *testing.T) {
		input := "\r\n  Register A:   729  \r\n\r\nRegister B: 0\r\nRegister C: 0\r\n\r\nProgram:  0, 1, 5, 4, 3, 0 \r\n\r\n"
		got, err := solveDay17Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4,6,3,5,6,3,5,2,1,0" {
			t.Fatalf("got %q, want %q", got, "4,6,3,5,6,3,5,2,1,0")
		}
	})
}

func TestDay17Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "   \n\t\n",
		},
		{
			name: "missing_register_a",
			input: "" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "missing_register_b",
			input: "" +
				"Register A: 1\n" +
				"Register C: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "missing_register_c",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "duplicate_register_a",
			input: "" +
				"Register A: 1\n" +
				"Register A: 2\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "duplicate_program",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,0\n" +
				"Program: 5,1\n",
		},
		{
			name: "missing_program",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n",
		},
		{
			name: "unexpected_line",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Register D: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "non_integer_register",
			input: "" +
				"Register A: abc\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,0\n",
		},
		{
			name: "empty_program",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program:\n",
		},
		{
			name: "trailing_comma_in_program",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,0,\n",
		},
		{
			name: "program_value_negative",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,-1\n",
		},
		{
			name: "program_value_greater_than_7",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,8\n",
		},
		{
			name: "reserved_combo_7_on_adv",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 0,7\n",
		},
		{
			name: "reserved_combo_7_on_bst",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 2,7\n",
		},
		{
			name: "reserved_combo_7_on_out",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,7\n",
		},
		{
			name: "reserved_combo_7_on_bdv",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 6,7\n",
		},
		{
			name: "reserved_combo_7_on_cdv",
			input: "" +
				"Register A: 1\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 7,7\n",
		},
		{
			name: "negative_shift_exponent",
			input: "" +
				"Register A: 10\n" +
				"Register B: -1\n" +
				"Register C: 0\n" +
				"Program: 0,5\n",
		},
		{
			name: "truncated_instruction",
			input: "" +
				"Register A: 10\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error, got nil")
			}
		})
	}
}

func TestDay17Part1ContextCancellation(t *testing.T) {
	t.Run("already_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay17Part1(ctx, day17Example)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay17Part1(ctx, ""+
			"Register A: 1\n"+
			"Register B: 0\n"+
			"Register C: 0\n\n"+
			"Program: 3,0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
		}
	})
}

func TestDay17Part1Registration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 17, 1) to be registered")
	}

	got, err := fn(context.Background(), strings.TrimSpace(day17Example))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4,6,3,5,6,3,5,2,1,0" {
		t.Fatalf("got %q, want %q", got, "4,6,3,5,6,3,5,2,1,0")
	}
}

const day17Part2Example = "" +
	"Register A: 2024\n" +
	"Register B: 0\n" +
	"Register C: 0\n\n" +
	"Program: 0,3,5,4,3,0\n"

func TestDay17Part2Example(t *testing.T) {
	got, err := solveDay17Part2(context.Background(), day17Part2Example)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "117440" {
		t.Fatalf("got %q, want %q", got, "117440")
	}

	// Verify running Part 1 with A=117440 outputs the program itself.
	reproduced, err := solveDay17Part1(context.Background(), ""+
		"Register A: 117440\n"+
		"Register B: 0\n"+
		"Register C: 0\n\n"+
		"Program: 0,3,5,4,3,0\n")
	if err != nil {
		t.Fatalf("part1 verification error: %v", err)
	}
	if reproduced != "0,3,5,4,3,0" {
		t.Fatalf("reproduced = %q, want %q", reproduced, "0,3,5,4,3,0")
	}
}

func TestDay17Part2RealisticPrograms(t *testing.T) {
	tests := []struct {
		name    string
		program string
		want    string
	}{
		{
			name:    "synthetic_16_op_standard_order_with_backtracking",
			program: "2,4,1,1,7,5,1,5,4,3,5,5,0,3,3,0",
			want:    "164278899142333",
		},
		{
			name:    "synthetic_16_op_reordered_adv_before_bxl",
			program: "2,4,1,1,7,5,4,5,0,3,1,6,5,5,3,0",
			want:    "247839661398202",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := "" +
				"Register A: 12345\n" +
				"Register B: 0\n" +
				"Register C: 0\n\n" +
				"Program: " + tc.program + "\n"

			got, err := solveDay17Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			reproduced, err := solveDay17Part1(context.Background(), ""+
				"Register A: "+got+"\n"+
				"Register B: 0\n"+
				"Register C: 0\n\n"+
				"Program: "+tc.program+"\n")
			if err != nil {
				t.Fatalf("part1 verification error: %v", err)
			}
			if reproduced != tc.program {
				t.Fatalf("reproduced = %q, want %q", reproduced, tc.program)
			}
		})
	}
}

func TestDay17Part2EdgeCases(t *testing.T) {
	t.Run("split_adv_instructions_totaling_shift_3", func(t *testing.T) {
		input := "" +
			"Register A: 999\n" +
			"Register B: 0\n" +
			"Register C: 0\n\n" +
			"Program: 0,1,0,2,5,4,3,0\n"
		got, err := solveDay17Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "7512128" {
			t.Fatalf("got %q, want %q", got, "7512128")
		}
	})

	t.Run("ignores_initial_a_and_non_zero_bc_when_stateless", func(t *testing.T) {
		input := "" +
			"Register A: -42\n" +
			"Register B: 77\n" +
			"Register C: 99\n\n" +
			"Program: 0,3,5,4,3,0\n"
		got, err := solveDay17Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "117440" {
			t.Fatalf("got %q, want %q", got, "117440")
		}
	})

	t.Run("brute_force_fallback_adv_by_register_b", func(t *testing.T) {
		input := "" +
			"Register A: 999\n" +
			"Register B: 3\n" +
			"Register C: 0\n\n" +
			"Program: 0,5,5,4,3,0\n"
		got, err := solveDay17Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "117568" {
			t.Fatalf("got %q, want %q", got, "117568")
		}
	})
}

func TestDay17Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "   \n\t\n",
		},
		{
			name: "missing_register_a",
			input: "" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 0,3,5,4,3,0\n",
		},
		{
			name: "invalid_program_token",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 0,x,5,4,3,0\n",
		},
		{
			name: "program_value_out_of_range",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 0,3,5,8,3,0\n",
		},
		{
			name: "unsolvable_standard_loop",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 2,4,1,0,0,3,5,0,3,0\n",
		},
		{
			name: "reserved_combo_7",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5,7,0,3,3,0\n",
		},
		{
			name: "truncated_instruction",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 5\n",
		},
		{
			name: "overflow_int64_width",
			input: "" +
				"Register A: 0\n" +
				"Register B: 0\n" +
				"Register C: 0\n" +
				"Program: 2,4,1,0,1,0,1,0,1,0,1,0,1,0,1,0,1,0,5,5,0,3,3,0\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay17Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error, got nil")
			}
		})
	}
}

func TestDay17Part2ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay17Part2(ctx, day17Part2Example)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay17Part2Registration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 17, 2) to be registered")
	}

	got, err := fn(context.Background(), strings.TrimSpace(day17Part2Example))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "117440" {
		t.Fatalf("got %q, want %q", got, "117440")
	}
}

package y2015

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay23Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 23, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 23, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 23, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 23, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay23SpecExample(t *testing.T) {
	input := "inc a\njio a, +2\ntpl a\ninc a\n"
	prog, err := parseDay23Program(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay23Program unexpected error: %v", err)
	}

	a, b, err := runDay23Program(context.Background(), prog, 0, 0)
	if err != nil {
		t.Fatalf("runDay23Program unexpected error: %v", err)
	}
	if a != 2 || b != 0 {
		t.Fatalf("got (a=%d, b=%d), want (a=2, b=0)", a, b)
	}
}

func TestDay23InstructionsAndEdgeCases(t *testing.T) {
	t.Run("hlf_tpl_inc_on_both_registers", func(t *testing.T) {
		input := "inc a\ntpl a\ninc a\nhlf a\ninc b\ninc b\ntpl b\nhlf b\n"
		prog, err := parseDay23Program(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		a, b, err := runDay23Program(context.Background(), prog, 0, 0)
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
		// a: 0 -> 1 -> 3 -> 4 -> 2
		// b: 0 -> 1 -> 2 -> 6 -> 3
		if a != 2 || b != 3 {
			t.Fatalf("got (a=%d, b=%d), want (a=2, b=3)", a, b)
		}

		// Odd integer division for hlf: 5 / 2 == 2
		oddProg, err := parseDay23Program(context.Background(), "hlf a\nhlf b\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		a, b, err = runDay23Program(context.Background(), oddProg, 5, 1)
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
		if a != 2 || b != 0 {
			t.Fatalf("odd hlf got (a=%d, b=%d), want (a=2, b=0)", a, b)
		}
	})

	t.Run("jie_jumps_on_zero_and_even_not_odd", func(t *testing.T) {
		prog, err := parseDay23Program(context.Background(), "jie a, +2\ninc b\ninc b\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		// a=0 (even): jumps over first inc b -> b=1
		if _, b, err := runDay23Program(context.Background(), prog, 0, 0); err != nil || b != 1 {
			t.Fatalf("a=0: got (b=%d, err=%v), want (1, nil)", b, err)
		}
		// a=4 (even): jumps over first inc b -> b=1
		if _, b, err := runDay23Program(context.Background(), prog, 4, 0); err != nil || b != 1 {
			t.Fatalf("a=4: got (b=%d, err=%v), want (1, nil)", b, err)
		}
		// a=3 (odd): falls through both inc b -> b=2
		if _, b, err := runDay23Program(context.Background(), prog, 3, 0); err != nil || b != 2 {
			t.Fatalf("a=3: got (b=%d, err=%v), want (2, nil)", b, err)
		}
	})

	t.Run("jio_jumps_only_on_one", func(t *testing.T) {
		prog, err := parseDay23Program(context.Background(), "jio a, +2\ninc b\ninc b\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		for _, initA := range []uint64{0, 2, 3, 5} {
			if _, b, err := runDay23Program(context.Background(), prog, initA, 0); err != nil || b != 2 {
				t.Fatalf("a=%d: got (b=%d, err=%v), want (2, nil)", initA, b, err)
			}
		}
		if _, b, err := runDay23Program(context.Background(), prog, 1, 0); err != nil || b != 1 {
			t.Fatalf("a=1: got (b=%d, err=%v), want (1, nil)", b, err)
		}
	})

	t.Run("jmp_positive_negative_and_exit_before_zero", func(t *testing.T) {
		prog, err := parseDay23Program(context.Background(), "jmp +2\ninc b\njmp -3\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		a, b, err := runDay23Program(context.Background(), prog, 7, 4)
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
		if a != 7 || b != 4 {
			t.Fatalf("got (a=%d, b=%d), want (7, 4)", a, b)
		}
	})

	t.Run("collatz_loop_all_six_instructions", func(t *testing.T) {
		input := "" +
			"inc a\n" +
			"inc a\n" +
			"tpl a\n" +
			"jio a, +8\n" +
			"inc b\n" +
			"jie a, +4\n" +
			"tpl a\n" +
			"inc a\n" +
			"jmp +2\n" +
			"hlf a\n" +
			"jmp -7\n"

		prog, err := parseDay23Program(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		a, b, err := runDay23Program(context.Background(), prog, 0, 0)
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
		if a != 1 || b != 8 {
			t.Fatalf("got (a=%d, b=%d), want (1, 8)", a, b)
		}

		got, err := solveDay23Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay23Part1 unexpected error: %v", err)
		}
		if got != "8" {
			t.Fatalf("solveDay23Part1 got %q, want %q", got, "8")
		}
	})

	t.Run("crlf_blank_lines_and_whitespace", func(t *testing.T) {
		input := "\r\n  inc b  \r\n\r\n  tpl b \r\n  jie  b ,  +2 \r\n inc b \r\n  inc b \r\n"
		got, err := solveDay23Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// b: 0 -> 1 -> 3 (odd, jie does not jump) -> 4 -> 5
		if got != "5" {
			t.Fatalf("got %q, want %q", got, "5")
		}
	})
}

func TestDay23Errors(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay23Part1(canceledCtx, "inc b\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from solveDay23Part1, got %v", err)
	}
	if _, _, err := runDay23Program(canceledCtx, []day23Inst{{op: day23OpInc, reg: day23RegB}}, 0, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled from runDay23Program, got %v", err)
	}

	t.Run("infinite_loop_respects_context_timeout", func(t *testing.T) {
		prog, err := parseDay23Program(context.Background(), "jmp +0\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		timeoutCtx, cancelTimeout := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancelTimeout()

		if _, _, err := runDay23Program(timeoutCtx, prog, 0, 0); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})

	t.Run("overflow_errors", func(t *testing.T) {
		tplProg, err := parseDay23Program(context.Background(), "tpl a\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, _, err := runDay23Program(context.Background(), tplProg, math.MaxUint64/3+1, 0); err == nil {
			t.Fatalf("expected overflow error for tpl")
		}

		incProg, err := parseDay23Program(context.Background(), "inc b\n")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, _, err := runDay23Program(context.Background(), incProg, 0, math.MaxUint64); err == nil {
			t.Fatalf("expected overflow error for inc")
		}
	})

	malformed := []struct {
		name  string
		input string
	}{
		{name: "empty", input: "   \n\r\n  "},
		{name: "unknown_opcode", input: "nop a\n"},
		{name: "invalid_register", input: "inc c\n"},
		{name: "missing_operand", input: "inc\n"},
		{name: "extra_operand", input: "inc a b\n"},
		{name: "missing_comma", input: "jie a +2\n"},
		{name: "extra_comma", input: "jio a, +2, +3\n"},
		{name: "extra_tokens_in_offset", input: "jie a, +2 extra\n"},
		{name: "non_integer_offset", input: "jmp abc\n"},
		{name: "non_integer_conditional_offset", input: "jio a, xyz\n"},
	}

	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for malformed input %s (%q), got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay23Part2(t *testing.T) {
	t.Run("initial_register_a_is_one", func(t *testing.T) {
		input := "jio a, +2\ninc b\ninc b\n"
		got1, err := solveDay23Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay23Part1 unexpected error: %v", err)
		}
		if got1 != "2" {
			t.Fatalf("solveDay23Part1 got %q, want %q", got1, "2")
		}

		got2, err := solveDay23Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay23Part2 unexpected error: %v", err)
		}
		if got2 != "1" {
			t.Fatalf("solveDay23Part2 got %q, want %q", got2, "1")
		}
	})

	t.Run("branching_collatz_program", func(t *testing.T) {
		input := "" +
			"jio a, +4\n" +
			"inc a\n" +
			"inc a\n" +
			"jmp +3\n" +
			"tpl a\n" +
			"jmp +1\n" +
			"jio a, +8\n" +
			"inc b\n" +
			"jie a, +4\n" +
			"tpl a\n" +
			"inc a\n" +
			"jmp +2\n" +
			"hlf a\n" +
			"jmp -7\n"

		got1, err := solveDay23Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay23Part1 unexpected error: %v", err)
		}
		if got1 != "1" {
			t.Fatalf("solveDay23Part1 got %q, want %q", got1, "1")
		}

		got2, err := solveDay23Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("solveDay23Part2 unexpected error: %v", err)
		}
		if got2 != "7" {
			t.Fatalf("solveDay23Part2 got %q, want %q", got2, "7")
		}
	})

	t.Run("errors", func(t *testing.T) {
		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := solveDay23Part2(canceledCtx, "inc b\n"); !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from solveDay23Part2, got %v", err)
		}
		if _, err := solveDay23Part2(context.Background(), "nop a\n"); err == nil {
			t.Fatalf("expected error for malformed input in solveDay23Part2, got nil")
		}
	})
}

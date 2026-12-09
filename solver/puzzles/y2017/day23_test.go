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

func lookupDay23Part2(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 23, 2) to be registered in default registry")
	}
	return fn
}

func TestDay23Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 23, Part: 2}
	lookupDay23Part2(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func buildDay23FullProgram(bInit, cOffset, step int64) string {
	return buildDay23CustomProgram(bInit, 100, 100000, cOffset, 2, 2, step, false, false)
}

func buildDay23CustomProgram(bInit, mulB, addB, cOffset, dInit, eInit, step int64, swapMulOrder, breakOuterLoop bool) string {
	lines := []string{
		"set b " + formatInt64(bInit),
		"set c b",
		"jnz a 2",
		"jnz 1 5",
		"mul b " + formatInt64(mulB),
		"sub b " + formatInt64(-addB),
		"set c b",
		"sub c " + formatInt64(-cOffset),
		"set f 1",
		"set d " + formatInt64(dInit),
		"set e " + formatInt64(eInit),
	}
	if swapMulOrder {
		lines = append(lines, "set g e", "mul g d")
	} else {
		lines = append(lines, "set g d", "mul g e")
	}
	lines = append(lines,
		"sub g b",
		"jnz g 2",
		"set f 0",
		"sub e -1",
		"set g e",
		"sub g b",
		"jnz g -8",
	)
	if breakOuterLoop {
		// No-op between inner and outer loop breaks the 15-instruction pattern
		// so only the 9-instruction inner-loop peephole can match.
		lines = append(lines,
			"sub g 0",
			"sub d -1",
			"set g d",
			"sub g b",
			"jnz g -14",
		)
	} else {
		lines = append(lines,
			"sub d -1",
			"set g d",
			"sub g b",
			"jnz g -13",
		)
	}
	lines = append(lines,
		"jnz f 2",
		"sub h -1",
		"set g b",
		"sub g c",
		"jnz g 2",
		"jnz 1 3",
		"sub b "+formatInt64(-step),
		"jnz 1 -23",
	)
	if breakOuterLoop {
		lines[len(lines)-1] = "jnz 1 -24"
	}

	out := ""
	for _, line := range lines {
		out += line + "\n"
	}
	return out
}

func formatInt64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func naiveCountComposites(start, end, step int64) int64 {
	var count int64
	for b := start; b <= end; b += step {
		isPrime := b >= 2
		for d := int64(2); d*d <= b; d++ {
			if b%d == 0 {
				isPrime = false
				break
			}
		}
		if !isPrime {
			count++
		}
	}
	return count
}

func TestDay23Part2MatchesUnoptimizedInterpreter(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "small_range_step_17",
			input: buildDay23CustomProgram(2, 10, 0, 34, 2, 2, 17, false, false),
		},
		{
			name:  "small_range_step_1",
			input: buildDay23CustomProgram(3, 1, 0, 22, 2, 2, 1, false, false),
		},
		{
			name:  "swapped_mul_order",
			input: buildDay23CustomProgram(3, 1, 0, 22, 2, 2, 1, true, false),
		},
		{
			name:  "non_two_initial_factors",
			input: buildDay23CustomProgram(4, 1, 0, 20, 3, 2, 1, false, false),
		},
		{
			name:  "inner_loop_peephole_only",
			input: buildDay23CustomProgram(3, 1, 0, 20, 2, 2, 1, false, true),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := parseDay23Program(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}

			wantRegs, _, err := runDay23(context.Background(), prog, 1, false)
			if err != nil {
				t.Fatalf("unoptimized run failed: %v", err)
			}

			gotRegs, _, err := runDay23(context.Background(), prog, 1, true)
			if err != nil {
				t.Fatalf("optimized run failed: %v", err)
			}

			if gotRegs != wantRegs {
				t.Fatalf("register mismatch: got h=%d (b=%d c=%d d=%d e=%d f=%d g=%d), want h=%d (b=%d c=%d d=%d e=%d f=%d g=%d)",
					gotRegs['h'], gotRegs['b'], gotRegs['c'], gotRegs['d'], gotRegs['e'], gotRegs['f'], gotRegs['g'],
					wantRegs['h'], wantRegs['b'], wantRegs['c'], wantRegs['d'], wantRegs['e'], wantRegs['f'], wantRegs['g'])
			}
		})
	}
}

func TestDay23Part2OptimizedRealisticScale(t *testing.T) {
	fn := lookupDay23Part2(t)

	tests := []struct {
		name  string
		bInit int64
		step  int64
	}{
		{name: "b_65_step_17", bInit: 65, step: 17},
		{name: "b_93_step_17", bInit: 93, step: 17},
		{name: "b_7_step_17", bInit: 7, step: 17},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start := tc.bInit*100 + 100000
			end := start + 17000
			input := buildDay23FullProgram(tc.bInit, 17000, tc.step)
			want := formatInt64(naiveCountComposites(start, end, tc.step))

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			got, err := fn(ctx, input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDay23Part2EdgeCases(t *testing.T) {
	fn := lookupDay23Part2(t)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "a_starts_at_1_arbitrary_program",
			input: "jnz a 2\njnz 1 2\nset h 42\n",
			want:  "42",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\nset b 9\r\nset c b\r\n\r\nset f 1\r\nset d 2\r\nset e 2\r\nset g d\r\nmul g e\r\nsub g b\r\njnz g 2\r\nset f 0\r\nsub e -1\r\nset g e\r\nsub g b\r\njnz g -8\r\nsub d -1\r\nset g d\r\nsub g b\r\njnz g -13\r\njnz f 2\r\nsub h -1\r\n",
			want:  "1",
		},
		{
			name:  "single_iteration_prime",
			input: buildDay23CustomProgram(7, 1, 0, 0, 2, 2, 17, false, false),
			want:  "0",
		},
		{
			name:  "single_iteration_composite",
			input: buildDay23CustomProgram(9, 1, 0, 0, 2, 2, 17, false, false),
			want:  "1",
		},
		{
			name:  "negative_h_result",
			input: "set h -5\nsub h 2\n",
			want:  "-7",
		},
		{
			name: "uppercase_registers_and_register_flag_val",
			input: "set Z 0\n" +
				"set B 9\n" +
				"set F 1\n" +
				"set D 2\n" +
				"set E 2\n" +
				"set G D\n" +
				"mul G E\n" +
				"sub G B\n" +
				"jnz G 2\n" +
				"set F Z\n" +
				"sub E -1\n" +
				"set G E\n" +
				"sub G B\n" +
				"jnz G -8\n" +
				"sub D -1\n" +
				"set G D\n" +
				"sub G B\n" +
				"jnz G -13\n" +
				"jnz F 2\n" +
				"set h 1\n",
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

	t.Run("non_optimizable_infinite_loop_b_eq_2_respects_timeout", func(t *testing.T) {
		infinite := "set b 2\nset f 1\nset d 2\nset e 2\nset g d\nmul g e\nsub g b\njnz g 2\nset f 0\nsub e -1\nset g e\nsub g b\njnz g -8\nsub d -1\nset g d\nsub g b\njnz g -13\n"
		timeoutCtx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := fn(timeoutCtx, infinite)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
		}
	})
}

func TestDay23Part2InvalidInputs(t *testing.T) {
	fn := lookupDay23Part2(t)

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_opcode_jgz", input: "jgz a 1\n"},
		{name: "set_non_register_target", input: "set 1 2\n"},
		{name: "infinite_self_jump_literal", input: "jnz 1 0\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay23Part2CanceledContext(t *testing.T) {
	fn := lookupDay23Part2(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "set h 1\n")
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

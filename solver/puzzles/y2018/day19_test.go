package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleInput = "" +
	"#ip 0\n" +
	"seti 5 0 1\n" +
	"seti 6 0 2\n" +
	"addi 0 1 0\n" +
	"addr 1 2 3\n" +
	"setr 1 0 0\n" +
	"seti 8 0 4\n" +
	"seti 9 0 5\n"

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Sample(t *testing.T) {
	got, err := solveDay19Part1(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("solveDay19Part1(sample) = %q, want %q", got, "6")
	}

	prog, err := parseDay19Input(day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	regs, err := runDay19(context.Background(), prog, 0)
	if err != nil {
		t.Fatalf("unexpected runDay19 error: %v", err)
	}
	wantRegs := day19Regs{6, 5, 6, 0, 0, 9}
	if regs != wantRegs {
		t.Fatalf("runDay19(sample) final regs = %v, want %v", regs, wantRegs)
	}
}

func TestDay19Part1AllOpcodes(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		wantRegs day19Regs
	}{
		{
			name: "addr_and_addi",
			program: strings.Join([]string{
				"#ip 5",
				"seti 10 0 1",
				"seti 7 0 2",
				"addr 1 2 0",
				"addi 1 -3 3",
			}, "\n"),
			wantRegs: day19Regs{17, 10, 7, 7, 0, 3},
		},
		{
			name: "mulr_and_muli",
			program: strings.Join([]string{
				"#ip 5",
				"seti 6 0 1",
				"seti 7 0 2",
				"mulr 1 2 0",
				"muli 1 -4 3",
			}, "\n"),
			wantRegs: day19Regs{42, 6, 7, -24, 0, 3},
		},
		{
			name: "banr_bani_borr_bori",
			program: strings.Join([]string{
				"#ip 5",
				"seti 12 0 1",
				"seti 10 0 2",
				"banr 1 2 0",
				"bani 1 6 3",
				"borr 1 2 4",
				"bori 2 5 2",
			}, "\n"),
			wantRegs: day19Regs{8, 12, 15, 4, 14, 5},
		},
		{
			name: "setr_and_seti_ignore_operand_b",
			program: strings.Join([]string{
				"#ip 5",
				"seti 42 99 1",
				"setr 1 -50 0",
				"seti -7 12345 2",
			}, "\n"),
			wantRegs: day19Regs{42, 42, -7, 0, 0, 2},
		},
		{
			name: "comparisons_true_and_false",
			program: strings.Join([]string{
				"#ip 5",
				"seti 5 0 1",
				"seti 3 0 2",
				"gtir 6 1 0", // 6 > 5 -> 1
				"gtir 5 1 3", // 5 > 5 -> 0
				"gtri 1 4 4", // 5 > 4 -> 1
				"gtri 2 4 2", // 3 > 4 -> 0
				"seti 3 0 2",
				"gtrr 1 2 3", // 5 > 3 -> 1
				"gtrr 2 1 3", // 3 > 5 -> 0
				"eqir 5 1 0", // 5 == 5 -> 1
				"eqir 4 1 0", // 4 == 5 -> 0
				"eqri 1 5 3", // 5 == 5 -> 1
				"eqri 1 6 3", // 5 == 6 -> 0
				"eqrr 1 1 4", // 5 == 5 -> 1
				"eqrr 1 2 0", // 5 == 3 -> 0
			}, "\n"),
			wantRegs: day19Regs{0, 5, 3, 0, 1, 14},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := parseDay19Input(tc.program)
			if err != nil {
				t.Fatalf("parseDay19Input failed: %v", err)
			}
			got, err := runDay19(context.Background(), prog, 0)
			if err != nil {
				t.Fatalf("runDay19 failed: %v", err)
			}
			if got != tc.wantRegs {
				t.Fatalf("got regs %v, want %v", got, tc.wantRegs)
			}
		})
	}
}

func TestDay19Part1NonZeroIPAndLoops(t *testing.T) {
	t.Run("non_zero_ip_binding", func(t *testing.T) {
		input := strings.Join([]string{
			"#ip 3",
			"seti 10 0 0",
			"addr 3 0 0", // ip=1 -> r0 = 1 + 10 = 11
			"addi 3 1 3", // ip=2 -> r3 = 3, next ip = 4 (skips next)
			"seti 999 0 0",
			"addi 0 5 0", // ip=4 -> r0 = 16
		}, "\n")
		got, err := solveDay19Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "16" {
			t.Fatalf("got %q, want %q", got, "16")
		}
	})

	t.Run("halt_via_negative_ip_jump", func(t *testing.T) {
		input := strings.Join([]string{
			"#ip 0",
			"seti 42 0 1",
			"seti -2 0 0", // ip = -2 + 1 = -1 -> halts immediately
			"seti 99 0 1",
		}, "\n")
		prog, err := parseDay19Input(input)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		regs, err := runDay19(context.Background(), prog, 0)
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
		want := day19Regs{-2, 42, 0, 0, 0, 0}
		if regs != want {
			t.Fatalf("got regs %v, want %v", regs, want)
		}
	})

	t.Run("nested_divisor_sum_loop", func(t *testing.T) {
		makeProgram := func(target string) string {
			return strings.Join([]string{
				"#ip 4",
				"seti " + target + " 0 5",
				"seti 1 0 1",
				"seti 1 0 2",
				"mulr 1 2 3",
				"eqrr 3 5 3",
				"addr 3 4 4",
				"addi 4 1 4",
				"addr 1 0 0",
				"addi 2 1 2",
				"gtrr 2 5 3",
				"addr 4 3 4",
				"seti 2 0 4",
				"addi 1 1 1",
				"gtrr 1 5 3",
				"addr 3 4 4",
				"seti 1 0 4",
			}, "\n")
		}

		for _, tc := range []struct {
			target string
			want   string
		}{
			{target: "12", want: "28"},
			{target: "60", want: "168"},
		} {
			got, err := solveDay19Part1(context.Background(), makeProgram(tc.target))
			if err != nil {
				t.Fatalf("target=%s unexpected error: %v", tc.target, err)
			}
			if got != tc.want {
				t.Fatalf("target=%s got %q, want %q", tc.target, got, tc.want)
			}
		}
	})
}

func TestDay19Part1EdgeCases(t *testing.T) {
	t.Run("crlf_blank_lines_and_whitespace", func(t *testing.T) {
		input := "\r\n  #ip   0 \r\n\r\n" +
			"\tseti\t5\t0\t1\r\n" +
			"  seti  6   0   2  \r\n" +
			"\r\n" +
			"addi 0 1 0\r\n" +
			"addr 1 2 3\r\n" +
			"setr 1 0 0\r\n" +
			"seti 8 0 4\r\n" +
			"seti 9 0 5\r\n\r\n"
		got, err := solveDay19Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("negative_immediates", func(t *testing.T) {
		input := strings.Join([]string{
			"#ip 5",
			"seti -10 0 1",
			"addi 1 -5 1",  // -15
			"muli 1 -2 1",  // 30
			"gtir -1 1 2",  // -1 > 30 -> 0
			"gtri 1 -1 3",  // 30 > -1 -> 1
			"eqir 30 1 4",  // 30 == 30 -> 1
			"eqri 1 -15 0", // 30 == -15 -> 0
			"addr 0 1 0",
		}, "\n")
		got, err := solveDay19Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "30" {
			t.Fatalf("got %q, want %q", got, "30")
		}
	})
}

func TestDay19Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_ip_directive", input: "seti 5 0 1\n"},
		{name: "duplicate_ip_directive", input: "#ip 0\n#ip 1\nseti 5 0 1\n"},
		{name: "ip_directive_after_instruction", input: "#ip 0\nseti 5 0 1\n#ip 1\n"},
		{name: "ip_negative", input: "#ip -1\nseti 5 0 1\n"},
		{name: "ip_too_large", input: "#ip 6\nseti 5 0 1\n"},
		{name: "ip_non_int", input: "#ip x\nseti 5 0 1\n"},
		{name: "ip_missing_register", input: "#ip\nseti 5 0 1\n"},
		{name: "ip_extra_tokens", input: "#ip 0 1\nseti 5 0 1\n"},
		{name: "no_instructions", input: "#ip 0\n\n"},
		{name: "unknown_opcode", input: "#ip 0\njump 0 0 0\n"},
		{name: "too_few_tokens", input: "#ip 0\nseti 5 0\n"},
		{name: "too_many_tokens", input: "#ip 0\nseti 5 0 1 2\n"},
		{name: "non_int_operand_a", input: "#ip 0\nseti x 0 1\n"},
		{name: "non_int_operand_b", input: "#ip 0\naddi 0 x 1\n"},
		{name: "non_int_operand_c", input: "#ip 0\nseti 5 0 x\n"},
		{name: "out_of_range_c_negative", input: "#ip 0\nseti 5 0 -1\n"},
		{name: "out_of_range_c_high", input: "#ip 0\nseti 5 0 6\n"},
		{name: "out_of_range_a_reg_addr", input: "#ip 0\naddr 6 0 1\n"},
		{name: "out_of_range_a_reg_addi", input: "#ip 0\naddi -1 1 1\n"},
		{name: "out_of_range_a_reg_setr", input: "#ip 0\nsetr 6 0 1\n"},
		{name: "out_of_range_a_reg_gtri", input: "#ip 0\ngtri 6 0 1\n"},
		{name: "out_of_range_a_reg_eqri", input: "#ip 0\neqri -1 0 1\n"},
		{name: "out_of_range_b_reg_addr", input: "#ip 0\naddr 0 6 1\n"},
		{name: "out_of_range_b_reg_mulr", input: "#ip 0\nmulr 0 -1 1\n"},
		{name: "out_of_range_b_reg_gtir", input: "#ip 0\ngtir 10 6 1\n"},
		{name: "out_of_range_b_reg_eqir", input: "#ip 0\neqir 10 -1 1\n"},
		{name: "out_of_range_b_reg_gtrr", input: "#ip 0\ngtrr 0 6 1\n"},
		{name: "out_of_range_b_reg_eqrr", input: "#ip 0\neqrr 0 6 1\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay19Part1ContextCanceled(t *testing.T) {
	t.Run("pre_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part1(ctx, day19SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay19Part1(ctx, "#ip 0\nseti -1 0 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

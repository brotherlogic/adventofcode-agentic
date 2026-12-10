package y2018

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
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

func day19TestSumDivisors(n int) int {
	sum := 0
	for d := 1; d <= n/d; d++ {
		if n%d == 0 {
			sum += d
			if other := n / d; other != d {
				sum += other
			}
		}
	}
	return sum
}

type day19SyntheticLoopCfg struct {
	ipReg      int
	outerReg   int
	innerReg   int
	tmpReg     int
	targetReg  int
	accReg     int
	swapMulr   bool
	swapEqrr   bool
	swapAddrIP bool
	addInner   bool
	swapAccAdd bool
	useAddiJmp bool
	ignoredB   int
	k1         int
	k2         int
}

func buildDay19FullProgram(cfg day19SyntheticLoopCfg) string {
	p := cfg.ipReg
	a := cfg.outerReg
	b := cfg.innerReg
	c := cfg.tmpReg
	n := cfg.targetReg
	r0 := cfg.accReg
	ign := cfg.ignoredB

	mulrOp := fmt.Sprintf("mulr %d %d %d", a, b, c)
	if cfg.swapMulr {
		mulrOp = fmt.Sprintf("mulr %d %d %d", b, a, c)
	}
	eqrrOp := fmt.Sprintf("eqrr %d %d %d", c, n, c)
	if cfg.swapEqrr {
		eqrrOp = fmt.Sprintf("eqrr %d %d %d", n, c, c)
	}
	addrIP := fmt.Sprintf("addr %d %d %d", c, p, p)
	if cfg.swapAddrIP {
		addrIP = fmt.Sprintf("addr %d %d %d", p, c, p)
	}
	jmpSkip := fmt.Sprintf("addi %d 1 %d", p, p)
	if !cfg.useAddiJmp {
		jmpSkip = fmt.Sprintf("seti 7 %d %d", ign, p)
	}
	addReg := a
	if cfg.addInner {
		addReg = b
	}
	accOp := fmt.Sprintf("addr %d %d %d", addReg, r0, r0)
	if cfg.swapAccAdd {
		accOp = fmt.Sprintf("addr %d %d %d", r0, addReg, r0)
	}
	jmpInner := fmt.Sprintf("seti 2 %d %d", ign, p)
	jmpOuter := fmt.Sprintf("seti 1 %d %d", ign, p)
	if cfg.useAddiJmp {
		jmpInner = fmt.Sprintf("addi %d -9 %d", p, p)
		jmpOuter = fmt.Sprintf("addi %d -14 %d", p, p)
	}

	lines := []string{
		fmt.Sprintf("#ip %d", p),
		fmt.Sprintf("addi %d 16 %d", p, p),            // 0 -> 17
		fmt.Sprintf("seti 1 %d %d", ign, a),           // 1
		fmt.Sprintf("seti 1 %d %d", ign, b),           // 2
		mulrOp,                                        // 3
		eqrrOp,                                        // 4
		addrIP,                                        // 5
		jmpSkip,                                       // 6
		accOp,                                         // 7
		fmt.Sprintf("addi %d 1 %d", b, b),             // 8
		fmt.Sprintf("gtrr %d %d %d", b, n, c),         // 9
		addrIP,                                        // 10
		jmpInner,                                      // 11
		fmt.Sprintf("addi %d 1 %d", a, a),             // 12
		fmt.Sprintf("gtrr %d %d %d", a, n, c),         // 13
		addrIP,                                        // 14
		jmpOuter,                                      // 15
		fmt.Sprintf("mulr %d %d %d", p, p, p),         // 16: halt
		fmt.Sprintf("addi %d 2 %d", n, n),             // 17: n = 2
		fmt.Sprintf("mulr %d %d %d", n, n, n),         // 18: n = 4
		fmt.Sprintf("mulr %d %d %d", p, n, n),         // 19: n = 76
		fmt.Sprintf("muli %d 11 %d", n, n),            // 20: n = 836
		fmt.Sprintf("addi %d %d %d", c, cfg.k1, c),    // 21
		fmt.Sprintf("mulr %d %d %d", c, p, c),         // 22: 22*k1
		fmt.Sprintf("addi %d %d %d", c, cfg.k2, c),    // 23
		fmt.Sprintf("addr %d %d %d", n, c, n),         // 24: N1 = 836 + 22*k1 + k2
		fmt.Sprintf("addr %d %d %d", p, r0, p),        // 25: if r0==1 skip 26
		fmt.Sprintf("seti 0 %d %d", ign, p),           // 26 -> 1
		fmt.Sprintf("setr %d %d %d", p, ign, c),       // 27: c = 27
		fmt.Sprintf("mulr %d %d %d", c, p, c),         // 28: c = 756
		fmt.Sprintf("addr %d %d %d", p, c, c),         // 29: c = 785
		fmt.Sprintf("mulr %d %d %d", p, c, c),         // 30: c = 23550
		fmt.Sprintf("muli %d 14 %d", c, c),            // 31: c = 329700
		fmt.Sprintf("mulr %d %d %d", c, p, c),         // 32: c = 10550400
		fmt.Sprintf("addr %d %d %d", n, c, n),         // 33: N2 = N1 + 10550400
		fmt.Sprintf("seti 0 %d %d", ign, r0),          // 34: r0 = 0
		fmt.Sprintf("seti 0 %d %d", ign, p),           // 35 -> 1
	}
	return strings.Join(lines, "\n")
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part2Sample(t *testing.T) {
	got, err := solveDay19Part2(context.Background(), day19SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("solveDay19Part2(sample) = %q, want %q", got, "6")
	}

	branchProg := strings.Join([]string{
		"#ip 5",
		"addr 5 0 5",  // ip=0 -> if r0==0 next ip=1; if r0==1 next ip=2
		"seti 3 0 5",  // ip=1 -> Part 1 jumps to ip=4
		"seti 99 0 0", // ip=2 -> Part 2 sets r0=99
		"seti 10 0 5", // ip=3 -> Part 2 halts
		"seti 42 0 0", // ip=4 -> Part 1 sets r0=42 and halts
	}, "\n")

	p1, err := solveDay19Part1(context.Background(), branchProg)
	if err != nil {
		t.Fatalf("Part 1 unexpected error: %v", err)
	}
	p2, err := solveDay19Part2(context.Background(), branchProg)
	if err != nil {
		t.Fatalf("Part 2 unexpected error: %v", err)
	}
	if p1 != "42" || p2 != "99" {
		t.Fatalf("got p1=%q p2=%q, want p1=42 p2=99", p1, p2)
	}
}

func TestDay19Part2LargeDivisorSumProgram(t *testing.T) {
	configs := []struct {
		name string
		cfg  day19SyntheticLoopCfg
	}{
		{
			name: "standard_ip4",
			cfg: day19SyntheticLoopCfg{
				ipReg: 4, outerReg: 1, innerReg: 2, tmpReg: 3, targetReg: 5, accReg: 0,
				k1: 1, k2: 1,
			},
		},
		{
			name: "permuted_ip2_swapped_operands_add_inner",
			cfg: day19SyntheticLoopCfg{
				ipReg: 2, outerReg: 3, innerReg: 5, tmpReg: 1, targetReg: 4, accReg: 0,
				swapMulr: true, swapEqrr: true, swapAddrIP: true, addInner: true,
				swapAccAdd: true, useAddiJmp: true, ignoredB: 99,
				k1: 3, k2: 7,
			},
		},
	}

	for _, tc := range configs {
		t.Run(tc.name, func(t *testing.T) {
			program := buildDay19FullProgram(tc.cfg)
			n1 := 836 + 22*tc.cfg.k1 + tc.cfg.k2
			n2 := n1 + 10550400

			start := time.Now()
			got1, err := solveDay19Part1(context.Background(), program)
			if err != nil {
				t.Fatalf("Part 1 error: %v", err)
			}
			got2, err := solveDay19Part2(context.Background(), program)
			if err != nil {
				t.Fatalf("Part 2 error: %v", err)
			}
			elapsed := time.Since(start)
			if elapsed > 200*time.Millisecond {
				t.Fatalf("expected fast execution, took %v", elapsed)
			}

			want1 := strconv.Itoa(day19TestSumDivisors(n1))
			want2 := strconv.Itoa(day19TestSumDivisors(n2))
			if got1 != want1 {
				t.Fatalf("Part 1 got %q, want %q (n1=%d)", got1, want1, n1)
			}
			if got2 != want2 {
				t.Fatalf("Part 2 got %q, want %q (n2=%d)", got2, want2, n2)
			}
		})
	}
}

func TestDay19LoopOptimizationEquivalence(t *testing.T) {
	makeSimpleOuterProgram := func(target int, addInner bool, useAddiJmp bool) string {
		jmpSkip := "seti 7 7 4"
		jmpInner := "seti 2 8 4"
		jmpOuter := "seti 1 9 4"
		if useAddiJmp {
			jmpSkip = "addi 4 1 4"
			jmpInner = "addi 4 -9 4"
			jmpOuter = "addi 4 -14 4"
		}
		accOp := "addr 1 0 0"
		if addInner {
			accOp = "addr 0 2 0"
		}
		return strings.Join([]string{
			"#ip 4",
			fmt.Sprintf("seti %d 3 5", target), // 0: target = N
			"seti 1 4 1",                        // 1: outer = 1 (loop start = 1)
			"seti 1 5 2",                        // 2: inner = 1
			"mulr 2 1 3",                        // 3
			"eqrr 5 3 3",                        // 4
			"addr 4 3 4",                        // 5
			jmpSkip,                             // 6 -> 8
			accOp,                               // 7
			"addi 2 1 2",                        // 8
			"gtrr 2 5 3",                        // 9
			"addr 3 4 4",                        // 10
			jmpInner,                            // 11 -> 3
			"addi 1 1 1",                        // 12
			"gtrr 1 5 3",                        // 13
			"addr 3 4 4",                        // 14
			jmpOuter,                            // 15 -> 2
			"addi 0 7 0",                        // 16: post-loop instruction
		}, "\n")
	}

	targets := []int{0, 1, 2, 3, 4, 6, 12, 16, 25, 36, 60}
	for _, addInner := range []bool{false, true} {
		for _, useAddiJmp := range []bool{false, true} {
			for _, target := range targets {
				input := makeSimpleOuterProgram(target, addInner, useAddiJmp)
				prog, err := parseDay19Input(input)
				if err != nil {
					t.Fatalf("parse error: %v", err)
				}
				for _, initialR0 := range []int{0, 1} {
					want, err := runDay19Exec(context.Background(), prog, initialR0, false)
					if err != nil {
						t.Fatalf("unoptimized error (target=%d): %v", target, err)
					}
					got, err := runDay19Exec(context.Background(), prog, initialR0, true)
					if err != nil {
						t.Fatalf("optimized error (target=%d): %v", target, err)
					}
					if got != want {
						t.Fatalf("mismatch (target=%d addInner=%v useAddiJmp=%v r0=%d): got=%v want=%v",
							target, addInner, useAddiJmp, initialR0, got, want)
					}
				}
			}
		}
	}
}

func TestDay19InnerLoopFallback(t *testing.T) {
	// Outer loop starts at 2 (so 15-instruction outer-loop matcher does NOT match),
	// while inner loop at ip=3..11 DOES match the 9-instruction inner-loop matcher.
	makeInnerOnlyProgram := func(target int, addInner bool) string {
		accOp := "addr 1 0 0"
		if addInner {
			accOp = "addr 0 2 0"
		}
		return strings.Join([]string{
			"#ip 4",
			fmt.Sprintf("seti %d 0 5", target), // 0
			"seti 2 0 1",                        // 1: outer = 2 (breaks outer matcher)
			"seti 1 0 2",                        // 2: inner = 1
			"mulr 1 2 3",                        // 3: inner loop start
			"eqrr 3 5 3",                        // 4
			"addr 3 4 4",                        // 5
			"addi 4 1 4",                        // 6
			accOp,                               // 7
			"addi 2 1 2",                        // 8
			"gtrr 2 5 3",                        // 9
			"addr 3 4 4",                        // 10
			"seti 2 0 4",                        // 11 -> 3
			"addi 1 1 1",                        // 12
			"gtrr 1 5 3",                        // 13
			"addr 3 4 4",                        // 14
			"seti 1 0 4",                        // 15 -> 2
		}, "\n")
	}

	for _, addInner := range []bool{false, true} {
		for _, target := range []int{0, 1, 2, 12, 36} {
			prog, err := parseDay19Input(makeInnerOnlyProgram(target, addInner))
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			want, err := runDay19Exec(context.Background(), prog, 1, false)
			if err != nil {
				t.Fatalf("unoptimized error: %v", err)
			}
			got, err := runDay19Exec(context.Background(), prog, 1, true)
			if err != nil {
				t.Fatalf("optimized error: %v", err)
			}
			if got != want {
				t.Fatalf("inner fallback mismatch (target=%d addInner=%v): got=%v want=%v", target, addInner, got, want)
			}
		}
	}

	// Verify larger target completes quickly using inner-loop fallback.
	prog, err := parseDay19Input(makeInnerOnlyProgram(50000, false))
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	start := time.Now()
	regs, err := runDay19(context.Background(), prog, 0)
	if err != nil {
		t.Fatalf("runDay19 error: %v", err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("inner loop fallback too slow: %v", time.Since(start))
	}
	// Outer starts at 2, so divisor 1 is excluded: sumDivisors(50000) - 1.
	wantR0 := day19TestSumDivisors(50000) - 1
	if regs[0] != wantR0 {
		t.Fatalf("got r0=%d, want %d", regs[0], wantR0)
	}
}

func TestDay19Part2EdgeCases(t *testing.T) {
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
		got, err := solveDay19Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("non_positive_target_does_not_misfire", func(t *testing.T) {
		for _, target := range []int{-5, 0} {
			input := strings.Join([]string{
				"#ip 4",
				fmt.Sprintf("seti %d 0 5", target),
				"seti 1 0 1",
				"seti 1 0 2",
				"mulr 1 2 3",
				"eqrr 3 5 3",
				"addr 3 4 4",
				"addi 4 1 4",
				"addr 1 0 0",
				"addi 2 1 2",
				"gtrr 2 5 3",
				"addr 3 4 4",
				"seti 2 0 4",
				"addi 1 1 1",
				"gtrr 1 5 3",
				"addr 3 4 4",
				"seti 1 0 4",
			}, "\n")
			prog, err := parseDay19Input(input)
			if err != nil {
				t.Fatalf("parse error: %v", err)
			}
			want, err := runDay19Exec(context.Background(), prog, 1, false)
			if err != nil {
				t.Fatalf("unoptimized error: %v", err)
			}
			got, err := runDay19Exec(context.Background(), prog, 1, true)
			if err != nil {
				t.Fatalf("optimized error: %v", err)
			}
			if got != want {
				t.Fatalf("target=%d mismatch: got=%v want=%v", target, got, want)
			}
		}
	})
}

func TestDay19Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing_ip_directive", input: "seti 5 0 1\n"},
		{name: "unknown_opcode", input: "#ip 0\njump 0 0 0\n"},
		{name: "out_of_range_reg", input: "#ip 0\nseti 5 0 6\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay19Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input %q, got nil", tc.name, tc.input)
			}
		})
	}
}

func TestDay19Part2ContextCanceled(t *testing.T) {
	t.Run("pre_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay19Part2(ctx, day19SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("infinite_loop_timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := solveDay19Part2(ctx, "#ip 0\nseti -1 0 0\n")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", err)
		}
	})
}

package y2018

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay21Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 21, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 21, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func computeExpectedDay21FirstHash(seed int) int {
	r4 := 65536
	r5 := seed
	for {
		r5 = (((r5 + (r4 & 255)) & 0xffffff) * 65899) & 0xffffff
		if r4 < 256 {
			return r5
		}
		r4 /= 256
	}
}

func TestDay21Part1SyntheticActivationSystem(t *testing.T) {
	const seed = 123456
	program := "" +
		"#ip 2\n" +
		"seti 123 0 5\n" +
		"bani 5 456 5\n" +
		"eqri 5 72 5\n" +
		"addr 5 2 2\n" +
		"seti 0 0 2\n" +
		"seti 0 0 5\n" +
		"bori 5 65536 4\n" +
		"seti 123456 0 5\n" +
		"bani 4 255 3\n" +
		"addr 5 3 5\n" +
		"bani 5 16777215 5\n" +
		"muli 5 65899 5\n" +
		"bani 5 16777215 5\n" +
		"gtir 256 4 3\n" +
		"addr 3 2 2\n" +
		"addi 2 1 2\n" +
		"seti 27 0 2\n" +
		"seti 0 0 3\n" +
		"addi 3 1 1\n" +
		"muli 1 256 1\n" +
		"gtrr 1 4 1\n" +
		"addr 1 2 2\n" +
		"addi 2 1 2\n" +
		"seti 25 0 2\n" +
		"addi 3 1 3\n" +
		"seti 17 0 2\n" +
		"setr 3 0 4\n" +
		"seti 7 0 2\n" +
		"eqrr 5 0 3\n" +
		"addr 3 2 2\n" +
		"seti 5 0 2\n"

	want := computeExpectedDay21FirstHash(seed)
	got, err := solveDay21Part1(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.Itoa(want) {
		t.Fatalf("got %q, want %q", got, strconv.Itoa(want))
	}

	// Verify with the concrete Day 19 VM that the returned register 0 halts cleanly.
	prog, err := parseDay21Input(program)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	r0, err := strconv.Atoi(got)
	if err != nil {
		t.Fatalf("invalid numeric answer %q: %v", got, err)
	}
	regs, err := runDay19Exec(context.Background(), prog, r0, false)
	if err != nil {
		t.Fatalf("concrete VM execution failed for r0=%d: %v", r0, err)
	}
	if regs[0] != r0 || regs[5] != want {
		t.Fatalf("unexpected final registers %v (expected r0=%d, r5=%d)", regs, r0, want)
	}
}

func TestDay21Part1PermutedRegistersAndReversedEqrr(t *testing.T) {
	// Uses #ip 4, hash in r1, temp in r2, and reversed eqrr 0 1 2.
	const seed = 777
	program := "" +
		"#ip 4\n" +
		"seti 0 0 1\n" +
		"bori 1 65536 3\n" +
		"seti 777 0 1\n" +
		"bani 3 255 2\n" +
		"addr 1 2 1\n" +
		"bani 1 16777215 1\n" +
		"muli 1 65899 1\n" +
		"bani 1 16777215 1\n" +
		"gtir 256 3 2\n" +
		"addr 2 4 4\n" +
		"addi 4 1 4\n" +
		"seti 22 0 4\n" +
		"seti 0 0 2\n" +
		"addi 2 1 5\n" +
		"muli 5 256 5\n" +
		"gtrr 5 3 5\n" +
		"addr 5 4 4\n" +
		"addi 4 1 4\n" +
		"seti 20 0 4\n" +
		"addi 2 1 2\n" +
		"seti 12 0 4\n" +
		"setr 2 0 3\n" +
		"seti 2 0 4\n" +
		"eqrr 0 1 2\n" +
		"addr 2 4 4\n" +
		"seti 0 0 4\n"

	want := computeExpectedDay21FirstHash(seed)
	got, err := solveDay21Part1(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.Itoa(want) {
		t.Fatalf("got %q, want %q", got, strconv.Itoa(want))
	}
}

func TestDay21Part1BranchingAndTieBreaking(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "fewest_instructions_beats_smaller_r0",
			input: "" +
				"#ip 5\n" +
				"seti 99 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 5 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 5 0 5\n",
			want: "99",
		},
		{
			name: "tie_breaking_equal_steps_r0_eq_7_vs_others",
			input: "" +
				"#ip 5\n" +
				"seti 7 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 99 0 5\n" +
				"seti 99 0 5\n",
			want: "0",
		},
		{
			name: "tie_breaking_equal_steps_r0_eq_0_vs_others",
			input: "" +
				"#ip 5\n" +
				"seti 0 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 99 0 5\n" +
				"seti 99 0 5\n",
			want: "0",
		},
		{
			name: "non_halting_first_eqrr_branch_falls_through_to_second",
			input: "" +
				"#ip 5\n" +
				"seti 11 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 3 0 5\n" +
				"seti 22 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 4 0 5\n",
			want: "22",
		},
		{
			name: "negative_eqrr_candidate_ignored",
			input: "" +
				"#ip 5\n" +
				"seti -5 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 12 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 4 0 5\n",
			want: "12",
		},
		{
			name: "r0_copied_via_setr_addi_bori_muli",
			input: "" +
				"#ip 5\n" +
				"setr 0 0 1\n" +
				"addi 1 0 2\n" +
				"bori 2 0 3\n" +
				"muli 3 1 4\n" +
				"seti 37 0 1\n" +
				"eqrr 4 1 2\n" +
				"addr 2 5 5\n" +
				"seti 0 0 5\n",
			want: "37",
		},
		{
			name: "direct_eqri_on_r0",
			input: "" +
				"#ip 5\n" +
				"eqri 0 19 2\n" +
				"addr 2 5 5\n" +
				"seti 0 0 5\n",
			want: "19",
		},
		{
			name: "direct_eqir_on_r0",
			input: "" +
				"#ip 5\n" +
				"eqir 23 0 2\n" +
				"addr 2 5 5\n" +
				"seti 0 0 5\n",
			want: "23",
		},
		{
			name: "independent_of_r0_with_ip_on_reg_0",
			input: "" +
				"#ip 0\n" +
				"seti 5 0 1\n" +
				"seti 6 0 2\n" +
				"addr 1 2 3\n",
			want: "0",
		},
		{
			name: "direct_jump_using_r0_setr",
			input: "" +
				"#ip 5\n" +
				"setr 0 0 5\n" +
				"seti 0 0 5\n" +
				"seti 0 0 5\n",
			want: "2",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n#ip 5\r\n\r\n" +
				"seti 14 0 1\r\n" +
				"eqrr 1 0 2\r\n" +
				"addr 2 5 5\r\n" +
				"seti 0 0 5\r\n\r\n",
			want: "14",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay21Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay21Part1Errors(t *testing.T) {
	t.Run("empty_input", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "   \n\t "); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("missing_ip", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "seti 1 0 0\n"); err == nil {
			t.Fatalf("expected error for missing #ip")
		}
	})

	t.Run("invalid_opcode", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "#ip 1\nnoop 0 0 0\n"); err == nil {
			t.Fatalf("expected error for invalid opcode")
		}
	})

	t.Run("out_of_range_register", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "#ip 1\nseti 1 0 6\n"); err == nil {
			t.Fatalf("expected error for out-of-range register")
		}
	})

	t.Run("failing_bitwise_and_loop_never_halts", func(t *testing.T) {
		program := "" +
			"#ip 2\n" +
			"seti 123 0 5\n" +
			"bani 5 456 5\n" +
			"eqri 5 999 5\n" +
			"addr 5 2 2\n" +
			"seti 0 0 2\n"
		_, err := solveDay21Part1(context.Background(), program)
		if err == nil {
			t.Fatalf("expected error for non-halting program")
		}
		if !strings.Contains(err.Error(), "never halts") {
			t.Fatalf("expected never-halts error, got: %v", err)
		}
	})

	t.Run("unsupported_symbolic_op_on_r0", func(t *testing.T) {
		program := "" +
			"#ip 5\n" +
			"addi 0 1 1\n"
		_, err := solveDay21Part1(context.Background(), program)
		if err == nil {
			t.Fatalf("expected error for unsupported symbolic operation on r0")
		}
		if !strings.Contains(err.Error(), "unsupported") {
			t.Fatalf("expected unsupported error, got: %v", err)
		}
	})

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay21Part1(ctx, "#ip 5\nseti 1 0 1\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", err)
		}
	})
}

func TestDay21Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 21, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 21, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func computeExpectedDay21LastUniqueHash(seed int) int {
	seen := make(map[int]struct{})
	lastUnique := 0
	r5 := 0
	for {
		r4 := r5 | 65536
		r5 = seed
		for {
			r5 = (((r5 + (r4 & 255)) & 0xffffff) * 65899) & 0xffffff
			if r4 < 256 {
				break
			}
			r4 /= 256
		}
		if _, dup := seen[r5]; dup {
			return lastUnique
		}
		seen[r5] = struct{}{}
		lastUnique = r5
	}
}

func TestDay21Part2SyntheticActivationSystem(t *testing.T) {
	const seed = 123456
	program := "" +
		"#ip 2\n" +
		"seti 123 0 5\n" +
		"bani 5 456 5\n" +
		"eqri 5 72 5\n" +
		"addr 5 2 2\n" +
		"seti 0 0 2\n" +
		"seti 0 0 5\n" +
		"bori 5 65536 4\n" +
		"seti 123456 0 5\n" +
		"bani 4 255 3\n" +
		"addr 5 3 5\n" +
		"bani 5 16777215 5\n" +
		"muli 5 65899 5\n" +
		"bani 5 16777215 5\n" +
		"gtir 256 4 3\n" +
		"addr 3 2 2\n" +
		"addi 2 1 2\n" +
		"seti 27 0 2\n" +
		"seti 0 0 3\n" +
		"addi 3 1 1\n" +
		"muli 1 256 1\n" +
		"gtrr 1 4 1\n" +
		"addr 1 2 2\n" +
		"addi 2 1 2\n" +
		"seti 25 0 2\n" +
		"addi 3 1 3\n" +
		"seti 17 0 2\n" +
		"setr 3 0 4\n" +
		"seti 7 0 2\n" +
		"eqrr 5 0 3\n" +
		"addr 3 2 2\n" +
		"seti 5 0 2\n"

	want := computeExpectedDay21LastUniqueHash(seed)
	got, err := solveDay21Part2(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.Itoa(want) {
		t.Fatalf("got %q, want %q", got, strconv.Itoa(want))
	}
}

func TestDay21Part2PermutedRegistersAndReversedEqrr(t *testing.T) {
	// Uses #ip 4, hash in r1, temp in r2, and reversed eqrr 0 1 2.
	const seed = 777
	program := "" +
		"#ip 4\n" +
		"seti 0 0 1\n" +
		"bori 1 65536 3\n" +
		"seti 777 0 1\n" +
		"bani 3 255 2\n" +
		"addr 1 2 1\n" +
		"bani 1 16777215 1\n" +
		"muli 1 65899 1\n" +
		"bani 1 16777215 1\n" +
		"gtir 256 3 2\n" +
		"addr 2 4 4\n" +
		"addi 4 1 4\n" +
		"seti 22 0 4\n" +
		"seti 0 0 2\n" +
		"addi 2 1 5\n" +
		"muli 5 256 5\n" +
		"gtrr 5 3 5\n" +
		"addr 5 4 4\n" +
		"addi 4 1 4\n" +
		"seti 20 0 4\n" +
		"addi 2 1 2\n" +
		"seti 12 0 4\n" +
		"setr 2 0 3\n" +
		"seti 2 0 4\n" +
		"eqrr 0 1 2\n" +
		"addr 2 4 4\n" +
		"seti 0 0 4\n"

	want := computeExpectedDay21LastUniqueHash(seed)
	got, err := solveDay21Part2(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.Itoa(want) {
		t.Fatalf("got %q, want %q", got, strconv.Itoa(want))
	}
}

func TestDay21Part2DivLoopAccelerationMatchesExactVM(t *testing.T) {
	program := "" +
		"#ip 2\n" +
		"seti 0 0 3\n" +
		"seti 0 0 4\n" +
		"addi 3 1 1\n" +
		"muli 1 256 1\n" +
		"gtrr 1 4 1\n" +
		"addr 1 2 2\n" +
		"addi 2 1 2\n" +
		"seti 9 0 2\n" +
		"addi 3 1 3\n" +
		"seti 1 0 2\n" +
		"setr 3 0 5\n"

	prog, err := parseDay21Input(program)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	divLoops := buildDay21DivLoops(prog)
	if divLoops[2] == nil {
		t.Fatalf("expected div loop to match at ip 2")
	}

	values := []int{0, 1, 255, 256, 511, 512, 1000, 65536}
	initialQs := []int{0, 2}

	for _, initQ := range initialQs {
		for _, v := range values {
			// Exact unaccelerated execution from ip=2 with q=initQ, div=v.
			var exactRegs day19Regs
			exactRegs[3] = initQ
			exactRegs[4] = v
			ip := 2
			var exactSteps int64
			for ip >= 0 && ip < len(prog.instructions) {
				exactRegs[prog.ipReg] = ip
				execDay21ConcreteInst(&exactRegs, prog.instructions[ip])
				ip = exactRegs[prog.ipReg] + 1
				exactSteps++
			}

			// Accelerated execution using buildDay21DivLoops / applyDay21DivLoop.
			var accelRegs day19Regs
			accelRegs[3] = initQ
			accelRegs[4] = v
			accelSteps, halted, err := runDay21ConcreteBranch(context.Background(), prog, divLoops, 2, accelRegs, 0)
			if err != nil {
				t.Fatalf("accelerated execution failed for q=%d, v=%d: %v", initQ, v, err)
			}
			if !halted {
				t.Fatalf("expected accelerated execution to halt for q=%d, v=%d", initQ, v)
			}
			if accelSteps != exactSteps {
				t.Fatalf("q=%d v=%d: accelSteps=%d != exactSteps=%d", initQ, v, accelSteps, exactSteps)
			}

			qFinal, deltaSteps, ok := applyDay21DivLoop(initQ, v, divLoops[2].divisor)
			if !ok {
				t.Fatalf("expected applyDay21DivLoop ok for q=%d, v=%d", initQ, v)
			}
			if deltaSteps+1 != exactSteps {
				t.Fatalf("q=%d v=%d: deltaSteps+1=%d != exactSteps=%d", initQ, v, deltaSteps+1, exactSteps)
			}
			if qFinal != exactRegs[3] {
				t.Fatalf("q=%d v=%d: qFinal=%d != exactRegs[3]=%d", initQ, v, qFinal, exactRegs[3])
			}
		}
	}
}

func TestDay21Part2BranchingAndTieBreaking(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "most_instructions_beats_smaller_r0",
			input: "" +
				"#ip 5\n" +
				"seti 5 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 99 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 9 0 5\n",
			want: "99",
		},
		{
			name: "most_instructions_beats_larger_r0_earlier",
			input: "" +
				"#ip 5\n" +
				"seti 99 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 5 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 9 0 5\n",
			want: "5",
		},
		{
			name: "repeated_eqrr_value_does_not_overwrite_earlier_halt",
			input: "" +
				"#ip 5\n" +
				"seti 10 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 20 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 10 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 14 0 5\n",
			want: "20",
		},
		{
			name: "tie_breaking_equal_max_steps_lowest_r0",
			input: "" +
				"#ip 5\n" +
				"seti 7 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 99 0 5\n" +
				"seti 99 0 5\n",
			want: "0",
		},
		{
			name: "symbolic_path_halts_longer_than_eqrr_branch_excludes_zero",
			input: "" +
				"#ip 5\n" +
				"seti 0 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"addi 1 1 1\n",
			want: "1",
		},
		{
			name: "non_halting_later_branch_ignored_earlier_halting_branch_wins",
			input: "" +
				"#ip 5\n" +
				"seti 11 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 22 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"seti 9 0 5\n" +
				"seti 8 0 5\n" +
				"seti 9 0 5\n",
			want: "11",
		},
		{
			name: "negative_eqrr_candidate_ignored",
			input: "" +
				"#ip 5\n" +
				"seti -5 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 12 0 1\n" +
				"eqrr 1 0 2\n" +
				"addr 2 5 5\n" +
				"addi 5 1 5\n" +
				"seti 99 0 5\n" +
				"seti 9 0 5\n",
			want: "12",
		},
		{
			name: "direct_jump_using_r0_setr_prefers_longest_halting_target",
			input: "" +
				"#ip 5\n" +
				"setr 0 0 5\n" +
				"addi 1 1 1\n" +
				"addi 1 1 1\n",
			want: "0",
		},
		{
			name: "direct_jump_using_r0_setr_skips_looping_targets",
			input: "" +
				"#ip 5\n" +
				"setr 0 0 5\n" +
				"seti 0 0 5\n" +
				"seti 0 0 5\n",
			want: "2",
		},
		{
			name: "independent_of_r0_with_ip_on_reg_0",
			input: "" +
				"#ip 0\n" +
				"seti 5 0 1\n" +
				"seti 6 0 2\n" +
				"addr 1 2 3\n",
			want: "0",
		},
		{
			name: "crlf_and_blank_lines",
			input: "\r\n#ip 5\r\n\r\n" +
				"seti 14 0 1\r\n" +
				"eqrr 1 0 2\r\n" +
				"addr 2 5 5\r\n" +
				"seti 0 0 5\r\n\r\n",
			want: "14",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay21Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay21Part2Errors(t *testing.T) {
	t.Run("empty_input", func(t *testing.T) {
		if _, err := solveDay21Part2(context.Background(), "   \n\t "); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("missing_ip", func(t *testing.T) {
		if _, err := solveDay21Part2(context.Background(), "seti 1 0 0\n"); err == nil {
			t.Fatalf("expected error for missing #ip")
		}
	})

	t.Run("invalid_opcode", func(t *testing.T) {
		if _, err := solveDay21Part2(context.Background(), "#ip 1\nnoop 0 0 0\n"); err == nil {
			t.Fatalf("expected error for invalid opcode")
		}
	})

	t.Run("out_of_range_register", func(t *testing.T) {
		if _, err := solveDay21Part2(context.Background(), "#ip 1\nseti 1 0 6\n"); err == nil {
			t.Fatalf("expected error for out-of-range register")
		}
	})

	t.Run("failing_bitwise_and_loop_never_halts", func(t *testing.T) {
		program := "" +
			"#ip 2\n" +
			"seti 123 0 5\n" +
			"bani 5 456 5\n" +
			"eqri 5 999 5\n" +
			"addr 5 2 2\n" +
			"seti 0 0 2\n"
		_, err := solveDay21Part2(context.Background(), program)
		if err == nil {
			t.Fatalf("expected error for non-halting program")
		}
		if !strings.Contains(err.Error(), "never halts") {
			t.Fatalf("expected never-halts error, got: %v", err)
		}
	})

	t.Run("unsupported_symbolic_op_on_r0", func(t *testing.T) {
		program := "" +
			"#ip 5\n" +
			"addi 0 1 1\n"
		_, err := solveDay21Part2(context.Background(), program)
		if err == nil {
			t.Fatalf("expected error for unsupported symbolic operation on r0")
		}
		if !strings.Contains(err.Error(), "unsupported") {
			t.Fatalf("expected unsupported error, got: %v", err)
		}
	})

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay21Part2(ctx, "#ip 5\nseti 1 0 1\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", err)
		}
	})
}

package y2018

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part1Opcodes(t *testing.T) {
	if len(day16Ops) != 16 {
		t.Fatalf("expected 16 opcodes in day16Ops, got %d", len(day16Ops))
	}

	byName := make(map[string]day16OpFunc, len(day16Ops))
	for _, op := range day16Ops {
		byName[op.name] = op.fn
	}
	if len(byName) != 16 {
		t.Fatalf("expected 16 distinct opcode names, got %d", len(byName))
	}

	base := day16Regs{10, 6, 3, 2}

	tests := []struct {
		name    string
		a, b, c int
		regs    day16Regs
		want    day16Regs
		wantOK  bool
	}{
		{name: "addr", a: 0, b: 1, c: 2, regs: base, want: day16Regs{10, 6, 16, 2}, wantOK: true},
		{name: "addi", a: 0, b: 10, c: 3, regs: base, want: day16Regs{10, 6, 3, 20}, wantOK: true},
		{name: "mulr", a: 1, b: 2, c: 0, regs: base, want: day16Regs{18, 6, 3, 2}, wantOK: true},
		{name: "muli", a: 2, b: 7, c: 1, regs: base, want: day16Regs{10, 21, 3, 2}, wantOK: true},
		{name: "banr", a: 0, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 2}, wantOK: true},
		{name: "bani", a: 0, b: 3, c: 2, regs: base, want: day16Regs{10, 6, 2, 2}, wantOK: true},
		{name: "borr", a: 0, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 14}, wantOK: true},
		{name: "bori", a: 1, b: 9, c: 0, regs: base, want: day16Regs{15, 6, 3, 2}, wantOK: true},
		{name: "setr", a: 0, b: 99, c: 3, regs: base, want: day16Regs{10, 6, 3, 10}, wantOK: true},
		{name: "seti", a: 99, b: 99, c: 1, regs: base, want: day16Regs{10, 99, 3, 2}, wantOK: true},
		{name: "gtir_true", a: 10, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 1}, wantOK: true},
		{name: "gtir_false", a: 6, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 0}, wantOK: true},
		{name: "gtri_true", a: 0, b: 9, c: 2, regs: base, want: day16Regs{10, 6, 1, 2}, wantOK: true},
		{name: "gtri_false", a: 0, b: 10, c: 2, regs: base, want: day16Regs{10, 6, 0, 2}, wantOK: true},
		{name: "gtrr_true", a: 0, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 1}, wantOK: true},
		{name: "gtrr_false", a: 1, b: 0, c: 3, regs: base, want: day16Regs{10, 6, 3, 0}, wantOK: true},
		{name: "eqir_true", a: 10, b: 0, c: 1, regs: base, want: day16Regs{10, 1, 3, 2}, wantOK: true},
		{name: "eqir_false", a: 11, b: 0, c: 1, regs: base, want: day16Regs{10, 0, 3, 2}, wantOK: true},
		{name: "eqri_true", a: 2, b: 3, c: 0, regs: base, want: day16Regs{1, 6, 3, 2}, wantOK: true},
		{name: "eqri_false", a: 2, b: 4, c: 0, regs: base, want: day16Regs{0, 6, 3, 2}, wantOK: true},
		{name: "eqrr_true", a: 1, b: 1, c: 3, regs: base, want: day16Regs{10, 6, 3, 1}, wantOK: true},
		{name: "eqrr_false", a: 1, b: 2, c: 3, regs: base, want: day16Regs{10, 6, 3, 0}, wantOK: true},
		{name: "addr_bad_a", a: 4, b: 1, c: 0, regs: base, wantOK: false},
		{name: "addr_bad_b", a: 0, b: 4, c: 0, regs: base, wantOK: false},
		{name: "addr_bad_c_neg", a: 0, b: 1, c: -1, regs: base, wantOK: false},
		{name: "addr_bad_c_high", a: 0, b: 1, c: 4, regs: base, wantOK: false},
		{name: "setr_bad_a", a: 4, b: 0, c: 0, regs: base, wantOK: false},
		{name: "gtir_bad_b", a: 10, b: 4, c: 0, regs: base, wantOK: false},
		{name: "eqir_bad_b", a: 10, b: -1, c: 0, regs: base, wantOK: false},
	}

	opKey := func(caseName string) string {
		if len(caseName) == 4 {
			return caseName
		}
		return caseName[:4]
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opName := opKey(tc.name)
			fn, ok := byName[opName]
			if !ok {
				t.Fatalf("missing opcode %q", opName)
			}
			got, gotOK := fn(tc.regs, tc.a, tc.b, tc.c)
			if gotOK != tc.wantOK {
				t.Fatalf("%s(%v, %d, %d, %d) ok = %v, want %v", opName, tc.regs, tc.a, tc.b, tc.c, gotOK, tc.wantOK)
			}
			if tc.wantOK && got != tc.want {
				t.Fatalf("%s(%v, %d, %d, %d) = %v, want %v", opName, tc.regs, tc.a, tc.b, tc.c, got, tc.want)
			}
		})
	}

	// Any opcode with C=-1 or C=4 must fail bounds check.
	for _, op := range day16Ops {
		if _, ok := op.fn(base, 0, 1, -1); ok {
			t.Fatalf("%s accepted negative output register -1", op.name)
		}
		if _, ok := op.fn(base, 0, 1, 4); ok {
			t.Fatalf("%s accepted out-of-range output register 4", op.name)
		}
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 1) to be registered")
	}

	officialSample := "" +
		"Before: [3, 2, 1, 1]\n" +
		"9 2 1 2\n" +
		"After:  [3, 2, 2, 1]\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample_only",
			input: officialSample,
			want:  "1",
		},
		{
			name: "official_sample_with_test_program",
			input: officialSample +
				"\n\n\n" +
				"9 0 0 0\n" +
				"1 1 2 3\n",
			want: "1",
		},
		{
			name: "crlf_and_extra_blank_lines",
			input: "Before: [3, 2, 1, 1]\r\n" +
				"9 2 1 2\r\n" +
				"After:  [3, 2, 2, 1]\r\n" +
				"\r\n\r\n\r\n" +
				"9 0 0 0\r\n",
			want: "1",
		},
		{
			name: "mixed_match_counts",
			input: "" +
				// 0 matches (cannot change reg 0 when C=1)
				"Before: [1, 2, 3, 4]\n" +
				"0 0 1 1\n" +
				"After:  [9, 2, 3, 4]\n\n" +
				// 1 match (only seti matches 99 into reg 0; addr/addi/etc cannot yield 99)
				"Before: [1, 2, 3, 4]\n" +
				"0 99 7 0\n" +
				"After:  [99, 2, 3, 4]\n\n" +
				// 2 matches (seti 1->0 and eqir 1==reg[0] -> 1? wait: reg[0]=1, eqir: 1==reg[1] false; let's use exact 2 matches:
				// Before [0, 5, 2, 1], inst: 0 1 5 2 -> A=1, B=5, C=2, target reg[2]=5:
				// seti(A=1->1 no), setr(reg[1]=5 -> yes), addi(reg[1]+5=10 no), muli(reg[1]*5=25 no), bani(5&5=5 -> yes), bori(5|5=5 -> yes) = 3 matches!
				// Wait: let's construct exact 2 matches: Before [2, 3, 0, 1], inst: 0 2 9 3 -> A=2 (reg[2]=0), B=9, C=3, target reg[3]=9:
				// addi(0+9=9 -> yes), bori(0|9=9 -> yes); seti=2, muli=0, bani=0, setr=0, gtri=0, eqri=0, reg-B ops invalid because B=9. Exactly 2 matches!)
				"Before: [2, 3, 0, 1]\n" +
				"0 2 9 3\n" +
				"After:  [2, 3, 0, 9]\n\n" +
				// 3 matches (official sample: mulr, addi, seti)
				"Before: [3, 2, 1, 1]\n" +
				"9 2 1 2\n" +
				"After:  [3, 2, 2, 1]\n\n" +
				// >3 matches (addr, addi, mulr, muli all yield 4)
				"Before: [2, 0, 2, 1]\n" +
				"0 0 2 3\n" +
				"After:  [2, 0, 2, 4]\n\n" +
				// Immediate/ignored operand >= 4 with >= 3 matches (muli, bani, setr, seti, gtri, eqri all yield 0)
				"Before: [0, 0, 0, 0]\n" +
				"0 0 7 2\n" +
				"After:  [0, 0, 0, 0]\n",
			want: "3",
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

func TestDay16Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \r\n\t "},
		{name: "truncated_before_only", input: "Before: [3, 2, 1, 1]\n"},
		{name: "truncated_missing_after", input: "Before: [3, 2, 1, 1]\n9 2 1 2\n"},
		{name: "malformed_brackets", input: "Before: 3, 2, 1, 1\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n"},
		{name: "wrong_register_count", input: "Before: [3, 2, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n"},
		{name: "non_integer_register", input: "Before: [3, x, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n"},
		{name: "wrong_instruction_arity_3", input: "Before: [3, 2, 1, 1]\n9 2 1\nAfter:  [3, 2, 2, 1]\n"},
		{name: "wrong_instruction_arity_5", input: "Before: [3, 2, 1, 1]\n9 2 1 2 0\nAfter:  [3, 2, 2, 1]\n"},
		{name: "missing_after_prefix", input: "Before: [3, 2, 1, 1]\n9 2 1 2\nResult: [3, 2, 2, 1]\n"},
		{name: "garbage_line", input: "Before: [3, 2, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n\nhello world\n"},
		{name: "before_after_program", input: "Before: [3, 2, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n\n1 2 3 0\nBefore: [0, 0, 0, 0]\n0 0 0 0\nAfter:  [0, 0, 0, 0]\n"},
		{name: "program_only_zero_samples", input: "9 2 1 2\n1 0 0 0\n"},
		{name: "stray_after_in_program", input: "Before: [3, 2, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n\nAfter:  [0, 0, 0, 0]\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error for invalid input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sample := "Before: [3, 2, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n"
	if _, err := fn(ctx, sample); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

type day16Probe struct {
	before day16Regs
	a      int
	b      int
	c      int
}

var day16DiscriminatingProbes = []day16Probe{
	{before: day16Regs{3, 2, 1, 1}, a: 2, b: 1, c: 2},
	{before: day16Regs{10, 6, 3, 2}, a: 0, b: 1, c: 3},
	{before: day16Regs{5, 3, 2, 1}, a: 3, b: 2, c: 0},
	{before: day16Regs{0, 1, 2, 3}, a: 4, b: 1, c: 2},
	{before: day16Regs{2, 2, 0, 1}, a: 0, b: 1, c: 3},
	{before: day16Regs{4, 1, 3, 2}, a: 2, b: 5, c: 1},
	{before: day16Regs{1, 5, 3, 2}, a: 1, b: 2, c: 0},
	{before: day16Regs{2, 3, 3, 1}, a: 2, b: 3, c: 0},
	{before: day16Regs{1, 2, 3, 0}, a: 3, b: 0, c: 2},
	{before: day16Regs{7, 3, 5, 2}, a: 1, b: 3, c: 0},
}

func formatDay16Sample(before day16Regs, num, a, b, c int, after day16Regs) string {
	return fmt.Sprintf(
		"Before: [%d, %d, %d, %d]\n%d %d %d %d\nAfter:  [%d, %d, %d, %d]\n",
		before[0], before[1], before[2], before[3],
		num, a, b, c,
		after[0], after[1], after[2], after[3],
	)
}

func buildDay16UniqueSamples(t *testing.T, perm [16]int) string {
	t.Helper()
	var seen [16]bool
	var b strings.Builder
	for num, opIdx := range perm {
		if opIdx < 0 || opIdx >= 16 || seen[opIdx] {
			t.Fatalf("invalid permutation %v", perm)
		}
		seen[opIdx] = true
		for _, p := range day16DiscriminatingProbes {
			after, ok := day16Ops[opIdx].fn(p.before, p.a, p.b, p.c)
			if !ok {
				continue
			}
			b.WriteString(formatDay16Sample(p.before, num, p.a, p.b, p.c, after))
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16Part2DeductionAndExecution(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 2) to be registered")
	}

	// Non-identity permutation: perm[num] = opIdx in day16Ops.
	// 0:seti(9), 1:eqri(14), 2:addr(0), 3:gtri(11), 4:borr(6), 5:muli(3),
	// 6:eqrr(15), 7:mulr(2), 8:gtir(10), 9:addi(1), 10:eqir(13), 11:bani(5),
	// 12:setr(8), 13:gtrr(12), 14:banr(4), 15:bori(7)
	perm := [16]int{9, 14, 0, 11, 6, 3, 15, 2, 10, 1, 13, 5, 8, 12, 4, 7}
	samplesText := buildDay16UniqueSamples(t, perm)

	parsedSamples, err := parseDay16Input(samplesText)
	if err != nil {
		t.Fatalf("parseDay16Input failed: %v", err)
	}
	deduced, err := deduceDay16OpcodeMap(parsedSamples.samples)
	if err != nil {
		t.Fatalf("deduceDay16OpcodeMap failed: %v", err)
	}
	if deduced != perm {
		t.Fatalf("deduced mapping = %v, want %v", deduced, perm)
	}

	// Trace with regs initially [0, 0, 0, 0]:
	// 0 7 0 0  -> seti 7 -> r0=7            [7,0,0,0]
	// 9 0 5 1  -> addi r0+5 -> r1=12        [7,12,0,0]
	// 7 0 1 2  -> mulr r0*r1 -> r2=84       [7,12,84,0]
	// 5 2 2 2  -> muli r2*2 -> r2=168       [7,12,168,0]
	// 2 1 2 3  -> addr r1+r2 -> r3=180      [7,12,168,180]
	// 11 3 15 3 -> bani r3&15 -> r3=4       [7,12,168,4]
	// 15 0 8 0 -> bori r0|8 -> r0=15        [15,12,168,4]
	// 14 0 1 1 -> banr r0&r1 -> r1=12       [15,12,168,4]
	// 4 1 3 1  -> borr r1|r3 -> r1=12       [15,12,168,4]
	// 12 1 9 2 -> setr r1 -> r2=12          [15,12,12,4]
	// 8 20 0 3 -> gtir 20>r0 -> r3=1        [15,12,12,1]
	// 3 0 14 3 -> gtri r0>14 -> r3=1        [15,12,12,1]
	// 13 0 1 3 -> gtrr r0>r1 -> r3=1        [15,12,12,1]
	// 10 15 0 3 -> eqir 15==r0 -> r3=1      [15,12,12,1]
	// 1 1 12 3 -> eqri r1==12 -> r3=1       [15,12,12,1]
	// 6 1 2 3  -> eqrr r1==r2 -> r3=1       [15,12,12,1]
	// 2 0 3 0  -> addr r0+r3 -> r0=16       [16,12,12,1]
	program := strings.Join([]string{
		"0 7 0 0",
		"9 0 5 1",
		"7 0 1 2",
		"5 2 2 2",
		"2 1 2 3",
		"11 3 15 3",
		"15 0 8 0",
		"14 0 1 1",
		"4 1 3 1",
		"12 1 9 2",
		"8 20 0 3",
		"3 0 14 3",
		"13 0 1 3",
		"10 15 0 3",
		"1 1 12 3",
		"6 1 2 3",
		"2 0 3 0",
	}, "\n") + "\n"

	fullInput := samplesText + "\n\n" + program

	t.Run("all_opcodes_non_identity", func(t *testing.T) {
		got, err := fn(context.Background(), fullInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "16" {
			t.Fatalf("got %q, want %q", got, "16")
		}
	})

	t.Run("empty_test_program", func(t *testing.T) {
		got, err := fn(context.Background(), samplesText)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("crlf_and_extra_blank_lines", func(t *testing.T) {
		crlfInput := strings.ReplaceAll(samplesText, "\n", "\r\n") +
			"\r\n\r\n\r\n" +
			strings.ReplaceAll(program, "\n", "\r\n")
		got, err := fn(context.Background(), crlfInput)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "16" {
			t.Fatalf("got %q, want %q", got, "16")
		}
	})

	t.Run("cascading_elimination_with_hidden_and_naked_singles", func(t *testing.T) {
		// Keep a minimal subset of samples that forces multi-round elimination
		// where not every opcode number starts with a single candidate.
		// Specifically prune samples from the full set as long as deduceDay16OpcodeMap still succeeds,
		// ensuring minimal/cascading constraints rather than over-determined singletons.
		allSamples := parsedSamples.samples
		minimal := append([]day16Sample(nil), allSamples...)
		for i := len(minimal) - 1; i >= 0; i-- {
			candidate := append([]day16Sample(nil), minimal[:i]...)
			candidate = append(candidate, minimal[i+1:]...)
			if m, err := deduceDay16OpcodeMap(candidate); err == nil && m == perm {
				minimal = candidate
			}
		}

		var possible [16]uint16
		for i := range possible {
			possible[i] = (1 << 16) - 1
		}
		for _, s := range minimal {
			var mask uint16
			for opIdx, op := range day16Ops {
				if out, ok := op.fn(s.before, s.inst[1], s.inst[2], s.inst[3]); ok && out == s.after {
					mask |= 1 << uint(opIdx)
				}
			}
			possible[s.inst[0]] &= mask
		}
		hasAmbiguous := false
		for num := 0; num < 16; num++ {
			if bits.OnesCount16(possible[num]) > 1 {
				hasAmbiguous = true
				break
			}
		}
		if !hasAmbiguous {
			t.Fatalf("expected minimal sample set to require multi-round cascading elimination, but all opcodes started as singletons")
		}

		var minText strings.Builder
		for _, s := range minimal {
			minText.WriteString(formatDay16Sample(s.before, s.inst[0], s.inst[1], s.inst[2], s.inst[3], s.after))
			minText.WriteByte('\n')
		}
		minText.WriteString("\n\n")
		minText.WriteString(program)

		got, err := fn(context.Background(), minText.String())
		if err != nil {
			t.Fatalf("unexpected error on minimal cascading samples: %v", err)
		}
		if got != "16" {
			t.Fatalf("got %q, want %q", got, "16")
		}
	})

	t.Run("deduce_sixteenth_opcode_when_absent_from_samples", func(t *testing.T) {
		var absentSamples []day16Sample
		var absentBuilder strings.Builder
		for _, s := range parsedSamples.samples {
			if s.inst[0] == 0 {
				continue
			}
			absentSamples = append(absentSamples, s)
			absentBuilder.WriteString(formatDay16Sample(s.before, s.inst[0], s.inst[1], s.inst[2], s.inst[3], s.after))
			absentBuilder.WriteByte('\n')
		}

		deducedAbsent, err := deduceDay16OpcodeMap(absentSamples)
		if err != nil {
			t.Fatalf("deduceDay16OpcodeMap with opcode 0 absent failed: %v", err)
		}
		if deducedAbsent != perm {
			t.Fatalf("deduced mapping = %v, want %v", deducedAbsent, perm)
		}

		absentText := absentBuilder.String() + "\n\n" + program
		got, err := fn(context.Background(), absentText)
		if err != nil {
			t.Fatalf("unexpected error with opcode 0 absent from samples: %v", err)
		}
		if got != "16" {
			t.Fatalf("got %q, want %q", got, "16")
		}
	})
}

func TestDay16Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 2) to be registered")
	}

	identity := [16]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	validSamples := buildDay16UniqueSamples(t, identity)

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \r\n\t "},
		{name: "malformed_sample", input: "Before: [3, 2, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n"},
		{name: "malformed_program_line", input: validSamples + "\n\n1 2 3\n"},
		{
			name: "ambiguous_samples",
			input: "Before: [3, 2, 1, 1]\n9 2 1 2\nAfter:  [3, 2, 2, 1]\n\n\n9 0 0 0\n",
		},
		{
			name: "contradictory_samples",
			input: validSamples +
				"Before: [0, 0, 0, 0]\n0 1 2 0\nAfter:  [99, 0, 0, 0]\n",
		},
		{
			name: "sample_opcode_negative",
			input: "Before: [3, 2, 1, 1]\n-1 2 1 2\nAfter:  [3, 2, 2, 1]\n",
		},
		{
			name: "sample_opcode_too_high",
			input: "Before: [3, 2, 1, 1]\n16 2 1 2\nAfter:  [3, 2, 2, 1]\n",
		},
		{
			name:  "program_opcode_negative",
			input: validSamples + "\n\n-1 0 0 0\n",
		},
		{
			name:  "program_opcode_too_high",
			input: validSamples + "\n\n16 0 0 0\n",
		},
		{
			name:  "program_invalid_register_operand_a",
			input: validSamples + "\n\n0 4 0 0\n", // opcode 0 is addr under identity
		},
		{
			name:  "program_invalid_register_operand_c",
			input: validSamples + "\n\n9 42 0 4\n", // opcode 9 is seti under identity
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error for invalid input %s, got %q", tc.name, got)
			}
		})
	}
}

func TestDay16Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 16, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	identity := [16]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	input := buildDay16UniqueSamples(t, identity) + "\n\n9 5 0 0\n"
	if _, err := fn(ctx, input); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

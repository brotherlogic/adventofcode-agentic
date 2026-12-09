package y2018

import (
	"context"
	"errors"
	"slices"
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

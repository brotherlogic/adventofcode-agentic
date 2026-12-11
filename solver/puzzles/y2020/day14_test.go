package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14SpecSample      = "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXX1XXXX0X\nmem[8] = 11\nmem[7] = 101\nmem[8] = 0\n"
	day14Part2SpecSample = "mask = 000000000000000000000000000000X1001X\nmem[42] = 100\nmask = 00000000000000000000000000000000X0XX\nmem[26] = 1\n"
)

func TestDay14Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 14, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day14SpecSample,
			want:  "165",
		},
		{
			name: "multiple_mask_updates_replace_previous_mask",
			input: strings.Join([]string{
				"mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX10",
				"mem[1] = 1",
				"mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX1",
				"mem[2] = 0",
				"mem[1] = 0",
			}, "\n"),
			// First write: mem[1] = 2. Second mask does not preserve the 1 in bit 1.
			// mem[2] = 1, mem[1] = 1 -> sum = 2.
			want: "2",
		},
		{
			name: "msb_and_lsb_bit_positions",
			input: strings.Join([]string{
				"mask = 1XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX0",
				"mem[0] = 1",
			}, "\n"),
			want: "34359738368",
		},
		{
			name: "all_ones_mask_sets_max_36_bit_value",
			input: strings.Join([]string{
				"mask = 111111111111111111111111111111111111",
				"mem[0] = 0",
			}, "\n"),
			want: "68719476735",
		},
		{
			name: "sum_exceeds_36_bits_without_truncation",
			input: strings.Join([]string{
				"mask = 111111111111111111111111111111111111",
				"mem[1] = 0",
				"mem[2] = 0",
			}, "\n"),
			want: "137438953470",
		},
		{
			name: "overwrite_address_to_zero",
			input: strings.Join([]string{
				"mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
				"mem[5] = 42",
				"mask = 000000000000000000000000000000000000",
				"mem[5] = 42",
			}, "\n"),
			want: "0",
		},
		{
			name:  "mask_only_no_writes",
			input: "mask = 111111111111111111111111111111111111\n",
			want:  "0",
		},
		{
			name: "max_36_bit_address",
			input: strings.Join([]string{
				"mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
				"mem[68719476735] = 42",
			}, "\n"),
			want: "42",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXX1XXXX0X  \r\n\r\n" +
				"  mem[8] = 11 \r\n\tmem[7] = 101\r\n  mem[8] = 0  \r\n",
			want: "165",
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

func TestDay14Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "mem_before_mask", input: "mem[8] = 11\n"},
		{name: "mask_too_short", input: "mask = XXXXX\n"},
		{name: "mask_too_long", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "mask_invalid_char", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXX2XXXX0X\n"},
		{name: "mask_lowercase_x", input: "mask = xXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "missing_equals", input: "mask XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "unknown_instruction", input: "foo = bar\n"},
		{name: "mem_missing_closing_bracket", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8 = 11\n"},
		{name: "mem_empty_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[] = 11\n"},
		{name: "mem_negative_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[-1] = 11\n"},
		{name: "mem_non_numeric_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[abc] = 11\n"},
		{name: "mem_addr_exceeds_36_bits", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[68719476736] = 11\n"},
		{name: "mem_empty_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = \n"},
		{name: "mem_negative_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = -1\n"},
		{name: "mem_non_numeric_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = foo\n"},
		{name: "mem_value_exceeds_36_bits", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = 68719476736\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day14SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay14Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 14, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay14Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day14Part2SpecSample,
			want:  "208",
		},
		{
			name: "no_floating_bits_only_or_mask",
			input: strings.Join([]string{
				"mask = 000000000000000000000000000000000101",
				"mem[2] = 50",
				"mem[7] = 75",
			}, "\n"),
			want: "75",
		},
		{
			name: "overwrite_with_zero_clears_previous_value",
			input: strings.Join([]string{
				"mask = 0000000000000000000000000000000000XX",
				"mem[0] = 100",
				"mask = 00000000000000000000000000000000000X",
				"mem[0] = 0",
			}, "\n"),
			// First write sets addresses 0,1,2,3 to 100 (sum 400).
			// Second write clears addresses 0,1 to 0, leaving addresses 2,3 at 100 (sum 200).
			want: "200",
		},
		{
			name: "msb_and_lsb_floating_bits",
			input: strings.Join([]string{
				"mask = X0000000000000000000000000000000000X",
				"mem[0] = 10",
			}, "\n"),
			want: "40",
		},
		{
			name: "value_unmodified_by_mask_and_sum_exceeds_36_bits",
			input: strings.Join([]string{
				"mask = 0000000000000000000000000000000000XX",
				"mem[0] = 68719476735",
			}, "\n"),
			want: "274877906940",
		},
		{
			name:  "mask_only_no_writes",
			input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n",
			want:  "0",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  mask = 000000000000000000000000000000X1001X  \r\n\r\n" +
				"  mem[42] = 100 \r\n\tmask = 00000000000000000000000000000000X0XX\r\n  mem[26] = 1  \r\n",
			want: "208",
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

func TestDay14Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "mem_before_mask", input: "mem[8] = 11\n"},
		{name: "mask_too_short", input: "mask = XXXXX\n"},
		{name: "mask_too_long", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "mask_invalid_char", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXX2XXXX0X\n"},
		{name: "mask_lowercase_x", input: "mask = xXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "missing_equals", input: "mask XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\n"},
		{name: "unknown_instruction", input: "foo = bar\n"},
		{name: "mem_missing_closing_bracket", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8 = 11\n"},
		{name: "mem_empty_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[] = 11\n"},
		{name: "mem_negative_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[-1] = 11\n"},
		{name: "mem_non_numeric_addr", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[abc] = 11\n"},
		{name: "mem_addr_exceeds_36_bits", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[68719476736] = 11\n"},
		{name: "mem_empty_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = \n"},
		{name: "mem_negative_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = -1\n"},
		{name: "mem_non_numeric_value", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = foo\n"},
		{name: "mem_value_exceeds_36_bits", input: "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX\nmem[8] = 68719476736\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay14Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 14, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day14Part2SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

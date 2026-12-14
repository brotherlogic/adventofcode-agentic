package y2024

import (
	"context"
	"errors"
	"math/bits"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 1) to be registered")
	}

	sampleLines := []string{
		"190: 10 19",
		"3267: 81 40 27",
		"83: 17 5",
		"156: 15 6",
		"7290: 6 8 6 15",
		"161011: 16 10 13",
		"192: 17 8 14",
		"21037: 9 7 18 13",
		"292: 11 6 16 20",
	}
	sampleInput := strings.Join(sampleLines, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "3749",
		},
		{
			name:  "single_line_190_solvable",
			input: "190: 10 19",
			want:  "190",
		},
		{
			name:  "single_line_3267_solvable",
			input: "3267: 81 40 27",
			want:  "3267",
		},
		{
			name:  "single_line_292_solvable",
			input: "292: 11 6 16 20",
			want:  "292",
		},
		{
			name:  "single_line_83_unsolvable",
			input: "83: 17 5",
			want:  "0",
		},
		{
			name:  "single_line_156_unsolvable",
			input: "156: 15 6",
			want:  "0",
		},
		{
			name:  "single_line_7290_unsolvable",
			input: "7290: 6 8 6 15",
			want:  "0",
		},
		{
			name:  "single_line_161011_unsolvable",
			input: "161011: 16 10 13",
			want:  "0",
		},
		{
			name:  "single_line_192_unsolvable",
			input: "192: 17 8 14",
			want:  "0",
		},
		{
			name:  "single_line_21037_unsolvable",
			input: "21037: 9 7 18 13",
			want:  "0",
		},
		{
			name:  "strict_left_to_right_no_precedence_unsolvable",
			input: "14: 2 3 4",
			want:  "0",
		},
		{
			name:  "strict_left_to_right_solvable",
			input: "20: 2 3 4",
			want:  "20",
		},
		{
			name:  "single_operand_match",
			input: "42: 42",
			want:  "42",
		},
		{
			name:  "single_operand_mismatch",
			input: "42: 41",
			want:  "0",
		},
		{
			name:  "zero_target_with_zero_operand",
			input: "0: 5 0",
			want:  "0",
		},
		{
			name:  "zero_operand_annihilation_then_add",
			input: "3: 5 0 3",
			want:  "3",
		},
		{
			name:  "zero_operand_added",
			input: "5: 5 0",
			want:  "5",
		},
		{
			name:  "zero_target_with_leading_zero",
			input: "0: 0 2",
			want:  "0",
		},
		{
			name:  "ones_add_and_mul_12",
			input: "12: 5 1 2",
			want:  "12",
		},
		{
			name:  "ones_add_and_mul_10",
			input: "10: 5 1 2",
			want:  "10",
		},
		{
			name:  "large_64bit_value",
			input: "1000000000000: 1000000 1000000",
			want:  "1000000000000",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n190: 10 19\r\n\r\n292: 11 6 16 20\r\n\r\n",
			want:  "482",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "  \n\t\r\n ",
			want:  "0",
		},
		{
			name:    "error_missing_colon",
			input:   "190 10 19",
			wantErr: true,
		},
		{
			name:    "error_multiple_colons",
			input:   "190: 10: 19",
			wantErr: true,
		},
		{
			name:    "error_invalid_target",
			input:   "abc: 10 19",
			wantErr: true,
		},
		{
			name:    "error_negative_target",
			input:   "-10: 5 5",
			wantErr: true,
		},
		{
			name:    "error_missing_operands",
			input:   "10:   ",
			wantErr: true,
		},
		{
			name:    "error_invalid_operand",
			input:   "10: 5 x",
			wantErr: true,
		},
		{
			name:    "error_negative_operand",
			input:   "10: 5 -5",
			wantErr: true,
		},
		{
			name:    "error_sum_overflow_uint64",
			input:   "18446744073709551615: 18446744073709551615\n1: 1",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay07Part1(nums []uint64, target uint64) bool {
	if len(nums) == 0 {
		return false
	}
	if len(nums) == 1 {
		return nums[0] == target
	}
	opsCount := len(nums) - 1
	totalMasks := 1 << opsCount
	for mask := 0; mask < totalMasks; mask++ {
		acc := nums[0]
		for i := 0; i < opsCount; i++ {
			if (mask>>i)&1 == 0 {
				acc += nums[i+1]
			} else {
				acc *= nums[i+1]
			}
		}
		if acc == target {
			return true
		}
	}
	return false
}

func TestDay07Part1MatchesBruteForce(t *testing.T) {
	cases := []struct {
		nums   []uint64
		target uint64
	}{
		{nums: []uint64{7}, target: 7},
		{nums: []uint64{7}, target: 8},
		{nums: []uint64{0, 0, 0}, target: 0},
		{nums: []uint64{0, 5, 3}, target: 3},
		{nums: []uint64{5, 0, 3}, target: 3},
		{nums: []uint64{5, 0, 3}, target: 8},
		{nums: []uint64{5, 0, 3}, target: 15},
		{nums: []uint64{1, 1, 1, 1}, target: 1},
		{nums: []uint64{1, 1, 1, 1}, target: 2},
		{nums: []uint64{1, 1, 1, 1}, target: 4},
		{nums: []uint64{1, 1, 1, 1}, target: 5},
		{nums: []uint64{2, 3, 4, 5}, target: 14},
		{nums: []uint64{2, 3, 4, 5}, target: 25},
		{nums: []uint64{2, 3, 4, 5}, target: 45},
		{nums: []uint64{2, 3, 4, 5}, target: 120},
		{nums: []uint64{81, 40, 27}, target: 3267},
		{nums: []uint64{11, 6, 16, 20}, target: 292},
		{nums: []uint64{6, 8, 6, 15}, target: 7290},
		{nums: []uint64{2, 0, 2, 1, 3, 4}, target: 12},
		{nums: []uint64{2, 0, 2, 1, 3, 4}, target: 28},
		{nums: []uint64{3, 3, 3, 3, 3, 3}, target: 108},
		{nums: []uint64{3, 3, 3, 3, 3, 3}, target: 109},
	}

	for _, tc := range cases {
		want := bruteForceDay07Part1(tc.nums, tc.target)
		got, err := canMakeDay07Part1(context.Background(), tc.nums, tc.target)
		if err != nil {
			t.Fatalf("unexpected error for %v -> %d: %v", tc.nums, tc.target, err)
		}
		if got != want {
			t.Fatalf("nums=%v target=%d: got %v, want %v", tc.nums, tc.target, got, want)
		}
	}
}

func TestDay07Part1ContextCancelled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "190: 10 19")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay07Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 7, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 2) to be registered")
	}

	sampleLines := []string{
		"190: 10 19",
		"3267: 81 40 27",
		"83: 17 5",
		"156: 15 6",
		"7290: 6 8 6 15",
		"161011: 16 10 13",
		"192: 17 8 14",
		"21037: 9 7 18 13",
		"292: 11 6 16 20",
	}
	sampleInput := strings.Join(sampleLines, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "11387",
		},
		{
			name:  "single_line_190_solvable",
			input: "190: 10 19",
			want:  "190",
		},
		{
			name:  "single_line_3267_solvable",
			input: "3267: 81 40 27",
			want:  "3267",
		},
		{
			name:  "single_line_292_solvable",
			input: "292: 11 6 16 20",
			want:  "292",
		},
		{
			name:  "single_line_156_solvable_via_concat",
			input: "156: 15 6",
			want:  "156",
		},
		{
			name:  "single_line_7290_solvable_via_concat",
			input: "7290: 6 8 6 15",
			want:  "7290",
		},
		{
			name:  "single_line_192_solvable_via_concat",
			input: "192: 17 8 14",
			want:  "192",
		},
		{
			name:  "single_line_83_unsolvable",
			input: "83: 17 5",
			want:  "0",
		},
		{
			name:  "single_line_161011_unsolvable",
			input: "161011: 16 10 13",
			want:  "0",
		},
		{
			name:  "single_line_21037_unsolvable",
			input: "21037: 9 7 18 13",
			want:  "0",
		},
		{
			name:  "chained_concat",
			input: "123456: 12 34 56",
			want:  "123456",
		},
		{
			name:  "left_to_right_add_then_concat",
			input: "33: 1 2 3",
			want:  "33",
		},
		{
			name:  "left_to_right_concat_then_add",
			input: "15: 1 2 3",
			want:  "15",
		},
		{
			name:  "left_to_right_mul_then_concat",
			input: "23: 1 2 3",
			want:  "23",
		},
		{
			name:  "left_to_right_no_concat_precedence_unsolvable",
			input: "16: 1 2 3",
			want:  "0",
		},
		{
			name:  "zero_rhs_concat",
			input: "50: 5 0",
			want:  "50",
		},
		{
			name:  "zero_middle_concat",
			input: "1005: 10 0 5",
			want:  "1005",
		},
		{
			name:  "zero_lhs_concat",
			input: "5: 0 5",
			want:  "5",
		},
		{
			name:  "zero_both_concat",
			input: "0: 0 0",
			want:  "0",
		},
		{
			name:  "power_of_10_boundary_10_9",
			input: "109: 10 9",
			want:  "109",
		},
		{
			name:  "power_of_10_boundary_1_10",
			input: "110: 1 10",
			want:  "110",
		},
		{
			name:  "power_of_10_boundary_10_99",
			input: "1099: 10 99",
			want:  "1099",
		},
		{
			name:  "power_of_10_boundary_1_100",
			input: "1100: 1 100",
			want:  "1100",
		},
		{
			name:  "single_operand_match",
			input: "42: 42",
			want:  "42",
		},
		{
			name:  "single_operand_mismatch",
			input: "42: 41",
			want:  "0",
		},
		{
			name:  "large_64bit_concat",
			input: "12345678912345678: 123456789 12345678",
			want:  "12345678912345678",
		},
		{
			name:  "twenty_digit_operand_concat_with_zero",
			input: "10000000000000000000: 0 10000000000000000000",
			want:  "10000000000000000000",
		},
		{
			name:  "twenty_digit_operand_overflow_guard",
			input: "18446744073709551615: 2 18446744073709551614",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n156: 15 6\r\n\r\n192: 17 8 14\r\n\r\n",
			want:  "348",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only_input",
			input: "  \n\t\r\n ",
			want:  "0",
		},
		{
			name:    "error_missing_colon",
			input:   "156 15 6",
			wantErr: true,
		},
		{
			name:    "error_invalid_target",
			input:   "abc: 15 6",
			wantErr: true,
		},
		{
			name:    "error_missing_operands",
			input:   "156:   ",
			wantErr: true,
		},
		{
			name:    "error_invalid_operand",
			input:   "156: 15 x",
			wantErr: true,
		},
		{
			name:    "error_sum_overflow_uint64",
			input:   "18446744073709551615: 18446744073709551615\n1: 1",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay07Part2(nums []uint64, target uint64) bool {
	if len(nums) == 0 {
		return false
	}
	if len(nums) == 1 {
		return nums[0] == target
	}

	const maxPow10 uint64 = 10_000_000_000_000_000_000
	var eval func(idx int, acc uint64) bool
	eval = func(idx int, acc uint64) bool {
		if idx == len(nums) {
			return acc == target
		}
		rhs := nums[idx]

		// Addition
		if sum, carry := bits.Add64(acc, rhs, 0); carry == 0 {
			if eval(idx+1, sum) {
				return true
			}
		}

		// Multiplication
		if hi, prod := bits.Mul64(acc, rhs); hi == 0 {
			if eval(idx+1, prod) {
				return true
			}
		}

		// Concatenation
		if rhs >= maxPow10 {
			if acc == 0 && eval(idx+1, rhs) {
				return true
			}
			return false
		}
		scale := uint64(10)
		for rhs >= scale {
			scale *= 10
		}
		if hi, shifted := bits.Mul64(acc, scale); hi == 0 {
			if joined, carry := bits.Add64(shifted, rhs, 0); carry == 0 {
				if eval(idx+1, joined) {
					return true
				}
			}
		}

		return false
	}

	return eval(1, nums[0])
}

func TestDay07Part2MatchesBruteForce(t *testing.T) {
	cases := []struct {
		nums   []uint64
		target uint64
	}{
		{nums: []uint64{7}, target: 7},
		{nums: []uint64{7}, target: 8},
		{nums: []uint64{0, 0, 0}, target: 0},
		{nums: []uint64{0, 5, 3}, target: 53},
		{nums: []uint64{5, 0, 3}, target: 503},
		{nums: []uint64{5, 0, 3}, target: 53},
		{nums: []uint64{5, 0, 3}, target: 150},
		{nums: []uint64{1, 1, 1}, target: 111},
		{nums: []uint64{1, 1, 1}, target: 21},
		{nums: []uint64{1, 1, 1}, target: 12},
		{nums: []uint64{1, 9}, target: 19},
		{nums: []uint64{1, 10}, target: 110},
		{nums: []uint64{10, 9}, target: 109},
		{nums: []uint64{10, 99}, target: 1099},
		{nums: []uint64{1, 100}, target: 1100},
		{nums: []uint64{15, 6}, target: 156},
		{nums: []uint64{6, 8, 6, 15}, target: 7290},
		{nums: []uint64{17, 8, 14}, target: 192},
		{nums: []uint64{17, 5}, target: 83},
		{nums: []uint64{16, 10, 13}, target: 161011},
		{nums: []uint64{9, 7, 18, 13}, target: 21037},
		{nums: []uint64{11, 6, 16, 20}, target: 292},
		{nums: []uint64{2, 0, 2, 1, 3, 4}, target: 202134},
		{nums: []uint64{2, 0, 2, 1, 3, 4}, target: 614},
		{nums: []uint64{3, 3, 3, 3, 3}, target: 363},
		{nums: []uint64{3, 3, 3, 3, 3}, target: 9999},
	}

	for _, tc := range cases {
		want := bruteForceDay07Part2(tc.nums, tc.target)
		got, err := canMakeDay07Part2(context.Background(), tc.nums, tc.target)
		if err != nil {
			t.Fatalf("unexpected error for %v -> %d: %v", tc.nums, tc.target, err)
		}
		if got != want {
			t.Fatalf("nums=%v target=%d: got %v, want %v", tc.nums, tc.target, got, want)
		}
	}
}

func TestDay07Part2ContextCancelled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 7, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "156: 15 6")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

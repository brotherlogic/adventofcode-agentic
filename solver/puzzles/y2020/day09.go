package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day09Preamble = 25

func init() {
	registry.Register(2020, 9, 1, solveDay09Part1)
	registry.Register(2020, 9, 2, solveDay09Part2)
}

func parseDay09Numbers(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	nums := make([]int64, 0, len(lines))

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		v, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2020 day09: line %d invalid number %q: %w", i+1, line, err)
		}
		nums = append(nums, v)
	}

	if len(nums) == 0 {
		return nil, fmt.Errorf("y2020 day09: empty input")
	}

	return nums, nil
}

func hasDay09PairSum(window []int64, target int64) bool {
	for j := 0; j < len(window); j++ {
		for k := j + 1; k < len(window); k++ {
			if window[j] != window[k] && window[j]+window[k] == target {
				return true
			}
		}
	}
	return false
}

func findDay09FirstInvalid(ctx context.Context, nums []int64, preamble int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if preamble <= 0 {
		return 0, fmt.Errorf("y2020 day09: invalid preamble length %d", preamble)
	}
	if len(nums) <= preamble {
		return 0, fmt.Errorf("y2020 day09: need more than %d numbers, got %d", preamble, len(nums))
	}

	for i := preamble; i < len(nums); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		if !hasDay09PairSum(nums[i-preamble:i], nums[i]) {
			return nums[i], nil
		}
	}

	return 0, fmt.Errorf("y2020 day09: no invalid number found after preamble of %d", preamble)
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	nums, err := parseDay09Numbers(ctx, input)
	if err != nil {
		return "", err
	}

	val, err := findDay09FirstInvalid(ctx, nums, day09Preamble)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(val, 10), nil
}

func day09RangeWeakness(window []int64) int64 {
	minVal, maxVal := window[0], window[0]
	for _, v := range window[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	return minVal + maxVal
}

func findDay09ContiguousSum(ctx context.Context, nums []int64, target int64) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(nums) < 2 {
		return nil, fmt.Errorf("y2020 day09: no contiguous range summing to %d", target)
	}

	hasNegative := false
	for _, v := range nums {
		if v < 0 {
			hasNegative = true
			break
		}
	}

	if !hasNegative {
		if target < 0 {
			return nil, fmt.Errorf("y2020 day09: no contiguous range summing to %d", target)
		}

		var sum int64
		left := 0
		for right := 0; right < len(nums); right++ {
			if right&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if nums[right] > target {
				left = right + 1
				sum = 0
				continue
			}
			sum += nums[right]
			for sum > target && left < right {
				sum -= nums[left]
				left++
			}
			if sum == target && right-left >= 1 {
				return nums[left : right+1], nil
			}
		}
		return nil, fmt.Errorf("y2020 day09: no contiguous range summing to %d", target)
	}

	prefix := make([]int64, len(nums)+1)
	for i, v := range nums {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		prefix[i+1] = prefix[i] + v
	}

	seen := make(map[int64]int, len(nums))
	for r := 2; r <= len(nums); r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if _, exists := seen[prefix[r-2]]; !exists {
			seen[prefix[r-2]] = r - 2
		}
		if l, ok := seen[prefix[r]-target]; ok {
			return nums[l:r], nil
		}
	}

	return nil, fmt.Errorf("y2020 day09: no contiguous range summing to %d", target)
}

func findDay09EncryptionWeakness(ctx context.Context, nums []int64, preamble int) (int64, error) {
	target, err := findDay09FirstInvalid(ctx, nums, preamble)
	if err != nil {
		return 0, err
	}

	window, err := findDay09ContiguousSum(ctx, nums, target)
	if err != nil {
		return 0, err
	}

	return day09RangeWeakness(window), nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	nums, err := parseDay09Numbers(ctx, input)
	if err != nil {
		return "", err
	}

	weakness, err := findDay09EncryptionWeakness(ctx, nums, day09Preamble)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(weakness, 10), nil
}

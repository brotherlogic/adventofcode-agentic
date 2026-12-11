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

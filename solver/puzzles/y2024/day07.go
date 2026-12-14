package y2024

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 7, 1, solveDay07Part1)
}

type day07Equation struct {
	target uint64
	nums   []uint64
}

func parseDay07Input(ctx context.Context, input string) ([]day07Equation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	eqs := make([]day07Equation, 0, len(rawLines))

	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		lhs, rhs, ok := strings.Cut(line, ":")
		if !ok || strings.Contains(rhs, ":") {
			return nil, fmt.Errorf("y2024 day07: line %d: expected single colon separator in %q", i+1, line)
		}

		targetStr := strings.TrimSpace(lhs)
		if targetStr == "" {
			return nil, fmt.Errorf("y2024 day07: line %d: empty test value", i+1)
		}
		target, err := strconv.ParseUint(targetStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2024 day07: line %d: invalid test value %q: %w", i+1, targetStr, err)
		}

		fields := strings.Fields(rhs)
		if len(fields) == 0 {
			return nil, fmt.Errorf("y2024 day07: line %d: missing operands", i+1)
		}

		nums := make([]uint64, len(fields))
		for j, tok := range fields {
			val, err := strconv.ParseUint(tok, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2024 day07: line %d: invalid operand %q: %w", i+1, tok, err)
			}
			nums[j] = val
		}

		eqs = append(eqs, day07Equation{target: target, nums: nums})
	}

	return eqs, nil
}

func canMakeDay07Part1(ctx context.Context, nums []uint64, target uint64) (bool, error) {
	if len(nums) == 0 {
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}

	steps := 0
	var dfs func(idx int, rem uint64) (bool, error)
	dfs = func(idx int, rem uint64) (bool, error) {
		steps++
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		if idx == 0 {
			return rem == nums[0], nil
		}

		n := nums[idx]
		if n == 0 {
			if rem == 0 {
				return true, nil
			}
		} else if rem%n == 0 {
			ok, err := dfs(idx-1, rem/n)
			if err != nil || ok {
				return ok, err
			}
		}

		if rem >= n {
			return dfs(idx-1, rem-n)
		}

		return false, nil
	}

	return dfs(len(nums)-1, target)
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	eqs, err := parseDay07Input(ctx, input)
	if err != nil {
		return "", err
	}

	var sum uint64
	for i, eq := range eqs {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		ok, err := canMakeDay07Part1(ctx, eq.nums, eq.target)
		if err != nil {
			return "", err
		}
		if ok {
			next, carry := bits.Add64(sum, eq.target, 0)
			if carry != 0 {
				return "", fmt.Errorf("y2024 day07: line %d: calibration sum overflows uint64", i+1)
			}
			sum = next
		}
	}

	return strconv.FormatUint(sum, 10), nil
}

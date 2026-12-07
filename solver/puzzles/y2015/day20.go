package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day20BlockSize       int64 = 65536
	day20Part2MaxHouses  int64 = 50
	day20Part2Multiplier int64 = 11
)

func init() {
	registry.Register(2015, 20, 1, solveDay20Part1)
	registry.Register(2015, 20, 2, solveDay20Part2)
}

func parseDay20Input(ctx context.Context, input string) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2015 day20: empty input")
	}

	target, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2015 day20: invalid target presents %q: %w", trimmed, err)
	}
	if target <= 0 {
		return 0, fmt.Errorf("y2015 day20: target presents must be positive, got %d", target)
	}

	return target, nil
}

func findLowestDay20HousePart1(ctx context.Context, targetPresents int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if targetPresents <= 0 {
		return 0, fmt.Errorf("y2015 day20: target presents must be positive, got %d", targetPresents)
	}

	targetSum := (targetPresents-1)/10 + 1
	sums := make([]int64, min(targetSum, day20BlockSize))

	for lo := int64(1); lo <= targetSum; lo += day20BlockSize {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		blockLen := min(day20BlockSize, targetSum-lo+1)
		hi := lo + blockLen - 1
		buf := sums[:blockLen]
		for i := int64(0); i < blockLen; i++ {
			house := lo + i
			if house == 1 {
				buf[i] = 1
			} else {
				buf[i] = 1 + house
			}
		}

		for d := int64(2); d <= hi/d; d++ {
			q := (lo-1)/d + 1
			if q < d {
				q = d
			}
			idx := q*d - lo
			if q == d && idx < blockLen {
				buf[idx] += d
				idx += d
				q++
			}
			for ; idx < blockLen; idx += d {
				buf[idx] += d + q
				q++
			}
		}

		for i, s := range buf {
			if s >= targetSum {
				return lo + int64(i), nil
			}
		}
	}

	return 0, fmt.Errorf("y2015 day20: no house found for target %d", targetPresents)
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	target, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	house, err := findLowestDay20HousePart1(ctx, target)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(house, 10), nil
}

func findLowestDay20HousePart2(ctx context.Context, targetPresents int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if targetPresents <= 0 {
		return 0, fmt.Errorf("y2015 day20: target presents must be positive, got %d", targetPresents)
	}

	targetSum := (targetPresents-1)/day20Part2Multiplier + 1
	sums := make([]int64, min(targetSum, day20BlockSize))

	for lo := int64(1); lo <= targetSum; lo += day20BlockSize {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		blockLen := min(day20BlockSize, targetSum-lo+1)
		hi := lo + blockLen - 1
		buf := sums[:blockLen]
		for i := int64(0); i < blockLen; i++ {
			buf[i] = lo + i
		}

		for k := int64(2); k <= day20Part2MaxHouses && k <= hi; k++ {
			e := (lo-1)/k + 1
			idx := e*k - lo
			for ; idx < blockLen; idx += k {
				buf[idx] += e
				e++
			}
		}

		for i, s := range buf {
			if s >= targetSum {
				return lo + int64(i), nil
			}
		}
	}

	return 0, fmt.Errorf("y2015 day20: no house found for target %d", targetPresents)
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	target, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	house, err := findLowestDay20HousePart2(ctx, target)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(house, 10), nil
}

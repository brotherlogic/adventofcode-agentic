package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17TargetLiters = 150

func init() {
	registry.Register(2015, 17, 1, solveDay17Part1)
	registry.Register(2015, 17, 2, solveDay17Part2)
}

func parseDay17Input(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var capacities []int
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		capVal, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("y2015 day17: line %d: invalid container capacity %q: %w", i+1, line, err)
		}
		if capVal <= 0 {
			return nil, fmt.Errorf("y2015 day17: line %d: container capacity must be positive, got %d", i+1, capVal)
		}
		capacities = append(capacities, capVal)
	}

	if len(capacities) == 0 {
		return nil, fmt.Errorf("y2015 day17: empty input")
	}

	return capacities, nil
}

func countDay17Combinations(ctx context.Context, capacities []int, target int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if target < 0 {
		return 0, fmt.Errorf("y2015 day17: target volume must be non-negative, got %d", target)
	}

	dp := make([]int64, target+1)
	dp[0] = 1
	for _, c := range capacities {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if c <= 0 {
			return 0, fmt.Errorf("y2015 day17: invalid container capacity %d", c)
		}
		if c > target {
			continue
		}
		for s := target; s >= c; s-- {
			dp[s] += dp[s-c]
		}
	}

	return dp[target], nil
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	capacities, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay17Combinations(ctx, capacities, day17TargetLiters)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(count, 10), nil
}

func countDay17MinContainerCombinations(ctx context.Context, capacities []int, target int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if target < 0 {
		return 0, fmt.Errorf("y2015 day17: target volume must be non-negative, got %d", target)
	}

	inf := len(capacities) + 1
	minCount := make([]int, target+1)
	for i := 1; i <= target; i++ {
		minCount[i] = inf
	}
	ways := make([]int64, target+1)
	ways[0] = 1

	for _, c := range capacities {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if c <= 0 {
			return 0, fmt.Errorf("y2015 day17: invalid container capacity %d", c)
		}
		if c > target {
			continue
		}
		for s := target; s >= c; s-- {
			if ways[s-c] == 0 {
				continue
			}
			cand := minCount[s-c] + 1
			if cand < minCount[s] {
				minCount[s] = cand
				ways[s] = ways[s-c]
			} else if cand == minCount[s] {
				ways[s] += ways[s-c]
			}
		}
	}

	return ways[target], nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	capacities, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay17MinContainerCombinations(ctx, capacities, day17TargetLiters)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(count, 10), nil
}

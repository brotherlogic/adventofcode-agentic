package y2020

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 10, 1, solveDay10Part1)
	registry.Register(2020, 10, 2, solveDay10Part2)
}

func parseDay10Adapters(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	adapters := make([]int64, 0, len(lines))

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
			return nil, fmt.Errorf("y2020 day10: line %d invalid adapter rating %q: %w", i+1, line, err)
		}
		if v <= 0 {
			return nil, fmt.Errorf("y2020 day10: line %d adapter rating must be positive, got %d", i+1, v)
		}
		adapters = append(adapters, v)
	}

	if len(adapters) == 0 {
		return nil, fmt.Errorf("y2020 day10: empty input")
	}

	return adapters, nil
}

func countDay10Differences(ctx context.Context, adapters []int64) (diff1, diff3 int64, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if len(adapters) == 0 {
		return 0, 0, fmt.Errorf("y2020 day10: empty adapters")
	}

	sorted := slices.Clone(adapters)
	slices.Sort(sorted)

	prev := int64(0)
	diff1 = 0
	diff3 = 1 // built-in device adapter is always 3 jolts higher than the highest adapter

	for i, v := range sorted {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		diff := v - prev
		if diff < 1 || diff > 3 {
			return 0, 0, fmt.Errorf("y2020 day10: invalid joltage difference %d from %d to %d", diff, prev, v)
		}
		switch diff {
		case 1:
			diff1++
		case 3:
			diff3++
		}
		prev = v
	}

	return diff1, diff3, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	adapters, err := parseDay10Adapters(ctx, input)
	if err != nil {
		return "", err
	}

	diff1, diff3, err := countDay10Differences(ctx, adapters)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(diff1*diff3, 10), nil
}

func countDay10Arrangements(ctx context.Context, adapters []int64) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(adapters) == 0 {
		return nil, fmt.Errorf("y2020 day10: empty adapters")
	}

	sorted := slices.Clone(adapters)
	slices.Sort(sorted)

	nodes := make([]int64, 0, len(sorted)+1)
	nodes = append(nodes, 0)
	nodes = append(nodes, sorted...)

	ways := make([]*big.Int, len(nodes))
	ways[0] = big.NewInt(1)

	for i := 1; i < len(nodes); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		diff := nodes[i] - nodes[i-1]
		if diff < 1 || diff > 3 {
			return nil, fmt.Errorf("y2020 day10: invalid joltage difference %d from %d to %d", diff, nodes[i-1], nodes[i])
		}

		sum := new(big.Int)
		for j := i - 1; j >= 0 && nodes[i]-nodes[j] <= 3; j-- {
			sum.Add(sum, ways[j])
		}
		ways[i] = sum
	}

	return ways[len(nodes)-1], nil
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	adapters, err := parseDay10Adapters(ctx, input)
	if err != nil {
		return "", err
	}

	arrangements, err := countDay10Arrangements(ctx, adapters)
	if err != nil {
		return "", err
	}

	return arrangements.String(), nil
}

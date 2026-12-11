package y2020

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 10, 1, solveDay10Part1)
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

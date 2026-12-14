package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 2, 1, solveDay02Part1)
}

func parseDay02Reports(ctx context.Context, input string) ([][]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	reports := make([][]int64, 0, len(lines))

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		levels := make([]int64, len(fields))
		for j, field := range fields {
			val, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2024 day02: line %d: invalid integer %q: %w", i+1, field, err)
			}
			levels[j] = val
		}

		reports = append(reports, levels)
	}

	if len(reports) == 0 {
		return nil, fmt.Errorf("y2024 day02: empty input")
	}

	return reports, nil
}

func isReportSafe(levels []int64) bool {
	if len(levels) < 2 {
		return true
	}

	dir := 0
	for i := 1; i < len(levels); i++ {
		prev, curr := levels[i-1], levels[i]
		if curr == prev {
			return false
		}

		var diff uint64
		if curr > prev {
			if dir == -1 {
				return false
			}
			dir = 1
			diff = uint64(curr) - uint64(prev)
		} else {
			if dir == 1 {
				return false
			}
			dir = -1
			diff = uint64(prev) - uint64(curr)
		}

		if diff < 1 || diff > 3 {
			return false
		}
	}

	return true
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	reports, err := parseDay02Reports(ctx, input)
	if err != nil {
		return "", err
	}

	safe := 0
	for i, report := range reports {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if isReportSafe(report) {
			safe++
		}
	}

	return strconv.Itoa(safe), nil
}

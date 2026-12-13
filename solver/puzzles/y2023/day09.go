package y2023

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 9, 1, solveDay09Part1)
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	histories, err := parseDay09Histories(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, history := range histories {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		next, err := extrapolateNextDay09(history)
		if err != nil {
			return "", fmt.Errorf("y2023 day09: line %d: %w", i+1, err)
		}

		total, err = checkedAddInt64Day09(total, next)
		if err != nil {
			return "", fmt.Errorf("y2023 day09: total sum: %w", err)
		}
	}

	return strconv.FormatInt(total, 10), nil
}

func parseDay09Histories(ctx context.Context, input string) ([][]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	histories := make([][]int64, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		history := make([]int64, len(fields))
		for j, tok := range fields {
			val, err := strconv.ParseInt(tok, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2023 day09: line %d field %d (%q): %w", i+1, j+1, tok, err)
			}
			history[j] = val
		}
		histories = append(histories, history)
	}

	if len(histories) == 0 {
		return nil, fmt.Errorf("y2023 day09: empty input")
	}

	return histories, nil
}

func extrapolateNextDay09(history []int64) (int64, error) {
	cur := make([]int64, len(history))
	copy(cur, history)

	var next int64
	for len(cur) > 0 {
		allZero := true
		for _, v := range cur {
			if v != 0 {
				allZero = false
				break
			}
		}
		if allZero {
			break
		}

		var err error
		next, err = checkedAddInt64Day09(next, cur[len(cur)-1])
		if err != nil {
			return 0, err
		}
		if len(cur) == 1 {
			break
		}

		for i := 0; i < len(cur)-1; i++ {
			diff, err := checkedSubInt64Day09(cur[i+1], cur[i])
			if err != nil {
				return 0, err
			}
			cur[i] = diff
		}
		cur = cur[:len(cur)-1]
	}

	return next, nil
}

func checkedAddInt64Day09(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, fmt.Errorf("int64 addition overflow (%d + %d)", a, b)
	}
	return a + b, nil
}

func checkedSubInt64Day09(a, b int64) (int64, error) {
	if (b < 0 && a > math.MaxInt64+b) || (b > 0 && a < math.MinInt64+b) {
		return 0, fmt.Errorf("int64 subtraction overflow (%d - %d)", a, b)
	}
	return a - b, nil
}

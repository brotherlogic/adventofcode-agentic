package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 2, 1, solveDay02Part1)
	registry.Register(2017, 2, 2, solveDay02Part2)
}

func parseDay02Rows(ctx context.Context, input string) ([][]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	rows := make([][]int64, 0, len(lines))
	for lineIdx, line := range lines {
		if lineIdx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		row := make([]int64, 0, len(fields))
		for _, field := range fields {
			val, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2017 day02: line %d: invalid integer %q: %w", lineIdx+1, field, err)
			}
			row = append(row, val)
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("y2017 day02: empty input")
	}

	return rows, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay02Rows(ctx, input)
	if err != nil {
		return "", err
	}

	var checksum int64
	for i, row := range rows {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		minVal, maxVal := row[0], row[0]
		for _, val := range row[1:] {
			if val < minVal {
				minVal = val
			}
			if val > maxVal {
				maxVal = val
			}
		}
		checksum += maxVal - minVal
	}

	return strconv.FormatInt(checksum, 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay02Rows(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for rowIdx, row := range rows {
		if rowIdx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if len(row) < 2 {
			return "", fmt.Errorf("y2017 day02 part2: row %d: need at least 2 values, got %d", rowIdx+1, len(row))
		}

		for _, val := range row {
			if val <= 0 {
				return "", fmt.Errorf("y2017 day02 part2: row %d: non-positive value %d", rowIdx+1, val)
			}
		}

		var quotient int64
		found := false
		for i := 0; i < len(row) && !found; i++ {
			a := row[i]
			for j := i + 1; j < len(row); j++ {
				b := row[j]
				if a%b == 0 {
					quotient = a / b
					found = true
					break
				}
				if b%a == 0 {
					quotient = b / a
					found = true
					break
				}
			}
		}

		if !found {
			return "", fmt.Errorf("y2017 day02 part2: row %d: no evenly divisible pair found", rowIdx+1)
		}
		total += quotient
	}

	return strconv.FormatInt(total, 10), nil
}

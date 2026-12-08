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

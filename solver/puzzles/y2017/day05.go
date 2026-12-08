package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 5, 1, solveDay05Part1)
	registry.Register(2017, 5, 2, solveDay05Part2)
}

func parseJumpOffsets(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	offsets := make([]int, 0, len(lines))
	for lineIdx, line := range lines {
		if lineIdx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("y2017 day05: line %d: %w", lineIdx+1, err)
		}
		offsets = append(offsets, val)
	}

	if len(offsets) == 0 {
		return nil, fmt.Errorf("y2017 day05: empty input")
	}

	return offsets, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	offsets, err := parseJumpOffsets(ctx, input)
	if err != nil {
		return "", err
	}

	var steps int64
	for ip := 0; ip >= 0 && ip < len(offsets); {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		jump := offsets[ip]
		offsets[ip]++
		ip += jump
		steps++
	}

	return strconv.FormatInt(steps, 10), nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	offsets, err := parseJumpOffsets(ctx, input)
	if err != nil {
		return "", err
	}

	var steps int64
	for ip := 0; ip >= 0 && ip < len(offsets); {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		jump := offsets[ip]
		if jump >= 3 {
			offsets[ip]--
		} else {
			offsets[ip]++
		}
		ip += jump
		steps++
	}

	return strconv.FormatInt(steps, 10), nil
}

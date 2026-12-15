// Package y2025 implements Year 2025 Advent of Code puzzles for the Super Solver.
package y2025

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 1, 1, solveDay01Part1)
	registry.Register(2025, 1, 2, solveDay01Part2)
}

type day01Rotation struct {
	dir  byte
	dist uint64
}

func parseDay01Rotations(ctx context.Context, input string) ([]day01Rotation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	rotations := make([]day01Rotation, 0, len(lines))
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

		if len(trimmed) < 2 {
			return nil, fmt.Errorf("y2025 day01: line %d: invalid rotation %q", i+1, trimmed)
		}

		dir := trimmed[0]
		if dir != 'L' && dir != 'R' {
			return nil, fmt.Errorf("y2025 day01: line %d: invalid direction %q", i+1, dir)
		}

		distStr := trimmed[1:]
		for j := 0; j < len(distStr); j++ {
			if distStr[j] < '0' || distStr[j] > '9' {
				return nil, fmt.Errorf("y2025 day01: line %d: invalid distance %q", i+1, distStr)
			}
		}

		dist, err := strconv.ParseUint(distStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day01: line %d: invalid distance %q: %w", i+1, distStr, err)
		}

		rotations = append(rotations, day01Rotation{dir: dir, dist: dist})
	}

	if len(rotations) == 0 {
		return nil, fmt.Errorf("y2025 day01: empty input")
	}

	return rotations, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	rotations, err := parseDay01Rotations(ctx, input)
	if err != nil {
		return "", err
	}

	const dialSize = 100
	pos := 50
	var zeros int64

	for i, r := range rotations {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		step := int(r.dist % dialSize)
		if r.dir == 'R' {
			pos = (pos + step) % dialSize
		} else {
			pos = (pos - step + dialSize) % dialSize
		}

		if pos == 0 {
			zeros++
		}
	}

	return strconv.FormatInt(zeros, 10), nil
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	rotations, err := parseDay01Rotations(ctx, input)
	if err != nil {
		return "", err
	}

	const dialSize = 100
	pos := 50
	var zeros uint64

	for i, r := range rotations {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		fullTurns := r.dist / dialSize
		rem := int(r.dist % dialSize)
		zeros += fullTurns

		if r.dir == 'R' {
			if pos+rem >= dialSize {
				zeros++
			}
			pos = (pos + rem) % dialSize
		} else {
			if pos > 0 && rem >= pos {
				zeros++
			}
			pos = (pos - rem + dialSize) % dialSize
		}
	}

	return strconv.FormatUint(zeros, 10), nil
}

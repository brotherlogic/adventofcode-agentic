package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 17, 1, solveDay17Part1)
}

func isDay17Scaffold(ch byte) bool {
	switch ch {
	case '#', '^', 'v', '<', '>':
		return true
	default:
		return false
	}
}

func isDay17ValidTile(ch byte) bool {
	return ch == '.' || ch == 'X' || isDay17Scaffold(ch)
}

func runDay17Camera(ctx context.Context, program []int64) (string, error) {
	var out strings.Builder

	readInput := func() (int64, error) {
		return 0, fmt.Errorf("y2019 day17: unexpected input request")
	}

	writeOutput := func(val int64) error {
		if val < 0 || val > 127 {
			return fmt.Errorf("y2019 day17: non-ASCII output %d", val)
		}
		out.WriteByte(byte(val))
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return "", err
	}

	return out.String(), nil
}

func parseDay17CameraGrid(raw string) ([]string, error) {
	trimmed := strings.TrimRight(raw, "\n")
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day17: empty camera output")
	}

	lines := strings.Split(trimmed, "\n")
	for y, line := range lines {
		if line == "" {
			return nil, fmt.Errorf("y2019 day17: empty line at row %d in camera output", y)
		}
		for x := 0; x < len(line); x++ {
			if !isDay17ValidTile(line[x]) {
				return nil, fmt.Errorf("y2019 day17: unexpected camera character %q at (%d,%d)", line[x], x, y)
			}
		}
	}

	return lines, nil
}

func sumDay17AlignmentParameters(grid []string) int64 {
	var total int64
	for y := 1; y < len(grid)-1; y++ {
		row := grid[y]
		above := grid[y-1]
		below := grid[y+1]
		for x := 1; x < len(row)-1; x++ {
			if x >= len(above) || x >= len(below) {
				continue
			}
			if isDay17Scaffold(row[x]) &&
				isDay17Scaffold(row[x-1]) &&
				isDay17Scaffold(row[x+1]) &&
				isDay17Scaffold(above[x]) &&
				isDay17Scaffold(below[x]) {
				total += int64(x) * int64(y)
			}
		}
	}
	return total
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day17: %w", err)
	}

	raw, err := runDay17Camera(ctx, program)
	if err != nil {
		return "", err
	}

	grid, err := parseDay17CameraGrid(raw)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(sumDay17AlignmentParameters(grid), 10), nil
}

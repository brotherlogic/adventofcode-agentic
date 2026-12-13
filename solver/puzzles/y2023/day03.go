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
	registry.Register(2023, 3, 1, solveDay03Part1)
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid := parseDay03Grid(input)
	if len(grid) == 0 {
		return "", fmt.Errorf("y2023 day03: empty input")
	}

	var sum int64
	for r, line := range grid {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for c := 0; c < len(line); {
			if !isDay03Digit(line[c]) {
				c++
				continue
			}

			start := c
			for c < len(line) && isDay03Digit(line[c]) {
				c++
			}
			end := c

			val, err := strconv.ParseInt(line[start:end], 10, 64)
			if err != nil {
				return "", fmt.Errorf("y2023 day03: row %d col %d: %w", r+1, start+1, err)
			}

			if day03HasAdjacentSymbol(grid, r, start, end) {
				if sum > math.MaxInt64-val {
					return "", fmt.Errorf("y2023 day03: part number sum overflow")
				}
				sum += val
			}
		}
	}

	return strconv.FormatInt(sum, 10), nil
}

func parseDay03Grid(input string) []string {
	rawLines := strings.Split(input, "\n")
	lines := make([]string, len(rawLines))
	for i, line := range rawLines {
		lines[i] = strings.TrimRight(line, "\r")
	}

	first := 0
	for first < len(lines) && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	last := len(lines)
	for last > first && strings.TrimSpace(lines[last-1]) == "" {
		last--
	}
	return lines[first:last]
}

func day03HasAdjacentSymbol(grid []string, row, start, end int) bool {
	minRow := max(0, row-1)
	maxRow := min(len(grid)-1, row+1)
	for nr := minRow; nr <= maxRow; nr++ {
		if len(grid[nr]) == 0 {
			continue
		}
		minCol := max(0, start-1)
		maxCol := min(len(grid[nr])-1, end)
		for nc := minCol; nc <= maxCol; nc++ {
			if isDay03Symbol(grid[nr][nc]) {
				return true
			}
		}
	}
	return false
}

func isDay03Digit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isDay03Symbol(b byte) bool {
	return b != '.' && !isDay03Digit(b) && b != ' ' && b != '\t' && b != '\r'
}

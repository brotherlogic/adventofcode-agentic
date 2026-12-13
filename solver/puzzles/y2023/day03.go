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
	registry.Register(2023, 3, 2, solveDay03Part2)
}

type day03Point struct {
	row int
	col int
}

type day03Gear struct {
	count  int
	first  int64
	second int64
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
	err := day03ForEachNumber(ctx, grid, func(r, start, end int, val int64) error {
		if day03HasAdjacentSymbol(grid, r, start, end) {
			if sum > math.MaxInt64-val {
				return fmt.Errorf("y2023 day03: part number sum overflow")
			}
			sum += val
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid := parseDay03Grid(input)
	if len(grid) == 0 {
		return "", fmt.Errorf("y2023 day03: empty input")
	}

	gears := make(map[day03Point]day03Gear)
	err := day03ForEachNumber(ctx, grid, func(r, start, end int, val int64) error {
		day03VisitAdjacent(grid, r, start, end, func(nr, nc int, ch byte) bool {
			if ch == '*' {
				pt := day03Point{row: nr, col: nc}
				g := gears[pt]
				g.count++
				if g.count == 1 {
					g.first = val
				} else if g.count == 2 {
					g.second = val
				}
				gears[pt] = g
			}
			return true
		})
		return nil
	})
	if err != nil {
		return "", err
	}

	var sum int64
	i := 0
	for _, g := range gears {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		i++

		if g.count != 2 {
			continue
		}
		if g.first > 0 && g.second > math.MaxInt64/g.first {
			return "", fmt.Errorf("y2023 day03: gear ratio overflow")
		}
		ratio := g.first * g.second
		if sum > math.MaxInt64-ratio {
			return "", fmt.Errorf("y2023 day03: gear ratio sum overflow")
		}
		sum += ratio
	}

	return strconv.FormatInt(sum, 10), nil
}

func day03ForEachNumber(ctx context.Context, grid []string, fn func(r, start, end int, val int64) error) error {
	for r, line := range grid {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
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
				return fmt.Errorf("y2023 day03: row %d col %d: %w", r+1, start+1, err)
			}

			if err := fn(r, start, end, val); err != nil {
				return err
			}
		}
	}
	return nil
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
	found := false
	day03VisitAdjacent(grid, row, start, end, func(_, _ int, ch byte) bool {
		if isDay03Symbol(ch) {
			found = true
			return false
		}
		return true
	})
	return found
}

func day03VisitAdjacent(grid []string, row, start, end int, fn func(nr, nc int, ch byte) bool) {
	minRow := max(0, row-1)
	maxRow := min(len(grid)-1, row+1)
	for nr := minRow; nr <= maxRow; nr++ {
		if len(grid[nr]) == 0 {
			continue
		}
		minCol := max(0, start-1)
		maxCol := min(len(grid[nr])-1, end)
		for nc := minCol; nc <= maxCol; nc++ {
			if !fn(nr, nc, grid[nr][nc]) {
				return
			}
		}
	}
}

func isDay03Digit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isDay03Symbol(b byte) bool {
	return b != '.' && !isDay03Digit(b) && b != ' ' && b != '\t' && b != '\r'
}

package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day18Part1Steps = 100
	day18Part2Steps = 100
)

func init() {
	registry.Register(2015, 18, 1, solveDay18Part1)
	registry.Register(2015, 18, 2, solveDay18Part2)
}

type day18Grid struct {
	rows  int
	cols  int
	cells []byte
}

func (g day18Grid) countOn() int {
	total := 0
	for _, c := range g.cells {
		if c != 0 {
			total++
		}
	}
	return total
}

func (g day18Grid) format() string {
	var b strings.Builder
	for r := 0; r < g.rows; r++ {
		if r > 0 {
			b.WriteByte('\n')
		}
		rowStart := r * g.cols
		for c := 0; c < g.cols; c++ {
			if g.cells[rowStart+c] != 0 {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
	}
	return b.String()
}

func parseDay18Grid(ctx context.Context, input string) (day18Grid, error) {
	if err := ctx.Err(); err != nil {
		return day18Grid{}, err
	}

	var rows int
	var cols int
	var cells []byte

	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return day18Grid{}, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
			if cols == 0 {
				return day18Grid{}, fmt.Errorf("y2015 day18: line %d: empty row", i+1)
			}
		} else if len(line) != cols {
			return day18Grid{}, fmt.Errorf("y2015 day18: line %d: expected width %d, got %d", i+1, cols, len(line))
		}

		for c := 0; c < cols; c++ {
			switch line[c] {
			case '#':
				cells = append(cells, 1)
			case '.':
				cells = append(cells, 0)
			default:
				return day18Grid{}, fmt.Errorf("y2015 day18: line %d col %d: invalid cell %q", i+1, c+1, line[c])
			}
		}
		rows++
	}

	if rows == 0 {
		return day18Grid{}, fmt.Errorf("y2015 day18: empty grid")
	}

	return day18Grid{rows: rows, cols: cols, cells: cells}, nil
}

func stepDay18Grid(cur, next []byte, rows, cols int) {
	for r := 0; r < rows; r++ {
		rowOffset := r * cols
		for c := 0; c < cols; c++ {
			neighbors := 0
			for dr := -1; dr <= 1; dr++ {
				nr := r + dr
				if nr < 0 || nr >= rows {
					continue
				}
				nRowOffset := nr * cols
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					nc := c + dc
					if nc < 0 || nc >= cols {
						continue
					}
					neighbors += int(cur[nRowOffset+nc])
				}
			}

			idx := rowOffset + c
			if cur[idx] != 0 {
				if neighbors == 2 || neighbors == 3 {
					next[idx] = 1
				} else {
					next[idx] = 0
				}
			} else {
				if neighbors == 3 {
					next[idx] = 1
				} else {
					next[idx] = 0
				}
			}
		}
	}
}

func setDay18CornersOn(cells []byte, rows, cols int) {
	if rows <= 0 || cols <= 0 {
		return
	}
	cells[0] = 1
	cells[cols-1] = 1
	cells[(rows-1)*cols] = 1
	cells[rows*cols-1] = 1
}

func simulateDay18(ctx context.Context, g day18Grid, steps int, stuckCorners bool) (day18Grid, error) {
	if err := ctx.Err(); err != nil {
		return day18Grid{}, err
	}
	if steps < 0 {
		return day18Grid{}, fmt.Errorf("y2015 day18: steps must be non-negative, got %d", steps)
	}

	cur := make([]byte, len(g.cells))
	copy(cur, g.cells)
	next := make([]byte, len(g.cells))
	if stuckCorners {
		setDay18CornersOn(cur, g.rows, g.cols)
	}

	for step := 0; step < steps; step++ {
		if err := ctx.Err(); err != nil {
			return day18Grid{}, err
		}
		stepDay18Grid(cur, next, g.rows, g.cols)
		cur, next = next, cur
		if stuckCorners {
			setDay18CornersOn(cur, g.rows, g.cols)
		}
	}

	return day18Grid{rows: g.rows, cols: g.cols, cells: cur}, nil
}

func simulateDay18Part1(ctx context.Context, g day18Grid, steps int) (day18Grid, error) {
	return simulateDay18(ctx, g, steps, false)
}

func simulateDay18Part2(ctx context.Context, g day18Grid, steps int) (day18Grid, error) {
	return simulateDay18(ctx, g, steps, true)
}

func solveDay18(ctx context.Context, input string, steps int, stuckCorners bool) (string, error) {
	grid, err := parseDay18Grid(ctx, input)
	if err != nil {
		return "", err
	}

	result, err := simulateDay18(ctx, grid, steps, stuckCorners)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(result.countOn()), nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	return solveDay18(ctx, input, day18Part1Steps, false)
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	return solveDay18(ctx, input, day18Part2Steps, true)
}

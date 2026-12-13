package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 25, 1, solveDay25Part1)
}

type day25Grid struct {
	rows  int
	cols  int
	cells []byte
	buf   []byte
}

func parseDay25Grid(ctx context.Context, input string) (*day25Grid, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	cols := -1
	rows := 0
	var cells []byte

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

		if cols < 0 {
			cols = len(line)
			cells = make([]byte, 0, len(lines)*cols)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2021 day25: line %d expected width %d, got %d", i+1, cols, len(line))
		}

		for c := 0; c < cols; c++ {
			ch := line[c]
			switch ch {
			case '.', '>', 'v':
				cells = append(cells, ch)
			default:
				return nil, fmt.Errorf("y2021 day25: line %d col %d invalid cell %q", i+1, c+1, ch)
			}
		}
		rows++
	}

	if rows == 0 {
		return nil, fmt.Errorf("y2021 day25: empty input")
	}

	return &day25Grid{
		rows:  rows,
		cols:  cols,
		cells: cells,
		buf:   make([]byte, rows*cols),
	}, nil
}

func (g *day25Grid) step() bool {
	moved := false

	copy(g.buf, g.cells)
	for r := 0; r < g.rows; r++ {
		base := r * g.cols
		for c := 0; c < g.cols; c++ {
			if g.cells[base+c] != '>' {
				continue
			}
			nc := c + 1
			if nc == g.cols {
				nc = 0
			}
			if g.cells[base+nc] == '.' {
				g.buf[base+c] = '.'
				g.buf[base+nc] = '>'
				moved = true
			}
		}
	}
	g.cells, g.buf = g.buf, g.cells

	copy(g.buf, g.cells)
	for r := 0; r < g.rows; r++ {
		base := r * g.cols
		nr := r + 1
		if nr == g.rows {
			nr = 0
		}
		nbase := nr * g.cols
		for c := 0; c < g.cols; c++ {
			if g.cells[base+c] != 'v' {
				continue
			}
			if g.cells[nbase+c] == '.' {
				g.buf[base+c] = '.'
				g.buf[nbase+c] = 'v'
				moved = true
			}
		}
	}
	g.cells, g.buf = g.buf, g.cells

	return moved
}

func (g *day25Grid) format() string {
	var sb strings.Builder
	sb.Grow(g.rows * (g.cols + 1))
	for r := 0; r < g.rows; r++ {
		base := r * g.cols
		sb.Write(g.cells[base : base+g.cols])
		sb.WriteByte('\n')
	}
	return sb.String()
}

func day25FirstStationaryStep(ctx context.Context, g *day25Grid) (int64, error) {
	for step := int64(1); ; step++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if !g.step() {
			return step, nil
		}
	}
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay25Grid(ctx, input)
	if err != nil {
		return "", err
	}

	step, err := day25FirstStationaryStep(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(step, 10), nil
}

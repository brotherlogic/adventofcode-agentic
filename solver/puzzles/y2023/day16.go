package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 16, 1, solveDay16Part1)
	registry.Register(2023, 16, 2, solveDay16Part2)
}

type day16Dir uint8

const (
	day16DirUp day16Dir = iota
	day16DirRight
	day16DirDown
	day16DirLeft
)

var (
	day16DR           = [4]int{-1, 0, 1, 0}
	day16DC           = [4]int{0, 1, 0, -1}
	day16SlashRefl    = [4]day16Dir{day16DirRight, day16DirUp, day16DirLeft, day16DirDown}
	day16BackslashRef = [4]day16Dir{day16DirLeft, day16DirDown, day16DirRight, day16DirUp}
)

type day16Beam struct {
	r, c int
	dir  day16Dir
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay16Grid(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := energizedDay16(ctx, grid, 0, 0, day16DirRight)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay16Grid(ctx, input)
	if err != nil {
		return "", err
	}

	rows := len(grid)
	cols := len(grid[0])
	visited := make([]uint8, rows*cols)
	stack := make([]day16Beam, 0, 64)

	best := 0
	tryStart := func(r, c int, dir day16Dir) error {
		var count int
		var err error
		count, stack, err = energizedDay16WithBuf(ctx, grid, r, c, dir, visited, stack)
		if err != nil {
			return err
		}
		if count > best {
			best = count
		}
		return nil
	}

	for c := 0; c < cols; c++ {
		if err := tryStart(0, c, day16DirDown); err != nil {
			return "", err
		}
		if err := tryStart(rows-1, c, day16DirUp); err != nil {
			return "", err
		}
	}

	for r := 0; r < rows; r++ {
		if err := tryStart(r, 0, day16DirRight); err != nil {
			return "", err
		}
		if err := tryStart(r, cols-1, day16DirLeft); err != nil {
			return "", err
		}
	}

	return strconv.Itoa(best), nil
}

func parseDay16Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(rawLines))
	width := -1

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if width < 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2023 day16: ragged grid row %d (got %d, want %d)",
				len(grid)+1, len(line), width)
		}

		row := make([]byte, width)
		for c := 0; c < width; c++ {
			ch := line[c]
			switch ch {
			case '.', '/', '\\', '|', '-':
				row[c] = ch
			default:
				return nil, fmt.Errorf("y2023 day16: invalid tile %q at (%d,%d)",
					ch, len(grid), c)
			}
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2023 day16: empty input")
	}

	return grid, nil
}

func energizedDay16(ctx context.Context, grid [][]byte, startR, startC int, startDir day16Dir) (int, error) {
	rows := len(grid)
	cols := len(grid[0])
	visited := make([]uint8, rows*cols)
	stack := make([]day16Beam, 0, 64)
	count, _, err := energizedDay16WithBuf(ctx, grid, startR, startC, startDir, visited, stack)
	return count, err
}

func energizedDay16WithBuf(ctx context.Context, grid [][]byte, startR, startC int, startDir day16Dir, visited []uint8, stack []day16Beam) (int, []day16Beam, error) {
	rows := len(grid)
	cols := len(grid[0])
	clear(visited)
	stack = stack[:0]
	energized := 0

	push := func(r, c int, dir day16Dir) {
		if r < 0 || r >= rows || c < 0 || c >= cols {
			return
		}
		idx := r*cols + c
		bit := uint8(1) << dir
		if visited[idx]&bit != 0 {
			return
		}
		if visited[idx] == 0 {
			energized++
		}
		visited[idx] |= bit
		stack = append(stack, day16Beam{r: r, c: c, dir: dir})
	}

	push(startR, startC, startDir)

	steps := 0
	for len(stack) > 0 {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, stack, err
			}
		}
		steps++

		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		tile := grid[cur.r][cur.c]
		switch tile {
		case '.':
			push(cur.r+day16DR[cur.dir], cur.c+day16DC[cur.dir], cur.dir)
		case '/':
			nd := day16SlashRefl[cur.dir]
			push(cur.r+day16DR[nd], cur.c+day16DC[nd], nd)
		case '\\':
			nd := day16BackslashRef[cur.dir]
			push(cur.r+day16DR[nd], cur.c+day16DC[nd], nd)
		case '|':
			if cur.dir == day16DirUp || cur.dir == day16DirDown {
				push(cur.r+day16DR[cur.dir], cur.c+day16DC[cur.dir], cur.dir)
			} else {
				push(cur.r+day16DR[day16DirUp], cur.c+day16DC[day16DirUp], day16DirUp)
				push(cur.r+day16DR[day16DirDown], cur.c+day16DC[day16DirDown], day16DirDown)
			}
		case '-':
			if cur.dir == day16DirLeft || cur.dir == day16DirRight {
				push(cur.r+day16DR[cur.dir], cur.c+day16DC[cur.dir], cur.dir)
			} else {
				push(cur.r+day16DR[day16DirLeft], cur.c+day16DC[day16DirLeft], day16DirLeft)
				push(cur.r+day16DR[day16DirRight], cur.c+day16DC[day16DirRight], day16DirRight)
			}
		}
	}

	return energized, stack, nil
}

package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 6, 1, solveDay06Part1)
}

var day06Dirs = [4][2]int{
	{-1, 0}, // up
	{0, 1},  // right
	{1, 0},  // down
	{0, -1}, // left
}

type day06Map struct {
	grid     [][]byte
	rows     int
	cols     int
	startRow int
	startCol int
	startDir int
}

func parseDay06Input(ctx context.Context, input string) (*day06Map, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(rawLines))
	cols := 0
	foundGuard := false
	startRow, startCol, startDir := 0, 0, 0

	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if len(grid) == 0 {
			cols = len(line)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2024 day06: line %d: ragged row length %d, expected %d", i+1, len(line), cols)
		}

		rowIdx := len(grid)
		row := []byte(line)
		for colIdx, ch := range row {
			var dir int
			switch ch {
			case '.', '#':
				continue
			case '^':
				dir = 0
			case '>':
				dir = 1
			case 'v':
				dir = 2
			case '<':
				dir = 3
			default:
				return nil, fmt.Errorf("y2024 day06: line %d col %d: invalid map character %q", i+1, colIdx+1, ch)
			}

			if foundGuard {
				return nil, fmt.Errorf("y2024 day06: line %d col %d: multiple guards in map", i+1, colIdx+1)
			}
			foundGuard = true
			startRow = rowIdx
			startCol = colIdx
			startDir = dir
		}

		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2024 day06: empty map")
	}
	if !foundGuard {
		return nil, fmt.Errorf("y2024 day06: missing guard starting position")
	}

	return &day06Map{
		grid:     grid,
		rows:     len(grid),
		cols:     cols,
		startRow: startRow,
		startCol: startCol,
		startDir: startDir,
	}, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	m, err := parseDay06Input(ctx, input)
	if err != nil {
		return "", err
	}

	seen := make([]uint8, m.rows*m.cols)
	r, c, dir := m.startRow, m.startCol, m.startDir
	seen[r*m.cols+c] = 1 << dir
	visited := 1

	for step := 0; ; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		nr := r + day06Dirs[dir][0]
		nc := c + day06Dirs[dir][1]
		if nr < 0 || nr >= m.rows || nc < 0 || nc >= m.cols {
			break
		}

		if m.grid[nr][nc] == '#' {
			dir = (dir + 1) & 3
			mask := uint8(1 << dir)
			idx := r*m.cols + c
			if seen[idx]&mask != 0 {
				return "", fmt.Errorf("y2024 day06: guard entered a patrol loop")
			}
			seen[idx] |= mask
			continue
		}

		r, c = nr, nc
		idx := r*m.cols + c
		if seen[idx] == 0 {
			visited++
		}
		mask := uint8(1 << dir)
		if seen[idx]&mask != 0 {
			return "", fmt.Errorf("y2024 day06: guard entered a patrol loop")
		}
		seen[idx] |= mask
	}

	return strconv.Itoa(visited), nil
}

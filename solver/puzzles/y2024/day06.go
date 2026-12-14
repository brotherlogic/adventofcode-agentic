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
	registry.Register(2024, 6, 2, solveDay06Part2)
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

type day06Candidate struct {
	obsR     int
	obsC     int
	startR   int
	startC   int
	startDir int
}

type day06JumpTable struct {
	up    []int
	right []int
	down  []int
	left  []int
}

func buildDay06JumpTable(m *day06Map) *day06JumpTable {
	n := m.rows * m.cols
	jt := &day06JumpTable{
		up:    make([]int, n),
		right: make([]int, n),
		down:  make([]int, n),
		left:  make([]int, n),
	}

	for r := 0; r < m.rows; r++ {
		lastObs := -1
		for c := 0; c < m.cols; c++ {
			jt.left[r*m.cols+c] = lastObs
			if m.grid[r][c] == '#' {
				lastObs = c
			}
		}
		nextObs := m.cols
		for c := m.cols - 1; c >= 0; c-- {
			jt.right[r*m.cols+c] = nextObs
			if m.grid[r][c] == '#' {
				nextObs = c
			}
		}
	}

	for c := 0; c < m.cols; c++ {
		lastObs := -1
		for r := 0; r < m.rows; r++ {
			jt.up[r*m.cols+c] = lastObs
			if m.grid[r][c] == '#' {
				lastObs = r
			}
		}
		nextObs := m.rows
		for r := m.rows - 1; r >= 0; r-- {
			jt.down[r*m.cols+c] = nextObs
			if m.grid[r][c] == '#' {
				nextObs = r
			}
		}
	}

	return jt
}

func causesDay06Loop(ctx context.Context, m *day06Map, jt *day06JumpTable, cand day06Candidate, seen []uint32, epoch uint32) (bool, error) {
	r, c, dir := cand.startR, cand.startC, cand.startDir
	for step := 0; ; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		idx := r*m.cols + c
		switch dir {
		case 0: // up
			stop := jt.up[idx]
			if c == cand.obsC && cand.obsR < r && cand.obsR > stop {
				stop = cand.obsR
			}
			if stop == -1 {
				return false, nil
			}
			r = stop + 1
		case 1: // right
			stop := jt.right[idx]
			if r == cand.obsR && cand.obsC > c && cand.obsC < stop {
				stop = cand.obsC
			}
			if stop == m.cols {
				return false, nil
			}
			c = stop - 1
		case 2: // down
			stop := jt.down[idx]
			if c == cand.obsC && cand.obsR > r && cand.obsR < stop {
				stop = cand.obsR
			}
			if stop == m.rows {
				return false, nil
			}
			r = stop - 1
		case 3: // left
			stop := jt.left[idx]
			if r == cand.obsR && cand.obsC < c && cand.obsC > stop {
				stop = cand.obsC
			}
			if stop == -1 {
				return false, nil
			}
			c = stop + 1
		}

		state := (r*m.cols+c)*4 + dir
		if seen[state] == epoch {
			return true, nil
		}
		seen[state] = epoch
		dir = (dir + 1) & 3
	}
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	m, err := parseDay06Input(ctx, input)
	if err != nil {
		return "", err
	}

	seenDir := make([]uint8, m.rows*m.cols)
	r, c, dir := m.startRow, m.startCol, m.startDir
	seenDir[r*m.cols+c] = 1 << dir
	candidates := make([]day06Candidate, 0, m.rows+m.cols)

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
			if seenDir[idx]&mask != 0 {
				return "", fmt.Errorf("y2024 day06: guard entered a patrol loop")
			}
			seenDir[idx] |= mask
			continue
		}

		nIdx := nr*m.cols + nc
		if seenDir[nIdx] == 0 {
			candidates = append(candidates, day06Candidate{
				obsR:     nr,
				obsC:     nc,
				startR:   r,
				startC:   c,
				startDir: dir,
			})
		}

		r, c = nr, nc
		mask := uint8(1 << dir)
		if seenDir[nIdx]&mask != 0 {
			return "", fmt.Errorf("y2024 day06: guard entered a patrol loop")
		}
		seenDir[nIdx] |= mask
	}

	jt := buildDay06JumpTable(m)
	seen := make([]uint32, m.rows*m.cols*4)
	var epoch uint32
	count := 0

	for i, cand := range candidates {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		epoch++
		if epoch == 0 {
			clear(seen)
			epoch = 1
		}

		looped, err := causesDay06Loop(ctx, m, jt, cand, seen, epoch)
		if err != nil {
			return "", err
		}
		if looped {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

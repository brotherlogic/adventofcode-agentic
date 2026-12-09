package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22Part1Bursts     = 10000
	day22Part2Bursts     = 10000000
	day22MaxDenseGridDim = 4096
)

const (
	day22StateClean uint8 = iota
	day22StateWeakened
	day22StateInfected
	day22StateFlagged
)

// Directions ordered clockwise: 0=Up, 1=Right, 2=Down, 3=Left.
var (
	day22DR = [4]int{-1, 0, 1, 0}
	day22DC = [4]int{0, 1, 0, -1}
)

type day22Pos struct {
	r int
	c int
}

func init() {
	registry.Register(2017, 22, 1, solveDay22Part1)
	registry.Register(2017, 22, 2, solveDay22Part2)
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	count, err := solveDay22Part1Bursts(ctx, input, day22Part1Bursts)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}

func solveDay22Part1Bursts(ctx context.Context, input string, bursts int) (int, error) {
	if bursts < 0 {
		return 0, fmt.Errorf("y2017 day22: negative burst count %d", bursts)
	}
	infected, center, err := parseDay22Grid(ctx, input)
	if err != nil {
		return 0, err
	}

	pos := center
	dir := 0 // Facing up.
	infections := 0

	for i := 0; i < bursts; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		if _, ok := infected[pos]; ok {
			dir = (dir + 1) & 3
			delete(infected, pos)
		} else {
			dir = (dir + 3) & 3
			infected[pos] = struct{}{}
			infections++
		}

		pos.r += day22DR[dir]
		pos.c += day22DC[dir]
	}

	return infections, nil
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	count, err := solveDay22Part2Bursts(ctx, input, day22Part2Bursts)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(count), nil
}

func solveDay22Part2Bursts(ctx context.Context, input string, bursts int) (int, error) {
	if bursts < 0 {
		return 0, fmt.Errorf("y2017 day22: negative burst count %d", bursts)
	}
	infected, center, err := parseDay22Grid(ctx, input)
	if err != nil {
		return 0, err
	}
	if bursts == 0 {
		return 0, nil
	}

	rows := center.r*2 + 1
	cols := center.c*2 + 1
	maxDim := max(rows, cols)

	if maxDim*2 <= day22MaxDenseGridDim {
		size := 64
		for size < maxDim*2 {
			size *= 2
		}

		grid := make([]uint8, size*size)
		offR := (size - rows) / 2
		offC := (size - cols) / 2
		for pos := range infected {
			grid[(pos.r+offR)*size+(pos.c+offC)] = day22StateInfected
		}

		r := center.r + offR
		c := center.c + offC
		dir := 0 // Facing up.
		infections := 0

		for i := 0; i < bursts; i++ {
			if i&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}

			if r < 0 || r >= size || c < 0 || c >= size {
				if size < day22MaxDenseGridDim {
					newSize := size * 2
					pad := size / 2
					newGrid := make([]uint8, newSize*newSize)
					for row := 0; row < size; row++ {
						copy(newGrid[(row+pad)*newSize+pad:(row+pad)*newSize+pad+size], grid[row*size:(row+1)*size])
					}
					r += pad
					c += pad
					size = newSize
					grid = newGrid
				} else {
					states := make(map[day22Pos]uint8)
					for row := 0; row < size; row++ {
						base := row * size
						for col := 0; col < size; col++ {
							if s := grid[base+col]; s != day22StateClean {
								states[day22Pos{r: row, c: col}] = s
							}
						}
					}
					return solveDay22Part2Sparse(ctx, states, day22Pos{r: r, c: c}, dir, bursts-i, infections)
				}
			}

			idx := r*size + c
			state := grid[idx]
			dir = (dir + int(state) + 3) & 3
			nextState := (state + 1) & 3
			grid[idx] = nextState
			if nextState == day22StateInfected {
				infections++
			}

			r += day22DR[dir]
			c += day22DC[dir]
		}

		return infections, nil
	}

	states := make(map[day22Pos]uint8, len(infected))
	for pos := range infected {
		states[pos] = day22StateInfected
	}
	return solveDay22Part2Sparse(ctx, states, center, 0, bursts, 0)
}

func solveDay22Part2Sparse(ctx context.Context, states map[day22Pos]uint8, pos day22Pos, dir int, remaining int, infections int) (int, error) {
	for i := 0; i < remaining; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		state := states[pos]
		dir = (dir + int(state) + 3) & 3
		nextState := (state + 1) & 3
		if nextState == day22StateClean {
			delete(states, pos)
		} else {
			states[pos] = nextState
		}
		if nextState == day22StateInfected {
			infections++
		}

		pos.r += day22DR[dir]
		pos.c += day22DC[dir]
	}

	return infections, nil
}

func parseDay22Grid(ctx context.Context, input string) (map[day22Pos]struct{}, day22Pos, error) {
	if err := ctx.Err(); err != nil {
		return nil, day22Pos{}, err
	}

	rawLines := strings.Split(input, "\n")
	rows := make([]string, 0, len(rawLines))
	for _, rawLine := range rawLines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		rows = append(rows, line)
	}

	if len(rows) == 0 {
		return nil, day22Pos{}, fmt.Errorf("y2017 day22: empty input")
	}

	width := len(rows[0])
	if len(rows)%2 == 0 || width%2 == 0 {
		return nil, day22Pos{}, fmt.Errorf("y2017 day22: grid dimensions %dx%d must be odd to have a unique center", len(rows), width)
	}

	infected := make(map[day22Pos]struct{})
	for r, row := range rows {
		if len(row) != width {
			return nil, day22Pos{}, fmt.Errorf("y2017 day22: row %d has width %d, expected %d", r, len(row), width)
		}
		for c := 0; c < width; c++ {
			switch row[c] {
			case '#':
				infected[day22Pos{r: r, c: c}] = struct{}{}
			case '.':
			default:
				return nil, day22Pos{}, fmt.Errorf("y2017 day22: invalid cell %q at (%d,%d)", row[c], r, c)
			}
		}
	}

	return infected, day22Pos{r: len(rows) / 2, c: width / 2}, nil
}

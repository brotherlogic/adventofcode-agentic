package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day22Part1Bursts = 10000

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

package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21Part1Steps = 64

func init() {
	registry.Register(2023, 21, 1, solveDay21Part1)
}

type day21Grid struct {
	rows   int
	cols   int
	rocks  []bool
	startR int
	startC int
}

// solveDay21Part1 counts how many garden plots can be reached in exactly 64 steps
// from the starting plot S on a rectangular garden grid.
func solveDay21Part1(ctx context.Context, input string) (string, error) {
	g, err := parseDay21Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay21Reachable(ctx, g, day21Part1Steps)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func parseDay21Input(ctx context.Context, input string) (day21Grid, error) {
	if err := ctx.Err(); err != nil {
		return day21Grid{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var rows int
	var cols int
	var rocks []bool
	startR, startC := -1, -1
	startCount := 0

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day21Grid{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if rows == 0 {
			cols = len(line)
			if cols == 0 {
				return day21Grid{}, fmt.Errorf("y2023 day21: line %d: empty row", i+1)
			}
		} else if len(line) != cols {
			return day21Grid{}, fmt.Errorf("y2023 day21: line %d: expected width %d, got %d", i+1, cols, len(line))
		}

		for c := 0; c < cols; c++ {
			switch line[c] {
			case '.':
				rocks = append(rocks, false)
			case '#':
				rocks = append(rocks, true)
			case 'S':
				rocks = append(rocks, false)
				startR, startC = rows, c
				startCount++
				if startCount > 1 {
					return day21Grid{}, fmt.Errorf("y2023 day21: multiple start positions")
				}
			default:
				return day21Grid{}, fmt.Errorf("y2023 day21: line %d col %d: invalid tile %q", i+1, c+1, line[c])
			}
		}
		rows++
	}

	if rows == 0 {
		return day21Grid{}, fmt.Errorf("y2023 day21: empty input")
	}
	if startCount == 0 {
		return day21Grid{}, fmt.Errorf("y2023 day21: missing start position S")
	}

	return day21Grid{
		rows:   rows,
		cols:   cols,
		rocks:  rocks,
		startR: startR,
		startC: startC,
	}, nil
}

func countDay21Reachable(ctx context.Context, g day21Grid, steps int) (int, error) {
	if steps < 0 {
		return 0, fmt.Errorf("y2023 day21: negative step count %d", steps)
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if steps == 0 {
		return 1, nil
	}

	total := g.rows * g.cols
	dist := make([]int, total)
	for i := range dist {
		dist[i] = -1
	}

	startIdx := g.startR*g.cols + g.startC
	dist[startIdx] = 0
	queue := make([]int, 1, total)
	queue[0] = startIdx

	targetParity := steps % 2
	visitedCount := 1
	reachable := 0
	if targetParity == 0 {
		reachable = 1
	}

	dirs := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		u := queue[head]
		du := dist[u]
		if du == steps {
			continue
		}

		r := u / g.cols
		c := u % g.cols
		nd := du + 1

		for _, d := range dirs {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= g.rows || nc < 0 || nc >= g.cols {
				continue
			}
			v := nr*g.cols + nc
			if g.rocks[v] || dist[v] != -1 {
				continue
			}
			dist[v] = nd
			visitedCount++
			if nd%2 == targetParity {
				reachable++
			}
			queue = append(queue, v)
		}
	}

	// If S has no walkable neighbors, no step can be taken when steps > 0.
	if visitedCount == 1 {
		return 0, nil
	}

	return reachable, nil
}

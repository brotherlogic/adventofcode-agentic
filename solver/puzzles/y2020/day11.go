package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 11, 1, solveDay11Part1)
	registry.Register(2020, 11, 2, solveDay11Part2)
}

func parseDay11Grid(ctx context.Context, input string) ([][]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	grid := make([][]byte, 0, len(lines))
	width := 0

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if width == 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2020 day11: line %d width %d does not match expected width %d", i+1, len(line), width)
		}

		row := make([]byte, width)
		for j := 0; j < width; j++ {
			ch := line[j]
			if ch != '.' && ch != 'L' && ch != '#' {
				return nil, fmt.Errorf("y2020 day11: line %d col %d invalid character %q", i+1, j+1, ch)
			}
			row[j] = ch
		}
		grid = append(grid, row)
	}

	if len(grid) == 0 {
		return nil, fmt.Errorf("y2020 day11: empty input")
	}

	return grid, nil
}

func stepDay11Adjacent(ctx context.Context, cur, next [][]byte) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	rows := len(cur)
	if rows == 0 {
		return false, fmt.Errorf("y2020 day11: empty grid")
	}
	cols := len(cur[0])
	if cols == 0 {
		return false, fmt.Errorf("y2020 day11: empty row")
	}

	changed := false
	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		for c := 0; c < cols; c++ {
			cell := cur[r][c]
			if cell == '.' {
				next[r][c] = '.'
				continue
			}

			occupied := 0
			for dr := -1; dr <= 1; dr++ {
				nr := r + dr
				if nr < 0 || nr >= rows {
					continue
				}
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					nc := c + dc
					if nc < 0 || nc >= cols {
						continue
					}
					if cur[nr][nc] == '#' {
						occupied++
					}
				}
			}

			switch {
			case cell == 'L' && occupied == 0:
				next[r][c] = '#'
				changed = true
			case cell == '#' && occupied >= 4:
				next[r][c] = 'L'
				changed = true
			default:
				next[r][c] = cell
			}
		}
	}

	return changed, nil
}

func simulateDay11Part1(ctx context.Context, grid [][]byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0, fmt.Errorf("y2020 day11: empty grid")
	}

	rows := len(grid)
	cols := len(grid[0])
	cur := make([][]byte, rows)
	next := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		cur[r] = make([]byte, cols)
		copy(cur[r], grid[r])
		next[r] = make([]byte, cols)
	}

	for round := 0; ; round++ {
		if round&63 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		changed, err := stepDay11Adjacent(ctx, cur, next)
		if err != nil {
			return 0, err
		}
		if !changed {
			break
		}
		cur, next = next, cur
	}

	occupied := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if cur[r][c] == '#' {
				occupied++
			}
		}
	}

	return occupied, nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay11Grid(ctx, input)
	if err != nil {
		return "", err
	}

	occupied, err := simulateDay11Part1(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(occupied), nil
}

var day11Dirs = [8][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1}, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

type day11VisibleSeat struct {
	r, c         int
	neighbors    [8][2]int
	numNeighbors int
}

type day11VisibleGraph struct {
	seats []day11VisibleSeat
}

func findDay11FirstVisibleSeat(grid [][]byte, r, c, dr, dc int) (int, int, bool) {
	rows := len(grid)
	cols := len(grid[0])
	nr, nc := r+dr, c+dc
	for nr >= 0 && nr < rows && nc >= 0 && nc < cols {
		if grid[nr][nc] != '.' {
			return nr, nc, true
		}
		nr += dr
		nc += dc
	}
	return 0, 0, false
}

func countDay11VisibleOccupied(grid [][]byte, r, c int) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	occupied := 0
	for _, d := range day11Dirs {
		if nr, nc, ok := findDay11FirstVisibleSeat(grid, r, c, d[0], d[1]); ok && grid[nr][nc] == '#' {
			occupied++
		}
	}
	return occupied
}

func buildDay11VisibleGraph(ctx context.Context, grid [][]byte) (*day11VisibleGraph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return nil, fmt.Errorf("y2020 day11: empty grid")
	}

	rows := len(grid)
	cols := len(grid[0])
	seats := make([]day11VisibleSeat, 0, rows*cols)

	for r := 0; r < rows; r++ {
		if r&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for c := 0; c < cols; c++ {
			if grid[r][c] == '.' {
				continue
			}
			seat := day11VisibleSeat{r: r, c: c}
			for _, d := range day11Dirs {
				if nr, nc, ok := findDay11FirstVisibleSeat(grid, r, c, d[0], d[1]); ok {
					seat.neighbors[seat.numNeighbors] = [2]int{nr, nc}
					seat.numNeighbors++
				}
			}
			seats = append(seats, seat)
		}
	}

	return &day11VisibleGraph{seats: seats}, nil
}

func stepDay11Visible(ctx context.Context, graph *day11VisibleGraph, cur, next [][]byte) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if graph == nil {
		return false, fmt.Errorf("y2020 day11: nil visible graph")
	}

	changed := false
	for i, s := range graph.seats {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		cell := cur[s.r][s.c]
		occupied := 0
		for j := 0; j < s.numNeighbors; j++ {
			n := s.neighbors[j]
			if cur[n[0]][n[1]] == '#' {
				occupied++
			}
		}

		switch {
		case cell == 'L' && occupied == 0:
			next[s.r][s.c] = '#'
			changed = true
		case cell == '#' && occupied >= 5:
			next[s.r][s.c] = 'L'
			changed = true
		default:
			next[s.r][s.c] = cell
		}
	}

	return changed, nil
}

func simulateDay11Part2(ctx context.Context, grid [][]byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0, fmt.Errorf("y2020 day11: empty grid")
	}

	graph, err := buildDay11VisibleGraph(ctx, grid)
	if err != nil {
		return 0, err
	}

	rows := len(grid)
	cols := len(grid[0])
	cur := make([][]byte, rows)
	next := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		cur[r] = make([]byte, cols)
		copy(cur[r], grid[r])
		next[r] = make([]byte, cols)
		copy(next[r], grid[r])
	}

	for round := 0; ; round++ {
		if round&63 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		changed, err := stepDay11Visible(ctx, graph, cur, next)
		if err != nil {
			return 0, err
		}
		if !changed {
			break
		}
		cur, next = next, cur
	}

	occupied := 0
	for _, s := range graph.seats {
		if cur[s.r][s.c] == '#' {
			occupied++
		}
	}

	return occupied, nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay11Grid(ctx, input)
	if err != nil {
		return "", err
	}

	occupied, err := simulateDay11Part2(ctx, grid)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(occupied), nil
}

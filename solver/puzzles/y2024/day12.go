package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 12, 1, solveDay12Part1)
	registry.Register(2024, 12, 2, solveDay12Part2)
}

type day12Grid struct {
	rows   int
	cols   int
	plants []byte
}

// parseDay12Grid parses a rectangular grid of ASCII-letter plant plots.
func parseDay12Grid(ctx context.Context, input string) (*day12Grid, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	rows := 0
	cols := 0
	plants := make([]byte, 0, len(input))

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

		if rows == 0 {
			cols = len(line)
		} else if len(line) != cols {
			return nil, fmt.Errorf("y2024 day12: line %d: ragged row length %d, expected %d", i+1, len(line), cols)
		}

		for colIdx := 0; colIdx < len(line); colIdx++ {
			ch := line[colIdx]
			if !((ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')) {
				return nil, fmt.Errorf("y2024 day12: line %d col %d: invalid plant character %q", i+1, colIdx+1, ch)
			}
			plants = append(plants, ch)
		}

		rows++
	}

	return &day12Grid{
		rows:   rows,
		cols:   cols,
		plants: plants,
	}, nil
}

// solveDay12Part1 computes the sum of area * perimeter across all 4-connected plant regions.
func solveDay12Part1(ctx context.Context, input string) (string, error) {
	grid, err := parseDay12Grid(ctx, input)
	if err != nil {
		return "", err
	}
	if grid.rows == 0 {
		return "0", nil
	}

	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}

	visited := make([]bool, grid.rows*grid.cols)
	queue := make([]int, 0, 64)
	var total int64

	for start := 0; start < len(grid.plants); start++ {
		if start&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if visited[start] {
			continue
		}

		plant := grid.plants[start]
		visited[start] = true
		queue = append(queue[:0], start)

		var area int64
		var perimeter int64

		for head := 0; head < len(queue); head++ {
			idx := queue[head]
			area++

			r := idx / grid.cols
			c := idx % grid.cols

			for d := 0; d < 4; d++ {
				nr, nc := r+dr[d], c+dc[d]
				if nr < 0 || nr >= grid.rows || nc < 0 || nc >= grid.cols {
					perimeter++
					continue
				}

				nb := nr*grid.cols + nc
				if grid.plants[nb] != plant {
					perimeter++
					continue
				}
				if !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}

		total += area * perimeter
	}

	return strconv.FormatInt(total, 10), nil
}

func (g *day12Grid) isPlant(r, c int, plant byte) bool {
	return r >= 0 && r < g.rows && c >= 0 && c < g.cols && g.plants[r*g.cols+c] == plant
}

// solveDay12Part2 computes the sum of area * sides across all 4-connected plant regions.
func solveDay12Part2(ctx context.Context, input string) (string, error) {
	grid, err := parseDay12Grid(ctx, input)
	if err != nil {
		return "", err
	}
	if grid.rows == 0 {
		return "0", nil
	}

	dr := [4]int{-1, 1, 0, 0}
	dc := [4]int{0, 0, -1, 1}

	visited := make([]bool, grid.rows*grid.cols)
	queue := make([]int, 0, 64)
	var total int64

	for start := 0; start < len(grid.plants); start++ {
		if start&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if visited[start] {
			continue
		}

		plant := grid.plants[start]
		visited[start] = true
		queue = append(queue[:0], start)

		var area int64
		var sides int64

		for head := 0; head < len(queue); head++ {
			if head&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			idx := queue[head]
			area++

			r := idx / grid.cols
			c := idx % grid.cols

			up := grid.isPlant(r-1, c, plant)
			down := grid.isPlant(r+1, c, plant)
			left := grid.isPlant(r, c-1, plant)
			right := grid.isPlant(r, c+1, plant)

			if !up && !left {
				sides++
			}
			if !up && !right {
				sides++
			}
			if !down && !left {
				sides++
			}
			if !down && !right {
				sides++
			}

			if up && left && !grid.isPlant(r-1, c-1, plant) {
				sides++
			}
			if up && right && !grid.isPlant(r-1, c+1, plant) {
				sides++
			}
			if down && left && !grid.isPlant(r+1, c-1, plant) {
				sides++
			}
			if down && right && !grid.isPlant(r+1, c+1, plant) {
				sides++
			}

			for d := 0; d < 4; d++ {
				nr, nc := r+dr[d], c+dc[d]
				if nr < 0 || nr >= grid.rows || nc < 0 || nc >= grid.cols {
					continue
				}

				nb := nr*grid.cols + nc
				if grid.plants[nb] != plant || visited[nb] {
					continue
				}
				visited[nb] = true
				queue = append(queue, nb)
			}
		}

		total += area * sides
	}

	return strconv.FormatInt(total, 10), nil
}

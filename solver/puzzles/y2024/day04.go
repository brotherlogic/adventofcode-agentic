package y2024

import (
	"context"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 4, 1, solveDay04Part1)
	registry.Register(2024, 4, 2, solveDay04Part2)
}

func parseDay04Grid(input string) []string {
	rawLines := strings.Split(input, "\n")
	grid := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line != "" {
			grid = append(grid, line)
		}
	}
	return grid
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid := parseDay04Grid(input)

	const target = "XMAS"
	dirs := [8][2]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	var count int64
	for r := 0; r < len(grid); r++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] != target[0] {
				continue
			}
			for _, d := range dirs {
				matched := true
				for k := 1; k < len(target); k++ {
					nr := r + d[0]*k
					nc := c + d[1]*k
					if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[nr]) || grid[nr][nc] != target[k] {
						matched = false
						break
					}
				}
				if matched {
					count++
				}
			}
		}
	}

	return strconv.FormatInt(count, 10), nil
}

func isMASDiagonal(a, b byte) bool {
	return (a == 'M' && b == 'S') || (a == 'S' && b == 'M')
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid := parseDay04Grid(input)

	var count int64
	for r := 1; r+1 < len(grid); r++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for c := 1; c+1 < len(grid[r]); c++ {
			if grid[r][c] != 'A' {
				continue
			}
			if c+1 >= len(grid[r-1]) || c+1 >= len(grid[r+1]) {
				continue
			}
			if isMASDiagonal(grid[r-1][c-1], grid[r+1][c+1]) &&
				isMASDiagonal(grid[r-1][c+1], grid[r+1][c-1]) {
				count++
			}
		}
	}

	return strconv.FormatInt(count, 10), nil
}

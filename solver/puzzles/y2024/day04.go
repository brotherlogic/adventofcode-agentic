package y2024

import (
	"context"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 4, 1, solveDay04Part1)
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rawLines := strings.Split(input, "\n")
	grid := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line != "" {
			grid = append(grid, line)
		}
	}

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

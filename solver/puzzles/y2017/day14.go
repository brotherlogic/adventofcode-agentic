package y2017

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 14, 1, solveDay14Part1)
	registry.Register(2017, 14, 2, solveDay14Part2)
}

func parseDay14Key(input string) (string, error) {
	key := strings.TrimSpace(input)
	if key == "" {
		return "", fmt.Errorf("y2017 day14: empty input")
	}
	if strings.ContainsAny(key, " \t\r\n") {
		return "", fmt.Errorf("y2017 day14: key must be a single token without whitespace")
	}
	return key, nil
}

func buildDay14Grid(ctx context.Context, input string) ([128][16]byte, error) {
	var grid [128][16]byte
	if err := ctx.Err(); err != nil {
		return grid, err
	}

	key, err := parseDay14Key(input)
	if err != nil {
		return grid, err
	}

	for row := 0; row < 128; row++ {
		if err := ctx.Err(); err != nil {
			return grid, err
		}
		hashHex, err := knotHash(ctx, fmt.Sprintf("%s-%d", key, row))
		if err != nil {
			return grid, err
		}
		decoded, err := hex.DecodeString(hashHex)
		if err != nil {
			return grid, fmt.Errorf("y2017 day14: decode knot hash for row %d: %w", row, err)
		}
		if len(decoded) != 16 {
			return grid, fmt.Errorf("y2017 day14: unexpected knot hash length %d for row %d", len(decoded), row)
		}
		copy(grid[row][:], decoded)
	}

	return grid, nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	grid, err := buildDay14Grid(ctx, input)
	if err != nil {
		return "", err
	}

	used := 0
	for row := range grid {
		for _, b := range grid[row] {
			used += bits.OnesCount8(b)
		}
	}

	return strconv.Itoa(used), nil
}

func day14Used(grid *[128][16]byte, r, c int) bool {
	return (grid[r][c/8]>>(7-c%8))&1 == 1
}

func countDay14Regions(ctx context.Context, grid *[128][16]byte) (int, error) {
	var visited [128][128]bool
	type cell struct {
		r, c int
	}
	stack := make([]cell, 0, 256)
	dirs := [4]cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	regions := 0
	for r := 0; r < 128; r++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for c := 0; c < 128; c++ {
			if visited[r][c] || !day14Used(grid, r, c) {
				continue
			}
			regions++
			visited[r][c] = true
			stack = append(stack[:0], cell{r: r, c: c})
			for len(stack) > 0 {
				cur := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range dirs {
					nr, nc := cur.r+d.r, cur.c+d.c
					if nr < 0 || nr >= 128 || nc < 0 || nc >= 128 {
						continue
					}
					if visited[nr][nc] || !day14Used(grid, nr, nc) {
						continue
					}
					visited[nr][nc] = true
					stack = append(stack, cell{r: nr, c: nc})
				}
			}
		}
	}

	return regions, nil
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	grid, err := buildDay14Grid(ctx, input)
	if err != nil {
		return "", err
	}

	regions, err := countDay14Regions(ctx, &grid)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(regions), nil
}

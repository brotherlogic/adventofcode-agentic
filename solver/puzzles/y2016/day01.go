// Package y2016 implements Year 2016 Advent of Code puzzles for the Super Solver.
package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 1, 1, solveDay01Part1)
	registry.Register(2016, 1, 2, solveDay01Part2)
}

type day01Step struct {
	turn   byte
	blocks int
}

func parseDay01Steps(input string) ([]day01Step, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2016 day01: empty input")
	}

	rawTokens := strings.Split(trimmed, ",")
	steps := make([]day01Step, 0, len(rawTokens))
	for i, raw := range rawTokens {
		tok := strings.TrimSpace(raw)
		if len(tok) < 2 {
			return nil, fmt.Errorf("y2016 day01: instruction %d %q is invalid", i+1, tok)
		}

		turn := tok[0]
		if turn != 'L' && turn != 'R' {
			return nil, fmt.Errorf("y2016 day01: instruction %d has invalid turn %q", i+1, turn)
		}

		distStr := tok[1:]
		for j := 0; j < len(distStr); j++ {
			if distStr[j] < '0' || distStr[j] > '9' {
				return nil, fmt.Errorf("y2016 day01: instruction %d has invalid distance %q", i+1, distStr)
			}
		}

		blocks, err := strconv.Atoi(distStr)
		if err != nil {
			return nil, fmt.Errorf("y2016 day01: instruction %d invalid distance %q: %w", i+1, distStr, err)
		}

		steps = append(steps, day01Step{
			turn:   turn,
			blocks: blocks,
		})
	}

	return steps, nil
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	steps, err := parseDay01Steps(input)
	if err != nil {
		return "", err
	}

	// Facing directions in clockwise order: North, East, South, West.
	dx := [4]int{0, 1, 0, -1}
	dy := [4]int{1, 0, -1, 0}

	dir := 0
	x, y := 0, 0
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if step.turn == 'R' {
			dir = (dir + 1) & 3
		} else {
			dir = (dir + 3) & 3
		}
		x += dx[dir] * step.blocks
		y += dy[dir] * step.blocks
	}

	return strconv.Itoa(absInt(x) + absInt(y)), nil
}

type day01Point struct {
	x int
	y int
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	steps, err := parseDay01Steps(input)
	if err != nil {
		return "", err
	}

	// Facing directions in clockwise order: North, East, South, West.
	dx := [4]int{0, 1, 0, -1}
	dy := [4]int{1, 0, -1, 0}

	dir := 0
	x, y := 0, 0
	visited := map[day01Point]struct{}{{x: 0, y: 0}: {}}

	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if step.turn == 'R' {
			dir = (dir + 1) & 3
		} else {
			dir = (dir + 3) & 3
		}

		for i := 0; i < step.blocks; i++ {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			x += dx[dir]
			y += dy[dir]
			pt := day01Point{x: x, y: y}
			if _, seen := visited[pt]; seen {
				return strconv.Itoa(absInt(x) + absInt(y)), nil
			}
			visited[pt] = struct{}{}
		}
	}

	return "", fmt.Errorf("y2016 day01 part 2: no location visited twice")
}

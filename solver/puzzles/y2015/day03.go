package y2015

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 3, 1, solveDay03Part1)
	registry.Register(2015, 3, 2, solveDay03Part2)
}

type day03Point struct {
	x, y int
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	pos := day03Point{}
	visited := map[day03Point]struct{}{
		pos: {},
	}

	for i := 0; i < len(input); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		switch input[i] {
		case '^':
			pos.y++
			visited[pos] = struct{}{}
		case 'v':
			pos.y--
			visited[pos] = struct{}{}
		case '>':
			pos.x++
			visited[pos] = struct{}{}
		case '<':
			pos.x--
			visited[pos] = struct{}{}
		case ' ', '\t', '\r', '\n':
			continue
		default:
			return "", fmt.Errorf("y2015 day03 part1: unexpected character %q at index %d", input[i], i)
		}
	}

	return strconv.Itoa(len(visited)), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	positions := [2]day03Point{{}, {}}
	visited := map[day03Point]struct{}{
		{}: {},
	}
	turn := 0

	for i := 0; i < len(input); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		switch input[i] {
		case '^':
			positions[turn&1].y++
			visited[positions[turn&1]] = struct{}{}
			turn++
		case 'v':
			positions[turn&1].y--
			visited[positions[turn&1]] = struct{}{}
			turn++
		case '>':
			positions[turn&1].x++
			visited[positions[turn&1]] = struct{}{}
			turn++
		case '<':
			positions[turn&1].x--
			visited[positions[turn&1]] = struct{}{}
			turn++
		case ' ', '\t', '\r', '\n':
			continue
		default:
			return "", fmt.Errorf("y2015 day03 part2: unexpected character %q at index %d", input[i], i)
		}
	}

	return strconv.Itoa(len(visited)), nil
}

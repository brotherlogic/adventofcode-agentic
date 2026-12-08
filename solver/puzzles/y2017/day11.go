package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 11, 1, solveDay11Part1)
	registry.Register(2017, 11, 2, solveDay11Part2)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func hexDistance(q, r, s int) int {
	return max(absInt(q), absInt(r), absInt(s))
}

func walkDay11(ctx context.Context, input string) (finalDist int, maxDist int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, 0, fmt.Errorf("y2017 day11: empty input")
	}

	parts := strings.Split(trimmed, ",")
	q, r, s := 0, 0, 0
	for i, part := range parts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		dir := strings.TrimSpace(part)
		if dir == "" {
			return 0, 0, fmt.Errorf("y2017 day11: empty direction at index %d", i)
		}

		switch dir {
		case "n":
			r--
			s++
		case "s":
			r++
			s--
		case "ne":
			q++
			r--
		case "sw":
			q--
			r++
		case "se":
			q++
			s--
		case "nw":
			q--
			s++
		default:
			return 0, 0, fmt.Errorf("y2017 day11: invalid direction %q at index %d", dir, i)
		}

		dist := hexDistance(q, r, s)
		if dist > maxDist {
			maxDist = dist
		}
		finalDist = dist
	}

	return finalDist, maxDist, nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	finalDist, _, err := walkDay11(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(finalDist), nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	_, maxDist, err := walkDay11(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(maxDist), nil
}

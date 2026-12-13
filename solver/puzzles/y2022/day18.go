package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 18, 1, solveDay18Part1)
}

type day18Coord struct {
	x, y, z int
}

var day18Neighbors = [6]day18Coord{
	{1, 0, 0},
	{-1, 0, 0},
	{0, 1, 0},
	{0, -1, 0},
	{0, 0, 1},
	{0, 0, -1},
}

func parseDay18Cubes(ctx context.Context, input string) (map[day18Coord]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	cubes := make(map[day18Coord]struct{}, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 3 {
			return nil, fmt.Errorf("y2022 day18: line %d: expected 3 coordinates, got %d", i+1, len(parts))
		}

		x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return nil, fmt.Errorf("y2022 day18: line %d: invalid x coordinate %q: %w", i+1, parts[0], err)
		}
		y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, fmt.Errorf("y2022 day18: line %d: invalid y coordinate %q: %w", i+1, parts[1], err)
		}
		z, err := strconv.Atoi(strings.TrimSpace(parts[2]))
		if err != nil {
			return nil, fmt.Errorf("y2022 day18: line %d: invalid z coordinate %q: %w", i+1, parts[2], err)
		}

		cubes[day18Coord{x: x, y: y, z: z}] = struct{}{}
	}

	if len(cubes) == 0 {
		return nil, fmt.Errorf("y2022 day18: empty input")
	}

	return cubes, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	cubes, err := parseDay18Cubes(ctx, input)
	if err != nil {
		return "", err
	}

	area := 0
	i := 0
	for c := range cubes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		i++

		for _, d := range day18Neighbors {
			neighbor := day18Coord{x: c.x + d.x, y: c.y + d.y, z: c.z + d.z}
			if _, ok := cubes[neighbor]; !ok {
				area++
			}
		}
	}

	return strconv.Itoa(area), nil
}

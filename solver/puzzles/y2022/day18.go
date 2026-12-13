package y2022

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 18, 1, solveDay18Part1)
	registry.Register(2022, 18, 2, solveDay18Part2)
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

func compressDay18Axis(vals []int) ([]int, map[int]int) {
	slices.Sort(vals)
	coords := slices.Compact(vals)
	index := make(map[int]int, len(coords))
	for i, v := range coords {
		index[v] = i
	}
	return coords, index
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	cubes, err := parseDay18Cubes(ctx, input)
	if err != nil {
		return "", err
	}

	rawX := make([]int, 0, len(cubes)*3)
	rawY := make([]int, 0, len(cubes)*3)
	rawZ := make([]int, 0, len(cubes)*3)
	for c := range cubes {
		rawX = append(rawX, c.x-1, c.x, c.x+1)
		rawY = append(rawY, c.y-1, c.y, c.y+1)
		rawZ = append(rawZ, c.z-1, c.z, c.z+1)
	}

	xs, xIdx := compressDay18Axis(rawX)
	ys, yIdx := compressDay18Axis(rawY)
	zs, zIdx := compressDay18Axis(rawZ)

	nx, ny, nz := len(xs), len(ys), len(zs)
	const (
		cellUnvisitedAir uint8 = 0
		cellExteriorAir  uint8 = 1
		cellLava         uint8 = 2
	)

	grid := make([]uint8, nx*ny*nz)
	strideY := nz
	strideX := ny * nz

	for c := range cubes {
		ix, iy, iz := xIdx[c.x], yIdx[c.y], zIdx[c.z]
		grid[ix*strideX+iy*strideY+iz] = cellLava
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	type gridCell struct {
		x, y, z int
	}

	grid[0] = cellExteriorAir
	queue := make([]gridCell, 1, nx*ny)
	queue[0] = gridCell{0, 0, 0}

	area := 0
	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		cur := queue[head]
		for _, d := range day18Neighbors {
			nxIdx, nyIdx, nzIdx := cur.x+d.x, cur.y+d.y, cur.z+d.z
			if nxIdx < 0 || nxIdx >= nx || nyIdx < 0 || nyIdx >= ny || nzIdx < 0 || nzIdx >= nz {
				continue
			}

			flat := nxIdx*strideX + nyIdx*strideY + nzIdx
			switch grid[flat] {
			case cellLava:
				area++
			case cellUnvisitedAir:
				grid[flat] = cellExteriorAir
				queue = append(queue, gridCell{nxIdx, nyIdx, nzIdx})
			}
		}
	}

	return strconv.Itoa(area), nil
}

package y2020

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17BootCycles = 6

type day17Point3D struct {
	x, y, z int
}

type day17Point4D struct {
	x, y, z, w int
}

func init() {
	registry.Register(2020, 17, 1, solveDay17Part1)
	registry.Register(2020, 17, 2, solveDay17Part2)
}

func parseDay17Input(ctx context.Context, input string) (map[day17Point3D]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	active := make(map[day17Point3D]struct{})
	width := 0
	row := 0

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
			return nil, fmt.Errorf("y2020 day17: line %d width %d does not match expected width %d", i+1, len(line), width)
		}

		for col := 0; col < width; col++ {
			switch line[col] {
			case '#':
				active[day17Point3D{x: col, y: row, z: 0}] = struct{}{}
			case '.':
			default:
				return nil, fmt.Errorf("y2020 day17: line %d col %d invalid character %q", i+1, col+1, line[col])
			}
		}
		row++
	}

	if row == 0 {
		return nil, fmt.Errorf("y2020 day17: empty input")
	}

	return active, nil
}

// simulateDay173D runs the 3D Conway Cubes simulation for the specified number
// of cycles and returns the resulting set of active coordinates.
func simulateDay173D(ctx context.Context, initial map[day17Point3D]struct{}, cycles int) (map[day17Point3D]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cycles < 0 {
		return nil, fmt.Errorf("y2020 day17: negative cycle count %d", cycles)
	}

	active := maps.Clone(initial)
	if active == nil {
		active = make(map[day17Point3D]struct{})
	}

	for cycle := 0; cycle < cycles; cycle++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(active) == 0 {
			break
		}

		neighborCounts := make(map[day17Point3D]int, len(active)*8)
		for p := range active {
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					for dz := -1; dz <= 1; dz++ {
						if dx == 0 && dy == 0 && dz == 0 {
							continue
						}
						neighborCounts[day17Point3D{
							x: p.x + dx,
							y: p.y + dy,
							z: p.z + dz,
						}]++
					}
				}
			}
		}

		next := make(map[day17Point3D]struct{}, len(active))
		for p, count := range neighborCounts {
			if count == 3 {
				next[p] = struct{}{}
			} else if count == 2 {
				if _, wasActive := active[p]; wasActive {
					next[p] = struct{}{}
				}
			}
		}
		active = next
	}

	return active, nil
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	initial, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}

	final, err := simulateDay173D(ctx, initial, day17BootCycles)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(final)), nil
}

func day17Initial4D(initial3D map[day17Point3D]struct{}) map[day17Point4D]struct{} {
	initial4D := make(map[day17Point4D]struct{}, len(initial3D))
	for p := range initial3D {
		initial4D[day17Point4D{x: p.x, y: p.y, z: p.z, w: 0}] = struct{}{}
	}
	return initial4D
}

// simulateDay174D runs the 4D Conway Cubes simulation for the specified number
// of cycles and returns the resulting set of active coordinates.
func simulateDay174D(ctx context.Context, initial map[day17Point4D]struct{}, cycles int) (map[day17Point4D]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if cycles < 0 {
		return nil, fmt.Errorf("y2020 day17: negative cycle count %d", cycles)
	}

	active := maps.Clone(initial)
	if active == nil {
		active = make(map[day17Point4D]struct{})
	}

	for cycle := 0; cycle < cycles; cycle++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(active) == 0 {
			break
		}

		neighborCounts := make(map[day17Point4D]int, len(active)*16)
		for p := range active {
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					for dz := -1; dz <= 1; dz++ {
						for dw := -1; dw <= 1; dw++ {
							if dx == 0 && dy == 0 && dz == 0 && dw == 0 {
								continue
							}
							neighborCounts[day17Point4D{
								x: p.x + dx,
								y: p.y + dy,
								z: p.z + dz,
								w: p.w + dw,
							}]++
						}
					}
				}
			}
		}

		next := make(map[day17Point4D]struct{}, len(active))
		for p, count := range neighborCounts {
			if count == 3 {
				next[p] = struct{}{}
			} else if count == 2 {
				if _, wasActive := active[p]; wasActive {
					next[p] = struct{}{}
				}
			}
		}
		active = next
	}

	return active, nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	initial, err := parseDay17Input(ctx, input)
	if err != nil {
		return "", err
	}

	final, err := simulateDay174D(ctx, day17Initial4D(initial), day17BootCycles)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(final)), nil
}

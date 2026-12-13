package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 22, 1, solveDay22Part1)
	registry.Register(2021, 22, 2, solveDay22Part2)
}

var day22InitBounds = day22Cuboid{
	x1: -50, x2: 50,
	y1: -50, y2: 50,
	z1: -50, z2: 50,
}

type day22Cuboid struct {
	x1, x2 int64
	y1, y2 int64
	z1, z2 int64
}

func (c day22Cuboid) volume() int64 {
	return (c.x2 - c.x1 + 1) * (c.y2 - c.y1 + 1) * (c.z2 - c.z1 + 1)
}

func (c day22Cuboid) intersect(other day22Cuboid) (day22Cuboid, bool) {
	inter := day22Cuboid{
		x1: max(c.x1, other.x1),
		x2: min(c.x2, other.x2),
		y1: max(c.y1, other.y1),
		y2: min(c.y2, other.y2),
		z1: max(c.z1, other.z1),
		z2: min(c.z2, other.z2),
	}
	if inter.x1 > inter.x2 || inter.y1 > inter.y2 || inter.z1 > inter.z2 {
		return day22Cuboid{}, false
	}
	return inter, true
}

func (c day22Cuboid) appendSubtract(dst []day22Cuboid, other day22Cuboid) []day22Cuboid {
	inter, ok := c.intersect(other)
	if !ok {
		return append(dst, c)
	}

	if c.x1 < inter.x1 {
		dst = append(dst, day22Cuboid{c.x1, inter.x1 - 1, c.y1, c.y2, c.z1, c.z2})
	}
	if inter.x2 < c.x2 {
		dst = append(dst, day22Cuboid{inter.x2 + 1, c.x2, c.y1, c.y2, c.z1, c.z2})
	}
	if c.y1 < inter.y1 {
		dst = append(dst, day22Cuboid{inter.x1, inter.x2, c.y1, inter.y1 - 1, c.z1, c.z2})
	}
	if inter.y2 < c.y2 {
		dst = append(dst, day22Cuboid{inter.x1, inter.x2, inter.y2 + 1, c.y2, c.z1, c.z2})
	}
	if c.z1 < inter.z1 {
		dst = append(dst, day22Cuboid{inter.x1, inter.x2, inter.y1, inter.y2, c.z1, inter.z1 - 1})
	}
	if inter.z2 < c.z2 {
		dst = append(dst, day22Cuboid{inter.x1, inter.x2, inter.y1, inter.y2, inter.z2 + 1, c.z2})
	}
	return dst
}

type day22Step struct {
	on     bool
	cuboid day22Cuboid
}

func parseDay22Range(segment, prefix string) (int64, int64, error) {
	if !strings.HasPrefix(segment, prefix) {
		return 0, 0, fmt.Errorf("y2021 day22: expected %q prefix in %q", prefix, segment)
	}
	bounds := strings.Split(strings.TrimPrefix(segment, prefix), "..")
	if len(bounds) != 2 {
		return 0, 0, fmt.Errorf("y2021 day22: invalid range %q", segment)
	}
	lo, err := strconv.ParseInt(bounds[0], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2021 day22: invalid min bound in %q: %w", segment, err)
	}
	hi, err := strconv.ParseInt(bounds[1], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2021 day22: invalid max bound in %q: %w", segment, err)
	}
	if lo > hi {
		return 0, 0, fmt.Errorf("y2021 day22: inverted range %d..%d", lo, hi)
	}
	return lo, hi, nil
}

func parseDay22Input(input string) ([]day22Step, error) {
	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	steps := make([]day22Step, 0, len(lines))

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2021 day22: expected 2 fields in line %q", line)
		}

		var on bool
		switch fields[0] {
		case "on":
			on = true
		case "off":
			on = false
		default:
			return nil, fmt.Errorf("y2021 day22: invalid action %q", fields[0])
		}

		axes := strings.Split(fields[1], ",")
		if len(axes) != 3 {
			return nil, fmt.Errorf("y2021 day22: expected 3 axis ranges in %q", fields[1])
		}

		x1, x2, err := parseDay22Range(axes[0], "x=")
		if err != nil {
			return nil, err
		}
		y1, y2, err := parseDay22Range(axes[1], "y=")
		if err != nil {
			return nil, err
		}
		z1, z2, err := parseDay22Range(axes[2], "z=")
		if err != nil {
			return nil, err
		}

		steps = append(steps, day22Step{
			on:     on,
			cuboid: day22Cuboid{x1: x1, x2: x2, y1: y1, y2: y2, z1: z1, z2: z2},
		})
	}

	if len(steps) == 0 {
		return nil, fmt.Errorf("y2021 day22: empty input")
	}
	return steps, nil
}

func countDay22ActiveCubes(ctx context.Context, steps []day22Step, bounds *day22Cuboid) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var active []day22Cuboid
	var next []day22Cuboid
	iter := 0

	for _, step := range steps {
		c := step.cuboid
		if bounds != nil {
			clipped, ok := c.intersect(*bounds)
			if !ok {
				continue
			}
			c = clipped
		}

		next = next[:0]
		for _, a := range active {
			iter++
			if iter&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}
			next = a.appendSubtract(next, c)
		}
		if step.on {
			next = append(next, c)
		}
		active, next = next, active
	}

	var total int64
	for _, a := range active {
		total += a.volume()
	}
	return total, nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	return solveDay22(ctx, input, &day22InitBounds)
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	return solveDay22(ctx, input, nil)
}

func solveDay22(ctx context.Context, input string, bounds *day22Cuboid) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	steps, err := parseDay22Input(input)
	if err != nil {
		return "", err
	}

	total, err := countDay22ActiveCubes(ctx, steps, bounds)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(total, 10), nil
}

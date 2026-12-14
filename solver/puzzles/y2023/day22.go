package y2023

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 22, 1, solveDay22Part1)
}

type day22Brick struct {
	x1, y1, z1 int
	x2, y2, z2 int
}

type day22XY struct {
	x, y int
}

type day22TopCell struct {
	settledZ int
	initZ2   int
	id       int
}

// solveDay22Part1 settles the falling 3D sand bricks and counts how many bricks
// can be safely disintegrated individually without causing any other brick to fall.
func solveDay22Part1(ctx context.Context, input string) (string, error) {
	bricks, err := parseDay22Input(ctx, input)
	if err != nil {
		return "", err
	}

	safeCount, err := countDay22SafeBricks(ctx, bricks)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(safeCount), nil
}

func parseDay22Point(s string) (int, int, int, error) {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("expected 3 coordinates, got %d", len(parts))
	}

	var coords [3]int
	for i, part := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return 0, 0, 0, fmt.Errorf("invalid coordinate %q: %w", part, err)
		}
		coords[i] = v
	}
	return coords[0], coords[1], coords[2], nil
}

func parseDay22Input(ctx context.Context, input string) ([]day22Brick, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	bricks := make([]day22Brick, 0, len(rawLines))
	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		ends := strings.Split(line, "~")
		if len(ends) != 2 {
			return nil, fmt.Errorf("y2023 day22: line %d: expected two endpoints separated by '~'", i+1)
		}

		x1, y1, z1, err := parseDay22Point(ends[0])
		if err != nil {
			return nil, fmt.Errorf("y2023 day22: line %d start: %w", i+1, err)
		}
		x2, y2, z2, err := parseDay22Point(ends[1])
		if err != nil {
			return nil, fmt.Errorf("y2023 day22: line %d end: %w", i+1, err)
		}

		if x1 > x2 {
			x1, x2 = x2, x1
		}
		if y1 > y2 {
			y1, y2 = y2, y1
		}
		if z1 > z2 {
			z1, z2 = z2, z1
		}

		if z1 < 1 {
			return nil, fmt.Errorf("y2023 day22: line %d: z coordinate %d must be >= 1", i+1, z1)
		}

		diffAxes := 0
		if x1 != x2 {
			diffAxes++
		}
		if y1 != y2 {
			diffAxes++
		}
		if z1 != z2 {
			diffAxes++
		}
		if diffAxes > 1 {
			return nil, fmt.Errorf("y2023 day22: line %d: brick is not axis-aligned", i+1)
		}

		bricks = append(bricks, day22Brick{
			x1: x1, y1: y1, z1: z1,
			x2: x2, y2: y2, z2: z2,
		})
	}

	if len(bricks) == 0 {
		return nil, fmt.Errorf("y2023 day22: empty input")
	}

	return bricks, nil
}

func countDay22SafeBricks(ctx context.Context, bricks []day22Brick) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	sorted := make([]day22Brick, len(bricks))
	copy(sorted, bricks)
	sort.Slice(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.z1 != b.z1 {
			return a.z1 < b.z1
		}
		if a.z2 != b.z2 {
			return a.z2 < b.z2
		}
		if a.x1 != b.x1 {
			return a.x1 < b.x1
		}
		if a.y1 != b.y1 {
			return a.y1 < b.y1
		}
		if a.x2 != b.x2 {
			return a.x2 < b.x2
		}
		return a.y2 < b.y2
	})

	top := make(map[day22XY]day22TopCell)
	// seenSupporter stores the index of the brick currently counting supporters
	// so multi-cell support from the same brick is only counted once.
	seenSupporter := make([]int, len(sorted))
	for i := range seenSupporter {
		seenSupporter[i] = -1
	}
	essential := make([]bool, len(sorted))

	cellOps := 0
	for i, b := range sorted {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		maxZ := 0
		for x := b.x1; x <= b.x2; x++ {
			for y := b.y1; y <= b.y2; y++ {
				cellOps++
				if cellOps&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return 0, err
					}
				}
				cell, ok := top[day22XY{x, y}]
				if !ok {
					continue
				}
				// Because bricks are processed in z1-ascending order, any earlier
				// brick sharing (x, y) overlaps iff its initial z2 reaches b.z1.
				if cell.initZ2 >= b.z1 {
					return 0, fmt.Errorf("y2023 day22: overlapping bricks in snapshot")
				}
				if cell.settledZ > maxZ {
					maxZ = cell.settledZ
				}
			}
		}

		newZ1 := maxZ + 1
		newZ2 := newZ1 + (b.z2 - b.z1)

		supporterCount := 0
		soleSupporter := -1

		for x := b.x1; x <= b.x2; x++ {
			for y := b.y1; y <= b.y2; y++ {
				xy := day22XY{x, y}
				if maxZ > 0 {
					if cell, ok := top[xy]; ok && cell.settledZ == maxZ && seenSupporter[cell.id] != i {
						seenSupporter[cell.id] = i
						supporterCount++
						soleSupporter = cell.id
					}
				}
				top[xy] = day22TopCell{
					settledZ: newZ2,
					initZ2:   b.z2,
					id:       i,
				}
			}
		}

		if supporterCount == 1 {
			essential[soleSupporter] = true
		}
	}

	safe := 0
	for _, isEssential := range essential {
		if !isEssential {
			safe++
		}
	}
	return safe, nil
}

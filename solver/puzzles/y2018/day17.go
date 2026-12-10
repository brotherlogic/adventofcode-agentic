package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day17SpringX = 500

	day17Sand  byte = 0
	day17Clay  byte = 1
	day17Flow  byte = 2
	day17Still byte = 3
)

func init() {
	registry.Register(2018, 17, 1, solveDay17Part1)
	registry.Register(2018, 17, 2, solveDay17Part2)
}

type day17Vein struct {
	x0, x1 int
	y0, y1 int
}

func parseDay17Input(input string) ([]day17Vein, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var veins []day17Vein
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2018 day17: line %d %q: expected 2 comma-separated clauses", i+1, line)
		}

		axis1, v1a, v1b, isRange1, err := parseDay17Clause(parts[0])
		if err != nil {
			return nil, fmt.Errorf("y2018 day17: line %d: %w", i+1, err)
		}
		if isRange1 {
			return nil, fmt.Errorf("y2018 day17: line %d: first coordinate must be a single value", i+1)
		}

		axis2, v2a, v2b, isRange2, err := parseDay17Clause(parts[1])
		if err != nil {
			return nil, fmt.Errorf("y2018 day17: line %d: %w", i+1, err)
		}
		if !isRange2 {
			return nil, fmt.Errorf("y2018 day17: line %d: second coordinate must be a range", i+1)
		}
		if axis1 == axis2 {
			return nil, fmt.Errorf("y2018 day17: line %d: duplicate axis %q", i+1, axis1)
		}

		var vein day17Vein
		if axis1 == 'x' {
			vein = day17Vein{x0: v1a, x1: v1b, y0: v2a, y1: v2b}
		} else {
			vein = day17Vein{x0: v2a, x1: v2b, y0: v1a, y1: v1b}
		}
		veins = append(veins, vein)
	}

	if len(veins) == 0 {
		return nil, fmt.Errorf("y2018 day17: empty input")
	}
	return veins, nil
}

func parseDay17Clause(clause string) (axis byte, lo, hi int, isRange bool, err error) {
	clause = strings.TrimSpace(clause)
	eq := strings.IndexByte(clause, '=')
	if eq <= 0 {
		return 0, 0, 0, false, fmt.Errorf("malformed clause %q", clause)
	}

	lhs := strings.TrimSpace(clause[:eq])
	rhs := strings.TrimSpace(clause[eq+1:])
	if len(lhs) != 1 || (lhs[0] != 'x' && lhs[0] != 'y') {
		return 0, 0, 0, false, fmt.Errorf("invalid axis %q", lhs)
	}
	axis = lhs[0]

	if loStr, hiStr, ok := strings.Cut(rhs, ".."); ok {
		lo, err = strconv.Atoi(strings.TrimSpace(loStr))
		if err != nil {
			return 0, 0, 0, false, fmt.Errorf("invalid range start in %q: %w", clause, err)
		}
		hi, err = strconv.Atoi(strings.TrimSpace(hiStr))
		if err != nil {
			return 0, 0, 0, false, fmt.Errorf("invalid range end in %q: %w", clause, err)
		}
		if lo > hi {
			return 0, 0, 0, false, fmt.Errorf("reversed range %d..%d", lo, hi)
		}
		return axis, lo, hi, true, nil
	}

	val, err := strconv.Atoi(rhs)
	if err != nil {
		return 0, 0, 0, false, fmt.Errorf("invalid coordinate value in %q: %w", clause, err)
	}
	return axis, val, val, false, nil
}

func simulateDay17(ctx context.Context, veins []day17Vein) (reached, settled int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if len(veins) == 0 {
		return 0, 0, fmt.Errorf("y2018 day17: no clay veins provided")
	}

	minClayX, maxClayX := veins[0].x0, veins[0].x1
	minY, maxY := veins[0].y0, veins[0].y1
	for _, v := range veins[1:] {
		if v.x0 < minClayX {
			minClayX = v.x0
		}
		if v.x1 > maxClayX {
			maxClayX = v.x1
		}
		if v.y0 < minY {
			minY = v.y0
		}
		if v.y1 > maxY {
			maxY = v.y1
		}
	}

	if maxY < 0 {
		return 0, 0, nil
	}

	// Extra margin ensures horizontal overflow past extreme clay veins stays in bounds.
	gridMinX := min(minClayX-1, day17SpringX) - 1
	gridMaxX := max(maxClayX+1, day17SpringX) + 1
	width := gridMaxX - gridMinX + 1
	height := maxY + 1

	grid := make([]byte, width*height)
	idx := func(x, y int) int {
		return y*width + (x - gridMinX)
	}
	isSolid := func(x, y int) bool {
		if y > maxY {
			return false
		}
		cell := grid[idx(x, y)]
		return cell == day17Clay || cell == day17Still
	}

	for _, v := range veins {
		yStart := max(0, v.y0)
		for y := yStart; y <= v.y1; y++ {
			for x := v.x0; x <= v.x1; x++ {
				grid[idx(x, y)] = day17Clay
			}
		}
	}

	steps := 0
	var flow func(x, y int) error
	flow = func(x, y int) error {
		if y > maxY {
			return nil
		}
		if grid[idx(x, y)] != day17Sand {
			return nil
		}

		steps++
		if steps&0xff == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		grid[idx(x, y)] = day17Flow
		if err := flow(x, y+1); err != nil {
			return err
		}
		if y+1 > maxY || !isSolid(x, y+1) {
			return nil
		}

		for {
			leftX := x
			leftWall := false
			for leftX-1 >= gridMinX {
				if grid[idx(leftX-1, y)] == day17Clay {
					leftWall = true
					break
				}
				leftX--
				if !isSolid(leftX, y+1) {
					break
				}
			}

			rightX := x
			rightWall := false
			for rightX+1 <= gridMaxX {
				if grid[idx(rightX+1, y)] == day17Clay {
					rightWall = true
					break
				}
				rightX++
				if !isSolid(rightX, y+1) {
					break
				}
			}

			if leftWall && rightWall {
				for cx := leftX; cx <= rightX; cx++ {
					grid[idx(cx, y)] = day17Still
				}
				return nil
			}

			for cx := leftX; cx <= rightX; cx++ {
				grid[idx(cx, y)] = day17Flow
			}

			progress := false
			if !leftWall {
				if grid[idx(leftX, y+1)] == day17Sand {
					if err := flow(leftX, y+1); err != nil {
						return err
					}
				}
				if isSolid(leftX, y+1) {
					progress = true
				}
			}
			if !rightWall {
				if grid[idx(rightX, y+1)] == day17Sand {
					if err := flow(rightX, y+1); err != nil {
						return err
					}
				}
				if isSolid(rightX, y+1) {
					progress = true
				}
			}

			if !progress {
				return nil
			}
		}
	}

	if err := flow(day17SpringX, 0); err != nil {
		return 0, 0, err
	}

	countMinY := max(0, minY)
	for y := countMinY; y <= maxY; y++ {
		rowOffset := y * width
		for c := 0; c < width; c++ {
			switch grid[rowOffset+c] {
			case day17Still:
				settled++
				reached++
			case day17Flow:
				reached++
			}
		}
	}

	return reached, settled, nil
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	veins, err := parseDay17Input(input)
	if err != nil {
		return "", err
	}

	reached, _, err := simulateDay17(ctx, veins)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(reached), nil
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	veins, err := parseDay17Input(input)
	if err != nil {
		return "", err
	}

	_, settled, err := simulateDay17(ctx, veins)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(settled), nil
}

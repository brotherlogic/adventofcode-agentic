package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 6, 1, solveDay06Part1)
}

type day06Point struct {
	x int
	y int
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func parseDay06Points(ctx context.Context, input string) ([]day06Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	pts := make([]day06Point, 0, len(lines))
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		rawX, rawY, ok := strings.Cut(line, ",")
		if !ok || strings.Contains(rawY, ",") {
			return nil, fmt.Errorf("y2018 day06: invalid coordinate line %q", line)
		}

		x, err := strconv.Atoi(strings.TrimSpace(rawX))
		if err != nil {
			return nil, fmt.Errorf("y2018 day06: invalid x coordinate in %q: %w", line, err)
		}
		y, err := strconv.Atoi(strings.TrimSpace(rawY))
		if err != nil {
			return nil, fmt.Errorf("y2018 day06: invalid y coordinate in %q: %w", line, err)
		}

		pts = append(pts, day06Point{x: x, y: y})
	}

	if len(pts) == 0 {
		return nil, fmt.Errorf("y2018 day06: empty input")
	}

	return pts, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	pts, err := parseDay06Points(ctx, input)
	if err != nil {
		return "", err
	}

	minX, maxX := pts[0].x, pts[0].x
	minY, maxY := pts[0].y, pts[0].y
	for _, p := range pts[1:] {
		if p.x < minX {
			minX = p.x
		}
		if p.x > maxX {
			maxX = p.x
		}
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}

	areas := make([]int, len(pts))
	infinite := make([]bool, len(pts))

	// Any coordinate owning a point on the bounding box extends infinitely outward along
	// the orthogonal projection, while finite regions lie strictly inside [minX, maxX] x [minY, maxY].
	for y := minY; y <= maxY; y++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for x := minX; x <= maxX; x++ {
			bestIdx := 0
			bestDist := absInt(x-pts[0].x) + absInt(y-pts[0].y)
			tied := false

			for i := 1; i < len(pts); i++ {
				d := absInt(x-pts[i].x) + absInt(y-pts[i].y)
				if d < bestDist {
					bestDist = d
					bestIdx = i
					tied = false
				} else if d == bestDist {
					tied = true
				}
			}

			if !tied {
				if x == minX || x == maxX || y == minY || y == maxY {
					infinite[bestIdx] = true
				}
				areas[bestIdx]++
			}
		}
	}

	maxArea := 0
	for i, area := range areas {
		if !infinite[i] && area > maxArea {
			maxArea = area
		}
	}

	return strconv.Itoa(maxArea), nil
}

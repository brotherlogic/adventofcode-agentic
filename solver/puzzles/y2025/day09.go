package y2025

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 9, 1, solveDay09Part1)
}

type day09Point struct {
	x int64
	y int64
}

func parseDay09Points(ctx context.Context, input string) ([]day09Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	pts := make([]day09Point, 0, len(lines))
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		parts := strings.Split(trimmed, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2025 day09: line %d: expected X,Y coordinates, got %q", i+1, trimmed)
		}

		x, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day09: line %d: invalid x coordinate: %w", i+1, err)
		}
		y, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2025 day09: line %d: invalid y coordinate: %w", i+1, err)
		}

		pts = append(pts, day09Point{x: x, y: y})
	}

	if len(pts) == 0 {
		return nil, fmt.Errorf("y2025 day09: empty input")
	}

	return pts, nil
}

func day09RectArea(a, b day09Point) (uint64, error) {
	dx := absDiffU64(a.x, b.x)
	dy := absDiffU64(a.y, b.y)
	if dx == math.MaxUint64 || dy == math.MaxUint64 {
		return 0, fmt.Errorf("y2025 day09: coordinate span overflow")
	}

	hi, area := bits.Mul64(dx+1, dy+1)
	if hi != 0 {
		return 0, fmt.Errorf("y2025 day09: rectangle area overflow")
	}
	return area, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	pts, err := parseDay09Points(ctx, input)
	if err != nil {
		return "", err
	}

	if len(pts) < 2 {
		return "", fmt.Errorf("y2025 day09: expected at least 2 red tiles, got %d", len(pts))
	}

	var maxArea uint64
	for i := 0; i < len(pts); i++ {
		if i&31 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		pi := pts[i]
		for j := i + 1; j < len(pts); j++ {
			area, err := day09RectArea(pi, pts[j])
			if err != nil {
				return "", err
			}
			if area > maxArea {
				maxArea = area
			}
		}
	}

	return strconv.FormatUint(maxArea, 10), nil
}

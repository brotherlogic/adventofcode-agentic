package y2025

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 9, 1, solveDay09Part1)
	registry.Register(2025, 9, 2, solveDay09Part2)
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

const (
	day09CellBoundary uint8 = 1 << 0
	day09CellToggle   uint8 = 1 << 1
)

// compressDay09Axis maps each distinct coordinate to a compressed index while
// reserving one intermediate index for any non-empty integer gap between
// adjacent coordinates.
func compressDay09Axis(coords []int64) (map[int64]int, int) {
	sorted := slices.Clone(coords)
	slices.Sort(sorted)
	unique := slices.Compact(sorted)

	idx := make(map[int64]int, len(unique))
	n := 0
	for i, v := range unique {
		idx[v] = n
		n++
		if i+1 < len(unique) && unique[i+1] > v+1 {
			n++
		}
	}
	return idx, n
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	pts, err := parseDay09Points(ctx, input)
	if err != nil {
		return "", err
	}

	if len(pts) < 2 {
		return "", fmt.Errorf("y2025 day09: expected at least 2 red tiles, got %d", len(pts))
	}

	xs := make([]int64, len(pts))
	ys := make([]int64, len(pts))
	for i, p := range pts {
		next := pts[(i+1)%len(pts)]
		if p.x != next.x && p.y != next.y {
			return "", fmt.Errorf("y2025 day09: consecutive red tiles %d and %d are not axis-aligned", i+1, (i+1)%len(pts)+1)
		}
		xs[i] = p.x
		ys[i] = p.y
	}

	xIdx, width := compressDay09Axis(xs)
	yIdx, height := compressDay09Axis(ys)

	px := make([]int, len(pts))
	py := make([]int, len(pts))
	for i, p := range pts {
		px[i] = xIdx[p.x]
		py[i] = yIdx[p.y]
	}

	grid := make([]uint8, height*width)
	for i := range pts {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		next := (i + 1) % len(pts)
		x1, y1 := px[i], py[i]
		x2, y2 := px[next], py[next]

		if y1 == y2 {
			lo, hi := min(x1, x2), max(x1, x2)
			rowOff := y1 * width
			for ix := lo; ix <= hi; ix++ {
				grid[rowOff+ix] |= day09CellBoundary
			}
		} else {
			lo, hi := min(y1, y2), max(y1, y2)
			for iy := lo; iy <= hi; iy++ {
				grid[iy*width+x1] |= day09CellBoundary
			}
			// Half-open [lo, hi) avoids double-counting horizontal vertices in scanline parity.
			for iy := lo; iy < hi; iy++ {
				grid[iy*width+x1] ^= day09CellToggle
			}
		}
	}

	stride := width + 1
	outsidePref := make([]int, (height+1)*stride)
	for iy := 0; iy < height; iy++ {
		if iy&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		inside := false
		rowSum := 0
		gridRow := iy * width
		prevRow := iy * stride
		curRow := (iy + 1) * stride
		for ix := 0; ix < width; ix++ {
			cell := grid[gridRow+ix]
			if (cell&day09CellBoundary) == 0 && !inside {
				rowSum++
			}
			if (cell & day09CellToggle) != 0 {
				inside = !inside
			}
			outsidePref[curRow+ix+1] = outsidePref[prevRow+ix+1] + rowSum
		}
	}

	var maxArea uint64
	for i := 0; i < len(pts); i++ {
		if i&31 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for j := i + 1; j < len(pts); j++ {
			x1, x2 := min(px[i], px[j]), max(px[i], px[j])
			y1, y2 := min(py[i], py[j]), max(py[i], py[j])

			outside := outsidePref[(y2+1)*stride+(x2+1)] -
				outsidePref[y1*stride+(x2+1)] -
				outsidePref[(y2+1)*stride+x1] +
				outsidePref[y1*stride+x1]
			if outside != 0 {
				continue
			}

			area, err := day09RectArea(pts[i], pts[j])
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

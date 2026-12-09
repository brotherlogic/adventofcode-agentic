package y2018

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 6, 1, solveDay06Part1)
	registry.Register(2018, 6, 2, solveDay06Part2)
}

const day06Part2Limit = 10000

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

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	return solveDay06Part2WithLimit(ctx, input, day06Part2Limit)
}

func minDistSum1D(sorted []int) (int, int64) {
	median := sorted[len(sorted)/2]
	var sum int64
	for _, v := range sorted {
		d := int64(median) - int64(v)
		if d < 0 {
			d = -d
		}
		sum += d
	}
	return median, sum
}

func count1DDistances(ctx context.Context, sorted []int, median int, minSum, limit int64) ([]int64, error) {
	counts := make([]int64, int(limit))
	counts[minSum]++

	n := int64(len(sorted))

	k := len(sorted) / 2
	cur := minSum
	c := int64(median)
	for steps := 0; ; steps++ {
		if steps&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for k < len(sorted) && int64(sorted[k]) <= c {
			k++
		}
		cur += 2*int64(k) - n
		if cur >= limit {
			break
		}
		counts[cur]++
		c++
	}

	m := len(sorted) / 2
	cur = minSum
	c = int64(median)
	for steps := 0; ; steps++ {
		if steps&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for m > 0 && int64(sorted[m-1]) >= c {
			m--
		}
		cur += n - 2*int64(m)
		if cur >= limit {
			break
		}
		counts[cur]++
		c--
	}

	return counts, nil
}

func solveDay06Part2WithLimit(ctx context.Context, input string, limit int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	pts, err := parseDay06Points(ctx, input)
	if err != nil {
		return "", err
	}

	if limit <= 0 {
		return "0", nil
	}

	xs := make([]int, len(pts))
	ys := make([]int, len(pts))
	for i, p := range pts {
		xs[i] = p.x
		ys[i] = p.y
	}
	slices.Sort(xs)
	slices.Sort(ys)

	medX, minXSum := minDistSum1D(xs)
	medY, minYSum := minDistSum1D(ys)
	if minXSum+minYSum >= int64(limit) {
		return "0", nil
	}

	xCounts, err := count1DDistances(ctx, xs, medX, minXSum, int64(limit)-minYSum)
	if err != nil {
		return "", err
	}
	yCounts, err := count1DDistances(ctx, ys, medY, minYSum, int64(limit)-minXSum)
	if err != nil {
		return "", err
	}

	for i := 1; i < len(yCounts); i++ {
		yCounts[i] += yCounts[i-1]
	}

	var total int64
	for dx, cnt := range xCounts {
		if cnt == 0 {
			continue
		}
		maxDy := limit - 1 - dx
		if maxDy < 0 {
			continue
		}
		if maxDy >= len(yCounts) {
			maxDy = len(yCounts) - 1
		}
		total += cnt * yCounts[maxDy]
	}

	return strconv.FormatInt(total, 10), nil
}

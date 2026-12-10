package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 25, 1, solveDay25Part1)
}

type day25Point struct {
	x int64
	y int64
	z int64
	t int64
}

func parseDay25Line(line string, lineNum int) (day25Point, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 4 {
		return day25Point{}, fmt.Errorf("y2018 day25: expected 4 coordinates on line %d, got %d", lineNum, len(parts))
	}

	var vals [4]int64
	for i, part := range parts {
		v, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil {
			return day25Point{}, fmt.Errorf("y2018 day25: invalid coordinate %d on line %d: %w", i+1, lineNum, err)
		}
		vals[i] = v
	}

	return day25Point{
		x: vals[0],
		y: vals[1],
		z: vals[2],
		t: vals[3],
	}, nil
}

func parseDay25Input(ctx context.Context, input string) ([]day25Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	points := make([]day25Point, 0, len(lines))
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
		pt, err := parseDay25Line(line, i+1)
		if err != nil {
			return nil, err
		}
		points = append(points, pt)
	}

	if len(points) == 0 {
		return nil, fmt.Errorf("y2018 day25: empty input")
	}
	return points, nil
}

func day25AbsDiff(a, b int64) uint64 {
	if a >= b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

func day25WithinDistance(a, b day25Point, limit uint64) bool {
	var sum uint64
	diffs := [4]uint64{
		day25AbsDiff(a.x, b.x),
		day25AbsDiff(a.y, b.y),
		day25AbsDiff(a.z, b.z),
		day25AbsDiff(a.t, b.t),
	}
	for _, d := range diffs {
		// Check remaining budget before adding so sum + d never overflows uint64.
		if d > limit-sum {
			return false
		}
		sum += d
	}
	return true
}

type day25DSU struct {
	parent []int
	size   []int
}

func newDay25DSU(n int) *day25DSU {
	parent := make([]int, n)
	size := make([]int, n)
	for i := range parent {
		parent[i] = i
		size[i] = 1
	}
	return &day25DSU{parent: parent, size: size}
}

func (d *day25DSU) find(x int) int {
	root := x
	for d.parent[root] != root {
		root = d.parent[root]
	}
	for d.parent[x] != root {
		next := d.parent[x]
		d.parent[x] = root
		x = next
	}
	return root
}

func (d *day25DSU) union(a, b int) bool {
	ra := d.find(a)
	rb := d.find(b)
	if ra == rb {
		return false
	}
	if d.size[ra] < d.size[rb] {
		ra, rb = rb, ra
	}
	d.parent[rb] = ra
	d.size[ra] += d.size[rb]
	return true
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	points, err := parseDay25Input(ctx, input)
	if err != nil {
		return "", err
	}

	dsu := newDay25DSU(len(points))
	components := len(points)

	for i := 0; i < len(points); i++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for j := i + 1; j < len(points); j++ {
			if day25WithinDistance(points[i], points[j], 3) && dsu.union(i, j) {
				components--
			}
		}
	}

	return strconv.Itoa(components), nil
}

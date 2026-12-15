package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14Width        int64 = 101
	day14Height       int64 = 103
	day14Part1Seconds int64 = 100
)

func init() {
	registry.Register(2024, 14, 1, solveDay14Part1)
	registry.Register(2024, 14, 2, solveDay14Part2)
}

type day14Robot struct {
	px, py int64
	vx, vy int64
}

func parseDay14Pair(token, prefix string) (int64, int64, error) {
	rest, ok := strings.CutPrefix(token, prefix)
	if !ok {
		return 0, 0, fmt.Errorf("expected prefix %q in token %q", prefix, token)
	}
	parts := strings.Split(rest, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("expected two comma-separated integers in %q", token)
	}
	x, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x value in %q: %w", token, err)
	}
	y, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y value in %q: %w", token, err)
	}
	return x, y, nil
}

// parseDay14Robots parses lines of "p=x,y v=vx,vy" into robot state records.
func parseDay14Robots(ctx context.Context, input string) ([]day14Robot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	robots := make([]day14Robot, 0, len(rawLines))
	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2024 day14: line %d expected 2 fields, got %d", i+1, len(fields))
		}

		px, py, err := parseDay14Pair(fields[0], "p=")
		if err != nil {
			return nil, fmt.Errorf("y2024 day14: line %d position: %w", i+1, err)
		}
		vx, vy, err := parseDay14Pair(fields[1], "v=")
		if err != nil {
			return nil, fmt.Errorf("y2024 day14: line %d velocity: %w", i+1, err)
		}

		robots = append(robots, day14Robot{
			px: px,
			py: py,
			vx: vx,
			vy: vy,
		})
	}

	return robots, nil
}

func day14Mod(a, m int64) int64 {
	r := a % m
	if r < 0 {
		r += m
	}
	return r
}

// day14PositionAfter computes a robot's wrapped coordinates after seconds steps.
func day14PositionAfter(r day14Robot, width, height, seconds int64) (int64, int64) {
	x := day14Mod(day14Mod(r.px, width)+day14Mod(r.vx, width)*(seconds%width), width)
	y := day14Mod(day14Mod(r.py, height)+day14Mod(r.vy, height)*(seconds%height), height)
	return x, y
}

// solveDay14Part1WithDimensions simulates robots for seconds on a width x height
// wrapping grid and returns the product of the four quadrant counts.
func solveDay14Part1WithDimensions(ctx context.Context, input string, width, height, seconds int64) (string, error) {
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("y2024 day14: invalid grid dimensions %dx%d", width, height)
	}
	if seconds < 0 {
		return "", fmt.Errorf("y2024 day14: negative duration %d", seconds)
	}

	robots, err := parseDay14Robots(ctx, input)
	if err != nil {
		return "", err
	}

	midX := width / 2
	midY := height / 2
	var quadrants [4]int64

	for i, r := range robots {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		x, y := day14PositionAfter(r, width, height, seconds)
		if x == midX || y == midY {
			continue
		}

		idx := 0
		if x > midX {
			idx |= 1
		}
		if y > midY {
			idx |= 2
		}
		quadrants[idx]++
	}

	safetyFactor := quadrants[0] * quadrants[1] * quadrants[2] * quadrants[3]
	return strconv.FormatInt(safetyFactor, 10), nil
}

// solveDay14Part1 returns the safety factor after 100 seconds on the 101x103 grid.
func solveDay14Part1(ctx context.Context, input string) (string, error) {
	return solveDay14Part1WithDimensions(ctx, input, day14Width, day14Height, day14Part1Seconds)
}

func day14GCD(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// solveDay14Part2WithDimensions simulates wrapping robot motion over one full
// grid period and returns the earliest second that maximizes 4-connected occupied
// cell adjacencies, corresponding to the clustered Christmas tree Easter egg.
func solveDay14Part2WithDimensions(ctx context.Context, input string, width, height int64) (string, error) {
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("y2024 day14: invalid grid dimensions %dx%d", width, height)
	}

	robots, err := parseDay14Robots(ctx, input)
	if err != nil {
		return "", err
	}
	if len(robots) == 0 {
		return "0", nil
	}

	period := (width / day14GCD(width, height)) * height
	w := int(width)
	h := int(height)

	n := len(robots)
	xs := make([]int, n)
	ys := make([]int, n)
	vxs := make([]int, n)
	vys := make([]int, n)
	for i, r := range robots {
		xs[i] = int(day14Mod(r.px, width))
		ys[i] = int(day14Mod(r.py, height))
		vxs[i] = int(day14Mod(r.vx, width))
		vys[i] = int(day14Mod(r.vy, height))
	}

	seen := make([]int64, w*h)
	bestAdj := -1
	var bestT int64

	for t := int64(0); t < period; t++ {
		if t&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		stamp := t + 1
		adjEdges := 0
		for i := range xs {
			x := xs[i]
			y := ys[i]
			idx := y*w + x

			if seen[idx] != stamp {
				seen[idx] = stamp
				if x > 0 && seen[idx-1] == stamp {
					adjEdges++
				}
				if x+1 < w && seen[idx+1] == stamp {
					adjEdges++
				}
				if y > 0 && seen[idx-w] == stamp {
					adjEdges++
				}
				if y+1 < h && seen[idx+w] == stamp {
					adjEdges++
				}
			}

			nx := x + vxs[i]
			if nx >= w {
				nx -= w
			}
			xs[i] = nx

			ny := y + vys[i]
			if ny >= h {
				ny -= h
			}
			ys[i] = ny
		}

		if adjEdges > bestAdj {
			bestAdj = adjEdges
			bestT = t
		}
	}

	return strconv.FormatInt(bestT, 10), nil
}

// solveDay14Part2 returns the earliest second when the robots display the Christmas tree Easter egg on the 101x103 grid.
func solveDay14Part2(ctx context.Context, input string) (string, error) {
	return solveDay14Part2WithDimensions(ctx, input, day14Width, day14Height)
}

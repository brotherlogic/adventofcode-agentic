package y2023

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day24Part1MinCoord int64 = 200000000000000
	day24Part1MaxCoord int64 = 400000000000000
)

func init() {
	registry.Register(2023, 24, 1, solveDay24Part1)
}

type day24Hailstone struct {
	px, py, pz int64
	vx, vy, vz int64
}

// solveDay24Part1 parses hailstone trajectories and counts unordered pairs
// whose forward-in-time XY paths intersect inside the Part 1 test area.
func solveDay24Part1(ctx context.Context, input string) (string, error) {
	stones, err := parseDay24Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := countDay24Intersections(ctx, stones, day24Part1MinCoord, day24Part1MaxCoord)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func parseDay24Input(ctx context.Context, input string) ([]day24Hailstone, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	stones := make([]day24Hailstone, 0, len(rawLines))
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

		parts := strings.Split(line, "@")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2023 day24: line %d: expected 'pos @ vel'", i+1)
		}

		pos, err := parseDay24Vec3(parts[0], i+1, "position")
		if err != nil {
			return nil, err
		}
		vel, err := parseDay24Vec3(parts[1], i+1, "velocity")
		if err != nil {
			return nil, err
		}

		stones = append(stones, day24Hailstone{
			px: pos[0],
			py: pos[1],
			pz: pos[2],
			vx: vel[0],
			vy: vel[1],
			vz: vel[2],
		})
	}

	if len(stones) == 0 {
		return nil, fmt.Errorf("y2023 day24: empty input")
	}

	return stones, nil
}

func parseDay24Vec3(raw string, lineNum int, label string) ([3]int64, error) {
	fields := strings.Split(raw, ",")
	if len(fields) != 3 {
		return [3]int64{}, fmt.Errorf("y2023 day24: line %d: expected 3 %s components, got %d", lineNum, label, len(fields))
	}

	var vec [3]int64
	for idx, f := range fields {
		v, err := strconv.ParseInt(strings.TrimSpace(f), 10, 64)
		if err != nil {
			return [3]int64{}, fmt.Errorf("y2023 day24: line %d: invalid %s component %q: %w", lineNum, label, strings.TrimSpace(f), err)
		}
		vec[idx] = v
	}
	return vec, nil
}

func countDay24Intersections(ctx context.Context, stones []day24Hailstone, minCoord, maxCoord int64) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if minCoord > maxCoord {
		return 0, fmt.Errorf("y2023 day24: invalid bounds [%d, %d]", minCoord, maxCoord)
	}

	// Reuse big.Int scratch values across pairs to avoid allocations and preserve exact rational bounds.
	var (
		vx1, vy1, vx2, vy2 big.Int
		dx, dy             big.Int
		det, n1, n2        big.Int
		prod1, prod2       big.Int
		coord, diff        big.Int
		low, high          big.Int
	)

	count := 0
	for i := 0; i < len(stones); i++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		a := stones[i]
		vx1.SetInt64(a.vx)
		vy1.SetInt64(a.vy)

		for j := i + 1; j < len(stones); j++ {
			b := stones[j]
			vx2.SetInt64(b.vx)
			vy2.SetInt64(b.vy)

			// det = vx1*vy2 - vy1*vx2
			prod1.Mul(&vx1, &vy2)
			prod2.Mul(&vy1, &vx2)
			det.Sub(&prod1, &prod2)
			detSign := det.Sign()
			if detSign == 0 {
				continue
			}

			dx.SetInt64(b.px)
			diff.SetInt64(a.px)
			dx.Sub(&dx, &diff)

			dy.SetInt64(b.py)
			diff.SetInt64(a.py)
			dy.Sub(&dy, &diff)

			// n1 = dx*vy2 - dy*vx2 (t1 = n1 / det)
			prod1.Mul(&dx, &vy2)
			prod2.Mul(&dy, &vx2)
			n1.Sub(&prod1, &prod2)
			if n1.Sign()*detSign < 0 {
				continue
			}

			// n2 = dx*vy1 - dy*vx1 (t2 = n2 / det)
			prod1.Mul(&dx, &vy1)
			prod2.Mul(&dy, &vx1)
			n2.Sub(&prod1, &prod2)
			if n2.Sign()*detSign < 0 {
				continue
			}

			if detSign < 0 {
				det.Neg(&det)
				n1.Neg(&n1)
			}

			// Check (minCoord - a.px)*det <= a.vx*n1 <= (maxCoord - a.px)*det
			if !inDay24ScaledBounds(a.px, &vx1, &n1, &det, minCoord, maxCoord, &coord, &diff, &low, &high, &prod1) {
				continue
			}

			// Check (minCoord - a.py)*det <= a.vy*n1 <= (maxCoord - a.py)*det
			if !inDay24ScaledBounds(a.py, &vy1, &n1, &det, minCoord, maxCoord, &coord, &diff, &low, &high, &prod1) {
				continue
			}

			count++
		}
	}

	return count, nil
}

func inDay24ScaledBounds(
	origin int64,
	vel, num, det *big.Int,
	minCoord, maxCoord int64,
	coord, diff, low, high, scaled *big.Int,
) bool {
	scaled.Mul(vel, num)

	coord.SetInt64(minCoord)
	diff.SetInt64(origin)
	coord.Sub(coord, diff)
	low.Mul(coord, det)
	if scaled.Cmp(low) < 0 {
		return false
	}

	coord.SetInt64(maxCoord)
	coord.Sub(coord, diff)
	high.Mul(coord, det)
	return scaled.Cmp(high) <= 0
}

package y2021

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 17, 1, solveDay17Part1)
}

type day17Target struct {
	xMin int64
	xMax int64
	yMin int64
	yMax int64
}

func parseDay17Range(token, prefix string) (int64, int64, error) {
	trimmed := strings.TrimSpace(token)
	if !strings.HasPrefix(trimmed, prefix) {
		return 0, 0, fmt.Errorf("y2021 day17: expected %q prefix in %q", prefix, trimmed)
	}
	raw := strings.TrimPrefix(trimmed, prefix)
	bounds := strings.Split(raw, "..")
	if len(bounds) != 2 {
		return 0, 0, fmt.Errorf("y2021 day17: invalid range %q", trimmed)
	}
	lo, err := strconv.ParseInt(strings.TrimSpace(bounds[0]), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2021 day17: invalid lower bound %q: %w", bounds[0], err)
	}
	hi, err := strconv.ParseInt(strings.TrimSpace(bounds[1]), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2021 day17: invalid upper bound %q: %w", bounds[1], err)
	}
	if lo > hi {
		return 0, 0, fmt.Errorf("y2021 day17: reversed range %d..%d", lo, hi)
	}
	return lo, hi, nil
}

func parseDay17Target(input string) (day17Target, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return day17Target{}, fmt.Errorf("y2021 day17: empty input")
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return day17Target{}, fmt.Errorf("y2021 day17: unexpected multi-line input")
	}

	const header = "target area:"
	if !strings.HasPrefix(trimmed, header) {
		return day17Target{}, fmt.Errorf("y2021 day17: missing %q prefix", header)
	}
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, header))
	parts := strings.Split(rest, ",")
	if len(parts) != 2 {
		return day17Target{}, fmt.Errorf("y2021 day17: expected 2 coordinate ranges, got %d", len(parts))
	}

	xMin, xMax, err := parseDay17Range(parts[0], "x=")
	if err != nil {
		return day17Target{}, err
	}
	yMin, yMax, err := parseDay17Range(parts[1], "y=")
	if err != nil {
		return day17Target{}, err
	}

	return day17Target{
		xMin: xMin,
		xMax: xMax,
		yMin: yMin,
		yMax: yMax,
	}, nil
}

func day17MinStoppingVX(lo int64) int64 {
	k := int64(math.Sqrt(float64(lo) * 2))
	if k < 1 {
		k = 1
	}
	for k*(k+1)/2 < lo {
		k++
	}
	for k > 1 && (k-1)*k/2 >= lo {
		k--
	}
	return k
}

func day17NormalizedXBounds(target day17Target) (lo, hi int64) {
	if target.xMin > 0 {
		return target.xMin, target.xMax
	}
	return -target.xMax, -target.xMin
}

func day17HasValidX(target day17Target, kMin, t int64) bool {
	if target.xMin <= 0 && target.xMax >= 0 {
		return true
	}

	lo, hi := day17NormalizedXBounds(target)

	// Probe stopped horizontally (1 <= vx0 <= t).
	if kMin <= t && kMin*(kMin+1)/2 <= hi {
		return true
	}

	// Probe still moving horizontally (vx0 > t): x(t) = t*vx0 - t*(t-1)/2.
	// Minimum possible x(t) for vx0 >= t+1 is (t+1)*(t+2)/2 - 1 = t*(t+3)/2.
	if t <= hi && t <= 3_000_000_000 && t*(t+3)/2 <= hi {
		tri := t * (t - 1) / 2
		vxLow := (lo + tri + t - 1) / t
		vxHigh := (hi + tri) / t
		if vxLow < t+1 {
			vxLow = t + 1
		}
		if vxLow <= vxHigh {
			return true
		}
	}

	return false
}

func day17FloorDiv(a, b int64) int64 {
	q := a / b
	r := a % b
	if r < 0 {
		q--
	}
	return q
}

func day17CeilDiv(a, b int64) int64 {
	q := a / b
	r := a % b
	if r > 0 {
		q++
	}
	return q
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	target, err := parseDay17Target(input)
	if err != nil {
		return "", err
	}

	var lo, hi, kMin int64
	hasStoppingX := target.xMin <= 0 && target.xMax >= 0
	if !hasStoppingX {
		lo, hi = day17NormalizedXBounds(target)
		kMin = day17MinStoppingVX(lo)
		hasStoppingX = kMin*(kMin+1)/2 <= hi
	}

	if target.yMax < 0 {
		iter := 0
		for vy0 := -target.yMin - 1; vy0 >= target.yMin; vy0-- {
			if iter&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			iter++

			var t, y, vy int64
			if vy0 > 0 {
				// Fast-forward past the symmetric arc back to y=0 at t = 2*vy0 + 1.
				t = 2*vy0 + 1
				y = 0
				vy = -vy0 - 1
			} else {
				t = 0
				y = 0
				vy = vy0
			}

			for y >= target.yMin {
				t++
				y += vy
				vy--
				if y >= target.yMin && y <= target.yMax && day17HasValidX(target, kMin, t) {
					if vy0 <= 0 {
						return "0", nil
					}
					return strconv.FormatInt(vy0*(vy0+1)/2, 10), nil
				}
			}
		}
		return "", fmt.Errorf("y2021 day17: no trajectory reaches target area")
	}

	if target.yMin > 0 {
		iter := 0
		for vy0 := target.yMax; vy0 >= 1; vy0-- {
			if iter&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			iter++

			var t, y int64
			vy := vy0
			for y >= target.yMin || vy > 0 {
				t++
				y += vy
				vy--
				if y >= target.yMin && y <= target.yMax && day17HasValidX(target, kMin, t) {
					return strconv.FormatInt(vy0*(vy0+1)/2, 10), nil
				}
			}
		}
		return "", fmt.Errorf("y2021 day17: no trajectory reaches target area")
	}

	if hasStoppingX {
		return "", fmt.Errorf("y2021 day17: unbounded maximum height for target containing y=0")
	}

	found := false
	bestVy := int64(0)
	iter := 0
	for t := int64(1); t <= hi && t <= 3_000_000_000 && t*(t+3)/2 <= hi; t++ {
		if iter&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iter++

		if !day17HasValidX(target, kMin, t) {
			continue
		}
		tri := t * (t - 1) / 2
		minVy := day17CeilDiv(target.yMin+tri, t)
		maxVy := day17FloorDiv(target.yMax+tri, t)
		if minVy <= maxVy {
			if !found || maxVy > bestVy {
				bestVy = maxVy
				found = true
			}
		}
	}

	if !found {
		return "", fmt.Errorf("y2021 day17: no trajectory reaches target area")
	}
	if bestVy <= 0 {
		return "0", nil
	}
	return strconv.FormatInt(bestVy*(bestVy+1)/2, 10), nil
}

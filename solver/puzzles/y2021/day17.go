package y2021

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 17, 1, solveDay17Part1)
	registry.Register(2021, 17, 2, solveDay17Part2)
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

type day17Interval struct {
	lo int64
	hi int64
}

type day17Rect struct {
	xLo int64
	xHi int64
	yLo int64
	yHi int64
}

func day17MaxStoppingVX(hi int64) int64 {
	k := int64(math.Sqrt(float64(hi) * 2))
	for (k+1)*(k+2)/2 <= hi {
		k++
	}
	for k > 0 && k*(k+1)/2 > hi {
		k--
	}
	return k
}

func day17AppendPositiveVXIntervals(dst []day17Interval, lo, hi, kMin, kMax, t int64) []day17Interval {
	if lo <= 0 || lo > hi {
		return dst
	}

	// Probe stopped horizontally (1 <= vx0 <= t).
	stopHi := min(kMax, t)
	if kMin <= stopHi {
		dst = append(dst, day17Interval{lo: kMin, hi: stopHi})
	}

	// Probe still moving horizontally (vx0 >= t+1).
	if t <= hi && t <= 3_000_000_000 && t*(t+3)/2 <= hi {
		tri := t * (t - 1) / 2
		vxLow := (lo + tri + t - 1) / t
		vxHigh := (hi + tri) / t
		if vxLow < t+1 {
			vxLow = t + 1
		}
		if vxLow <= vxHigh {
			dst = append(dst, day17Interval{lo: vxLow, hi: vxHigh})
		}
	}

	return dst
}

type day17XLookup struct {
	hasZero bool
	hasPos  bool
	posLo   int64
	posHi   int64
	posKMin int64
	posKMax int64
	hasNeg  bool
	negLo   int64
	negHi   int64
	negKMin int64
	negKMax int64
}

func newDay17XLookup(target day17Target) day17XLookup {
	xl := day17XLookup{
		hasZero: target.xMin <= 0 && target.xMax >= 0,
	}
	if target.xMax >= 1 {
		xl.hasPos = true
		xl.posLo = max(target.xMin, 1)
		xl.posHi = target.xMax
		xl.posKMin = day17MinStoppingVX(xl.posLo)
		xl.posKMax = day17MaxStoppingVX(xl.posHi)
	}
	if target.xMin <= -1 {
		xl.hasNeg = true
		xl.negLo = max(-target.xMax, 1)
		xl.negHi = -target.xMin
		xl.negKMin = day17MinStoppingVX(xl.negLo)
		xl.negKMax = day17MaxStoppingVX(xl.negHi)
	}
	return xl
}

func (xl day17XLookup) hasStoppingX() bool {
	return xl.hasZero ||
		(xl.hasPos && xl.posKMin <= xl.posKMax) ||
		(xl.hasNeg && xl.negKMin <= xl.negKMax)
}

func (xl day17XLookup) appendValidIntervals(dst []day17Interval, t int64) []day17Interval {
	if xl.hasZero {
		dst = append(dst, day17Interval{lo: 0, hi: 0})
	}
	if xl.hasPos {
		dst = day17AppendPositiveVXIntervals(dst, xl.posLo, xl.posHi, xl.posKMin, xl.posKMax, t)
	}
	if xl.hasNeg {
		var negBuf [2]day17Interval
		negIntervals := day17AppendPositiveVXIntervals(negBuf[:0], xl.negLo, xl.negHi, xl.negKMin, xl.negKMax, t)
		for _, iv := range negIntervals {
			dst = append(dst, day17Interval{lo: -iv.hi, hi: -iv.lo})
		}
	}
	return dst
}

func day17CountMergedIntervals(intervals []day17Interval) int64 {
	if len(intervals) == 0 {
		return 0
	}
	slices.SortFunc(intervals, func(a, b day17Interval) int {
		if c := cmp.Compare(a.lo, b.lo); c != 0 {
			return c
		}
		return cmp.Compare(a.hi, b.hi)
	})

	var total int64
	curLo, curHi := intervals[0].lo, intervals[0].hi
	for _, iv := range intervals[1:] {
		if iv.lo <= curHi+1 {
			if iv.hi > curHi {
				curHi = iv.hi
			}
			continue
		}
		total += curHi - curLo + 1
		curLo, curHi = iv.lo, iv.hi
	}
	total += curHi - curLo + 1
	return total
}

func day17CountUnionRects(rects []day17Rect) int64 {
	if len(rects) == 0 {
		return 0
	}
	ys := make([]int64, 0, 2*len(rects))
	for _, r := range rects {
		ys = append(ys, r.yLo, r.yHi+1)
	}
	slices.Sort(ys)
	ys = slices.Compact(ys)

	var total int64
	xIntervals := make([]day17Interval, 0, len(rects))
	for i := 0; i < len(ys)-1; i++ {
		y := ys[i]
		h := ys[i+1] - y
		xIntervals = xIntervals[:0]
		for _, r := range rects {
			if r.yLo <= y && r.yHi >= y {
				xIntervals = append(xIntervals, day17Interval{lo: r.xLo, hi: r.xHi})
			}
		}
		if len(xIntervals) > 0 {
			total += h * day17CountMergedIntervals(xIntervals)
		}
	}
	return total
}

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	target, err := parseDay17Target(input)
	if err != nil {
		return "", err
	}

	xl := newDay17XLookup(target)
	var intervals []day17Interval

	if target.yMax < 0 {
		var total int64
		iter := 0
		for vy0 := target.yMin; vy0 <= -target.yMin-1; vy0++ {
			if iter&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			iter++

			var t, y, vy int64
			if vy0 > 0 {
				t = 2*vy0 + 1
				y = 0
				vy = -vy0 - 1
			} else {
				t = 0
				y = 0
				vy = vy0
			}

			intervals = intervals[:0]
			for y >= target.yMin {
				t++
				y += vy
				vy--
				if y >= target.yMin && y <= target.yMax {
					intervals = xl.appendValidIntervals(intervals, t)
				}
			}
			total += day17CountMergedIntervals(intervals)
		}
		return strconv.FormatInt(total, 10), nil
	}

	if target.yMin > 0 {
		var total int64
		vyStart := day17MinStoppingVX(target.yMin)
		iter := 0
		for vy0 := vyStart; vy0 <= target.yMax; vy0++ {
			if iter&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			iter++

			var t, y int64
			vy := vy0
			intervals = intervals[:0]
			for y >= target.yMin || vy > 0 {
				t++
				y += vy
				vy--
				if y >= target.yMin && y <= target.yMax {
					intervals = xl.appendValidIntervals(intervals, t)
				}
			}
			total += day17CountMergedIntervals(intervals)
		}
		return strconv.FormatInt(total, 10), nil
	}

	if xl.hasStoppingX() {
		return "", fmt.Errorf("y2021 day17: unbounded velocity count for target containing y=0")
	}

	_, hi := day17NormalizedXBounds(target)
	var rects []day17Rect
	iter := 0
	for t := int64(1); t <= hi && t <= 3_000_000_000 && t*(t+3)/2 <= hi; t++ {
		if iter&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		iter++

		tri := t * (t - 1) / 2
		minVy := day17CeilDiv(target.yMin+tri, t)
		maxVy := day17FloorDiv(target.yMax+tri, t)
		if minVy > maxVy {
			continue
		}

		intervals = xl.appendValidIntervals(intervals[:0], t)
		for _, iv := range intervals {
			rects = append(rects, day17Rect{
				xLo: iv.lo,
				xHi: iv.hi,
				yLo: minVy,
				yHi: maxVy,
			})
		}
	}

	return strconv.FormatInt(day17CountUnionRects(rects), 10), nil
}

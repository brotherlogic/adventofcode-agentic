package y2022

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

const (
	day15Part1TargetY          int64 = 2000000
	day15Part2MaxCoord         int64 = 4000000
	day15Part2TuningMultiplier int64 = 4000000
)

func init() {
	registry.Register(2022, 15, 1, solveDay15Part1)
	registry.Register(2022, 15, 2, solveDay15Part2)
}

type day15Sensor struct {
	sx, sy int64
	bx, by int64
	dist   int64
}

type day15Interval struct {
	start, end int64
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	return solveDay15Part1AtRow(ctx, input, day15Part1TargetY)
}

func solveDay15Part1AtRow(ctx context.Context, input string, targetY int64) (string, error) {
	sensors, err := parseDay15Sensors(ctx, input)
	if err != nil {
		return "", err
	}

	var intervals []day15Interval
	beaconsOnRow := make(map[int64]struct{})

	for _, s := range sensors {
		if s.by == targetY {
			beaconsOnRow[s.bx] = struct{}{}
		}
		dy := day15Abs64(s.sy - targetY)
		if dy <= s.dist {
			rem := s.dist - dy
			intervals = append(intervals, day15Interval{
				start: s.sx - rem,
				end:   s.sx + rem,
			})
		}
	}

	if len(intervals) == 0 {
		return "0", nil
	}

	slices.SortFunc(intervals, func(a, b day15Interval) int {
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		return cmp.Compare(a.end, b.end)
	})

	merged := make([]day15Interval, 0, len(intervals))
	cur := intervals[0]
	for _, iv := range intervals[1:] {
		if iv.start <= cur.end || (cur.end < math.MaxInt64 && iv.start == cur.end+1) {
			if iv.end > cur.end {
				cur.end = iv.end
			}
			continue
		}
		merged = append(merged, cur)
		cur = iv
	}
	merged = append(merged, cur)

	var total int64
	for _, iv := range merged {
		total += iv.end - iv.start + 1
	}

	for bx := range beaconsOnRow {
		for _, iv := range merged {
			if iv.start <= bx && bx <= iv.end {
				total--
				break
			}
		}
	}

	return strconv.FormatInt(total, 10), nil
}

type day15RotatedBox struct {
	uMin, uMax int64
	vMin, vMax int64
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	return solveDay15Part2InBounds(ctx, input, day15Part2MaxCoord)
}

func solveDay15Part2InBounds(ctx context.Context, input string, maxCoord int64) (string, error) {
	if maxCoord < 0 {
		return "", fmt.Errorf("y2022 day15: maxCoord must be non-negative, got %d", maxCoord)
	}

	sensors, err := parseDay15Sensors(ctx, input)
	if err != nil {
		return "", err
	}

	boxes := make([]day15RotatedBox, len(sensors))
	uLimit := 2*maxCoord + 1
	splits := make([]int64, 0, 2*len(sensors)+4)
	splits = append(splits, 0, maxCoord, maxCoord+1, uLimit)

	for i, s := range sensors {
		uCenter := s.sx + s.sy
		vCenter := s.sx - s.sy
		box := day15RotatedBox{
			uMin: uCenter - s.dist,
			uMax: uCenter + s.dist,
			vMin: vCenter - s.dist,
			vMax: vCenter + s.dist,
		}
		boxes[i] = box
		if box.uMin > 0 && box.uMin < uLimit {
			splits = append(splits, box.uMin)
		}
		if box.uMax+1 > 0 && box.uMax+1 < uLimit {
			splits = append(splits, box.uMax+1)
		}
	}

	slices.Sort(splits)
	splits = slices.Compact(splits)

	for i := 0; i+1 < len(splits); i++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		uStart := splits[i]
		uEnd := splits[i+1] - 1

		var candidates [2]int64
		candidateCount := 1
		if uEnd <= maxCoord {
			candidates[0] = uEnd
			if uEnd-1 >= uStart {
				candidates[1] = uEnd - 1
				candidateCount = 2
			}
		} else {
			candidates[0] = uStart
			if uStart+1 <= uEnd {
				candidates[1] = uStart + 1
				candidateCount = 2
			}
		}

		for j := 0; j < candidateCount; j++ {
			u := candidates[j]
			if v, ok := findDay15UncoveredVAtU(u, maxCoord, boxes); ok {
				x := (u + v) / 2
				y := (u - v) / 2
				tuningFreq := x*day15Part2TuningMultiplier + y
				return strconv.FormatInt(tuningFreq, 10), nil
			}
		}
	}

	return "", fmt.Errorf("y2022 day15: no distress beacon position found in [0, %d]", maxCoord)
}

func findDay15UncoveredVAtU(u, maxCoord int64, boxes []day15RotatedBox) (int64, bool) {
	vLow := max(-u, u-2*maxCoord)
	vHigh := min(u, 2*maxCoord-u)
	parity := u & 1

	intervals := make([]day15Interval, 0, len(boxes))
	for _, box := range boxes {
		if u < box.uMin || u > box.uMax {
			continue
		}
		lo := max(box.vMin, vLow)
		hi := min(box.vMax, vHigh)
		if lo&1 != parity {
			lo++
		}
		if hi&1 != parity {
			hi--
		}
		if lo <= hi {
			intervals = append(intervals, day15Interval{start: lo, end: hi})
		}
	}

	slices.SortFunc(intervals, func(a, b day15Interval) int {
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		return cmp.Compare(a.end, b.end)
	})

	cur := vLow
	for _, iv := range intervals {
		if iv.start > cur {
			return cur, true
		}
		if iv.end+2 > cur {
			cur = iv.end + 2
			if cur > vHigh {
				return 0, false
			}
		}
	}

	if cur <= vHigh {
		return cur, true
	}
	return 0, false
}

// parseDay15Sensors parses sensor and closest-beacon reports into slice entries with Manhattan radii.
func parseDay15Sensors(ctx context.Context, input string) ([]day15Sensor, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var sensors []day15Sensor
	for lineIdx, raw := range lines {
		if lineIdx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		s, err := parseDay15Line(trimmed)
		if err != nil {
			return nil, fmt.Errorf("y2022 day15: line %d: %w", lineIdx+1, err)
		}
		sensors = append(sensors, s)
	}

	if len(sensors) == 0 {
		return nil, fmt.Errorf("y2022 day15: empty input")
	}

	return sensors, nil
}

func parseDay15Line(line string) (day15Sensor, error) {
	rest, ok := strings.CutPrefix(line, "Sensor at x=")
	if !ok {
		return day15Sensor{}, fmt.Errorf("expected 'Sensor at x=' prefix in %q", line)
	}

	sxStr, rest, ok := strings.Cut(rest, ", y=")
	if !ok {
		return day15Sensor{}, fmt.Errorf("expected ', y=' in %q", line)
	}

	syStr, rest, ok := strings.Cut(rest, ": closest beacon is at x=")
	if !ok {
		return day15Sensor{}, fmt.Errorf("expected ': closest beacon is at x=' in %q", line)
	}

	bxStr, byStr, ok := strings.Cut(rest, ", y=")
	if !ok {
		return day15Sensor{}, fmt.Errorf("expected beacon ', y=' in %q", line)
	}

	sx, err := strconv.ParseInt(sxStr, 10, 64)
	if err != nil {
		return day15Sensor{}, fmt.Errorf("invalid sensor x %q: %w", sxStr, err)
	}
	sy, err := strconv.ParseInt(syStr, 10, 64)
	if err != nil {
		return day15Sensor{}, fmt.Errorf("invalid sensor y %q: %w", syStr, err)
	}
	bx, err := strconv.ParseInt(bxStr, 10, 64)
	if err != nil {
		return day15Sensor{}, fmt.Errorf("invalid beacon x %q: %w", bxStr, err)
	}
	by, err := strconv.ParseInt(byStr, 10, 64)
	if err != nil {
		return day15Sensor{}, fmt.Errorf("invalid beacon y %q: %w", byStr, err)
	}

	dist := day15Abs64(sx-bx) + day15Abs64(sy-by)
	return day15Sensor{
		sx:   sx,
		sy:   sy,
		bx:   bx,
		by:   by,
		dist: dist,
	}, nil
}

func day15Abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

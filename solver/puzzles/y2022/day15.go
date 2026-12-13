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

const day15Part1TargetY int64 = 2000000

func init() {
	registry.Register(2022, 15, 1, solveDay15Part1)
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

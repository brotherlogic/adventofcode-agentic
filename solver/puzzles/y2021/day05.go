package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 5, 1, solveDay05Part1)
	registry.Register(2021, 5, 2, solveDay05Part2)
}

type day05Point struct {
	x, y int64
}

type day05Segment struct {
	x1, y1, x2, y2 int64
}

func parseDay05Point(raw string, lineNum int) (day05Point, error) {
	coords := strings.Split(raw, ",")
	if len(coords) != 2 {
		return day05Point{}, fmt.Errorf("y2021 day05: line %d invalid point %q", lineNum, strings.TrimSpace(raw))
	}

	xStr := strings.TrimSpace(coords[0])
	yStr := strings.TrimSpace(coords[1])
	x, err := strconv.ParseInt(xStr, 10, 64)
	if err != nil {
		return day05Point{}, fmt.Errorf("y2021 day05: line %d invalid x coordinate %q: %w", lineNum, xStr, err)
	}
	y, err := strconv.ParseInt(yStr, 10, 64)
	if err != nil {
		return day05Point{}, fmt.Errorf("y2021 day05: line %d invalid y coordinate %q: %w", lineNum, yStr, err)
	}

	return day05Point{x: x, y: y}, nil
}

func parseDay05Input(ctx context.Context, input string) ([]day05Segment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	segments := make([]day05Segment, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "->")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2021 day05: line %d invalid segment %q", i+1, line)
		}

		p1, err := parseDay05Point(parts[0], i+1)
		if err != nil {
			return nil, err
		}
		p2, err := parseDay05Point(parts[1], i+1)
		if err != nil {
			return nil, err
		}

		segments = append(segments, day05Segment{
			x1: p1.x,
			y1: p1.y,
			x2: p2.x,
			y2: p2.y,
		})
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("y2021 day05: empty input")
	}

	return segments, nil
}

func signInt64(v int64) int64 {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func absDiffInt64(a, b int64) uint64 {
	if a >= b {
		return uint64(a - b)
	}
	return uint64(b - a)
}

func solveDay05(ctx context.Context, input string, includeDiagonals bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	segments, err := parseDay05Input(ctx, input)
	if err != nil {
		return "", err
	}

	counts := make(map[day05Point]uint8)
	var overlaps int64

	for i, seg := range segments {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if seg.x1 != seg.x2 && seg.y1 != seg.y2 {
			if !includeDiagonals {
				continue
			}
			if absDiffInt64(seg.x2, seg.x1) != absDiffInt64(seg.y2, seg.y1) {
				return "", fmt.Errorf("y2021 day05: segment %d (%d,%d -> %d,%d) is not horizontal, vertical, or 45-degree diagonal", i+1, seg.x1, seg.y1, seg.x2, seg.y2)
			}
		}

		dx := signInt64(seg.x2 - seg.x1)
		dy := signInt64(seg.y2 - seg.y1)

		x, y := seg.x1, seg.y1
		for step := 0; ; step++ {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			p := day05Point{x: x, y: y}
			if counts[p] < 2 {
				counts[p]++
				if counts[p] == 2 {
					overlaps++
				}
			}

			if x == seg.x2 && y == seg.y2 {
				break
			}
			x += dx
			y += dy
		}
	}

	return strconv.FormatInt(overlaps, 10), nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	return solveDay05(ctx, input, false)
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	return solveDay05(ctx, input, true)
}

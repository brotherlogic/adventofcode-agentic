package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 3, 1, solveDay03Part1)
}

type day03Segment struct {
	x1, y1, x2, y2 int64
	horizontal     bool
}

func parseDay03Wire(ctx context.Context, line string) ([]day03Segment, error) {
	parts := strings.Split(line, ",")
	segments := make([]day03Segment, 0, len(parts))

	var x, y int64
	for i, raw := range parts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		tok := strings.TrimSpace(raw)
		if len(tok) < 2 {
			return nil, fmt.Errorf("y2019 day03: invalid move %q at step %d", tok, i)
		}

		dir := tok[0]
		dist, err := strconv.ParseInt(tok[1:], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2019 day03: invalid distance in %q at step %d: %w", tok, i, err)
		}
		if dist <= 0 {
			return nil, fmt.Errorf("y2019 day03: non-positive distance %d in %q at step %d", dist, tok, i)
		}

		nx, ny := x, y
		var horizontal bool
		switch dir {
		case 'U':
			ny += dist
		case 'D':
			ny -= dist
		case 'R':
			nx += dist
			horizontal = true
		case 'L':
			nx -= dist
			horizontal = true
		default:
			return nil, fmt.Errorf("y2019 day03: unknown direction %q at step %d", dir, i)
		}

		segments = append(segments, day03Segment{
			x1:         x,
			y1:         y,
			x2:         nx,
			y2:         ny,
			horizontal: horizontal,
		})
		x, y = nx, ny
	}

	return segments, nil
}

func parseDay03Wires(ctx context.Context, input string) ([]day03Segment, []day03Segment, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")
	lines := make([]string, 0, 2)
	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	if len(lines) != 2 {
		return nil, nil, fmt.Errorf("y2019 day03: expected 2 wire paths, got %d", len(lines))
	}

	wire1, err := parseDay03Wire(ctx, lines[0])
	if err != nil {
		return nil, nil, err
	}
	wire2, err := parseDay03Wire(ctx, lines[1])
	if err != nil {
		return nil, nil, err
	}

	return wire1, wire2, nil
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func minNonOriginAxisDist(fixedCoord, lo, hi int64) (int64, bool) {
	if fixedCoord != 0 {
		var closest int64
		if lo > 0 {
			closest = lo
		} else if hi < 0 {
			closest = -hi
		}
		return abs64(fixedCoord) + closest, true
	}

	if lo > 0 {
		return lo, true
	}
	if hi < 0 {
		return -hi, true
	}
	if lo == 0 && hi == 0 {
		return 0, false
	}
	return 1, true
}

func closestDay03SegmentIntersection(a, b day03Segment) (int64, bool) {
	if a.horizontal != b.horizontal {
		h, v := a, b
		if !a.horizontal {
			h, v = b, a
		}
		hMinX, hMaxX := min(h.x1, h.x2), max(h.x1, h.x2)
		vMinY, vMaxY := min(v.y1, v.y2), max(v.y1, v.y2)
		if v.x1 < hMinX || v.x1 > hMaxX || h.y1 < vMinY || h.y1 > vMaxY {
			return 0, false
		}
		if v.x1 == 0 && h.y1 == 0 {
			return 0, false
		}
		return abs64(v.x1) + abs64(h.y1), true
	}

	if a.horizontal {
		if a.y1 != b.y1 {
			return 0, false
		}
		lo := max(min(a.x1, a.x2), min(b.x1, b.x2))
		hi := min(max(a.x1, a.x2), max(b.x1, b.x2))
		if lo > hi {
			return 0, false
		}
		return minNonOriginAxisDist(a.y1, lo, hi)
	}

	if a.x1 != b.x1 {
		return 0, false
	}
	lo := max(min(a.y1, a.y2), min(b.y1, b.y2))
	hi := min(max(a.y1, a.y2), max(b.y1, b.y2))
	if lo > hi {
		return 0, false
	}
	return minNonOriginAxisDist(a.x1, lo, hi)
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	wire1, wire2, err := parseDay03Wires(ctx, input)
	if err != nil {
		return "", err
	}

	var best int64
	found := false
	checks := 0
	for _, s1 := range wire1 {
		for _, s2 := range wire2 {
			if checks&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			checks++

			if dist, ok := closestDay03SegmentIntersection(s1, s2); ok {
				if !found || dist < best {
					best = dist
					found = true
				}
			}
		}
	}

	if !found {
		return "", fmt.Errorf("y2019 day03: wires do not intersect")
	}

	return strconv.FormatInt(best, 10), nil
}

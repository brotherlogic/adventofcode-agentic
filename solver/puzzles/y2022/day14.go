package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 14, 1, solveDay14Part1)
	registry.Register(2022, 14, 2, solveDay14Part2)
}

type day14Point struct {
	x int
	y int
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	return solveDay14(ctx, input, false)
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	return solveDay14(ctx, input, true)
}

func solveDay14(ctx context.Context, input string, hasFloor bool) (string, error) {
	occupied, maxY, err := parseDay14Rocks(ctx, input)
	if err != nil {
		return "", err
	}

	source := day14Point{x: 500, y: 0}
	floorY := maxY + 2
	if hasFloor && source.y >= floorY {
		return "0", nil
	}
	if _, blocked := occupied[source]; blocked {
		return "0", nil
	}

	settled := 0
	path := []day14Point{source}
	steps := 0

	for len(path) > 0 {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		steps++

		cur := path[len(path)-1]
		if !hasFloor && cur.y >= maxY {
			break
		}

		if !hasFloor || cur.y+1 < floorY {
			candidates := [3]day14Point{
				{x: cur.x, y: cur.y + 1},
				{x: cur.x - 1, y: cur.y + 1},
				{x: cur.x + 1, y: cur.y + 1},
			}

			moved := false
			for _, next := range candidates {
				if _, blocked := occupied[next]; !blocked {
					path = append(path, next)
					moved = true
					break
				}
			}
			if moved {
				continue
			}
		}

		occupied[cur] = struct{}{}
		settled++
		path = path[:len(path)-1]
	}

	return strconv.Itoa(settled), nil
}

// parseDay14Rocks parses rock path lines into an occupied set and tracks the maximum y coordinate.
func parseDay14Rocks(ctx context.Context, input string) (map[day14Point]struct{}, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	occupied := make(map[day14Point]struct{})
	hasPoints := false
	maxY := 0

	for lineIdx, raw := range lines {
		if lineIdx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		parts := strings.Split(trimmed, "->")
		var prev day14Point
		for i, part := range parts {
			pt, err := parseDay14Point(part)
			if err != nil {
				return nil, 0, fmt.Errorf("y2022 day14: line %d point %d: %w", lineIdx+1, i+1, err)
			}

			if !hasPoints {
				maxY = pt.y
				hasPoints = true
			} else if pt.y > maxY {
				maxY = pt.y
			}

			if i == 0 {
				occupied[pt] = struct{}{}
				prev = pt
				continue
			}

			if err := addDay14Segment(occupied, prev, pt); err != nil {
				return nil, 0, fmt.Errorf("y2022 day14: line %d segment %d: %w", lineIdx+1, i, err)
			}
			prev = pt
		}
	}

	if !hasPoints {
		return nil, 0, fmt.Errorf("y2022 day14: empty input")
	}

	return occupied, maxY, nil
}

func parseDay14Point(token string) (day14Point, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return day14Point{}, fmt.Errorf("empty coordinate")
	}

	xStr, yStr, ok := strings.Cut(trimmed, ",")
	if !ok || strings.Contains(yStr, ",") {
		return day14Point{}, fmt.Errorf("invalid coordinate %q", trimmed)
	}

	x, err := strconv.Atoi(strings.TrimSpace(xStr))
	if err != nil {
		return day14Point{}, fmt.Errorf("invalid x coordinate %q: %w", xStr, err)
	}
	y, err := strconv.Atoi(strings.TrimSpace(yStr))
	if err != nil {
		return day14Point{}, fmt.Errorf("invalid y coordinate %q: %w", yStr, err)
	}

	return day14Point{x: x, y: y}, nil
}

func addDay14Segment(occupied map[day14Point]struct{}, a, b day14Point) error {
	if a.x != b.x && a.y != b.y {
		return fmt.Errorf("diagonal segment from (%d,%d) to (%d,%d)", a.x, a.y, b.x, b.y)
	}

	dx := signInt(b.x - a.x)
	dy := signInt(b.y - a.y)

	cur := a
	for {
		occupied[cur] = struct{}{}
		if cur == b {
			break
		}
		cur.x += dx
		cur.y += dy
	}
	return nil
}

func signInt(v int) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}

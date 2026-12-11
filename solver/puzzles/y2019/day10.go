package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 10, 1, solveDay10Part1)
}

type day10Point struct {
	x int
	y int
}

func day10GCD(a, b int) int {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func parseDay10Map(input string) ([]day10Point, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	trimmed := strings.TrimSpace(normalized)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day10: empty input")
	}

	lines := strings.Split(trimmed, "\n")
	width := len(lines[0])
	if width == 0 {
		return nil, fmt.Errorf("y2019 day10: empty first row")
	}

	var asteroids []day10Point
	for y, line := range lines {
		if len(line) == 0 || len(line) != width {
			return nil, fmt.Errorf("y2019 day10: row %d has length %d, expected %d", y, len(line), width)
		}
		for x := 0; x < len(line); x++ {
			switch line[x] {
			case '.':
			case '#':
				asteroids = append(asteroids, day10Point{x: x, y: y})
			default:
				return nil, fmt.Errorf("y2019 day10: invalid character %q at (%d,%d)", line[x], x, y)
			}
		}
	}

	if len(asteroids) == 0 {
		return nil, fmt.Errorf("y2019 day10: no asteroids found in map")
	}

	return asteroids, nil
}

func countDay10Detected(origin day10Point, asteroids []day10Point, seen map[day10Point]struct{}) int {
	clear(seen)
	for _, other := range asteroids {
		if other == origin {
			continue
		}
		dx := other.x - origin.x
		dy := other.y - origin.y
		g := day10GCD(dx, dy)
		seen[day10Point{x: dx / g, y: dy / g}] = struct{}{}
	}
	return len(seen)
}

func findBestDay10Station(ctx context.Context, asteroids []day10Point) (day10Point, int, error) {
	if err := ctx.Err(); err != nil {
		return day10Point{}, 0, err
	}
	if len(asteroids) == 0 {
		return day10Point{}, 0, fmt.Errorf("y2019 day10: no asteroids found in map")
	}

	seen := make(map[day10Point]struct{}, len(asteroids))
	bestPoint := asteroids[0]
	bestCount := -1

	for _, origin := range asteroids {
		if err := ctx.Err(); err != nil {
			return day10Point{}, 0, err
		}
		count := countDay10Detected(origin, asteroids, seen)
		if count > bestCount {
			bestCount = count
			bestPoint = origin
		}
	}

	return bestPoint, bestCount, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	asteroids, err := parseDay10Map(input)
	if err != nil {
		return "", err
	}
	_, bestCount, err := findBestDay10Station(ctx, asteroids)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(bestCount), nil
}

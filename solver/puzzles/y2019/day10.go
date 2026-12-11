package y2019

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 10, 1, solveDay10Part1)
	registry.Register(2019, 10, 2, solveDay10Part2)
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

type day10Target struct {
	point day10Point
	dist2 int64
}

type day10RayGroup struct {
	dir     day10Point
	targets []day10Target
}

func day10RayHalf(d day10Point) int {
	if d.x > 0 || (d.x == 0 && d.y < 0) {
		return 0
	}
	return 1
}

func compareDay10Rays(a, b day10Point) int {
	if c := cmp.Compare(day10RayHalf(a), day10RayHalf(b)); c != 0 {
		return c
	}
	cross := int64(a.x)*int64(b.y) - int64(a.y)*int64(b.x)
	if cross > 0 {
		return -1
	}
	if cross < 0 {
		return 1
	}
	return 0
}

func vaporizationOrderDay10(ctx context.Context, station day10Point, asteroids []day10Point) ([]day10Point, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	byRay := make(map[day10Point][]day10Target, len(asteroids))
	totalTargets := 0
	for _, a := range asteroids {
		if a == station {
			continue
		}
		dx := a.x - station.x
		dy := a.y - station.y
		g := day10GCD(dx, dy)
		dir := day10Point{x: dx / g, y: dy / g}
		dist2 := int64(dx)*int64(dx) + int64(dy)*int64(dy)
		byRay[dir] = append(byRay[dir], day10Target{point: a, dist2: dist2})
		totalTargets++
	}

	groups := make([]day10RayGroup, 0, len(byRay))
	for dir, targets := range byRay {
		slices.SortFunc(targets, func(a, b day10Target) int {
			return cmp.Compare(a.dist2, b.dist2)
		})
		groups = append(groups, day10RayGroup{dir: dir, targets: targets})
	}

	slices.SortFunc(groups, func(a, b day10RayGroup) int {
		return compareDay10Rays(a.dir, b.dir)
	})

	order := make([]day10Point, 0, totalTargets)
	for len(order) < totalTargets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for i := range groups {
			if len(groups[i].targets) == 0 {
				continue
			}
			order = append(order, groups[i].targets[0].point)
			groups[i].targets = groups[i].targets[1:]
		}
	}

	return order, nil
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	asteroids, err := parseDay10Map(input)
	if err != nil {
		return "", err
	}
	station, _, err := findBestDay10Station(ctx, asteroids)
	if err != nil {
		return "", err
	}
	order, err := vaporizationOrderDay10(ctx, station, asteroids)
	if err != nil {
		return "", err
	}
	if len(order) < 200 {
		return "", fmt.Errorf("y2019 day10: only %d asteroids vaporized, need at least 200", len(order))
	}
	target := order[199]
	return strconv.Itoa(target.x*100 + target.y), nil
}

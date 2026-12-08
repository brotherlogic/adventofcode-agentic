package y2016

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 13, 1, solveDay13Part1)
	registry.Register(2016, 13, 2, solveDay13Part2)
}

type day13Point struct {
	x int
	y int
}

type day13QueueNode struct {
	pt   day13Point
	dist int
}

func parseDay13Favorite(input string) (int64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2016 day13: empty input")
	}

	fav, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2016 day13: invalid favorite number %q: %w", trimmed, err)
	}
	if fav < 0 {
		return 0, fmt.Errorf("y2016 day13: favorite number must be non-negative, got %d", fav)
	}

	return fav, nil
}

func isDay13Open(x, y int, fav int64) bool {
	if x < 0 || y < 0 {
		return false
	}

	ix := int64(x)
	iy := int64(y)
	v := ix*ix + 3*ix + 2*ix*iy + iy + iy*iy + fav
	if v < 0 {
		return false
	}

	return bits.OnesCount64(uint64(v))%2 == 0
}

var day13Dirs = [4]day13Point{
	{x: 1, y: 0},
	{x: -1, y: 0},
	{x: 0, y: 1},
	{x: 0, y: -1},
}

func day13ShortestPath(ctx context.Context, fav int64, start, target day13Point) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !isDay13Open(start.x, start.y, fav) {
		return 0, fmt.Errorf("y2016 day13: start (%d,%d) is not an open space", start.x, start.y)
	}
	if !isDay13Open(target.x, target.y, fav) {
		return 0, fmt.Errorf("y2016 day13: target (%d,%d) is not an open space", target.x, target.y)
	}
	if start == target {
		return 0, nil
	}

	queue := []day13QueueNode{{pt: start, dist: 0}}
	visited := map[day13Point]struct{}{start: {}}

	for head, steps := 0, uint64(0); head < len(queue); head, steps = head+1, steps+1 {
		if steps&0xFFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := queue[head]
		for _, d := range day13Dirs {
			nx := cur.pt.x + d.x
			ny := cur.pt.y + d.y
			if nx < 0 || ny < 0 {
				continue
			}

			next := day13Point{x: nx, y: ny}
			if _, seen := visited[next]; seen {
				continue
			}
			if !isDay13Open(nx, ny, fav) {
				continue
			}
			if next == target {
				return cur.dist + 1, nil
			}

			visited[next] = struct{}{}
			queue = append(queue, day13QueueNode{pt: next, dist: cur.dist + 1})
		}
	}

	return 0, fmt.Errorf("y2016 day13: target (%d,%d) unreachable from (%d,%d)", target.x, target.y, start.x, start.y)
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	fav, err := parseDay13Favorite(input)
	if err != nil {
		return "", err
	}

	steps, err := day13ShortestPath(ctx, fav, day13Point{x: 1, y: 1}, day13Point{x: 31, y: 39})
	if err != nil {
		return "", err
	}

	return strconv.Itoa(steps), nil
}

func day13ReachableCount(ctx context.Context, fav int64, start day13Point, maxSteps int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if maxSteps < 0 {
		return 0, fmt.Errorf("y2016 day13: maxSteps must be non-negative, got %d", maxSteps)
	}
	if !isDay13Open(start.x, start.y, fav) {
		return 0, fmt.Errorf("y2016 day13: start (%d,%d) is not an open space", start.x, start.y)
	}
	if maxSteps == 0 {
		return 1, nil
	}

	queue := []day13QueueNode{{pt: start, dist: 0}}
	visited := map[day13Point]struct{}{start: {}}

	for head, steps := 0, uint64(0); head < len(queue); head, steps = head+1, steps+1 {
		if steps&0xFFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := queue[head]
		if cur.dist >= maxSteps {
			continue
		}

		for _, d := range day13Dirs {
			nx := cur.pt.x + d.x
			ny := cur.pt.y + d.y
			if nx < 0 || ny < 0 {
				continue
			}

			next := day13Point{x: nx, y: ny}
			if _, seen := visited[next]; seen {
				continue
			}
			if !isDay13Open(nx, ny, fav) {
				continue
			}

			visited[next] = struct{}{}
			queue = append(queue, day13QueueNode{pt: next, dist: cur.dist + 1})
		}
	}

	return len(visited), nil
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	fav, err := parseDay13Favorite(input)
	if err != nil {
		return "", err
	}

	count, err := day13ReachableCount(ctx, fav, day13Point{x: 1, y: 1}, 50)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

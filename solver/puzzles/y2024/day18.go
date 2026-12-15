package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day18DefaultMaxCoord  = 70
	day18DefaultByteLimit = 1024
)

func init() {
	registry.Register(2024, 18, 1, solveDay18Part1)
}

type day18Coord struct {
	x int
	y int
}

var (
	day18DX = [4]int{1, -1, 0, 0}
	day18DY = [4]int{0, 0, 1, -1}
)

// parseDay18Bytes parses newline-separated "X,Y" byte coordinates.
func parseDay18Bytes(ctx context.Context, input string) ([]day18Coord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	coords := make([]day18Coord, 0, len(lines))
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		parts := strings.Split(trimmed, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2024 day18: line %d expected X,Y coordinate, got %q", i+1, trimmed)
		}

		x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return nil, fmt.Errorf("y2024 day18: line %d invalid x coordinate: %w", i+1, err)
		}
		y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return nil, fmt.Errorf("y2024 day18: line %d invalid y coordinate: %w", i+1, err)
		}

		coords = append(coords, day18Coord{x: x, y: y})
	}

	if len(coords) == 0 {
		return nil, fmt.Errorf("y2024 day18: empty input")
	}

	return coords, nil
}

// day18ShortestPath computes the minimum 4-directional steps from (0,0) to
// (maxCoord,maxCoord) after marking the first byteLimit coordinates as corrupted.
func day18ShortestPath(ctx context.Context, coords []day18Coord, maxCoord, byteLimit int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if maxCoord < 0 {
		return 0, fmt.Errorf("y2024 day18: invalid maxCoord %d", maxCoord)
	}
	if byteLimit < 0 {
		return 0, fmt.Errorf("y2024 day18: invalid byteLimit %d", byteLimit)
	}

	for i, c := range coords {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		if c.x < 0 || c.x > maxCoord || c.y < 0 || c.y > maxCoord {
			return 0, fmt.Errorf("y2024 day18: coordinate (%d,%d) out of bounds [0,%d]", c.x, c.y, maxCoord)
		}
	}

	size := maxCoord + 1
	totalCells := size * size
	corrupted := make([]bool, totalCells)

	limit := min(byteLimit, len(coords))
	for i := 0; i < limit; i++ {
		c := coords[i]
		corrupted[c.y*size+c.x] = true
	}

	target := totalCells - 1
	if corrupted[0] || corrupted[target] {
		return 0, fmt.Errorf("y2024 day18: no path from (0,0) to (%d,%d)", maxCoord, maxCoord)
	}
	if target == 0 {
		return 0, nil
	}

	dist := make([]int, totalCells)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0

	queue := make([]int, 0, totalCells)
	queue = append(queue, 0)

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := queue[head]
		curX := cur % size
		curY := cur / size
		nextDist := dist[cur] + 1

		for dir := 0; dir < 4; dir++ {
			nx := curX + day18DX[dir]
			ny := curY + day18DY[dir]
			if nx < 0 || nx >= size || ny < 0 || ny >= size {
				continue
			}

			nextIdx := ny*size + nx
			if corrupted[nextIdx] || dist[nextIdx] != -1 {
				continue
			}
			if nextIdx == target {
				return nextDist, nil
			}

			dist[nextIdx] = nextDist
			queue = append(queue, nextIdx)
		}
	}

	return 0, fmt.Errorf("y2024 day18: no path from (0,0) to (%d,%d)", maxCoord, maxCoord)
}

func solveDay18Part1WithConfig(ctx context.Context, input string, maxCoord, byteLimit int) (string, error) {
	coords, err := parseDay18Bytes(ctx, input)
	if err != nil {
		return "", err
	}
	steps, err := day18ShortestPath(ctx, coords, maxCoord, byteLimit)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(steps), nil
}

// solveDay18Part1 returns the minimum steps from (0,0) to (70,70) after 1024 bytes fall.
func solveDay18Part1(ctx context.Context, input string) (string, error) {
	return solveDay18Part1WithConfig(ctx, input, day18DefaultMaxCoord, day18DefaultByteLimit)
}

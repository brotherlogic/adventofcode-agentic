package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 9, 1, solveDay09Part1)
	registry.Register(2022, 9, 2, solveDay09Part2)
}

type day09Point struct {
	x, y int
}

type day09Move struct {
	dx, dy, steps int
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	return solveDay09(ctx, input, 2)
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	return solveDay09(ctx, input, 10)
}

func solveDay09(ctx context.Context, input string, knotCount int) (string, error) {
	moves, err := parseDay09Moves(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := simulateDay09Rope(ctx, moves, knotCount)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

// parseDay09Moves parses head motion instructions of the form "<DIR> <STEPS>".
func parseDay09Moves(ctx context.Context, input string) ([]day09Move, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	moves := make([]day09Move, 0, len(lines))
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

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2022 day09: line %d: expected 2 fields, got %d", i+1, len(fields))
		}

		var dx, dy int
		switch fields[0] {
		case "R":
			dx, dy = 1, 0
		case "L":
			dx, dy = -1, 0
		case "U":
			dx, dy = 0, 1
		case "D":
			dx, dy = 0, -1
		default:
			return nil, fmt.Errorf("y2022 day09: line %d: invalid direction %q", i+1, fields[0])
		}

		steps, err := strconv.Atoi(fields[1])
		if err != nil || steps < 0 {
			return nil, fmt.Errorf("y2022 day09: line %d: invalid step count %q", i+1, fields[1])
		}

		moves = append(moves, day09Move{dx: dx, dy: dy, steps: steps})
	}

	if len(moves) == 0 {
		return nil, fmt.Errorf("y2022 day09: empty input")
	}

	return moves, nil
}

// simulateDay09Rope simulates a rope with knotCount knots and returns the number of unique positions visited by the tail.
func simulateDay09Rope(ctx context.Context, moves []day09Move, knotCount int) (int, error) {
	if knotCount < 2 {
		return 0, fmt.Errorf("y2022 day09: invalid knot count %d (must be >= 2)", knotCount)
	}

	knots := make([]day09Point, knotCount)
	visited := map[day09Point]struct{}{
		{0, 0}: {},
	}

	totalSteps := 0
	for _, move := range moves {
		for step := 0; step < move.steps; step++ {
			if totalSteps&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}
			totalSteps++

			knots[0].x += move.dx
			knots[0].y += move.dy

			for k := 1; k < knotCount; k++ {
				dx := knots[k-1].x - knots[k].x
				dy := knots[k-1].y - knots[k].y
				if dx < -1 || dx > 1 || dy < -1 || dy > 1 {
					knots[k].x += day09Sign(dx)
					knots[k].y += day09Sign(dy)
				} else {
					break
				}
			}

			visited[knots[knotCount-1]] = struct{}{}
		}
	}

	return len(visited), nil
}

func day09Sign(v int) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}

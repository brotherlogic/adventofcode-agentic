package y2026

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 2, 1, solveDay02Part1)
	registry.Register(2026, 2, 2, solveDay02Part2)
}

func waypointColorIndex(ch byte) (int, bool) {
	switch ch {
	case 'r':
		return 0, true
	case 'o':
		return 1, true
	case 'y':
		return 2, true
	case 'g':
		return 3, true
	case 'b':
		return 4, true
	case 'v':
		return 5, true
	default:
		return 0, false
	}
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cur := 0
	var total int64
	count := 0

	for i := 0; i < len(input); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		ch := input[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			continue
		}

		target, ok := waypointColorIndex(ch)
		if !ok {
			return "", fmt.Errorf("y2026 day02: invalid waypoint color %q at byte %d", ch, i)
		}

		step := target - cur
		if step <= 0 {
			step += 6
		}
		total += int64(step)
		cur = target
		count++
	}

	if count == 0 {
		return "", fmt.Errorf("y2026 day02: empty input")
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	var counts [6]int64
	var totalCount int64

	for i := 0; i < len(input); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		ch := input[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			continue
		}

		idx, ok := waypointColorIndex(ch)
		if !ok {
			return "", fmt.Errorf("y2026 day02: invalid waypoint color %q at byte %d", ch, i)
		}
		counts[idx]++
		totalCount++
	}

	if totalCount == 0 {
		return "", fmt.Errorf("y2026 day02: empty input")
	}

	cur := 0
	var total int64
	for {
		picked := false
		for step := 6; step >= 1; step-- {
			target := (cur + step) % 6
			if counts[target] > 0 {
				total += int64(step) + (counts[target]-1)*6
				counts[target] = 0
				cur = target
				picked = true
				break
			}
		}
		if !picked {
			break
		}
	}

	return strconv.FormatInt(total, 10), nil
}

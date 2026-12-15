package y2026

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 2, 1, solveDay02Part1)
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

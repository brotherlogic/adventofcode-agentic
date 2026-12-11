package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19Part1GridSize = 50

func init() {
	registry.Register(2019, 19, 1, solveDay19Part1)
}

func probeDay19Point(ctx context.Context, program []int64, x, y int64) (bool, error) {
	if x < 0 || y < 0 {
		return false, fmt.Errorf("y2019 day19: negative coordinate (%d,%d)", x, y)
	}

	outputs, err := runIntcodeDay09(ctx, program, []int64{x, y})
	if err != nil {
		return false, fmt.Errorf("y2019 day19: probe (%d,%d): %w", x, y, err)
	}
	if len(outputs) != 1 {
		return false, fmt.Errorf("y2019 day19: expected single output at (%d,%d), got %d (%v)", x, y, len(outputs), outputs)
	}

	switch outputs[0] {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("y2019 day19: unexpected output %d at (%d,%d)", outputs[0], x, y)
	}
}

func countDay19AffectedPoints(ctx context.Context, program []int64, width, height int) (int, error) {
	if width < 0 || height < 0 {
		return 0, fmt.Errorf("y2019 day19: negative grid dimensions %dx%d", width, height)
	}

	count := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			pulled, err := probeDay19Point(ctx, program, int64(x), int64(y))
			if err != nil {
				return 0, err
			}
			if pulled {
				count++
			}
		}
	}

	return count, nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day19: %w", err)
	}

	count, err := countDay19AffectedPoints(ctx, program, day19Part1GridSize, day19Part1GridSize)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 12, 1, solveDay12Part1)
	registry.Register(2020, 12, 2, solveDay12Part2)
}

type day12Instruction struct {
	action byte
	value  int64
}

func parseDay12Instructions(ctx context.Context, input string) ([]day12Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	insts := make([]day12Instruction, 0, len(lines))

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if len(line) < 2 {
			return nil, fmt.Errorf("y2020 day12: line %d too short: %q", i+1, line)
		}

		action := line[0]
		switch action {
		case 'N', 'S', 'E', 'W', 'L', 'R', 'F':
		default:
			return nil, fmt.Errorf("y2020 day12: line %d invalid action %q", i+1, action)
		}

		val, err := strconv.ParseInt(line[1:], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2020 day12: line %d invalid value %q: %w", i+1, line[1:], err)
		}
		if val < 0 {
			return nil, fmt.Errorf("y2020 day12: line %d negative value %d", i+1, val)
		}
		if (action == 'L' || action == 'R') && val%90 != 0 {
			return nil, fmt.Errorf("y2020 day12: line %d turn angle %d must be a multiple of 90", i+1, val)
		}

		insts = append(insts, day12Instruction{
			action: action,
			value:  val,
		})
	}

	if len(insts) == 0 {
		return nil, fmt.Errorf("y2020 day12: empty input")
	}

	return insts, nil
}

func simulateDay12Part1(ctx context.Context, insts []day12Instruction) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	// Clockwise direction vectors: 0=East, 1=South, 2=West, 3=North.
	dx := [4]int64{1, 0, -1, 0}
	dy := [4]int64{0, -1, 0, 1}

	var x, y int64
	dir := 0

	for i, inst := range insts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		switch inst.action {
		case 'N':
			y += inst.value
		case 'S':
			y -= inst.value
		case 'E':
			x += inst.value
		case 'W':
			x -= inst.value
		case 'R':
			steps := int((inst.value / 90) % 4)
			dir = (dir + steps) % 4
		case 'L':
			steps := int((inst.value / 90) % 4)
			dir = (dir - steps + 4) % 4
		case 'F':
			x += dx[dir] * inst.value
			y += dy[dir] * inst.value
		default:
			return 0, fmt.Errorf("y2020 day12: unknown action %q", inst.action)
		}
	}

	return absInt64(x) + absInt64(y), nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	insts, err := parseDay12Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	dist, err := simulateDay12Part1(ctx, insts)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(dist, 10), nil
}

func simulateDay12Part2(ctx context.Context, insts []day12Instruction) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var x, y int64
	wx, wy := int64(10), int64(1)

	for i, inst := range insts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		switch inst.action {
		case 'N':
			wy += inst.value
		case 'S':
			wy -= inst.value
		case 'E':
			wx += inst.value
		case 'W':
			wx -= inst.value
		case 'R':
			steps := int((inst.value / 90) % 4)
			switch steps {
			case 1:
				wx, wy = wy, -wx
			case 2:
				wx, wy = -wx, -wy
			case 3:
				wx, wy = -wy, wx
			}
		case 'L':
			steps := int((inst.value / 90) % 4)
			switch steps {
			case 1:
				wx, wy = -wy, wx
			case 2:
				wx, wy = -wx, -wy
			case 3:
				wx, wy = wy, -wx
			}
		case 'F':
			x += wx * inst.value
			y += wy * inst.value
		default:
			return 0, fmt.Errorf("y2020 day12: unknown action %q", inst.action)
		}
	}

	return absInt64(x) + absInt64(y), nil
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	insts, err := parseDay12Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	dist, err := simulateDay12Part2(ctx, insts)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(dist, 10), nil
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 11, 1, solveDay11Part1)
}

type day11Point struct {
	x int
	y int
}

// Clockwise directions starting Up, with y increasing downward.
var day11Dirs = [4]day11Point{
	{x: 0, y: -1}, // Up
	{x: 1, y: 0},  // Right
	{x: 0, y: 1},  // Down
	{x: -1, y: 0}, // Left
}

func runDay11Intcode(
	ctx context.Context,
	program []int64,
	readInput func() (int64, error),
	writeOutput func(int64) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return fmt.Errorf("y2019 day11: %w", err)
	}

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		inst, err := vm.readMem(vm.ip)
		if err != nil {
			return fmt.Errorf("y2019 day11: %w", err)
		}
		if inst < 0 {
			return fmt.Errorf("y2019 day11: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return fmt.Errorf("y2019 day11: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			return nil

		case 1, 2, 7, 8:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			dst, err := vm.resolveWriteAddr(3, mode3)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}

			var res int64
			switch opcode {
			case 1:
				res = v1 + v2
			case 2:
				res = v1 * v2
			case 7:
				if v1 < v2 {
					res = 1
				}
			case 8:
				if v1 == v2 {
					res = 1
				}
			}
			if err := vm.writeMem(dst, res); err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.ip += 4

		case 5, 6:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 {
					return fmt.Errorf("y2019 day11: negative jump target %d at ip=%d", v2, vm.ip)
				}
				vm.ip = v2
			} else {
				vm.ip += 3
			}

		case 3:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			dst, err := vm.resolveWriteAddr(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			val, err := readInput()
			if err != nil {
				return err
			}
			if err := vm.writeMem(dst, val); err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.ip += 2

		case 4:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			if err := writeOutput(v1); err != nil {
				return err
			}
			vm.ip += 2

		case 9:
			mode1 := modes % 10
			if modes/10 != 0 {
				return fmt.Errorf("y2019 day11: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return fmt.Errorf("y2019 day11: %w", err)
			}
			vm.relBase += v1
			vm.ip += 2

		default:
			return fmt.Errorf("y2019 day11: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}
}

func runDay11Robot(ctx context.Context, program []int64, startColor int64) (map[day11Point]int64, int, error) {
	panels := make(map[day11Point]int64)
	if startColor != 0 {
		panels[day11Point{}] = startColor
	}
	painted := make(map[day11Point]struct{})
	pos := day11Point{}
	dir := 0 // Start facing Up.

	expectTurn := false
	var pendingColor int64

	readInput := func() (int64, error) {
		return panels[pos], nil
	}

	writeOutput := func(val int64) error {
		if !expectTurn {
			if val != 0 && val != 1 {
				return fmt.Errorf("y2019 day11: invalid paint color %d", val)
			}
			pendingColor = val
			expectTurn = true
			return nil
		}

		switch val {
		case 0:
			dir = (dir + 3) % 4
		case 1:
			dir = (dir + 1) % 4
		default:
			return fmt.Errorf("y2019 day11: invalid turn direction %d", val)
		}

		panels[pos] = pendingColor
		painted[pos] = struct{}{}
		pos.x += day11Dirs[dir].x
		pos.y += day11Dirs[dir].y
		expectTurn = false
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return nil, 0, err
	}
	if expectTurn {
		return nil, 0, fmt.Errorf("y2019 day11: program halted with incomplete output pair")
	}

	return panels, len(painted), nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day11: %w", err)
	}

	_, paintedCount, err := runDay11Robot(ctx, program, 0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(paintedCount), nil
}

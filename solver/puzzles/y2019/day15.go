package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day15StatusWall   int64 = 0
	day15StatusMoved  int64 = 1
	day15StatusOxygen int64 = 2
)

func init() {
	registry.Register(2019, 15, 1, solveDay15Part1)
	registry.Register(2019, 15, 2, solveDay15Part2)
}

type day15Point struct {
	x int
	y int
}

type day15Direction struct {
	cmd int64
	dx  int
	dy  int
}

var day15Directions = [4]day15Direction{
	{cmd: 1, dx: 0, dy: -1}, // North
	{cmd: 2, dx: 0, dy: 1},  // South
	{cmd: 3, dx: -1, dy: 0}, // West
	{cmd: 4, dx: 1, dy: 0},  // East
}

type day15BFSState struct {
	pos  day15Point
	dist int
	vm   *day09IntcodeVM
}

func cloneDay15VM(vm *day09IntcodeVM) *day09IntcodeVM {
	var extraCopy map[int64]int64
	if len(vm.extra) > 0 {
		extraCopy = make(map[int64]int64, len(vm.extra))
		for k, v := range vm.extra {
			extraCopy[k] = v
		}
	}
	return &day09IntcodeVM{
		mem:     append([]int64(nil), vm.mem...),
		extra:   extraCopy,
		ip:      vm.ip,
		relBase: vm.relBase,
	}
}

func stepDay15VM(ctx context.Context, vm *day09IntcodeVM, cmd int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	consumedInput := false
	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		inst, err := vm.readMem(vm.ip)
		if err != nil {
			return 0, fmt.Errorf("y2019 day15: %w", err)
		}
		if inst < 0 {
			return 0, fmt.Errorf("y2019 day15: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return 0, fmt.Errorf("y2019 day15: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			return 0, fmt.Errorf("y2019 day15: program halted before reporting status")

		case 1, 2, 7, 8:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return 0, fmt.Errorf("y2019 day15: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			dst, err := vm.resolveWriteAddr(3, mode3)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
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
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			vm.ip += 4

		case 5, 6:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return 0, fmt.Errorf("y2019 day15: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 {
					return 0, fmt.Errorf("y2019 day15: negative jump target %d at ip=%d", v2, vm.ip)
				}
				vm.ip = v2
			} else {
				vm.ip += 3
			}

		case 3:
			mode1 := modes % 10
			if modes/10 != 0 {
				return 0, fmt.Errorf("y2019 day15: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			if consumedInput {
				return 0, fmt.Errorf("y2019 day15: program requested multiple inputs before reporting status")
			}
			dst, err := vm.resolveWriteAddr(1, mode1)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			if err := vm.writeMem(dst, cmd); err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			consumedInput = true
			vm.ip += 2

		case 4:
			mode1 := modes % 10
			if modes/10 != 0 {
				return 0, fmt.Errorf("y2019 day15: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			if !consumedInput {
				return 0, fmt.Errorf("y2019 day15: program produced output before consuming movement command")
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			vm.ip += 2
			return v1, nil

		case 9:
			mode1 := modes % 10
			if modes/10 != 0 {
				return 0, fmt.Errorf("y2019 day15: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return 0, fmt.Errorf("y2019 day15: %w", err)
			}
			vm.relBase += v1
			vm.ip += 2

		default:
			return 0, fmt.Errorf("y2019 day15: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}
}

func findDay15OxygenDistance(ctx context.Context, program []int64) (int, error) {
	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return 0, fmt.Errorf("y2019 day15: %w", err)
	}

	start := day15Point{x: 0, y: 0}
	visited := map[day15Point]bool{start: true}
	queue := []day15BFSState{{pos: start, dist: 0, vm: vm}}

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		cur := queue[head]
		queue[head] = day15BFSState{} // allow GC of consumed VM states

		for _, dir := range day15Directions {
			nextPos := day15Point{x: cur.pos.x + dir.dx, y: cur.pos.y + dir.dy}
			if visited[nextPos] {
				continue
			}
			visited[nextPos] = true

			nextVM := cloneDay15VM(cur.vm)
			status, err := stepDay15VM(ctx, nextVM, dir.cmd)
			if err != nil {
				return 0, err
			}

			switch status {
			case day15StatusWall:
				continue
			case day15StatusMoved:
				queue = append(queue, day15BFSState{
					pos:  nextPos,
					dist: cur.dist + 1,
					vm:   nextVM,
				})
			case day15StatusOxygen:
				return cur.dist + 1, nil
			default:
				return 0, fmt.Errorf("y2019 day15: invalid droid status %d", status)
			}
		}
	}

	return 0, fmt.Errorf("y2019 day15: oxygen system not found")
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day15: %w", err)
	}

	dist, err := findDay15OxygenDistance(ctx, program)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(dist), nil
}

type day15FillState struct {
	pos     day15Point
	minutes int
}

func exploreDay15Map(ctx context.Context, program []int64) (map[day15Point]bool, day15Point, error) {
	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return nil, day15Point{}, fmt.Errorf("y2019 day15: %w", err)
	}

	start := day15Point{x: 0, y: 0}
	visited := map[day15Point]bool{start: true}
	open := map[day15Point]bool{start: true}
	queue := []day15BFSState{{pos: start, dist: 0, vm: vm}}
	var oxygenPos day15Point
	foundOxygen := false

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return nil, day15Point{}, err
		}

		cur := queue[head]
		queue[head] = day15BFSState{} // allow GC of consumed VM states

		for _, dir := range day15Directions {
			nextPos := day15Point{x: cur.pos.x + dir.dx, y: cur.pos.y + dir.dy}
			if visited[nextPos] {
				continue
			}
			visited[nextPos] = true

			nextVM := cloneDay15VM(cur.vm)
			status, err := stepDay15VM(ctx, nextVM, dir.cmd)
			if err != nil {
				return nil, day15Point{}, err
			}

			switch status {
			case day15StatusWall:
				continue
			case day15StatusMoved:
				open[nextPos] = true
				queue = append(queue, day15BFSState{
					pos:  nextPos,
					dist: cur.dist + 1,
					vm:   nextVM,
				})
			case day15StatusOxygen:
				open[nextPos] = true
				if !foundOxygen {
					oxygenPos = nextPos
					foundOxygen = true
				}
				// Continue exploring past the oxygen system so unreachable-without-crossing tiles are mapped.
				queue = append(queue, day15BFSState{
					pos:  nextPos,
					dist: cur.dist + 1,
					vm:   nextVM,
				})
			default:
				return nil, day15Point{}, fmt.Errorf("y2019 day15: invalid droid status %d", status)
			}
		}
	}

	if !foundOxygen {
		return nil, day15Point{}, fmt.Errorf("y2019 day15: oxygen system not found")
	}

	return open, oxygenPos, nil
}

func computeDay15OxygenFillMinutes(ctx context.Context, open map[day15Point]bool, oxygenPos day15Point) (int, error) {
	filled := map[day15Point]bool{oxygenPos: true}
	queue := []day15FillState{{pos: oxygenPos, minutes: 0}}
	maxMinutes := 0

	for head := 0; head < len(queue); head++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		cur := queue[head]
		if cur.minutes > maxMinutes {
			maxMinutes = cur.minutes
		}

		for _, dir := range day15Directions {
			nextPos := day15Point{x: cur.pos.x + dir.dx, y: cur.pos.y + dir.dy}
			if !open[nextPos] || filled[nextPos] {
				continue
			}
			filled[nextPos] = true
			queue = append(queue, day15FillState{
				pos:     nextPos,
				minutes: cur.minutes + 1,
			})
		}
	}

	return maxMinutes, nil
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day15: %w", err)
	}

	open, oxygenPos, err := exploreDay15Map(ctx, program)
	if err != nil {
		return "", err
	}

	minutes, err := computeDay15OxygenFillMinutes(ctx, open, oxygenPos)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(minutes), nil
}

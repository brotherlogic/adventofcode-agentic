package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 9, 1, solveDay09Part1)
	registry.Register(2019, 9, 2, solveDay09Part2)
}

type day09IntcodeVM struct {
	mem     []int64
	extra   map[int64]int64
	ip      int64
	relBase int64
}

func newDay09IntcodeVM(program []int64) (*day09IntcodeVM, error) {
	if len(program) == 0 {
		return nil, fmt.Errorf("y2019 day09: empty program")
	}
	return &day09IntcodeVM{
		mem: append([]int64(nil), program...),
	}, nil
}

func (vm *day09IntcodeVM) readMem(addr int64) (int64, error) {
	if addr < 0 {
		return 0, fmt.Errorf("y2019 day09: negative memory address %d at ip=%d", addr, vm.ip)
	}
	if addr < int64(len(vm.mem)) {
		return vm.mem[addr], nil
	}
	if vm.extra == nil {
		return 0, nil
	}
	return vm.extra[addr], nil
}

func (vm *day09IntcodeVM) writeMem(addr, val int64) error {
	if addr < 0 {
		return fmt.Errorf("y2019 day09: negative memory address %d at ip=%d", addr, vm.ip)
	}
	if addr < int64(len(vm.mem)) {
		vm.mem[addr] = val
		return nil
	}
	if vm.extra == nil {
		vm.extra = make(map[int64]int64)
	}
	vm.extra[addr] = val
	return nil
}

func (vm *day09IntcodeVM) readParam(offset int64, mode int64) (int64, error) {
	raw, err := vm.readMem(vm.ip + offset)
	if err != nil {
		return 0, err
	}
	switch mode {
	case 0:
		return vm.readMem(raw)
	case 1:
		return raw, nil
	case 2:
		return vm.readMem(vm.relBase + raw)
	default:
		return 0, fmt.Errorf("y2019 day09: invalid read parameter mode %d at ip=%d", mode, vm.ip)
	}
}

func (vm *day09IntcodeVM) resolveWriteAddr(offset int64, mode int64) (int64, error) {
	raw, err := vm.readMem(vm.ip + offset)
	if err != nil {
		return 0, err
	}
	var addr int64
	switch mode {
	case 0:
		addr = raw
	case 2:
		addr = vm.relBase + raw
	default:
		return 0, fmt.Errorf("y2019 day09: invalid write parameter mode %d at ip=%d", mode, vm.ip)
	}
	if addr < 0 {
		return 0, fmt.Errorf("y2019 day09: negative memory address %d at ip=%d", addr, vm.ip)
	}
	return addr, nil
}

func runIntcodeDay09(ctx context.Context, program []int64, inputs []int64) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return nil, err
	}

	var outputs []int64
	inputIdx := 0

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		inst, err := vm.readMem(vm.ip)
		if err != nil {
			return nil, err
		}
		if inst < 0 {
			return nil, fmt.Errorf("y2019 day09: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return nil, fmt.Errorf("y2019 day09: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			return outputs, nil

		case 1, 2, 7, 8:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return nil, fmt.Errorf("y2019 day09: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return nil, err
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return nil, err
			}
			dst, err := vm.resolveWriteAddr(3, mode3)
			if err != nil {
				return nil, err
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
				return nil, err
			}
			vm.ip += 4

		case 5, 6:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return nil, fmt.Errorf("y2019 day09: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return nil, err
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return nil, err
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 {
					return nil, fmt.Errorf("y2019 day09: negative jump target %d at ip=%d", v2, vm.ip)
				}
				vm.ip = v2
			} else {
				vm.ip += 3
			}

		case 3:
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, fmt.Errorf("y2019 day09: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			if inputIdx >= len(inputs) {
				return nil, fmt.Errorf("y2019 day09: input exhausted at ip=%d", vm.ip)
			}
			dst, err := vm.resolveWriteAddr(1, mode1)
			if err != nil {
				return nil, err
			}
			if err := vm.writeMem(dst, inputs[inputIdx]); err != nil {
				return nil, err
			}
			inputIdx++
			vm.ip += 2

		case 4:
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, fmt.Errorf("y2019 day09: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return nil, err
			}
			outputs = append(outputs, v1)
			vm.ip += 2

		case 9:
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, fmt.Errorf("y2019 day09: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return nil, err
			}
			vm.relBase += v1
			vm.ip += 2

		default:
			return nil, fmt.Errorf("y2019 day09: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}
}

func solveDay09(ctx context.Context, input string, mode int64) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day09: %w", err)
	}

	outputs, err := runIntcodeDay09(ctx, program, []int64{mode})
	if err != nil {
		return "", err
	}
	if len(outputs) == 0 {
		return "", fmt.Errorf("y2019 day09: program produced no outputs")
	}
	if len(outputs) != 1 {
		return "", fmt.Errorf("y2019 day09: expected single output, got %d (%v)", len(outputs), outputs)
	}

	return strconv.FormatInt(outputs[0], 10), nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	return solveDay09(ctx, input, 1)
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	return solveDay09(ctx, input, 2)
}

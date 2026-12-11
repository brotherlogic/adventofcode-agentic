package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 7, 1, solveDay07Part1)
	registry.Register(2019, 7, 2, solveDay07Part2)
}

func nextPermutation(a []int64) bool {
	i := len(a) - 2
	for i >= 0 && a[i] >= a[i+1] {
		i--
	}
	if i < 0 {
		return false
	}

	j := len(a) - 1
	for a[j] <= a[i] {
		j--
	}
	a[i], a[j] = a[j], a[i]

	for l, r := i+1, len(a)-1; l < r; l, r = l+1, r-1 {
		a[l], a[r] = a[r], a[l]
	}
	return true
}

func runAmplifierSeries(ctx context.Context, program []int64, phases []int64) (int64, error) {
	signal := int64(0)
	for i, phase := range phases {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		_, outputs, err := runIntcodeDay05(ctx, program, []int64{phase, signal})
		if err != nil {
			return 0, fmt.Errorf("y2019 day07: amplifier %d (phase %d): %w", i, phase, err)
		}
		if len(outputs) != 1 {
			return 0, fmt.Errorf("y2019 day07: amplifier %d (phase %d) expected 1 output, got %d (%v)", i, phase, len(outputs), outputs)
		}
		signal = outputs[0]
	}
	return signal, nil
}

type day07IntcodeVM struct {
	mem    []int64
	ip     int
	inputs []int64
	inIdx  int
	halted bool
}

func newDay07IntcodeVM(program []int64) (*day07IntcodeVM, error) {
	if len(program) == 0 {
		return nil, fmt.Errorf("y2019 day07: empty program")
	}
	return &day07IntcodeVM{
		mem: append([]int64(nil), program...),
	}, nil
}

func (vm *day07IntcodeVM) pushInput(v int64) {
	vm.inputs = append(vm.inputs, v)
}

func (vm *day07IntcodeVM) compactInputs() {
	if vm.inIdx >= len(vm.inputs) {
		vm.inputs = vm.inputs[:0]
		vm.inIdx = 0
	}
}

func (vm *day07IntcodeVM) runUntilBlockedOrHalted(ctx context.Context) ([]int64, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if vm.halted {
		return nil, 0, nil
	}

	var outputs []int64
	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, steps, err
			}
		}

		if vm.ip < 0 || vm.ip >= len(vm.mem) {
			return nil, steps, fmt.Errorf("y2019 day07: instruction pointer %d out of bounds (len=%d)", vm.ip, len(vm.mem))
		}

		inst := vm.mem[vm.ip]
		if inst < 0 {
			return nil, steps, fmt.Errorf("y2019 day07: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return nil, steps, fmt.Errorf("y2019 day07: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			vm.halted = true
			return outputs, steps, nil

		case 1, 2, 7, 8:
			if vm.ip+3 >= len(vm.mem) {
				return nil, steps, fmt.Errorf("y2019 day07: truncated instruction %d at ip=%d (len=%d)", opcode, vm.ip, len(vm.mem))
			}
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return nil, steps, fmt.Errorf("y2019 day07: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := readDay05Param(vm.mem, vm.ip, 1, mode1)
			if err != nil {
				return nil, steps, err
			}
			v2, err := readDay05Param(vm.mem, vm.ip, 2, mode2)
			if err != nil {
				return nil, steps, err
			}
			dst, err := resolveDay05WriteAddr(vm.mem, vm.ip, 3, mode3)
			if err != nil {
				return nil, steps, err
			}

			switch opcode {
			case 1:
				vm.mem[dst] = v1 + v2
			case 2:
				vm.mem[dst] = v1 * v2
			case 7:
				if v1 < v2 {
					vm.mem[dst] = 1
				} else {
					vm.mem[dst] = 0
				}
			case 8:
				if v1 == v2 {
					vm.mem[dst] = 1
				} else {
					vm.mem[dst] = 0
				}
			}
			vm.ip += 4

		case 5, 6:
			if vm.ip+2 >= len(vm.mem) {
				return nil, steps, fmt.Errorf("y2019 day07: truncated instruction %d at ip=%d (len=%d)", opcode, vm.ip, len(vm.mem))
			}
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return nil, steps, fmt.Errorf("y2019 day07: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := readDay05Param(vm.mem, vm.ip, 1, mode1)
			if err != nil {
				return nil, steps, err
			}
			v2, err := readDay05Param(vm.mem, vm.ip, 2, mode2)
			if err != nil {
				return nil, steps, err
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 || v2 >= int64(len(vm.mem)) {
					return nil, steps, fmt.Errorf("y2019 day07: jump target %d out of bounds at ip=%d (len=%d)", v2, vm.ip, len(vm.mem))
				}
				vm.ip = int(v2)
			} else {
				vm.ip += 3
			}

		case 3:
			if vm.ip+1 >= len(vm.mem) {
				return nil, steps, fmt.Errorf("y2019 day07: truncated instruction 3 at ip=%d (len=%d)", vm.ip, len(vm.mem))
			}
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, steps, fmt.Errorf("y2019 day07: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			if vm.inIdx >= len(vm.inputs) {
				vm.compactInputs()
				return outputs, steps, nil
			}
			dst, err := resolveDay05WriteAddr(vm.mem, vm.ip, 1, mode1)
			if err != nil {
				return nil, steps, err
			}
			vm.mem[dst] = vm.inputs[vm.inIdx]
			vm.inIdx++
			vm.compactInputs()
			vm.ip += 2

		case 4:
			if vm.ip+1 >= len(vm.mem) {
				return nil, steps, fmt.Errorf("y2019 day07: truncated instruction 4 at ip=%d (len=%d)", vm.ip, len(vm.mem))
			}
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, steps, fmt.Errorf("y2019 day07: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := readDay05Param(vm.mem, vm.ip, 1, mode1)
			if err != nil {
				return nil, steps, err
			}
			outputs = append(outputs, v1)
			vm.ip += 2

		default:
			return nil, steps, fmt.Errorf("y2019 day07: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}
}

func runAmplifierFeedbackLoop(ctx context.Context, program []int64, phases []int64) (int64, error) {
	if len(phases) == 0 {
		return 0, fmt.Errorf("y2019 day07: empty phase sequence")
	}

	vms := make([]*day07IntcodeVM, len(phases))
	for i, phase := range phases {
		vm, err := newDay07IntcodeVM(program)
		if err != nil {
			return 0, err
		}
		vm.pushInput(phase)
		vms[i] = vm
	}
	vms[0].pushInput(0)

	var lastOutputE int64
	hasOutputE := false

	for {
		progressed := false
		allHalted := true

		for i, vm := range vms {
			if vm.halted {
				continue
			}
			if err := ctx.Err(); err != nil {
				return 0, err
			}

			outs, steps, err := vm.runUntilBlockedOrHalted(ctx)
			if err != nil {
				return 0, fmt.Errorf("y2019 day07: amplifier %d (phase %d): %w", i, phases[i], err)
			}
			if steps > 0 || vm.halted || len(outs) > 0 {
				progressed = true
			}
			if !vm.halted {
				allHalted = false
			}

			nextVM := vms[(i+1)%len(vms)]
			for _, out := range outs {
				if i == len(vms)-1 {
					lastOutputE = out
					hasOutputE = true
				}
				if !nextVM.halted {
					nextVM.pushInput(out)
				}
			}
		}

		if allHalted {
			break
		}
		if !progressed {
			return 0, fmt.Errorf("y2019 day07: feedback loop deadlocked")
		}
	}

	if !hasOutputE {
		return 0, fmt.Errorf("y2019 day07: final amplifier produced no output")
	}
	return lastOutputE, nil
}

func maxThrusterSignal(
	ctx context.Context,
	input string,
	initialPhases []int64,
	run func(context.Context, []int64, []int64) (int64, error),
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day07: %w", err)
	}

	phases := append([]int64(nil), initialPhases...)
	var best int64
	hasBest := false

	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		sig, err := run(ctx, program, phases)
		if err != nil {
			return "", err
		}
		if !hasBest || sig > best {
			best = sig
			hasBest = true
		}

		if !nextPermutation(phases) {
			break
		}
	}

	return strconv.FormatInt(best, 10), nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	return maxThrusterSignal(ctx, input, []int64{0, 1, 2, 3, 4}, runAmplifierSeries)
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	return maxThrusterSignal(ctx, input, []int64{5, 6, 7, 8, 9}, runAmplifierFeedbackLoop)
}

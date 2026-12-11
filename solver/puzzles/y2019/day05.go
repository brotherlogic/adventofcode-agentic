package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 5, 1, solveDay05Part1)
	registry.Register(2019, 5, 2, solveDay05Part2)
}

func parseDay05Program(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day05: empty input")
	}

	parts := strings.Split(trimmed, ",")
	program := make([]int64, 0, len(parts))
	for i, raw := range parts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		tok := strings.TrimSpace(raw)
		if tok == "" {
			return nil, fmt.Errorf("y2019 day05: empty token at position %d", i)
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2019 day05: invalid integer %q at position %d: %w", tok, i, err)
		}
		program = append(program, v)
	}

	return program, nil
}

func readDay05Param(mem []int64, ip, offset int, mode int64) (int64, error) {
	raw := mem[ip+offset]
	switch mode {
	case 0:
		if raw < 0 || raw >= int64(len(mem)) {
			return 0, fmt.Errorf("y2019 day05: read address %d out of bounds at ip=%d (len=%d)", raw, ip, len(mem))
		}
		return mem[raw], nil
	case 1:
		return raw, nil
	default:
		return 0, fmt.Errorf("y2019 day05: invalid read parameter mode %d at ip=%d", mode, ip)
	}
}

func resolveDay05WriteAddr(mem []int64, ip, offset int, mode int64) (int, error) {
	if mode != 0 {
		return 0, fmt.Errorf("y2019 day05: invalid write parameter mode %d at ip=%d", mode, ip)
	}
	addr := mem[ip+offset]
	if addr < 0 || addr >= int64(len(mem)) {
		return 0, fmt.Errorf("y2019 day05: write address %d out of bounds at ip=%d (len=%d)", addr, ip, len(mem))
	}
	return int(addr), nil
}

func runIntcodeDay05(ctx context.Context, program []int64, inputs []int64) ([]int64, []int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if len(program) == 0 {
		return nil, nil, fmt.Errorf("y2019 day05: empty program")
	}

	mem := append([]int64(nil), program...)
	var outputs []int64
	inputIdx := 0
	ip := 0

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		if ip < 0 || ip >= len(mem) {
			return nil, nil, fmt.Errorf("y2019 day05: instruction pointer %d out of bounds (len=%d)", ip, len(mem))
		}

		inst := mem[ip]
		if inst < 0 {
			return nil, nil, fmt.Errorf("y2019 day05: negative instruction %d at ip=%d", inst, ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return nil, nil, fmt.Errorf("y2019 day05: invalid halt instruction %d at ip=%d", inst, ip)
			}
			return mem, outputs, nil

		case 1, 2, 7, 8:
			if ip+3 >= len(mem) {
				return nil, nil, fmt.Errorf("y2019 day05: truncated instruction %d at ip=%d (len=%d)", opcode, ip, len(mem))
			}
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return nil, nil, fmt.Errorf("y2019 day05: unexpected mode digits in instruction %d at ip=%d", inst, ip)
			}

			v1, err := readDay05Param(mem, ip, 1, mode1)
			if err != nil {
				return nil, nil, err
			}
			v2, err := readDay05Param(mem, ip, 2, mode2)
			if err != nil {
				return nil, nil, err
			}
			dst, err := resolveDay05WriteAddr(mem, ip, 3, mode3)
			if err != nil {
				return nil, nil, err
			}

			switch opcode {
			case 1:
				mem[dst] = v1 + v2
			case 2:
				mem[dst] = v1 * v2
			case 7:
				if v1 < v2 {
					mem[dst] = 1
				} else {
					mem[dst] = 0
				}
			case 8:
				if v1 == v2 {
					mem[dst] = 1
				} else {
					mem[dst] = 0
				}
			}
			ip += 4

		case 5, 6:
			if ip+2 >= len(mem) {
				return nil, nil, fmt.Errorf("y2019 day05: truncated instruction %d at ip=%d (len=%d)", opcode, ip, len(mem))
			}
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return nil, nil, fmt.Errorf("y2019 day05: unexpected mode digits in instruction %d at ip=%d", inst, ip)
			}

			v1, err := readDay05Param(mem, ip, 1, mode1)
			if err != nil {
				return nil, nil, err
			}
			v2, err := readDay05Param(mem, ip, 2, mode2)
			if err != nil {
				return nil, nil, err
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 || v2 >= int64(len(mem)) {
					return nil, nil, fmt.Errorf("y2019 day05: jump target %d out of bounds at ip=%d (len=%d)", v2, ip, len(mem))
				}
				ip = int(v2)
			} else {
				ip += 3
			}

		case 3:
			if ip+1 >= len(mem) {
				return nil, nil, fmt.Errorf("y2019 day05: truncated instruction 3 at ip=%d (len=%d)", ip, len(mem))
			}
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, nil, fmt.Errorf("y2019 day05: unexpected mode digits in instruction %d at ip=%d", inst, ip)
			}
			if inputIdx >= len(inputs) {
				return nil, nil, fmt.Errorf("y2019 day05: input exhausted at ip=%d", ip)
			}
			dst, err := resolveDay05WriteAddr(mem, ip, 1, mode1)
			if err != nil {
				return nil, nil, err
			}
			mem[dst] = inputs[inputIdx]
			inputIdx++
			ip += 2

		case 4:
			if ip+1 >= len(mem) {
				return nil, nil, fmt.Errorf("y2019 day05: truncated instruction 4 at ip=%d (len=%d)", ip, len(mem))
			}
			mode1 := modes % 10
			if modes/10 != 0 {
				return nil, nil, fmt.Errorf("y2019 day05: unexpected mode digits in instruction %d at ip=%d", inst, ip)
			}
			v1, err := readDay05Param(mem, ip, 1, mode1)
			if err != nil {
				return nil, nil, err
			}
			outputs = append(outputs, v1)
			ip += 2

		default:
			return nil, nil, fmt.Errorf("y2019 day05: unknown opcode %d at ip=%d", opcode, ip)
		}
	}
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", err
	}

	_, outputs, err := runIntcodeDay05(ctx, program, []int64{1})
	if err != nil {
		return "", err
	}
	if len(outputs) == 0 {
		return "", fmt.Errorf("y2019 day05: program produced no outputs")
	}

	for i, out := range outputs[:len(outputs)-1] {
		if out != 0 {
			return "", fmt.Errorf("y2019 day05: diagnostic check %d failed with non-zero output %d", i, out)
		}
	}

	return strconv.FormatInt(outputs[len(outputs)-1], 10), nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", err
	}

	_, outputs, err := runIntcodeDay05(ctx, program, []int64{5})
	if err != nil {
		return "", err
	}
	if len(outputs) == 0 {
		return "", fmt.Errorf("y2019 day05: program produced no outputs")
	}
	if len(outputs) != 1 {
		return "", fmt.Errorf("y2019 day05: expected single diagnostic output, got %d (%v)", len(outputs), outputs)
	}

	return strconv.FormatInt(outputs[0], 10), nil
}

package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day02Part2Target int64 = 19690720

func init() {
	registry.Register(2019, 2, 1, solveDay02Part1)
	registry.Register(2019, 2, 2, solveDay02Part2)
}

func parseDay02Program(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day02: empty input")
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
			return nil, fmt.Errorf("y2019 day02: empty token at position %d", i)
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2019 day02: invalid integer %q at position %d: %w", tok, i, err)
		}
		program = append(program, v)
	}

	return program, nil
}

func runIntcodeDay02InPlace(ctx context.Context, mem []int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(mem) == 0 {
		return fmt.Errorf("y2019 day02: empty program")
	}

	memLen := int64(len(mem))
	ip := 0

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		if ip < 0 || ip >= len(mem) {
			return fmt.Errorf("y2019 day02: instruction pointer %d out of bounds (len=%d)", ip, len(mem))
		}

		op := mem[ip]
		switch op {
		case 99:
			return nil
		case 1, 2:
			if ip+3 >= len(mem) {
				return fmt.Errorf("y2019 day02: truncated instruction at ip=%d (len=%d)", ip, len(mem))
			}
			src1, src2, dst := mem[ip+1], mem[ip+2], mem[ip+3]
			if src1 < 0 || src1 >= memLen || src2 < 0 || src2 >= memLen || dst < 0 || dst >= memLen {
				return fmt.Errorf("y2019 day02: address out of bounds at ip=%d (src1=%d, src2=%d, dst=%d, len=%d)", ip, src1, src2, dst, len(mem))
			}

			if op == 1 {
				mem[dst] = mem[src1] + mem[src2]
			} else {
				mem[dst] = mem[src1] * mem[src2]
			}
			ip += 4
		default:
			return fmt.Errorf("y2019 day02: unknown opcode %d at ip=%d", op, ip)
		}
	}
}

func runIntcodeDay02(ctx context.Context, program []int64) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(program) == 0 {
		return nil, fmt.Errorf("y2019 day02: empty program")
	}

	mem := append([]int64(nil), program...)
	if err := runIntcodeDay02InPlace(ctx, mem); err != nil {
		return nil, err
	}
	return mem, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay02Program(ctx, input)
	if err != nil {
		return "", err
	}
	if len(program) < 3 {
		return "", fmt.Errorf("y2019 day02: program length %d is too short for 1202 restoration", len(program))
	}

	program[1] = 12
	program[2] = 2

	finalMem, err := runIntcodeDay02(ctx, program)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(finalMem[0], 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay02Program(ctx, input)
	if err != nil {
		return "", err
	}
	if len(program) < 3 {
		return "", fmt.Errorf("y2019 day02: program length %d is too short for noun/verb search", len(program))
	}

	mem := make([]int64, len(program))
	var lastErr error
	for noun := int64(0); noun <= 99; noun++ {
		for verb := int64(0); verb <= 99; verb++ {
			if err := ctx.Err(); err != nil {
				return "", err
			}

			copy(mem, program)
			mem[1] = noun
			mem[2] = verb

			if err := runIntcodeDay02InPlace(ctx, mem); err != nil {
				if ctx.Err() != nil {
					return "", ctx.Err()
				}
				lastErr = err
				continue
			}

			if mem[0] == day02Part2Target {
				return strconv.FormatInt(100*noun+verb, 10), nil
			}
		}
	}

	if lastErr != nil {
		return "", fmt.Errorf("y2019 day02: no (noun, verb) pair produced %d (last error: %w)", day02Part2Target, lastErr)
	}
	return "", fmt.Errorf("y2019 day02: no (noun, verb) pair produced %d", day02Part2Target)
}

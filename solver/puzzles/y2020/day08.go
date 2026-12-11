package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 8, 1, solveDay08Part1)
}

type day08Op uint8

const (
	day08OpAcc day08Op = iota
	day08OpJmp
	day08OpNop
)

type day08Instruction struct {
	op  day08Op
	arg int
}

func parseDay08Program(ctx context.Context, input string) ([]day08Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	prog := make([]day08Instruction, 0, len(lines))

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

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2020 day08: line %d invalid instruction %q", i+1, line)
		}

		var op day08Op
		switch fields[0] {
		case "acc":
			op = day08OpAcc
		case "jmp":
			op = day08OpJmp
		case "nop":
			op = day08OpNop
		default:
			return nil, fmt.Errorf("y2020 day08: line %d unknown opcode %q", i+1, fields[0])
		}

		arg, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("y2020 day08: line %d invalid argument %q: %w", i+1, fields[1], err)
		}

		prog = append(prog, day08Instruction{
			op:  op,
			arg: arg,
		})
	}

	if len(prog) == 0 {
		return nil, fmt.Errorf("y2020 day08: empty input")
	}

	return prog, nil
}

func runDay08Program(ctx context.Context, prog []day08Instruction) (acc int64, terminated bool, err error) {
	visited := make([]bool, len(prog))
	ip := 0

	for steps := 0; ; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}

		if ip == len(prog) {
			return acc, true, nil
		}
		if ip < 0 || ip > len(prog) {
			return 0, false, fmt.Errorf("y2020 day08: instruction pointer %d out of bounds [0,%d]", ip, len(prog))
		}
		if visited[ip] {
			return acc, false, nil
		}

		visited[ip] = true
		inst := prog[ip]
		switch inst.op {
		case day08OpAcc:
			acc += int64(inst.arg)
			ip++
		case day08OpJmp:
			ip += inst.arg
		case day08OpNop:
			ip++
		}
	}
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	prog, err := parseDay08Program(ctx, input)
	if err != nil {
		return "", err
	}

	acc, terminated, err := runDay08Program(ctx, prog)
	if err != nil {
		return "", err
	}
	if terminated {
		return "", fmt.Errorf("y2020 day08: program terminated without looping")
	}

	return strconv.FormatInt(acc, 10), nil
}

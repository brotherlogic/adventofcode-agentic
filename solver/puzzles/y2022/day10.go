package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 10, 1, solveDay10Part1)
}

type day10Op uint8

const (
	day10OpNoop day10Op = iota
	day10OpAddx
)

type day10Instruction struct {
	op  day10Op
	val int
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	instrs, err := parseDay10Instructions(ctx, input)
	if err != nil {
		return "", err
	}

	xDuring, _, err := traceDay10RegisterX(ctx, instrs)
	if err != nil {
		return "", err
	}

	sum := 0
	for cycle := 20; cycle <= 220 && cycle <= len(xDuring); cycle += 40 {
		sum += cycle * xDuring[cycle-1]
	}

	return strconv.Itoa(sum), nil
}

// parseDay10Instructions parses CPU instructions ("noop" or "addx <V>") from the input.
func parseDay10Instructions(ctx context.Context, input string) ([]day10Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	instrs := make([]day10Instruction, 0, len(lines))
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "noop":
			if len(fields) != 1 {
				return nil, fmt.Errorf("y2022 day10: line %d: noop takes no arguments", i+1)
			}
			instrs = append(instrs, day10Instruction{op: day10OpNoop})
		case "addx":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2022 day10: line %d: addx requires 1 argument", i+1)
			}
			val, err := strconv.Atoi(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2022 day10: line %d: invalid addx value %q", i+1, fields[1])
			}
			instrs = append(instrs, day10Instruction{op: day10OpAddx, val: val})
		default:
			return nil, fmt.Errorf("y2022 day10: line %d: unknown instruction %q", i+1, fields[0])
		}
	}

	if len(instrs) == 0 {
		return nil, fmt.Errorf("y2022 day10: empty input")
	}

	return instrs, nil
}

// traceDay10RegisterX executes instructions and returns X during each 1-based cycle (at index c-1) and final X.
func traceDay10RegisterX(ctx context.Context, instrs []day10Instruction) ([]int, int, error) {
	x := 1
	xDuring := make([]int, 0, len(instrs)*2)

	for i, instr := range instrs {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}

		switch instr.op {
		case day10OpNoop:
			xDuring = append(xDuring, x)
		case day10OpAddx:
			xDuring = append(xDuring, x, x)
			x += instr.val
		default:
			return nil, 0, fmt.Errorf("y2022 day10: unsupported opcode %d", instr.op)
		}
	}

	return xDuring, x, nil
}

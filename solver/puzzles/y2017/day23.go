package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 23, 1, solveDay23Part1)
}

type day23Op uint8

const (
	day23OpSet day23Op = iota
	day23OpSub
	day23OpMul
	day23OpJnz
)

type day23Operand struct {
	isReg bool
	reg   byte
	val   int64
}

func (o day23Operand) eval(regs *[128]int64) int64 {
	if o.isReg {
		return regs[o.reg]
	}
	return o.val
}

type day23Instruction struct {
	op day23Op
	x  day23Operand
	y  day23Operand
}

func parseDay23Register(tok string) (byte, error) {
	if len(tok) == 1 && (('a' <= tok[0] && tok[0] <= 'z') || ('A' <= tok[0] && tok[0] <= 'Z')) {
		return tok[0], nil
	}
	return 0, fmt.Errorf("y2017 day23: invalid register %q", tok)
}

func parseDay23Operand(tok string) (day23Operand, error) {
	if reg, err := parseDay23Register(tok); err == nil {
		return day23Operand{isReg: true, reg: reg}, nil
	}
	val, err := strconv.ParseInt(tok, 10, 64)
	if err != nil {
		return day23Operand{}, fmt.Errorf("y2017 day23: invalid operand %q: %w", tok, err)
	}
	return day23Operand{val: val}, nil
}

func parseDay23Program(ctx context.Context, input string) ([]day23Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	prog := make([]day23Instruction, 0, len(lines))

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
		var op day23Op
		var xNeedsReg bool

		switch fields[0] {
		case "set":
			op, xNeedsReg = day23OpSet, true
		case "sub":
			op, xNeedsReg = day23OpSub, true
		case "mul":
			op, xNeedsReg = day23OpMul, true
		case "jnz":
			op, xNeedsReg = day23OpJnz, false
		default:
			return nil, fmt.Errorf("y2017 day23: line %d: unknown instruction %q", i+1, fields[0])
		}

		if len(fields) != 3 {
			return nil, fmt.Errorf("y2017 day23: line %d: %s expected 2 operands, got %d", i+1, fields[0], len(fields)-1)
		}

		var x day23Operand
		if xNeedsReg {
			reg, err := parseDay23Register(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2017 day23: line %d: %w", i+1, err)
			}
			x = day23Operand{isReg: true, reg: reg}
		} else {
			var err error
			x, err = parseDay23Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2017 day23: line %d: %w", i+1, err)
			}
		}

		y, err := parseDay23Operand(fields[2])
		if err != nil {
			return nil, fmt.Errorf("y2017 day23: line %d: %w", i+1, err)
		}

		prog = append(prog, day23Instruction{op: op, x: x, y: y})
	}

	if len(prog) == 0 {
		return nil, fmt.Errorf("y2017 day23: empty input")
	}

	return prog, nil
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	prog, err := parseDay23Program(ctx, input)
	if err != nil {
		return "", err
	}

	var regs [128]int64
	var pc int64
	var mulCount int64
	var steps uint64

	for pc >= 0 && pc < int64(len(prog)) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		steps++

		inst := prog[pc]
		switch inst.op {
		case day23OpSet:
			regs[inst.x.reg] = inst.y.eval(&regs)
			pc++
		case day23OpSub:
			regs[inst.x.reg] -= inst.y.eval(&regs)
			pc++
		case day23OpMul:
			regs[inst.x.reg] *= inst.y.eval(&regs)
			mulCount++
			pc++
		case day23OpJnz:
			if inst.x.eval(&regs) != 0 {
				offset := inst.y.eval(&regs)
				if offset == 0 {
					return "", fmt.Errorf("y2017 day23: infinite self-jump at pc %d", pc)
				}
				pc += offset
			} else {
				pc++
			}
		}
	}

	return strconv.FormatInt(mulCount, 10), nil
}

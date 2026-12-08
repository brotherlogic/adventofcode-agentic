package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 12, 1, solveDay12Part1)
	registry.Register(2016, 12, 2, solveDay12Part2)
}

type day12Op int

const (
	day12OpCpy day12Op = iota
	day12OpInc
	day12OpDec
	day12OpJnz
)

type day12Operand struct {
	isReg bool
	reg   int
	val   int64
}

func (o day12Operand) eval(regs *[4]int64) int64 {
	if o.isReg {
		return regs[o.reg]
	}
	return o.val
}

type day12Inst struct {
	op day12Op
	x  day12Operand
	y  day12Operand
}

func parseDay12Reg(s string) (int, bool) {
	switch s {
	case "a":
		return 0, true
	case "b":
		return 1, true
	case "c":
		return 2, true
	case "d":
		return 3, true
	default:
		return 0, false
	}
}

func parseDay12Operand(s string) (day12Operand, error) {
	if reg, ok := parseDay12Reg(s); ok {
		return day12Operand{isReg: true, reg: reg}, nil
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return day12Operand{}, fmt.Errorf("invalid operand %q: %w", s, err)
	}
	return day12Operand{val: val}, nil
}

func parseDay12Program(input string) ([]day12Inst, error) {
	lines := strings.Split(input, "\n")
	program := make([]day12Inst, 0, len(lines))

	for lineIdx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "cpy":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2016 day12: line %d: cpy expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			src, err := parseDay12Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2016 day12: line %d: %w", lineIdx+1, err)
			}
			dstReg, ok := parseDay12Reg(fields[2])
			if !ok {
				return nil, fmt.Errorf("y2016 day12: line %d: cpy destination must be register a-d, got %q", lineIdx+1, fields[2])
			}
			program = append(program, day12Inst{
				op: day12OpCpy,
				x:  src,
				y:  day12Operand{isReg: true, reg: dstReg},
			})

		case "inc", "dec":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2016 day12: line %d: %s expects 1 argument, got %d", lineIdx+1, fields[0], len(fields)-1)
			}
			reg, ok := parseDay12Reg(fields[1])
			if !ok {
				return nil, fmt.Errorf("y2016 day12: line %d: %s target must be register a-d, got %q", lineIdx+1, fields[0], fields[1])
			}
			op := day12OpInc
			if fields[0] == "dec" {
				op = day12OpDec
			}
			program = append(program, day12Inst{
				op: op,
				x:  day12Operand{isReg: true, reg: reg},
			})

		case "jnz":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2016 day12: line %d: jnz expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			cond, err := parseDay12Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2016 day12: line %d: %w", lineIdx+1, err)
			}
			offset, err := parseDay12Operand(fields[2])
			if err != nil {
				return nil, fmt.Errorf("y2016 day12: line %d: %w", lineIdx+1, err)
			}
			program = append(program, day12Inst{
				op: day12OpJnz,
				x:  cond,
				y:  offset,
			})

		default:
			return nil, fmt.Errorf("y2016 day12: line %d: unknown instruction %q", lineIdx+1, fields[0])
		}
	}

	if len(program) == 0 {
		return nil, fmt.Errorf("y2016 day12: empty program")
	}

	return program, nil
}

func runDay12(ctx context.Context, program []day12Inst, regs [4]int64) ([4]int64, error) {
	if err := ctx.Err(); err != nil {
		return regs, err
	}

	ip := 0
	for steps := uint64(0); ip >= 0 && ip < len(program); steps++ {
		if steps&0xFFF == 0 {
			if err := ctx.Err(); err != nil {
				return regs, err
			}
		}

		if ip+2 < len(program) {
			jnz := program[ip+2]
			if jnz.op == day12OpJnz && jnz.x.isReg && !jnz.y.isReg && jnz.y.val == -2 && regs[jnz.x.reg] > 0 {
				if program[ip].op == day12OpInc && program[ip+1].op == day12OpDec && program[ip+1].x.reg == jnz.x.reg && program[ip].x.reg != jnz.x.reg {
					regs[program[ip].x.reg] += regs[jnz.x.reg]
					regs[jnz.x.reg] = 0
					ip += 3
					continue
				}
				if program[ip].op == day12OpDec && program[ip+1].op == day12OpInc && program[ip].x.reg == jnz.x.reg && program[ip+1].x.reg != jnz.x.reg {
					regs[program[ip+1].x.reg] += regs[jnz.x.reg]
					regs[jnz.x.reg] = 0
					ip += 3
					continue
				}
			}
		}

		inst := program[ip]
		switch inst.op {
		case day12OpCpy:
			regs[inst.y.reg] = inst.x.eval(&regs)
			ip++
		case day12OpInc:
			regs[inst.x.reg]++
			ip++
		case day12OpDec:
			regs[inst.x.reg]--
			ip++
		case day12OpJnz:
			if inst.x.eval(&regs) != 0 {
				ip += int(inst.y.eval(&regs))
			} else {
				ip++
			}
		}
	}

	return regs, nil
}

func solveDay12(ctx context.Context, input string, initRegs [4]int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	program, err := parseDay12Program(input)
	if err != nil {
		return "", err
	}

	regs, err := runDay12(ctx, program, initRegs)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(regs[0], 10), nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	return solveDay12(ctx, input, [4]int64{})
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	return solveDay12(ctx, input, [4]int64{0, 0, 1, 0})
}

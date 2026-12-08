package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 23, 1, solveDay23Part1)
	registry.Register(2016, 23, 2, solveDay23Part2)
}

type day23Op int

const (
	day23OpCpy day23Op = iota
	day23OpInc
	day23OpDec
	day23OpJnz
	day23OpTgl
)

type day23Operand struct {
	isReg bool
	reg   int
	val   int64
}

func (o day23Operand) eval(regs *[4]int64) int64 {
	if o.isReg {
		return regs[o.reg]
	}
	return o.val
}

type day23Inst struct {
	op day23Op
	x  day23Operand
	y  day23Operand
}

func parseDay23Reg(s string) (int, bool) {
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

func parseDay23Operand(s string) (day23Operand, error) {
	if reg, ok := parseDay23Reg(s); ok {
		return day23Operand{isReg: true, reg: reg}, nil
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return day23Operand{}, fmt.Errorf("invalid operand %q: %w", s, err)
	}
	return day23Operand{val: val}, nil
}

func parseDay23Program(input string) ([]day23Inst, error) {
	lines := strings.Split(input, "\n")
	program := make([]day23Inst, 0, len(lines))

	for lineIdx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "cpy":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2016 day23: line %d: cpy expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			src, err := parseDay23Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2016 day23: line %d: %w", lineIdx+1, err)
			}
			dstReg, ok := parseDay23Reg(fields[2])
			if !ok {
				return nil, fmt.Errorf("y2016 day23: line %d: cpy destination must be register a-d, got %q", lineIdx+1, fields[2])
			}
			program = append(program, day23Inst{
				op: day23OpCpy,
				x:  src,
				y:  day23Operand{isReg: true, reg: dstReg},
			})

		case "inc", "dec":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2016 day23: line %d: %s expects 1 argument, got %d", lineIdx+1, fields[0], len(fields)-1)
			}
			reg, ok := parseDay23Reg(fields[1])
			if !ok {
				return nil, fmt.Errorf("y2016 day23: line %d: %s target must be register a-d, got %q", lineIdx+1, fields[0], fields[1])
			}
			op := day23OpInc
			if fields[0] == "dec" {
				op = day23OpDec
			}
			program = append(program, day23Inst{
				op: op,
				x:  day23Operand{isReg: true, reg: reg},
			})

		case "jnz":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2016 day23: line %d: jnz expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			cond, err := parseDay23Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2016 day23: line %d: %w", lineIdx+1, err)
			}
			offset, err := parseDay23Operand(fields[2])
			if err != nil {
				return nil, fmt.Errorf("y2016 day23: line %d: %w", lineIdx+1, err)
			}
			program = append(program, day23Inst{
				op: day23OpJnz,
				x:  cond,
				y:  offset,
			})

		case "tgl":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2016 day23: line %d: tgl expects 1 argument, got %d", lineIdx+1, len(fields)-1)
			}
			offset, err := parseDay23Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2016 day23: line %d: %w", lineIdx+1, err)
			}
			program = append(program, day23Inst{
				op: day23OpTgl,
				x:  offset,
			})

		default:
			return nil, fmt.Errorf("y2016 day23: line %d: unknown instruction %q", lineIdx+1, fields[0])
		}
	}

	if len(program) == 0 {
		return nil, fmt.Errorf("y2016 day23: empty program")
	}

	return program, nil
}

func toggleDay23Op(op day23Op) day23Op {
	switch op {
	case day23OpInc:
		return day23OpDec
	case day23OpDec, day23OpTgl:
		return day23OpInc
	case day23OpJnz:
		return day23OpCpy
	case day23OpCpy:
		return day23OpJnz
	default:
		return op
	}
}

func matchIncDecPair(first, second day23Inst) (incReg, decReg int, ok bool) {
	if !first.x.isReg || !second.x.isReg {
		return 0, 0, false
	}
	if first.op == day23OpInc && second.op == day23OpDec && first.x.reg != second.x.reg {
		return first.x.reg, second.x.reg, true
	}
	if first.op == day23OpDec && second.op == day23OpInc && first.x.reg != second.x.reg {
		return second.x.reg, first.x.reg, true
	}
	return 0, 0, false
}

func tryPeepholeMul(program []day23Inst, ip int64, regs *[4]int64) bool {
	if ip+5 >= int64(len(program)) {
		return false
	}
	i0 := program[ip]
	if i0.op != day23OpCpy || !i0.y.isReg {
		return false
	}
	cReg := i0.y.reg

	aReg, decInnerReg, ok := matchIncDecPair(program[ip+1], program[ip+2])
	if !ok || decInnerReg != cReg {
		return false
	}

	i3 := program[ip+3]
	if i3.op != day23OpJnz || !i3.x.isReg || i3.x.reg != cReg || i3.y.isReg || i3.y.val != -2 {
		return false
	}

	i4 := program[ip+4]
	if i4.op != day23OpDec || !i4.x.isReg {
		return false
	}
	dReg := i4.x.reg

	i5 := program[ip+5]
	if i5.op != day23OpJnz || !i5.x.isReg || i5.x.reg != dReg || i5.y.isReg || i5.y.val != -5 {
		return false
	}

	if aReg == dReg || cReg == dReg {
		return false
	}
	if i0.x.isReg && (i0.x.reg == aReg || i0.x.reg == cReg || i0.x.reg == dReg) {
		return false
	}

	srcVal := i0.x.eval(regs)
	if srcVal <= 0 || regs[dReg] <= 0 {
		return false
	}

	regs[aReg] += srcVal * regs[dReg]
	regs[cReg] = 0
	regs[dReg] = 0
	return true
}

func tryPeepholeAdd(program []day23Inst, ip int64, regs *[4]int64) bool {
	if ip+2 >= int64(len(program)) {
		return false
	}
	jnz := program[ip+2]
	if jnz.op != day23OpJnz || !jnz.x.isReg || jnz.y.isReg || jnz.y.val != -2 || regs[jnz.x.reg] <= 0 {
		return false
	}
	incReg, decReg, ok := matchIncDecPair(program[ip], program[ip+1])
	if !ok || decReg != jnz.x.reg {
		return false
	}

	regs[incReg] += regs[decReg]
	regs[decReg] = 0
	return true
}

func runDay23(ctx context.Context, program []day23Inst, regs [4]int64) ([4]int64, error) {
	if err := ctx.Err(); err != nil {
		return regs, err
	}

	n := int64(len(program))
	ip := int64(0)
	for steps := uint64(0); ip >= 0 && ip < n; steps++ {
		if steps&0xFFF == 0 {
			if err := ctx.Err(); err != nil {
				return regs, err
			}
		}

		if tryPeepholeMul(program, ip, &regs) {
			ip += 6
			continue
		}
		if tryPeepholeAdd(program, ip, &regs) {
			ip += 3
			continue
		}

		inst := program[ip]
		switch inst.op {
		case day23OpCpy:
			if inst.y.isReg {
				regs[inst.y.reg] = inst.x.eval(&regs)
			}
			ip++
		case day23OpInc:
			if inst.x.isReg {
				regs[inst.x.reg]++
			}
			ip++
		case day23OpDec:
			if inst.x.isReg {
				regs[inst.x.reg]--
			}
			ip++
		case day23OpJnz:
			if inst.x.eval(&regs) != 0 {
				ip += inst.y.eval(&regs)
			} else {
				ip++
			}
		case day23OpTgl:
			target := ip + inst.x.eval(&regs)
			if target >= 0 && target < n {
				program[target].op = toggleDay23Op(program[target].op)
			}
			ip++
		}
	}

	return regs, nil
}

func solveDay23(ctx context.Context, input string, initRegs [4]int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	program, err := parseDay23Program(input)
	if err != nil {
		return "", err
	}

	regs, err := runDay23(ctx, program, initRegs)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(regs[0], 10), nil
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	return solveDay23(ctx, input, [4]int64{7, 0, 0, 0})
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	return solveDay23(ctx, input, [4]int64{12, 0, 0, 0})
}

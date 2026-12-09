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
	registry.Register(2017, 23, 2, solveDay23Part2)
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

const day23PeepholeMaxVal = 3_000_000_000

func day23RegistersDistinct(regs ...byte) bool {
	for i := 0; i < len(regs); i++ {
		for j := i + 1; j < len(regs); j++ {
			if regs[i] == regs[j] {
				return false
			}
		}
	}
	return true
}

func day23OperandUsesAnyReg(op day23Operand, targets ...byte) bool {
	if !op.isReg {
		return false
	}
	for _, r := range targets {
		if op.reg == r {
			return true
		}
	}
	return false
}

func day23MatchMulPair(iSet, iMul day23Instruction, gReg, dReg, eReg byte) bool {
	if iSet.op != day23OpSet || !iSet.x.isReg || iSet.x.reg != gReg || !iSet.y.isReg {
		return false
	}
	if iMul.op != day23OpMul || !iMul.x.isReg || iMul.x.reg != gReg || !iMul.y.isReg {
		return false
	}
	r1, r2 := iSet.y.reg, iMul.y.reg
	return (r1 == dReg && r2 == eReg) || (r1 == eReg && r2 == dReg)
}

func day23HasFactorInRange(ctx context.Context, bVal, dStart, eStart int64) (bool, error) {
	if dStart == 2 && eStart == 2 {
		if bVal%2 == 0 {
			return true, nil
		}
		for step, d := uint64(0), int64(3); d <= bVal/d; step, d = step+1, d+2 {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return false, err
				}
			}
			if bVal%d == 0 {
				return true, nil
			}
		}
		return false, nil
	}

	for step, k := uint64(0), int64(2); k <= bVal/k; step, k = step+1, k+1 {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		if bVal%k == 0 {
			other := bVal / k
			if (k >= dStart && other >= eStart) || (other >= dStart && k >= eStart) {
				return true, nil
			}
		}
	}
	return false, nil
}

// tryPeepholeDay23DoubleFactorLoop accelerates the 15-instruction nested D/E
// factor-search loop used by the AoC 2017 Day 23 coprocessor program.
func tryPeepholeDay23DoubleFactorLoop(ctx context.Context, prog []day23Instruction, pc int64, regs *[128]int64) (bool, error) {
	if pc+14 >= int64(len(prog)) {
		return false, nil
	}

	i0 := prog[pc]
	i1 := prog[pc+1]
	i2 := prog[pc+2]
	i3 := prog[pc+3]
	i4 := prog[pc+4]
	i5 := prog[pc+5]
	i6 := prog[pc+6]
	i7 := prog[pc+7]
	i8 := prog[pc+8]
	i9 := prog[pc+9]
	i10 := prog[pc+10]
	i11 := prog[pc+11]
	i12 := prog[pc+12]
	i13 := prog[pc+13]
	i14 := prog[pc+14]

	if i0.op != day23OpSet || !i0.x.isReg ||
		i1.op != day23OpSet || !i1.x.isReg ||
		i2.op != day23OpSet || !i2.x.isReg ||
		i4.op != day23OpSub || !i4.x.isReg || !i4.y.isReg {
		return false, nil
	}

	dReg := i0.x.reg
	eReg := i1.x.reg
	gReg := i2.x.reg
	bReg := i4.y.reg
	if i6.op != day23OpSet || !i6.x.isReg {
		return false, nil
	}
	fReg := i6.x.reg

	if !day23RegistersDistinct(bReg, dReg, eReg, fReg, gReg) {
		return false, nil
	}
	if !day23MatchMulPair(i2, i3, gReg, dReg, eReg) {
		return false, nil
	}
	if i4.x.reg != gReg ||
		i5.op != day23OpJnz || !i5.x.isReg || i5.x.reg != gReg || i5.y.isReg || i5.y.val != 2 ||
		i7.op != day23OpSub || !i7.x.isReg || i7.x.reg != eReg || i7.y.isReg || i7.y.val != -1 ||
		i8.op != day23OpSet || !i8.x.isReg || i8.x.reg != gReg || !i8.y.isReg || i8.y.reg != eReg ||
		i9.op != day23OpSub || !i9.x.isReg || i9.x.reg != gReg || !i9.y.isReg || i9.y.reg != bReg ||
		i10.op != day23OpJnz || !i10.x.isReg || i10.x.reg != gReg || i10.y.isReg || i10.y.val != -8 ||
		i11.op != day23OpSub || !i11.x.isReg || i11.x.reg != dReg || i11.y.isReg || i11.y.val != -1 ||
		i12.op != day23OpSet || !i12.x.isReg || i12.x.reg != gReg || !i12.y.isReg || i12.y.reg != dReg ||
		i13.op != day23OpSub || !i13.x.isReg || i13.x.reg != gReg || !i13.y.isReg || i13.y.reg != bReg ||
		i14.op != day23OpJnz || !i14.x.isReg || i14.x.reg != gReg || i14.y.isReg || i14.y.val != -13 {
		return false, nil
	}
	if day23OperandUsesAnyReg(i1.y, dReg, eReg, fReg, gReg) ||
		day23OperandUsesAnyReg(i6.y, dReg, eReg, fReg, gReg) {
		return false, nil
	}

	bVal := regs[bReg]
	dStart := i0.y.eval(regs)
	eStart := i1.y.eval(regs)
	if dStart < 1 || dStart >= bVal || eStart < 1 || eStart >= bVal || bVal > day23PeepholeMaxVal {
		return false, nil
	}

	found, err := day23HasFactorInRange(ctx, bVal, dStart, eStart)
	if err != nil {
		return false, err
	}
	if found {
		regs[fReg] = i6.y.eval(regs)
	}
	regs[dReg] = bVal
	regs[eReg] = bVal
	regs[gReg] = 0
	return true, nil
}

// tryPeepholeDay23InnerFactorLoop accelerates the 9-instruction inner E loop
// checking whether any e in [eStart, bVal-1] satisfies dVal*e == bVal.
func tryPeepholeDay23InnerFactorLoop(prog []day23Instruction, pc int64, regs *[128]int64) bool {
	if pc+8 >= int64(len(prog)) {
		return false
	}

	i0 := prog[pc]
	i1 := prog[pc+1]
	i2 := prog[pc+2]
	i3 := prog[pc+3]
	i4 := prog[pc+4]
	i5 := prog[pc+5]
	i6 := prog[pc+6]
	i7 := prog[pc+7]
	i8 := prog[pc+8]

	if i0.op != day23OpSet || !i0.x.isReg || !i0.y.isReg ||
		i1.op != day23OpMul || !i1.x.isReg || !i1.y.isReg ||
		i2.op != day23OpSub || !i2.x.isReg || !i2.y.isReg ||
		i4.op != day23OpSet || !i4.x.isReg ||
		i5.op != day23OpSub || !i5.x.isReg || i5.y.isReg || i5.y.val != -1 {
		return false
	}

	gReg := i0.x.reg
	bReg := i2.y.reg
	fReg := i4.x.reg
	eReg := i5.x.reg

	var dReg byte
	switch {
	case i0.y.reg == eReg:
		dReg = i1.y.reg
	case i1.y.reg == eReg:
		dReg = i0.y.reg
	default:
		return false
	}

	if !day23RegistersDistinct(bReg, dReg, eReg, fReg, gReg) {
		return false
	}
	if i1.x.reg != gReg ||
		i2.x.reg != gReg ||
		i3.op != day23OpJnz || !i3.x.isReg || i3.x.reg != gReg || i3.y.isReg || i3.y.val != 2 ||
		i6.op != day23OpSet || !i6.x.isReg || i6.x.reg != gReg || !i6.y.isReg || i6.y.reg != eReg ||
		i7.op != day23OpSub || !i7.x.isReg || i7.x.reg != gReg || !i7.y.isReg || i7.y.reg != bReg ||
		i8.op != day23OpJnz || !i8.x.isReg || i8.x.reg != gReg || i8.y.isReg || i8.y.val != -8 {
		return false
	}
	if day23OperandUsesAnyReg(i4.y, eReg, fReg, gReg) {
		return false
	}

	bVal := regs[bReg]
	dVal := regs[dReg]
	eStart := regs[eReg]
	if dVal <= 0 || dVal > day23PeepholeMaxVal || eStart < 0 || eStart >= bVal || bVal > day23PeepholeMaxVal {
		return false
	}

	if bVal%dVal == 0 {
		q := bVal / dVal
		if q >= eStart && q < bVal {
			regs[fReg] = i4.y.eval(regs)
		}
	}
	regs[eReg] = bVal
	regs[gReg] = 0
	return true
}

func runDay23(ctx context.Context, prog []day23Instruction, initA int64, optimize bool) ([128]int64, int64, error) {
	var regs [128]int64
	regs['a'] = initA

	var pc int64
	var mulCount int64
	var steps uint64

	for pc >= 0 && pc < int64(len(prog)) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return regs, mulCount, err
			}
		}
		steps++

		if optimize {
			matched, err := tryPeepholeDay23DoubleFactorLoop(ctx, prog, pc, &regs)
			if err != nil {
				return regs, mulCount, err
			}
			if matched {
				pc += 15
				continue
			}
			if tryPeepholeDay23InnerFactorLoop(prog, pc, &regs) {
				pc += 9
				continue
			}
		}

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
					return regs, mulCount, fmt.Errorf("y2017 day23: infinite self-jump at pc %d", pc)
				}
				pc += offset
			} else {
				pc++
			}
		}
	}

	return regs, mulCount, nil
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	prog, err := parseDay23Program(ctx, input)
	if err != nil {
		return "", err
	}

	_, mulCount, err := runDay23(ctx, prog, 0, false)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(mulCount, 10), nil
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	prog, err := parseDay23Program(ctx, input)
	if err != nil {
		return "", err
	}

	regs, _, err := runDay23(ctx, prog, 1, true)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(regs['h'], 10), nil
}

package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 25, 1, solveDay25Part1)
}

const day25MaxOutputs = 1000

type day25Op int

const (
	day25OpCpy day25Op = iota
	day25OpInc
	day25OpDec
	day25OpJnz
	day25OpTgl
	day25OpOut
)

type day25Operand struct {
	isReg bool
	reg   int
	val   int64
}

func (o day25Operand) eval(regs *[4]int64) int64 {
	if o.isReg {
		return regs[o.reg]
	}
	return o.val
}

type day25Inst struct {
	op day25Op
	x  day25Operand
	y  day25Operand
}

type day25OutState struct {
	ip       int64
	regs     [4]int64
	expected int64
}

type day25MachineState struct {
	ip   int64
	regs [4]int64
}

func parseDay25Reg(s string) (int, bool) {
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

func parseDay25Operand(s string) (day25Operand, error) {
	if reg, ok := parseDay25Reg(s); ok {
		return day25Operand{isReg: true, reg: reg}, nil
	}
	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return day25Operand{}, fmt.Errorf("invalid operand %q: %w", s, err)
	}
	return day25Operand{val: val}, nil
}

func parseDay25Program(input string) ([]day25Inst, bool, error) {
	lines := strings.Split(input, "\n")
	program := make([]day25Inst, 0, len(lines))
	hasTgl := false
	hasOut := false

	for lineIdx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "cpy":
			if len(fields) != 3 {
				return nil, false, fmt.Errorf("y2016 day25: line %d: cpy expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			src, err := parseDay25Operand(fields[1])
			if err != nil {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %w", lineIdx+1, err)
			}
			dstReg, ok := parseDay25Reg(fields[2])
			if !ok {
				return nil, false, fmt.Errorf("y2016 day25: line %d: cpy destination must be register a-d, got %q", lineIdx+1, fields[2])
			}
			program = append(program, day25Inst{
				op: day25OpCpy,
				x:  src,
				y:  day25Operand{isReg: true, reg: dstReg},
			})

		case "inc", "dec":
			if len(fields) != 2 {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %s expects 1 argument, got %d", lineIdx+1, fields[0], len(fields)-1)
			}
			reg, ok := parseDay25Reg(fields[1])
			if !ok {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %s target must be register a-d, got %q", lineIdx+1, fields[0], fields[1])
			}
			op := day25OpInc
			if fields[0] == "dec" {
				op = day25OpDec
			}
			program = append(program, day25Inst{
				op: op,
				x:  day25Operand{isReg: true, reg: reg},
			})

		case "jnz":
			if len(fields) != 3 {
				return nil, false, fmt.Errorf("y2016 day25: line %d: jnz expects 2 arguments, got %d", lineIdx+1, len(fields)-1)
			}
			cond, err := parseDay25Operand(fields[1])
			if err != nil {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %w", lineIdx+1, err)
			}
			offset, err := parseDay25Operand(fields[2])
			if err != nil {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %w", lineIdx+1, err)
			}
			program = append(program, day25Inst{
				op: day25OpJnz,
				x:  cond,
				y:  offset,
			})

		case "tgl", "out":
			if len(fields) != 2 {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %s expects 1 argument, got %d", lineIdx+1, fields[0], len(fields)-1)
			}
			arg, err := parseDay25Operand(fields[1])
			if err != nil {
				return nil, false, fmt.Errorf("y2016 day25: line %d: %w", lineIdx+1, err)
			}
			op := day25OpTgl
			if fields[0] == "out" {
				op = day25OpOut
				hasOut = true
			} else {
				hasTgl = true
			}
			program = append(program, day25Inst{
				op: op,
				x:  arg,
			})

		default:
			return nil, false, fmt.Errorf("y2016 day25: line %d: unknown instruction %q", lineIdx+1, fields[0])
		}
	}

	if len(program) == 0 {
		return nil, false, fmt.Errorf("y2016 day25: empty program")
	}
	if !hasOut {
		return nil, false, fmt.Errorf("y2016 day25: program has no out instruction")
	}

	return program, hasTgl, nil
}

func toggleDay25Op(op day25Op) day25Op {
	switch op {
	case day25OpInc:
		return day25OpDec
	case day25OpDec, day25OpTgl, day25OpOut:
		return day25OpInc
	case day25OpJnz:
		return day25OpCpy
	case day25OpCpy:
		return day25OpJnz
	default:
		return op
	}
}

func matchDay25IncDecPair(first, second day25Inst) (incReg, decReg int, ok bool) {
	if !first.x.isReg || !second.x.isReg || first.x.reg == second.x.reg {
		return 0, 0, false
	}
	if first.op == day25OpInc && second.op == day25OpDec {
		return first.x.reg, second.x.reg, true
	}
	if first.op == day25OpDec && second.op == day25OpInc {
		return second.x.reg, first.x.reg, true
	}
	return 0, 0, false
}

func matchDay25DecPair(first, second day25Inst, regA, regB int) bool {
	if first.op != day25OpDec || second.op != day25OpDec || !first.x.isReg || !second.x.isReg {
		return false
	}
	return (first.x.reg == regA && second.x.reg == regB) || (first.x.reg == regB && second.x.reg == regA)
}

func tryDay25PeepholeMul(program []day25Inst, ip int64, regs *[4]int64) bool {
	if ip+5 >= int64(len(program)) {
		return false
	}
	i0 := program[ip]
	if i0.op != day25OpCpy || !i0.y.isReg {
		return false
	}
	cReg := i0.y.reg

	aReg, decInnerReg, ok := matchDay25IncDecPair(program[ip+1], program[ip+2])
	if !ok || decInnerReg != cReg {
		return false
	}

	i3 := program[ip+3]
	if i3.op != day25OpJnz || !i3.x.isReg || i3.x.reg != cReg || i3.y.isReg || i3.y.val != -2 {
		return false
	}

	i4 := program[ip+4]
	if i4.op != day25OpDec || !i4.x.isReg {
		return false
	}
	dReg := i4.x.reg

	i5 := program[ip+5]
	if i5.op != day25OpJnz || !i5.x.isReg || i5.x.reg != dReg || i5.y.isReg || i5.y.val != -5 {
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

func tryDay25PeepholeAdd(program []day25Inst, ip int64, regs *[4]int64) bool {
	if ip+2 >= int64(len(program)) {
		return false
	}
	jnz := program[ip+2]
	if jnz.op != day25OpJnz || !jnz.x.isReg || jnz.y.isReg || jnz.y.val != -2 || regs[jnz.x.reg] <= 0 {
		return false
	}
	incReg, decReg, ok := matchDay25IncDecPair(program[ip], program[ip+1])
	if !ok || decReg != jnz.x.reg {
		return false
	}

	regs[incReg] += regs[decReg]
	regs[decReg] = 0
	return true
}

func tryDay25PeepholeDivMod(program []day25Inst, ip int64, regs *[4]int64) bool {
	if ip+7 >= int64(len(program)) {
		return false
	}
	i0 := program[ip]
	if i0.op != day25OpCpy || !i0.y.isReg {
		return false
	}
	cReg := i0.y.reg

	i1 := program[ip+1]
	if i1.op != day25OpJnz || !i1.x.isReg || i1.y.isReg || i1.y.val != 2 {
		return false
	}
	bReg := i1.x.reg

	i2 := program[ip+2]
	if i2.op != day25OpJnz || i2.x.isReg || i2.x.val == 0 || i2.y.isReg || i2.y.val != 6 {
		return false
	}

	if !matchDay25DecPair(program[ip+3], program[ip+4], bReg, cReg) {
		return false
	}

	i5 := program[ip+5]
	if i5.op != day25OpJnz || !i5.x.isReg || i5.x.reg != cReg || i5.y.isReg || i5.y.val != -4 {
		return false
	}

	i6 := program[ip+6]
	if i6.op != day25OpInc || !i6.x.isReg {
		return false
	}
	aReg := i6.x.reg

	i7 := program[ip+7]
	if i7.op != day25OpJnz || i7.x.isReg || i7.x.val == 0 || i7.y.isReg || i7.y.val != -7 {
		return false
	}

	if aReg == bReg || aReg == cReg || bReg == cReg {
		return false
	}
	if i0.x.isReg && (i0.x.reg == aReg || i0.x.reg == bReg || i0.x.reg == cReg) {
		return false
	}

	k := i0.x.eval(regs)
	if k <= 0 || regs[bReg] < 0 {
		return false
	}

	b := regs[bReg]
	regs[aReg] += b / k
	regs[bReg] = 0
	regs[cReg] = k - (b % k)
	return true
}

func runDay25Candidate(
	ctx context.Context,
	program []day25Inst,
	initA int64,
	seenOut map[day25OutState]struct{},
	enablePeepholes bool,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	clear(seenOut)

	n := int64(len(program))
	regs := [4]int64{initA, 0, 0, 0}
	ip := int64(0)
	expected := int64(0)
	outputs := 0

	var (
		backJumps     uint64
		brentPower    uint64 = 1
		brentLam      uint64
		brentTortoise day25MachineState
	)

	for steps := uint64(0); ip >= 0 && ip < n; steps++ {
		if steps&0xFFF == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}

		if enablePeepholes {
			if tryDay25PeepholeDivMod(program, ip, &regs) {
				ip += 8
				continue
			}
			if tryDay25PeepholeMul(program, ip, &regs) {
				ip += 6
				continue
			}
			if tryDay25PeepholeAdd(program, ip, &regs) {
				ip += 3
				continue
			}
		}

		inst := program[ip]
		switch inst.op {
		case day25OpCpy:
			if inst.y.isReg {
				regs[inst.y.reg] = inst.x.eval(&regs)
			}
			ip++
		case day25OpInc:
			if inst.x.isReg {
				regs[inst.x.reg]++
			}
			ip++
		case day25OpDec:
			if inst.x.isReg {
				regs[inst.x.reg]--
			}
			ip++
		case day25OpJnz:
			if inst.x.eval(&regs) != 0 {
				nextIP := ip + inst.y.eval(&regs)
				if nextIP <= ip {
					cur := day25MachineState{ip: nextIP, regs: regs}
					if backJumps == 0 {
						brentTortoise = cur
						brentPower = 1
						brentLam = 0
						backJumps = 1
					} else {
						if cur == brentTortoise {
							return false, nil
						}
						if brentLam == brentPower {
							brentTortoise = cur
							brentPower *= 2
							brentLam = 0
						}
						brentLam++
						backJumps++
					}
				}
				ip = nextIP
			} else {
				ip++
			}
		case day25OpTgl:
			target := ip + inst.x.eval(&regs)
			if target >= 0 && target < n {
				program[target].op = toggleDay25Op(program[target].op)
				clear(seenOut)
				backJumps = 0
				brentPower = 1
				brentLam = 0
			}
			ip++
		case day25OpOut:
			if inst.x.eval(&regs) != expected {
				return false, nil
			}
			state := day25OutState{ip: ip, regs: regs, expected: expected}
			if _, ok := seenOut[state]; ok {
				return true, nil
			}
			seenOut[state] = struct{}{}
			expected ^= 1
			outputs++
			if outputs >= day25MaxOutputs {
				return true, nil
			}
			backJumps = 0
			brentPower = 1
			brentLam = 0
			ip++
		}
	}

	return false, nil
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	program, hasTgl, err := parseDay25Program(input)
	if err != nil {
		return "", err
	}

	seenOut := make(map[day25OutState]struct{})
	var workProg []day25Inst
	if hasTgl {
		workProg = make([]day25Inst, len(program))
	}

	for initA := int64(1); ; initA++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		runProg := program
		if hasTgl {
			copy(workProg, program)
			runProg = workProg
		}

		ok, err := runDay25Candidate(ctx, runProg, initA, seenOut, true)
		if err != nil {
			return "", err
		}
		if ok {
			return strconv.FormatInt(initA, 10), nil
		}
	}
}

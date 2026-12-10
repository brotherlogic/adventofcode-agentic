package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 19, 1, solveDay19Part1)
	registry.Register(2018, 19, 2, solveDay19Part2)
}

type day19Op uint8

const (
	day19Addr day19Op = iota
	day19Addi
	day19Mulr
	day19Muli
	day19Banr
	day19Bani
	day19Borr
	day19Bori
	day19Setr
	day19Seti
	day19Gtir
	day19Gtri
	day19Gtrr
	day19Eqir
	day19Eqri
	day19Eqrr
)

type day19OpMeta struct {
	op   day19Op
	aReg bool
	bReg bool
}

var day19OpcodeTable = map[string]day19OpMeta{
	"addr": {op: day19Addr, aReg: true, bReg: true},
	"addi": {op: day19Addi, aReg: true, bReg: false},
	"mulr": {op: day19Mulr, aReg: true, bReg: true},
	"muli": {op: day19Muli, aReg: true, bReg: false},
	"banr": {op: day19Banr, aReg: true, bReg: true},
	"bani": {op: day19Bani, aReg: true, bReg: false},
	"borr": {op: day19Borr, aReg: true, bReg: true},
	"bori": {op: day19Bori, aReg: true, bReg: false},
	"setr": {op: day19Setr, aReg: true, bReg: false},
	"seti": {op: day19Seti, aReg: false, bReg: false},
	"gtir": {op: day19Gtir, aReg: false, bReg: true},
	"gtri": {op: day19Gtri, aReg: true, bReg: false},
	"gtrr": {op: day19Gtrr, aReg: true, bReg: true},
	"eqir": {op: day19Eqir, aReg: false, bReg: true},
	"eqri": {op: day19Eqri, aReg: true, bReg: false},
	"eqrr": {op: day19Eqrr, aReg: true, bReg: true},
}

type day19Inst struct {
	op day19Op
	a  int
	b  int
	c  int
}

type day19Program struct {
	ipReg        int
	instructions []day19Inst
}

type day19Regs [6]int

func day19ValidReg(r int) bool {
	return r >= 0 && r < 6
}

func day19BoolToInt(cond bool) int {
	if cond {
		return 1
	}
	return 0
}

func parseDay19Input(input string) (day19Program, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	prog := day19Program{ipReg: -1}
	hasIP := false

	for idx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if fields[0] == "#ip" {
			if hasIP {
				return day19Program{}, fmt.Errorf("y2018 day19: line %d: duplicate #ip directive", idx+1)
			}
			if len(prog.instructions) > 0 {
				return day19Program{}, fmt.Errorf("y2018 day19: line %d: #ip directive must appear before instructions", idx+1)
			}
			if len(fields) != 2 {
				return day19Program{}, fmt.Errorf("y2018 day19: line %d: expected '#ip <register>', got %q", idx+1, line)
			}
			ipReg, err := strconv.Atoi(fields[1])
			if err != nil || !day19ValidReg(ipReg) {
				return day19Program{}, fmt.Errorf("y2018 day19: line %d: invalid #ip register %q", idx+1, fields[1])
			}
			prog.ipReg = ipReg
			hasIP = true
			continue
		}

		if !hasIP {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: missing #ip directive before instruction %q", idx+1, line)
		}
		if len(fields) != 4 {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: expected 4 fields in %q", idx+1, line)
		}

		meta, ok := day19OpcodeTable[fields[0]]
		if !ok {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: unknown opcode %q", idx+1, fields[0])
		}

		a, err := strconv.Atoi(fields[1])
		if err != nil {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: invalid operand A %q: %w", idx+1, fields[1], err)
		}
		b, err := strconv.Atoi(fields[2])
		if err != nil {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: invalid operand B %q: %w", idx+1, fields[2], err)
		}
		c, err := strconv.Atoi(fields[3])
		if err != nil {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: invalid operand C %q: %w", idx+1, fields[3], err)
		}

		if meta.aReg && !day19ValidReg(a) {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: register operand A=%d out of range [0, 5]", idx+1, a)
		}
		if meta.bReg && !day19ValidReg(b) {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: register operand B=%d out of range [0, 5]", idx+1, b)
		}
		if !day19ValidReg(c) {
			return day19Program{}, fmt.Errorf("y2018 day19: line %d: register operand C=%d out of range [0, 5]", idx+1, c)
		}

		prog.instructions = append(prog.instructions, day19Inst{
			op: meta.op,
			a:  a,
			b:  b,
			c:  c,
		})
	}

	if !hasIP {
		return day19Program{}, fmt.Errorf("y2018 day19: missing #ip directive")
	}
	if len(prog.instructions) == 0 {
		return day19Program{}, fmt.Errorf("y2018 day19: program contains no instructions")
	}

	return prog, nil
}

type day19OuterLoop struct {
	outerReg  int
	innerReg  int
	tmpReg    int
	targetReg int
	accReg    int
}

type day19InnerLoop struct {
	outerReg  int
	innerReg  int
	tmpReg    int
	targetReg int
	accReg    int
	addInner  bool
}

func day19MatchPair(inst day19Inst, r1, r2 int) bool {
	return (inst.a == r1 && inst.b == r2) || (inst.a == r2 && inst.b == r1)
}

func day19MatchOther(inst day19Inst, known int) (int, bool) {
	if inst.a == known {
		return inst.b, true
	}
	if inst.b == known {
		return inst.a, true
	}
	return 0, false
}

func day19MatchJump(inst day19Inst, ipReg, targetIP, currentIP int) bool {
	return (inst.op == day19Seti && inst.a == targetIP-1 && inst.c == ipReg) ||
		(inst.op == day19Addi && inst.a == ipReg && inst.b == targetIP-currentIP-1 && inst.c == ipReg)
}

func day19DistinctRegs(r1, r2, r3, r4, r5, r6 int) bool {
	return ((1 << r1) | (1 << r2) | (1 << r3) | (1 << r4) | (1 << r5) | (1 << r6)) == 0x3f
}

// matchDay19OuterLoop matches the 15-instruction nested divisor-sum loop starting at start.
func matchDay19OuterLoop(prog day19Program, start int) (day19OuterLoop, bool) {
	if start+15 > len(prog.instructions) {
		return day19OuterLoop{}, false
	}
	insts := prog.instructions[start : start+15]
	ipReg := prog.ipReg

	if insts[0].op != day19Seti || insts[0].a != 1 {
		return day19OuterLoop{}, false
	}
	outerReg := insts[0].c

	if insts[1].op != day19Seti || insts[1].a != 1 {
		return day19OuterLoop{}, false
	}
	innerReg := insts[1].c

	if insts[2].op != day19Mulr || !day19MatchPair(insts[2], outerReg, innerReg) {
		return day19OuterLoop{}, false
	}
	tmpReg := insts[2].c

	if insts[3].op != day19Eqrr || insts[3].c != tmpReg {
		return day19OuterLoop{}, false
	}
	targetReg, ok := day19MatchOther(insts[3], tmpReg)
	if !ok {
		return day19OuterLoop{}, false
	}

	if insts[4].op != day19Addr || insts[4].c != ipReg || !day19MatchPair(insts[4], tmpReg, ipReg) {
		return day19OuterLoop{}, false
	}
	if !day19MatchJump(insts[5], ipReg, start+7, start+5) {
		return day19OuterLoop{}, false
	}

	if insts[6].op != day19Addr {
		return day19OuterLoop{}, false
	}
	accReg := insts[6].c
	addReg, ok := day19MatchOther(insts[6], accReg)
	if !ok || (addReg != outerReg && addReg != innerReg) {
		return day19OuterLoop{}, false
	}

	if insts[7].op != day19Addi || insts[7].a != innerReg || insts[7].b != 1 || insts[7].c != innerReg {
		return day19OuterLoop{}, false
	}
	if insts[8].op != day19Gtrr || insts[8].a != innerReg || insts[8].b != targetReg || insts[8].c != tmpReg {
		return day19OuterLoop{}, false
	}
	if insts[9].op != day19Addr || insts[9].c != ipReg || !day19MatchPair(insts[9], tmpReg, ipReg) {
		return day19OuterLoop{}, false
	}
	if !day19MatchJump(insts[10], ipReg, start+2, start+10) {
		return day19OuterLoop{}, false
	}

	if insts[11].op != day19Addi || insts[11].a != outerReg || insts[11].b != 1 || insts[11].c != outerReg {
		return day19OuterLoop{}, false
	}
	if insts[12].op != day19Gtrr || insts[12].a != outerReg || insts[12].b != targetReg || insts[12].c != tmpReg {
		return day19OuterLoop{}, false
	}
	if insts[13].op != day19Addr || insts[13].c != ipReg || !day19MatchPair(insts[13], tmpReg, ipReg) {
		return day19OuterLoop{}, false
	}
	if !day19MatchJump(insts[14], ipReg, start+1, start+14) {
		return day19OuterLoop{}, false
	}

	if !day19DistinctRegs(ipReg, outerReg, innerReg, tmpReg, targetReg, accReg) {
		return day19OuterLoop{}, false
	}

	return day19OuterLoop{
		outerReg:  outerReg,
		innerReg:  innerReg,
		tmpReg:    tmpReg,
		targetReg: targetReg,
		accReg:    accReg,
	}, true
}

// matchDay19InnerLoop matches the 9-instruction inner divisor-check loop starting at start.
func matchDay19InnerLoop(prog day19Program, start int) (day19InnerLoop, bool) {
	if start+9 > len(prog.instructions) {
		return day19InnerLoop{}, false
	}
	insts := prog.instructions[start : start+9]
	ipReg := prog.ipReg

	if insts[5].op != day19Addi || insts[5].b != 1 || insts[5].a != insts[5].c {
		return day19InnerLoop{}, false
	}
	innerReg := insts[5].c

	if insts[0].op != day19Mulr {
		return day19InnerLoop{}, false
	}
	outerReg, ok := day19MatchOther(insts[0], innerReg)
	if !ok {
		return day19InnerLoop{}, false
	}
	tmpReg := insts[0].c

	if insts[1].op != day19Eqrr || insts[1].c != tmpReg {
		return day19InnerLoop{}, false
	}
	targetReg, ok := day19MatchOther(insts[1], tmpReg)
	if !ok {
		return day19InnerLoop{}, false
	}

	if insts[2].op != day19Addr || insts[2].c != ipReg || !day19MatchPair(insts[2], tmpReg, ipReg) {
		return day19InnerLoop{}, false
	}
	if !day19MatchJump(insts[3], ipReg, start+5, start+3) {
		return day19InnerLoop{}, false
	}

	if insts[4].op != day19Addr {
		return day19InnerLoop{}, false
	}
	accReg := insts[4].c
	addReg, ok := day19MatchOther(insts[4], accReg)
	if !ok || (addReg != outerReg && addReg != innerReg) {
		return day19InnerLoop{}, false
	}

	if insts[6].op != day19Gtrr || insts[6].a != innerReg || insts[6].b != targetReg || insts[6].c != tmpReg {
		return day19InnerLoop{}, false
	}
	if insts[7].op != day19Addr || insts[7].c != ipReg || !day19MatchPair(insts[7], tmpReg, ipReg) {
		return day19InnerLoop{}, false
	}
	if !day19MatchJump(insts[8], ipReg, start, start+8) {
		return day19InnerLoop{}, false
	}

	if !day19DistinctRegs(ipReg, outerReg, innerReg, tmpReg, targetReg, accReg) {
		return day19InnerLoop{}, false
	}

	return day19InnerLoop{
		outerReg:  outerReg,
		innerReg:  innerReg,
		tmpReg:    tmpReg,
		targetReg: targetReg,
		accReg:    accReg,
		addInner:  addReg == innerReg,
	}, true
}

func day19SumDivisors(ctx context.Context, n int) (int, error) {
	sum := 0
	for d := 1; d <= n/d; d++ {
		if d&0xffff == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		if n%d == 0 {
			sum += d
			if other := n / d; other != d {
				sum += other
			}
		}
	}
	return sum, nil
}

func runDay19(ctx context.Context, prog day19Program, initialReg0 int) (day19Regs, error) {
	return runDay19Exec(ctx, prog, initialReg0, true)
}

func runDay19Exec(ctx context.Context, prog day19Program, initialReg0 int, optimize bool) (day19Regs, error) {
	if err := ctx.Err(); err != nil {
		return day19Regs{}, err
	}

	var regs day19Regs
	regs[0] = initialReg0

	ip := 0
	ipReg := prog.ipReg
	insts := prog.instructions
	n := len(insts)

	var outerLoops []*day19OuterLoop
	var innerLoops []*day19InnerLoop
	if optimize {
		outerLoops = make([]*day19OuterLoop, n)
		innerLoops = make([]*day19InnerLoop, n)
		for i := 0; i < n; i++ {
			if m, ok := matchDay19OuterLoop(prog, i); ok {
				outerLoops[i] = &m
			}
			if m, ok := matchDay19InnerLoop(prog, i); ok {
				innerLoops[i] = &m
			}
		}
	}

	for steps := 0; ip >= 0 && ip < n; steps++ {
		if steps&0xffff == 0 {
			if err := ctx.Err(); err != nil {
				return day19Regs{}, err
			}
		}

		if optimize {
			if opt := outerLoops[ip]; opt != nil && regs[opt.targetReg] >= 1 {
				sum, err := day19SumDivisors(ctx, regs[opt.targetReg])
				if err != nil {
					return day19Regs{}, err
				}
				regs[opt.accReg] += sum
				regs[opt.outerReg] = regs[opt.targetReg] + 1
				regs[opt.innerReg] = regs[opt.targetReg] + 1
				regs[opt.tmpReg] = 1
				regs[ipReg] = ip + 14
				ip += 15
				continue
			}
			if opt := innerLoops[ip]; opt != nil && regs[opt.outerReg] > 0 && regs[opt.innerReg] >= 1 && regs[opt.innerReg] <= regs[opt.targetReg] {
				target := regs[opt.targetReg]
				outer := regs[opt.outerReg]
				if target%outer == 0 {
					q := target / outer
					if q >= regs[opt.innerReg] && q <= target {
						if opt.addInner {
							regs[opt.accReg] += q
						} else {
							regs[opt.accReg] += outer
						}
					}
				}
				regs[opt.innerReg] = target + 1
				regs[opt.tmpReg] = 1
				regs[ipReg] = ip + 8
				ip += 9
				continue
			}
		}

		regs[ipReg] = ip
		inst := insts[ip]
		switch inst.op {
		case day19Addr:
			regs[inst.c] = regs[inst.a] + regs[inst.b]
		case day19Addi:
			regs[inst.c] = regs[inst.a] + inst.b
		case day19Mulr:
			regs[inst.c] = regs[inst.a] * regs[inst.b]
		case day19Muli:
			regs[inst.c] = regs[inst.a] * inst.b
		case day19Banr:
			regs[inst.c] = regs[inst.a] & regs[inst.b]
		case day19Bani:
			regs[inst.c] = regs[inst.a] & inst.b
		case day19Borr:
			regs[inst.c] = regs[inst.a] | regs[inst.b]
		case day19Bori:
			regs[inst.c] = regs[inst.a] | inst.b
		case day19Setr:
			regs[inst.c] = regs[inst.a]
		case day19Seti:
			regs[inst.c] = inst.a
		case day19Gtir:
			regs[inst.c] = day19BoolToInt(inst.a > regs[inst.b])
		case day19Gtri:
			regs[inst.c] = day19BoolToInt(regs[inst.a] > inst.b)
		case day19Gtrr:
			regs[inst.c] = day19BoolToInt(regs[inst.a] > regs[inst.b])
		case day19Eqir:
			regs[inst.c] = day19BoolToInt(inst.a == regs[inst.b])
		case day19Eqri:
			regs[inst.c] = day19BoolToInt(regs[inst.a] == inst.b)
		case day19Eqrr:
			regs[inst.c] = day19BoolToInt(regs[inst.a] == regs[inst.b])
		}
		ip = regs[ipReg] + 1
	}

	return regs, nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	return solveDay19WithInitialReg0(ctx, input, 0)
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	return solveDay19WithInitialReg0(ctx, input, 1)
}

func solveDay19WithInitialReg0(ctx context.Context, input string, initialReg0 int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	prog, err := parseDay19Input(input)
	if err != nil {
		return "", err
	}

	regs, err := runDay19(ctx, prog, initialReg0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(regs[0]), nil
}

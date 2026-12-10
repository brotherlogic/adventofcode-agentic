package y2018

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 21, 1, solveDay21Part1)
	registry.Register(2018, 21, 2, solveDay21Part2)
}

func parseDay21Input(input string) (day19Program, error) {
	prog, err := parseDay19Input(input)
	if err != nil {
		return day19Program{}, fmt.Errorf("y2018 day21: %w", err)
	}
	return prog, nil
}

type day21ValKind uint8

const (
	day21Concrete day21ValKind = iota
	day21R0
)

type day21Reg struct {
	kind day21ValKind
	val  int
}

type day21SymState struct {
	ip   int
	regs [6]day21Reg
}

type day21ConcreteState struct {
	ip   int
	regs day19Regs
}

type day21ConcreteBranch struct {
	r0      int
	ip      int
	regs    day19Regs
	visited map[day21ConcreteState]struct{}
}

func execDay21ConcreteInst(regs *day19Regs, inst day19Inst) {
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
}

func day21ReadsConcrete(regs [6]day21Reg, inst day19Inst) bool {
	switch inst.op {
	case day19Seti:
		return true
	case day19Setr, day19Addi, day19Muli, day19Bani, day19Bori, day19Gtri, day19Eqri:
		return regs[inst.a].kind == day21Concrete
	case day19Gtir, day19Eqir:
		return regs[inst.b].kind == day21Concrete
	default:
		return regs[inst.a].kind == day21Concrete && regs[inst.b].kind == day21Concrete
	}
}

func day21MaterializeRegs(symRegs [6]day21Reg, r0 int) day19Regs {
	var regs day19Regs
	for i, sr := range symRegs {
		if sr.kind == day21R0 {
			regs[i] = r0
		} else {
			regs[i] = sr.val
		}
	}
	return regs
}

func day21LowestAllowed(minVal int, excluded map[int]struct{}) int {
	v := max(minVal, 0)
	for {
		if _, blocked := excluded[v]; !blocked {
			return v
		}
		v++
	}
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	prog, err := parseDay21Input(input)
	if err != nil {
		return "", err
	}

	ipReg := prog.ipReg
	insts := prog.instructions
	n := len(insts)

	symAlive := true
	symIP := 0
	var symRegs [6]day21Reg
	symRegs[0] = day21Reg{kind: day21R0}
	excluded := make(map[int]struct{})
	symVisited := make(map[day21SymState]struct{})

	var concreteBranches []*day21ConcreteBranch

	for steps := 0; symAlive || len(concreteBranches) > 0; steps++ {
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		foundHalt := false
		bestR0 := 0
		recordHalt := func(r0 int) {
			if !foundHalt || r0 < bestR0 {
				bestR0 = r0
				foundHalt = true
			}
		}

		nextConcrete := make([]*day21ConcreteBranch, 0, len(concreteBranches))
		for _, b := range concreteBranches {
			state := day21ConcreteState{ip: b.ip, regs: b.regs}
			if b.visited == nil {
				b.visited = make(map[day21ConcreteState]struct{})
			}
			if _, seen := b.visited[state]; seen {
				continue
			}
			b.visited[state] = struct{}{}

			b.regs[ipReg] = b.ip
			execDay21ConcreteInst(&b.regs, insts[b.ip])
			b.ip = b.regs[ipReg] + 1
			if b.ip < 0 || b.ip >= n {
				recordHalt(b.r0)
				continue
			}
			nextConcrete = append(nextConcrete, b)
		}

		if symAlive {
			sState := day21SymState{ip: symIP, regs: symRegs}
			if _, seen := symVisited[sState]; seen {
				symAlive = false
			} else {
				symVisited[sState] = struct{}{}
				symRegs[ipReg] = day21Reg{kind: day21Concrete, val: symIP}
				inst := insts[symIP]

				if day21ReadsConcrete(symRegs, inst) {
					tmp := day21MaterializeRegs(symRegs, 0)
					execDay21ConcreteInst(&tmp, inst)
					symRegs[inst.c] = day21Reg{kind: day21Concrete, val: tmp[inst.c]}
				} else {
					res, spawned, err := evalDay21Symbolic(&symRegs, inst, ipReg, excluded)
					if err != nil {
						return "", err
					}
					symRegs[inst.c] = res
					if spawned != nil {
						if spawned.ip < 0 || spawned.ip >= n {
							recordHalt(spawned.r0)
						} else {
							nextConcrete = append(nextConcrete, spawned)
						}
					}
				}

				if symRegs[ipReg].kind == day21Concrete {
					symIP = symRegs[ipReg].val + 1
					if symIP < 0 || symIP >= n {
						recordHalt(day21LowestAllowed(0, excluded))
						symAlive = false
					}
				} else {
					recordHalt(day21LowestAllowed(n-1, excluded))
					symAlive = false
				}
			}
		}

		if foundHalt {
			return strconv.Itoa(bestR0), nil
		}
		concreteBranches = nextConcrete
	}

	return "", fmt.Errorf("y2018 day21: program never halts for any non-negative register 0")
}

func evalDay21Symbolic(
	symRegs *[6]day21Reg,
	inst day19Inst,
	ipReg int,
	excluded map[int]struct{},
) (day21Reg, *day21ConcreteBranch, error) {
	ip := symRegs[ipReg].val

	switch inst.op {
	case day19Eqrr, day19Eqri, day19Eqir:
		var a, b day21Reg
		if inst.op == day19Eqir {
			a = day21Reg{kind: day21Concrete, val: inst.a}
		} else {
			a = symRegs[inst.a]
		}
		if inst.op == day19Eqri {
			b = day21Reg{kind: day21Concrete, val: inst.b}
		} else {
			b = symRegs[inst.b]
		}

		if a.kind == day21R0 && b.kind == day21R0 {
			return day21Reg{kind: day21Concrete, val: 1}, nil, nil
		}

		var target int
		if a.kind == day21R0 {
			target = b.val
		} else {
			target = a.val
		}

		var spawned *day21ConcreteBranch
		if target >= 0 {
			if _, blocked := excluded[target]; !blocked {
				excluded[target] = struct{}{}
				cRegs := day21MaterializeRegs(*symRegs, target)
				cRegs[inst.c] = 1
				cIP := cRegs[ipReg] + 1
				spawned = &day21ConcreteBranch{
					r0:      target,
					ip:      cIP,
					regs:    cRegs,
					visited: nil,
				}
			}
		}
		return day21Reg{kind: day21Concrete, val: 0}, spawned, nil

	case day19Setr:
		return day21Reg{kind: day21R0}, nil, nil

	case day19Addr:
		a, b := symRegs[inst.a], symRegs[inst.b]
		if a.kind == day21R0 && b.kind == day21Concrete && b.val == 0 {
			return day21Reg{kind: day21R0}, nil, nil
		}
		if b.kind == day21R0 && a.kind == day21Concrete && a.val == 0 {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Addi:
		if inst.b == 0 {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Mulr:
		a, b := symRegs[inst.a], symRegs[inst.b]
		if (a.kind == day21Concrete && a.val == 0) || (b.kind == day21Concrete && b.val == 0) {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}
		if (a.kind == day21R0 && b.kind == day21Concrete && b.val == 1) ||
			(b.kind == day21R0 && a.kind == day21Concrete && a.val == 1) {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Muli:
		if inst.b == 0 {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}
		if inst.b == 1 {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Banr:
		a, b := symRegs[inst.a], symRegs[inst.b]
		if a.kind == day21R0 && b.kind == day21R0 {
			return day21Reg{kind: day21R0}, nil, nil
		}
		if (a.kind == day21Concrete && a.val == 0) || (b.kind == day21Concrete && b.val == 0) {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}

	case day19Bani:
		if inst.b == 0 {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}

	case day19Borr:
		a, b := symRegs[inst.a], symRegs[inst.b]
		if a.kind == day21R0 && b.kind == day21R0 {
			return day21Reg{kind: day21R0}, nil, nil
		}
		if (a.kind == day21R0 && b.kind == day21Concrete && b.val == 0) ||
			(b.kind == day21R0 && a.kind == day21Concrete && a.val == 0) {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Bori:
		if inst.b == 0 {
			return day21Reg{kind: day21R0}, nil, nil
		}

	case day19Gtrr:
		if symRegs[inst.a].kind == day21R0 && symRegs[inst.b].kind == day21R0 {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}

	case day19Gtir:
		if inst.a < 0 {
			return day21Reg{kind: day21Concrete, val: 0}, nil, nil
		}

	case day19Gtri:
		if inst.b < 0 {
			return day21Reg{kind: day21Concrete, val: 1}, nil, nil
		}
	}

	return day21Reg{}, nil, fmt.Errorf("y2018 day21: unsupported operation on register 0 at ip %d", ip)
}

type day21DivLoop struct {
	qReg    int
	tmpReg  int
	divReg  int
	divisor int
	exitIP  int
}

func day21ExtractUncondJump(inst day19Inst, ipReg, currentIP int) (int, bool) {
	if inst.c != ipReg {
		return 0, false
	}
	switch inst.op {
	case day19Seti:
		return inst.a + 1, true
	case day19Addi:
		if inst.a == ipReg {
			return currentIP + inst.b + 1, true
		}
	}
	return 0, false
}

// matchDay21DivLoop matches the 8-instruction floor-division loop used in Day 21 programs.
func matchDay21DivLoop(prog day19Program, start int) (day21DivLoop, bool) {
	if start+8 > len(prog.instructions) {
		return day21DivLoop{}, false
	}
	insts := prog.instructions[start : start+8]
	ipReg := prog.ipReg

	if insts[0].op != day19Addi || insts[0].b != 1 {
		return day21DivLoop{}, false
	}
	qReg := insts[0].a
	tmpReg := insts[0].c

	if insts[1].op != day19Muli || insts[1].a != tmpReg || insts[1].c != tmpReg || insts[1].b <= 0 {
		return day21DivLoop{}, false
	}
	divisor := insts[1].b

	if insts[2].op != day19Gtrr || insts[2].a != tmpReg || insts[2].c != tmpReg {
		return day21DivLoop{}, false
	}
	divReg := insts[2].b

	if qReg == tmpReg || qReg == divReg || qReg == ipReg ||
		tmpReg == divReg || tmpReg == ipReg ||
		divReg == ipReg {
		return day21DivLoop{}, false
	}

	if insts[3].op != day19Addr || insts[3].c != ipReg || !day19MatchPair(insts[3], tmpReg, ipReg) {
		return day21DivLoop{}, false
	}
	if !day19MatchJump(insts[4], ipReg, start+6, start+4) {
		return day21DivLoop{}, false
	}
	exitIP, ok := day21ExtractUncondJump(insts[5], ipReg, start+5)
	if !ok {
		return day21DivLoop{}, false
	}
	if insts[6].op != day19Addi || insts[6].a != qReg || insts[6].b != 1 || insts[6].c != qReg {
		return day21DivLoop{}, false
	}
	if !day19MatchJump(insts[7], ipReg, start, start+7) {
		return day21DivLoop{}, false
	}

	return day21DivLoop{
		qReg:    qReg,
		tmpReg:  tmpReg,
		divReg:  divReg,
		divisor: divisor,
		exitIP:  exitIP,
	}, true
}

func buildDay21DivLoops(prog day19Program) []*day21DivLoop {
	loops := make([]*day21DivLoop, len(prog.instructions))
	for i := range prog.instructions {
		if l, ok := matchDay21DivLoop(prog, i); ok {
			loopCopy := l
			loops[i] = &loopCopy
		}
	}
	return loops
}

func applyDay21DivLoop(q, v, d int) (qFinal int, deltaSteps int64, ok bool) {
	if d <= 0 || q < 0 || v < 0 || q > (math.MaxInt/d)-2 {
		return 0, 0, false
	}
	prod := (q + 1) * d
	if prod > v {
		return q, 5, true
	}
	k := (v-prod)/d + 1
	return q + k, int64(k)*7 + 5, true
}

type day21SymKey struct {
	ip     int
	regs   [6]int
	r0Mask uint8
}

func makeDay21SymKey(ip int, regs [6]day21Reg) day21SymKey {
	key := day21SymKey{ip: ip}
	for i, r := range regs {
		if r.kind == day21R0 {
			key.r0Mask |= 1 << i
		} else {
			key.regs[i] = r.val
		}
	}
	return key
}

func runDay21ConcreteBranch(
	ctx context.Context,
	prog day19Program,
	divLoops []*day21DivLoop,
	startIP int,
	startRegs day19Regs,
	startSteps int64,
) (int64, bool, error) {
	ipReg := prog.ipReg
	insts := prog.instructions
	n := len(insts)

	ip := startIP
	regs := startRegs
	steps := startSteps
	var visited map[day21ConcreteState]struct{}

	for iter := 0; ip >= 0 && ip < n; iter++ {
		if iter&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}

		prevIP := ip
		if loop := divLoops[ip]; loop != nil {
			if qFinal, deltaSteps, ok := applyDay21DivLoop(regs[loop.qReg], regs[loop.divReg], loop.divisor); ok {
				regs[loop.qReg] = qFinal
				regs[loop.tmpReg] = 1
				regs[ipReg] = loop.exitIP - 1
				steps += deltaSteps
				ip = loop.exitIP
				if ip >= 0 && ip < n && ip <= prevIP {
					if visited == nil {
						visited = make(map[day21ConcreteState]struct{})
					}
					st := day21ConcreteState{ip: ip, regs: regs}
					if _, seen := visited[st]; seen {
						return 0, false, nil
					}
					visited[st] = struct{}{}
				}
				continue
			}
		}

		regs[ipReg] = ip
		execDay21ConcreteInst(&regs, insts[ip])
		steps++
		ip = regs[ipReg] + 1
		if ip >= 0 && ip < n && ip <= prevIP {
			if visited == nil {
				visited = make(map[day21ConcreteState]struct{})
			}
			st := day21ConcreteState{ip: ip, regs: regs}
			if _, seen := visited[st]; seen {
				return 0, false, nil
			}
			visited[st] = struct{}{}
		}
	}

	return steps, true, nil
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	prog, err := parseDay21Input(input)
	if err != nil {
		return "", err
	}

	ipReg := prog.ipReg
	insts := prog.instructions
	n := len(insts)
	divLoops := buildDay21DivLoops(prog)

	bestFound := false
	var bestSteps int64
	bestR0 := 0
	recordHalt := func(r0 int, totalSteps int64) {
		if !bestFound || totalSteps > bestSteps || (totalSteps == bestSteps && r0 < bestR0) {
			bestFound = true
			bestSteps = totalSteps
			bestR0 = r0
		}
	}

	symAlive := true
	symIP := 0
	var symRegs [6]day21Reg
	symRegs[0] = day21Reg{kind: day21R0}
	var symSteps int64
	excluded := make(map[int]struct{})
	symVisited := make(map[day21SymKey]struct{})

	for iter := 0; symAlive; iter++ {
		if iter&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		prevIP := symIP
		if loop := divLoops[symIP]; loop != nil &&
			symRegs[loop.qReg].kind == day21Concrete &&
			symRegs[loop.divReg].kind == day21Concrete {
			if qFinal, deltaSteps, ok := applyDay21DivLoop(symRegs[loop.qReg].val, symRegs[loop.divReg].val, loop.divisor); ok {
				symRegs[loop.qReg] = day21Reg{kind: day21Concrete, val: qFinal}
				symRegs[loop.tmpReg] = day21Reg{kind: day21Concrete, val: 1}
				symRegs[ipReg] = day21Reg{kind: day21Concrete, val: loop.exitIP - 1}
				symSteps += deltaSteps
				symIP = loop.exitIP
				if symIP < 0 || symIP >= n {
					recordHalt(day21LowestAllowed(0, excluded), symSteps)
					symAlive = false
				} else if symIP <= prevIP {
					key := makeDay21SymKey(symIP, symRegs)
					if _, seen := symVisited[key]; seen {
						symAlive = false
					} else {
						symVisited[key] = struct{}{}
					}
				}
				continue
			}
		}

		symRegs[ipReg] = day21Reg{kind: day21Concrete, val: symIP}
		inst := insts[symIP]
		symSteps++

		if day21ReadsConcrete(symRegs, inst) {
			tmp := day21MaterializeRegs(symRegs, 0)
			execDay21ConcreteInst(&tmp, inst)
			symRegs[inst.c] = day21Reg{kind: day21Concrete, val: tmp[inst.c]}
		} else {
			res, spawned, err := evalDay21Symbolic(&symRegs, inst, ipReg, excluded)
			if err != nil {
				return "", err
			}
			symRegs[inst.c] = res
			if spawned != nil {
				if spawned.ip < 0 || spawned.ip >= n {
					recordHalt(spawned.r0, symSteps)
				} else {
					haltSteps, halts, err := runDay21ConcreteBranch(ctx, prog, divLoops, spawned.ip, spawned.regs, symSteps)
					if err != nil {
						return "", err
					}
					if halts {
						recordHalt(spawned.r0, haltSteps)
					}
				}
			}
		}

		if symRegs[ipReg].kind == day21Concrete {
			symIP = symRegs[ipReg].val + 1
			if symIP < 0 || symIP >= n {
				recordHalt(day21LowestAllowed(0, excluded), symSteps)
				symAlive = false
			} else if symIP <= prevIP {
				key := makeDay21SymKey(symIP, symRegs)
				if _, seen := symVisited[key]; seen {
					symAlive = false
				} else {
					symVisited[key] = struct{}{}
				}
			}
		} else {
			recordHalt(day21LowestAllowed(n-1, excluded), symSteps)
			for cand := 0; cand < n-1; cand++ {
				if _, blocked := excluded[cand]; blocked {
					continue
				}
				excluded[cand] = struct{}{}
				cRegs := day21MaterializeRegs(symRegs, cand)
				haltSteps, halts, err := runDay21ConcreteBranch(ctx, prog, divLoops, cand+1, cRegs, symSteps)
				if err != nil {
					return "", err
				}
				if halts {
					recordHalt(cand, haltSteps)
				}
			}
			symAlive = false
		}
	}

	if !bestFound {
		return "", fmt.Errorf("y2018 day21: program never halts for any non-negative register 0")
	}
	return strconv.Itoa(bestR0), nil
}

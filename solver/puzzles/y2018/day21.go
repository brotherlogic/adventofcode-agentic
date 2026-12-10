package y2018

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 21, 1, solveDay21Part1)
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
					visited: make(map[day21ConcreteState]struct{}),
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

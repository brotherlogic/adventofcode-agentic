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

func runDay19(ctx context.Context, prog day19Program, initialReg0 int) (day19Regs, error) {
	if err := ctx.Err(); err != nil {
		return day19Regs{}, err
	}

	var regs day19Regs
	regs[0] = initialReg0

	ip := 0
	ipReg := prog.ipReg
	insts := prog.instructions
	n := len(insts)

	for steps := 0; ip >= 0 && ip < n; steps++ {
		if steps&0xffff == 0 {
			if err := ctx.Err(); err != nil {
				return day19Regs{}, err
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
	if err := ctx.Err(); err != nil {
		return "", err
	}

	prog, err := parseDay19Input(input)
	if err != nil {
		return "", err
	}

	regs, err := runDay19(ctx, prog, 0)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(regs[0]), nil
}

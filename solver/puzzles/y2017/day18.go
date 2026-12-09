package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 18, 1, solveDay18Part1)
	registry.Register(2017, 18, 2, solveDay18Part2)
}

type day18Op uint8

const (
	day18OpSnd day18Op = iota
	day18OpSet
	day18OpAdd
	day18OpMul
	day18OpMod
	day18OpRcv
	day18OpJgz
)

type day18Operand struct {
	isReg bool
	reg   byte
	val   int64
}

func (o day18Operand) eval(regs *[128]int64) int64 {
	if o.isReg {
		return regs[o.reg]
	}
	return o.val
}

type day18Instruction struct {
	op day18Op
	x  day18Operand
	y  day18Operand
}

func parseDay18Register(tok string) (byte, error) {
	if len(tok) == 1 && (('a' <= tok[0] && tok[0] <= 'z') || ('A' <= tok[0] && tok[0] <= 'Z')) {
		return tok[0], nil
	}
	return 0, fmt.Errorf("y2017 day18: invalid register %q", tok)
}

func parseDay18Operand(tok string) (day18Operand, error) {
	if reg, err := parseDay18Register(tok); err == nil {
		return day18Operand{isReg: true, reg: reg}, nil
	}
	val, err := strconv.ParseInt(tok, 10, 64)
	if err != nil {
		return day18Operand{}, fmt.Errorf("y2017 day18: invalid operand %q: %w", tok, err)
	}
	return day18Operand{val: val}, nil
}

func parseDay18Program(ctx context.Context, input string) ([]day18Instruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	prog := make([]day18Instruction, 0, len(lines))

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
		var inst day18Instruction

		switch fields[0] {
		case "snd", "rcv":
			if len(fields) != 2 {
				return nil, fmt.Errorf("y2017 day18: line %d: %s expected 1 operand, got %d", i+1, fields[0], len(fields)-1)
			}
			x, err := parseDay18Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2017 day18: line %d: %w", i+1, err)
			}
			if fields[0] == "snd" {
				inst.op = day18OpSnd
			} else {
				inst.op = day18OpRcv
			}
			inst.x = x

		case "set", "add", "mul", "mod":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2017 day18: line %d: %s expected 2 operands, got %d", i+1, fields[0], len(fields)-1)
			}
			reg, err := parseDay18Register(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2017 day18: line %d: %w", i+1, err)
			}
			y, err := parseDay18Operand(fields[2])
			if err != nil {
				return nil, fmt.Errorf("y2017 day18: line %d: %w", i+1, err)
			}
			switch fields[0] {
			case "set":
				inst.op = day18OpSet
			case "add":
				inst.op = day18OpAdd
			case "mul":
				inst.op = day18OpMul
			case "mod":
				inst.op = day18OpMod
			}
			inst.x = day18Operand{isReg: true, reg: reg}
			inst.y = y

		case "jgz":
			if len(fields) != 3 {
				return nil, fmt.Errorf("y2017 day18: line %d: jgz expected 2 operands, got %d", i+1, len(fields)-1)
			}
			x, err := parseDay18Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2017 day18: line %d: %w", i+1, err)
			}
			y, err := parseDay18Operand(fields[2])
			if err != nil {
				return nil, fmt.Errorf("y2017 day18: line %d: %w", i+1, err)
			}
			inst.op = day18OpJgz
			inst.x = x
			inst.y = y

		default:
			return nil, fmt.Errorf("y2017 day18: line %d: unknown instruction %q", i+1, fields[0])
		}

		prog = append(prog, inst)
	}

	if len(prog) == 0 {
		return nil, fmt.Errorf("y2017 day18: empty input")
	}

	return prog, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	prog, err := parseDay18Program(ctx, input)
	if err != nil {
		return "", err
	}

	var regs [128]int64
	var lastSound int64
	hasSound := false
	var pc int64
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
		case day18OpSnd:
			lastSound = inst.x.eval(&regs)
			hasSound = true
			pc++
		case day18OpSet:
			regs[inst.x.reg] = inst.y.eval(&regs)
			pc++
		case day18OpAdd:
			regs[inst.x.reg] += inst.y.eval(&regs)
			pc++
		case day18OpMul:
			regs[inst.x.reg] *= inst.y.eval(&regs)
			pc++
		case day18OpMod:
			divisor := inst.y.eval(&regs)
			if divisor == 0 {
				return "", fmt.Errorf("y2017 day18: modulo by zero at pc %d", pc)
			}
			regs[inst.x.reg] %= divisor
			pc++
		case day18OpRcv:
			if inst.x.eval(&regs) != 0 {
				if !hasSound {
					return "", fmt.Errorf("y2017 day18: rcv executed before any sound was played at pc %d", pc)
				}
				return strconv.FormatInt(lastSound, 10), nil
			}
			pc++
		case day18OpJgz:
			if inst.x.eval(&regs) > 0 {
				offset := inst.y.eval(&regs)
				if offset == 0 {
					return "", fmt.Errorf("y2017 day18: infinite self-jump at pc %d", pc)
				}
				pc += offset
			} else {
				pc++
			}
		}
	}

	return "", fmt.Errorf("y2017 day18: program terminated without recovering a frequency")
}

type day18Queue struct {
	buf  []int64
	head int
}

func (q *day18Queue) push(v int64) {
	q.buf = append(q.buf, v)
}

func (q *day18Queue) pop() (int64, bool) {
	if q.head >= len(q.buf) {
		return 0, false
	}
	v := q.buf[q.head]
	q.head++
	if q.head == len(q.buf) {
		q.buf = q.buf[:0]
		q.head = 0
	} else if q.head >= 1024 && q.head*2 >= len(q.buf) {
		n := copy(q.buf, q.buf[q.head:])
		q.buf = q.buf[:n]
		q.head = 0
	}
	return v, true
}

type day18Program struct {
	regs  [128]int64
	pc    int64
	inbox day18Queue
	sends int64
}

// stepSlice advances the program by up to maxSteps instructions, returning
// true if at least one instruction executed before terminating or blocking on rcv.
func (p *day18Program) stepSlice(ctx context.Context, prog []day18Instruction, peer *day18Program, maxSteps int) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	progressed := false
	for steps := 0; steps < maxSteps && p.pc >= 0 && p.pc < int64(len(prog)); steps++ {
		inst := prog[p.pc]
		switch inst.op {
		case day18OpSnd:
			peer.inbox.push(inst.x.eval(&p.regs))
			p.sends++
			p.pc++
		case day18OpSet:
			p.regs[inst.x.reg] = inst.y.eval(&p.regs)
			p.pc++
		case day18OpAdd:
			p.regs[inst.x.reg] += inst.y.eval(&p.regs)
			p.pc++
		case day18OpMul:
			p.regs[inst.x.reg] *= inst.y.eval(&p.regs)
			p.pc++
		case day18OpMod:
			divisor := inst.y.eval(&p.regs)
			if divisor == 0 {
				return false, fmt.Errorf("y2017 day18: modulo by zero at pc %d", p.pc)
			}
			p.regs[inst.x.reg] %= divisor
			p.pc++
		case day18OpRcv:
			v, ok := p.inbox.pop()
			if !ok {
				return progressed, nil
			}
			p.regs[inst.x.reg] = v
			p.pc++
		case day18OpJgz:
			if inst.x.eval(&p.regs) > 0 {
				offset := inst.y.eval(&p.regs)
				if offset == 0 {
					return false, fmt.Errorf("y2017 day18: infinite self-jump at pc %d", p.pc)
				}
				p.pc += offset
			} else {
				p.pc++
			}
		}
		progressed = true
	}

	return progressed, nil
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	prog, err := parseDay18Program(ctx, input)
	if err != nil {
		return "", err
	}

	for i, inst := range prog {
		if inst.op == day18OpRcv && !inst.x.isReg {
			return "", fmt.Errorf("y2017 day18: line %d: part 2 rcv requires a register operand", i+1)
		}
	}

	var procs [2]day18Program
	procs[0].regs['p'] = 0
	procs[1].regs['p'] = 1

	const sliceSteps = 1024
	for {
		p0, err := procs[0].stepSlice(ctx, prog, &procs[1], sliceSteps)
		if err != nil {
			return "", err
		}
		p1, err := procs[1].stepSlice(ctx, prog, &procs[0], sliceSteps)
		if err != nil {
			return "", err
		}
		if !p0 && !p1 {
			break
		}
	}

	return strconv.FormatInt(procs[1].sends, 10), nil
}

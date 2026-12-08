package y2015

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

type day23Op uint8

const (
	day23OpHlf day23Op = iota
	day23OpTpl
	day23OpInc
	day23OpJmp
	day23OpJie
	day23OpJio
)

type day23Reg uint8

const (
	day23RegA day23Reg = 0
	day23RegB day23Reg = 1
)

type day23Inst struct {
	op     day23Op
	reg    day23Reg
	offset int
}

func init() {
	registry.Register(2015, 23, 1, solveDay23Part1)
	registry.Register(2015, 23, 2, solveDay23Part2)
}

func parseDay23Register(token string) (day23Reg, error) {
	switch token {
	case "a":
		return day23RegA, nil
	case "b":
		return day23RegB, nil
	default:
		return 0, fmt.Errorf("y2015 day23: invalid register %q", token)
	}
}

func parseDay23Offset(token string) (int, error) {
	if token == "" || strings.ContainsAny(token, " \t") {
		return 0, fmt.Errorf("y2015 day23: invalid offset %q", token)
	}
	off, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("y2015 day23: invalid offset %q: %w", token, err)
	}
	return off, nil
}

func parseDay23Line(line string) (day23Inst, error) {
	opStr, rest, hasArgs := strings.Cut(line, " ")
	if !hasArgs {
		// Also support tab separation between opcode and operand if present.
		opStr, rest, hasArgs = strings.Cut(line, "\t")
	}
	if !hasArgs {
		return day23Inst{}, fmt.Errorf("y2015 day23: missing operand in %q", line)
	}
	rest = strings.TrimSpace(rest)

	switch opStr {
	case "hlf", "tpl", "inc":
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return day23Inst{}, fmt.Errorf("y2015 day23: expected 1 operand in %q", line)
		}
		reg, err := parseDay23Register(fields[1])
		if err != nil {
			return day23Inst{}, err
		}
		op := day23OpHlf
		if opStr == "tpl" {
			op = day23OpTpl
		} else if opStr == "inc" {
			op = day23OpInc
		}
		return day23Inst{op: op, reg: reg}, nil

	case "jmp":
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return day23Inst{}, fmt.Errorf("y2015 day23: expected 1 operand in %q", line)
		}
		off, err := parseDay23Offset(fields[1])
		if err != nil {
			return day23Inst{}, err
		}
		return day23Inst{op: day23OpJmp, offset: off}, nil

	case "jie", "jio":
		parts := strings.Split(rest, ",")
		if len(parts) != 2 {
			return day23Inst{}, fmt.Errorf("y2015 day23: expected 2 comma-separated operands in %q", line)
		}
		regToken := strings.TrimSpace(parts[0])
		offToken := strings.TrimSpace(parts[1])
		reg, err := parseDay23Register(regToken)
		if err != nil {
			return day23Inst{}, err
		}
		off, err := parseDay23Offset(offToken)
		if err != nil {
			return day23Inst{}, err
		}
		op := day23OpJie
		if opStr == "jio" {
			op = day23OpJio
		}
		return day23Inst{op: op, reg: reg, offset: off}, nil

	default:
		return day23Inst{}, fmt.Errorf("y2015 day23: unknown instruction %q", opStr)
	}
}

func parseDay23Program(ctx context.Context, input string) ([]day23Inst, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	prog := make([]day23Inst, 0, len(lines))

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		inst, err := parseDay23Line(line)
		if err != nil {
			return nil, err
		}
		prog = append(prog, inst)
	}

	if len(prog) == 0 {
		return nil, fmt.Errorf("y2015 day23: empty program")
	}
	return prog, nil
}

func runDay23Program(ctx context.Context, prog []day23Inst, initA, initB uint64) (uint64, uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	regs := [2]uint64{initA, initB}
	ip := 0
	var steps uint64

	for ip >= 0 && ip < len(prog) {
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}
		steps++

		inst := prog[ip]
		switch inst.op {
		case day23OpHlf:
			regs[inst.reg] /= 2
			ip++
		case day23OpTpl:
			if regs[inst.reg] > math.MaxUint64/3 {
				return 0, 0, fmt.Errorf("y2015 day23: tpl overflow at ip %d", ip)
			}
			regs[inst.reg] *= 3
			ip++
		case day23OpInc:
			if regs[inst.reg] == math.MaxUint64 {
				return 0, 0, fmt.Errorf("y2015 day23: inc overflow at ip %d", ip)
			}
			regs[inst.reg]++
			ip++
		case day23OpJmp:
			ip += inst.offset
		case day23OpJie:
			if regs[inst.reg]%2 == 0 {
				ip += inst.offset
			} else {
				ip++
			}
		case day23OpJio:
			if regs[inst.reg] == 1 {
				ip += inst.offset
			} else {
				ip++
			}
		default:
			return 0, 0, fmt.Errorf("y2015 day23: invalid opcode %d at ip %d", inst.op, ip)
		}
	}

	return regs[day23RegA], regs[day23RegB], nil
}

func solveDay23(ctx context.Context, input string, initA uint64) (string, error) {
	prog, err := parseDay23Program(ctx, input)
	if err != nil {
		return "", err
	}

	_, b, err := runDay23Program(ctx, prog, initA, 0)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(b, 10), nil
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	return solveDay23(ctx, input, 0)
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	return solveDay23(ctx, input, 1)
}

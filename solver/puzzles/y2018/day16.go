package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 16, 1, solveDay16Part1)
}

type day16Regs [4]int

type day16Inst [4]int

type day16Sample struct {
	before day16Regs
	inst   day16Inst
	after  day16Regs
}

type day16Input struct {
	samples []day16Sample
	program []day16Inst
}

type day16OpFunc func(regs day16Regs, a, b, c int) (day16Regs, bool)

type day16Opcode struct {
	name string
	fn   day16OpFunc
}

func day16ValidReg(r int) bool {
	return r >= 0 && r < 4
}

func day16BoolToInt(cond bool) int {
	if cond {
		return 1
	}
	return 0
}

func day16OpRR(op func(a, b int) int) day16OpFunc {
	return func(regs day16Regs, a, b, c int) (day16Regs, bool) {
		if !day16ValidReg(a) || !day16ValidReg(b) || !day16ValidReg(c) {
			return day16Regs{}, false
		}
		regs[c] = op(regs[a], regs[b])
		return regs, true
	}
}

func day16OpRI(op func(a, b int) int) day16OpFunc {
	return func(regs day16Regs, a, b, c int) (day16Regs, bool) {
		if !day16ValidReg(a) || !day16ValidReg(c) {
			return day16Regs{}, false
		}
		regs[c] = op(regs[a], b)
		return regs, true
	}
}

func day16OpIR(op func(a, b int) int) day16OpFunc {
	return func(regs day16Regs, a, b, c int) (day16Regs, bool) {
		if !day16ValidReg(b) || !day16ValidReg(c) {
			return day16Regs{}, false
		}
		regs[c] = op(a, regs[b])
		return regs, true
	}
}

var day16Ops = []day16Opcode{
	{name: "addr", fn: day16OpRR(func(a, b int) int { return a + b })},
	{name: "addi", fn: day16OpRI(func(a, b int) int { return a + b })},
	{name: "mulr", fn: day16OpRR(func(a, b int) int { return a * b })},
	{name: "muli", fn: day16OpRI(func(a, b int) int { return a * b })},
	{name: "banr", fn: day16OpRR(func(a, b int) int { return a & b })},
	{name: "bani", fn: day16OpRI(func(a, b int) int { return a & b })},
	{name: "borr", fn: day16OpRR(func(a, b int) int { return a | b })},
	{name: "bori", fn: day16OpRI(func(a, b int) int { return a | b })},
	{name: "setr", fn: func(regs day16Regs, a, _, c int) (day16Regs, bool) {
		if !day16ValidReg(a) || !day16ValidReg(c) {
			return day16Regs{}, false
		}
		regs[c] = regs[a]
		return regs, true
	}},
	{name: "seti", fn: func(regs day16Regs, a, _, c int) (day16Regs, bool) {
		if !day16ValidReg(c) {
			return day16Regs{}, false
		}
		regs[c] = a
		return regs, true
	}},
	{name: "gtir", fn: day16OpIR(func(a, b int) int { return day16BoolToInt(a > b) })},
	{name: "gtri", fn: day16OpRI(func(a, b int) int { return day16BoolToInt(a > b) })},
	{name: "gtrr", fn: day16OpRR(func(a, b int) int { return day16BoolToInt(a > b) })},
	{name: "eqir", fn: day16OpIR(func(a, b int) int { return day16BoolToInt(a == b) })},
	{name: "eqri", fn: day16OpRI(func(a, b int) int { return day16BoolToInt(a == b) })},
	{name: "eqrr", fn: day16OpRR(func(a, b int) int { return day16BoolToInt(a == b) })},
}

func day16MatchingOpcodeCount(sample day16Sample) int {
	matches := 0
	for _, op := range day16Ops {
		out, ok := op.fn(sample.before, sample.inst[1], sample.inst[2], sample.inst[3])
		if ok && out == sample.after {
			matches++
		}
	}
	return matches
}

func parseDay16RegsLine(line, prefix string) (day16Regs, error) {
	var regs day16Regs
	rest, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return regs, fmt.Errorf("y2018 day16: expected prefix %q in %q", prefix, line)
	}
	rest = strings.TrimSpace(rest)
	if !strings.HasPrefix(rest, "[") || !strings.HasSuffix(rest, "]") {
		return regs, fmt.Errorf("y2018 day16: malformed register brackets in %q", line)
	}
	inner := rest[1 : len(rest)-1]
	parts := strings.Split(inner, ",")
	if len(parts) != 4 {
		return regs, fmt.Errorf("y2018 day16: expected 4 registers in %q", line)
	}
	for i, part := range parts {
		v, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return regs, fmt.Errorf("y2018 day16: invalid register value %q: %w", part, err)
		}
		regs[i] = v
	}
	return regs, nil
}

func parseDay16InstLine(line string) (day16Inst, error) {
	var inst day16Inst
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return inst, fmt.Errorf("y2018 day16: expected 4 instruction fields in %q", line)
	}
	for i, f := range fields {
		v, err := strconv.Atoi(f)
		if err != nil {
			return inst, fmt.Errorf("y2018 day16: invalid instruction value %q: %w", f, err)
		}
		inst[i] = v
	}
	return inst, nil
}

func parseDay16Input(input string) (day16Input, error) {
	var out day16Input
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	inProgram := false
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}

		if !inProgram && strings.HasPrefix(trimmed, "Before:") {
			before, err := parseDay16RegsLine(trimmed, "Before:")
			if err != nil {
				return out, err
			}
			if i+2 >= len(lines) {
				return out, fmt.Errorf("y2018 day16: truncated sample starting at line %d", i+1)
			}
			inst, err := parseDay16InstLine(strings.TrimSpace(lines[i+1]))
			if err != nil {
				return out, err
			}
			after, err := parseDay16RegsLine(strings.TrimSpace(lines[i+2]), "After:")
			if err != nil {
				return out, err
			}
			out.samples = append(out.samples, day16Sample{
				before: before,
				inst:   inst,
				after:  after,
			})
			i += 2
			continue
		}

		inProgram = true
		if strings.HasPrefix(trimmed, "Before:") || strings.HasPrefix(trimmed, "After:") {
			return out, fmt.Errorf("y2018 day16: unexpected sample marker in program section: %q", trimmed)
		}
		inst, err := parseDay16InstLine(trimmed)
		if err != nil {
			return out, err
		}
		out.program = append(out.program, inst)
	}

	if len(out.samples) == 0 {
		return out, fmt.Errorf("y2018 day16: no samples found")
	}

	return out, nil
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	parsed, err := parseDay16Input(input)
	if err != nil {
		return "", err
	}

	count := 0
	for i, sample := range parsed.samples {
		if i&0xff == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if day16MatchingOpcodeCount(sample) >= 3 {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

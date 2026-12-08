package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 8, 1, solveDay08Part1)
	registry.Register(2017, 8, 2, solveDay08Part2)
}

type registerInstruction struct {
	target  string
	delta   int64
	condReg string
	condOp  string
	condVal int64
}

func parseRegisterInstructions(ctx context.Context, input string) ([]registerInstruction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	instructions := make([]registerInstruction, 0, len(lines))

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
		if len(fields) != 7 {
			return nil, fmt.Errorf("y2017 day08: line %d: expected 7 fields, got %d", i+1, len(fields))
		}
		if fields[3] != "if" {
			return nil, fmt.Errorf("y2017 day08: line %d: expected \"if\", got %q", i+1, fields[3])
		}

		amount, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2017 day08: line %d: invalid amount %q: %w", i+1, fields[2], err)
		}

		var delta int64
		switch fields[1] {
		case "inc":
			delta = amount
		case "dec":
			delta = -amount
		default:
			return nil, fmt.Errorf("y2017 day08: line %d: unknown operation %q", i+1, fields[1])
		}

		switch fields[5] {
		case ">", "<", ">=", "<=", "==", "!=":
		default:
			return nil, fmt.Errorf("y2017 day08: line %d: unknown comparator %q", i+1, fields[5])
		}

		condVal, err := strconv.ParseInt(fields[6], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2017 day08: line %d: invalid condition value %q: %w", i+1, fields[6], err)
		}

		instructions = append(instructions, registerInstruction{
			target:  fields[0],
			delta:   delta,
			condReg: fields[4],
			condOp:  fields[5],
			condVal: condVal,
		})
	}

	if len(instructions) == 0 {
		return nil, fmt.Errorf("y2017 day08: empty input")
	}

	return instructions, nil
}

func evalRegisterCondition(lhs int64, op string, rhs int64) (bool, error) {
	switch op {
	case ">":
		return lhs > rhs, nil
	case "<":
		return lhs < rhs, nil
	case ">=":
		return lhs >= rhs, nil
	case "<=":
		return lhs <= rhs, nil
	case "==":
		return lhs == rhs, nil
	case "!=":
		return lhs != rhs, nil
	default:
		return false, fmt.Errorf("y2017 day08: unknown comparator %q", op)
	}
}

func executeRegisterInstructions(ctx context.Context, input string) (finalMax int64, everMax int64, err error) {
	instructions, err := parseRegisterInstructions(ctx, input)
	if err != nil {
		return 0, 0, err
	}

	regs := make(map[string]int64)
	for i, inst := range instructions {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		if _, ok := regs[inst.target]; !ok {
			regs[inst.target] = 0
		}
		if _, ok := regs[inst.condReg]; !ok {
			regs[inst.condReg] = 0
		}

		matched, err := evalRegisterCondition(regs[inst.condReg], inst.condOp, inst.condVal)
		if err != nil {
			return 0, 0, err
		}
		if matched {
			regs[inst.target] += inst.delta
			if regs[inst.target] > everMax {
				everMax = regs[inst.target]
			}
		}
	}

	first := true
	for _, v := range regs {
		if first || v > finalMax {
			finalMax = v
			first = false
		}
	}

	return finalMax, everMax, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	finalMax, _, err := executeRegisterInstructions(ctx, input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(finalMax, 10), nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	_, everMax, err := executeRegisterInstructions(ctx, input)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(everMax, 10), nil
}

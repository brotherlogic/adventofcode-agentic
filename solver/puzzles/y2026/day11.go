package y2026

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 11, 1, solveDay11Part1)
}

type day11Op uint8

const (
	day11OpAdd day11Op = iota
	day11OpSub
)

type day11Cond uint8

const (
	day11CondNone day11Cond = iota
	day11CondLT
	day11CondGT
)

type day11Inst struct {
	op   day11Op
	x    *big.Int
	cond day11Cond
	y    *big.Int
}

func parseDay11Int(s string) (*big.Int, bool) {
	digits := s
	if strings.HasPrefix(digits, "-") {
		digits = digits[1:]
	}
	if len(digits) == 0 {
		return nil, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return nil, false
		}
	}
	val, ok := new(big.Int).SetString(s, 10)
	return val, ok
}

func parseDay11Program(ctx context.Context, input string) ([]day11Inst, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	insts := make([]day11Inst, 0, len(lines))
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) != 5 && len(fields) != 9 {
			return nil, fmt.Errorf("y2026 day11: line %d: invalid instruction %q", i+1, trimmed)
		}
		if fields[0] != "acc" || fields[1] != "=" {
			return nil, fmt.Errorf("y2026 day11: line %d: invalid assignment %q", i+1, trimmed)
		}

		var inst day11Inst
		switch {
		case fields[2] == "acc" && fields[3] == "+":
			x, ok := parseDay11Int(fields[4])
			if !ok {
				return nil, fmt.Errorf("y2026 day11: line %d: invalid operand %q", i+1, fields[4])
			}
			inst.op = day11OpAdd
			inst.x = x
		case fields[3] == "-" && fields[4] == "acc":
			x, ok := parseDay11Int(fields[2])
			if !ok {
				return nil, fmt.Errorf("y2026 day11: line %d: invalid operand %q", i+1, fields[2])
			}
			inst.op = day11OpSub
			inst.x = x
		default:
			return nil, fmt.Errorf("y2026 day11: line %d: unsupported operation %q", i+1, trimmed)
		}

		if len(fields) == 9 {
			if fields[5] != "if" || fields[6] != "acc" {
				return nil, fmt.Errorf("y2026 day11: line %d: invalid condition %q", i+1, trimmed)
			}
			switch fields[7] {
			case "<":
				inst.cond = day11CondLT
			case ">":
				inst.cond = day11CondGT
			default:
				return nil, fmt.Errorf("y2026 day11: line %d: unsupported condition operator %q", i+1, fields[7])
			}
			y, ok := parseDay11Int(fields[8])
			if !ok {
				return nil, fmt.Errorf("y2026 day11: line %d: invalid condition value %q", i+1, fields[8])
			}
			inst.y = y
		}

		insts = append(insts, inst)
	}

	if len(insts) == 0 {
		return nil, fmt.Errorf("y2026 day11: empty input")
	}

	return insts, nil
}

func evalDay11Program(ctx context.Context, insts []day11Inst, initial *big.Int) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	acc := new(big.Int).Set(initial)
	for i, inst := range insts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		switch inst.cond {
		case day11CondLT:
			if acc.Cmp(inst.y) >= 0 {
				continue
			}
		case day11CondGT:
			if acc.Cmp(inst.y) <= 0 {
				continue
			}
		}

		switch inst.op {
		case day11OpAdd:
			acc.Add(acc, inst.x)
		case day11OpSub:
			acc.Sub(inst.x, acc)
		}
	}

	return acc, nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	insts, err := parseDay11Program(ctx, input)
	if err != nil {
		return "", err
	}
	acc, err := evalDay11Program(ctx, insts, big.NewInt(2026))
	if err != nil {
		return "", err
	}
	return acc.String(), nil
}

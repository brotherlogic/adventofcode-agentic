package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

type day07Op uint8

const (
	day07Assign day07Op = iota
	day07Not
	day07And
	day07Or
	day07LShift
	day07RShift
)

type day07Operand struct {
	isLiteral bool
	value     uint16
	wire      string
}

type day07Expr struct {
	op    day07Op
	left  day07Operand
	right day07Operand
}

func init() {
	registry.Register(2015, 7, 1, solveDay07Part1)
	registry.Register(2015, 7, 2, solveDay07Part2)
}

func isValidDay07Wire(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}

func parseDay07Operand(tok string) (day07Operand, error) {
	if isValidDay07Wire(tok) {
		return day07Operand{wire: tok}, nil
	}
	v, err := strconv.ParseUint(tok, 10, 16)
	if err != nil {
		return day07Operand{}, fmt.Errorf("invalid operand %q: %w", tok, err)
	}
	return day07Operand{isLiteral: true, value: uint16(v)}, nil
}

func parseDay07Circuit(ctx context.Context, input string) (map[string]day07Expr, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	circuit := make(map[string]day07Expr)
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, " -> ")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2015 day07: line %d: invalid gate syntax %q", i+1, line)
		}

		lhs := strings.TrimSpace(parts[0])
		dst := strings.TrimSpace(parts[1])
		if !isValidDay07Wire(dst) {
			return nil, fmt.Errorf("y2015 day07: line %d: invalid destination wire %q", i+1, dst)
		}
		if _, exists := circuit[dst]; exists {
			return nil, fmt.Errorf("y2015 day07: line %d: duplicate destination wire %q", i+1, dst)
		}

		fields := strings.Fields(lhs)
		var expr day07Expr
		switch len(fields) {
		case 1:
			left, err := parseDay07Operand(fields[0])
			if err != nil {
				return nil, fmt.Errorf("y2015 day07: line %d: %w", i+1, err)
			}
			expr = day07Expr{op: day07Assign, left: left}
		case 2:
			if fields[0] != "NOT" {
				return nil, fmt.Errorf("y2015 day07: line %d: unknown unary operator %q", i+1, fields[0])
			}
			left, err := parseDay07Operand(fields[1])
			if err != nil {
				return nil, fmt.Errorf("y2015 day07: line %d: %w", i+1, err)
			}
			expr = day07Expr{op: day07Not, left: left}
		case 3:
			var op day07Op
			switch fields[1] {
			case "AND":
				op = day07And
			case "OR":
				op = day07Or
			case "LSHIFT":
				op = day07LShift
			case "RSHIFT":
				op = day07RShift
			default:
				return nil, fmt.Errorf("y2015 day07: line %d: unknown binary operator %q", i+1, fields[1])
			}
			left, err := parseDay07Operand(fields[0])
			if err != nil {
				return nil, fmt.Errorf("y2015 day07: line %d: %w", i+1, err)
			}
			right, err := parseDay07Operand(fields[2])
			if err != nil {
				return nil, fmt.Errorf("y2015 day07: line %d: %w", i+1, err)
			}
			expr = day07Expr{op: op, left: left, right: right}
		default:
			return nil, fmt.Errorf("y2015 day07: line %d: invalid expression %q", i+1, lhs)
		}

		circuit[dst] = expr
	}

	return circuit, nil
}

func evalDay07Wire(ctx context.Context, circuit map[string]day07Expr, target string) (uint16, error) {
	memo := make(map[string]uint16, len(circuit))
	visiting := make(map[string]bool)

	var evalWire func(name string) (uint16, error)
	evalOperand := func(op day07Operand) (uint16, error) {
		if op.isLiteral {
			return op.value, nil
		}
		return evalWire(op.wire)
	}

	evalWire = func(name string) (uint16, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if v, ok := memo[name]; ok {
			return v, nil
		}
		if visiting[name] {
			return 0, fmt.Errorf("y2015 day07: cycle detected at wire %q", name)
		}
		expr, ok := circuit[name]
		if !ok {
			return 0, fmt.Errorf("y2015 day07: undefined wire %q", name)
		}

		visiting[name] = true
		left, err := evalOperand(expr.left)
		if err != nil {
			delete(visiting, name)
			return 0, err
		}

		var res uint16
		switch expr.op {
		case day07Assign:
			res = left
		case day07Not:
			res = ^left
		case day07And, day07Or, day07LShift, day07RShift:
			right, err := evalOperand(expr.right)
			if err != nil {
				delete(visiting, name)
				return 0, err
			}
			switch expr.op {
			case day07And:
				res = left & right
			case day07Or:
				res = left | right
			case day07LShift:
				res = left << right
			case day07RShift:
				res = left >> right
			}
		}

		delete(visiting, name)
		memo[name] = res
		return res, nil
	}

	return evalWire(target)
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	circuit, err := parseDay07Circuit(ctx, input)
	if err != nil {
		return "", err
	}

	val, err := evalDay07Wire(ctx, circuit, "a")
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(uint64(val), 10), nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	circuit, err := parseDay07Circuit(ctx, input)
	if err != nil {
		return "", err
	}

	valA, err := evalDay07Wire(ctx, circuit, "a")
	if err != nil {
		return "", err
	}

	circuit["b"] = day07Expr{
		op: day07Assign,
		left: day07Operand{
			isLiteral: true,
			value:     valA,
		},
	}

	newValA, err := evalDay07Wire(ctx, circuit, "a")
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(uint64(newValA), 10), nil
}

package y2022

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 21, 1, solveDay21Part1)
}

type day21Monkey struct {
	isLiteral bool
	val       *big.Int
	op        byte
	left      string
	right     string
}

func parseDay21Input(ctx context.Context, input string) (map[string]day21Monkey, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	monkeys := make(map[string]day21Monkey, len(lines))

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

		rawName, rawRHS, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("y2022 day21: line %d: missing ':' separator", i+1)
		}

		name := strings.TrimSpace(rawName)
		if name == "" || strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("y2022 day21: line %d: invalid monkey name %q", i+1, rawName)
		}
		if _, exists := monkeys[name]; exists {
			return nil, fmt.Errorf("y2022 day21: line %d: duplicate monkey %q", i+1, name)
		}

		fields := strings.Fields(rawRHS)
		switch len(fields) {
		case 1:
			val, valid := new(big.Int).SetString(fields[0], 10)
			if !valid {
				return nil, fmt.Errorf("y2022 day21: line %d: invalid integer %q", i+1, fields[0])
			}
			monkeys[name] = day21Monkey{
				isLiteral: true,
				val:       val,
			}
		case 3:
			opToken := fields[1]
			if len(opToken) != 1 || !strings.ContainsRune("+-*/", rune(opToken[0])) {
				return nil, fmt.Errorf("y2022 day21: line %d: unsupported operator %q", i+1, opToken)
			}
			monkeys[name] = day21Monkey{
				op:    opToken[0],
				left:  fields[0],
				right: fields[2],
			}
		default:
			return nil, fmt.Errorf("y2022 day21: line %d: expected 1 or 3 job tokens, got %d", i+1, len(fields))
		}
	}

	if len(monkeys) == 0 {
		return nil, fmt.Errorf("y2022 day21: empty input")
	}
	if _, ok := monkeys["root"]; !ok {
		return nil, fmt.Errorf("y2022 day21: missing root monkey")
	}

	return monkeys, nil
}

func evalDay21Monkey(ctx context.Context, monkeys map[string]day21Monkey, target string) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	type frame struct {
		name     string
		expanded bool
	}

	const (
		unvisited uint8 = 0
		visiting  uint8 = 1
		evaluated uint8 = 2
	)

	state := make(map[string]uint8, len(monkeys))
	values := make(map[string]*big.Int, len(monkeys))
	stack := []frame{{name: target, expanded: false}}

	for step := 0; len(stack) > 0; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if !cur.expanded {
			switch state[cur.name] {
			case evaluated:
				continue
			case visiting:
				return nil, fmt.Errorf("y2022 day21: cycle detected involving monkey %q", cur.name)
			case unvisited:
			}

			m, ok := monkeys[cur.name]
			if !ok {
				return nil, fmt.Errorf("y2022 day21: undefined monkey %q", cur.name)
			}

			if m.isLiteral {
				values[cur.name] = new(big.Int).Set(m.val)
				state[cur.name] = evaluated
				continue
			}

			state[cur.name] = visiting
			stack = append(stack,
				frame{name: cur.name, expanded: true},
				frame{name: m.right, expanded: false},
				frame{name: m.left, expanded: false},
			)
			continue
		}

		m := monkeys[cur.name]
		lhs := values[m.left]
		rhs := values[m.right]
		res := new(big.Int)

		switch m.op {
		case '+':
			res.Add(lhs, rhs)
		case '-':
			res.Sub(lhs, rhs)
		case '*':
			res.Mul(lhs, rhs)
		case '/':
			if rhs.Sign() == 0 {
				return nil, fmt.Errorf("y2022 day21: division by zero in monkey %q", cur.name)
			}
			res.Quo(lhs, rhs)
		default:
			return nil, fmt.Errorf("y2022 day21: unsupported operator %q in monkey %q", m.op, cur.name)
		}

		values[cur.name] = res
		state[cur.name] = evaluated
	}

	return values[target], nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	monkeys, err := parseDay21Input(ctx, input)
	if err != nil {
		return "", err
	}

	val, err := evalDay21Monkey(ctx, monkeys, "root")
	if err != nil {
		return "", err
	}

	return val.String(), nil
}

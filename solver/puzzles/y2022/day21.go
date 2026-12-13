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
	registry.Register(2022, 21, 2, solveDay21Part2)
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

// day21Mobius represents the linear-fractional expression (p*x + q) / (r*x + s).
type day21Mobius struct {
	p, q, r, s *big.Int
}

func (m day21Mobius) isConst() bool {
	return m.p.Sign() == 0 && m.r.Sign() == 0
}

func (m day21Mobius) isLinear() bool {
	return m.r.Sign() == 0
}

func bigAddMul(a, b, c, d *big.Int) *big.Int {
	return new(big.Int).Add(new(big.Int).Mul(a, b), new(big.Int).Mul(c, d))
}

func bigSubMul(a, b, c, d *big.Int) *big.Int {
	return new(big.Int).Sub(new(big.Int).Mul(a, b), new(big.Int).Mul(c, d))
}

func newDay21Mobius(p, q, r, s *big.Int) (day21Mobius, error) {
	if r.Sign() == 0 && s.Sign() == 0 {
		return day21Mobius{}, fmt.Errorf("y2022 day21: division by zero")
	}

	np := new(big.Int).Set(p)
	nq := new(big.Int).Set(q)
	nr := new(big.Int).Set(r)
	ns := new(big.Int).Set(s)

	// Collapse constant ratios when (p*x + q) and (r*x + s) are linearly dependent.
	if det := bigSubMul(np, ns, nq, nr); det.Sign() == 0 && nr.Sign() != 0 {
		nq.Set(np)
		ns.Set(nr)
		np.SetInt64(0)
		nr.SetInt64(0)
	}

	if nr.Sign() < 0 || (nr.Sign() == 0 && ns.Sign() < 0) {
		np.Neg(np)
		nq.Neg(nq)
		nr.Neg(nr)
		ns.Neg(ns)
	}

	g := new(big.Int)
	one := big.NewInt(1)
	for _, v := range []*big.Int{np, nq, nr, ns} {
		if v.Sign() == 0 {
			continue
		}
		absV := new(big.Int).Abs(v)
		if g.Sign() == 0 {
			g.Set(absV)
		} else {
			g.GCD(nil, nil, g, absV)
		}
		if g.Cmp(one) == 0 {
			break
		}
	}
	if g.Cmp(one) > 0 {
		np.Quo(np, g)
		nq.Quo(nq, g)
		nr.Quo(nr, g)
		ns.Quo(ns, g)
	}

	return day21Mobius{p: np, q: nq, r: nr, s: ns}, nil
}

func combineDay21Mobius(op byte, lhs, rhs day21Mobius, name string) (day21Mobius, error) {
	var (
		p, q, r, s *big.Int
	)

	switch {
	case rhs.isConst():
		q2, s2 := rhs.q, rhs.s
		switch op {
		case '+':
			p = bigAddMul(lhs.p, s2, q2, lhs.r)
			q = bigAddMul(lhs.q, s2, q2, lhs.s)
			r = new(big.Int).Mul(lhs.r, s2)
			s = new(big.Int).Mul(lhs.s, s2)
		case '-':
			p = bigSubMul(lhs.p, s2, q2, lhs.r)
			q = bigSubMul(lhs.q, s2, q2, lhs.s)
			r = new(big.Int).Mul(lhs.r, s2)
			s = new(big.Int).Mul(lhs.s, s2)
		case '*':
			p = new(big.Int).Mul(lhs.p, q2)
			q = new(big.Int).Mul(lhs.q, q2)
			r = new(big.Int).Mul(lhs.r, s2)
			s = new(big.Int).Mul(lhs.s, s2)
		case '/':
			if q2.Sign() == 0 {
				return day21Mobius{}, fmt.Errorf("y2022 day21: division by zero in monkey %q", name)
			}
			p = new(big.Int).Mul(lhs.p, s2)
			q = new(big.Int).Mul(lhs.q, s2)
			r = new(big.Int).Mul(lhs.r, q2)
			s = new(big.Int).Mul(lhs.s, q2)
		default:
			return day21Mobius{}, fmt.Errorf("y2022 day21: unsupported operator %q in monkey %q", op, name)
		}

	case lhs.isConst():
		q1, s1 := lhs.q, lhs.s
		switch op {
		case '+':
			p = bigAddMul(rhs.p, s1, q1, rhs.r)
			q = bigAddMul(rhs.q, s1, q1, rhs.s)
			r = new(big.Int).Mul(rhs.r, s1)
			s = new(big.Int).Mul(rhs.s, s1)
		case '-':
			p = bigSubMul(q1, rhs.r, rhs.p, s1)
			q = bigSubMul(q1, rhs.s, rhs.q, s1)
			r = new(big.Int).Mul(s1, rhs.r)
			s = new(big.Int).Mul(s1, rhs.s)
		case '*':
			p = new(big.Int).Mul(rhs.p, q1)
			q = new(big.Int).Mul(rhs.q, q1)
			r = new(big.Int).Mul(rhs.r, s1)
			s = new(big.Int).Mul(rhs.s, s1)
		case '/':
			p = new(big.Int).Mul(q1, rhs.r)
			q = new(big.Int).Mul(q1, rhs.s)
			r = new(big.Int).Mul(s1, rhs.p)
			s = new(big.Int).Mul(s1, rhs.q)
		default:
			return day21Mobius{}, fmt.Errorf("y2022 day21: unsupported operator %q in monkey %q", op, name)
		}

	case lhs.isLinear() && rhs.isLinear():
		switch op {
		case '+':
			p = bigAddMul(lhs.p, rhs.s, rhs.p, lhs.s)
			q = bigAddMul(lhs.q, rhs.s, rhs.q, lhs.s)
			r = big.NewInt(0)
			s = new(big.Int).Mul(lhs.s, rhs.s)
		case '-':
			p = bigSubMul(lhs.p, rhs.s, rhs.p, lhs.s)
			q = bigSubMul(lhs.q, rhs.s, rhs.q, lhs.s)
			r = big.NewInt(0)
			s = new(big.Int).Mul(lhs.s, rhs.s)
		case '/':
			p = new(big.Int).Mul(lhs.p, rhs.s)
			q = new(big.Int).Mul(lhs.q, rhs.s)
			r = new(big.Int).Mul(rhs.p, lhs.s)
			s = new(big.Int).Mul(rhs.q, lhs.s)
		case '*':
			return day21Mobius{}, fmt.Errorf("y2022 day21: nonlinear dependency on humn in monkey %q", name)
		default:
			return day21Mobius{}, fmt.Errorf("y2022 day21: unsupported operator %q in monkey %q", op, name)
		}

	default:
		return day21Mobius{}, fmt.Errorf("y2022 day21: nonlinear dependency on humn in monkey %q", name)
	}

	res, err := newDay21Mobius(p, q, r, s)
	if err != nil {
		return day21Mobius{}, fmt.Errorf("y2022 day21: in monkey %q: %w", name, err)
	}
	return res, nil
}

func evalDay21RootSides[T any](
	ctx context.Context,
	monkeys map[string]day21Monkey,
	humnVal T,
	literalFn func(*big.Int) T,
	combineFn func(byte, T, T, string) (T, error),
) (T, T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, zero, err
	}

	root := monkeys["root"]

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
	values := make(map[string]T, len(monkeys))
	state["root"] = visiting
	values["humn"] = humnVal
	state["humn"] = evaluated

	stack := []frame{
		{name: root.right, expanded: false},
		{name: root.left, expanded: false},
	}

	for step := 0; len(stack) > 0; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return zero, zero, err
			}
		}

		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if !cur.expanded {
			switch state[cur.name] {
			case evaluated:
				continue
			case visiting:
				return zero, zero, fmt.Errorf("y2022 day21: cycle detected involving monkey %q", cur.name)
			case unvisited:
			}

			m, ok := monkeys[cur.name]
			if !ok {
				return zero, zero, fmt.Errorf("y2022 day21: undefined monkey %q", cur.name)
			}

			if m.isLiteral {
				values[cur.name] = literalFn(m.val)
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
		res, err := combineFn(m.op, values[m.left], values[m.right], cur.name)
		if err != nil {
			return zero, zero, err
		}

		values[cur.name] = res
		state[cur.name] = evaluated
	}

	return values[root.left], values[root.right], nil
}

func evalDay21RootSidesMobius(ctx context.Context, monkeys map[string]day21Monkey) (day21Mobius, day21Mobius, error) {
	humnMobius := day21Mobius{
		p: big.NewInt(1),
		q: big.NewInt(0),
		r: big.NewInt(0),
		s: big.NewInt(1),
	}
	return evalDay21RootSides(
		ctx,
		monkeys,
		humnMobius,
		func(val *big.Int) day21Mobius {
			return day21Mobius{
				p: big.NewInt(0),
				q: new(big.Int).Set(val),
				r: big.NewInt(0),
				s: big.NewInt(1),
			}
		},
		combineDay21Mobius,
	)
}

func evalDay21RootSidesRat(ctx context.Context, monkeys map[string]day21Monkey, humnVal *big.Int) (*big.Rat, *big.Rat, error) {
	return evalDay21RootSides(
		ctx,
		monkeys,
		new(big.Rat).SetInt(humnVal),
		func(val *big.Int) *big.Rat {
			return new(big.Rat).SetInt(val)
		},
		func(op byte, lhs, rhs *big.Rat, name string) (*big.Rat, error) {
			res := new(big.Rat)
			switch op {
			case '+':
				res.Add(lhs, rhs)
			case '-':
				res.Sub(lhs, rhs)
			case '*':
				res.Mul(lhs, rhs)
			case '/':
				if rhs.Sign() == 0 {
					return nil, fmt.Errorf("y2022 day21: division by zero in monkey %q", name)
				}
				res.Quo(lhs, rhs)
			default:
				return nil, fmt.Errorf("y2022 day21: unsupported operator %q in monkey %q", op, name)
			}
			return res, nil
		},
	)
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	monkeys, err := parseDay21Input(ctx, input)
	if err != nil {
		return "", err
	}

	if monkeys["root"].isLiteral {
		return "", fmt.Errorf("y2022 day21: root monkey must reference two operands")
	}
	if _, ok := monkeys["humn"]; !ok {
		return "", fmt.Errorf("y2022 day21: missing humn monkey")
	}

	lhs, rhs, err := evalDay21RootSidesMobius(ctx, monkeys)
	if err != nil {
		return "", err
	}

	// Solve (p1*x + q1)/(r1*x + s1) = (p2*x + q2)/(r2*x + s2) -> A*x^2 + B*x + C = 0.
	a := bigSubMul(lhs.p, rhs.r, rhs.p, lhs.r)
	if a.Sign() != 0 {
		return "", fmt.Errorf("y2022 day21: nonlinear equation for humn")
	}

	b := new(big.Int).Add(
		bigSubMul(lhs.p, rhs.s, rhs.p, lhs.s),
		bigSubMul(lhs.q, rhs.r, rhs.q, lhs.r),
	)
	c := bigSubMul(lhs.q, rhs.s, rhs.q, lhs.s)

	if b.Sign() == 0 {
		if c.Sign() == 0 {
			return "", fmt.Errorf("y2022 day21: underdetermined equation for humn")
		}
		return "", fmt.Errorf("y2022 day21: no solution for humn")
	}

	x, rem := new(big.Int).QuoRem(new(big.Int).Neg(c), b, new(big.Int))
	if rem.Sign() != 0 {
		return "", fmt.Errorf("y2022 day21: no integer solution for humn")
	}

	lRat, rRat, err := evalDay21RootSidesRat(ctx, monkeys, x)
	if err != nil {
		return "", err
	}
	if lRat.Cmp(rRat) != 0 {
		return "", fmt.Errorf("y2022 day21: candidate %s failed exact equality verification", x.String())
	}

	return x.String(), nil
}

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
	registry.Register(2026, 11, 2, solveDay11Part2)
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

type day11Jump struct {
	pos   *big.Int // strictly increasing; immutable once stored
	delta *big.Int // non-zero; immutable once stored
}

type day11StepFunc struct {
	leftVal *big.Int    // value for all v < jumps[0].pos (or all v if len(jumps)==0); immutable
	jumps   []day11Jump // strictly increasing pos, all delta != 0
}

func evalDay11StepFunc(sf day11StepFunc, target *big.Int) *big.Int {
	val := new(big.Int).Set(sf.leftVal)
	for _, j := range sf.jumps {
		if j.pos.Cmp(target) > 0 {
			break
		}
		val.Add(val, j.delta)
	}
	return val
}

func shiftDay11StepFunc(ctx context.Context, sf day11StepFunc, x *big.Int) (day11StepFunc, error) {
	if x.Sign() == 0 {
		return sf, nil
	}
	jumps := make([]day11Jump, len(sf.jumps))
	for i, j := range sf.jumps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day11StepFunc{}, err
			}
		}
		jumps[i] = day11Jump{
			pos:   new(big.Int).Add(j.pos, x),
			delta: j.delta,
		}
	}
	return day11StepFunc{
		leftVal: sf.leftVal,
		jumps:   jumps,
	}, nil
}

func reflectDay11StepFunc(ctx context.Context, sf day11StepFunc, x *big.Int) (day11StepFunc, error) {
	xPlus1 := new(big.Int).Add(x, big.NewInt(1))
	rightVal := new(big.Int).Set(sf.leftVal)
	n := len(sf.jumps)
	jumps := make([]day11Jump, n)
	for i := 0; i < n; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day11StepFunc{}, err
			}
		}
		src := sf.jumps[n-1-i]
		rightVal.Add(rightVal, src.delta)
		jumps[i] = day11Jump{
			pos:   new(big.Int).Sub(xPlus1, src.pos),
			delta: new(big.Int).Neg(src.delta),
		}
	}
	return day11StepFunc{
		leftVal: rightVal,
		jumps:   jumps,
	}, nil
}

func applyDay11StepOp(ctx context.Context, sf day11StepFunc, op day11Op, x *big.Int) (day11StepFunc, error) {
	switch op {
	case day11OpAdd:
		return shiftDay11StepFunc(ctx, sf, x)
	case day11OpSub:
		return reflectDay11StepFunc(ctx, sf, x)
	default:
		return day11StepFunc{}, fmt.Errorf("y2026 day11: unknown op %d", op)
	}
}

func splitDay11StepFunc(ctx context.Context, sf day11StepFunc, k *big.Int) (lo, hi day11StepFunc, err error) {
	valBeforeK := new(big.Int).Set(sf.leftVal)
	idx := 0
	for idx < len(sf.jumps) && sf.jumps[idx].pos.Cmp(k) < 0 {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day11StepFunc{}, day11StepFunc{}, err
			}
		}
		valBeforeK.Add(valBeforeK, sf.jumps[idx].delta)
		idx++
	}

	valAtK := new(big.Int).Set(valBeforeK)
	hiStart := idx
	if idx < len(sf.jumps) && sf.jumps[idx].pos.Cmp(k) == 0 {
		valAtK.Add(valAtK, sf.jumps[idx].delta)
		hiStart = idx + 1
	}

	loJumps := make([]day11Jump, idx, idx+1)
	copy(loJumps, sf.jumps[:idx])
	if valBeforeK.Sign() != 0 {
		loJumps = append(loJumps, day11Jump{
			pos:   new(big.Int).Set(k),
			delta: new(big.Int).Neg(valBeforeK),
		})
	}
	lo = day11StepFunc{
		leftVal: sf.leftVal,
		jumps:   loJumps,
	}

	hiJumps := make([]day11Jump, 0, len(sf.jumps)-hiStart+1)
	if valAtK.Sign() != 0 {
		hiJumps = append(hiJumps, day11Jump{
			pos:   new(big.Int).Set(k),
			delta: valAtK,
		})
	}
	hiJumps = append(hiJumps, sf.jumps[hiStart:]...)
	hi = day11StepFunc{
		leftVal: big.NewInt(0),
		jumps:   hiJumps,
	}

	return lo, hi, nil
}

func mergeAddDay11StepFunc(ctx context.Context, a, b day11StepFunc) (day11StepFunc, error) {
	leftVal := new(big.Int).Add(a.leftVal, b.leftVal)
	jumps := make([]day11Jump, 0, len(a.jumps)+len(b.jumps))
	i, j, steps := 0, 0, 0
	for i < len(a.jumps) && j < len(b.jumps) {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day11StepFunc{}, err
			}
		}
		steps++

		switch a.jumps[i].pos.Cmp(b.jumps[j].pos) {
		case -1:
			jumps = append(jumps, a.jumps[i])
			i++
		case 1:
			jumps = append(jumps, b.jumps[j])
			j++
		case 0:
			sum := new(big.Int).Add(a.jumps[i].delta, b.jumps[j].delta)
			if sum.Sign() != 0 {
				jumps = append(jumps, day11Jump{
					pos:   a.jumps[i].pos,
					delta: sum,
				})
			}
			i++
			j++
		}
	}
	jumps = append(jumps, a.jumps[i:]...)
	jumps = append(jumps, b.jumps[j:]...)

	return day11StepFunc{
		leftVal: leftVal,
		jumps:   jumps,
	}, nil
}

func countDay11Preimages(ctx context.Context, insts []day11Inst, target *big.Int) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	sf := day11StepFunc{leftVal: big.NewInt(1)}
	one := big.NewInt(1)

	for _, inst := range insts {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		var err error
		switch inst.cond {
		case day11CondNone:
			sf, err = applyDay11StepOp(ctx, sf, inst.op, inst.x)
		case day11CondLT:
			var taken, untaken day11StepFunc
			taken, untaken, err = splitDay11StepFunc(ctx, sf, inst.y)
			if err != nil {
				return nil, err
			}
			taken, err = applyDay11StepOp(ctx, taken, inst.op, inst.x)
			if err != nil {
				return nil, err
			}
			sf, err = mergeAddDay11StepFunc(ctx, taken, untaken)
		case day11CondGT:
			var untaken, taken day11StepFunc
			k := new(big.Int).Add(inst.y, one)
			untaken, taken, err = splitDay11StepFunc(ctx, sf, k)
			if err != nil {
				return nil, err
			}
			taken, err = applyDay11StepOp(ctx, taken, inst.op, inst.x)
			if err != nil {
				return nil, err
			}
			sf, err = mergeAddDay11StepFunc(ctx, untaken, taken)
		default:
			return nil, fmt.Errorf("y2026 day11: unknown condition %d", inst.cond)
		}
		if err != nil {
			return nil, err
		}
	}

	return evalDay11StepFunc(sf, target), nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	insts, err := parseDay11Program(ctx, input)
	if err != nil {
		return "", err
	}
	count, err := countDay11Preimages(ctx, insts, big.NewInt(2026))
	if err != nil {
		return "", err
	}
	return count.String(), nil
}

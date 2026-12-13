package y2022

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 11, 1, solveDay11Part1)
	registry.Register(2022, 11, 2, solveDay11Part2)
}

type day11Operand struct {
	isOld bool
	val   int64
}

func (o day11Operand) value(old int64) int64 {
	if o.isOld {
		return old
	}
	return o.val
}

type day11Op struct {
	lhs day11Operand
	op  byte
	rhs day11Operand
}

func (o day11Op) apply(old int64) int64 {
	l := o.lhs.value(old)
	r := o.rhs.value(old)
	switch o.op {
	case '+':
		return l + r
	case '*':
		return l * r
	default:
		return 0
	}
}

func (o day11Op) applyMod(old, mod int64) int64 {
	if mod <= 0 {
		return o.apply(old)
	}
	lm := ((o.lhs.value(old) % mod) + mod) % mod
	rm := ((o.rhs.value(old) % mod) + mod) % mod
	switch o.op {
	case '+':
		return int64((uint64(lm) + uint64(rm)) % uint64(mod))
	case '*':
		hi, lo := bits.Mul64(uint64(lm), uint64(rm))
		_, rem := bits.Div64(hi, lo, uint64(mod))
		return int64(rem)
	default:
		return 0
	}
}

type day11Monkey struct {
	items       []int64
	op          day11Op
	divisor     int64
	trueTarget  int
	falseTarget int
	inspections int64
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	monkeys, err := parseDay11Monkeys(ctx, input)
	if err != nil {
		return "", err
	}

	result, err := simulateDay11(ctx, monkeys, 20, 3)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(result, 10), nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	monkeys, err := parseDay11Monkeys(ctx, input)
	if err != nil {
		return "", err
	}

	mod, err := day11CommonModulus(monkeys)
	if err != nil {
		return "", err
	}

	result, err := simulateDay11WithMod(ctx, monkeys, 10000, 1, mod)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(result, 10), nil
}

// day11CommonModulus computes the LCM of all monkey test divisors to keep worry levels bounded.
func day11CommonModulus(monkeys []day11Monkey) (int64, error) {
	mod := int64(1)
	for _, m := range monkeys {
		d := m.divisor
		g := gcdInt64(mod, d)
		reduced := mod / g
		if reduced > math.MaxInt64/d {
			return 0, fmt.Errorf("y2022 day11: common modulus overflows int64")
		}
		mod = reduced * d
	}
	return mod, nil
}

func gcdInt64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// parseDay11Monkeys parses monkey specifications from input into sequential monkey entries.
func parseDay11Monkeys(ctx context.Context, input string) ([]day11Monkey, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks [][]string
	var current []string
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			if len(current) > 0 {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		blocks = append(blocks, current)
	}

	if len(blocks) < 2 {
		return nil, fmt.Errorf("y2022 day11: expected at least 2 monkeys, got %d", len(blocks))
	}

	monkeys := make([]day11Monkey, 0, len(blocks))
	for idx, block := range blocks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		m, err := parseDay11MonkeyBlock(idx, block)
		if err != nil {
			return nil, err
		}
		monkeys = append(monkeys, m)
	}

	for idx, m := range monkeys {
		if m.trueTarget < 0 || m.trueTarget >= len(monkeys) {
			return nil, fmt.Errorf("y2022 day11: monkey %d: true target %d out of range [0, %d)", idx, m.trueTarget, len(monkeys))
		}
		if m.falseTarget < 0 || m.falseTarget >= len(monkeys) {
			return nil, fmt.Errorf("y2022 day11: monkey %d: false target %d out of range [0, %d)", idx, m.falseTarget, len(monkeys))
		}
	}

	return monkeys, nil
}

func parseDay11MonkeyBlock(expectedID int, lines []string) (day11Monkey, error) {
	if len(lines) != 6 {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: expected 6 lines, got %d", expectedID, len(lines))
	}

	// Line 0: Monkey <id>:
	if !strings.HasPrefix(lines[0], "Monkey ") || !strings.HasSuffix(lines[0], ":") {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid header %q", expectedID, lines[0])
	}
	idStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(lines[0], "Monkey "), ":"))
	id, err := strconv.Atoi(idStr)
	if err != nil || id != expectedID {
		return day11Monkey{}, fmt.Errorf("y2022 day11: expected monkey ID %d, got %q", expectedID, idStr)
	}

	// Line 1: Starting items: <comma-separated int64>
	const itemsPrefix = "Starting items:"
	if !strings.HasPrefix(lines[1], itemsPrefix) {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid starting items line %q", expectedID, lines[1])
	}
	itemsRest := strings.TrimSpace(strings.TrimPrefix(lines[1], itemsPrefix))
	var items []int64
	if itemsRest != "" {
		parts := strings.Split(itemsRest, ",")
		items = make([]int64, 0, len(parts))
		for _, part := range parts {
			val, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil {
				return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid item %q: %w", expectedID, part, err)
			}
			items = append(items, val)
		}
	}

	// Line 2: Operation: new = <lhs> <op> <rhs>
	const opPrefix = "Operation: new ="
	if !strings.HasPrefix(lines[2], opPrefix) {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid operation line %q", expectedID, lines[2])
	}
	opFields := strings.Fields(strings.TrimPrefix(lines[2], opPrefix))
	if len(opFields) != 3 {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid operation expression %q", expectedID, lines[2])
	}
	lhs, err := parseDay11Operand(opFields[0])
	if err != nil {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: %w", expectedID, err)
	}
	if opFields[1] != "+" && opFields[1] != "*" {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: unsupported operator %q", expectedID, opFields[1])
	}
	rhs, err := parseDay11Operand(opFields[2])
	if err != nil {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: %w", expectedID, err)
	}
	op := day11Op{lhs: lhs, op: opFields[1][0], rhs: rhs}

	// Line 3: Test: divisible by <D>
	const testPrefix = "Test: divisible by "
	if !strings.HasPrefix(lines[3], testPrefix) {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid test line %q", expectedID, lines[3])
	}
	divisor, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(lines[3], testPrefix)), 10, 64)
	if err != nil || divisor <= 0 {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: invalid divisor in %q", expectedID, lines[3])
	}

	// Line 4 & 5: If true / If false throw targets
	trueTarget, err := parseDay11ThrowLine(lines[4], "If true: throw to monkey ")
	if err != nil {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: %w", expectedID, err)
	}
	falseTarget, err := parseDay11ThrowLine(lines[5], "If false: throw to monkey ")
	if err != nil {
		return day11Monkey{}, fmt.Errorf("y2022 day11: monkey %d: %w", expectedID, err)
	}

	return day11Monkey{
		items:       items,
		op:          op,
		divisor:     divisor,
		trueTarget:  trueTarget,
		falseTarget: falseTarget,
	}, nil
}

func parseDay11Operand(token string) (day11Operand, error) {
	if token == "old" {
		return day11Operand{isOld: true}, nil
	}
	val, err := strconv.ParseInt(token, 10, 64)
	if err != nil {
		return day11Operand{}, fmt.Errorf("invalid operand %q: %w", token, err)
	}
	return day11Operand{val: val}, nil
}

func parseDay11ThrowLine(line, prefix string) (int, error) {
	if !strings.HasPrefix(line, prefix) {
		return 0, fmt.Errorf("invalid throw target line %q", line)
	}
	target, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, prefix)))
	if err != nil {
		return 0, fmt.Errorf("invalid throw target in %q: %w", line, err)
	}
	return target, nil
}

// simulateDay11 runs rounds of monkey item inspections and returns the product of the top two inspection counts.
func simulateDay11(ctx context.Context, monkeys []day11Monkey, rounds int, reliefDivisor int64) (int64, error) {
	return simulateDay11WithMod(ctx, monkeys, rounds, reliefDivisor, 0)
}

// simulateDay11WithMod runs rounds of monkey item inspections with optional modular worry reduction.
func simulateDay11WithMod(ctx context.Context, monkeys []day11Monkey, rounds int, reliefDivisor int64, mod int64) (int64, error) {
	for r := 0; r < rounds; r++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		for i := range monkeys {
			items := monkeys[i].items
			monkeys[i].items = nil

			for _, worry := range items {
				monkeys[i].inspections++
				if mod > 0 {
					worry = monkeys[i].op.applyMod(worry, mod)
				} else {
					worry = monkeys[i].op.apply(worry)
					if reliefDivisor > 1 {
						worry /= reliefDivisor
					}
				}

				target := monkeys[i].falseTarget
				if worry%monkeys[i].divisor == 0 {
					target = monkeys[i].trueTarget
				}
				monkeys[target].items = append(monkeys[target].items, worry)
			}
		}
	}

	var top1, top2 int64
	for _, m := range monkeys {
		if m.inspections > top1 {
			top2 = top1
			top1 = m.inspections
		} else if m.inspections > top2 {
			top2 = m.inspections
		}
	}

	return top1 * top2, nil
}

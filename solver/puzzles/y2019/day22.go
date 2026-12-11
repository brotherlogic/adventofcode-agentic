package y2019

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22Part1DeckSize   int64 = 10007
	day22Part1TargetCard int64 = 2019

	day22Part2DeckSize       int64 = 119315717514047
	day22Part2ShuffleCount   int64 = 101741582076661
	day22Part2TargetPosition int64 = 2020
)

func init() {
	registry.Register(2019, 22, 1, solveDay22Part1)
	registry.Register(2019, 22, 2, solveDay22Part2)
}

type day22Op int

const (
	day22OpDealNewStack day22Op = iota
	day22OpCut
	day22OpDealIncrement
)

type day22Step struct {
	op  day22Op
	arg int64
}

func parseDay22Steps(ctx context.Context, input string) ([]day22Step, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	steps := make([]day22Step, 0, len(lines))

	for i, raw := range lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		switch {
		case line == "deal into new stack":
			steps = append(steps, day22Step{op: day22OpDealNewStack})
		case strings.HasPrefix(line, "cut "):
			valStr := strings.TrimSpace(strings.TrimPrefix(line, "cut "))
			val, err := strconv.ParseInt(valStr, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2019 day22: line %d: invalid cut argument %q: %w", i+1, valStr, err)
			}
			steps = append(steps, day22Step{op: day22OpCut, arg: val})
		case strings.HasPrefix(line, "deal with increment "):
			valStr := strings.TrimSpace(strings.TrimPrefix(line, "deal with increment "))
			val, err := strconv.ParseInt(valStr, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2019 day22: line %d: invalid increment %q: %w", i+1, valStr, err)
			}
			if val <= 0 {
				return nil, fmt.Errorf("y2019 day22: line %d: increment must be positive, got %d", i+1, val)
			}
			steps = append(steps, day22Step{op: day22OpDealIncrement, arg: val})
		default:
			return nil, fmt.Errorf("y2019 day22: line %d: unrecognized instruction %q", i+1, line)
		}
	}

	if len(steps) == 0 {
		return nil, fmt.Errorf("y2019 day22: empty shuffle input")
	}

	return steps, nil
}

func day22Mod(x, m int64) int64 {
	r := x % m
	if r < 0 {
		r += m
	}
	return r
}

func day22GCD(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func day22MulMod(a, b, m int64) int64 {
	ua := uint64(day22Mod(a, m))
	ub := uint64(day22Mod(b, m))
	hi, lo := bits.Mul64(ua, ub)
	_, rem := bits.Div64(hi, lo, uint64(m))
	return int64(rem)
}

func composeDay22Shuffle(ctx context.Context, deckSize int64, steps []day22Step) (int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if deckSize <= 0 {
		return 0, 0, fmt.Errorf("y2019 day22: invalid deck size %d", deckSize)
	}

	a := int64(1) % deckSize
	b := int64(0)

	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}
		switch step.op {
		case day22OpDealNewStack:
			a = day22Mod(-a, deckSize)
			b = day22Mod(-b-1, deckSize)
		case day22OpCut:
			b = day22Mod(b-day22Mod(step.arg, deckSize), deckSize)
		case day22OpDealIncrement:
			if step.arg <= 0 || day22GCD(step.arg, deckSize) != 1 {
				return 0, 0, fmt.Errorf("y2019 day22: increment %d is not coprime with deck size %d", step.arg, deckSize)
			}
			n := day22Mod(step.arg, deckSize)
			a = day22MulMod(a, n, deckSize)
			b = day22MulMod(b, n, deckSize)
		default:
			return 0, 0, fmt.Errorf("y2019 day22: unknown operation %d", step.op)
		}
	}

	return a, b, nil
}

func day22CardPosition(ctx context.Context, deckSize, card int64, steps []day22Step) (int64, error) {
	if deckSize <= 0 {
		return 0, fmt.Errorf("y2019 day22: invalid deck size %d", deckSize)
	}
	if card < 0 || card >= deckSize {
		return 0, fmt.Errorf("y2019 day22: card %d out of range [0, %d)", card, deckSize)
	}

	a, b, err := composeDay22Shuffle(ctx, deckSize, steps)
	if err != nil {
		return 0, err
	}

	return day22Mod(day22MulMod(a, card, deckSize)+b, deckSize), nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	steps, err := parseDay22Steps(ctx, input)
	if err != nil {
		return "", err
	}

	pos, err := day22CardPosition(ctx, day22Part1DeckSize, day22Part1TargetCard, steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(pos, 10), nil
}

func day22ModInv(a, m int64) (int64, error) {
	if m <= 0 {
		return 0, fmt.Errorf("y2019 day22: invalid modulus %d", m)
	}
	if m == 1 {
		return 0, nil
	}

	t, newT := int64(0), int64(1)
	r, newR := m, day22Mod(a, m)

	for newR != 0 {
		q := r / newR
		t, newT = newT, t-q*newT
		r, newR = newR, r-q*newR
	}

	if r != 1 {
		return 0, fmt.Errorf("y2019 day22: %d is not invertible modulo %d", a, m)
	}
	if t < 0 {
		t += m
	}
	return t, nil
}

func day22RepeatAffine(ctx context.Context, a, b, deckSize, repeats int64) (int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if deckSize <= 0 {
		return 0, 0, fmt.Errorf("y2019 day22: invalid deck size %d", deckSize)
	}
	if repeats < 0 {
		return 0, 0, fmt.Errorf("y2019 day22: invalid repeat count %d", repeats)
	}

	resA := int64(1) % deckSize
	resB := int64(0)
	curA := day22Mod(a, deckSize)
	curB := day22Mod(b, deckSize)

	for exp := repeats; exp > 0; exp >>= 1 {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}
		if exp&1 == 1 {
			resA = day22MulMod(curA, resA, deckSize)
			resB = day22Mod(day22MulMod(curA, resB, deckSize)+curB, deckSize)
		}
		curB = day22Mod(day22MulMod(curA, curB, deckSize)+curB, deckSize)
		curA = day22MulMod(curA, curA, deckSize)
	}

	return resA, resB, nil
}

func day22CardAtPosition(ctx context.Context, deckSize, repeats, targetPos int64, steps []day22Step) (int64, error) {
	if deckSize <= 0 {
		return 0, fmt.Errorf("y2019 day22: invalid deck size %d", deckSize)
	}
	if repeats < 0 {
		return 0, fmt.Errorf("y2019 day22: invalid repeat count %d", repeats)
	}
	if targetPos < 0 || targetPos >= deckSize {
		return 0, fmt.Errorf("y2019 day22: position %d out of range [0, %d)", targetPos, deckSize)
	}

	a, b, err := composeDay22Shuffle(ctx, deckSize, steps)
	if err != nil {
		return 0, err
	}

	repA, repB, err := day22RepeatAffine(ctx, a, b, deckSize, repeats)
	if err != nil {
		return 0, err
	}

	invA, err := day22ModInv(repA, deckSize)
	if err != nil {
		return 0, err
	}

	return day22MulMod(invA, day22Mod(targetPos-repB, deckSize), deckSize), nil
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	steps, err := parseDay22Steps(ctx, input)
	if err != nil {
		return "", err
	}

	card, err := day22CardAtPosition(ctx, day22Part2DeckSize, day22Part2ShuffleCount, day22Part2TargetPosition, steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(card, 10), nil
}

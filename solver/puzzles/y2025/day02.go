// Package y2025 implements Year 2025 Advent of Code puzzles for the Super Solver.
package y2025

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 2, 1, solveDay02Part1)
	registry.Register(2025, 2, 2, solveDay02Part2)
}

type day02Range struct {
	lo *big.Int
	hi *big.Int
}

func isASCIIUnsignedDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseDay02Ranges(ctx context.Context, input string) ([]day02Range, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	trimmed := strings.TrimSpace(normalized)
	if trimmed == "" {
		return nil, fmt.Errorf("y2025 day02: empty input")
	}

	rawTokens := strings.Split(trimmed, ",")
	ranges := make([]day02Range, 0, len(rawTokens))
	for i, rawTok := range rawTokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		tok := strings.TrimSpace(rawTok)
		if tok == "" {
			return nil, fmt.Errorf("y2025 day02: token %d: empty range", i+1)
		}

		parts := strings.Split(tok, "-")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2025 day02: token %d: invalid range %q", i+1, tok)
		}

		if !isASCIIUnsignedDigits(parts[0]) || !isASCIIUnsignedDigits(parts[1]) {
			return nil, fmt.Errorf("y2025 day02: token %d: invalid range bounds %q", i+1, tok)
		}

		lo, okLo := new(big.Int).SetString(parts[0], 10)
		hi, okHi := new(big.Int).SetString(parts[1], 10)
		if !okLo || !okHi {
			return nil, fmt.Errorf("y2025 day02: token %d: failed parsing range %q", i+1, tok)
		}
		if lo.Cmp(hi) > 0 {
			return nil, fmt.Errorf("y2025 day02: token %d: reversed range %q", i+1, tok)
		}

		ranges = append(ranges, day02Range{lo: lo, hi: hi})
	}

	return ranges, nil
}

func mergeDay02Ranges(ranges []day02Range) []day02Range {
	if len(ranges) == 0 {
		return nil
	}

	sorted := slices.Clone(ranges)
	slices.SortFunc(sorted, func(a, b day02Range) int {
		if cmp := a.lo.Cmp(b.lo); cmp != 0 {
			return cmp
		}
		return a.hi.Cmp(b.hi)
	})

	merged := make([]day02Range, 0, len(sorted))
	cur := day02Range{
		lo: new(big.Int).Set(sorted[0].lo),
		hi: new(big.Int).Set(sorted[0].hi),
	}
	for _, r := range sorted[1:] {
		if r.lo.Cmp(cur.hi) <= 0 {
			if r.hi.Cmp(cur.hi) > 0 {
				cur.hi.Set(r.hi)
			}
			continue
		}
		merged = append(merged, cur)
		cur = day02Range{
			lo: new(big.Int).Set(r.lo),
			hi: new(big.Int).Set(r.hi),
		}
	}
	merged = append(merged, cur)
	return merged
}

// sumInvalidIDsPart1InRange computes the sum of all invalid IDs in [lo, hi].
// An invalid ID of 2k digits (k >= 1) has the form x * (10^k + 1) with 10^(k-1) <= x <= 10^k - 1.
func sumInvalidIDsPart1InRange(ctx context.Context, lo, hi *big.Int) (*big.Int, error) {
	one := big.NewInt(1)
	two := big.NewInt(2)
	ten := big.NewInt(10)

	pow10Km1 := big.NewInt(1)
	pow10K := big.NewInt(10)
	total := new(big.Int)

	mult := new(big.Int)
	minID := new(big.Int)
	xMax := new(big.Int)
	maxID := new(big.Int)
	xLo := new(big.Int)
	xHi := new(big.Int)
	tmp := new(big.Int)
	count := new(big.Int)
	sumEnds := new(big.Int)
	sumX := new(big.Int)
	term := new(big.Int)

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		mult.Add(pow10K, one)
		minID.Mul(pow10Km1, mult)
		if minID.Cmp(hi) > 0 {
			break
		}

		xMax.Sub(pow10K, one)
		maxID.Mul(xMax, mult)
		if maxID.Cmp(lo) >= 0 {
			if lo.Cmp(minID) <= 0 {
				xLo.Set(pow10Km1)
			} else {
				// ceil(lo / mult) = (lo + mult - 1) / mult
				tmp.Add(lo, mult)
				tmp.Sub(tmp, one)
				xLo.Quo(tmp, mult)
			}

			if hi.Cmp(maxID) >= 0 {
				xHi.Set(xMax)
			} else {
				xHi.Quo(hi, mult)
			}

			if xLo.Cmp(xHi) <= 0 {
				count.Sub(xHi, xLo)
				count.Add(count, one)

				sumEnds.Add(xLo, xHi)

				sumX.Mul(count, sumEnds)
				sumX.Quo(sumX, two)

				term.Mul(sumX, mult)
				total.Add(total, term)
			}
		}

		pow10Km1.Set(pow10K)
		pow10K.Mul(pow10K, ten)
	}

	return total, nil
}

func solveDay02With(ctx context.Context, input string, sumRange func(context.Context, *big.Int, *big.Int) (*big.Int, error)) (string, error) {
	ranges, err := parseDay02Ranges(ctx, input)
	if err != nil {
		return "", err
	}

	merged := mergeDay02Ranges(ranges)
	total := new(big.Int)
	for _, r := range merged {
		partSum, err := sumRange(ctx, r.lo, r.hi)
		if err != nil {
			return "", err
		}
		total.Add(total, partSum)
	}

	return total.String(), nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	return solveDay02With(ctx, input, sumInvalidIDsPart1InRange)
}

// sumInvalidIDsPart2InRange computes the sum of all invalid IDs in [lo, hi]
// made of a digit sequence repeated at least twice, using inclusion-exclusion
// over primitive periods per digit length so multi-periodic IDs are counted once.
func sumInvalidIDsPart2InRange(ctx context.Context, lo, hi *big.Int) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	maxLen := len(hi.String())
	if maxLen < 2 {
		return big.NewInt(0), nil
	}
	minLen := len(lo.String())
	if minLen < 2 {
		minLen = 2
	}

	one := big.NewInt(1)
	two := big.NewInt(2)
	ten := big.NewInt(10)

	pow10 := make([]*big.Int, maxLen+1)
	pow10[0] = big.NewInt(1)
	for i := 1; i <= maxLen; i++ {
		pow10[i] = new(big.Int).Mul(pow10[i-1], ten)
	}

	total := new(big.Int)
	for length := minLen; length <= maxLen; length++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		lenMin := pow10[length-1]
		lenMax := new(big.Int).Sub(pow10[length], one)

		a := lo
		if a.Cmp(lenMin) < 0 {
			a = lenMin
		}
		b := hi
		if b.Cmp(lenMax) > 0 {
			b = lenMax
		}
		if a.Cmp(b) > 0 {
			continue
		}

		var divs []int
		for d := 1; d < length; d++ {
			if length%d == 0 {
				divs = append(divs, d)
			}
		}

		primSum := make([]*big.Int, len(divs))
		num := new(big.Int).Sub(pow10[length], one)
		for i, d := range divs {
			den := new(big.Int).Sub(pow10[d], one)
			mult := new(big.Int).Quo(num, den)

			xMin := pow10[d-1]
			xMax := den

			xLo := new(big.Int).Add(a, mult)
			xLo.Sub(xLo, one)
			xLo.Quo(xLo, mult)
			if xLo.Cmp(xMin) < 0 {
				xLo.Set(xMin)
			}

			xHi := new(big.Int).Quo(b, mult)
			if xHi.Cmp(xMax) > 0 {
				xHi.Set(xMax)
			}

			s := new(big.Int)
			if xLo.Cmp(xHi) <= 0 {
				count := new(big.Int).Sub(xHi, xLo)
				count.Add(count, one)

				sumEnds := new(big.Int).Add(xLo, xHi)

				sumX := new(big.Int).Mul(count, sumEnds)
				sumX.Quo(sumX, two)

				s.Mul(sumX, mult)
			}

			for j := 0; j < i; j++ {
				if d%divs[j] == 0 {
					s.Sub(s, primSum[j])
				}
			}

			primSum[i] = s
			total.Add(total, s)
		}
	}

	return total, nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	return solveDay02With(ctx, input, sumInvalidIDsPart2InRange)
}

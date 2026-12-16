package y2026

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 8, 1, solveDay08Part1)
	registry.Register(2026, 8, 2, solveDay08Part2)
}

const day08Part2StartOffset int64 = 100_000_000_000_000

type day08Params struct {
	seed   []rune
	start  *big.Int
	length int
}

func isASCIIDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func parseDay08Input(ctx context.Context, input string) (day08Params, error) {
	if err := ctx.Err(); err != nil {
		return day08Params{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var (
		params    day08Params
		hasSeed   bool
		hasStart  bool
		hasLength bool
	)

	for i, line := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return day08Params{}, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		rawKey, rawVal, ok := strings.Cut(trimmed, ":")
		if !ok {
			return day08Params{}, fmt.Errorf("y2026 day08: line %d: missing ':' separator", i+1)
		}

		key := strings.ToLower(strings.Join(strings.Fields(rawKey), " "))
		val := strings.TrimSpace(rawVal)

		switch key {
		case "seed":
			if hasSeed {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: duplicate seed key", i+1)
			}
			if val == "" {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: empty seed", i+1)
			}
			for _, r := range val {
				if unicode.IsSpace(r) {
					return day08Params{}, fmt.Errorf("y2026 day08: line %d: seed contains whitespace", i+1)
				}
			}
			params.seed = []rune(val)
			hasSeed = true

		case "password start":
			if hasStart {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: duplicate password start key", i+1)
			}
			if !isASCIIDigits(val) {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: invalid password start %q", i+1, val)
			}
			start, ok := new(big.Int).SetString(val, 10)
			if !ok || start.Sign() <= 0 {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: password start must be positive", i+1)
			}
			params.start = start
			hasStart = true

		case "password length":
			if hasLength {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: duplicate password length key", i+1)
			}
			if !isASCIIDigits(val) {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: invalid password length %q", i+1, val)
			}
			length, err := strconv.Atoi(val)
			if err != nil || length <= 0 {
				return day08Params{}, fmt.Errorf("y2026 day08: line %d: invalid password length %q", i+1, val)
			}
			params.length = length
			hasLength = true

		default:
			return day08Params{}, fmt.Errorf("y2026 day08: line %d: unknown key %q", i+1, key)
		}
	}

	if !hasSeed || !hasStart || !hasLength {
		return day08Params{}, fmt.Errorf("y2026 day08: missing required parameters (seed=%t, start=%t, length=%t)", hasSeed, hasStart, hasLength)
	}

	return params, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	return solveDay08(ctx, input, 0)
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	return solveDay08(ctx, input, day08Part2StartOffset)
}

func solveDay08(ctx context.Context, input string, startOffset int64) (string, error) {
	params, err := parseDay08Input(ctx, input)
	if err != nil {
		return "", err
	}

	seedLenBig := big.NewInt(int64(len(params.seed)))
	one := big.NewInt(1)
	seven := big.NewInt(7)
	eight := big.NewInt(8)

	// Reusable scratch big.Ints for exact O(log log p) backward index reduction.
	curPos := new(big.Int).Set(params.start)
	if startOffset != 0 {
		curPos.Add(curPos, big.NewInt(startOffset))
	}
	pos := new(big.Int)
	d := new(big.Int)
	disc := new(big.Int)
	s := new(big.Int)
	n := new(big.Int)
	nMinus1 := new(big.Int)
	prevTri := new(big.Int)
	offset := new(big.Int)
	prevLen := new(big.Int)
	twoN := new(big.Int)
	maxSource := new(big.Int)
	nextPos := new(big.Int)

	out := make([]rune, params.length)
	for i := 0; i < params.length; i++ {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		pos.Set(curPos)
		for stepIter := 0; pos.Cmp(seedLenBig) > 0; stepIter++ {
			if stepIter&63 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			// d = pos - seedLen (> 0)
			d.Sub(pos, seedLenBig)

			// Step N satisfies N*(N-1)/2 < d <= N*(N+1)/2, so N = floor((sqrt(8*d - 7) + 1) / 2).
			disc.Mul(eight, d)
			disc.Sub(disc, seven)
			s.Sqrt(disc)
			n.Add(s, one)
			n.Rsh(n, 1)

			// prevTri = N*(N-1)/2
			nMinus1.Sub(n, one)
			prevTri.Mul(nMinus1, n)
			prevTri.Rsh(prevTri, 1)

			// offset in [1, N] within the N characters appended at step N.
			offset.Sub(d, prevTri)

			// Step N copies 1-indexed [N .. 2N-1] in reverse order.
			prevLen.Add(seedLenBig, prevTri)
			twoN.Lsh(n, 1)
			maxSource.Sub(twoN, one)
			if maxSource.Cmp(prevLen) > 0 {
				return "", fmt.Errorf("y2026 day08: seed length %d too short for step %s", len(params.seed), n.String())
			}

			// Reversed copy maps offset k (1..N) back to source position 2N - k.
			nextPos.Sub(twoN, offset)
			if nextPos.Sign() <= 0 || nextPos.Cmp(pos) >= 0 {
				return "", fmt.Errorf("y2026 day08: internal index reduction error at pos %s", pos.String())
			}
			pos.Set(nextPos)
		}

		out[i] = params.seed[pos.Int64()-1]
		curPos.Add(curPos, one)
	}

	return string(out), nil
}

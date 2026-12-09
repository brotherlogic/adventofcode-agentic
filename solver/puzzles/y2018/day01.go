// Package y2018 implements Year 2018 Advent of Code puzzles for the Super Solver.
package y2018

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 1, 1, solveDay01Part1)
	registry.Register(2018, 1, 2, solveDay01Part2)
}

func parseDay01Changes(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.FieldsFunc(input, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	if len(tokens) == 0 {
		return nil, fmt.Errorf("y2018 day01: empty input")
	}

	changes := make([]int64, 0, len(tokens))
	for i, tok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2018 day01: invalid frequency change %q: %w", tok, err)
		}
		changes = append(changes, v)
	}

	return changes, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	changes, err := parseDay01Changes(ctx, input)
	if err != nil {
		return "", err
	}

	var freq int64
	for i, delta := range changes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		freq += delta
	}

	return strconv.FormatInt(freq, 10), nil
}

type day01FreqPoint struct {
	val int64
	idx int
}

func day01CanonicalRem(v int64, absSum uint64) uint64 {
	if absSum == uint64(1)<<63 {
		return uint64(v) & ((uint64(1) << 63) - 1)
	}
	s := int64(absSum)
	r := v % s
	if r < 0 {
		r += s
	}
	return uint64(r)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	changes, err := parseDay01Changes(ctx, input)
	if err != nil {
		return "", err
	}

	seen := make(map[int64]struct{}, len(changes)+1)
	seen[0] = struct{}{}
	prefixes := make([]int64, len(changes))

	var freq int64
	for i, delta := range changes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		prefixes[i] = freq
		freq += delta
		if _, ok := seen[freq]; ok {
			return strconv.FormatInt(freq, 10), nil
		}
		seen[freq] = struct{}{}
	}

	sum := freq
	var absSum uint64
	if sum > 0 {
		absSum = uint64(sum)
	} else {
		absSum = uint64(^sum) + 1
	}

	buckets := make(map[uint64][]day01FreqPoint, len(prefixes))
	for i, p := range prefixes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		rem := day01CanonicalRem(p, absSum)
		buckets[rem] = append(buckets[rem], day01FreqPoint{val: p, idx: i})
	}

	var (
		found    bool
		bestK    uint64
		bestIdx  int
		bestFreq int64
	)
	for _, pts := range buckets {
		if len(pts) < 2 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}

		slices.SortFunc(pts, func(a, b day01FreqPoint) int {
			if sum > 0 {
				return cmp.Compare(a.val, b.val)
			}
			return cmp.Compare(b.val, a.val)
		})

		for j := 0; j+1 < len(pts); j++ {
			a, b := pts[j], pts[j+1]
			var diff uint64
			if sum > 0 {
				diff = uint64(b.val) - uint64(a.val)
			} else {
				diff = uint64(a.val) - uint64(b.val)
			}
			k := diff / absSum
			if !found || k < bestK || (k == bestK && a.idx < bestIdx) {
				found = true
				bestK = k
				bestIdx = a.idx
				bestFreq = b.val
			}
		}
	}

	if !found {
		return "", fmt.Errorf("y2018 day01: no repeated frequency")
	}

	return strconv.FormatInt(bestFreq, 10), nil
}

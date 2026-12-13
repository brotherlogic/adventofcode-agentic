package y2022

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day20DecryptionKey int64 = 811589153
	day20Part2Rounds         = 10
)

func init() {
	registry.Register(2022, 20, 1, solveDay20Part1)
	registry.Register(2022, 20, 2, solveDay20Part2)
}

func parseDay20Input(ctx context.Context, input string) ([]int64, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, -1, err
	}

	lines := strings.Split(input, "\n")
	vals := make([]int64, 0, len(lines))
	zeroIdx := -1

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, -1, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		v, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, -1, fmt.Errorf("y2022 day20: line %d: invalid integer %q: %w", i+1, line, err)
		}

		if v == 0 && zeroIdx < 0 {
			zeroIdx = len(vals)
		}
		vals = append(vals, v)
	}

	if len(vals) == 0 {
		return nil, -1, fmt.Errorf("y2022 day20: empty input")
	}
	if zeroIdx < 0 {
		return nil, -1, fmt.Errorf("y2022 day20: input contains no 0 value")
	}

	return vals, zeroIdx, nil
}

func day20Mix(ctx context.Context, vals []int64, zeroIdx int, rounds int) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	n := len(vals)
	if n == 1 {
		return []int64{vals[0]}, nil
	}

	prev := make([]int, n)
	next := make([]int, n)
	for i := 0; i < n; i++ {
		prev[i] = (i - 1 + n) % n
		next[i] = (i + 1) % n
	}

	mod := int64(n - 1)
	half := (n - 1) / 2

	for round := 0; round < rounds; round++ {
		for id := 0; id < n; id++ {
			if id&63 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}

			steps := int(vals[id] % mod)
			if steps == 0 {
				continue
			}
			if steps > half {
				steps -= n - 1
			} else if steps < -half {
				steps += n - 1
			}

			p, q := prev[id], next[id]
			next[p] = q
			prev[q] = p

			cur := p
			if steps > 0 {
				for s := 0; s < steps; s++ {
					cur = next[cur]
				}
			} else {
				for s := 0; s < -steps; s++ {
					cur = prev[cur]
				}
			}

			after := next[cur]
			prev[id] = cur
			next[id] = after
			next[cur] = id
			prev[after] = id
		}
	}

	ordered := make([]int64, n)
	cur := zeroIdx
	for i := 0; i < n; i++ {
		ordered[i] = vals[cur]
		cur = next[cur]
	}

	return ordered, nil
}

func day20GroveCoordinates(ordered []int64) string {
	n := len(ordered)
	sum := ordered[1000%n] + ordered[2000%n] + ordered[3000%n]
	return strconv.FormatInt(sum, 10)
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	vals, zeroIdx, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	ordered, err := day20Mix(ctx, vals, zeroIdx, 1)
	if err != nil {
		return "", err
	}

	return day20GroveCoordinates(ordered), nil
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	vals, zeroIdx, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	for i, v := range vals {
		if v > math.MaxInt64/day20DecryptionKey || v < math.MinInt64/day20DecryptionKey {
			return "", fmt.Errorf("y2022 day20 part2: value %d overflows int64 when multiplied by decryption key", v)
		}
		vals[i] = v * day20DecryptionKey
	}

	ordered, err := day20Mix(ctx, vals, zeroIdx, day20Part2Rounds)
	if err != nil {
		return "", err
	}

	return day20GroveCoordinates(ordered), nil
}

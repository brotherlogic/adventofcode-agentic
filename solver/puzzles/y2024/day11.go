package y2024

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 11, 1, solveDay11Part1)
	registry.Register(2024, 11, 2, solveDay11Part2)
}

func parseDay11Stones(ctx context.Context, input string) ([]uint64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, nil
	}

	stones := make([]uint64, 0, len(fields))
	for i, tok := range fields {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		v, err := strconv.ParseUint(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2024 day11: token %d (%q): %w", i+1, tok, err)
		}
		stones = append(stones, v)
	}

	return stones, nil
}

func splitEvenDigits(n uint64) (uint64, uint64, bool) {
	if n == 0 {
		return 0, 0, false
	}

	digits := 0
	for v := n; v > 0; v /= 10 {
		digits++
	}
	if digits%2 != 0 {
		return 0, 0, false
	}

	var div uint64 = 1
	for i := 0; i < digits/2; i++ {
		div *= 10
	}
	return n / div, n % div, true
}

func addStoneCount(m map[uint64]uint64, stone, delta uint64) error {
	cur := m[stone]
	if cur > math.MaxUint64-delta {
		return fmt.Errorf("y2024 day11: stone count overflow for %d", stone)
	}
	m[stone] = cur + delta
	return nil
}

func countDay11Stones(ctx context.Context, stones []uint64, blinks int) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(stones) == 0 {
		return 0, nil
	}

	counts := make(map[uint64]uint64, len(stones))
	for _, s := range stones {
		counts[s]++
	}

	for b := 0; b < blinks; b++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		next := make(map[uint64]uint64, len(counts)*2)
		idx := 0
		for stone, count := range counts {
			if idx&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, err
				}
			}
			idx++

			if stone == 0 {
				if err := addStoneCount(next, 1, count); err != nil {
					return 0, err
				}
				continue
			}

			if left, right, ok := splitEvenDigits(stone); ok {
				if err := addStoneCount(next, left, count); err != nil {
					return 0, err
				}
				if err := addStoneCount(next, right, count); err != nil {
					return 0, err
				}
				continue
			}

			if stone > math.MaxUint64/2024 {
				return 0, fmt.Errorf("y2024 day11: stone value overflow for %d", stone)
			}
			if err := addStoneCount(next, stone*2024, count); err != nil {
				return 0, err
			}
		}
		counts = next
	}

	var total uint64
	for _, count := range counts {
		if total > math.MaxUint64-count {
			return 0, fmt.Errorf("y2024 day11: total stone count overflow")
		}
		total += count
	}
	return total, nil
}

func solveDay11(ctx context.Context, input string, blinks int) (string, error) {
	stones, err := parseDay11Stones(ctx, input)
	if err != nil {
		return "", err
	}

	total, err := countDay11Stones(ctx, stones, blinks)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(total, 10), nil
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	return solveDay11(ctx, input, 25)
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	return solveDay11(ctx, input, 75)
}

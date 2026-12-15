// Package y2026 implements Year 2026 Advent of Code puzzles for the Super Solver.
package y2026

import (
	"context"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 1, 1, solveDay01Part1)
	registry.Register(2026, 1, 2, solveDay01Part2)
}

type day01IDCount struct {
	id    *big.Int
	count int
}

func parseDay01IDs(ctx context.Context, input string) ([]*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	ids := make([]*big.Int, 0, len(lines))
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

		digits := trimmed
		if digits[0] == '-' {
			digits = digits[1:]
		}
		if len(digits) == 0 {
			return nil, fmt.Errorf("y2026 day01: line %d: invalid ID %q", i+1, trimmed)
		}
		for j := 0; j < len(digits); j++ {
			if digits[j] < '0' || digits[j] > '9' {
				return nil, fmt.Errorf("y2026 day01: line %d: invalid ID %q", i+1, trimmed)
			}
		}

		val, ok := new(big.Int).SetString(trimmed, 10)
		if !ok {
			return nil, fmt.Errorf("y2026 day01: line %d: invalid ID %q", i+1, trimmed)
		}
		ids = append(ids, val)
	}

	if len(ids) == 0 {
		return nil, fmt.Errorf("y2026 day01: empty input")
	}

	return ids, nil
}

func solveDay01Part1(ctx context.Context, input string) (string, error) {
	return solveDay01(ctx, input, false)
}

func solveDay01Part2(ctx context.Context, input string) (string, error) {
	return solveDay01(ctx, input, true)
}

func solveDay01(ctx context.Context, input string, leastCommon bool) (string, error) {
	ids, err := parseDay01IDs(ctx, input)
	if err != nil {
		return "", err
	}

	counts := make(map[string]*day01IDCount)
	for i, id := range ids {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		key := id.String()
		if entry, ok := counts[key]; ok {
			entry.count++
		} else {
			counts[key] = &day01IDCount{id: id, count: 1}
		}
	}

	if len(counts) < 3 {
		return "", fmt.Errorf("y2026 day01: need at least 3 distinct IDs, got %d", len(counts))
	}

	entries := make([]*day01IDCount, 0, len(counts))
	for _, entry := range counts {
		entries = append(entries, entry)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].count != entries[j].count {
			if leastCommon {
				return entries[i].count < entries[j].count
			}
			return entries[i].count > entries[j].count
		}
		return entries[i].id.Cmp(entries[j].id) < 0
	})

	prod := new(big.Int).Mul(entries[0].id, entries[1].id)
	prod.Mul(prod, entries[2].id)
	return prod.String(), nil
}

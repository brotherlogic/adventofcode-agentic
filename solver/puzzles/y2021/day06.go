package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 6, 1, solveDay06Part1)
	registry.Register(2021, 6, 2, solveDay06Part2)
}

func parseDay06Input(ctx context.Context, input string) ([9]uint64, error) {
	var counts [9]uint64
	if err := ctx.Err(); err != nil {
		return counts, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return counts, fmt.Errorf("y2021 day06: empty input")
	}

	tokens := strings.Split(trimmed, ",")
	for i, raw := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return counts, err
			}
		}

		tok := strings.TrimSpace(raw)
		if tok == "" {
			return counts, fmt.Errorf("y2021 day06: empty timer value at position %d", i+1)
		}

		v, err := strconv.Atoi(tok)
		if err != nil {
			return counts, fmt.Errorf("y2021 day06: invalid timer %q at position %d: %w", tok, i+1, err)
		}
		if v < 0 || v > 8 {
			return counts, fmt.Errorf("y2021 day06: timer %d at position %d out of range [0, 8]", v, i+1)
		}

		counts[v]++
	}

	return counts, nil
}

func simulateDay06(ctx context.Context, counts [9]uint64, days int) (uint64, error) {
	for day := 0; day < days; day++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		spawning := counts[0]
		counts[0] = counts[1]
		counts[1] = counts[2]
		counts[2] = counts[3]
		counts[3] = counts[4]
		counts[4] = counts[5]
		counts[5] = counts[6]
		counts[6] = counts[7] + spawning
		counts[7] = counts[8]
		counts[8] = spawning
	}

	var total uint64
	for _, c := range counts {
		total += c
	}
	return total, nil
}

func solveDay06(ctx context.Context, input string, days int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	counts, err := parseDay06Input(ctx, input)
	if err != nil {
		return "", err
	}

	total, err := simulateDay06(ctx, counts, days)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(total, 10), nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	return solveDay06(ctx, input, 80)
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	return solveDay06(ctx, input, 256)
}

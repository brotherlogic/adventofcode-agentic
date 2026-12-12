package y2021

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 7, 1, solveDay07Part1)
	registry.Register(2021, 7, 2, solveDay07Part2)
}

func parseDay07Input(ctx context.Context, input string) ([]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2021 day07: empty input")
	}

	tokens := strings.Split(trimmed, ",")
	positions := make([]int64, 0, len(tokens))
	for i, raw := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		tok := strings.TrimSpace(raw)
		if tok == "" {
			return nil, fmt.Errorf("y2021 day07: empty position at index %d", i+1)
		}

		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2021 day07: invalid position %q at index %d: %w", tok, i+1, err)
		}

		positions = append(positions, v)
	}

	return positions, nil
}

func day07ConstantFuelCost(ctx context.Context, positions []int64, target int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var total int64
	for i, p := range positions {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		diff := p - target
		if diff < 0 {
			diff = -diff
		}
		total += diff
	}

	return total, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	positions, err := parseDay07Input(ctx, input)
	if err != nil {
		return "", err
	}

	slices.Sort(positions)
	median := positions[len(positions)/2]

	fuel, err := day07ConstantFuelCost(ctx, positions, median)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(fuel, 10), nil
}

func day07IncreasingFuelCost(ctx context.Context, positions []int64, target int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var total int64
	for i, p := range positions {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		diff := p - target
		if diff < 0 {
			diff = -diff
		}
		total += diff * (diff + 1) / 2
	}

	return total, nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	positions, err := parseDay07Input(ctx, input)
	if err != nil {
		return "", err
	}

	var sum int64
	for i, p := range positions {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		sum += p
	}

	n := int64(len(positions))
	floorMean := sum / n
	if sum%n != 0 && sum < 0 {
		floorMean--
	}

	costFloor, err := day07IncreasingFuelCost(ctx, positions, floorMean)
	if err != nil {
		return "", err
	}
	costCeil, err := day07IncreasingFuelCost(ctx, positions, floorMean+1)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(min(costFloor, costCeil), 10), nil
}

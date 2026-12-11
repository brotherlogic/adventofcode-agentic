package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2019, 7, 1, solveDay07Part1)
}

func nextPermutation(a []int64) bool {
	i := len(a) - 2
	for i >= 0 && a[i] >= a[i+1] {
		i--
	}
	if i < 0 {
		return false
	}

	j := len(a) - 1
	for a[j] <= a[i] {
		j--
	}
	a[i], a[j] = a[j], a[i]

	for l, r := i+1, len(a)-1; l < r; l, r = l+1, r-1 {
		a[l], a[r] = a[r], a[l]
	}
	return true
}

func runAmplifierSeries(ctx context.Context, program []int64, phases []int64) (int64, error) {
	signal := int64(0)
	for i, phase := range phases {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		_, outputs, err := runIntcodeDay05(ctx, program, []int64{phase, signal})
		if err != nil {
			return 0, fmt.Errorf("y2019 day07: amplifier %d (phase %d): %w", i, phase, err)
		}
		if len(outputs) != 1 {
			return 0, fmt.Errorf("y2019 day07: amplifier %d (phase %d) expected 1 output, got %d (%v)", i, phase, len(outputs), outputs)
		}
		signal = outputs[0]
	}
	return signal, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day07: %w", err)
	}

	phases := []int64{0, 1, 2, 3, 4}
	var best int64
	hasBest := false

	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		sig, err := runAmplifierSeries(ctx, program, phases)
		if err != nil {
			return "", err
		}
		if !hasBest || sig > best {
			best = sig
			hasBest = true
		}

		if !nextPermutation(phases) {
			break
		}
	}

	return strconv.FormatInt(best, 10), nil
}

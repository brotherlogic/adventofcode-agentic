package y2021

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 3, 1, solveDay03Part1)
	registry.Register(2021, 3, 2, solveDay03Part2)
}

func parseDay03Report(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	rows := make([]string, 0, len(lines))
	width := 0

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		for j := 0; j < len(line); j++ {
			if line[j] != '0' && line[j] != '1' {
				return nil, fmt.Errorf("y2021 day03: line %d: invalid bit character %q", i+1, line[j])
			}
		}

		if width == 0 {
			width = len(line)
		} else if len(line) != width {
			return nil, fmt.Errorf("y2021 day03: line %d: expected width %d, got %d", i+1, width, len(line))
		}

		rows = append(rows, line)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("y2021 day03: empty input")
	}

	return rows, nil
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay03Report(ctx, input)
	if err != nil {
		return "", err
	}

	width := len(rows[0])
	ones := make([]int, width)
	for i, row := range rows {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for col := 0; col < width; col++ {
			if row[col] == '1' {
				ones[col]++
			}
		}
	}

	gamma := new(big.Int)
	epsilon := new(big.Int)
	for col := 0; col < width; col++ {
		gamma.Lsh(gamma, 1)
		epsilon.Lsh(epsilon, 1)

		doubleOnes := ones[col] * 2
		if doubleOnes == len(rows) {
			return "", fmt.Errorf("y2021 day03: column %d has equal counts of 0 and 1 (%d each)", col, ones[col])
		}
		if doubleOnes > len(rows) {
			gamma.SetBit(gamma, 0, 1)
		} else {
			epsilon.SetBit(epsilon, 0, 1)
		}
	}

	return new(big.Int).Mul(gamma, epsilon).String(), nil
}

func filterDay03Rating(ctx context.Context, rows []string, keepMostCommon bool) (*big.Int, error) {
	candidates := rows
	width := len(rows[0])

	for col := 0; col < width && len(candidates) > 1; col++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		ones := 0
		for i, row := range candidates {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if row[col] == '1' {
				ones++
			}
		}

		if ones == 0 || ones == len(candidates) {
			continue
		}

		var keep byte
		if keepMostCommon {
			if ones*2 >= len(candidates) {
				keep = '1'
			} else {
				keep = '0'
			}
		} else {
			if ones*2 >= len(candidates) {
				keep = '0'
			} else {
				keep = '1'
			}
		}

		next := make([]string, 0, len(candidates))
		for _, row := range candidates {
			if row[col] == keep {
				next = append(next, row)
			}
		}
		candidates = next
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("y2021 day03: no candidates remaining")
	}

	val, ok := new(big.Int).SetString(candidates[0], 2)
	if !ok {
		return nil, fmt.Errorf("y2021 day03: invalid binary rating %q", candidates[0])
	}

	return val, nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay03Report(ctx, input)
	if err != nil {
		return "", err
	}

	oxygen, err := filterDay03Rating(ctx, rows, true)
	if err != nil {
		return "", err
	}

	co2, err := filterDay03Rating(ctx, rows, false)
	if err != nil {
		return "", err
	}

	return new(big.Int).Mul(oxygen, co2).String(), nil
}

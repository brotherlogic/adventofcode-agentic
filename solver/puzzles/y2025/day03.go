package y2025

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 3, 1, solveDay03Part1)
}

func parseDay03Banks(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	banks := make([]string, 0, len(lines))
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

		if len(trimmed) < 2 {
			return nil, fmt.Errorf("y2025 day03: line %d: bank %q must have at least 2 batteries", i+1, trimmed)
		}

		for j := 0; j < len(trimmed); j++ {
			b := trimmed[j]
			if b < '0' || b > '9' {
				return nil, fmt.Errorf("y2025 day03: line %d: invalid battery digit %q in %q", i+1, b, trimmed)
			}
		}

		banks = append(banks, trimmed)
	}

	if len(banks) == 0 {
		return nil, fmt.Errorf("y2025 day03: empty input")
	}

	return banks, nil
}

func maxDay03BankJoltage(bank string) int {
	maxFirst := int(bank[0] - '0')
	best := -1
	for i := 1; i < len(bank); i++ {
		d := int(bank[i] - '0')
		if cand := maxFirst*10 + d; cand > best {
			best = cand
		}
		if d > maxFirst {
			maxFirst = d
		}
	}
	return best
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	banks, err := parseDay03Banks(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, bank := range banks {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		total += int64(maxDay03BankJoltage(bank))
	}

	return strconv.FormatInt(total, 10), nil
}

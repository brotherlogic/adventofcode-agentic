package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22PruneMask uint64 = 0xFFFFFF
	day22Steps            = 2000
	day22DiffOffset       = 9
	day22DiffBase         = 19
	day22SeqMod           = day22DiffBase * day22DiffBase * day22DiffBase // 6859
	day22SeqSpace         = day22SeqMod * day22DiffBase                   // 130321
)

func init() {
	registry.Register(2024, 22, 1, solveDay22Part1)
	registry.Register(2024, 22, 2, solveDay22Part2)
}

func parseDay22Secrets(ctx context.Context, input string) ([]uint64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	secrets := make([]uint64, 0, len(lines))
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		val, err := strconv.ParseUint(trimmed, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2024 day22: invalid secret %q on line %d: %w", trimmed, i+1, err)
		}
		secrets = append(secrets, val)
	}

	if len(secrets) == 0 {
		return nil, fmt.Errorf("y2024 day22: empty input")
	}

	return secrets, nil
}

func day22Mix(secret, value uint64) uint64 {
	return secret ^ value
}

func day22Prune(secret uint64) uint64 {
	return secret & day22PruneMask
}

func day22NextSecret(secret uint64) uint64 {
	secret = day22Prune(day22Mix(secret, secret<<6))
	secret = day22Prune(day22Mix(secret, secret>>5))
	secret = day22Prune(day22Mix(secret, secret<<11))
	return secret
}

func day22AdvanceSecret(secret uint64, steps int) uint64 {
	for i := 0; i < steps; i++ {
		secret = day22NextSecret(secret)
	}
	return secret
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	secrets, err := parseDay22Secrets(ctx, input)
	if err != nil {
		return "", err
	}

	var total uint64
	for i, s := range secrets {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		total += day22AdvanceSecret(s, day22Steps)
	}

	return strconv.FormatUint(total, 10), nil
}

func day22BestBananas(ctx context.Context, secrets []uint64, steps int) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if steps < 4 {
		return 0, nil
	}

	totals := make([]uint64, day22SeqSpace)
	seen := make([]int, day22SeqSpace)
	var best uint64

	for buyerIdx, s := range secrets {
		if buyerIdx&63 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		stamp := buyerIdx + 1
		prevPrice := int(s % 10)
		idx := 0

		for step := 1; step <= steps; step++ {
			s = day22NextSecret(s)
			price := int(s % 10)
			diff := price - prevPrice
			prevPrice = price
			idx = (idx%day22SeqMod)*day22DiffBase + (diff + day22DiffOffset)
			if step >= 4 && seen[idx] != stamp {
				seen[idx] = stamp
				totals[idx] += uint64(price)
				if totals[idx] > best {
					best = totals[idx]
				}
			}
		}
	}

	return best, nil
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	secrets, err := parseDay22Secrets(ctx, input)
	if err != nil {
		return "", err
	}

	best, err := day22BestBananas(ctx, secrets, day22Steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(best, 10), nil
}

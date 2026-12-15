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
)

func init() {
	registry.Register(2024, 22, 1, solveDay22Part1)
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

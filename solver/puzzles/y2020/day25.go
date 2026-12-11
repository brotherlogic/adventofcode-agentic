package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day25Modulus        int64 = 20201227
	day25InitialSubject int64 = 7
)

func init() {
	registry.Register(2020, 25, 1, solveDay25Part1)
}

func parseDay25PublicKeys(ctx context.Context, input string) (int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	var keys []int64
	lines := strings.Split(input, "\n")
	for idx, raw := range lines {
		if idx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		val, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("line %d: invalid public key %q: %w", idx+1, line, err)
		}
		if val < 1 || val >= day25Modulus {
			return 0, 0, fmt.Errorf("line %d: public key %d out of range [1, %d)", idx+1, val, day25Modulus)
		}
		keys = append(keys, val)
	}

	if len(keys) != 2 {
		return 0, 0, fmt.Errorf("expected 2 public keys, got %d", len(keys))
	}

	return keys[0], keys[1], nil
}

func transformDay25(subject, loopSize int64) int64 {
	result := int64(1)
	base := subject % day25Modulus
	if base < 0 {
		base += day25Modulus
	}
	for exp := loopSize; exp > 0; exp >>= 1 {
		if exp&1 == 1 {
			result = (result * base) % day25Modulus
		}
		base = (base * base) % day25Modulus
	}
	return result
}

func findDay25LoopSize(ctx context.Context, publicKey int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if publicKey < 1 || publicKey >= day25Modulus {
		return 0, fmt.Errorf("public key %d out of range [1, %d)", publicKey, day25Modulus)
	}

	value := int64(1)
	for loop := int64(0); loop < day25Modulus-1; loop++ {
		if loop&65535 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		if value == publicKey {
			return loop, nil
		}
		value = (value * day25InitialSubject) % day25Modulus
	}

	return 0, fmt.Errorf("loop size not found for public key %d", publicKey)
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	cardPub, doorPub, err := parseDay25PublicKeys(ctx, input)
	if err != nil {
		return "", err
	}

	value := int64(1)
	for loop := int64(0); loop < day25Modulus-1; loop++ {
		if loop&65535 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if value == cardPub {
			return strconv.FormatInt(transformDay25(doorPub, loop), 10), nil
		}
		if value == doorPub {
			return strconv.FormatInt(transformDay25(cardPub, loop), 10), nil
		}
		value = (value * day25InitialSubject) % day25Modulus
	}

	return "", fmt.Errorf("loop size not found for public keys %d and %d", cardPub, doorPub)
}

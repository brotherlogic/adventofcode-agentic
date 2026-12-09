package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 5, 1, solveDay05Part1)
}

func isASCIIAlpha(b byte) bool {
	return ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z')
}

func parseDay05Polymer(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	polymer := strings.TrimSpace(input)
	if len(polymer) == 0 {
		return "", fmt.Errorf("y2018 day05: empty input")
	}

	for i := 0; i < len(polymer); i++ {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if !isASCIIAlpha(polymer[i]) {
			return "", fmt.Errorf("y2018 day05: invalid unit %q at index %d", polymer[i], i)
		}
	}

	return polymer, nil
}

func reactPolymer(ctx context.Context, polymer string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	stack := make([]byte, 0, len(polymer))
	for i := 0; i < len(polymer); i++ {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		b := polymer[i]
		// Validated units are strictly ASCII letters, where opposite cases differ only in bit 0x20.
		if len(stack) > 0 && (stack[len(stack)-1]^b) == 0x20 {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, b)
	}

	return len(stack), nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	polymer, err := parseDay05Polymer(ctx, input)
	if err != nil {
		return "", err
	}

	remaining, err := reactPolymer(ctx, polymer)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(remaining), nil
}

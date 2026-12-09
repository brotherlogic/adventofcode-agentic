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
	registry.Register(2018, 5, 2, solveDay05Part2)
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

func reactPolymer(ctx context.Context, polymer []byte, skipLower byte, stack []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	stack = stack[:0]
	for i, b := range polymer {
		if i&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		if skipLower != 0 && (b|0x20) == skipLower {
			continue
		}

		// Validated units are strictly ASCII letters, where opposite cases differ only in bit 0x20.
		if len(stack) > 0 && (stack[len(stack)-1]^b) == 0x20 {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, b)
	}

	return stack, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	polymer, err := parseDay05Polymer(ctx, input)
	if err != nil {
		return "", err
	}

	reacted, err := reactPolymer(ctx, []byte(polymer), 0, make([]byte, 0, len(polymer)))
	if err != nil {
		return "", err
	}

	return strconv.Itoa(len(reacted)), nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	polymer, err := parseDay05Polymer(ctx, input)
	if err != nil {
		return "", err
	}

	// Fully react once before unit removal since adjacent opposite-polarity reactions commute with unit projection.
	base, err := reactPolymer(ctx, []byte(polymer), 0, make([]byte, 0, len(polymer)))
	if err != nil {
		return "", err
	}
	if len(base) == 0 {
		return "0", nil
	}

	var present [26]bool
	for _, b := range base {
		present[(b|0x20)-'a'] = true
	}

	best := len(base)
	buf := make([]byte, 0, len(base))
	for i := 0; i < 26; i++ {
		if !present[i] {
			continue
		}
		reacted, err := reactPolymer(ctx, base, byte('a'+i), buf)
		if err != nil {
			return "", err
		}
		buf = reacted
		if len(reacted) < best {
			best = len(reacted)
		}
	}

	return strconv.Itoa(best), nil
}

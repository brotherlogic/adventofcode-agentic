package y2015

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11PasswordLen = 8

func init() {
	registry.Register(2015, 11, 1, solveDay11Part1)
	registry.Register(2015, 11, 2, solveDay11Part2)
}

func parseDay11Input(ctx context.Context, input string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if len(trimmed) != day11PasswordLen {
		return nil, fmt.Errorf("y2015 day11: expected %d-letter password, got length %d", day11PasswordLen, len(trimmed))
	}

	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b < 'a' || b > 'z' {
			return nil, fmt.Errorf("y2015 day11: invalid character %q", b)
		}
	}

	return []byte(trimmed), nil
}

func isForbiddenDay11Letter(b byte) bool {
	return b == 'i' || b == 'o' || b == 'l'
}

func hasDay11Straight(pw []byte) bool {
	for i := 0; i+2 < len(pw); i++ {
		if pw[i+1] == pw[i]+1 && pw[i+2] == pw[i]+2 {
			return true
		}
	}
	return false
}

func hasDay11TwoDistinctPairs(pw []byte) bool {
	var firstPair byte
	for i := 0; i+1 < len(pw); i++ {
		if pw[i] != pw[i+1] {
			continue
		}
		if firstPair == 0 {
			firstPair = pw[i]
		} else if pw[i] != firstPair {
			return true
		}
		i++
	}
	return false
}

func isValidDay11Password(pw []byte) bool {
	for _, b := range pw {
		if isForbiddenDay11Letter(b) {
			return false
		}
	}
	return hasDay11Straight(pw) && hasDay11TwoDistinctPairs(pw)
}

// skipForbiddenDay11 advances past the leftmost forbidden letter ('i', 'o', 'l')
// by incrementing it and resetting all trailing letters to 'a'.
func skipForbiddenDay11(pw []byte) {
	for i := 0; i < len(pw); i++ {
		if isForbiddenDay11Letter(pw[i]) {
			pw[i]++
			for j := i + 1; j < len(pw); j++ {
				pw[j] = 'a'
			}
			return
		}
	}
}

func incrementDay11Password(pw []byte) bool {
	for i := len(pw) - 1; i >= 0; i-- {
		if pw[i] == 'z' {
			pw[i] = 'a'
			continue
		}
		pw[i]++
		if isForbiddenDay11Letter(pw[i]) {
			pw[i]++
		}
		return true
	}
	return false
}

func nextDay11Password(ctx context.Context, start []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	pw := append([]byte(nil), start...)
	if !incrementDay11Password(pw) {
		return "", fmt.Errorf("y2015 day11: password search exhausted")
	}
	skipForbiddenDay11(pw)

	for iter := 0; ; iter++ {
		if iter&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if isValidDay11Password(pw) {
			return string(pw), nil
		}
		if !incrementDay11Password(pw) {
			return "", fmt.Errorf("y2015 day11: password search exhausted")
		}
	}
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	start, err := parseDay11Input(ctx, input)
	if err != nil {
		return "", err
	}
	return nextDay11Password(ctx, start)
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	start, err := parseDay11Input(ctx, input)
	if err != nil {
		return "", err
	}
	first, err := nextDay11Password(ctx, start)
	if err != nil {
		return "", err
	}
	return nextDay11Password(ctx, []byte(first))
}

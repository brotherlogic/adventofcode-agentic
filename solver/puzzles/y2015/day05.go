package y2015

import (
	"context"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 5, 1, solveDay05Part1)
}

func isDay05Part1Nice(s string) bool {
	vowels := 0
	hasDouble := false

	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch ch {
		case 'a', 'e', 'i', 'o', 'u':
			vowels++
		}

		if i > 0 {
			prev := s[i-1]
			if ch == prev {
				hasDouble = true
			}
			if (prev == 'a' && ch == 'b') ||
				(prev == 'c' && ch == 'd') ||
				(prev == 'p' && ch == 'q') ||
				(prev == 'x' && ch == 'y') {
				return false
			}
		}
	}

	return vowels >= 3 && hasDouble
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	niceCount := 0
	for _, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if isDay05Part1Nice(line) {
			niceCount++
		}
	}

	return strconv.Itoa(niceCount), nil
}

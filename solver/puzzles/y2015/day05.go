package y2015

import (
	"context"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 5, 1, solveDay05Part1)
	registry.Register(2015, 5, 2, solveDay05Part2)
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

func isDay05Part2Nice(s string) bool {
	if len(s) < 4 {
		return false
	}

	firstPair := make(map[[2]byte]int, len(s))
	hasPair := false
	hasRepeat := false

	for i := 0; i < len(s)-1; i++ {
		if !hasPair {
			pair := [2]byte{s[i], s[i+1]}
			if prevIdx, ok := firstPair[pair]; ok {
				if i-prevIdx >= 2 {
					hasPair = true
				}
			} else {
				firstPair[pair] = i
			}
		}

		if !hasRepeat && i+2 < len(s) && s[i] == s[i+2] {
			hasRepeat = true
		}

		if hasPair && hasRepeat {
			return true
		}
	}

	return hasPair && hasRepeat
}

func countDay05NiceLines(ctx context.Context, input string, isNice func(string) bool) (string, error) {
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

		if isNice(line) {
			niceCount++
		}
	}

	return strconv.Itoa(niceCount), nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	return countDay05NiceLines(ctx, input, isDay05Part1Nice)
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	return countDay05NiceLines(ctx, input, isDay05Part2Nice)
}

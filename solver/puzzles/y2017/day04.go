package y2017

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 4, 1, solveDay04Part1)
	registry.Register(2017, 4, 2, solveDay04Part2)
}

func hasNoDuplicateWords(words []string) bool {
	seen := make(map[string]struct{}, len(words))
	for _, word := range words {
		if _, exists := seen[word]; exists {
			return false
		}
		seen[word] = struct{}{}
	}
	return true
}

func canonicalWord(word string) string {
	runes := []rune(word)
	slices.Sort(runes)
	return string(runes)
}

func hasNoAnagramWords(words []string) bool {
	seen := make(map[string]struct{}, len(words))
	for _, word := range words {
		key := canonicalWord(word)
		if _, exists := seen[key]; exists {
			return false
		}
		seen[key] = struct{}{}
	}
	return true
}

func countValidPassphrases(ctx context.Context, input string, validFn func([]string) bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	nonEmpty := 0
	valid := 0
	for lineIdx, line := range lines {
		if lineIdx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		nonEmpty++

		if validFn(words) {
			valid++
		}
	}

	if nonEmpty == 0 {
		return "", fmt.Errorf("y2017 day04: empty input")
	}

	return strconv.Itoa(valid), nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	return countValidPassphrases(ctx, input, hasNoDuplicateWords)
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	return countValidPassphrases(ctx, input, hasNoAnagramWords)
}

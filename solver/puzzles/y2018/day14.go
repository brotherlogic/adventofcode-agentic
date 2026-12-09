package y2018

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14ResultLen       = 10
	day14MaxRecipes      = 50_000_000
	day14Part2MaxRecipes = 200_000_000
)

func init() {
	registry.Register(2018, 14, 1, solveDay14Part1)
	registry.Register(2018, 14, 2, solveDay14Part2)
}

func parseDay14Input(input string) (int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2018 day14: empty input")
	}

	n, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("y2018 day14: invalid recipe count %q: %w", trimmed, err)
	}

	if n < 0 || n > day14MaxRecipes {
		return 0, fmt.Errorf("y2018 day14: recipe count %d out of range [0, %d]", n, day14MaxRecipes)
	}

	return n, nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	n, err := parseDay14Input(input)
	if err != nil {
		return "", err
	}

	target := n + day14ResultLen
	scores := make([]byte, 2, target+1)
	scores[0] = 3
	scores[1] = 7

	elf1, elf2 := 0, 1
	for steps := 0; len(scores) < target; steps++ {
		if steps&0xfff == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		sum := scores[elf1] + scores[elf2]
		if sum >= 10 {
			scores = append(scores, 1, sum-10)
		} else {
			scores = append(scores, sum)
		}

		elf1 = (elf1 + 1 + int(scores[elf1])) % len(scores)
		elf2 = (elf2 + 1 + int(scores[elf2])) % len(scores)
	}

	out := make([]byte, day14ResultLen)
	for i := range day14ResultLen {
		out[i] = '0' + scores[n+i]
	}
	return string(out), nil
}

func parseDay14Pattern(input string) ([]byte, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2018 day14: empty input")
	}

	pattern := make([]byte, len(trimmed))
	for i := range len(trimmed) {
		ch := trimmed[i]
		if ch < '0' || ch > '9' {
			return nil, fmt.Errorf("y2018 day14: invalid digit sequence %q", trimmed)
		}
		pattern[i] = ch - '0'
	}

	return pattern, nil
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	pattern, err := parseDay14Pattern(input)
	if err != nil {
		return "", err
	}

	scores := make([]byte, 2, 1024)
	scores[0] = 3
	scores[1] = 7

	if idx := bytes.Index(scores, pattern); idx >= 0 {
		return strconv.Itoa(idx), nil
	}

	patLen := len(pattern)
	first := pattern[0]
	last := pattern[patLen-1]
	matchesTail := func(d byte) bool {
		return d == last &&
			len(scores) >= patLen &&
			scores[len(scores)-patLen] == first &&
			bytes.Equal(scores[len(scores)-patLen:], pattern)
	}

	elf1, elf2 := 0, 1
	for steps := 0; len(scores) < day14Part2MaxRecipes; steps++ {
		if steps&0xffff == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		s1 := scores[elf1]
		s2 := scores[elf2]
		sum := s1 + s2
		if sum >= 10 {
			scores = append(scores, 1)
			if matchesTail(1) {
				return strconv.Itoa(len(scores) - patLen), nil
			}
			d := sum - 10
			scores = append(scores, d)
			if matchesTail(d) {
				return strconv.Itoa(len(scores) - patLen), nil
			}
		} else {
			scores = append(scores, sum)
			if matchesTail(sum) {
				return strconv.Itoa(len(scores) - patLen), nil
			}
		}

		n := len(scores)
		elf1 += 1 + int(s1)
		for elf1 >= n {
			elf1 -= n
		}
		elf2 += 1 + int(s2)
		for elf2 >= n {
			elf2 -= n
		}
	}

	return "", fmt.Errorf("y2018 day14: score sequence not found within %d recipes", day14Part2MaxRecipes)
}

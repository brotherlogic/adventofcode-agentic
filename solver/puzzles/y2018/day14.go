package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14ResultLen  = 10
	day14MaxRecipes = 50_000_000
)

func init() {
	registry.Register(2018, 14, 1, solveDay14Part1)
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

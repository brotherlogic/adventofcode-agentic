package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2018, 2, 1, solveDay02Part1)
}

func parseDay02IDs(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ids := strings.Fields(input)
	if len(ids) == 0 {
		return nil, fmt.Errorf("y2018 day02: empty input")
	}

	return ids, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ids, err := parseDay02IDs(ctx, input)
	if err != nil {
		return "", err
	}

	var twos, threes int64
	counts := make(map[rune]int)

	for i, id := range ids {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		clear(counts)
		for _, r := range id {
			counts[r]++
		}

		var hasTwo, hasThree bool
		for _, c := range counts {
			if c == 2 {
				hasTwo = true
			} else if c == 3 {
				hasThree = true
			}
		}

		if hasTwo {
			twos++
		}
		if hasThree {
			threes++
		}
	}

	return strconv.FormatInt(twos*threes, 10), nil
}

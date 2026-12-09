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
	registry.Register(2018, 2, 2, solveDay02Part2)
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

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ids, err := parseDay02IDs(ctx, input)
	if err != nil {
		return "", err
	}

	runeIDs := make([][]rune, len(ids))
	for i, id := range ids {
		runeIDs[i] = []rune(id)
	}

	for i := 0; i < len(runeIDs); i++ {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		a := runeIDs[i]
		for j := i + 1; j < len(runeIDs); j++ {
			b := runeIDs[j]
			if len(a) != len(b) {
				continue
			}

			diffIdx := -1
			for k := range a {
				if a[k] != b[k] {
					if diffIdx >= 0 {
						diffIdx = -2
						break
					}
					diffIdx = k
				}
			}

			if diffIdx >= 0 {
				var sb strings.Builder
				sb.Grow(len(ids[i]))
				for k, r := range a {
					if k != diffIdx {
						sb.WriteRune(r)
					}
				}
				return sb.String(), nil
			}
		}
	}

	return "", fmt.Errorf("y2018 day02 part2: no matching pair of box IDs found")
}

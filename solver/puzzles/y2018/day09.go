package y2018

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day09MaxPlayers      = 10_000_000
	day09MaxLastMarble   = 50_000_000
	day09Part2Multiplier = 100
)

var day09InputRe = regexp.MustCompile(`^(\d+)[ \t]+players;[ \t]+last[ \t]+marble[ \t]+is[ \t]+worth[ \t]+(\d+)[ \t]+points$`)

func init() {
	registry.Register(2018, 9, 1, solveDay09Part1)
	registry.Register(2018, 9, 2, solveDay09Part2)
}

func parseDay09Input(input string) (players, lastMarble int, err error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, 0, fmt.Errorf("y2018 day09: empty input")
	}

	matches := day09InputRe.FindStringSubmatch(trimmed)
	if matches == nil {
		return 0, 0, fmt.Errorf("y2018 day09: malformed input")
	}

	players, err = strconv.Atoi(matches[1])
	if err != nil {
		return 0, 0, fmt.Errorf("y2018 day09: invalid player count %q: %w", matches[1], err)
	}
	lastMarble, err = strconv.Atoi(matches[2])
	if err != nil {
		return 0, 0, fmt.Errorf("y2018 day09: invalid last marble %q: %w", matches[2], err)
	}

	if players < 1 || players > day09MaxPlayers {
		return 0, 0, fmt.Errorf("y2018 day09: player count %d out of range [1, %d]", players, day09MaxPlayers)
	}
	if lastMarble < 0 || lastMarble > day09MaxLastMarble {
		return 0, 0, fmt.Errorf("y2018 day09: last marble %d out of range [0, %d]", lastMarble, day09MaxLastMarble)
	}

	return players, lastMarble, nil
}

func playDay09Game(ctx context.Context, players, lastMarble int) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if lastMarble < 23 {
		return 0, nil
	}

	prev := make([]int32, lastMarble+1)
	next := make([]int32, lastMarble+1)
	scores := make([]int64, players)
	cur := int32(0)

	for m := 1; m <= lastMarble; m++ {
		if m&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		if m%23 == 0 {
			rem := cur
			for range 7 {
				rem = prev[rem]
			}
			scores[(m-1)%players] += int64(m) + int64(rem)
			p, n := prev[rem], next[rem]
			next[p] = n
			prev[n] = p
			cur = n
		} else {
			left := next[cur]
			right := next[left]
			m32 := int32(m)
			prev[m32] = left
			next[m32] = right
			next[left] = m32
			prev[right] = m32
			cur = m32
		}
	}

	var best int64
	for _, s := range scores {
		if s > best {
			best = s
		}
	}
	return best, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	players, lastMarble, err := parseDay09Input(input)
	if err != nil {
		return "", err
	}

	best, err := playDay09Game(ctx, players, lastMarble)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(best, 10), nil
}

func solveDay09Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	players, lastMarble, err := parseDay09Input(input)
	if err != nil {
		return "", err
	}

	if lastMarble > day09MaxLastMarble/day09Part2Multiplier {
		return "", fmt.Errorf("y2018 day09: scaled last marble exceeds max %d", day09MaxLastMarble)
	}

	best, err := playDay09Game(ctx, players, lastMarble*day09Part2Multiplier)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(best, 10), nil
}

package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day23Part2CupCount = 1_000_000
	day23Part2Moves    = 10_000_000
)

func init() {
	registry.Register(2020, 23, 1, solveDay23Part1)
	registry.Register(2020, 23, 2, solveDay23Part2)
}

func parseDay23Cups(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("empty cup labeling")
	}

	cups := make([]int, 0, len(trimmed))
	var seen [10]bool
	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b < '1' || b > '9' {
			return nil, fmt.Errorf("invalid cup label %q at index %d", b, i)
		}
		label := int(b - '0')
		if seen[label] {
			return nil, fmt.Errorf("duplicate cup label %d", label)
		}
		seen[label] = true
		cups = append(cups, label)
	}

	if len(cups) < 4 {
		return nil, fmt.Errorf("expected at least 4 cups, got %d", len(cups))
	}
	if !seen[1] {
		return nil, fmt.Errorf("cup label 1 must be present")
	}

	return cups, nil
}

func playDay23Cups(ctx context.Context, cups []int, moves int) ([]int32, error) {
	return playDay23CupsExtended(ctx, cups, 0, moves)
}

func playDay23CupsExtended(ctx context.Context, cups []int, totalCups, moves int) ([]int32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(cups) < 4 {
		return nil, fmt.Errorf("expected at least 4 cups, got %d", len(cups))
	}

	minLabel, maxInitial := cups[0], cups[0]
	for _, c := range cups[1:] {
		if c < minLabel {
			minLabel = c
		}
		if c > maxInitial {
			maxInitial = c
		}
	}

	maxLabel := maxInitial
	if totalCups > maxLabel {
		maxLabel = totalCups
	}
	contiguous := len(cups) == maxInitial-minLabel+1

	next := make([]int32, maxLabel+1)
	for i := 0; i < len(cups)-1; i++ {
		next[cups[i]] = int32(cups[i+1])
	}
	if totalCups > maxInitial {
		next[cups[len(cups)-1]] = int32(maxInitial + 1)
		for c := maxInitial + 1; c < totalCups; c++ {
			next[c] = int32(c + 1)
		}
		next[totalCups] = int32(cups[0])
	} else {
		next[cups[len(cups)-1]] = int32(cups[0])
	}

	min32 := int32(minLabel)
	max32 := int32(maxLabel)
	current := int32(cups[0])
	for move := 0; move < moves; move++ {
		if move&65535 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		p1 := next[current]
		p2 := next[p1]
		p3 := next[p2]
		afterP3 := next[p3]

		next[current] = afterP3

		dest := current - 1
		for {
			if dest < min32 {
				dest = max32
			}
			if dest != p1 && dest != p2 && dest != p3 && (contiguous || next[dest] != 0) {
				break
			}
			dest--
		}

		next[p3] = next[dest]
		next[dest] = p1
		current = afterP3
	}

	return next, nil
}

func day23LabelsAfterOne(next []int32, count int) string {
	var b strings.Builder
	cur := next[1]
	for i := 0; i < count-1; i++ {
		b.WriteString(strconv.Itoa(int(cur)))
		cur = next[cur]
	}
	return b.String()
}

func simulateDay23Cups(ctx context.Context, cups []int, moves int) (string, error) {
	next, err := playDay23Cups(ctx, cups, moves)
	if err != nil {
		return "", err
	}
	return day23LabelsAfterOne(next, len(cups)), nil
}

func day23Part2Product(next []int32) int64 {
	c1 := int64(next[1])
	c2 := int64(next[c1])
	return c1 * c2
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	cups, err := parseDay23Cups(ctx, input)
	if err != nil {
		return "", err
	}
	return simulateDay23Cups(ctx, cups, 100)
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	cups, err := parseDay23Cups(ctx, input)
	if err != nil {
		return "", err
	}
	next, err := playDay23CupsExtended(ctx, cups, day23Part2CupCount, day23Part2Moves)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(day23Part2Product(next), 10), nil
}

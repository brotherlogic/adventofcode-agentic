package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 23, 1, solveDay23Part1)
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

func playDay23Cups(ctx context.Context, cups []int, moves int) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(cups) < 4 {
		return nil, fmt.Errorf("expected at least 4 cups, got %d", len(cups))
	}

	minLabel, maxLabel := cups[0], cups[0]
	for _, c := range cups[1:] {
		if c < minLabel {
			minLabel = c
		}
		if c > maxLabel {
			maxLabel = c
		}
	}

	next := make([]int, maxLabel+1)
	for i, c := range cups {
		next[c] = cups[(i+1)%len(cups)]
	}

	current := cups[0]
	for move := 0; move < moves; move++ {
		if move&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		p1 := next[current]
		p2 := next[p1]
		p3 := next[p2]

		next[current] = next[p3]

		dest := current - 1
		for {
			if dest < minLabel {
				dest = maxLabel
			}
			if dest != p1 && dest != p2 && dest != p3 && next[dest] != 0 {
				break
			}
			dest--
		}

		next[p3] = next[dest]
		next[dest] = p1
		current = next[current]
	}

	return next, nil
}

func day23LabelsAfterOne(next []int, count int) string {
	var b strings.Builder
	cur := next[1]
	for i := 0; i < count-1; i++ {
		b.WriteString(strconv.Itoa(cur))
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

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	cups, err := parseDay23Cups(ctx, input)
	if err != nil {
		return "", err
	}
	return simulateDay23Cups(ctx, cups, 100)
}

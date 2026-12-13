package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 4, 1, solveDay04Part1)
	registry.Register(2022, 4, 2, solveDay04Part2)
}

type day04Range struct {
	start int64
	end   int64
}

type day04Pair struct {
	first  day04Range
	second day04Range
}

func parseDay04Range(s string) (day04Range, error) {
	trimmed := strings.TrimSpace(s)
	parts := strings.Split(trimmed, "-")
	if len(parts) != 2 {
		return day04Range{}, fmt.Errorf("y2022 day04: invalid range %q", s)
	}

	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])
	if left == "" || right == "" {
		return day04Range{}, fmt.Errorf("y2022 day04: empty bound in range %q", s)
	}

	start, err := strconv.ParseInt(left, 10, 64)
	if err != nil {
		return day04Range{}, fmt.Errorf("y2022 day04: invalid range start %q: %w", left, err)
	}
	end, err := strconv.ParseInt(right, 10, 64)
	if err != nil {
		return day04Range{}, fmt.Errorf("y2022 day04: invalid range end %q: %w", right, err)
	}
	if start < 0 || end < 0 {
		return day04Range{}, fmt.Errorf("y2022 day04: negative range bound in %q", s)
	}
	if start > end {
		return day04Range{}, fmt.Errorf("y2022 day04: inverted range %q", s)
	}

	return day04Range{start: start, end: end}, nil
}

func parseDay04Pairs(ctx context.Context, input string) ([]day04Pair, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var pairs []day04Pair

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		parts := strings.Split(trimmed, ",")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2022 day04: invalid pair %q", trimmed)
		}

		first, err := parseDay04Range(parts[0])
		if err != nil {
			return nil, err
		}
		second, err := parseDay04Range(parts[1])
		if err != nil {
			return nil, err
		}

		pairs = append(pairs, day04Pair{first: first, second: second})
	}

	if len(pairs) == 0 {
		return nil, fmt.Errorf("y2022 day04: empty input")
	}

	return pairs, nil
}

func countDay04Pairs(ctx context.Context, input string, match func(day04Pair) bool) (string, error) {
	pairs, err := parseDay04Pairs(ctx, input)
	if err != nil {
		return "", err
	}

	var count int64
	for i, p := range pairs {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if match(p) {
			count++
		}
	}

	return strconv.FormatInt(count, 10), nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	return countDay04Pairs(ctx, input, func(p day04Pair) bool {
		return (p.first.start <= p.second.start && p.first.end >= p.second.end) ||
			(p.second.start <= p.first.start && p.second.end >= p.first.end)
	})
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	return countDay04Pairs(ctx, input, func(p day04Pair) bool {
		return p.first.start <= p.second.end && p.second.start <= p.first.end
	})
}

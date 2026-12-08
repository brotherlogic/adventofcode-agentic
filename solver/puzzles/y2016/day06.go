package y2016

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 6, 1, solveDay06Part1)
	registry.Register(2016, 6, 2, solveDay06Part2)
}

func parseDay06Messages(input string) ([][]rune, error) {
	rawLines := strings.Split(input, "\n")
	rows := make([][]rune, 0, len(rawLines))
	width := 0

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		row := []rune(line)
		if width == 0 {
			width = len(row)
		} else if len(row) != width {
			return nil, fmt.Errorf("y2016 day06: line %d has length %d, expected %d", i+1, len(row), width)
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("y2016 day06: empty input")
	}

	return rows, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	return solveDay06(ctx, input, false)
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	return solveDay06(ctx, input, true)
}

func solveDay06(ctx context.Context, input string, pickLeastCommon bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay06Messages(input)
	if err != nil {
		return "", err
	}

	width := len(rows[0])
	counts := make([]map[rune]int, width)
	for col := range counts {
		counts[col] = make(map[rune]int)
	}

	for i, row := range rows {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		for col, r := range row {
			counts[col][r]++
		}
	}

	out := make([]rune, width)
	for col, freq := range counts {
		var bestRune rune
		bestCount := -1
		for r, count := range freq {
			better := false
			if pickLeastCommon {
				better = bestCount == -1 || count < bestCount || (count == bestCount && r < bestRune)
			} else {
				better = count > bestCount || (count == bestCount && r < bestRune)
			}
			if better {
				bestRune = r
				bestCount = count
			}
		}
		out[col] = bestRune
	}

	return string(out), nil
}

package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 14, 1, solveDay14Part1)
	registry.Register(2021, 14, 2, solveDay14Part2)
}

type day14Pair [2]byte

type day14Input struct {
	template string
	rules    map[day14Pair]byte
}

func isUpperASCII(b byte) bool {
	return b >= 'A' && b <= 'Z'
}

func parseDay14Input(ctx context.Context, input string) (*day14Input, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var template string
	rules := make(map[day14Pair]byte)

	lines := strings.Split(input, "\n")
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if template == "" {
			if strings.Contains(line, "->") {
				return nil, fmt.Errorf("y2021 day14: line %d expected polymer template, got rule %q", i+1, line)
			}
			for j := 0; j < len(line); j++ {
				if !isUpperASCII(line[j]) {
					return nil, fmt.Errorf("y2021 day14: line %d invalid template character %q", i+1, line[j])
				}
			}
			template = line
			continue
		}

		leftRaw, rightRaw, ok := strings.Cut(line, "->")
		if !ok || strings.Contains(rightRaw, "->") {
			return nil, fmt.Errorf("y2021 day14: line %d invalid rule %q", i+1, line)
		}

		left := strings.TrimSpace(leftRaw)
		right := strings.TrimSpace(rightRaw)
		if len(left) != 2 || !isUpperASCII(left[0]) || !isUpperASCII(left[1]) {
			return nil, fmt.Errorf("y2021 day14: line %d invalid rule pair %q", i+1, left)
		}
		if len(right) != 1 || !isUpperASCII(right[0]) {
			return nil, fmt.Errorf("y2021 day14: line %d invalid rule insertion %q", i+1, right)
		}

		pair := day14Pair{left[0], left[1]}
		if prev, exists := rules[pair]; exists && prev != right[0] {
			return nil, fmt.Errorf("y2021 day14: line %d conflicting rule for %s: %c vs %c", i+1, left, prev, right[0])
		}
		rules[pair] = right[0]
	}

	if template == "" {
		return nil, fmt.Errorf("y2021 day14: missing polymer template")
	}
	if len(rules) == 0 {
		return nil, fmt.Errorf("y2021 day14: missing pair insertion rules")
	}

	return &day14Input{
		template: template,
		rules:    rules,
	}, nil
}

func runDay14Polymerization(ctx context.Context, parsed *day14Input, steps int) (map[byte]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	elemCounts := make(map[byte]int64)
	for i := 0; i < len(parsed.template); i++ {
		elemCounts[parsed.template[i]]++
	}

	pairCounts := make(map[day14Pair]int64)
	for i := 0; i+1 < len(parsed.template); i++ {
		pair := day14Pair{parsed.template[i], parsed.template[i+1]}
		pairCounts[pair]++
	}

	for step := 0; step < steps; step++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		nextPairs := make(map[day14Pair]int64, len(pairCounts))
		for pair, count := range pairCounts {
			if ins, ok := parsed.rules[pair]; ok {
				nextPairs[day14Pair{pair[0], ins}] += count
				nextPairs[day14Pair{ins, pair[1]}] += count
				elemCounts[ins] += count
			} else {
				nextPairs[pair] += count
			}
		}
		pairCounts = nextPairs
	}

	return elemCounts, nil
}

func solveDay14Steps(ctx context.Context, input string, steps int) (string, error) {
	parsed, err := parseDay14Input(ctx, input)
	if err != nil {
		return "", err
	}

	elemCounts, err := runDay14Polymerization(ctx, parsed, steps)
	if err != nil {
		return "", err
	}

	var minCount, maxCount int64
	first := true
	for _, count := range elemCounts {
		if count <= 0 {
			continue
		}
		if first {
			minCount = count
			maxCount = count
			first = false
			continue
		}
		if count < minCount {
			minCount = count
		}
		if count > maxCount {
			maxCount = count
		}
	}

	if first {
		return "", fmt.Errorf("y2021 day14: empty element counts")
	}

	return strconv.FormatInt(maxCount-minCount, 10), nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	return solveDay14Steps(ctx, input, 10)
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	return solveDay14Steps(ctx, input, 40)
}

package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day12Part1Generations int64 = 20
	day12Part2Generations int64 = 50000000000
)

func init() {
	registry.Register(2018, 12, 1, solveDay12Part1)
	registry.Register(2018, 12, 2, solveDay12Part2)
}

type day12Input struct {
	offset int64
	plants []bool
	rules  [32]bool
}

func trimDay12Plants(offset int64, plants []bool) (int64, []bool) {
	first := -1
	for i, hasPlant := range plants {
		if hasPlant {
			first = i
			break
		}
	}
	if first == -1 {
		return 0, nil
	}

	last := len(plants) - 1
	for last > first && !plants[last] {
		last--
	}

	return offset + int64(first), plants[first : last+1]
}

func parseDay12Input(input string) (day12Input, error) {
	var parsed day12Input
	rawLines := strings.Split(input, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	if len(lines) == 0 {
		return parsed, fmt.Errorf("y2018 day12: empty input")
	}

	const initialPrefix = "initial state:"
	if !strings.HasPrefix(lines[0], initialPrefix) {
		return parsed, fmt.Errorf("y2018 day12: missing %q prefix", initialPrefix)
	}

	stateStr := strings.TrimSpace(strings.TrimPrefix(lines[0], initialPrefix))
	if stateStr == "" {
		return parsed, fmt.Errorf("y2018 day12: empty initial state")
	}

	plants := make([]bool, len(stateStr))
	for i := 0; i < len(stateStr); i++ {
		switch stateStr[i] {
		case '#':
			plants[i] = true
		case '.':
			plants[i] = false
		default:
			return parsed, fmt.Errorf("y2018 day12: invalid state character %q", stateStr[i])
		}
	}

	if len(lines) < 2 {
		return parsed, fmt.Errorf("y2018 day12: no rules provided")
	}

	var seen [32]bool
	for _, line := range lines[1:] {
		parts := strings.Split(line, "=>")
		if len(parts) != 2 {
			return parsed, fmt.Errorf("y2018 day12: malformed rule %q", line)
		}

		pattern := strings.TrimSpace(parts[0])
		if len(pattern) != 5 {
			return parsed, fmt.Errorf("y2018 day12: invalid rule pattern length %q", pattern)
		}

		mask := 0
		for i := 0; i < 5; i++ {
			mask <<= 1
			switch pattern[i] {
			case '#':
				mask |= 1
			case '.':
			default:
				return parsed, fmt.Errorf("y2018 day12: invalid rule pattern character %q", pattern[i])
			}
		}

		outStr := strings.TrimSpace(parts[1])
		var out bool
		switch outStr {
		case "#":
			out = true
		case ".":
			out = false
		default:
			return parsed, fmt.Errorf("y2018 day12: invalid rule output %q", outStr)
		}

		if seen[mask] && parsed.rules[mask] != out {
			return parsed, fmt.Errorf("y2018 day12: conflicting rule for pattern %q", pattern)
		}
		seen[mask] = true
		parsed.rules[mask] = out
	}

	if parsed.rules[0] {
		return parsed, fmt.Errorf("y2018 day12: unbounded growth rule ..... => # is not supported")
	}

	parsed.offset, parsed.plants = trimDay12Plants(0, plants)
	return parsed, nil
}

func stepDay12(offset int64, plants []bool, rules *[32]bool) (int64, []bool) {
	if len(plants) == 0 {
		return 0, nil
	}

	newLen := len(plants) + 4
	newOffset := offset - 2
	next := make([]bool, newLen)

	mask := 0
	for i := 0; i < newLen; i++ {
		mask = (mask << 1) & 0x1f
		if i < len(plants) && plants[i] {
			mask |= 1
		}
		next[i] = rules[mask]
	}

	return trimDay12Plants(newOffset, next)
}

func sumDay12Plants(offset int64, plants []bool) int64 {
	var sum int64
	for i, hasPlant := range plants {
		if hasPlant {
			sum += offset + int64(i)
		}
	}
	return sum
}

type day12State struct {
	gen    int64
	offset int64
}

func day12PatternKey(plants []bool) string {
	b := make([]byte, len(plants))
	for i, hasPlant := range plants {
		if hasPlant {
			b[i] = '#'
		} else {
			b[i] = '.'
		}
	}
	return string(b)
}

func solveDay12ForGenerations(ctx context.Context, input string, generations int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if generations < 0 {
		return "", fmt.Errorf("y2018 day12: negative generations %d", generations)
	}

	parsed, err := parseDay12Input(input)
	if err != nil {
		return "", err
	}

	offset, plants := parsed.offset, parsed.plants
	if generations == 0 || len(plants) == 0 {
		return strconv.FormatInt(sumDay12Plants(offset, plants), 10), nil
	}

	seen := map[string]day12State{
		day12PatternKey(plants): {gen: 0, offset: offset},
	}

	for gen := int64(1); gen <= generations; gen++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		offset, plants = stepDay12(offset, plants, &parsed.rules)
		if len(plants) == 0 {
			return "0", nil
		}

		key := day12PatternKey(plants)
		if prev, ok := seen[key]; ok {
			period := gen - prev.gen
			offsetDelta := offset - prev.offset
			remaining := generations - gen
			offset += (remaining / period) * offsetDelta
			rem := remaining % period
			for r := int64(0); r < rem; r++ {
				if err := ctx.Err(); err != nil {
					return "", err
				}
				offset, plants = stepDay12(offset, plants, &parsed.rules)
			}
			break
		}
		seen[key] = day12State{gen: gen, offset: offset}
	}

	return strconv.FormatInt(sumDay12Plants(offset, plants), 10), nil
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	return solveDay12ForGenerations(ctx, input, day12Part1Generations)
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	return solveDay12ForGenerations(ctx, input, day12Part2Generations)
}

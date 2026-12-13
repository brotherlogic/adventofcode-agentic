package y2022

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 3, 1, solveDay03Part1)
	registry.Register(2022, 3, 2, solveDay03Part2)
}

func day03ItemPriority(b byte) (int64, bool) {
	switch {
	case 'a' <= b && b <= 'z':
		return int64(b-'a') + 1, true
	case 'A' <= b && b <= 'Z':
		return int64(b-'A') + 27, true
	default:
		return 0, false
	}
}

func day03ItemMask(s string) (uint64, error) {
	var mask uint64
	for i := 0; i < len(s); i++ {
		p, ok := day03ItemPriority(s[i])
		if !ok {
			return 0, fmt.Errorf("y2022 day03: invalid item %q", s[i])
		}
		mask |= uint64(1) << uint(p-1)
	}
	return mask, nil
}

func parseDay03Rucksacks(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var rucksacks []string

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

		for j := 0; j < len(trimmed); j++ {
			if _, ok := day03ItemPriority(trimmed[j]); !ok {
				return nil, fmt.Errorf("y2022 day03: invalid item %q in rucksack %q", trimmed[j], trimmed)
			}
		}

		rucksacks = append(rucksacks, trimmed)
	}

	if len(rucksacks) == 0 {
		return nil, fmt.Errorf("y2022 day03: empty input")
	}

	return rucksacks, nil
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	rucksacks, err := parseDay03Rucksacks(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, r := range rucksacks {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if len(r)%2 != 0 {
			return "", fmt.Errorf("y2022 day03: rucksack %q has odd length %d", r, len(r))
		}

		mid := len(r) / 2
		leftMask, err := day03ItemMask(r[:mid])
		if err != nil {
			return "", err
		}
		rightMask, err := day03ItemMask(r[mid:])
		if err != nil {
			return "", err
		}

		common := leftMask & rightMask
		if common == 0 {
			return "", fmt.Errorf("y2022 day03: no common item in rucksack %q", r)
		}
		if bits.OnesCount64(common) != 1 {
			return "", fmt.Errorf("y2022 day03: expected 1 common item in rucksack %q, got %d", r, bits.OnesCount64(common))
		}

		priority := int64(bits.TrailingZeros64(common) + 1)
		next, ok := addInt64Checked(total, priority)
		if !ok {
			return "", fmt.Errorf("y2022 day03: priority sum overflow")
		}
		total = next
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	rucksacks, err := parseDay03Rucksacks(ctx, input)
	if err != nil {
		return "", err
	}
	if len(rucksacks)%3 != 0 {
		return "", fmt.Errorf("y2022 day03: rucksack count %d is not a multiple of 3", len(rucksacks))
	}

	var total int64
	for i := 0; i < len(rucksacks); i += 3 {
		if (i/3)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		m0, err := day03ItemMask(rucksacks[i])
		if err != nil {
			return "", err
		}
		m1, err := day03ItemMask(rucksacks[i+1])
		if err != nil {
			return "", err
		}
		m2, err := day03ItemMask(rucksacks[i+2])
		if err != nil {
			return "", err
		}

		common := m0 & m1 & m2
		if common == 0 {
			return "", fmt.Errorf("y2022 day03: no common badge item in group %d", i/3)
		}
		if bits.OnesCount64(common) != 1 {
			return "", fmt.Errorf("y2022 day03: expected 1 common badge item in group %d, got %d", i/3, bits.OnesCount64(common))
		}

		priority := int64(bits.TrailingZeros64(common) + 1)
		next, ok := addInt64Checked(total, priority)
		if !ok {
			return "", fmt.Errorf("y2022 day03: priority sum overflow")
		}
		total = next
	}

	return strconv.FormatInt(total, 10), nil
}

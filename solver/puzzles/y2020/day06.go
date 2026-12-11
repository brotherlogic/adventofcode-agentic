package y2020

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 6, 1, solveDay06Part1)
	registry.Register(2020, 6, 2, solveDay06Part2)
}

func parseDay06Groups(ctx context.Context, input string) ([][]uint32, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var groups [][]uint32
	var current []uint32

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			if len(current) > 0 {
				groups = append(groups, current)
				current = nil
			}
			continue
		}

		var mask uint32
		for j := 0; j < len(line); j++ {
			b := line[j]
			if b < 'a' || b > 'z' {
				return nil, fmt.Errorf("y2020 day06: line %d: invalid question %q", i+1, b)
			}
			mask |= 1 << (b - 'a')
		}
		current = append(current, mask)
	}

	if len(current) > 0 {
		groups = append(groups, current)
	}

	if len(groups) == 0 {
		return nil, fmt.Errorf("y2020 day06: empty input")
	}

	return groups, nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	groups, err := parseDay06Groups(ctx, input)
	if err != nil {
		return "", err
	}

	total := 0
	for i, group := range groups {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		var unionMask uint32
		for _, mask := range group {
			unionMask |= mask
		}
		total += bits.OnesCount32(unionMask)
	}

	return strconv.Itoa(total), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	groups, err := parseDay06Groups(ctx, input)
	if err != nil {
		return "", err
	}

	total := 0
	for i, group := range groups {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		commonMask := group[0]
		for _, mask := range group[1:] {
			commonMask &= mask
		}
		total += bits.OnesCount32(commonMask)
	}

	return strconv.Itoa(total), nil
}

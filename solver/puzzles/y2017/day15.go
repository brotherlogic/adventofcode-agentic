package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day15FactorA    uint64 = 16807
	day15FactorB    uint64 = 48271
	day15Mod        uint64 = 2147483647
	day15Low16Mask  uint64 = 0xFFFF
	day15Part1Pairs        = 40_000_000
	day15Part2MaskA uint64 = 3
	day15Part2MaskB uint64 = 7
	day15Part2Pairs        = 5_000_000
)

func init() {
	registry.Register(2017, 15, 1, solveDay15Part1)
	registry.Register(2017, 15, 2, solveDay15Part2)
}

func parseDay15Input(input string) (uint64, uint64, error) {
	var startA, startB uint64
	var hasA, hasB bool

	for _, rawLine := range strings.Split(input, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 || fields[0] != "Generator" || fields[2] != "starts" || fields[3] != "with" {
			return 0, 0, fmt.Errorf("y2017 day15: malformed line %q", line)
		}

		val, err := strconv.ParseUint(fields[4], 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("y2017 day15: invalid starting value %q: %w", fields[4], err)
		}

		switch fields[1] {
		case "A":
			if hasA {
				return 0, 0, fmt.Errorf("y2017 day15: duplicate generator A")
			}
			startA = val
			hasA = true
		case "B":
			if hasB {
				return 0, 0, fmt.Errorf("y2017 day15: duplicate generator B")
			}
			startB = val
			hasB = true
		default:
			return 0, 0, fmt.Errorf("y2017 day15: unknown generator %q", fields[1])
		}
	}

	if !hasA || !hasB {
		return 0, 0, fmt.Errorf("y2017 day15: missing generator starting value (hasA=%v, hasB=%v)", hasA, hasB)
	}

	return startA, startB, nil
}

// day15Next computes (prev * factor) % day15Mod using Mersenne prime reduction (2^31 - 1).
func day15Next(prev, factor uint64) uint64 {
	prod := prev * factor
	rem := (prod & day15Mod) + (prod >> 31)
	if rem >= day15Mod {
		rem -= day15Mod
	}
	return rem
}

func countDay15Matches(ctx context.Context, startA, startB uint64, pairs int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	a := startA % day15Mod
	b := startB % day15Mod
	matches := 0

	for i := 0; i < pairs; i++ {
		if i&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		a = day15Next(a, day15FactorA)
		b = day15Next(b, day15FactorB)
		if (a & day15Low16Mask) == (b & day15Low16Mask) {
			matches++
		}
	}

	return matches, nil
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	startA, startB, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	matches, err := countDay15Matches(ctx, startA, startB, day15Part1Pairs)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(matches), nil
}

func day15NextMultiple(prev, factor, mask uint64) uint64 {
	for {
		prev = day15Next(prev, factor)
		if prev&mask == 0 {
			return prev
		}
	}
}

func countDay15Part2Matches(ctx context.Context, startA, startB uint64, pairs int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	a := startA % day15Mod
	b := startB % day15Mod
	matches := 0

	for i := 0; i < pairs; i++ {
		if i&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		a = day15NextMultiple(a, day15FactorA, day15Part2MaskA)
		b = day15NextMultiple(b, day15FactorB, day15Part2MaskB)
		if (a & day15Low16Mask) == (b & day15Low16Mask) {
			matches++
		}
	}

	return matches, nil
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	startA, startB, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	matches, err := countDay15Part2Matches(ctx, startA, startB, day15Part2Pairs)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(matches), nil
}

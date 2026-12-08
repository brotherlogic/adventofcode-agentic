package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 6, 1, solveDay06Part1)
	registry.Register(2017, 6, 2, solveDay06Part2)
}

func parseMemoryBanks(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("y2017 day06: empty input")
	}

	banks := make([]int, 0, len(fields))
	for i, field := range fields {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		val, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("y2017 day06: field %d: %w", i+1, err)
		}
		if val < 0 {
			return nil, fmt.Errorf("y2017 day06: field %d: negative block count %d", i+1, val)
		}
		banks = append(banks, val)
	}

	return banks, nil
}

func encodeBanks(buf []byte, banks []int) []byte {
	buf = buf[:0]
	for i, b := range banks {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = strconv.AppendInt(buf, int64(b), 10)
	}
	return buf
}

func findRedistributionCycle(ctx context.Context, input string) (int64, int64, error) {
	banks, err := parseMemoryBanks(ctx, input)
	if err != nil {
		return 0, 0, err
	}

	seen := make(map[string]int64)
	buf := make([]byte, 0, len(banks)*4)
	buf = encodeBanks(buf, banks)
	seen[string(buf)] = 0

	n := len(banks)
	var cycles int64
	for {
		if cycles&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		maxIdx := 0
		for i := 1; i < n; i++ {
			if banks[i] > banks[maxIdx] {
				maxIdx = i
			}
		}

		blocks := banks[maxIdx]
		banks[maxIdx] = 0

		full := blocks / n
		rem := blocks % n
		if full > 0 {
			for i := range banks {
				banks[i] += full
			}
		}
		for i := 1; i <= rem; i++ {
			banks[(maxIdx+i)%n]++
		}

		cycles++
		buf = encodeBanks(buf, banks)
		if firstSeen, exists := seen[string(buf)]; exists {
			return cycles, cycles - firstSeen, nil
		}
		seen[string(buf)] = cycles
	}
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	cycles, _, err := findRedistributionCycle(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(cycles, 10), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	_, loopSize, err := findRedistributionCycle(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(loopSize, 10), nil
}

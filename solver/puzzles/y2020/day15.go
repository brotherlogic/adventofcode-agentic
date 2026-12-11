package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day15Part1TargetTurn = 2020
	day15Part2TargetTurn = 30000000
)

func init() {
	registry.Register(2020, 15, 1, solveDay15Part1)
	registry.Register(2020, 15, 2, solveDay15Part2)
}

func parseDay15Input(input string) ([]int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2020 day15: empty input")
	}

	parts := strings.Split(trimmed, ",")
	starting := make([]int, 0, len(parts))
	for i, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			return nil, fmt.Errorf("y2020 day15: empty number at index %d", i)
		}
		val, err := strconv.Atoi(token)
		if err != nil {
			return nil, fmt.Errorf("y2020 day15: invalid number %q at index %d: %w", token, i, err)
		}
		if val < 0 {
			return nil, fmt.Errorf("y2020 day15: negative starting number %d at index %d", val, i)
		}
		starting = append(starting, val)
	}

	return starting, nil
}

// playDay15MemoryGame simulates the memory game starting from the given
// numbers and returns the number spoken on 1-based targetTurn.
func playDay15MemoryGame(ctx context.Context, starting []int, targetTurn int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(starting) == 0 {
		return 0, fmt.Errorf("y2020 day15: no starting numbers")
	}
	if targetTurn <= 0 {
		return 0, fmt.Errorf("y2020 day15: invalid target turn %d", targetTurn)
	}
	if targetTurn <= len(starting) {
		return starting[targetTurn-1], nil
	}

	// Spoken numbers after the initial list are strictly < targetTurn, so a dense
	// slice covers all turns without map lookups in the hot loop.
	lastSeen := make([]int32, targetTurn)

	for i := 0; i < len(starting)-1; i++ {
		if starting[i] < targetTurn {
			lastSeen[starting[i]] = int32(i + 1)
		}
	}

	last := starting[len(starting)-1]
	startTurn := len(starting) + 1
	if last >= targetTurn {
		// Any starting value >= targetTurn cannot be spoken again after the
		// starting sequence, so resolve its immediate next turn directly.
		next := 0
		for i := len(starting) - 2; i >= 0; i-- {
			if starting[i] == last {
				next = len(starting) - (i + 1)
				break
			}
		}
		last = next
		startTurn++
	}

	for turn := startTurn; turn <= targetTurn; turn++ {
		if turn&65535 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		prev := int(lastSeen[last])
		lastSeen[last] = int32(turn - 1)
		if prev == 0 {
			last = 0
		} else {
			last = (turn - 1) - prev
		}
	}

	return last, nil
}

func solveDay15(ctx context.Context, input string, targetTurn int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	starting, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	ans, err := playDay15MemoryGame(ctx, starting, targetTurn)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(ans), nil
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	return solveDay15(ctx, input, day15Part1TargetTurn)
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	return solveDay15(ctx, input, day15Part2TargetTurn)
}

package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day15Part1TargetTurn = 2020

func init() {
	registry.Register(2020, 15, 1, solveDay15Part1)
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
	// slice covers the common case and a small map handles larger starting values.
	lastSeen := make([]int32, targetTurn)
	var overflow map[int]int

	recordTurn := func(num, turn int) {
		if num < targetTurn {
			lastSeen[num] = int32(turn)
			return
		}
		if overflow == nil {
			overflow = make(map[int]int)
		}
		overflow[num] = turn
	}

	lookupTurn := func(num int) int {
		if num < targetTurn {
			return int(lastSeen[num])
		}
		if overflow == nil {
			return 0
		}
		return overflow[num]
	}

	for i := 0; i < len(starting)-1; i++ {
		recordTurn(starting[i], i+1)
	}

	last := starting[len(starting)-1]
	for turn := len(starting) + 1; turn <= targetTurn; turn++ {
		if turn&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		prev := lookupTurn(last)
		recordTurn(last, turn-1)
		if prev == 0 {
			last = 0
		} else {
			last = (turn - 1) - prev
		}
	}

	return last, nil
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	starting, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	ans, err := playDay15MemoryGame(ctx, starting, day15Part1TargetTurn)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(ans), nil
}

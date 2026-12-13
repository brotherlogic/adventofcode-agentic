package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 6, 1, solveDay06Part1)
	registry.Register(2022, 6, 2, solveDay06Part2)
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	pos, err := findDay06Marker(ctx, input, 4)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(pos), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	pos, err := findDay06Marker(ctx, input, 14)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(pos), nil
}

// findDay06Marker returns the 1-based position after the first window of width
// all-distinct runes in the trimmed input datastream.
func findDay06Marker(ctx context.Context, input string, width int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if width <= 0 {
		return 0, fmt.Errorf("y2022 day06: invalid marker width %d", width)
	}

	stream := strings.TrimSpace(input)
	if stream == "" {
		return 0, fmt.Errorf("y2022 day06: empty input")
	}

	runes := []rune(stream)
	if len(runes) < width {
		return 0, fmt.Errorf("y2022 day06: input length %d shorter than marker width %d", len(runes), width)
	}

	lastSeen := make(map[rune]int, 32)
	start := 0
	for i, r := range runes {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		if prev, ok := lastSeen[r]; ok && prev >= start {
			start = prev + 1
		}
		lastSeen[r] = i

		if i-start+1 == width {
			return i + 1, nil
		}
	}

	return 0, fmt.Errorf("y2022 day06: no %d-character distinct marker found", width)
}

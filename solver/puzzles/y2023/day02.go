package y2023

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 2, 1, solveDay02Part1)
	registry.Register(2023, 2, 2, solveDay02Part2)
}

const (
	day02MaxRed   int64 = 12
	day02MaxGreen int64 = 13
	day02MaxBlue  int64 = 14
)

type day02Game struct {
	id       int64
	maxRed   int64
	maxGreen int64
	maxBlue  int64
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var sum int64
	gameCount := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		game, err := parseDay02Game(trimmed)
		if err != nil {
			return "", fmt.Errorf("y2023 day02: line %d: %w", i+1, err)
		}

		if game.maxRed <= day02MaxRed && game.maxGreen <= day02MaxGreen && game.maxBlue <= day02MaxBlue {
			if sum > math.MaxInt64-game.id {
				return "", fmt.Errorf("y2023 day02: game ID sum overflow")
			}
			sum += game.id
		}
		gameCount++
	}

	if gameCount == 0 {
		return "", fmt.Errorf("y2023 day02: empty input")
	}

	return strconv.FormatInt(sum, 10), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var sum int64
	gameCount := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		game, err := parseDay02Game(trimmed)
		if err != nil {
			return "", fmt.Errorf("y2023 day02: line %d: %w", i+1, err)
		}

		power, ok := day02GamePower(game)
		if !ok {
			return "", fmt.Errorf("y2023 day02: line %d: cube power overflow", i+1)
		}

		if sum > math.MaxInt64-power {
			return "", fmt.Errorf("y2023 day02: power sum overflow")
		}
		sum += power
		gameCount++
	}

	if gameCount == 0 {
		return "", fmt.Errorf("y2023 day02: empty input")
	}

	return strconv.FormatInt(sum, 10), nil
}

func day02GamePower(game day02Game) (int64, bool) {
	if game.maxRed == 0 || game.maxGreen == 0 || game.maxBlue == 0 {
		return 0, true
	}
	if game.maxRed > math.MaxInt64/game.maxGreen {
		return 0, false
	}
	rg := game.maxRed * game.maxGreen
	if rg > math.MaxInt64/game.maxBlue {
		return 0, false
	}
	return rg * game.maxBlue, true
}

func parseDay02Game(line string) (day02Game, error) {
	header, body, ok := strings.Cut(line, ":")
	if !ok {
		return day02Game{}, fmt.Errorf("missing ':'")
	}

	headerFields := strings.Fields(header)
	if len(headerFields) != 2 || headerFields[0] != "Game" {
		return day02Game{}, fmt.Errorf("invalid game header %q", header)
	}

	id, err := strconv.ParseInt(headerFields[1], 10, 64)
	if err != nil || id < 0 {
		return day02Game{}, fmt.Errorf("invalid game ID %q", headerFields[1])
	}

	body = strings.TrimSpace(body)
	if body == "" {
		return day02Game{}, fmt.Errorf("empty reveals")
	}

	game := day02Game{id: id}
	for _, rawSubset := range strings.Split(body, ";") {
		subset := strings.TrimSpace(rawSubset)
		if subset == "" {
			return day02Game{}, fmt.Errorf("empty reveal subset")
		}

		var subsetRed, subsetGreen, subsetBlue int64
		for _, rawEntry := range strings.Split(subset, ",") {
			entry := strings.TrimSpace(rawEntry)
			if entry == "" {
				return day02Game{}, fmt.Errorf("empty cube entry")
			}

			parts := strings.Fields(entry)
			if len(parts) != 2 {
				return day02Game{}, fmt.Errorf("invalid cube entry %q", entry)
			}

			count, err := strconv.ParseInt(parts[0], 10, 64)
			if err != nil || count < 0 {
				return day02Game{}, fmt.Errorf("invalid cube count %q", parts[0])
			}

			switch parts[1] {
			case "red":
				if count > math.MaxInt64-subsetRed {
					return day02Game{}, fmt.Errorf("red cube count overflow")
				}
				subsetRed += count
			case "green":
				if count > math.MaxInt64-subsetGreen {
					return day02Game{}, fmt.Errorf("green cube count overflow")
				}
				subsetGreen += count
			case "blue":
				if count > math.MaxInt64-subsetBlue {
					return day02Game{}, fmt.Errorf("blue cube count overflow")
				}
				subsetBlue += count
			default:
				return day02Game{}, fmt.Errorf("unknown cube color %q", parts[1])
			}
		}

		game.maxRed = max(game.maxRed, subsetRed)
		game.maxGreen = max(game.maxGreen, subsetGreen)
		game.maxBlue = max(game.maxBlue, subsetBlue)
	}

	return game, nil
}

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
	registry.Register(2023, 4, 1, solveDay04Part1)
	registry.Register(2023, 4, 2, solveDay04Part2)
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var sum int64
	cardCount := 0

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

		matches, err := parseDay04CardMatches(trimmed)
		if err != nil {
			return "", fmt.Errorf("y2023 day04: line %d: %w", i+1, err)
		}

		var points int64
		if matches > 0 {
			if matches >= 64 {
				return "", fmt.Errorf("y2023 day04: line %d: card points overflow", i+1)
			}
			points = int64(1) << (matches - 1)
		}

		if sum > math.MaxInt64-points {
			return "", fmt.Errorf("y2023 day04: points sum overflow")
		}
		sum += points
		cardCount++
	}

	if cardCount == 0 {
		return "", fmt.Errorf("y2023 day04: empty input")
	}

	return strconv.FormatInt(sum, 10), nil
}

func parseDay04CardMatches(line string) (int, error) {
	header, body, ok := strings.Cut(line, ":")
	if !ok {
		return 0, fmt.Errorf("missing ':'")
	}

	headerFields := strings.Fields(header)
	if len(headerFields) != 2 || headerFields[0] != "Card" {
		return 0, fmt.Errorf("invalid card header %q", header)
	}

	id, err := strconv.ParseInt(headerFields[1], 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid card ID %q", headerFields[1])
	}

	winStr, haveStr, ok := strings.Cut(body, "|")
	if !ok || strings.Contains(haveStr, "|") {
		return 0, fmt.Errorf("invalid card body %q", body)
	}

	winFields := strings.Fields(winStr)
	haveFields := strings.Fields(haveStr)
	if len(winFields) == 0 || len(haveFields) == 0 {
		return 0, fmt.Errorf("empty number list in card %d", id)
	}

	winning := make(map[int64]struct{}, len(winFields))
	for _, tok := range winFields {
		n, err := strconv.ParseInt(tok, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("invalid winning number %q", tok)
		}
		winning[n] = struct{}{}
	}

	matches := 0
	for _, tok := range haveFields {
		n, err := strconv.ParseInt(tok, 10, 64)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("invalid owned number %q", tok)
		}
		if _, found := winning[n]; found {
			matches++
		}
	}

	return matches, nil
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	matches := make([]int, 0, len(lines))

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

		m, err := parseDay04CardMatches(trimmed)
		if err != nil {
			return "", fmt.Errorf("y2023 day04: line %d: %w", i+1, err)
		}
		matches = append(matches, m)
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("y2023 day04: empty input")
	}

	copies := make([]int64, len(matches))
	for i := range copies {
		copies[i] = 1
	}

	var total int64
	for i, m := range matches {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		c := copies[i]
		if total > math.MaxInt64-c {
			return "", fmt.Errorf("y2023 day04: total cards overflow")
		}
		total += c

		remaining := len(matches) - (i + 1)
		if m > remaining {
			m = remaining
		}
		for j := i + 1; j <= i+m; j++ {
			if copies[j] > math.MaxInt64-c {
				return "", fmt.Errorf("y2023 day04: card copy count overflow")
			}
			copies[j] += c
		}
	}

	return strconv.FormatInt(total, 10), nil
}

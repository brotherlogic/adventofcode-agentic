package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 2, 1, solveDay02Part1)
	registry.Register(2020, 2, 2, solveDay02Part2)
}

type day02Entry struct {
	first    int
	second   int
	letter   rune
	password string
}

func parseDay02Entries(ctx context.Context, input string) ([]day02Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	entries := make([]day02Entry, 0, len(lines))
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		left, right, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("y2020 day02: line %d missing colon: %q", i+1, line)
		}

		password := strings.TrimSpace(right)
		if password == "" || strings.ContainsAny(password, " \t") {
			return nil, fmt.Errorf("y2020 day02: line %d invalid password: %q", i+1, line)
		}

		fields := strings.Fields(strings.TrimSpace(left))
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2020 day02: line %d invalid policy: %q", i+1, line)
		}

		minStr, maxStr, ok := strings.Cut(fields[0], "-")
		if !ok {
			return nil, fmt.Errorf("y2020 day02: line %d missing range hyphen: %q", i+1, line)
		}

		first, err := strconv.Atoi(minStr)
		if err != nil {
			return nil, fmt.Errorf("y2020 day02: line %d invalid lower bound %q: %w", i+1, minStr, err)
		}
		second, err := strconv.Atoi(maxStr)
		if err != nil {
			return nil, fmt.Errorf("y2020 day02: line %d invalid upper bound %q: %w", i+1, maxStr, err)
		}
		if first < 0 || second < first {
			return nil, fmt.Errorf("y2020 day02: line %d invalid range %d-%d", i+1, first, second)
		}

		if utf8.RuneCountInString(fields[1]) != 1 {
			return nil, fmt.Errorf("y2020 day02: line %d invalid policy letter %q", i+1, fields[1])
		}
		letter, _ := utf8.DecodeRuneInString(fields[1])

		entries = append(entries, day02Entry{
			first:    first,
			second:   second,
			letter:   letter,
			password: password,
		})
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("y2020 day02: empty input")
	}

	return entries, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay02Entries(ctx, input)
	if err != nil {
		return "", err
	}

	valid := 0
	for i, e := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		count := 0
		for _, r := range e.password {
			if r == e.letter {
				count++
			}
		}
		if count >= e.first && count <= e.second {
			valid++
		}
	}

	return strconv.Itoa(valid), nil
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay02Entries(ctx, input)
	if err != nil {
		return "", err
	}

	valid := 0
	for i, e := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		if e.first < 1 || e.second < 1 {
			return "", fmt.Errorf("y2020 day02: line %d invalid 1-based positions %d-%d", i+1, e.first, e.second)
		}

		runes := []rune(e.password)
		pos1 := e.first <= len(runes) && runes[e.first-1] == e.letter
		pos2 := e.second <= len(runes) && runes[e.second-1] == e.letter
		if pos1 != pos2 {
			valid++
		}
	}

	return strconv.Itoa(valid), nil
}

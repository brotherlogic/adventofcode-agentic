package y2021

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 8, 1, solveDay08Part1)
}

type day08Entry struct {
	patterns [10]uint8
	outputs  [4]uint8
}

func parseDay08Pattern(raw string) (uint8, error) {
	if len(raw) < 2 || len(raw) > 7 {
		return 0, fmt.Errorf("y2021 day08: invalid pattern length %q", raw)
	}

	var mask uint8
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < 'a' || c > 'g' {
			return 0, fmt.Errorf("y2021 day08: invalid segment %q in pattern %q", c, raw)
		}
		bit := uint8(1 << (c - 'a'))
		if mask&bit != 0 {
			return 0, fmt.Errorf("y2021 day08: duplicate segment %q in pattern %q", c, raw)
		}
		mask |= bit
	}

	return mask, nil
}

func parseDay08Input(ctx context.Context, input string) ([]day08Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	entries := make([]day08Entry, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2021 day08: line %d invalid delimiter", i+1)
		}

		left := strings.Fields(parts[0])
		if len(left) != 10 {
			return nil, fmt.Errorf("y2021 day08: line %d expected 10 signal patterns, got %d", i+1, len(left))
		}

		right := strings.Fields(parts[1])
		if len(right) != 4 {
			return nil, fmt.Errorf("y2021 day08: line %d expected 4 output values, got %d", i+1, len(right))
		}

		var entry day08Entry
		var seen [128]bool
		for j, tok := range left {
			mask, err := parseDay08Pattern(tok)
			if err != nil {
				return nil, fmt.Errorf("y2021 day08: line %d pattern %d: %w", i+1, j+1, err)
			}
			if seen[mask] {
				return nil, fmt.Errorf("y2021 day08: line %d duplicate signal pattern %q", i+1, tok)
			}
			seen[mask] = true
			entry.patterns[j] = mask
		}

		for j, tok := range right {
			mask, err := parseDay08Pattern(tok)
			if err != nil {
				return nil, fmt.Errorf("y2021 day08: line %d output %d: %w", i+1, j+1, err)
			}
			entry.outputs[j] = mask
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("y2021 day08: empty input")
	}

	return entries, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay08Input(ctx, input)
	if err != nil {
		return "", err
	}

	var count int64
	for i, entry := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for _, out := range entry.outputs {
			n := bits.OnesCount8(out)
			if n == 2 || n == 3 || n == 4 || n == 7 {
				count++
			}
		}
	}

	return strconv.FormatInt(count, 10), nil
}

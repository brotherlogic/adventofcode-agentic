package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 25, 1, solveDay25Part1)
}

type day25Schematics struct {
	locks     [][]int
	keys      [][]int
	maxHeight int
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay25Schematics(ctx, input)
	if err != nil {
		return "", err
	}

	var count int64
	for i, lock := range parsed.locks {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		for _, key := range parsed.keys {
			if day25PairFits(lock, key, parsed.maxHeight) {
				count++
			}
		}
	}

	return strconv.FormatInt(count, 10), nil
}

func day25PairFits(lock, key []int, maxHeight int) bool {
	for c := range lock {
		if lock[c]+key[c] > maxHeight {
			return false
		}
	}
	return true
}

func parseDay25Schematics(ctx context.Context, input string) (*day25Schematics, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	blocks := splitDay25Blocks(input)
	if len(blocks) == 0 {
		return nil, fmt.Errorf("y2024 day25: empty input")
	}

	out := &day25Schematics{}
	expectedHeight := 0
	expectedWidth := 0

	for idx, rows := range blocks {
		if idx&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		isLock, heights, height, width, err := parseDay25Block(rows, idx+1)
		if err != nil {
			return nil, err
		}

		if idx == 0 {
			expectedHeight = height
			expectedWidth = width
			out.maxHeight = height - 2
		} else if height != expectedHeight || width != expectedWidth {
			return nil, fmt.Errorf(
				"y2024 day25: schematic %d has dimensions %dx%d, expected %dx%d",
				idx+1, height, width, expectedHeight, expectedWidth,
			)
		}

		if isLock {
			out.locks = append(out.locks, heights)
		} else {
			out.keys = append(out.keys, heights)
		}
	}

	return out, nil
}

func splitDay25Blocks(input string) [][]string {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks [][]string
	var current []string
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			if len(current) > 0 {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, trimmed)
	}
	if len(current) > 0 {
		blocks = append(blocks, current)
	}
	return blocks
}

func parseDay25Block(rows []string, blockNum int) (isLock bool, heights []int, height int, width int, err error) {
	height = len(rows)
	if height < 2 {
		return false, nil, 0, 0, fmt.Errorf("y2024 day25: schematic %d has height %d, need at least 2", blockNum, height)
	}

	width = len(rows[0])
	if width == 0 {
		return false, nil, 0, 0, fmt.Errorf("y2024 day25: schematic %d has empty row", blockNum)
	}

	for r, row := range rows {
		if len(row) != width {
			return false, nil, 0, 0, fmt.Errorf(
				"y2024 day25: schematic %d row %d has width %d, expected %d",
				blockNum, r+1, len(row), width,
			)
		}
		for c := 0; c < width; c++ {
			if row[c] != '#' && row[c] != '.' {
				return false, nil, 0, 0, fmt.Errorf(
					"y2024 day25: schematic %d has invalid character %q at row %d col %d",
					blockNum, row[c], r+1, c+1,
				)
			}
		}
	}

	topFilled := allBytesEqual(rows[0], '#')
	topEmpty := allBytesEqual(rows[0], '.')
	bottomFilled := allBytesEqual(rows[height-1], '#')
	bottomEmpty := allBytesEqual(rows[height-1], '.')

	switch {
	case topFilled && bottomEmpty:
		isLock = true
	case topEmpty && bottomFilled:
		isLock = false
	default:
		return false, nil, 0, 0, fmt.Errorf("y2024 day25: schematic %d is neither a valid lock nor a valid key", blockNum)
	}

	heights = make([]int, width)
	for r := 1; r < height-1; r++ {
		row := rows[r]
		for c := 0; c < width; c++ {
			if row[c] == '#' {
				heights[c]++
			}
		}
	}

	return isLock, heights, height, width, nil
}

func allBytesEqual(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != b {
			return false
		}
	}
	return true
}

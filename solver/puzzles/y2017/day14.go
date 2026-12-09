package y2017

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 14, 1, solveDay14Part1)
}

func parseDay14Key(input string) (string, error) {
	key := strings.TrimSpace(input)
	if key == "" {
		return "", fmt.Errorf("y2017 day14: empty input")
	}
	if strings.ContainsAny(key, " \t\r\n") {
		return "", fmt.Errorf("y2017 day14: key must be a single token without whitespace")
	}
	return key, nil
}

func buildDay14Grid(ctx context.Context, input string) ([128][16]byte, error) {
	var grid [128][16]byte
	if err := ctx.Err(); err != nil {
		return grid, err
	}

	key, err := parseDay14Key(input)
	if err != nil {
		return grid, err
	}

	for row := 0; row < 128; row++ {
		if err := ctx.Err(); err != nil {
			return grid, err
		}
		hashHex, err := knotHash(ctx, fmt.Sprintf("%s-%d", key, row))
		if err != nil {
			return grid, err
		}
		decoded, err := hex.DecodeString(hashHex)
		if err != nil {
			return grid, fmt.Errorf("y2017 day14: decode knot hash for row %d: %w", row, err)
		}
		if len(decoded) != 16 {
			return grid, fmt.Errorf("y2017 day14: unexpected knot hash length %d for row %d", len(decoded), row)
		}
		copy(grid[row][:], decoded)
	}

	return grid, nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	grid, err := buildDay14Grid(ctx, input)
	if err != nil {
		return "", err
	}

	used := 0
	for row := range grid {
		for _, b := range grid[row] {
			used += bits.OnesCount8(b)
		}
	}

	return strconv.Itoa(used), nil
}

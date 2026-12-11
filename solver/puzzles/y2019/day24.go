package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day24Size = 5

func init() {
	registry.Register(2019, 24, 1, solveDay24Part1)
}

func parseDay24Grid(input string) (uint32, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	trimmed := strings.TrimSpace(normalized)
	if trimmed == "" {
		return 0, fmt.Errorf("y2019 day24: empty input")
	}

	lines := strings.Split(trimmed, "\n")
	if len(lines) != day24Size {
		return 0, fmt.Errorf("y2019 day24: expected %d rows, got %d", day24Size, len(lines))
	}

	var grid uint32
	for y, line := range lines {
		if len(line) != day24Size {
			return 0, fmt.Errorf("y2019 day24: row %d has length %d, expected %d", y, len(line), day24Size)
		}
		for x := 0; x < day24Size; x++ {
			switch line[x] {
			case '#':
				grid |= uint32(1) << (y*day24Size + x)
			case '.':
			default:
				return 0, fmt.Errorf("y2019 day24: invalid character %q at (%d,%d)", line[x], x, y)
			}
		}
	}
	return grid, nil
}

func stepDay24Grid(grid uint32) uint32 {
	var next uint32
	dirs := [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for y := 0; y < day24Size; y++ {
		for x := 0; x < day24Size; x++ {
			adj := 0
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || nx >= day24Size || ny < 0 || ny >= day24Size {
					continue
				}
				if (grid>>(ny*day24Size+nx))&1 != 0 {
					adj++
				}
			}

			idx := y*day24Size + x
			hasBug := (grid>>idx)&1 != 0
			if hasBug {
				if adj == 1 {
					next |= uint32(1) << idx
				}
			} else if adj == 1 || adj == 2 {
				next |= uint32(1) << idx
			}
		}
	}
	return next
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay24Grid(input)
	if err != nil {
		return "", err
	}

	seen := map[uint32]struct{}{grid: {}}
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		grid = stepDay24Grid(grid)
		if _, ok := seen[grid]; ok {
			return strconv.FormatUint(uint64(grid), 10), nil
		}
		seen[grid] = struct{}{}
	}
}

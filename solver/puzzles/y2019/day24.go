package y2019

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day24Size         = 5
	day24CenterIdx    = 12
	day24Part2Minutes = 200
)

var (
	day24OuterMasks [day24Size * day24Size]uint32
	day24SameMasks  [day24Size * day24Size]uint32
	day24InnerMasks [day24Size * day24Size]uint32
)

func init() {
	buildDay24RecursiveMasks()
	registry.Register(2019, 24, 1, solveDay24Part1)
	registry.Register(2019, 24, 2, solveDay24Part2)
}

func buildDay24RecursiveMasks() {
	const (
		outerTopBit    = uint32(1) << (1*day24Size + 2)
		outerBottomBit = uint32(1) << (3*day24Size + 2)
		outerLeftBit   = uint32(1) << (2*day24Size + 1)
		outerRightBit  = uint32(1) << (2*day24Size + 3)

		innerTopRowMask    = uint32(0x000001F)
		innerBottomRowMask = uint32(0x1F00000)
		innerLeftColMask   = uint32(1<<0 | 1<<5 | 1<<10 | 1<<15 | 1<<20)
		innerRightColMask  = uint32(1<<4 | 1<<9 | 1<<14 | 1<<19 | 1<<24)
	)

	for y := 0; y < day24Size; y++ {
		for x := 0; x < day24Size; x++ {
			idx := y*day24Size + x
			if idx == day24CenterIdx {
				day24OuterMasks[idx] = 0
				day24SameMasks[idx] = 0
				day24InnerMasks[idx] = 0
				continue
			}

			var outer, same, inner uint32

			// Up
			if y == 0 {
				outer |= outerTopBit
			} else if x == 2 && y == 3 {
				inner |= innerBottomRowMask
			} else {
				same |= uint32(1) << ((y-1)*day24Size + x)
			}

			// Down
			if y == day24Size-1 {
				outer |= outerBottomBit
			} else if x == 2 && y == 1 {
				inner |= innerTopRowMask
			} else {
				same |= uint32(1) << ((y+1)*day24Size + x)
			}

			// Left
			if x == 0 {
				outer |= outerLeftBit
			} else if x == 3 && y == 2 {
				inner |= innerRightColMask
			} else {
				same |= uint32(1) << (y*day24Size + (x - 1))
			}

			// Right
			if x == day24Size-1 {
				outer |= outerRightBit
			} else if x == 1 && y == 2 {
				inner |= innerLeftColMask
			} else {
				same |= uint32(1) << (y*day24Size + (x + 1))
			}

			day24OuterMasks[idx] = outer
			day24SameMasks[idx] = same
			day24InnerMasks[idx] = inner
		}
	}
}

func parseDay24Grid(input string) (uint32, error) {
	return parseDay24GridWithOptions(input, false)
}

func parseDay24RecursiveGrid(input string) (uint32, error) {
	grid, err := parseDay24GridWithOptions(input, true)
	if err != nil {
		return 0, err
	}
	return grid &^ (uint32(1) << day24CenterIdx), nil
}

func parseDay24GridWithOptions(input string, allowCenterQuestion bool) (uint32, error) {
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
			case '?':
				if !allowCenterQuestion || x != 2 || y != 2 {
					return 0, fmt.Errorf("y2019 day24: invalid character %q at (%d,%d)", line[x], x, y)
				}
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

func stepDay24RecursiveLevel(outer, curr, inner uint32) uint32 {
	var next uint32
	for idx := 0; idx < day24Size*day24Size; idx++ {
		if idx == day24CenterIdx {
			continue
		}
		adj := bits.OnesCount32(outer&day24OuterMasks[idx]) +
			bits.OnesCount32(curr&day24SameMasks[idx]) +
			bits.OnesCount32(inner&day24InnerMasks[idx])

		if (curr>>idx)&1 != 0 {
			if adj == 1 {
				next |= uint32(1) << idx
			}
		} else if adj == 1 || adj == 2 {
			next |= uint32(1) << idx
		}
	}
	return next
}

func simulateDay24Part2(ctx context.Context, initial uint32, minutes int) (map[int]uint32, error) {
	initial &^= uint32(1) << day24CenterIdx
	result := make(map[int]uint32)
	if initial == 0 || minutes <= 0 {
		if initial != 0 {
			result[0] = initial
		}
		return result, ctx.Err()
	}

	offset := minutes + 1
	size := 2*minutes + 3
	cur := make([]uint32, size)
	next := make([]uint32, size)

	cur[offset] = initial
	minD, maxD := 0, 0

	for m := 0; m < minutes; m++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		lo, hi := minD-1, maxD+1
		newMin, newMax := hi+1, lo-1
		anyBug := false

		for d := lo; d <= hi; d++ {
			pos := d + offset
			g := stepDay24RecursiveLevel(cur[pos-1], cur[pos], cur[pos+1])
			next[pos] = g
			if g != 0 {
				if !anyBug {
					newMin = d
					anyBug = true
				}
				newMax = d
			}
		}

		for d := lo; d <= hi; d++ {
			cur[d+offset] = 0
		}

		if !anyBug {
			return result, nil
		}

		cur, next = next, cur
		minD, maxD = newMin, newMax
	}

	for d := minD; d <= maxD; d++ {
		if g := cur[d+offset]; g != 0 {
			result[d] = g
		}
	}
	return result, nil
}

func countDay24Bugs(levels map[int]uint32) int {
	total := 0
	for _, g := range levels {
		total += bits.OnesCount32(g)
	}
	return total
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	grid, err := parseDay24RecursiveGrid(input)
	if err != nil {
		return "", err
	}

	levels, err := simulateDay24Part2(ctx, grid, day24Part2Minutes)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(countDay24Bugs(levels)), nil
}

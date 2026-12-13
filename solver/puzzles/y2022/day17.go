package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day17Part1RockCount = 2022

func init() {
	registry.Register(2022, 17, 1, solveDay17Part1)
}

// day17Shapes defines the five falling rock shapes bottom-up (row 0 is the lowest row),
// pre-aligned with their left edge at column 2 in a 7-wide chamber where bit 6 (0x40)
// is the leftmost column and bit 0 (0x01) is the rightmost column.
var day17Shapes = [5][]uint8{
	{0b0011110},
	{0b0001000, 0b0011100, 0b0001000},
	{0b0011100, 0b0000100, 0b0000100},
	{0b0010000, 0b0010000, 0b0010000, 0b0010000},
	{0b0011000, 0b0011000},
}

func solveDay17Part1(ctx context.Context, input string) (string, error) {
	height, err := simulateDay17(ctx, input, day17Part1RockCount)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(height), nil
}

func parseDay17Jets(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	jets := strings.TrimSpace(input)
	if jets == "" {
		return "", fmt.Errorf("y2022 day17: empty input")
	}

	for i := 0; i < len(jets); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if jets[i] != '<' && jets[i] != '>' {
			return "", fmt.Errorf("y2022 day17: invalid jet character %q at position %d", jets[i], i)
		}
	}

	return jets, nil
}

func simulateDay17(ctx context.Context, input string, rockCount int) (int, error) {
	if rockCount < 0 {
		return 0, fmt.Errorf("y2022 day17: negative rock count %d", rockCount)
	}

	jets, err := parseDay17Jets(ctx, input)
	if err != nil {
		return 0, err
	}

	if rockCount == 0 {
		return 0, nil
	}

	chamber := make([]uint8, 0, rockCount*2)
	jetIdx := 0

	for rock := 0; rock < rockCount; rock++ {
		if rock&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		shape := day17Shapes[rock%len(day17Shapes)]
		h := len(shape)
		var cur [4]uint8
		copy(cur[:h], shape)

		y := len(chamber) + 3
		for {
			jet := jets[jetIdx]
			jetIdx++
			if jetIdx == len(jets) {
				jetIdx = 0
			}

			tryShiftDay17Rock(&cur, h, y, jet, chamber)

			if canFallDay17Rock(&cur, h, y, chamber) {
				y--
				continue
			}

			for len(chamber) < y+h {
				chamber = append(chamber, 0)
			}
			for i := 0; i < h; i++ {
				chamber[y+i] |= cur[i]
			}
			break
		}
	}

	return len(chamber), nil
}

func tryShiftDay17Rock(cur *[4]uint8, h, y int, jet byte, chamber []uint8) {
	if jet == '<' {
		for i := 0; i < h; i++ {
			if cur[i]&0x40 != 0 {
				return
			}
			if y+i < len(chamber) && ((cur[i]<<1)&chamber[y+i]) != 0 {
				return
			}
		}
		for i := 0; i < h; i++ {
			cur[i] <<= 1
		}
		return
	}

	for i := 0; i < h; i++ {
		if cur[i]&0x01 != 0 {
			return
		}
		if y+i < len(chamber) && ((cur[i]>>1)&chamber[y+i]) != 0 {
			return
		}
	}
	for i := 0; i < h; i++ {
		cur[i] >>= 1
	}
}

func canFallDay17Rock(cur *[4]uint8, h, y int, chamber []uint8) bool {
	if y == 0 {
		return false
	}
	for i := 0; i < h; i++ {
		if y-1+i < len(chamber) && (cur[i]&chamber[y-1+i]) != 0 {
			return false
		}
	}
	return true
}

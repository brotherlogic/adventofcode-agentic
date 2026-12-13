package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day17Part1RockCount  = 2022
	day17Part2RockCount  = int64(1_000_000_000_000)
	day17MaxProfileDepth = 256
	day17WindowSize      = 64
)

func init() {
	registry.Register(2022, 17, 1, solveDay17Part1)
	registry.Register(2022, 17, 2, solveDay17Part2)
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

func solveDay17Part2(ctx context.Context, input string) (string, error) {
	height, err := simulateDay17Height(ctx, input, day17Part2RockCount)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(height, 10), nil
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

type day17SealedKey struct {
	nextShape int
	jetIdx    int
	profile   string
}

type day17WindowKey struct {
	nextShape int
	jetIdx    int
	window    [day17WindowSize]uint8
}

type day17Seen struct {
	rock   int64
	height int64
}

func simulateDay17(ctx context.Context, input string, rockCount int) (int, error) {
	h, err := simulateDay17Height(ctx, input, int64(rockCount))
	if err != nil {
		return 0, err
	}
	return int(h), nil
}

func simulateDay17Height(ctx context.Context, input string, rockCount int64) (int64, error) {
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

	initCap := 4096
	if rockCount < 2048 {
		initCap = int(rockCount) * 2
	}
	chamber := make([]uint8, 0, initCap)
	jetIdx := 0

	var seenSealed map[day17SealedKey]day17Seen
	var seenWindow map[day17WindowKey]day17Seen
	var minReadYs []int
	var skippedHeight int64
	cycled := false

	for rock := int64(0); rock < rockCount; rock++ {
		if rock&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		shape := day17Shapes[rock%int64(len(day17Shapes))]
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

		if !cycled {
			minReadYs = append(minReadYs, y-1)
			if rock+1 < rockCount {
				nextShape := int((rock + 1) % int64(len(day17Shapes)))
				curHeight := int64(len(chamber))

				if profile, ok := day17SealedProfile(chamber, day17MaxProfileDepth); ok {
					if seenSealed == nil {
						seenSealed = make(map[day17SealedKey]day17Seen)
					}
					key := day17SealedKey{
						nextShape: nextShape,
						jetIdx:    jetIdx,
						profile:   profile,
					}
					if prev, found := seenSealed[key]; found {
						cycleLen := rock - prev.rock
						cycleHeight := curHeight - prev.height
						remaining := (rockCount - 1) - rock
						repeats := remaining / cycleLen
						if repeats > 0 {
							skippedHeight = repeats * cycleHeight
							rock += repeats * cycleLen
						}
						cycled = true
					} else {
						seenSealed[key] = day17Seen{rock: rock, height: curHeight}
					}
				} else if len(chamber) >= day17WindowSize {
					if seenWindow == nil {
						seenWindow = make(map[day17WindowKey]day17Seen)
					}
					var key day17WindowKey
					key.nextShape = nextShape
					key.jetIdx = jetIdx
					copy(key.window[:], chamber[len(chamber)-day17WindowSize:])
					if prev, found := seenWindow[key]; found {
						minY := int(prev.height) - day17WindowSize
						valid := true
						for i := int(prev.rock) + 1; i <= int(rock); i++ {
							if minReadYs[i] < minY {
								valid = false
								break
							}
						}
						if valid {
							cycleLen := rock - prev.rock
							cycleHeight := curHeight - prev.height
							remaining := (rockCount - 1) - rock
							repeats := remaining / cycleLen
							if repeats > 0 {
								skippedHeight = repeats * cycleHeight
								rock += repeats * cycleLen
							}
							cycled = true
						} else {
							seenWindow[key] = day17Seen{rock: rock, height: curHeight}
						}
					} else {
						seenWindow[key] = day17Seen{rock: rock, height: curHeight}
					}
				}
			}
		}
	}

	return int64(len(chamber)) + skippedHeight, nil
}

// day17SealedProfile computes a canonical topological profile from the top of the chamber
// downward by tracking which columns are reachable from above, returning true once reachability
// drops to zero (meaning the chamber is completely sealed against any deeper rocks).
func day17SealedProfile(chamber []uint8, maxDepth int) (string, bool) {
	var buf [day17MaxProfileDepth]byte
	limit := maxDepth
	if limit > len(buf) {
		limit = len(buf)
	}
	stop := len(chamber) - limit
	if stop < 0 {
		stop = 0
	}

	reach := uint8(0x7F)
	n := 0
	for r := len(chamber) - 1; r >= stop; r-- {
		empty := (^chamber[r]) & 0x7F
		nextReach := reach & empty
		for {
			expanded := nextReach | ((nextReach << 1) & empty) | ((nextReach >> 1) & empty)
			if expanded == nextReach {
				break
			}
			nextReach = expanded
		}
		if nextReach == 0 {
			return string(buf[:n]), true
		}
		buf[n] = (^nextReach) & 0x7F
		n++
		reach = nextReach
	}
	return "", false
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

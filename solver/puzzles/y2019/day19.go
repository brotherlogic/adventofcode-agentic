package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day19Part1GridSize           = 50
	day19Part2SquareSize         = 100
	day19Part2XMultiplier        = 10000
	day19MaxSeedRadius           = 4096
	day19MaxConsecutiveEmptyRows = 100
	day19MaxYBottom              = 100000
)

func init() {
	registry.Register(2019, 19, 1, solveDay19Part1)
	registry.Register(2019, 19, 2, solveDay19Part2)
}

func probeDay19Point(ctx context.Context, program []int64, x, y int64) (bool, error) {
	if x < 0 || y < 0 {
		return false, fmt.Errorf("y2019 day19: negative coordinate (%d,%d)", x, y)
	}

	outputs, err := runIntcodeDay09(ctx, program, []int64{x, y})
	if err != nil {
		return false, fmt.Errorf("y2019 day19: probe (%d,%d): %w", x, y, err)
	}
	if len(outputs) != 1 {
		return false, fmt.Errorf("y2019 day19: expected single output at (%d,%d), got %d (%v)", x, y, len(outputs), outputs)
	}

	switch outputs[0] {
	case 0:
		return false, nil
	case 1:
		return true, nil
	default:
		return false, fmt.Errorf("y2019 day19: unexpected output %d at (%d,%d)", outputs[0], x, y)
	}
}

func countDay19AffectedPoints(ctx context.Context, program []int64, width, height int) (int, error) {
	if width < 0 || height < 0 {
		return 0, fmt.Errorf("y2019 day19: negative grid dimensions %dx%d", width, height)
	}

	count := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
			pulled, err := probeDay19Point(ctx, program, int64(x), int64(y))
			if err != nil {
				return 0, err
			}
			if pulled {
				count++
			}
		}
	}

	return count, nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day19: %w", err)
	}

	count, err := countDay19AffectedPoints(ctx, program, day19Part1GridSize, day19Part1GridSize)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

func stepLeftToDay19BeamEdge(ctx context.Context, program []int64, x, y int64) (int64, error) {
	for x > 0 {
		pulled, err := probeDay19Point(ctx, program, x-1, y)
		if err != nil {
			return 0, err
		}
		if !pulled {
			break
		}
		x--
	}
	return x, nil
}

func findDay19BeamSeed(ctx context.Context, program []int64, minYBottom int64) (int64, int64, error) {
	var seedX, seedY int64
	found := false

	for r := minYBottom; r <= day19MaxSeedRadius && !found; r *= 2 {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}
		for x := int64(0); x <= r; x++ {
			pulled, err := probeDay19Point(ctx, program, x, r)
			if err != nil {
				return 0, 0, err
			}
			if pulled {
				seedX, seedY = x, r
				found = true
				break
			}
		}
		if found {
			break
		}
		for y := r - 1; y >= 1; y-- {
			pulled, err := probeDay19Point(ctx, program, r, y)
			if err != nil {
				return 0, 0, err
			}
			if pulled {
				var err error
				seedX, err = stepLeftToDay19BeamEdge(ctx, program, r, y)
				if err != nil {
					return 0, 0, err
				}
				seedY = y
				found = true
				break
			}
		}
	}

	if !found {
		return 0, 0, fmt.Errorf("y2019 day19: no tractor beam found within search radius %d", day19MaxSeedRadius)
	}

	for seedY > minYBottom {
		prevY := seedY - 1
		minScanX := seedX - 20
		if minScanX < 0 {
			minScanX = 0
		}
		moved := false
		for nx := seedX; nx >= minScanX; nx-- {
			pulled, err := probeDay19Point(ctx, program, nx, prevY)
			if err != nil {
				return 0, 0, err
			}
			if pulled {
				seedY = prevY
				seedX, err = stepLeftToDay19BeamEdge(ctx, program, nx, seedY)
				if err != nil {
					return 0, 0, err
				}
				moved = true
				break
			}
		}
		if !moved {
			break
		}
	}

	return seedX, seedY, nil
}

func findDay19Square(ctx context.Context, program []int64, size int64) (int64, int64, error) {
	if size <= 0 {
		return 0, 0, fmt.Errorf("y2019 day19: invalid square size %d", size)
	}

	if size == 1 {
		for d := int64(0); d <= day19MaxSeedRadius; d++ {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
			for x := int64(0); x <= d; x++ {
				y := d - x
				pulled, err := probeDay19Point(ctx, program, x, y)
				if err != nil {
					return 0, 0, err
				}
				if pulled {
					return x, y, nil
				}
			}
		}
		return 0, 0, fmt.Errorf("y2019 day19: no tractor beam found within search radius %d", day19MaxSeedRadius)
	}

	minYBottom := size - 1
	x, yBottom, err := findDay19BeamSeed(ctx, program, minYBottom)
	if err != nil {
		return 0, 0, err
	}

	lastFoundX, lastFoundY := x, yBottom
	consecutiveEmpty := 0

	for yBottom <= day19MaxYBottom {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}

		if yBottom > lastFoundY {
			pulled, err := probeDay19Point(ctx, program, x, yBottom)
			if err != nil {
				return 0, 0, err
			}
			if pulled {
				x, err = stepLeftToDay19BeamEdge(ctx, program, x, yBottom)
				if err != nil {
					return 0, 0, err
				}
				lastFoundX, lastFoundY = x, yBottom
				consecutiveEmpty = 0
			} else {
				dy := yBottom - lastFoundY
				slope := int64(1)
				if lastFoundY > 0 && lastFoundX/lastFoundY > slope {
					slope = lastFoundX / lastFoundY
				}
				limit := dy*(2*slope+2) + 20
				if capLimit := 2*slope + 200; limit > capLimit {
					limit = capLimit
				}
				foundRow := false
				for nx := x + 1; nx <= x+limit; nx++ {
					pulled, err := probeDay19Point(ctx, program, nx, yBottom)
					if err != nil {
						return 0, 0, err
					}
					if pulled {
						x = nx
						lastFoundX, lastFoundY = x, yBottom
						consecutiveEmpty = 0
						foundRow = true
						break
					}
				}
				if !foundRow {
					consecutiveEmpty++
					if consecutiveEmpty > day19MaxConsecutiveEmptyRows {
						return 0, 0, fmt.Errorf("y2019 day19: lost tractor beam after y=%d", lastFoundY)
					}
					yBottom++
					continue
				}
			}
		}

		if yBottom >= minYBottom {
			yTop := yBottom - (size - 1)
			topRight, err := probeDay19Point(ctx, program, x+size-1, yTop)
			if err != nil {
				return 0, 0, err
			}
			if topRight {
				topLeft, err := probeDay19Point(ctx, program, x, yTop)
				if err != nil {
					return 0, 0, err
				}
				if topLeft {
					bottomRight, err := probeDay19Point(ctx, program, x+size-1, yBottom)
					if err != nil {
						return 0, 0, err
					}
					if bottomRight {
						return x, yTop, nil
					}
				}
			}
		}

		yBottom++
	}

	return 0, 0, fmt.Errorf("y2019 day19: square of size %d not found up to y=%d", size, day19MaxYBottom)
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day19: %w", err)
	}

	x, y, err := findDay19Square(ctx, program, day19Part2SquareSize)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(x*day19Part2XMultiplier+y, 10), nil
}

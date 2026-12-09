package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day11GridSize        = 300
	day11Part1SquareSize = 3
	day11MaxSerial       = int64(1_000_000_000_000)
)

func init() {
	registry.Register(2018, 11, 1, solveDay11Part1)
	registry.Register(2018, 11, 2, solveDay11Part2)
}

func parseDay11Input(input string) (int64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2018 day11: empty input")
	}

	serial, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2018 day11: invalid serial %q: %w", trimmed, err)
	}

	if serial < 0 || serial > day11MaxSerial {
		return 0, fmt.Errorf("y2018 day11: serial %d out of range [0, %d]", serial, day11MaxSerial)
	}

	return serial, nil
}

func day11PowerLevel(x, y int, serial int64) int {
	rackID := int64(x + 10)
	power := (rackID*int64(y) + serial) * rackID
	hundreds := (power / 100) % 10
	return int(hundreds) - 5
}

func buildDay11PrefixSums(ctx context.Context, serial int64) ([day11GridSize + 1][day11GridSize + 1]int, error) {
	var sat [day11GridSize + 1][day11GridSize + 1]int
	if err := ctx.Err(); err != nil {
		return sat, err
	}

	for y := 1; y <= day11GridSize; y++ {
		if err := ctx.Err(); err != nil {
			return sat, err
		}
		for x := 1; x <= day11GridSize; x++ {
			sat[y][x] = day11PowerLevel(x, y, serial) + sat[y-1][x] + sat[y][x-1] - sat[y-1][x-1]
		}
	}
	return sat, nil
}

func bestDay11Square(sat *[day11GridSize + 1][day11GridSize + 1]int, size int) (bestX, bestY, bestPower int) {
	found := false
	limit := day11GridSize - size + 1
	for y := 1; y <= limit; y++ {
		for x := 1; x <= limit; x++ {
			sum := sat[y+size-1][x+size-1] - sat[y-1][x+size-1] - sat[y+size-1][x-1] + sat[y-1][x-1]
			if !found || sum > bestPower {
				bestX = x
				bestY = y
				bestPower = sum
				found = true
			}
		}
	}
	return bestX, bestY, bestPower
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	serial, err := parseDay11Input(input)
	if err != nil {
		return "", err
	}

	sat, err := buildDay11PrefixSums(ctx, serial)
	if err != nil {
		return "", err
	}

	bestX, bestY, _ := bestDay11Square(&sat, day11Part1SquareSize)
	return fmt.Sprintf("%d,%d", bestX, bestY), nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	serial, err := parseDay11Input(input)
	if err != nil {
		return "", err
	}

	sat, err := buildDay11PrefixSums(ctx, serial)
	if err != nil {
		return "", err
	}

	found := false
	var bestX, bestY, bestSize, bestPower int
	for size := 1; size <= day11GridSize; size++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		x, y, power := bestDay11Square(&sat, size)
		if !found || power > bestPower {
			bestX = x
			bestY = y
			bestSize = size
			bestPower = power
			found = true
		}
	}

	return fmt.Sprintf("%d,%d,%d", bestX, bestY, bestSize), nil
}

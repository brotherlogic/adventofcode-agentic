package y2017

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 3, 1, solveDay03Part1)
	registry.Register(2017, 3, 2, solveDay03Part2)
}

func parseDay03Square(ctx context.Context, input string) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, fmt.Errorf("y2017 day03: empty input")
	}

	val, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2017 day03: invalid integer %q: %w", trimmed, err)
	}
	if val < 1 {
		return 0, fmt.Errorf("y2017 day03: square must be >= 1, got %d", val)
	}

	return val, nil
}

func isqrtUint64(u uint64) uint64 {
	r := uint64(math.Sqrt(float64(u)))
	for (r+1)*(r+1) <= u {
		r++
	}
	for r*r > u {
		r--
	}
	return r
}

func absDiffUint64(a, b uint64) uint64 {
	if a >= b {
		return a - b
	}
	return b - a
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	n, err := parseDay03Square(ctx, input)
	if err != nil {
		return "", err
	}
	if n == 1 {
		return "0", nil
	}

	u := uint64(n)
	ceilSqrt := isqrtUint64(u)
	if ceilSqrt*ceilSqrt < u {
		ceilSqrt++
	}
	odd := ceilSqrt
	if odd%2 == 0 {
		odd++
	}

	ring := (odd - 1) / 2
	prevOdd := odd - 2
	offset := u - prevOdd*prevOdd
	side := 2 * ring
	posOnSide := (offset - 1) % side
	center := ring - 1
	along := absDiffUint64(posOnSide, center)
	dist := ring + along

	return strconv.FormatUint(dist, 10), nil
}

type spiralPoint struct {
	x int
	y int
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	n, err := parseDay03Square(ctx, input)
	if err != nil {
		return "", err
	}

	target := big.NewInt(n)
	grid := map[spiralPoint]*big.Int{
		{x: 0, y: 0}: big.NewInt(1),
	}

	dirs := [4]spiralPoint{
		{x: 1, y: 0},  // right
		{x: 0, y: 1},  // up
		{x: -1, y: 0}, // left
		{x: 0, y: -1}, // down
	}

	x, y := 0, 0
	dirIdx := 0
	stepLen := 1
	stepsInLeg := 0
	legsCompleted := 0

	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		x += dirs[dirIdx].x
		y += dirs[dirIdx].y

		sum := new(big.Int)
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if dx == 0 && dy == 0 {
					continue
				}
				if v, ok := grid[spiralPoint{x: x + dx, y: y + dy}]; ok {
					sum.Add(sum, v)
				}
			}
		}

		if sum.Cmp(target) > 0 {
			return sum.String(), nil
		}

		grid[spiralPoint{x: x, y: y}] = sum

		stepsInLeg++
		if stepsInLeg == stepLen {
			stepsInLeg = 0
			dirIdx = (dirIdx + 1) % 4
			legsCompleted++
			if legsCompleted%2 == 0 {
				stepLen++
			}
		}
	}
}

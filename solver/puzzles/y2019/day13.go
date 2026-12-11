package y2019

import (
	"context"
	"fmt"
	"strconv"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day13TileEmpty  int64 = 0
	day13TileWall   int64 = 1
	day13TileBlock  int64 = 2
	day13TilePaddle int64 = 3
	day13TileBall   int64 = 4
)

func init() {
	registry.Register(2019, 13, 1, solveDay13Part1)
	registry.Register(2019, 13, 2, solveDay13Part2)
}

type day13Point struct {
	x int64
	y int64
}

func runDay13Screen(ctx context.Context, program []int64) (map[day13Point]int64, error) {
	screen := make(map[day13Point]int64)
	var triple [3]int64
	idx := 0

	readInput := func() (int64, error) {
		return 0, fmt.Errorf("y2019 day13: unexpected input request")
	}

	writeOutput := func(val int64) error {
		triple[idx] = val
		idx++
		if idx < 3 {
			return nil
		}

		x, y, tileID := triple[0], triple[1], triple[2]
		idx = 0

		if x == -1 && y == 0 {
			return nil
		}
		if tileID < day13TileEmpty || tileID > day13TileBall {
			return fmt.Errorf("y2019 day13: invalid tile id %d at (%d,%d)", tileID, x, y)
		}

		screen[day13Point{x: x, y: y}] = tileID
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return nil, err
	}
	if idx != 0 {
		return nil, fmt.Errorf("y2019 day13: program halted with incomplete output triple (%d trailing outputs)", idx)
	}

	return screen, nil
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day13: %w", err)
	}

	screen, err := runDay13Screen(ctx, program)
	if err != nil {
		return "", err
	}

	blocks := 0
	for _, tile := range screen {
		if tile == day13TileBlock {
			blocks++
		}
	}

	return strconv.Itoa(blocks), nil
}

func runDay13Game(ctx context.Context, program []int64) (int64, error) {
	if len(program) == 0 {
		return 0, fmt.Errorf("y2019 day13: empty program")
	}

	prog := append([]int64(nil), program...)
	prog[0] = 2

	screen := make(map[day13Point]int64)
	var triple [3]int64
	idx := 0
	var ballX, paddleX int64
	hasBall, hasPaddle := false, false
	var score int64
	hasScore := false

	readInput := func() (int64, error) {
		if !hasBall || !hasPaddle {
			return 0, nil
		}
		if ballX < paddleX {
			return -1, nil
		}
		if ballX > paddleX {
			return 1, nil
		}
		return 0, nil
	}

	writeOutput := func(val int64) error {
		triple[idx] = val
		idx++
		if idx < 3 {
			return nil
		}

		x, y, val3 := triple[0], triple[1], triple[2]
		idx = 0

		if x == -1 && y == 0 {
			score = val3
			hasScore = true
			return nil
		}
		if val3 < day13TileEmpty || val3 > day13TileBall {
			return fmt.Errorf("y2019 day13: invalid tile id %d at (%d,%d)", val3, x, y)
		}

		screen[day13Point{x: x, y: y}] = val3
		if val3 == day13TilePaddle {
			paddleX = x
			hasPaddle = true
		} else if val3 == day13TileBall {
			ballX = x
			hasBall = true
		}
		return nil
	}

	if err := runDay11Intcode(ctx, prog, readInput, writeOutput); err != nil {
		return 0, err
	}
	if idx != 0 {
		return 0, fmt.Errorf("y2019 day13: program halted with incomplete output triple (%d trailing outputs)", idx)
	}

	remainingBlocks := 0
	for _, tile := range screen {
		if tile == day13TileBlock {
			remainingBlocks++
		}
	}
	if remainingBlocks > 0 {
		return 0, fmt.Errorf("y2019 day13: game halted with %d blocks remaining", remainingBlocks)
	}
	if !hasScore {
		return 0, fmt.Errorf("y2019 day13: program halted without reporting a score")
	}

	return score, nil
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day13: %w", err)
	}

	score, err := runDay13Game(ctx, program)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(score, 10), nil
}

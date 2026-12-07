package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06GridSize = 1000

type day06Op uint8

const (
	day06TurnOn day06Op = iota
	day06TurnOff
	day06Toggle
)

type day06Instruction struct {
	op             day06Op
	x1, y1, x2, y2 int
}

func init() {
	registry.Register(2015, 6, 1, solveDay06Part1)
	registry.Register(2015, 6, 2, solveDay06Part2)
}

func parseDay06Coord(raw string) (int, int, error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid coordinate %q", raw)
	}

	x, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid x coordinate %q: %w", parts[0], err)
	}
	y, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid y coordinate %q: %w", parts[1], err)
	}

	if x < 0 || x >= day06GridSize || y < 0 || y >= day06GridSize {
		return 0, 0, fmt.Errorf("coordinate (%d,%d) out of [0,%d) bounds", x, y, day06GridSize)
	}

	return x, y, nil
}

func parseDay06Instruction(lineNum int, line string) (day06Instruction, error) {
	var op day06Op
	var rest string

	switch {
	case strings.HasPrefix(line, "turn on "):
		op = day06TurnOn
		rest = strings.TrimPrefix(line, "turn on ")
	case strings.HasPrefix(line, "turn off "):
		op = day06TurnOff
		rest = strings.TrimPrefix(line, "turn off ")
	case strings.HasPrefix(line, "toggle "):
		op = day06Toggle
		rest = strings.TrimPrefix(line, "toggle ")
	default:
		return day06Instruction{}, fmt.Errorf("y2015 day06: line %d: unknown instruction %q", lineNum, line)
	}

	fields := strings.Fields(rest)
	if len(fields) != 3 || fields[1] != "through" {
		return day06Instruction{}, fmt.Errorf("y2015 day06: line %d: invalid instruction syntax %q", lineNum, line)
	}

	x1, y1, err := parseDay06Coord(fields[0])
	if err != nil {
		return day06Instruction{}, fmt.Errorf("y2015 day06: line %d: %w", lineNum, err)
	}
	x2, y2, err := parseDay06Coord(fields[2])
	if err != nil {
		return day06Instruction{}, fmt.Errorf("y2015 day06: line %d: %w", lineNum, err)
	}

	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}

	return day06Instruction{op: op, x1: x1, y1: y1, x2: x2, y2: y2}, nil
}

func runDay06Instructions(ctx context.Context, input string, apply func(day06Instruction)) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		inst, err := parseDay06Instruction(i+1, line)
		if err != nil {
			return err
		}

		apply(inst)
	}

	return nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	grid := make([]uint8, day06GridSize*day06GridSize)
	err := runDay06Instructions(ctx, input, func(inst day06Instruction) {
		for y := inst.y1; y <= inst.y2; y++ {
			row := y * day06GridSize
			for x := inst.x1; x <= inst.x2; x++ {
				switch inst.op {
				case day06TurnOn:
					grid[row+x] = 1
				case day06TurnOff:
					grid[row+x] = 0
				case day06Toggle:
					grid[row+x] ^= 1
				}
			}
		}
	})
	if err != nil {
		return "", err
	}

	lit := 0
	for _, v := range grid {
		if v != 0 {
			lit++
		}
	}

	return strconv.Itoa(lit), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	grid := make([]int64, day06GridSize*day06GridSize)
	err := runDay06Instructions(ctx, input, func(inst day06Instruction) {
		for y := inst.y1; y <= inst.y2; y++ {
			row := y * day06GridSize
			for x := inst.x1; x <= inst.x2; x++ {
				switch inst.op {
				case day06TurnOn:
					grid[row+x]++
				case day06TurnOff:
					if grid[row+x] > 0 {
						grid[row+x]--
					}
				case day06Toggle:
					grid[row+x] += 2
				}
			}
		}
	})
	if err != nil {
		return "", err
	}

	var total int64
	for _, v := range grid {
		total += v
	}

	return strconv.FormatInt(total, 10), nil
}

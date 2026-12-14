package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 18, 1, solveDay18Part1)
	registry.Register(2023, 18, 2, solveDay18Part2)
}

type day18Step struct {
	dir  byte
	dist int64
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	return solveDay18WithParser(ctx, input, parseDay18Part1)
}

func solveDay18Part2(ctx context.Context, input string) (string, error) {
	return solveDay18WithParser(ctx, input, parseDay18Part2)
}

func solveDay18WithParser(ctx context.Context, input string, parser func(context.Context, string) ([]day18Step, error)) (string, error) {
	steps, err := parser(ctx, input)
	if err != nil {
		return "", err
	}

	area, err := digLagoonAreaDay18(ctx, steps)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(area, 10), nil
}

func parseDay18Part1(ctx context.Context, input string) ([]day18Step, error) {
	return parseDay18Lines(ctx, input, func(fields []string, lineNum int) (day18Step, error) {
		if len(fields[0]) != 1 {
			return day18Step{}, fmt.Errorf("y2023 day18: invalid direction %q on line %d",
				fields[0], lineNum)
		}
		dir := fields[0][0]
		switch dir {
		case 'U', 'D', 'L', 'R':
		default:
			return day18Step{}, fmt.Errorf("y2023 day18: unknown direction %q on line %d",
				fields[0], lineNum)
		}

		dist, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || dist <= 0 {
			return day18Step{}, fmt.Errorf("y2023 day18: invalid distance %q on line %d",
				fields[1], lineNum)
		}

		if !isValidDay18Color(fields[2]) {
			return day18Step{}, fmt.Errorf("y2023 day18: invalid color code %q on line %d",
				fields[2], lineNum)
		}

		return day18Step{dir: dir, dist: dist}, nil
	})
}

func parseDay18Part2(ctx context.Context, input string) ([]day18Step, error) {
	return parseDay18Lines(ctx, input, func(fields []string, lineNum int) (day18Step, error) {
		color := fields[2]
		if !isValidDay18Color(color) {
			return day18Step{}, fmt.Errorf("y2023 day18: invalid color code %q on line %d",
				color, lineNum)
		}

		dist, err := strconv.ParseInt(color[2:7], 16, 64)
		if err != nil || dist <= 0 {
			return day18Step{}, fmt.Errorf("y2023 day18: invalid hex distance in %q on line %d",
				color, lineNum)
		}

		var dir byte
		switch color[7] {
		case '0':
			dir = 'R'
		case '1':
			dir = 'D'
		case '2':
			dir = 'L'
		case '3':
			dir = 'U'
		default:
			return day18Step{}, fmt.Errorf("y2023 day18: invalid hex direction %q in %q on line %d",
				color[7], color, lineNum)
		}

		return day18Step{dir: dir, dist: dist}, nil
	})
}

func parseDay18Lines(ctx context.Context, input string, parseStep func([]string, int) (day18Step, error)) ([]day18Step, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	steps := make([]day18Step, 0, len(rawLines))

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("y2023 day18: invalid dig plan line %d (got %d fields, want 3)",
				len(steps)+1, len(fields))
		}

		step, err := parseStep(fields, len(steps)+1)
		if err != nil {
			return nil, err
		}
		steps = append(steps, step)
	}

	if len(steps) == 0 {
		return nil, fmt.Errorf("y2023 day18: empty input")
	}

	return steps, nil
}

func isValidDay18Color(s string) bool {
	if len(s) != 9 || s[0] != '(' || s[1] != '#' || s[8] != ')' {
		return false
	}
	for i := 2; i < 8; i++ {
		c := s[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}

// digLagoonAreaDay18 computes the total cubic meters of lava (trench boundary
// plus interior) using the Shoelace formula and Pick's theorem:
// total = interior + boundary = (2*Area + perimeter)/2 + 1.
func digLagoonAreaDay18(ctx context.Context, steps []day18Step) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	var x, y int64
	var twiceArea int64
	var perimeter int64

	for i, step := range steps {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		nx, ny := x, y
		switch step.dir {
		case 'R':
			nx += step.dist
		case 'L':
			nx -= step.dist
		case 'D':
			ny += step.dist
		case 'U':
			ny -= step.dist
		}

		twiceArea += x*(ny-y) - (nx-x)*y
		perimeter += step.dist
		x, y = nx, ny
	}

	if x != 0 || y != 0 {
		return 0, fmt.Errorf("y2023 day18: dig plan does not form a closed loop (ended at (%d,%d))", x, y)
	}

	if twiceArea < 0 {
		twiceArea = -twiceArea
	}

	return twiceArea/2 + perimeter/2 + 1, nil
}

package y2016

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 2, 1, solveDay02Part1)
	registry.Register(2016, 2, 2, solveDay02Part2)
}

func parseDay02Lines(input string) ([]string, error) {
	rawLines := strings.Split(input, "\n")
	lines := make([]string, 0, len(rawLines))

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		for j := 0; j < len(line); j++ {
			switch line[j] {
			case 'U', 'D', 'L', 'R':
			default:
				return nil, fmt.Errorf("y2016 day02: line %d has invalid direction %q", i+1, line[j])
			}
		}
		lines = append(lines, line)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("y2016 day02: empty input")
	}

	return lines, nil
}

func solveDay02Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines, err := parseDay02Lines(input)
	if err != nil {
		return "", err
	}

	row, col := 1, 1
	var b strings.Builder
	b.Grow(len(lines))

	for _, line := range lines {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for i := 0; i < len(line); i++ {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			switch line[i] {
			case 'U':
				if row > 0 {
					row--
				}
			case 'D':
				if row < 2 {
					row++
				}
			case 'L':
				if col > 0 {
					col--
				}
			case 'R':
				if col < 2 {
					col++
				}
			}
		}
		b.WriteByte(byte('1' + row*3 + col))
	}

	return b.String(), nil
}

var day02Part2Keypad = [5][5]byte{
	{0, 0, '1', 0, 0},
	{0, '2', '3', '4', 0},
	{'5', '6', '7', '8', '9'},
	{0, 'A', 'B', 'C', 0},
	{0, 0, 'D', 0, 0},
}

func solveDay02Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines, err := parseDay02Lines(input)
	if err != nil {
		return "", err
	}

	row, col := 2, 0
	var b strings.Builder
	b.Grow(len(lines))

	for _, line := range lines {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for i := 0; i < len(line); i++ {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			nr, nc := row, col
			switch line[i] {
			case 'U':
				nr--
			case 'D':
				nr++
			case 'L':
				nc--
			case 'R':
				nc++
			}
			if nr >= 0 && nr < 5 && nc >= 0 && nc < 5 && day02Part2Keypad[nr][nc] != 0 {
				row, col = nr, nc
			}
		}
		b.WriteByte(day02Part2Keypad[row][col])
	}

	return b.String(), nil
}

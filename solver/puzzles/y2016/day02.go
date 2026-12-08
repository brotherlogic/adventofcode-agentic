package y2016

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 2, 1, solveDay02Part1)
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

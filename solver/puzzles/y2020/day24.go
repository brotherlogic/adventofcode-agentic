package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 24, 1, solveDay24Part1)
}

type day24Hex struct {
	q int
	r int
}

func parseDay24Tile(line string) (day24Hex, error) {
	var pos day24Hex
	for i := 0; i < len(line); {
		switch line[i] {
		case 'e':
			pos.q++
			i++
		case 'w':
			pos.q--
			i++
		case 'n':
			if i+1 >= len(line) {
				return day24Hex{}, fmt.Errorf("truncated direction %q at index %d", line[i:], i)
			}
			switch line[i+1] {
			case 'e':
				pos.q++
				pos.r--
			case 'w':
				pos.r--
			default:
				return day24Hex{}, fmt.Errorf("invalid direction %q at index %d", line[i:i+2], i)
			}
			i += 2
		case 's':
			if i+1 >= len(line) {
				return day24Hex{}, fmt.Errorf("truncated direction %q at index %d", line[i:], i)
			}
			switch line[i+1] {
			case 'e':
				pos.r++
			case 'w':
				pos.q--
				pos.r++
			default:
				return day24Hex{}, fmt.Errorf("invalid direction %q at index %d", line[i:i+2], i)
			}
			i += 2
		default:
			return day24Hex{}, fmt.Errorf("invalid direction byte %q at index %d", line[i], i)
		}
	}
	return pos, nil
}

func parseDay24BlackTiles(ctx context.Context, input string) (map[day24Hex]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	black := make(map[day24Hex]struct{})
	nonEmpty := 0
	lines := strings.Split(input, "\n")
	for idx, raw := range lines {
		if idx&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		nonEmpty++

		pos, err := parseDay24Tile(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", idx+1, err)
		}
		if _, exists := black[pos]; exists {
			delete(black, pos)
		} else {
			black[pos] = struct{}{}
		}
	}

	if nonEmpty == 0 {
		return nil, fmt.Errorf("empty tile instruction list")
	}

	return black, nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	black, err := parseDay24BlackTiles(ctx, input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(black)), nil
}

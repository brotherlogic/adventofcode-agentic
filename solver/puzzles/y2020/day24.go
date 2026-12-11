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
	registry.Register(2020, 24, 2, solveDay24Part2)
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

var day24Neighbors = [6]day24Hex{
	{q: 1, r: 0},
	{q: -1, r: 0},
	{q: 1, r: -1},
	{q: 0, r: -1},
	{q: 0, r: 1},
	{q: -1, r: 1},
}

func simulateDay24(ctx context.Context, initial map[day24Hex]struct{}, days int) (map[day24Hex]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	black := make(map[day24Hex]struct{}, len(initial))
	for tile := range initial {
		black[tile] = struct{}{}
	}

	for day := 0; day < days; day++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(black) == 0 {
			return black, nil
		}

		neighborCounts := make(map[day24Hex]int, len(black)*4)
		for tile := range black {
			for _, d := range day24Neighbors {
				neighbor := day24Hex{q: tile.q + d.q, r: tile.r + d.r}
				neighborCounts[neighbor]++
			}
		}

		next := make(map[day24Hex]struct{}, len(black))
		for tile, count := range neighborCounts {
			if count == 2 {
				next[tile] = struct{}{}
			} else if count == 1 {
				if _, ok := black[tile]; ok {
					next[tile] = struct{}{}
				}
			}
		}
		black = next
	}

	return black, nil
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	black, err := parseDay24BlackTiles(ctx, input)
	if err != nil {
		return "", err
	}
	finalBlack, err := simulateDay24(ctx, black, 100)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(finalBlack)), nil
}

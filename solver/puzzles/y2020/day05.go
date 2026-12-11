package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 5, 1, solveDay05Part1)
	registry.Register(2020, 5, 2, solveDay05Part2)
}

func decodeDay05Seat(pass string) (row, col, seatID int, err error) {
	if len(pass) != 10 {
		return 0, 0, 0, fmt.Errorf("invalid boarding pass length %d (want 10)", len(pass))
	}

	for i := 0; i < 7; i++ {
		switch pass[i] {
		case 'F':
			row <<= 1
		case 'B':
			row = (row << 1) | 1
		default:
			return 0, 0, 0, fmt.Errorf("invalid row character %q at index %d", pass[i], i)
		}
	}

	for i := 7; i < 10; i++ {
		switch pass[i] {
		case 'L':
			col <<= 1
		case 'R':
			col = (col << 1) | 1
		default:
			return 0, 0, 0, fmt.Errorf("invalid column character %q at index %d", pass[i], i)
		}
	}

	seatID = row*8 + col
	return row, col, seatID, nil
}

func parseDay05SeatIDs(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	var seatIDs []int

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		_, _, seatID, err := decodeDay05Seat(line)
		if err != nil {
			return nil, fmt.Errorf("y2020 day05: line %d: %w", i+1, err)
		}
		seatIDs = append(seatIDs, seatID)
	}

	if len(seatIDs) == 0 {
		return nil, fmt.Errorf("y2020 day05: empty input")
	}

	return seatIDs, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	ids, err := parseDay05SeatIDs(ctx, input)
	if err != nil {
		return "", err
	}

	maxID := ids[0]
	for i, id := range ids[1:] {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if id > maxID {
			maxID = id
		}
	}

	return strconv.Itoa(maxID), nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	ids, err := parseDay05SeatIDs(ctx, input)
	if err != nil {
		return "", err
	}

	var seen [1024]bool
	for i, id := range ids {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		seen[id] = true
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	found := -1
	for id := 1; id < len(seen)-1; id++ {
		if !seen[id] && seen[id-1] && seen[id+1] {
			if found != -1 {
				return "", fmt.Errorf("y2020 day05: multiple missing seats found (%d and %d)", found, id)
			}
			found = id
		}
	}

	if found == -1 {
		return "", fmt.Errorf("y2020 day05: no missing seat found")
	}

	return strconv.Itoa(found), nil
}

package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 13, 1, solveDay13Part1)
}

type day13Bus struct {
	id     int64
	offset int64
}

type day13Schedule struct {
	earliest int64
	buses    []day13Bus
}

func parseDay13Input(ctx context.Context, input string) (day13Schedule, error) {
	if err := ctx.Err(); err != nil {
		return day13Schedule{}, err
	}

	rawLines := strings.Split(input, "\n")
	nonEmpty := make([]string, 0, 2)
	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day13Schedule{}, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		nonEmpty = append(nonEmpty, line)
	}

	if len(nonEmpty) != 2 {
		return day13Schedule{}, fmt.Errorf("y2020 day13: expected 2 non-empty lines, got %d", len(nonEmpty))
	}

	earliest, err := strconv.ParseInt(nonEmpty[0], 10, 64)
	if err != nil {
		return day13Schedule{}, fmt.Errorf("y2020 day13: invalid earliest timestamp %q: %w", nonEmpty[0], err)
	}
	if earliest < 0 {
		return day13Schedule{}, fmt.Errorf("y2020 day13: negative earliest timestamp %d", earliest)
	}

	tokens := strings.Split(nonEmpty[1], ",")
	buses := make([]day13Bus, 0, len(tokens))
	for i, rawTok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day13Schedule{}, err
			}
		}

		tok := strings.TrimSpace(rawTok)
		if tok == "" {
			return day13Schedule{}, fmt.Errorf("y2020 day13: empty bus token at index %d", i)
		}
		if tok == "x" {
			continue
		}

		id, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return day13Schedule{}, fmt.Errorf("y2020 day13: invalid bus id %q at index %d: %w", tok, i, err)
		}
		if id <= 0 {
			return day13Schedule{}, fmt.Errorf("y2020 day13: bus id must be positive, got %d", id)
		}

		buses = append(buses, day13Bus{
			id:     id,
			offset: int64(i),
		})
	}

	if len(buses) == 0 {
		return day13Schedule{}, fmt.Errorf("y2020 day13: no active buses in schedule")
	}

	return day13Schedule{
		earliest: earliest,
		buses:    buses,
	}, nil
}

func findEarliestBusProduct(ctx context.Context, sched day13Schedule) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(sched.buses) == 0 {
		return 0, fmt.Errorf("y2020 day13: no active buses in schedule")
	}

	var bestID int64
	var bestWait int64
	for i, bus := range sched.buses {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		rem := sched.earliest % bus.id
		var wait int64
		if rem != 0 {
			wait = bus.id - rem
		}

		if i == 0 || wait < bestWait {
			bestID = bus.id
			bestWait = wait
		}
	}

	return bestID * bestWait, nil
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	sched, err := parseDay13Input(ctx, input)
	if err != nil {
		return "", err
	}

	ans, err := findEarliestBusProduct(ctx, sched)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(ans, 10), nil
}

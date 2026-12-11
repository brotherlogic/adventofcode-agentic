package y2020

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 13, 1, solveDay13Part1)
	registry.Register(2020, 13, 2, solveDay13Part2)
}

type day13Bus struct {
	id     int64
	offset int64
}

type day13Schedule struct {
	earliest int64
	buses    []day13Bus
}

func collectDay13NonEmptyLines(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	nonEmpty := make([]string, 0, 2)
	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		nonEmpty = append(nonEmpty, line)
	}

	return nonEmpty, nil
}

func parseDay13BusLine(ctx context.Context, line string) ([]day13Bus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tokens := strings.Split(line, ",")
	buses := make([]day13Bus, 0, len(tokens))
	for i, rawTok := range tokens {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		tok := strings.TrimSpace(rawTok)
		if tok == "" {
			return nil, fmt.Errorf("y2020 day13: empty bus token at index %d", i)
		}
		if tok == "x" {
			continue
		}

		id, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2020 day13: invalid bus id %q at index %d: %w", tok, i, err)
		}
		if id <= 0 {
			return nil, fmt.Errorf("y2020 day13: bus id must be positive, got %d", id)
		}

		buses = append(buses, day13Bus{
			id:     id,
			offset: int64(i),
		})
	}

	if len(buses) == 0 {
		return nil, fmt.Errorf("y2020 day13: no active buses in schedule")
	}

	return buses, nil
}

func parseDay13Input(ctx context.Context, input string) (day13Schedule, error) {
	nonEmpty, err := collectDay13NonEmptyLines(ctx, input)
	if err != nil {
		return day13Schedule{}, err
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

	buses, err := parseDay13BusLine(ctx, nonEmpty[1])
	if err != nil {
		return day13Schedule{}, err
	}

	return day13Schedule{
		earliest: earliest,
		buses:    buses,
	}, nil
}

func parseDay13Part2Input(ctx context.Context, input string) ([]day13Bus, error) {
	nonEmpty, err := collectDay13NonEmptyLines(ctx, input)
	if err != nil {
		return nil, err
	}

	if len(nonEmpty) == 0 || len(nonEmpty) > 2 {
		return nil, fmt.Errorf("y2020 day13: expected 1 or 2 non-empty lines, got %d", len(nonEmpty))
	}

	return parseDay13BusLine(ctx, nonEmpty[len(nonEmpty)-1])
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

func findEarliestSequentialTimestamp(ctx context.Context, buses []day13Bus) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(buses) == 0 {
		return nil, fmt.Errorf("y2020 day13: no active buses in schedule")
	}

	rem := big.NewInt(0)
	mod := big.NewInt(1)
	g := new(big.Int)
	x := new(big.Int)
	y := new(big.Int)
	divRem := new(big.Int)

	for i, bus := range buses {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		m2 := big.NewInt(bus.id)
		r2 := new(big.Int).Mod(big.NewInt(-bus.offset), m2)

		g.GCD(x, y, mod, m2)
		diff := new(big.Int).Sub(r2, rem)
		diffDivG, _ := new(big.Int).QuoRem(diff, g, divRem)
		if divRem.Sign() != 0 {
			return nil, fmt.Errorf("y2020 day13: incompatible bus schedule at bus %d (offset %d)", bus.id, bus.offset)
		}

		m2DivG := new(big.Int).Quo(m2, g)
		k := new(big.Int).Mul(diffDivG, x)
		k.Mod(k, m2DivG)

		rem.Add(rem, new(big.Int).Mul(k, mod))
		mod.Mul(mod, m2DivG)
		rem.Mod(rem, mod)
	}

	return rem, nil
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	buses, err := parseDay13Part2Input(ctx, input)
	if err != nil {
		return "", err
	}

	ans, err := findEarliestSequentialTimestamp(ctx, buses)
	if err != nil {
		return "", err
	}

	return ans.String(), nil
}

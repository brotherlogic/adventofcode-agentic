package y2019

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14Part2OreLimit int64 = 1_000_000_000_000

var errDay14Overflow = errors.New("y2019 day14: integer overflow")

func init() {
	registry.Register(2019, 14, 1, solveDay14Part1)
	registry.Register(2019, 14, 2, solveDay14Part2)
}

type day14Chemical struct {
	name string
	qty  int64
}

type day14Reaction struct {
	output day14Chemical
	inputs []day14Chemical
}

func parseDay14Chemical(raw string) (day14Chemical, error) {
	fields := strings.Fields(raw)
	if len(fields) != 2 {
		return day14Chemical{}, fmt.Errorf("y2019 day14: invalid chemical %q", strings.TrimSpace(raw))
	}

	qty, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return day14Chemical{}, fmt.Errorf("y2019 day14: invalid quantity %q: %w", fields[0], err)
	}
	if qty <= 0 {
		return day14Chemical{}, fmt.Errorf("y2019 day14: quantity must be positive, got %d", qty)
	}

	return day14Chemical{
		name: fields[1],
		qty:  qty,
	}, nil
}

func parseDay14Reactions(input string) (map[string]day14Reaction, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	reactions := make(map[string]day14Reaction)
	for i, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		lhs, rhs, ok := strings.Cut(line, "=>")
		if !ok || strings.Contains(rhs, "=>") {
			return nil, fmt.Errorf("y2019 day14: line %d invalid reaction syntax %q", i+1, line)
		}

		output, err := parseDay14Chemical(rhs)
		if err != nil {
			return nil, fmt.Errorf("line %d output: %w", i+1, err)
		}
		if output.name == "ORE" {
			return nil, fmt.Errorf("y2019 day14: line %d cannot produce ORE", i+1)
		}
		if _, exists := reactions[output.name]; exists {
			return nil, fmt.Errorf("y2019 day14: duplicate reaction for %q", output.name)
		}

		rawInputs := strings.Split(lhs, ",")
		inputs := make([]day14Chemical, 0, len(rawInputs))
		for _, rawIn := range rawInputs {
			chem, err := parseDay14Chemical(rawIn)
			if err != nil {
				return nil, fmt.Errorf("line %d input: %w", i+1, err)
			}
			inputs = append(inputs, chem)
		}
		if len(inputs) == 0 {
			return nil, fmt.Errorf("y2019 day14: line %d has no inputs", i+1)
		}

		reactions[output.name] = day14Reaction{
			output: output,
			inputs: inputs,
		}
	}

	if len(reactions) == 0 {
		return nil, fmt.Errorf("y2019 day14: empty reaction list")
	}

	return reactions, nil
}

// day14OreRequired computes the minimum ORE required to produce fuelAmount units
// of FUEL using Kahn's topological demand propagation over the reachable subgraph.
func day14OreRequired(ctx context.Context, reactions map[string]day14Reaction, fuelAmount int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if fuelAmount < 0 {
		return 0, fmt.Errorf("y2019 day14: fuel amount must be non-negative, got %d", fuelAmount)
	}
	if _, ok := reactions["FUEL"]; !ok {
		return 0, fmt.Errorf("y2019 day14: missing reaction for FUEL")
	}
	if fuelAmount == 0 {
		return 0, nil
	}

	// Pass 1: discover all chemicals reachable from FUEL and compute their in-degrees.
	reachable := map[string]bool{"FUEL": true}
	inDegree := make(map[string]int)
	bfs := []string{"FUEL"}

	for len(bfs) > 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		u := bfs[0]
		bfs = bfs[1:]

		rxn, ok := reactions[u]
		if !ok {
			return 0, fmt.Errorf("y2019 day14: missing reaction for %q", u)
		}

		for _, ing := range rxn.inputs {
			inDegree[ing.name]++
			if ing.name != "ORE" && !reachable[ing.name] {
				reachable[ing.name] = true
				bfs = append(bfs, ing.name)
			}
		}
	}

	// Pass 2: propagate integer-multiple reaction demands in topological order.
	needed := map[string]int64{"FUEL": fuelAmount}
	queue := make([]string, 0, len(reachable))
	if inDegree["FUEL"] == 0 {
		queue = append(queue, "FUEL")
	}

	processed := 0
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		u := queue[0]
		queue = queue[1:]
		processed++

		rxn := reactions[u]
		amt := needed[u]
		runs := amt / rxn.output.qty
		if amt%rxn.output.qty != 0 {
			runs++
		}

		for _, ing := range rxn.inputs {
			if runs > math.MaxInt64/ing.qty {
				return 0, fmt.Errorf("%w computing requirement for %q", errDay14Overflow, ing.name)
			}
			req := runs * ing.qty
			if needed[ing.name] > math.MaxInt64-req {
				return 0, fmt.Errorf("%w accumulating requirement for %q", errDay14Overflow, ing.name)
			}
			needed[ing.name] += req

			inDegree[ing.name]--
			if inDegree[ing.name] == 0 && ing.name != "ORE" {
				queue = append(queue, ing.name)
			}
		}
	}

	if processed != len(reachable) {
		return 0, fmt.Errorf("y2019 day14: cycle detected in reaction graph")
	}

	return needed["ORE"], nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	reactions, err := parseDay14Reactions(input)
	if err != nil {
		return "", err
	}
	ore, err := day14OreRequired(ctx, reactions, 1)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(ore, 10), nil
}

// day14MaxFuel finds the maximum integer FUEL producible within oreLimit ORE
// via exponential bracketing followed by binary search over monotonic demand.
func day14MaxFuel(ctx context.Context, reactions map[string]day14Reaction, oreLimit int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if oreLimit < 0 {
		return 0, fmt.Errorf("y2019 day14: ore limit must be non-negative, got %d", oreLimit)
	}

	oreForOne, err := day14OreRequired(ctx, reactions, 1)
	if err != nil {
		return 0, err
	}
	if oreForOne <= 0 {
		return 0, fmt.Errorf("y2019 day14: expected positive ore for 1 fuel, got %d", oreForOne)
	}
	if oreLimit == 0 || oreForOne > oreLimit {
		return 0, nil
	}

	lo := int64(1)
	hi := oreLimit / oreForOne
	if hi <= lo {
		hi = 2
	}

	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		ore, err := day14OreRequired(ctx, reactions, hi)
		if err != nil {
			if errors.Is(err, errDay14Overflow) {
				break
			}
			return 0, err
		}
		if ore > oreLimit {
			break
		}
		lo = hi
		if hi == math.MaxInt64 {
			return 0, fmt.Errorf("%w: max fuel exceeds int64 capacity", errDay14Overflow)
		}
		if hi > math.MaxInt64/2 {
			hi = math.MaxInt64
		} else {
			hi *= 2
		}
	}

	for lo+1 < hi {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		mid := lo + (hi-lo)/2
		ore, err := day14OreRequired(ctx, reactions, mid)
		if err != nil {
			if errors.Is(err, errDay14Overflow) {
				hi = mid
				continue
			}
			return 0, err
		}
		if ore <= oreLimit {
			lo = mid
		} else {
			hi = mid
		}
	}

	return lo, nil
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	reactions, err := parseDay14Reactions(input)
	if err != nil {
		return "", err
	}
	fuel, err := day14MaxFuel(ctx, reactions, day14Part2OreLimit)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(fuel, 10), nil
}

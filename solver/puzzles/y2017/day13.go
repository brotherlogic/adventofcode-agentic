package y2017

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 13, 1, solveDay13Part1)
	registry.Register(2017, 13, 2, solveDay13Part2)
}

type firewallLayer struct {
	depth     int64
	scanRange int64
}

func parseDay13Layers(ctx context.Context, input string) ([]firewallLayer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	seen := make(map[int64]struct{})
	lines := strings.Split(input, "\n")
	layers := make([]firewallLayer, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2017 day13: malformed line %d: expected ':' separator", i+1)
		}

		depthStr := strings.TrimSpace(parts[0])
		if depthStr == "" {
			return nil, fmt.Errorf("y2017 day13: missing depth on line %d", i+1)
		}
		depth, err := strconv.ParseInt(depthStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2017 day13: invalid depth %q on line %d: %w", depthStr, i+1, err)
		}
		if depth < 0 {
			return nil, fmt.Errorf("y2017 day13: negative depth %d on line %d", depth, i+1)
		}

		rangeStr := strings.TrimSpace(parts[1])
		if rangeStr == "" {
			return nil, fmt.Errorf("y2017 day13: missing range on line %d", i+1)
		}
		scanRange, err := strconv.ParseInt(rangeStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2017 day13: invalid range %q on line %d: %w", rangeStr, i+1, err)
		}
		if scanRange <= 0 {
			return nil, fmt.Errorf("y2017 day13: non-positive range %d on line %d", scanRange, i+1)
		}

		if _, dup := seen[depth]; dup {
			return nil, fmt.Errorf("y2017 day13: duplicate depth %d on line %d", depth, i+1)
		}
		seen[depth] = struct{}{}

		layers = append(layers, firewallLayer{depth: depth, scanRange: scanRange})
	}

	if len(layers) == 0 {
		return nil, fmt.Errorf("y2017 day13: empty input")
	}

	return layers, nil
}

func layerCaught(depth, scanRange, delay int64) bool {
	if scanRange == 1 {
		return true
	}
	period := 2 * (scanRange - 1)
	return (depth+delay)%period == 0
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	layers, err := parseDay13Layers(ctx, input)
	if err != nil {
		return "", err
	}

	var severity int64
	for i, layer := range layers {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if layerCaught(layer.depth, layer.scanRange, 0) {
			severity += layer.depth * layer.scanRange
		}
	}

	return strconv.FormatInt(severity, 10), nil
}

type delayConstraint struct {
	period    int64
	forbidden int64
}

func gcdInt64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// lcmInt64 returns (lcm(a, b), true) or (0, false) if it overflows int64.
func lcmInt64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	g := gcdInt64(a, b)
	q := a / g
	if q > math.MaxInt64/b {
		return 0, false
	}
	return q * b, true
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	layers, err := parseDay13Layers(ctx, input)
	if err != nil {
		return "", err
	}

	constraints := make([]delayConstraint, 0, len(layers))
	for _, layer := range layers {
		if layer.scanRange == 1 {
			return "", fmt.Errorf("y2017 day13: no safe delay exists (layer at depth %d has range 1)", layer.depth)
		}
		if layer.scanRange > math.MaxInt64/2+1 {
			return "", fmt.Errorf("y2017 day13: range %d at depth %d overflows scanner period", layer.scanRange, layer.depth)
		}
		period := 2 * (layer.scanRange - 1)
		forbidden := (period - (layer.depth % period)) % period
		constraints = append(constraints, delayConstraint{
			period:    period,
			forbidden: forbidden,
		})
	}

	slices.SortFunc(constraints, func(a, b delayConstraint) int {
		if c := cmp.Compare(a.period, b.period); c != 0 {
			return c
		}
		return cmp.Compare(a.forbidden, b.forbidden)
	})
	constraints = slices.Compact(constraints)

	cycleBound := int64(1)
	hasCycleBound := true
	var prevPeriod, periodCount int64
	for _, c := range constraints {
		if c.period != prevPeriod {
			prevPeriod = c.period
			periodCount = 1
			if hasCycleBound {
				cycleBound, hasCycleBound = lcmInt64(cycleBound, c.period)
			}
		} else {
			periodCount++
		}
		if periodCount == c.period {
			return "", fmt.Errorf("y2017 day13: no safe delay exists")
		}
	}

	for delay := int64(0); ; delay++ {
		if delay&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if hasCycleBound && delay >= cycleBound {
			return "", fmt.Errorf("y2017 day13: no safe delay exists")
		}

		caught := false
		for _, c := range constraints {
			if delay%c.period == c.forbidden {
				caught = true
				break
			}
		}
		if !caught {
			return strconv.FormatInt(delay, 10), nil
		}
		if delay == math.MaxInt64 {
			return "", fmt.Errorf("y2017 day13: no safe delay found within int64 range")
		}
	}
}

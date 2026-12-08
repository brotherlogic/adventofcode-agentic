package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 13, 1, solveDay13Part1)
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

package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day08DefaultWidth  = 25
	day08DefaultHeight = 6
)

func init() {
	registry.Register(2019, 8, 1, solveDay08Part1)
}

func parseDay08Layers(input string, width, height int) ([]string, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("y2019 day08: dimensions must be positive, got %dx%d", width, height)
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day08: empty input")
	}

	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < '0' || trimmed[i] > '9' {
			return nil, fmt.Errorf("y2019 day08: invalid pixel byte %q at index %d", trimmed[i], i)
		}
	}

	layerSize := width * height
	if len(trimmed)%layerSize != 0 {
		return nil, fmt.Errorf("y2019 day08: input length %d is not a multiple of layer size %d (%dx%d)", len(trimmed), layerSize, width, height)
	}

	numLayers := len(trimmed) / layerSize
	layers := make([]string, numLayers)
	for i := 0; i < numLayers; i++ {
		start := i * layerSize
		layers[i] = trimmed[start : start+layerSize]
	}

	return layers, nil
}

func solveDay08Part1WithDimensions(ctx context.Context, input string, width, height int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	layers, err := parseDay08Layers(input, width, height)
	if err != nil {
		return "", err
	}

	minZeros := width*height + 1
	bestProduct := 0

	for i, layer := range layers {
		if i&63 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		zeros, ones, twos := 0, 0, 0
		for j := 0; j < len(layer); j++ {
			switch layer[j] {
			case '0':
				zeros++
			case '1':
				ones++
			case '2':
				twos++
			}
		}

		if zeros < minZeros {
			minZeros = zeros
			bestProduct = ones * twos
		}
	}

	return strconv.Itoa(bestProduct), nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	return solveDay08Part1WithDimensions(ctx, input, day08DefaultWidth, day08DefaultHeight)
}

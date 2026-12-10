package y2018

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day22GeoXMult   int64 = 16807
	day22GeoYMult   int64 = 48271
	day22ErosionMod int64 = 20183
)

func init() {
	registry.Register(2018, 22, 1, solveDay22Part1)
}

type day22Config struct {
	depth   int
	targetX int
	targetY int
}

func parseDay22Input(input string) (day22Config, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var cfg day22Config
	hasDepth := false
	hasTarget := false

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "depth:"):
			if hasDepth {
				return day22Config{}, fmt.Errorf("y2018 day22: duplicate depth on line %d", i+1)
			}
			valStr := strings.TrimSpace(strings.TrimPrefix(line, "depth:"))
			depth, err := strconv.Atoi(valStr)
			if err != nil || depth < 0 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid depth %q on line %d", valStr, i+1)
			}
			cfg.depth = depth
			hasDepth = true

		case strings.HasPrefix(line, "target:"):
			if hasTarget {
				return day22Config{}, fmt.Errorf("y2018 day22: duplicate target on line %d", i+1)
			}
			coordStr := strings.TrimSpace(strings.TrimPrefix(line, "target:"))
			parts := strings.Split(coordStr, ",")
			if len(parts) != 2 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid target %q on line %d", coordStr, i+1)
			}
			xStr := strings.TrimSpace(parts[0])
			yStr := strings.TrimSpace(parts[1])
			x, errX := strconv.Atoi(xStr)
			y, errY := strconv.Atoi(yStr)
			if errX != nil || errY != nil || x < 0 || y < 0 {
				return day22Config{}, fmt.Errorf("y2018 day22: invalid target coordinates %q on line %d", coordStr, i+1)
			}
			cfg.targetX = x
			cfg.targetY = y
			hasTarget = true

		default:
			return day22Config{}, fmt.Errorf("y2018 day22: unexpected line %d: %q", i+1, line)
		}
	}

	if !hasDepth || !hasTarget {
		return day22Config{}, fmt.Errorf("y2018 day22: missing required depth or target")
	}

	return cfg, nil
}

func day22ErosionAt(x, y, leftErosion, upErosion int, cfg day22Config, depthMod int64) int {
	var geo int64
	switch {
	case (x == 0 && y == 0) || (x == cfg.targetX && y == cfg.targetY):
		geo = 0
	case y == 0:
		geo = ((int64(x) % day22ErosionMod) * day22GeoXMult) % day22ErosionMod
	case x == 0:
		geo = ((int64(y) % day22ErosionMod) * day22GeoYMult) % day22ErosionMod
	default:
		geo = (int64(leftErosion) * int64(upErosion)) % day22ErosionMod
	}
	return int((geo + depthMod) % day22ErosionMod)
}

func day22ErosionGrid(ctx context.Context, cfg day22Config, width, height int) ([]int, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("y2018 day22: grid dimensions must be positive, got %dx%d", width, height)
	}

	erosion := make([]int, width*height)
	depthMod := int64(cfg.depth) % day22ErosionMod

	for y := 0; y < height; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rowStart := y * width
		for x := 0; x < width; x++ {
			left := 0
			if x > 0 {
				left = erosion[rowStart+x-1]
			}
			up := 0
			if y > 0 {
				up = erosion[(y-1)*width+x]
			}
			erosion[rowStart+x] = day22ErosionAt(x, y, left, up, cfg, depthMod)
		}
	}

	return erosion, nil
}

func day22RiskLevel(ctx context.Context, cfg day22Config) (int, error) {
	width := cfg.targetX + 1
	row := make([]int, width)
	depthMod := int64(cfg.depth) % day22ErosionMod
	totalRisk := 0

	for y := 0; y <= cfg.targetY; y++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for x := 0; x < width; x++ {
			left := 0
			if x > 0 {
				left = row[x-1]
			}
			up := row[x]
			e := day22ErosionAt(x, y, left, up, cfg, depthMod)
			row[x] = e
			totalRisk += e % 3
		}
	}

	return totalRisk, nil
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	cfg, err := parseDay22Input(input)
	if err != nil {
		return "", err
	}

	risk, err := day22RiskLevel(ctx, cfg)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(risk), nil
}

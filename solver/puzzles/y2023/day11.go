package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 11, 1, solveDay11Part1)
	registry.Register(2023, 11, 2, solveDay11Part2)
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	return solveDay11WithExpansion(ctx, input, 2)
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	return solveDay11WithExpansion(ctx, input, 1_000_000)
}

func solveDay11WithExpansion(ctx context.Context, input string, expansionFactor int64) (string, error) {
	if expansionFactor < 1 {
		return "", fmt.Errorf("y2023 day11: expansion factor must be >= 1, got %d", expansionFactor)
	}

	rowCounts, colCounts, totalGalaxies, err := parseDay11GalaxyCounts(ctx, input)
	if err != nil {
		return "", err
	}

	rowSum, err := sumExpandedAxisDistances(ctx, rowCounts, totalGalaxies, expansionFactor)
	if err != nil {
		return "", err
	}
	colSum, err := sumExpandedAxisDistances(ctx, colCounts, totalGalaxies, expansionFactor)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(rowSum+colSum, 10), nil
}

func parseDay11GalaxyCounts(ctx context.Context, input string) ([]int64, []int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, 0, err
	}

	rawLines := strings.Split(input, "\n")
	rowCounts := make([]int64, 0, len(rawLines))
	var colCounts []int64
	var totalGalaxies int64

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, 0, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if colCounts == nil {
			colCounts = make([]int64, len(line))
		} else if len(line) != len(colCounts) {
			return nil, nil, 0, fmt.Errorf("y2023 day11: ragged grid row %d (got %d, want %d)", len(rowCounts)+1, len(line), len(colCounts))
		}

		var rowCount int64
		for colIdx := 0; colIdx < len(line); colIdx++ {
			switch line[colIdx] {
			case '.':
			case '#':
				rowCount++
				colCounts[colIdx]++
				totalGalaxies++
			default:
				return nil, nil, 0, fmt.Errorf("y2023 day11: invalid tile %q at (%d,%d)", line[colIdx], len(rowCounts), colIdx)
			}
		}
		rowCounts = append(rowCounts, rowCount)
	}

	if len(rowCounts) == 0 {
		return nil, nil, 0, fmt.Errorf("y2023 day11: empty input")
	}

	return rowCounts, colCounts, totalGalaxies, nil
}

func sumExpandedAxisDistances(ctx context.Context, counts []int64, total int64, expansionFactor int64) (int64, error) {
	if total <= 1 {
		return 0, nil
	}

	var coord int64
	var seen int64
	var sumCoords int64
	var totalDist int64

	for i, c := range counts {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		if c == 0 {
			coord += expansionFactor
			continue
		}

		totalDist += c * (seen*coord - sumCoords)
		seen += c
		sumCoords += c * coord
		coord++
	}

	return totalDist, nil
}

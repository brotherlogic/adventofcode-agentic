package y2023

import (
	"context"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 6, 1, solveDay06Part1)
	registry.Register(2023, 6, 2, solveDay06Part2)
}

type day06Race struct {
	time     int64
	distance int64
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	races, err := parseDay06Races(ctx, input)
	if err != nil {
		return "", err
	}

	product := int64(1)
	for i, race := range races {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		ways := day06CountWays(race.time, race.distance)
		hi, lo := bits.Mul64(uint64(product), uint64(ways))
		if hi > 0 || lo > math.MaxInt64 {
			return "", fmt.Errorf("y2023 day06: product overflow")
		}
		product = int64(lo)
	}

	return strconv.FormatInt(product, 10), nil
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	race, err := parseDay06SingleRace(ctx, input)
	if err != nil {
		return "", err
	}

	ways := day06CountWays(race.time, race.distance)
	return strconv.FormatInt(ways, 10), nil
}

func splitDay06Lines(ctx context.Context, input string) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}

	var lines []string
	for _, rawLine := range strings.Split(input, "\n") {
		trimmed := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}

	if len(lines) != 2 {
		return "", "", fmt.Errorf("y2023 day06: expected 2 non-empty lines, got %d", len(lines))
	}

	return lines[0], lines[1], nil
}

func parseDay06Races(ctx context.Context, input string) ([]day06Race, error) {
	timeLine, distLine, err := splitDay06Lines(ctx, input)
	if err != nil {
		return nil, err
	}

	times, err := parseDay06Line(timeLine, "Time:")
	if err != nil {
		return nil, err
	}
	distances, err := parseDay06Line(distLine, "Distance:")
	if err != nil {
		return nil, err
	}
	if len(times) != len(distances) {
		return nil, fmt.Errorf("y2023 day06: mismatched race counts (%d times, %d distances)", len(times), len(distances))
	}

	races := make([]day06Race, len(times))
	for i := range times {
		races[i] = day06Race{
			time:     times[i],
			distance: distances[i],
		}
	}
	return races, nil
}

func parseDay06SingleRace(ctx context.Context, input string) (day06Race, error) {
	timeLine, distLine, err := splitDay06Lines(ctx, input)
	if err != nil {
		return day06Race{}, err
	}

	raceTime, err := parseDay06KerningLine(timeLine, "Time:")
	if err != nil {
		return day06Race{}, err
	}
	raceDistance, err := parseDay06KerningLine(distLine, "Distance:")
	if err != nil {
		return day06Race{}, err
	}

	return day06Race{
		time:     raceTime,
		distance: raceDistance,
	}, nil
}

func parseDay06KerningLine(line, prefix string) (int64, error) {
	rest, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return 0, fmt.Errorf("y2023 day06: expected prefix %q in line %q", prefix, line)
	}

	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return 0, fmt.Errorf("y2023 day06: empty value list for %q", prefix)
	}

	for _, tok := range fields {
		for i := 0; i < len(tok); i++ {
			if tok[i] < '0' || tok[i] > '9' {
				return 0, fmt.Errorf("y2023 day06: invalid digit token %q for %q", tok, prefix)
			}
		}
	}

	joined := strings.Join(fields, "")
	v, err := strconv.ParseInt(joined, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2023 day06: invalid non-negative integer %q for %q: %w", joined, prefix, err)
	}
	return v, nil
}

func parseDay06Line(line, prefix string) ([]int64, error) {
	rest, ok := strings.CutPrefix(line, prefix)
	if !ok {
		return nil, fmt.Errorf("y2023 day06: expected prefix %q in line %q", prefix, line)
	}

	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return nil, fmt.Errorf("y2023 day06: empty value list for %q", prefix)
	}

	vals := make([]int64, 0, len(fields))
	for _, tok := range fields {
		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil || v < 0 {
			return nil, fmt.Errorf("y2023 day06: invalid non-negative integer %q for %q", tok, prefix)
		}
		vals = append(vals, v)
	}
	return vals, nil
}

func day06BeatsRecord(hold, totalTime, record int64) bool {
	hi, lo := bits.Mul64(uint64(hold), uint64(totalTime-hold))
	return hi > 0 || lo > uint64(record)
}

func day06CountWays(totalTime, record int64) int64 {
	half := totalTime / 2
	if !day06BeatsRecord(half, totalTime, record) {
		return 0
	}

	lo, hi := int64(0), half
	for lo < hi {
		mid := lo + (hi-lo)/2
		if day06BeatsRecord(mid, totalTime, record) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	return (totalTime - lo) - lo + 1
}

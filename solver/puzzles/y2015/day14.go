package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day14RaceDuration = 2503

func init() {
	registry.Register(2015, 14, 1, solveDay14Part1)
	registry.Register(2015, 14, 2, solveDay14Part2)
}

type day14Reindeer struct {
	name    string
	speed   int
	flySec  int
	restSec int
}

func parseDay14Duration(raw, field string, lineNum int) (int, error) {
	fields := strings.Fields(raw)
	if len(fields) != 2 || (fields[1] != "seconds" && fields[1] != "second") {
		return 0, fmt.Errorf("y2015 day14: line %d: invalid %s duration %q", lineNum, field, raw)
	}
	val, err := strconv.Atoi(fields[0])
	if err != nil || val <= 0 {
		return 0, fmt.Errorf("y2015 day14: line %d: %s duration must be positive integer, got %q", lineNum, field, fields[0])
	}
	return val, nil
}

func parseDay14Line(line string, lineNum int) (day14Reindeer, error) {
	trimmed, ok := strings.CutSuffix(line, ".")
	if !ok {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: missing trailing period", lineNum)
	}

	namePart, restOfLine, ok := strings.Cut(trimmed, " can fly ")
	if !ok {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: expected '<name> can fly ...'", lineNum)
	}
	name := strings.TrimSpace(namePart)
	if name == "" {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: empty reindeer name", lineNum)
	}

	flyPart, restPart, ok := strings.Cut(restOfLine, ", but then must rest for ")
	if !ok {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: expected ', but then must rest for <n> seconds'", lineNum)
	}

	speedStr, flyDurationPart, ok := strings.Cut(flyPart, " km/s for ")
	if !ok {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: expected '<speed> km/s for <n> seconds'", lineNum)
	}

	speed, err := strconv.Atoi(strings.TrimSpace(speedStr))
	if err != nil || speed < 0 {
		return day14Reindeer{}, fmt.Errorf("y2015 day14: line %d: invalid non-negative speed %q", lineNum, speedStr)
	}

	flySec, err := parseDay14Duration(flyDurationPart, "fly", lineNum)
	if err != nil {
		return day14Reindeer{}, err
	}

	restSec, err := parseDay14Duration(restPart, "rest", lineNum)
	if err != nil {
		return day14Reindeer{}, err
	}

	return day14Reindeer{
		name:    name,
		speed:   speed,
		flySec:  flySec,
		restSec: restSec,
	}, nil
}

func parseDay14Input(ctx context.Context, input string) ([]day14Reindeer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var reindeer []day14Reindeer
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		r, err := parseDay14Line(line, i+1)
		if err != nil {
			return nil, err
		}
		reindeer = append(reindeer, r)
	}

	if len(reindeer) == 0 {
		return nil, fmt.Errorf("y2015 day14: empty input")
	}

	return reindeer, nil
}

func day14DistanceAt(r day14Reindeer, seconds int) int {
	if seconds <= 0 {
		return 0
	}
	cycle := r.flySec + r.restSec
	fullCycles := seconds / cycle
	rem := seconds % cycle
	extraFly := min(rem, r.flySec)
	return (fullCycles*r.flySec + extraFly) * r.speed
}

func day14MaxDistanceAt(reindeer []day14Reindeer, seconds int) int {
	best := 0
	for _, r := range reindeer {
		if d := day14DistanceAt(r, seconds); d > best {
			best = d
		}
	}
	return best
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	reindeer, err := parseDay14Input(ctx, input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return strconv.Itoa(day14MaxDistanceAt(reindeer, day14RaceDuration)), nil
}

func day14PointsAt(reindeer []day14Reindeer, seconds int) []int {
	points := make([]int, len(reindeer))
	if len(reindeer) == 0 || seconds <= 0 {
		return points
	}

	distances := make([]int, len(reindeer))
	for t := 1; t <= seconds; t++ {
		best := -1
		for i, r := range reindeer {
			d := day14DistanceAt(r, t)
			distances[i] = d
			if d > best {
				best = d
			}
		}
		for i, d := range distances {
			if d == best {
				points[i]++
			}
		}
	}
	return points
}

func day14MaxPointsAt(reindeer []day14Reindeer, seconds int) int {
	best := 0
	for _, p := range day14PointsAt(reindeer, seconds) {
		if p > best {
			best = p
		}
	}
	return best
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	reindeer, err := parseDay14Input(ctx, input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return strconv.Itoa(day14MaxPointsAt(reindeer, day14RaceDuration)), nil
}

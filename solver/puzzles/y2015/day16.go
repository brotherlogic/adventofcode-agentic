package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 16, 1, solveDay16Part1)
	registry.Register(2015, 16, 2, solveDay16Part2)
}

var day16Target = map[string]int{
	"children":    3,
	"cats":        7,
	"samoyeds":    2,
	"pomeranians": 3,
	"akitas":      0,
	"vizslas":     0,
	"goldfish":    5,
	"trees":       3,
	"cars":        2,
	"perfumes":    1,
}

type day16Sue struct {
	number int
	props  map[string]int
}

func parseDay16Line(line string, lineNum int) (day16Sue, error) {
	headerPart, propsPart, ok := strings.Cut(line, ":")
	if !ok {
		return day16Sue{}, fmt.Errorf("y2015 day16: line %d: missing ':' separator", lineNum)
	}

	headerFields := strings.Fields(headerPart)
	if len(headerFields) != 2 || headerFields[0] != "Sue" {
		return day16Sue{}, fmt.Errorf("y2015 day16: line %d: invalid header %q", lineNum, strings.TrimSpace(headerPart))
	}
	num, err := strconv.Atoi(headerFields[1])
	if err != nil || num < 1 {
		return day16Sue{}, fmt.Errorf("y2015 day16: line %d: invalid Sue number %q", lineNum, headerFields[1])
	}

	propsStr := strings.TrimSpace(propsPart)
	if propsStr == "" {
		return day16Sue{}, fmt.Errorf("y2015 day16: line %d: empty properties list", lineNum)
	}

	segments := strings.Split(propsStr, ",")
	props := make(map[string]int, len(segments))
	for _, seg := range segments {
		keyStr, valStr, ok := strings.Cut(seg, ":")
		if !ok {
			return day16Sue{}, fmt.Errorf("y2015 day16: line %d: malformed property %q", lineNum, strings.TrimSpace(seg))
		}
		key := strings.TrimSpace(keyStr)
		if _, known := day16Target[key]; !known {
			return day16Sue{}, fmt.Errorf("y2015 day16: line %d: unknown compound %q", lineNum, key)
		}
		if _, dup := props[key]; dup {
			return day16Sue{}, fmt.Errorf("y2015 day16: line %d: duplicate compound %q", lineNum, key)
		}
		val, err := strconv.Atoi(strings.TrimSpace(valStr))
		if err != nil || val < 0 {
			return day16Sue{}, fmt.Errorf("y2015 day16: line %d: invalid value for %q: %q", lineNum, key, strings.TrimSpace(valStr))
		}
		props[key] = val
	}

	return day16Sue{number: num, props: props}, nil
}

func parseDay16Input(ctx context.Context, input string) ([]day16Sue, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var sues []day16Sue
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		sue, err := parseDay16Line(line, i+1)
		if err != nil {
			return nil, err
		}
		sues = append(sues, sue)
	}

	if len(sues) == 0 {
		return nil, fmt.Errorf("y2015 day16: empty input")
	}

	return sues, nil
}

func matchesDay16Part1(sue day16Sue) bool {
	for k, v := range sue.props {
		targetVal, ok := day16Target[k]
		if !ok || v != targetVal {
			return false
		}
	}
	return true
}

func matchesDay16Part2(sue day16Sue) bool {
	for k, v := range sue.props {
		targetVal, ok := day16Target[k]
		if !ok {
			return false
		}
		switch k {
		case "cats", "trees":
			if v <= targetVal {
				return false
			}
		case "pomeranians", "goldfish":
			if v >= targetVal {
				return false
			}
		default:
			if v != targetVal {
				return false
			}
		}
	}
	return true
}

func solveDay16(ctx context.Context, input string, match func(day16Sue) bool) (string, error) {
	sues, err := parseDay16Input(ctx, input)
	if err != nil {
		return "", err
	}

	matchNum := 0
	matches := 0
	for _, sue := range sues {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if match(sue) {
			matchNum = sue.number
			matches++
		}
	}

	if matches == 0 {
		return "", fmt.Errorf("y2015 day16: no matching Sue found")
	}
	if matches > 1 {
		return "", fmt.Errorf("y2015 day16: multiple matching Sues found (%d)", matches)
	}

	return strconv.Itoa(matchNum), nil
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	return solveDay16(ctx, input, matchesDay16Part1)
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	return solveDay16(ctx, input, matchesDay16Part2)
}

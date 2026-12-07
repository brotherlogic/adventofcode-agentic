package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day15TotalTeaspoons = int64(100)
	day15TargetCalories = int64(500)
)

func init() {
	registry.Register(2015, 15, 1, solveDay15Part1)
	registry.Register(2015, 15, 2, solveDay15Part2)
}

type day15Ingredient struct {
	name       string
	capacity   int64
	durability int64
	flavor     int64
	texture    int64
	calories   int64
}

func parseDay15Line(line string, lineNum int) (day15Ingredient, error) {
	namePart, propsPart, ok := strings.Cut(line, ":")
	if !ok {
		return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: missing ':' separator", lineNum)
	}
	name := strings.TrimSpace(namePart)
	if name == "" {
		return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: empty ingredient name", lineNum)
	}

	segments := strings.Split(propsPart, ",")
	if len(segments) != 5 {
		return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: expected 5 properties, got %d", lineNum, len(segments))
	}

	ing := day15Ingredient{name: name}
	var seen uint8

	for _, seg := range segments {
		fields := strings.Fields(seg)
		if len(fields) != 2 {
			return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: malformed property %q", lineNum, strings.TrimSpace(seg))
		}
		key := fields[0]
		val, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: invalid value for %q: %w", lineNum, key, err)
		}

		var bit uint8
		switch key {
		case "capacity":
			bit = 1 << 0
			ing.capacity = val
		case "durability":
			bit = 1 << 1
			ing.durability = val
		case "flavor":
			bit = 1 << 2
			ing.flavor = val
		case "texture":
			bit = 1 << 3
			ing.texture = val
		case "calories":
			bit = 1 << 4
			ing.calories = val
		default:
			return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: unknown property %q", lineNum, key)
		}

		if seen&bit != 0 {
			return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: duplicate property %q", lineNum, key)
		}
		seen |= bit
	}

	if seen != (1<<5)-1 {
		return day15Ingredient{}, fmt.Errorf("y2015 day15: line %d: missing required properties", lineNum)
	}

	return ing, nil
}

func parseDay15Input(ctx context.Context, input string) ([]day15Ingredient, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var ingredients []day15Ingredient
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		ing, err := parseDay15Line(line, i+1)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ing)
	}

	if len(ingredients) == 0 {
		return nil, fmt.Errorf("y2015 day15: empty input")
	}

	return ingredients, nil
}

func day15BestScore(ctx context.Context, ingredients []day15Ingredient, totalTeaspoons int64, requireCalories bool, targetCalories int64) (int64, error) {
	best := int64(0)

	var search func(idx int, rem, capSum, durSum, flaSum, texSum, calSum int64) error
	search = func(idx int, rem, capSum, durSum, flaSum, texSum, calSum int64) error {
		ing := ingredients[idx]
		if idx == len(ingredients)-1 {
			if requireCalories && calSum+rem*ing.calories != targetCalories {
				return nil
			}
			c := capSum + rem*ing.capacity
			d := durSum + rem*ing.durability
			f := flaSum + rem*ing.flavor
			t := texSum + rem*ing.texture
			if c > 0 && d > 0 && f > 0 && t > 0 {
				if score := c * d * f * t; score > best {
					best = score
				}
			}
			return nil
		}

		for amt := int64(0); amt <= rem; amt++ {
			if idx <= 1 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if err := search(
				idx+1,
				rem-amt,
				capSum+amt*ing.capacity,
				durSum+amt*ing.durability,
				flaSum+amt*ing.flavor,
				texSum+amt*ing.texture,
				calSum+amt*ing.calories,
			); err != nil {
				return err
			}
		}
		return nil
	}

	if err := search(0, totalTeaspoons, 0, 0, 0, 0, 0); err != nil {
		return 0, err
	}
	return best, nil
}

func solveDay15(ctx context.Context, input string, requireCalories bool, targetCalories int64) (string, error) {
	ingredients, err := parseDay15Input(ctx, input)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}

	best, err := day15BestScore(ctx, ingredients, day15TotalTeaspoons, requireCalories, targetCalories)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(best, 10), nil
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	return solveDay15(ctx, input, false, 0)
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	return solveDay15(ctx, input, true, day15TargetCalories)
}

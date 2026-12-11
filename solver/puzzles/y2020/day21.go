package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 21, 1, solveDay21Part1)
}

type day21Food struct {
	ingredients   []string
	ingredientSet map[string]struct{}
	allergens     []string
}

func parseDay21AllergensClause(clause string) ([]string, error) {
	if !strings.HasPrefix(clause, "contains ") && !strings.HasPrefix(clause, "contains\t") {
		return nil, fmt.Errorf("expected contains prefix in %q", clause)
	}

	rawList := strings.TrimSpace(clause[len("contains"):])
	if rawList == "" {
		return nil, fmt.Errorf("empty allergen list")
	}

	parts := strings.Split(rawList, ",")
	allergens := make([]string, 0, len(parts))
	for _, part := range parts {
		allergen := strings.TrimSpace(part)
		if allergen == "" {
			return nil, fmt.Errorf("empty allergen entry in %q", clause)
		}
		if strings.ContainsAny(allergen, " \t\r\n") {
			return nil, fmt.Errorf("invalid whitespace in allergen %q", allergen)
		}
		allergens = append(allergens, allergen)
	}
	return allergens, nil
}

func parseDay21FoodLine(line string) (day21Food, error) {
	openIdx := strings.IndexByte(line, '(')
	closeIdx := strings.IndexByte(line, ')')

	var ingredientsText string
	var allergens []string

	if openIdx != -1 || closeIdx != -1 {
		if openIdx == -1 || !strings.HasSuffix(line, ")") {
			return day21Food{}, fmt.Errorf("malformed allergen clause")
		}
		inner := line[openIdx+1 : len(line)-1]
		if strings.ContainsAny(inner, "()") {
			return day21Food{}, fmt.Errorf("nested parentheses in allergen clause")
		}
		ingredientsText = strings.TrimSpace(line[:openIdx])
		var err error
		allergens, err = parseDay21AllergensClause(strings.TrimSpace(inner))
		if err != nil {
			return day21Food{}, err
		}
	} else {
		ingredientsText = line
	}

	ingredients := strings.Fields(ingredientsText)
	if len(ingredients) == 0 {
		return day21Food{}, fmt.Errorf("missing ingredients")
	}

	ingredientSet := make(map[string]struct{}, len(ingredients))
	for _, ing := range ingredients {
		ingredientSet[ing] = struct{}{}
	}

	return day21Food{
		ingredients:   ingredients,
		ingredientSet: ingredientSet,
		allergens:     allergens,
	}, nil
}

func parseDay21Foods(ctx context.Context, input string) ([]day21Food, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	foods := make([]day21Food, 0, len(lines))

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		food, err := parseDay21FoodLine(line)
		if err != nil {
			return nil, fmt.Errorf("y2020 day21 line %d: %w", i+1, err)
		}
		foods = append(foods, food)
	}

	if len(foods) == 0 {
		return nil, fmt.Errorf("y2020 day21: empty input")
	}

	return foods, nil
}

func day21AllergenCandidates(foods []day21Food) (map[string]map[string]struct{}, error) {
	candidates := make(map[string]map[string]struct{})
	for _, food := range foods {
		for _, allergen := range food.allergens {
			existing, ok := candidates[allergen]
			if !ok {
				copied := make(map[string]struct{}, len(food.ingredientSet))
				for ing := range food.ingredientSet {
					copied[ing] = struct{}{}
				}
				candidates[allergen] = copied
				continue
			}

			for ing := range existing {
				if _, present := food.ingredientSet[ing]; !present {
					delete(existing, ing)
				}
			}
			if len(existing) == 0 {
				return nil, fmt.Errorf("y2020 day21: allergen %q has no possible ingredient", allergen)
			}
		}
	}
	return candidates, nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	foods, err := parseDay21Foods(ctx, input)
	if err != nil {
		return "", err
	}

	candidates, err := day21AllergenCandidates(foods)
	if err != nil {
		return "", err
	}

	possibleAllergen := make(map[string]struct{})
	for _, set := range candidates {
		for ing := range set {
			possibleAllergen[ing] = struct{}{}
		}
	}

	inertCount := 0
	for _, food := range foods {
		for _, ing := range food.ingredients {
			if _, possible := possibleAllergen[ing]; !possible {
				inertCount++
			}
		}
	}

	return strconv.Itoa(inertCount), nil
}

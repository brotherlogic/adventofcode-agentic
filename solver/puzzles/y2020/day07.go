package y2020

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 7, 1, solveDay07Part1)
	registry.Register(2020, 7, 2, solveDay07Part2)
}

type day07BagRule struct {
	color string
	count int
}

func parseDay07Rules(ctx context.Context, input string) (map[string][]day07BagRule, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	rules := make(map[string][]day07BagRule, len(lines))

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

		if !strings.HasSuffix(line, ".") {
			return nil, fmt.Errorf("y2020 day07: line %d missing trailing period: %q", i+1, line)
		}
		body := strings.TrimSuffix(line, ".")

		outerRaw, rhsRaw, ok := strings.Cut(body, " bags contain ")
		if !ok {
			return nil, fmt.Errorf("y2020 day07: line %d missing \" bags contain \": %q", i+1, line)
		}

		outer := strings.Join(strings.Fields(outerRaw), " ")
		if outer == "" {
			return nil, fmt.Errorf("y2020 day07: line %d empty outer color: %q", i+1, line)
		}
		if _, exists := rules[outer]; exists {
			return nil, fmt.Errorf("y2020 day07: line %d duplicate rule for %q", i+1, outer)
		}

		rhs := strings.TrimSpace(rhsRaw)
		if rhs == "no other bags" {
			rules[outer] = nil
			continue
		}

		clauses := strings.Split(rhs, ",")
		contents := make([]day07BagRule, 0, len(clauses))
		for _, clause := range clauses {
			fields := strings.Fields(clause)
			if len(fields) < 3 {
				return nil, fmt.Errorf("y2020 day07: line %d invalid bag clause %q", i+1, strings.TrimSpace(clause))
			}

			count, err := strconv.Atoi(fields[0])
			if err != nil || count <= 0 {
				return nil, fmt.Errorf("y2020 day07: line %d invalid bag count %q", i+1, fields[0])
			}

			unit := fields[len(fields)-1]
			if unit != "bag" && unit != "bags" {
				return nil, fmt.Errorf("y2020 day07: line %d invalid bag unit %q", i+1, unit)
			}

			color := strings.Join(fields[1:len(fields)-1], " ")
			contents = append(contents, day07BagRule{
				color: color,
				count: count,
			})
		}
		rules[outer] = contents
	}

	if len(rules) == 0 {
		return nil, fmt.Errorf("y2020 day07: empty input")
	}

	return rules, nil
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	parents := make(map[string][]string, len(rules))
	for outer, contents := range rules {
		for _, item := range contents {
			parents[item.color] = append(parents[item.color], outer)
		}
	}

	const target = "shiny gold"
	visited := map[string]bool{target: true}
	queue := []string{target}
	count := 0

	for i := 0; len(queue) > 0; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		curr := queue[0]
		queue = queue[1:]

		for _, parent := range parents[curr] {
			if !visited[parent] {
				visited[parent] = true
				count++
				queue = append(queue, parent)
			}
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay07Part2(ctx context.Context, input string) (string, error) {
	rules, err := parseDay07Rules(ctx, input)
	if err != nil {
		return "", err
	}

	const (
		unvisited uint8 = 0
		visiting  uint8 = 1
		done      uint8 = 2
	)

	state := make(map[string]uint8, len(rules))
	memo := make(map[string]int64, len(rules))
	steps := 0

	var countInside func(color string) (int64, error)
	countInside = func(color string) (int64, error) {
		steps++
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		switch state[color] {
		case visiting:
			return 0, fmt.Errorf("y2020 day07: cycle detected involving %q", color)
		case done:
			return memo[color], nil
		}

		state[color] = visiting
		var total int64
		for _, item := range rules[color] {
			sub, err := countInside(item.color)
			if err != nil {
				return 0, err
			}
			if sub > math.MaxInt64-1 {
				return 0, fmt.Errorf("y2020 day07: bag count overflow")
			}
			perBag := 1 + sub
			cnt := int64(item.count)
			if cnt > 0 && perBag > math.MaxInt64/cnt {
				return 0, fmt.Errorf("y2020 day07: bag count overflow")
			}
			add := cnt * perBag
			if total > math.MaxInt64-add {
				return 0, fmt.Errorf("y2020 day07: bag count overflow")
			}
			total += add
		}

		memo[color] = total
		state[color] = done
		return total, nil
	}

	total, err := countInside("shiny gold")
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(total, 10), nil
}

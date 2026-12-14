package y2024

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 5, 1, solveDay05Part1)
	registry.Register(2024, 5, 2, solveDay05Part2)
}

func parseDay05Input(ctx context.Context, input string) (map[int]map[int]struct{}, [][]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	rules := make(map[int]map[int]struct{})
	var updates [][]int

	lines := strings.Split(input, "\n")
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		if strings.Contains(line, "|") {
			parts := strings.Split(line, "|")
			if len(parts) != 2 {
				return nil, nil, fmt.Errorf("y2024 day05: line %d: invalid ordering rule %q", i+1, line)
			}
			before, err := strconv.Atoi(strings.TrimSpace(parts[0]))
			if err != nil {
				return nil, nil, fmt.Errorf("y2024 day05: line %d: invalid rule left page %q: %w", i+1, parts[0], err)
			}
			after, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				return nil, nil, fmt.Errorf("y2024 day05: line %d: invalid rule right page %q: %w", i+1, parts[1], err)
			}
			if rules[before] == nil {
				rules[before] = make(map[int]struct{})
			}
			rules[before][after] = struct{}{}
			continue
		}

		parts := strings.Split(line, ",")
		update := make([]int, 0, len(parts))
		for _, part := range parts {
			token := strings.TrimSpace(part)
			if token == "" {
				return nil, nil, fmt.Errorf("y2024 day05: line %d: empty page number in update %q", i+1, line)
			}
			page, err := strconv.Atoi(token)
			if err != nil {
				return nil, nil, fmt.Errorf("y2024 day05: line %d: invalid page number %q: %w", i+1, token, err)
			}
			update = append(update, page)
		}
		if len(update) > 0 {
			updates = append(updates, update)
		}
	}

	return rules, updates, nil
}

func isDay05UpdateValid(update []int, rules map[int]map[int]struct{}) bool {
	for i := 0; i < len(update); i++ {
		for j := i + 1; j < len(update); j++ {
			if afterSet := rules[update[j]]; afterSet != nil {
				if _, violates := afterSet[update[i]]; violates {
					return false
				}
			}
		}
	}
	return true
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	rules, updates, err := parseDay05Input(ctx, input)
	if err != nil {
		return "", err
	}

	var sum int64
	for i, update := range updates {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if len(update) > 0 && isDay05UpdateValid(update, rules) {
			sum += int64(update[len(update)/2])
		}
	}

	return strconv.FormatInt(sum, 10), nil
}

func orderDay05Update(update []int, rules map[int]map[int]struct{}) ([]int, error) {
	n := len(update)
	if n <= 1 {
		out := make([]int, n)
		copy(out, update)
		return out, nil
	}

	adj := make([][]int, n)
	indeg := make([]int, n)
	for i := 0; i < n; i++ {
		afterSet := rules[update[i]]
		if afterSet == nil {
			continue
		}
		for j := 0; j < n; j++ {
			if i == j || update[i] == update[j] {
				continue
			}
			if _, ok := afterSet[update[j]]; ok {
				adj[i] = append(adj[i], j)
				indeg[j]++
			}
		}
	}

	queue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}

	ordered := make([]int, 0, n)
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		ordered = append(ordered, update[u])
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	if len(ordered) != n {
		return nil, fmt.Errorf("y2024 day05: cyclic ordering rules in update")
	}
	return ordered, nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	rules, updates, err := parseDay05Input(ctx, input)
	if err != nil {
		return "", err
	}

	var sum int64
	for i, update := range updates {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if len(update) == 0 || isDay05UpdateValid(update, rules) {
			continue
		}
		ordered, err := orderDay05Update(update, rules)
		if err != nil {
			return "", err
		}
		sum += int64(ordered[len(ordered)/2])
	}

	return strconv.FormatInt(sum, 10), nil
}

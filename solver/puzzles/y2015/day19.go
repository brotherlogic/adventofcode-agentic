package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 19, 1, solveDay19Part1)
}

type day19Rule struct {
	from string
	to   string
}

type day19Input struct {
	rules    []day19Rule
	molecule string
}

func parseDay19Input(ctx context.Context, input string) (day19Input, error) {
	if err := ctx.Err(); err != nil {
		return day19Input{}, err
	}

	var rules []day19Rule
	var molecule string

	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return day19Input{}, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		if strings.Contains(line, "=>") {
			if molecule != "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: replacement rule after molecule", i+1)
			}
			from, to, _ := strings.Cut(line, "=>")
			if strings.Contains(to, "=>") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: multiple replacement separators", i+1)
			}
			from = strings.TrimSpace(from)
			to = strings.TrimSpace(to)
			if from == "" || to == "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: empty replacement side", i+1)
			}
			if strings.ContainsAny(from, " \t") || strings.ContainsAny(to, " \t") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: whitespace inside replacement token", i+1)
			}
			rules = append(rules, day19Rule{from: from, to: to})
		} else {
			if molecule != "" {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: multiple molecule lines", i+1)
			}
			if strings.ContainsAny(line, " \t") {
				return day19Input{}, fmt.Errorf("y2015 day19: line %d: whitespace inside molecule", i+1)
			}
			molecule = line
		}
	}

	if len(rules) == 0 {
		return day19Input{}, fmt.Errorf("y2015 day19: missing replacement rules")
	}
	if molecule == "" {
		return day19Input{}, fmt.Errorf("y2015 day19: missing medicine molecule")
	}

	return day19Input{rules: rules, molecule: molecule}, nil
}

func distinctDay19Replacements(ctx context.Context, in day19Input) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	seen := make(map[string]struct{})
	for _, rule := range in.rules {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		for offset := 0; offset <= len(in.molecule)-len(rule.from); {
			idx := strings.Index(in.molecule[offset:], rule.from)
			if idx < 0 {
				break
			}
			pos := offset + idx
			candidate := in.molecule[:pos] + rule.to + in.molecule[pos+len(rule.from):]
			seen[candidate] = struct{}{}
			offset = pos + 1
		}
	}

	return len(seen), nil
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	count, err := distinctDay19Replacements(ctx, parsed)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(count), nil
}

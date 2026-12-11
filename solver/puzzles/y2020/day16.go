package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 16, 1, solveDay16Part1)
}

type day16Range struct {
	min int
	max int
}

func (r day16Range) contains(val int) bool {
	return val >= r.min && val <= r.max
}

type day16Rule struct {
	name   string
	ranges []day16Range
}

func (r day16Rule) matches(val int) bool {
	for _, rng := range r.ranges {
		if rng.contains(val) {
			return true
		}
	}
	return false
}

type day16Notes struct {
	rules         []day16Rule
	yourTicket    []int
	nearbyTickets [][]int
}

func parseDay16Range(token string) (day16Range, error) {
	loStr, hiStr, ok := strings.Cut(strings.TrimSpace(token), "-")
	if !ok {
		return day16Range{}, fmt.Errorf("y2020 day16: invalid range %q", token)
	}

	loStr = strings.TrimSpace(loStr)
	hiStr = strings.TrimSpace(hiStr)
	if loStr == "" || hiStr == "" {
		return day16Range{}, fmt.Errorf("y2020 day16: empty bound in range %q", token)
	}

	lo, err := strconv.Atoi(loStr)
	if err != nil {
		return day16Range{}, fmt.Errorf("y2020 day16: invalid lower bound %q: %w", loStr, err)
	}
	hi, err := strconv.Atoi(hiStr)
	if err != nil {
		return day16Range{}, fmt.Errorf("y2020 day16: invalid upper bound %q: %w", hiStr, err)
	}
	if lo < 0 || hi < 0 {
		return day16Range{}, fmt.Errorf("y2020 day16: negative bound in range %q", token)
	}
	if lo > hi {
		return day16Range{}, fmt.Errorf("y2020 day16: reversed range %q", token)
	}

	return day16Range{min: lo, max: hi}, nil
}

func parseDay16Rule(line string) (day16Rule, error) {
	name, rest, ok := strings.Cut(line, ":")
	if !ok {
		return day16Rule{}, fmt.Errorf("y2020 day16: rule missing colon %q", line)
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return day16Rule{}, fmt.Errorf("y2020 day16: rule has empty field name %q", line)
	}

	rest = strings.TrimSpace(rest)
	if rest == "" {
		return day16Rule{}, fmt.Errorf("y2020 day16: rule %q has no ranges", name)
	}

	parts := strings.Split(rest, " or ")
	ranges := make([]day16Range, 0, len(parts))
	for _, part := range parts {
		rng, err := parseDay16Range(part)
		if err != nil {
			return day16Rule{}, err
		}
		ranges = append(ranges, rng)
	}

	return day16Rule{name: name, ranges: ranges}, nil
}

func parseDay16Ticket(line string) ([]int, error) {
	parts := strings.Split(line, ",")
	vals := make([]int, 0, len(parts))
	for i, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			return nil, fmt.Errorf("y2020 day16: empty ticket value at index %d", i)
		}
		val, err := strconv.Atoi(token)
		if err != nil {
			return nil, fmt.Errorf("y2020 day16: invalid ticket value %q at index %d: %w", token, i, err)
		}
		if val < 0 {
			return nil, fmt.Errorf("y2020 day16: negative ticket value %d at index %d", val, i)
		}
		vals = append(vals, val)
	}
	return vals, nil
}

func parseDay16Input(input string) (day16Notes, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	if strings.TrimSpace(normalized) == "" {
		return day16Notes{}, fmt.Errorf("y2020 day16: empty input")
	}

	const (
		sectionRules = iota
		sectionYourTicket
		sectionNearbyTickets
	)

	section := sectionRules
	var notes day16Notes
	hasYourHeader := false
	hasNearbyHeader := false

	for _, rawLine := range strings.Split(normalized, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		switch section {
		case sectionRules:
			if line == "your ticket:" {
				hasYourHeader = true
				section = sectionYourTicket
				continue
			}
			if line == "nearby tickets:" {
				return day16Notes{}, fmt.Errorf("y2020 day16: missing \"your ticket:\" section")
			}
			rule, err := parseDay16Rule(line)
			if err != nil {
				return day16Notes{}, err
			}
			notes.rules = append(notes.rules, rule)

		case sectionYourTicket:
			if line == "nearby tickets:" {
				if notes.yourTicket == nil {
					return day16Notes{}, fmt.Errorf("y2020 day16: empty \"your ticket:\" section")
				}
				hasNearbyHeader = true
				section = sectionNearbyTickets
				continue
			}
			if notes.yourTicket != nil {
				return day16Notes{}, fmt.Errorf("y2020 day16: multiple tickets in \"your ticket:\" section")
			}
			ticket, err := parseDay16Ticket(line)
			if err != nil {
				return day16Notes{}, err
			}
			notes.yourTicket = ticket

		case sectionNearbyTickets:
			ticket, err := parseDay16Ticket(line)
			if err != nil {
				return day16Notes{}, err
			}
			notes.nearbyTickets = append(notes.nearbyTickets, ticket)
		}
	}

	if len(notes.rules) == 0 {
		return day16Notes{}, fmt.Errorf("y2020 day16: no rules provided")
	}
	if !hasYourHeader || notes.yourTicket == nil {
		return day16Notes{}, fmt.Errorf("y2020 day16: missing \"your ticket:\" section")
	}
	if !hasNearbyHeader {
		return day16Notes{}, fmt.Errorf("y2020 day16: missing \"nearby tickets:\" section")
	}

	return notes, nil
}

func day16ValueMatchesAnyRule(rules []day16Rule, val int) bool {
	for _, rule := range rules {
		if rule.matches(val) {
			return true
		}
	}
	return false
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	notes, err := parseDay16Input(input)
	if err != nil {
		return "", err
	}

	var errorRate int64
	for _, ticket := range notes.nearbyTickets {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		for _, val := range ticket {
			if !day16ValueMatchesAnyRule(notes.rules, val) {
				errorRate += int64(val)
			}
		}
	}

	return strconv.FormatInt(errorRate, 10), nil
}

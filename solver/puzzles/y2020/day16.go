package y2020

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 16, 1, solveDay16Part1)
	registry.Register(2020, 16, 2, solveDay16Part2)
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

func day16TicketIsValid(rules []day16Rule, ticket []int) bool {
	for _, val := range ticket {
		if !day16ValueMatchesAnyRule(rules, val) {
			return false
		}
	}
	return true
}

func isDay16DepartureField(name string) bool {
	return name == "departure" || strings.HasPrefix(name, "departure ")
}

func collectValidDay16Tickets(ctx context.Context, notes day16Notes) ([][]int, error) {
	n := len(notes.rules)
	if len(notes.yourTicket) != n {
		return nil, fmt.Errorf("y2020 day16: your ticket has %d fields, expected %d", len(notes.yourTicket), n)
	}
	if !day16TicketIsValid(notes.rules, notes.yourTicket) {
		return nil, fmt.Errorf("y2020 day16: your ticket contains an invalid value")
	}

	validTickets := make([][]int, 0, 1+len(notes.nearbyTickets))
	validTickets = append(validTickets, notes.yourTicket)

	for i, ticket := range notes.nearbyTickets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(ticket) != n {
			return nil, fmt.Errorf("y2020 day16: nearby ticket %d has %d fields, expected %d", i, len(ticket), n)
		}
		if day16TicketIsValid(notes.rules, ticket) {
			validTickets = append(validTickets, ticket)
		}
	}

	return validTickets, nil
}

func buildDay16Compatibility(ctx context.Context, rules []day16Rule, tickets [][]int) ([][]bool, error) {
	n := len(rules)
	compat := make([][]bool, n)
	for r, rule := range rules {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		row := make([]bool, n)
		for col := 0; col < n; col++ {
			ok := true
			for _, ticket := range tickets {
				if !rule.matches(ticket[col]) {
					ok = false
					break
				}
			}
			row[col] = ok
		}
		compat[r] = row
	}
	return compat, nil
}

func propagateDay16Units(compat [][]bool, ruleToCol, colToRule []int) error {
	n := len(compat)
	for {
		progress := false

		for r := 0; r < n; r++ {
			if ruleToCol[r] != -1 {
				continue
			}
			count := 0
			lastCol := -1
			for c := 0; c < n; c++ {
				if colToRule[c] == -1 && compat[r][c] {
					count++
					lastCol = c
					if count > 1 {
						break
					}
				}
			}
			if count == 0 {
				return fmt.Errorf("y2020 day16: rule %d has no compatible columns", r)
			}
			if count == 1 {
				ruleToCol[r] = lastCol
				colToRule[lastCol] = r
				progress = true
			}
		}

		for c := 0; c < n; c++ {
			if colToRule[c] != -1 {
				continue
			}
			count := 0
			lastRule := -1
			for r := 0; r < n; r++ {
				if ruleToCol[r] == -1 && compat[r][c] {
					count++
					lastRule = r
					if count > 1 {
						break
					}
				}
			}
			if count == 0 {
				return fmt.Errorf("y2020 day16: column %d has no compatible rules", c)
			}
			if count == 1 {
				ruleToCol[lastRule] = c
				colToRule[c] = lastRule
				progress = true
			}
		}

		if !progress {
			return nil
		}
	}
}

func backtrackDay16Positions(ctx context.Context, compat [][]bool, ruleToCol, colToRule []int) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	n := len(compat)
	bestRule := -1
	bestCount := n + 1

	for r := 0; r < n; r++ {
		if ruleToCol[r] != -1 {
			continue
		}
		count := 0
		for c := 0; c < n; c++ {
			if colToRule[c] == -1 && compat[r][c] {
				count++
			}
		}
		if count == 0 {
			return false, nil
		}
		if count < bestCount {
			bestCount = count
			bestRule = r
			if count == 1 {
				break
			}
		}
	}

	if bestRule == -1 {
		return true, nil
	}

	for c := 0; c < n; c++ {
		if colToRule[c] != -1 || !compat[bestRule][c] {
			continue
		}
		ruleToCol[bestRule] = c
		colToRule[c] = bestRule

		solved, err := backtrackDay16Positions(ctx, compat, ruleToCol, colToRule)
		if err != nil {
			return false, err
		}
		if solved {
			return true, nil
		}

		ruleToCol[bestRule] = -1
		colToRule[c] = -1
	}

	return false, nil
}

// determineDay16FieldPositions maps each rule index to its ticket column index.
func determineDay16FieldPositions(ctx context.Context, notes day16Notes) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	validTickets, err := collectValidDay16Tickets(ctx, notes)
	if err != nil {
		return nil, err
	}

	compat, err := buildDay16Compatibility(ctx, notes.rules, validTickets)
	if err != nil {
		return nil, err
	}

	n := len(notes.rules)
	ruleToCol := make([]int, n)
	colToRule := make([]int, n)
	for i := 0; i < n; i++ {
		ruleToCol[i] = -1
		colToRule[i] = -1
	}

	if err := propagateDay16Units(compat, ruleToCol, colToRule); err != nil {
		return nil, err
	}

	solved, err := backtrackDay16Positions(ctx, compat, ruleToCol, colToRule)
	if err != nil {
		return nil, err
	}
	if !solved {
		return nil, fmt.Errorf("y2020 day16: no valid field assignment exists")
	}

	return ruleToCol, nil
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	notes, err := parseDay16Input(input)
	if err != nil {
		return "", err
	}

	ruleToCol, err := determineDay16FieldPositions(ctx, notes)
	if err != nil {
		return "", err
	}

	product := big.NewInt(1)
	departureCount := 0
	for r, rule := range notes.rules {
		if isDay16DepartureField(rule.name) {
			departureCount++
			product.Mul(product, big.NewInt(int64(notes.yourTicket[ruleToCol[r]])))
		}
	}
	if departureCount == 0 {
		return "", fmt.Errorf("y2020 day16: no departure fields found")
	}

	return product.String(), nil
}

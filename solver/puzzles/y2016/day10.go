package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 10, 1, solveDay10Part1)
	registry.Register(2016, 10, 2, solveDay10Part2)
}

type day10TargetKind int

const (
	day10TargetBot day10TargetKind = iota
	day10TargetOutput
)

type day10Target struct {
	kind day10TargetKind
	id   int
}

type day10Rule struct {
	low  day10Target
	high day10Target
}

type day10ValueAssign struct {
	value int
	botID int
}

func parseDay10NonNegInt(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid non-negative integer %q", s)
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid non-negative integer %q: %w", s, err)
	}
	return v, nil
}

func parseDay10Target(kind, idStr string) (day10Target, error) {
	id, err := parseDay10NonNegInt(idStr)
	if err != nil {
		return day10Target{}, err
	}
	switch kind {
	case "bot":
		return day10Target{kind: day10TargetBot, id: id}, nil
	case "output":
		return day10Target{kind: day10TargetOutput, id: id}, nil
	default:
		return day10Target{}, fmt.Errorf("unknown target kind %q", kind)
	}
}

func parseDay10Input(input string) ([]day10ValueAssign, map[int]day10Rule, error) {
	lines := strings.Split(input, "\n")
	var initialValues []day10ValueAssign
	rules := make(map[int]day10Rule)
	nonEmpty := 0

	for lineIdx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		nonEmpty++

		fields := strings.Fields(line)
		switch fields[0] {
		case "value":
			if len(fields) != 6 || fields[2] != "goes" || fields[3] != "to" || fields[4] != "bot" {
				return nil, nil, fmt.Errorf("y2016 day10: malformed value instruction on line %d: %q", lineIdx+1, line)
			}
			val, err := parseDay10NonNegInt(fields[1])
			if err != nil {
				return nil, nil, fmt.Errorf("y2016 day10: invalid microchip value on line %d: %w", lineIdx+1, err)
			}
			botID, err := parseDay10NonNegInt(fields[5])
			if err != nil {
				return nil, nil, fmt.Errorf("y2016 day10: invalid bot id on line %d: %w", lineIdx+1, err)
			}
			initialValues = append(initialValues, day10ValueAssign{value: val, botID: botID})

		case "bot":
			if len(fields) != 12 ||
				fields[2] != "gives" || fields[3] != "low" || fields[4] != "to" ||
				fields[7] != "and" || fields[8] != "high" || fields[9] != "to" {
				return nil, nil, fmt.Errorf("y2016 day10: malformed bot instruction on line %d: %q", lineIdx+1, line)
			}
			botID, err := parseDay10NonNegInt(fields[1])
			if err != nil {
				return nil, nil, fmt.Errorf("y2016 day10: invalid bot id on line %d: %w", lineIdx+1, err)
			}
			if _, exists := rules[botID]; exists {
				return nil, nil, fmt.Errorf("y2016 day10: duplicate rule for bot %d", botID)
			}
			lowTarget, err := parseDay10Target(fields[5], fields[6])
			if err != nil {
				return nil, nil, fmt.Errorf("y2016 day10: invalid low target on line %d: %w", lineIdx+1, err)
			}
			highTarget, err := parseDay10Target(fields[10], fields[11])
			if err != nil {
				return nil, nil, fmt.Errorf("y2016 day10: invalid high target on line %d: %w", lineIdx+1, err)
			}
			rules[botID] = day10Rule{low: lowTarget, high: highTarget}

		default:
			return nil, nil, fmt.Errorf("y2016 day10: unknown instruction on line %d: %q", lineIdx+1, line)
		}
	}

	if nonEmpty == 0 {
		return nil, nil, fmt.Errorf("y2016 day10: empty input")
	}
	return initialValues, rules, nil
}

func simulateDay10(ctx context.Context, input string, targetA, targetB int) (compareBot int, found bool, outputs map[int][]int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, false, nil, err
	}

	targetLow, targetHigh := targetA, targetB
	if targetLow > targetHigh {
		targetLow, targetHigh = targetHigh, targetLow
	}

	initialValues, rules, err := parseDay10Input(input)
	if err != nil {
		return 0, false, nil, err
	}

	bots := make(map[int][]int)
	outputs = make(map[int][]int)
	ready := make([]int, 0)

	giveChip := func(target day10Target, val int) error {
		switch target.kind {
		case day10TargetOutput:
			outputs[target.id] = append(outputs[target.id], val)
		case day10TargetBot:
			chips := append(bots[target.id], val)
			bots[target.id] = chips
			if len(chips) == 2 {
				ready = append(ready, target.id)
			} else if len(chips) > 2 {
				return fmt.Errorf("y2016 day10: bot %d holds more than 2 microchips", target.id)
			}
		}
		return nil
	}

	for _, assign := range initialValues {
		if err := giveChip(day10Target{kind: day10TargetBot, id: assign.botID}, assign.value); err != nil {
			return 0, false, nil, err
		}
	}

	maxSteps := (len(rules)+1)*(len(initialValues)+1)*4 + 1024
	steps := 0

	for len(ready) > 0 {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, false, nil, err
			}
		}
		steps++
		if steps > maxSteps {
			return 0, false, nil, fmt.Errorf("y2016 day10: simulation exceeded step limit (possible cycle)")
		}

		botID := ready[0]
		ready = ready[1:]

		chips := bots[botID]
		if len(chips) != 2 {
			return 0, false, nil, fmt.Errorf("y2016 day10: ready bot %d has %d microchips", botID, len(chips))
		}
		rule, ok := rules[botID]
		if !ok {
			return 0, false, nil, fmt.Errorf("y2016 day10: missing rule for bot %d", botID)
		}

		low, high := chips[0], chips[1]
		if low > high {
			low, high = high, low
		}
		delete(bots, botID)

		if !found && low == targetLow && high == targetHigh {
			compareBot = botID
			found = true
		}

		if err := giveChip(rule.low, low); err != nil {
			return 0, false, nil, err
		}
		if err := giveChip(rule.high, high); err != nil {
			return 0, false, nil, err
		}
	}

	return compareBot, found, outputs, nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	compareBot, found, _, err := simulateDay10(ctx, input, 17, 61)
	if err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("y2016 day10: no bot compared microchips 17 and 61")
	}
	return strconv.Itoa(compareBot), nil
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	_, _, outputs, err := simulateDay10(ctx, input, -1, -1)
	if err != nil {
		return "", err
	}
	for _, outID := range []int{0, 1, 2} {
		if len(outputs[outID]) == 0 {
			return "", fmt.Errorf("y2016 day10: output %d received no microchips", outID)
		}
	}
	product := int64(outputs[0][0]) * int64(outputs[1][0]) * int64(outputs[2][0])
	return strconv.FormatInt(product, 10), nil
}

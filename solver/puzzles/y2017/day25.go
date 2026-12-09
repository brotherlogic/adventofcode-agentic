package y2017

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 25, 1, solveDay25Part1)
}

type day25Rule struct {
	write uint8
	move  int
	next  int
}

type day25Blueprint struct {
	startState  int
	steps       int64
	transitions [][2]day25Rule
}

type day25PendingBranch struct {
	hasWrite bool
	write    uint8
	hasMove  bool
	move     int
	hasNext  bool
	nextName string
}

type day25PendingState struct {
	hasBranch [2]bool
	branches  [2]day25PendingBranch
}

func parseDay25StateToken(raw string) (string, bool) {
	if raw == "" || strings.ContainsAny(raw, " \t") {
		return "", false
	}
	return raw, true
}

func parseDay25RuleDirective(line string, branch *day25PendingBranch) error {
	switch {
	case strings.HasPrefix(line, "- Write the value ") && strings.HasSuffix(line, "."):
		if branch.hasWrite {
			return fmt.Errorf("duplicate write directive")
		}
		valStr := strings.TrimSuffix(strings.TrimPrefix(line, "- Write the value "), ".")
		switch valStr {
		case "0":
			branch.write = 0
		case "1":
			branch.write = 1
		default:
			return fmt.Errorf("invalid write value %q", valStr)
		}
		branch.hasWrite = true
		return nil

	case strings.HasPrefix(line, "- Move one slot to the ") && strings.HasSuffix(line, "."):
		if branch.hasMove {
			return fmt.Errorf("duplicate move directive")
		}
		dir := strings.TrimSuffix(strings.TrimPrefix(line, "- Move one slot to the "), ".")
		switch dir {
		case "left":
			branch.move = -1
		case "right":
			branch.move = 1
		default:
			return fmt.Errorf("invalid move direction %q", dir)
		}
		branch.hasMove = true
		return nil

	case strings.HasPrefix(line, "- Continue with state ") && strings.HasSuffix(line, "."):
		if branch.hasNext {
			return fmt.Errorf("duplicate continue directive")
		}
		nextName := strings.TrimSuffix(strings.TrimPrefix(line, "- Continue with state "), ".")
		token, ok := parseDay25StateToken(nextName)
		if !ok {
			return fmt.Errorf("invalid next state %q", nextName)
		}
		branch.nextName = token
		branch.hasNext = true
		return nil

	default:
		return fmt.Errorf("unexpected line %q", line)
	}
}

func parseDay25Blueprint(ctx context.Context, input string) (day25Blueprint, error) {
	if err := ctx.Err(); err != nil {
		return day25Blueprint{}, err
	}

	var startName string
	var hasStart bool
	var steps int64
	var hasSteps bool

	stateIDs := make(map[string]int)
	var pendingStates []day25PendingState
	curState := -1
	curVal := -1

	lines := strings.Split(input, "\n")
	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day25Blueprint{}, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "Begin in state ") && strings.HasSuffix(line, "."):
			if hasStart || curState != -1 {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: unexpected begin header on line %d", i+1)
			}
			name := strings.TrimSuffix(strings.TrimPrefix(line, "Begin in state "), ".")
			token, ok := parseDay25StateToken(name)
			if !ok {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: invalid initial state on line %d", i+1)
			}
			startName = token
			hasStart = true

		case strings.HasPrefix(line, "Perform a diagnostic checksum after ") &&
			(strings.HasSuffix(line, " steps.") || strings.HasSuffix(line, " step.")):
			if hasSteps || curState != -1 {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: unexpected checksum header on line %d", i+1)
			}
			rest := strings.TrimPrefix(line, "Perform a diagnostic checksum after ")
			rest = strings.TrimSuffix(rest, " steps.")
			rest = strings.TrimSuffix(rest, " step.")
			n, err := strconv.ParseInt(rest, 10, 64)
			if err != nil || n < 0 {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: invalid step count on line %d", i+1)
			}
			steps = n
			hasSteps = true

		case strings.HasPrefix(line, "In state ") && strings.HasSuffix(line, ":"):
			name := strings.TrimSuffix(strings.TrimPrefix(line, "In state "), ":")
			token, ok := parseDay25StateToken(name)
			if !ok {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: invalid state name on line %d", i+1)
			}
			if _, exists := stateIDs[token]; exists {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: duplicate state %q on line %d", token, i+1)
			}
			curState = len(pendingStates)
			stateIDs[token] = curState
			pendingStates = append(pendingStates, day25PendingState{})
			curVal = -1

		case strings.HasPrefix(line, "If the current value is ") && strings.HasSuffix(line, ":"):
			if curState < 0 {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: value branch outside state block on line %d", i+1)
			}
			valStr := strings.TrimSuffix(strings.TrimPrefix(line, "If the current value is "), ":")
			var val int
			switch valStr {
			case "0":
				val = 0
			case "1":
				val = 1
			default:
				return day25Blueprint{}, fmt.Errorf("y2017 day25: invalid branch value %q on line %d", valStr, i+1)
			}
			if pendingStates[curState].hasBranch[val] {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: duplicate branch %d on line %d", val, i+1)
			}
			pendingStates[curState].hasBranch[val] = true
			curVal = val

		default:
			if curState < 0 || curVal < 0 {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: unexpected line %d: %q", i+1, line)
			}
			if err := parseDay25RuleDirective(line, &pendingStates[curState].branches[curVal]); err != nil {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: line %d: %w", i+1, err)
			}
		}
	}

	if !hasStart {
		return day25Blueprint{}, fmt.Errorf("y2017 day25: missing initial state header")
	}
	if !hasSteps {
		return day25Blueprint{}, fmt.Errorf("y2017 day25: missing diagnostic checksum steps header")
	}
	if len(pendingStates) == 0 {
		return day25Blueprint{}, fmt.Errorf("y2017 day25: no states defined")
	}

	startID, ok := stateIDs[startName]
	if !ok {
		return day25Blueprint{}, fmt.Errorf("y2017 day25: undefined initial state %q", startName)
	}

	transitions := make([][2]day25Rule, len(pendingStates))
	for id, ps := range pendingStates {
		for val := range 2 {
			if !ps.hasBranch[val] {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: state %d missing branch %d", id, val)
			}
			b := ps.branches[val]
			if !b.hasWrite || !b.hasMove || !b.hasNext {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: state %d branch %d incomplete", id, val)
			}
			nextID, exists := stateIDs[b.nextName]
			if !exists {
				return day25Blueprint{}, fmt.Errorf("y2017 day25: undefined next state %q", b.nextName)
			}
			transitions[id][val] = day25Rule{
				write: b.write,
				move:  b.move,
				next:  nextID,
			}
		}
	}

	return day25Blueprint{
		startState:  startID,
		steps:       steps,
		transitions: transitions,
	}, nil
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	bp, err := parseDay25Blueprint(ctx, input)
	if err != nil {
		return "", err
	}
	if bp.steps == 0 {
		return "0", nil
	}

	tape := make([]uint8, 1024)
	cursor := len(tape) / 2
	state := bp.startState

	for step := int64(0); step < bp.steps; step++ {
		if step&65535 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		rule := bp.transitions[state][tape[cursor]]
		tape[cursor] = rule.write
		cursor += rule.move
		if cursor < 0 {
			extra := len(tape)
			grown := make([]uint8, len(tape)+extra)
			copy(grown[extra:], tape)
			tape = grown
			cursor += extra
		} else if cursor >= len(tape) {
			grown := make([]uint8, len(tape)*2)
			copy(grown, tape)
			tape = grown
		}
		state = rule.next
	}

	var checksum int64
	for _, v := range tape {
		checksum += int64(v)
	}
	return strconv.FormatInt(checksum, 10), nil
}

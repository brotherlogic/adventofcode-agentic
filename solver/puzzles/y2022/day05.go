package y2022

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 5, 1, solveDay05Part1)
	registry.Register(2022, 5, 2, solveDay05Part2)
}

type day05Move struct {
	count int
	from  int
	to    int
}

type day05Input struct {
	stacks     [][]byte
	stackIndex map[int]int
	moves      []day05Move
}

func parseDay05StackLabels(labelLine string) (int, map[int]int, error) {
	fields := strings.Fields(labelLine)
	if len(fields) == 0 {
		return 0, nil, fmt.Errorf("y2022 day05: empty stack labels")
	}

	stackIndex := make(map[int]int, len(fields))
	for idx, f := range fields {
		id, err := strconv.Atoi(f)
		if err != nil || id <= 0 {
			return 0, nil, fmt.Errorf("y2022 day05: invalid stack label %q", f)
		}
		if _, exists := stackIndex[id]; exists {
			return 0, nil, fmt.Errorf("y2022 day05: duplicate stack label %d", id)
		}
		stackIndex[id] = idx
	}

	return len(fields), stackIndex, nil
}

func parseDay05Drawing(ctx context.Context, drawingLines []string) ([][]byte, map[int]int, error) {
	if len(drawingLines) == 0 {
		return nil, nil, fmt.Errorf("y2022 day05: missing stack drawing")
	}

	numStacks, stackIndex, err := parseDay05StackLabels(drawingLines[len(drawingLines)-1])
	if err != nil {
		return nil, nil, err
	}

	stacks := make([][]byte, numStacks)
	sawEmpty := make([]bool, numStacks)
	crateRows := drawingLines[:len(drawingLines)-1]

	for rIdx := len(crateRows) - 1; rIdx >= 0; rIdx-- {
		if (len(crateRows)-1-rIdx)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		row := crateRows[rIdx]
		slot := 0
		for pos := 0; pos < len(row); pos += 4 {
			if pos+3 < len(row) && row[pos+3] != ' ' {
				return nil, nil, fmt.Errorf("y2022 day05: invalid separator in crate row %q", row)
			}

			end := pos + 3
			if end > len(row) {
				end = len(row)
			}
			chunk := row[pos:end]

			if strings.Trim(chunk, " ") == "" {
				if slot < numStacks {
					sawEmpty[slot] = true
				}
			} else if pos+2 < len(row) && row[pos] == '[' && row[pos+2] == ']' {
				if slot >= numStacks {
					return nil, nil, fmt.Errorf("y2022 day05: crate in column %d exceeds %d declared stacks", slot+1, numStacks)
				}
				ch := row[pos+1]
				if ch == ' ' || ch == '[' || ch == ']' {
					return nil, nil, fmt.Errorf("y2022 day05: invalid crate label %q", ch)
				}
				if sawEmpty[slot] {
					return nil, nil, fmt.Errorf("y2022 day05: floating crate %q above empty slot in stack %d", ch, slot+1)
				}
				stacks[slot] = append(stacks[slot], ch)
			} else {
				return nil, nil, fmt.Errorf("y2022 day05: malformed crate token %q", chunk)
			}
			slot++
		}

		for ; slot < numStacks; slot++ {
			sawEmpty[slot] = true
		}
	}

	return stacks, stackIndex, nil
}

func parseDay05Input(ctx context.Context, input string) (day05Input, error) {
	if err := ctx.Err(); err != nil {
		return day05Input{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day05Input{}, err
			}
		}
		i++
	}
	if i >= len(lines) {
		return day05Input{}, fmt.Errorf("y2022 day05: empty input")
	}

	var drawingLines []string
	foundSeparator := false
	for ; i < len(lines); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day05Input{}, err
			}
		}
		if strings.TrimSpace(lines[i]) == "" {
			foundSeparator = true
			i++
			break
		}
		drawingLines = append(drawingLines, lines[i])
	}

	if !foundSeparator {
		return day05Input{}, fmt.Errorf("y2022 day05: missing blank separator between drawing and moves")
	}

	stacks, stackIndex, err := parseDay05Drawing(ctx, drawingLines)
	if err != nil {
		return day05Input{}, err
	}

	var moves []day05Move
	for ; i < len(lines); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day05Input{}, err
			}
		}

		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) != 6 || fields[0] != "move" || fields[2] != "from" || fields[4] != "to" {
			return day05Input{}, fmt.Errorf("y2022 day05: invalid move line %q", trimmed)
		}

		count, err := strconv.Atoi(fields[1])
		if err != nil || count < 0 {
			return day05Input{}, fmt.Errorf("y2022 day05: invalid move count in %q", trimmed)
		}
		fromID, err := strconv.Atoi(fields[3])
		if err != nil {
			return day05Input{}, fmt.Errorf("y2022 day05: invalid source stack in %q", trimmed)
		}
		toID, err := strconv.Atoi(fields[5])
		if err != nil {
			return day05Input{}, fmt.Errorf("y2022 day05: invalid destination stack in %q", trimmed)
		}

		if _, ok := stackIndex[fromID]; !ok {
			return day05Input{}, fmt.Errorf("y2022 day05: unknown source stack %d", fromID)
		}
		if _, ok := stackIndex[toID]; !ok {
			return day05Input{}, fmt.Errorf("y2022 day05: unknown destination stack %d", toID)
		}

		moves = append(moves, day05Move{
			count: count,
			from:  fromID,
			to:    toID,
		})
	}

	return day05Input{
		stacks:     stacks,
		stackIndex: stackIndex,
		moves:      moves,
	}, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	return solveDay05(ctx, input, false)
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	return solveDay05(ctx, input, true)
}

func solveDay05(ctx context.Context, input string, preserveOrder bool) (string, error) {
	parsed, err := parseDay05Input(ctx, input)
	if err != nil {
		return "", err
	}

	stacks := parsed.stacks
	for idx, move := range parsed.moves {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		fromIdx := parsed.stackIndex[move.from]
		toIdx := parsed.stackIndex[move.to]

		if move.count > len(stacks[fromIdx]) {
			return "", fmt.Errorf("y2022 day05: cannot move %d crates from stack %d (size %d)", move.count, move.from, len(stacks[fromIdx]))
		}

		if move.count == 0 || fromIdx == toIdx {
			continue
		}

		if preserveOrder {
			split := len(stacks[fromIdx]) - move.count
			stacks[toIdx] = append(stacks[toIdx], stacks[fromIdx][split:]...)
			stacks[fromIdx] = stacks[fromIdx][:split]
			continue
		}

		for step := 0; step < move.count; step++ {
			if step&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}

			n := len(stacks[fromIdx])
			crate := stacks[fromIdx][n-1]
			stacks[fromIdx] = stacks[fromIdx][:n-1]
			stacks[toIdx] = append(stacks[toIdx], crate)
		}
	}

	var b strings.Builder
	for _, stack := range stacks {
		if len(stack) > 0 {
			b.WriteByte(stack[len(stack)-1])
		}
	}

	return b.String(), nil
}

package y2021

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 10, 1, solveDay10Part1)
	registry.Register(2021, 10, 2, solveDay10Part2)
}

func parseDay10Lines(ctx context.Context, input string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	lines := make([]string, 0, len(rawLines))

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		for c := 0; c < len(line); c++ {
			switch line[c] {
			case '(', ')', '[', ']', '{', '}', '<', '>':
			default:
				return nil, fmt.Errorf("y2021 day10: line %d col %d invalid character %q", i+1, c+1, line[c])
			}
		}

		lines = append(lines, line)
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("y2021 day10: empty input")
	}

	return lines, nil
}

func day10ScanLine(line string, stack []byte) (byte, bool, []byte) {
	stack = stack[:0]

	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch ch {
		case '(':
			stack = append(stack, ')')
		case '[':
			stack = append(stack, ']')
		case '{':
			stack = append(stack, '}')
		case '<':
			stack = append(stack, '>')
		default:
			if len(stack) == 0 || stack[len(stack)-1] != ch {
				return ch, true, nil
			}
			stack = stack[:len(stack)-1]
		}
	}

	return 0, false, stack
}

func day10IllegalScore(ch byte) int64 {
	switch ch {
	case ')':
		return 3
	case ']':
		return 57
	case '}':
		return 1197
	case '>':
		return 25137
	default:
		return 0
	}
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines, err := parseDay10Lines(ctx, input)
	if err != nil {
		return "", err
	}

	var totalScore int64
	stack := make([]byte, 0, 128)

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		illegal, corrupted, nextStack := day10ScanLine(line, stack)
		if nextStack != nil {
			stack = nextStack
		}
		if corrupted {
			totalScore += day10IllegalScore(illegal)
		}
	}

	return strconv.FormatInt(totalScore, 10), nil
}

func day10CompletionPoints(ch byte) int64 {
	switch ch {
	case ')':
		return 1
	case ']':
		return 2
	case '}':
		return 3
	case '>':
		return 4
	default:
		return 0
	}
}

func day10CompletionScore(stack []byte) int64 {
	var score int64
	for i := len(stack) - 1; i >= 0; i-- {
		score = score*5 + day10CompletionPoints(stack[i])
	}
	return score
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines, err := parseDay10Lines(ctx, input)
	if err != nil {
		return "", err
	}

	scores := make([]int64, 0, len(lines))
	stack := make([]byte, 0, 128)

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		_, corrupted, nextStack := day10ScanLine(line, stack)
		if corrupted {
			continue
		}
		stack = nextStack
		if len(stack) == 0 {
			continue
		}

		scores = append(scores, day10CompletionScore(stack))
	}

	if len(scores) == 0 {
		return "", fmt.Errorf("y2021 day10: no incomplete lines")
	}

	slices.Sort(scores)
	return strconv.FormatInt(scores[len(scores)/2], 10), nil
}

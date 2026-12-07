package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 8, 1, solveDay08Part1)
	registry.Register(2015, 8, 2, solveDay08Part2)
}

func isDay08HexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func day08MemoryLen(line string) (int, error) {
	if len(line) < 2 || line[0] != '"' || line[len(line)-1] != '"' {
		return 0, fmt.Errorf("string literal must be enclosed in double quotes: %q", line)
	}

	memLen := 0
	for i := 1; i < len(line)-1; {
		switch line[i] {
		case '\\':
			if i+1 >= len(line)-1 {
				return 0, fmt.Errorf("unterminated escape sequence in %q", line)
			}
			switch line[i+1] {
			case '\\', '"':
				memLen++
				i += 2
			case 'x':
				if i+3 >= len(line)-1 || !isDay08HexDigit(line[i+2]) || !isDay08HexDigit(line[i+3]) {
					return 0, fmt.Errorf("invalid hex escape sequence in %q", line)
				}
				memLen++
				i += 4
			default:
				return 0, fmt.Errorf("unknown escape sequence \\%c in %q", line[i+1], line)
			}
		case '"':
			return 0, fmt.Errorf("unescaped quote inside literal %q", line)
		default:
			memLen++
			i++
		}
	}

	return memLen, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	totalDiff := 0
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		memLen, err := day08MemoryLen(line)
		if err != nil {
			return "", fmt.Errorf("y2015 day08: line %d: %w", i+1, err)
		}

		totalDiff += len(line) - memLen
	}

	return strconv.Itoa(totalDiff), nil
}

func day08EncodedLen(line string) (int, error) {
	if _, err := day08MemoryLen(line); err != nil {
		return 0, err
	}

	encodedLen := len(line) + 2
	for i := 0; i < len(line); i++ {
		if line[i] == '"' || line[i] == '\\' {
			encodedLen++
		}
	}

	return encodedLen, nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	totalDiff := 0
	for i, rawLine := range strings.Split(input, "\n") {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		encodedLen, err := day08EncodedLen(line)
		if err != nil {
			return "", fmt.Errorf("y2015 day08: line %d: %w", i+1, err)
		}

		totalDiff += encodedLen - len(line)
	}

	return strconv.Itoa(totalDiff), nil
}

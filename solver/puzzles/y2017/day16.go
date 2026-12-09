package y2017

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day16ProgramCount = 16

type day16MoveKind uint8

const (
	day16Spin day16MoveKind = iota
	day16Exchange
	day16Partner
)

type day16Move struct {
	kind  day16MoveKind
	a     int
	b     int
	progA byte
	progB byte
}

func init() {
	registry.Register(2017, 16, 1, solveDay16Part1)
}

func parseDay16Program(token string, n int) (byte, error) {
	if len(token) != 1 {
		return 0, fmt.Errorf("invalid program name %q", token)
	}
	b := token[0]
	if b < 'a' || b >= 'a'+byte(n) {
		return 0, fmt.Errorf("program %q out of range", token)
	}
	return b, nil
}

func parseDay16Pair(body string) (string, string, error) {
	parts := strings.Split(body, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected two '/' separated operands in %q", body)
	}
	return parts[0], parts[1], nil
}

func parseDay16Moves(input string, n int) ([]day16Move, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2017 day16: empty input")
	}

	tokens := strings.Split(trimmed, ",")
	moves := make([]day16Move, 0, len(tokens))
	for i, raw := range tokens {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			return nil, fmt.Errorf("y2017 day16: empty move at index %d", i)
		}

		body := tok[1:]
		switch tok[0] {
		case 's':
			spin, err := strconv.Atoi(body)
			if err != nil || spin < 0 || spin > n {
				return nil, fmt.Errorf("y2017 day16: invalid spin move %q", tok)
			}
			moves = append(moves, day16Move{kind: day16Spin, a: spin})
		case 'x':
			left, right, err := parseDay16Pair(body)
			if err != nil {
				return nil, fmt.Errorf("y2017 day16: invalid exchange move %q: %w", tok, err)
			}
			posA, errA := strconv.Atoi(left)
			posB, errB := strconv.Atoi(right)
			if errA != nil || errB != nil || posA < 0 || posA >= n || posB < 0 || posB >= n {
				return nil, fmt.Errorf("y2017 day16: exchange indices out of range in %q", tok)
			}
			moves = append(moves, day16Move{kind: day16Exchange, a: posA, b: posB})
		case 'p':
			left, right, err := parseDay16Pair(body)
			if err != nil {
				return nil, fmt.Errorf("y2017 day16: invalid partner move %q: %w", tok, err)
			}
			progA, errA := parseDay16Program(left, n)
			progB, errB := parseDay16Program(right, n)
			if errA != nil || errB != nil {
				return nil, fmt.Errorf("y2017 day16: invalid partner names in %q", tok)
			}
			moves = append(moves, day16Move{kind: day16Partner, progA: progA, progB: progB})
		default:
			return nil, fmt.Errorf("y2017 day16: unknown move %q", tok)
		}
	}

	return moves, nil
}

func danceDay16(ctx context.Context, n int, moves []day16Move) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	line := make([]byte, n)
	for i := 0; i < n; i++ {
		line[i] = 'a' + byte(i)
	}
	buf := make([]byte, n)

	for i, mv := range moves {
		if i&0x3FF == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		switch mv.kind {
		case day16Spin:
			if mv.a > 0 && mv.a < n {
				copy(buf[:mv.a], line[n-mv.a:])
				copy(buf[mv.a:], line[:n-mv.a])
				line, buf = buf, line
			}
		case day16Exchange:
			line[mv.a], line[mv.b] = line[mv.b], line[mv.a]
		case day16Partner:
			idxA := bytes.IndexByte(line, mv.progA)
			idxB := bytes.IndexByte(line, mv.progB)
			if idxA < 0 || idxB < 0 {
				return "", fmt.Errorf("y2017 day16: program missing during partner move %c/%c", mv.progA, mv.progB)
			}
			line[idxA], line[idxB] = line[idxB], line[idxA]
		}
	}

	return string(line), nil
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	moves, err := parseDay16Moves(input, day16ProgramCount)
	if err != nil {
		return "", err
	}

	return danceDay16(ctx, day16ProgramCount, moves)
}

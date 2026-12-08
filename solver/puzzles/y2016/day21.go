package y2016

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 21, 1, solveDay21Part1)
	registry.Register(2016, 21, 2, solveDay21Part2)
}

type day21OpKind int

const (
	opSwapPosition day21OpKind = iota
	opSwapLetter
	opRotateLeft
	opRotateRight
	opRotateBased
	opReverse
	opMove
)

type day21Op struct {
	kind day21OpKind
	x    int
	y    int
	a    byte
	b    byte
}

func parseNonNegativeInt(s string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("expected non-negative integer, got %q", s)
	}
	return v, nil
}

func parseSingleByte(s string) (byte, error) {
	if len(s) != 1 {
		return 0, fmt.Errorf("expected single-byte letter, got %q", s)
	}
	return s[0], nil
}

func parseDay21Line(line string) (day21Op, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return day21Op{}, errors.New("empty instruction")
	}

	switch fields[0] {
	case "swap":
		if len(fields) == 6 && fields[1] == "position" && fields[3] == "with" && fields[4] == "position" {
			x, err := parseNonNegativeInt(fields[2])
			if err != nil {
				return day21Op{}, err
			}
			y, err := parseNonNegativeInt(fields[5])
			if err != nil {
				return day21Op{}, err
			}
			return day21Op{kind: opSwapPosition, x: x, y: y}, nil
		}
		if len(fields) == 6 && fields[1] == "letter" && fields[3] == "with" && fields[4] == "letter" {
			a, err := parseSingleByte(fields[2])
			if err != nil {
				return day21Op{}, err
			}
			b, err := parseSingleByte(fields[5])
			if err != nil {
				return day21Op{}, err
			}
			return day21Op{kind: opSwapLetter, a: a, b: b}, nil
		}

	case "rotate":
		if len(fields) == 4 && (fields[1] == "left" || fields[1] == "right") && (fields[3] == "step" || fields[3] == "steps") {
			steps, err := parseNonNegativeInt(fields[2])
			if err != nil {
				return day21Op{}, err
			}
			kind := opRotateLeft
			if fields[1] == "right" {
				kind = opRotateRight
			}
			return day21Op{kind: kind, x: steps}, nil
		}
		if len(fields) == 7 && fields[1] == "based" && fields[2] == "on" && fields[3] == "position" && fields[4] == "of" && fields[5] == "letter" {
			a, err := parseSingleByte(fields[6])
			if err != nil {
				return day21Op{}, err
			}
			return day21Op{kind: opRotateBased, a: a}, nil
		}

	case "reverse":
		if len(fields) == 5 && fields[1] == "positions" && fields[3] == "through" {
			x, err := parseNonNegativeInt(fields[2])
			if err != nil {
				return day21Op{}, err
			}
			y, err := parseNonNegativeInt(fields[4])
			if err != nil {
				return day21Op{}, err
			}
			if x > y {
				return day21Op{}, fmt.Errorf("reverse start %d exceeds end %d", x, y)
			}
			return day21Op{kind: opReverse, x: x, y: y}, nil
		}

	case "move":
		if len(fields) == 6 && fields[1] == "position" && fields[3] == "to" && fields[4] == "position" {
			x, err := parseNonNegativeInt(fields[2])
			if err != nil {
				return day21Op{}, err
			}
			y, err := parseNonNegativeInt(fields[5])
			if err != nil {
				return day21Op{}, err
			}
			return day21Op{kind: opMove, x: x, y: y}, nil
		}
	}

	return day21Op{}, fmt.Errorf("unrecognized instruction %q", line)
}

// parseDay21Ops parses newline-delimited scrambling instructions.
func parseDay21Ops(input string) ([]day21Op, error) {
	lines := strings.Split(input, "\n")
	ops := make([]day21Op, 0, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		op, err := parseDay21Line(line)
		if err != nil {
			return nil, fmt.Errorf("y2016 day21: line %d: %w", i+1, err)
		}
		ops = append(ops, op)
	}

	if len(ops) == 0 {
		return nil, errors.New("y2016 day21: empty input")
	}

	return ops, nil
}

func rotateBasedSteps(idx int) int {
	steps := 1 + idx
	if idx >= 4 {
		steps++
	}
	return steps
}

func rotateRightInPlace(b []byte, steps int) {
	n := len(b)
	if n == 0 {
		return
	}
	k := ((steps % n) + n) % n
	if k == 0 {
		return
	}
	slices.Reverse(b)
	slices.Reverse(b[:k])
	slices.Reverse(b[k:])
}

func applyDay21Op(b []byte, op day21Op) error {
	n := len(b)
	switch op.kind {
	case opSwapPosition:
		if op.x < 0 || op.x >= n || op.y < 0 || op.y >= n {
			return fmt.Errorf("y2016 day21: swap position (%d, %d) out of range [0, %d)", op.x, op.y, n)
		}
		b[op.x], b[op.y] = b[op.y], b[op.x]

	case opSwapLetter:
		if bytes.IndexByte(b, op.a) < 0 || bytes.IndexByte(b, op.b) < 0 {
			return fmt.Errorf("y2016 day21: swap letter (%q, %q) not found in %q", op.a, op.b, b)
		}
		if op.a == op.b {
			return nil
		}
		for i, ch := range b {
			switch ch {
			case op.a:
				b[i] = op.b
			case op.b:
				b[i] = op.a
			}
		}

	case opRotateLeft:
		rotateRightInPlace(b, -op.x)

	case opRotateRight:
		rotateRightInPlace(b, op.x)

	case opRotateBased:
		idx := bytes.IndexByte(b, op.a)
		if idx < 0 {
			return fmt.Errorf("y2016 day21: rotate based letter %q not found in %q", op.a, b)
		}
		rotateRightInPlace(b, rotateBasedSteps(idx))

	case opReverse:
		if op.x < 0 || op.x > op.y || op.y >= n {
			return fmt.Errorf("y2016 day21: reverse positions (%d, %d) out of range [0, %d)", op.x, op.y, n)
		}
		slices.Reverse(b[op.x : op.y+1])

	case opMove:
		if op.x < 0 || op.x >= n || op.y < 0 || op.y >= n {
			return fmt.Errorf("y2016 day21: move position (%d, %d) out of range [0, %d)", op.x, op.y, n)
		}
		ch := b[op.x]
		if op.x < op.y {
			copy(b[op.x:op.y], b[op.x+1:op.y+1])
		} else if op.x > op.y {
			copy(b[op.y+1:op.x+1], b[op.y:op.x])
		}
		b[op.y] = ch

	default:
		return fmt.Errorf("y2016 day21: unknown operation kind %d", op.kind)
	}
	return nil
}

// scrambleDay21 applies a sequence of scrambling operations to start.
func scrambleDay21(ctx context.Context, start string, ops []day21Op) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	buf := []byte(start)
	for _, op := range ops {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := applyDay21Op(buf, op); err != nil {
			return "", err
		}
	}
	return string(buf), nil
}

func applyInverseDay21Op(b []byte, op day21Op) error {
	switch op.kind {
	case opSwapPosition, opSwapLetter, opReverse:
		return applyDay21Op(b, op)

	case opRotateLeft:
		rotateRightInPlace(b, op.x)

	case opRotateRight:
		rotateRightInPlace(b, -op.x)

	case opMove:
		return applyDay21Op(b, day21Op{kind: opMove, x: op.y, y: op.x})

	case opRotateBased:
		idx := bytes.IndexByte(b, op.a)
		if idx < 0 {
			return fmt.Errorf("y2016 day21: rotate based letter %q not found in %q", op.a, b)
		}
		n := len(b)
		matches := 0
		foundSteps := 0
		for orig := 0; orig < n; orig++ {
			steps := rotateBasedSteps(orig)
			if (orig+steps)%n == idx {
				matches++
				foundSteps = steps
			}
		}
		if matches == 0 {
			return fmt.Errorf("y2016 day21: no inverse for rotate based letter %q at index %d (len %d)", op.a, idx, n)
		}
		if matches > 1 {
			return fmt.Errorf("y2016 day21: ambiguous inverse for rotate based letter %q at index %d (len %d)", op.a, idx, n)
		}
		rotateRightInPlace(b, -foundSteps)

	default:
		return fmt.Errorf("y2016 day21: unknown operation kind %d", op.kind)
	}
	return nil
}

// unscrambleDay21 reverses a sequence of scrambling operations on scrambled.
func unscrambleDay21(ctx context.Context, scrambled string, ops []day21Op) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	buf := []byte(scrambled)
	for i := len(ops) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := applyInverseDay21Op(buf, ops[i]); err != nil {
			return "", err
		}
	}
	return string(buf), nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ops, err := parseDay21Ops(input)
	if err != nil {
		return "", err
	}

	return scrambleDay21(ctx, "abcdefgh", ops)
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ops, err := parseDay21Ops(input)
	if err != nil {
		return "", err
	}

	return unscrambleDay21(ctx, "fbgdceah", ops)
}

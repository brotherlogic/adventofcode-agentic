package y2015

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day10Part1Iterations = 40
	day10Part2Iterations = 50
)

func init() {
	registry.Register(2015, 10, 1, solveDay10Part1)
	registry.Register(2015, 10, 2, solveDay10Part2)
}

func parseDay10Input(ctx context.Context, input string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2015 day10: empty input")
	}

	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b < '0' || b > '9' {
			return nil, fmt.Errorf("y2015 day10: invalid non-digit byte %q", b)
		}
	}

	return []byte(trimmed), nil
}

// lookAndSayStep applies one look-and-say pass over cur, reusing dst when it has sufficient capacity.
func lookAndSayStep(ctx context.Context, cur, dst []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	need := len(cur)*14/10 + 16
	if cap(dst) < need {
		dst = make([]byte, 0, need)
	} else {
		dst = dst[:0]
	}

	n := len(cur)
	for i := 0; i < n; {
		if i&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ch := cur[i]
		j := i + 1
		for j < n && cur[j] == ch {
			j++
		}

		count := j - i
		if count < 10 {
			dst = append(dst, byte('0'+count), ch)
		} else {
			dst = strconv.AppendInt(dst, int64(count), 10)
			dst = append(dst, ch)
		}
		i = j
	}

	return dst, nil
}

// lookAndSayLength returns the sequence length after applying look-and-say iterations times.
func lookAndSayLength(ctx context.Context, seed []byte, iterations int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if iterations < 0 {
		return 0, fmt.Errorf("y2015 day10: negative iterations %d", iterations)
	}

	cur := append([]byte(nil), seed...)
	var next []byte
	var err error
	for range iterations {
		next, err = lookAndSayStep(ctx, cur, next)
		if err != nil {
			return 0, err
		}
		cur, next = next, cur
	}

	return len(cur), nil
}

func solveDay10(ctx context.Context, input string, iterations int) (string, error) {
	seed, err := parseDay10Input(ctx, input)
	if err != nil {
		return "", err
	}

	length, err := lookAndSayLength(ctx, seed, iterations)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(length), nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	return solveDay10(ctx, input, day10Part1Iterations)
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	return solveDay10(ctx, input, day10Part2Iterations)
}

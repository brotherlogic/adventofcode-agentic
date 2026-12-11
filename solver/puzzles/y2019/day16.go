package y2019

import (
	"context"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day16Part1Phases  = 100
	day16OutputDigits = 8
)

func init() {
	registry.Register(2019, 16, 1, solveDay16Part1)
}

func parseDay16Digits(input string) ([]int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2019 day16: empty input")
	}

	digits := make([]int, len(trimmed))
	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b < '0' || b > '9' {
			return nil, fmt.Errorf("y2019 day16: invalid digit %q at index %d", b, i)
		}
		digits[i] = int(b - '0')
	}
	return digits, nil
}

func runDay16FFT(ctx context.Context, digits []int, phases int) ([]int, error) {
	if phases < 0 {
		return nil, fmt.Errorf("y2019 day16: negative phases %d", phases)
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	n := len(digits)
	cur := make([]int, n)
	copy(cur, digits)
	next := make([]int, n)
	prefix := make([]int64, n+1)

	for phase := 0; phase < phases; phase++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		prefix[0] = 0
		for i, d := range cur {
			prefix[i+1] = prefix[i] + int64(d)
		}

		for i := 0; i < n; i++ {
			k := i + 1
			var sum int64
			for pos := k - 1; pos < n; pos += 4 * k {
				end := pos + k
				if end > n {
					end = n
				}
				sum += prefix[end] - prefix[pos]

				negStart := pos + 2*k
				if negStart < n {
					negEnd := negStart + k
					if negEnd > n {
						negEnd = n
					}
					sum -= prefix[negEnd] - prefix[negStart]
				}
			}
			if sum < 0 {
				sum = -sum
			}
			next[i] = int(sum % 10)
		}

		cur, next = next, cur
	}

	return cur, nil
}

func formatDay16Digits(digits []int) string {
	var b strings.Builder
	b.Grow(len(digits))
	for _, d := range digits {
		b.WriteByte(byte('0' + d))
	}
	return b.String()
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	digits, err := parseDay16Digits(input)
	if err != nil {
		return "", err
	}
	if len(digits) < day16OutputDigits {
		return "", fmt.Errorf("y2019 day16: expected at least %d digits, got %d", day16OutputDigits, len(digits))
	}

	out, err := runDay16FFT(ctx, digits, day16Part1Phases)
	if err != nil {
		return "", err
	}
	return formatDay16Digits(out[:day16OutputDigits]), nil
}

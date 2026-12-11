package y2019

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day16Part1Phases  = 100
	day16Part2Phases  = 100
	day16Part2Repeat  = 10000
	day16OutputDigits = 8
	day16OffsetDigits = 7
)

func init() {
	registry.Register(2019, 16, 1, solveDay16Part1)
	registry.Register(2019, 16, 2, solveDay16Part2)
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

func parseDay16Offset(digits []int) (int, error) {
	if len(digits) < day16OffsetDigits {
		return 0, fmt.Errorf("y2019 day16: expected at least %d digits for offset, got %d", day16OffsetDigits, len(digits))
	}
	offset := 0
	for i := 0; i < day16OffsetDigits; i++ {
		offset = offset*10 + digits[i]
	}
	return offset, nil
}

func runDay16RepeatedFFT(ctx context.Context, digits []int, repeat, phases, offset, outLen int) ([]int, error) {
	if len(digits) == 0 {
		return nil, fmt.Errorf("y2019 day16: empty input")
	}
	if repeat < 1 {
		return nil, fmt.Errorf("y2019 day16: invalid repeat count %d", repeat)
	}
	if phases < 0 {
		return nil, fmt.Errorf("y2019 day16: negative phases %d", phases)
	}
	if offset < 0 || outLen < 0 {
		return nil, fmt.Errorf("y2019 day16: negative offset (%d) or output length (%d)", offset, outLen)
	}
	if len(digits) > math.MaxInt/repeat {
		return nil, fmt.Errorf("y2019 day16: repeated signal length overflows int")
	}
	totalLen := len(digits) * repeat
	if offset > totalLen || outLen > totalLen-offset {
		return nil, fmt.Errorf("y2019 day16: offset %d + output %d exceeds signal length %d", offset, outLen, totalLen)
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	// For indices in the second half of the signal, the FFT pattern has 0s before
	// index i and +1s from i through totalLen-1, so each phase is a suffix sum mod 10.
	if offset >= totalLen/2 {
		tailLen := totalLen - offset
		tail := make([]byte, tailLen)
		baseLen := len(digits)
		for t := 0; t < tailLen; t++ {
			tail[t] = byte(digits[(offset+t)%baseLen])
		}

		for phase := 0; phase < phases; phase++ {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			var sum byte
			for j := tailLen - 1; j >= 0; j-- {
				sum += tail[j]
				if sum >= 10 {
					sum -= 10
				}
				tail[j] = sum
			}
		}

		res := make([]int, outLen)
		for i := 0; i < outLen; i++ {
			res[i] = int(tail[i])
		}
		return res, nil
	}

	expanded := make([]int, totalLen)
	for r := 0; r < repeat; r++ {
		copy(expanded[r*len(digits):], digits)
	}
	out, err := runDay16FFT(ctx, expanded, phases)
	if err != nil {
		return nil, err
	}
	return out[offset : offset+outLen], nil
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	digits, err := parseDay16Digits(input)
	if err != nil {
		return "", err
	}
	offset, err := parseDay16Offset(digits)
	if err != nil {
		return "", err
	}
	out, err := runDay16RepeatedFFT(ctx, digits, day16Part2Repeat, day16Part2Phases, offset, day16OutputDigits)
	if err != nil {
		return "", err
	}
	return formatDay16Digits(out), nil
}

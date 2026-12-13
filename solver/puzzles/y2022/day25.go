package y2022

import (
	"context"
	"fmt"
	"math/big"
	"slices"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 25, 1, solveDay25Part1)
}

var snafuDigitValues = [256]int8{}

func init() {
	for i := range snafuDigitValues {
		snafuDigitValues[i] = 127
	}
	snafuDigitValues['2'] = 2
	snafuDigitValues['1'] = 1
	snafuDigitValues['0'] = 0
	snafuDigitValues['-'] = -1
	snafuDigitValues['='] = -2
}

// parseSNAFU converts a balanced base-5 (SNAFU) string into an arbitrary-precision integer.
func parseSNAFU(ctx context.Context, s string) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("y2022 day25: empty SNAFU number")
	}

	five := big.NewInt(5)
	val := new(big.Int)
	digit := new(big.Int)

	for i := 0; i < len(s); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		d := snafuDigitValues[s[i]]
		if d == 127 {
			return nil, fmt.Errorf("y2022 day25: invalid SNAFU digit %q in %q", s[i], s)
		}
		val.Mul(val, five)
		digit.SetInt64(int64(d))
		val.Add(val, digit)
	}

	return val, nil
}

// formatSNAFU encodes an arbitrary-precision integer into balanced base-5 (SNAFU) notation.
func formatSNAFU(n *big.Int) string {
	if n.Sign() == 0 {
		return "0"
	}

	one := big.NewInt(1)
	five := big.NewInt(5)
	q := new(big.Int).Set(n)
	rem := new(big.Int)
	var digits []byte

	for q.Sign() != 0 {
		q.QuoRem(q, five, rem)
		switch rem.Int64() {
		case 3:
			digits = append(digits, '=')
			q.Add(q, one)
		case 4:
			digits = append(digits, '-')
			q.Add(q, one)
		case -3:
			digits = append(digits, '2')
			q.Sub(q, one)
		case -4:
			digits = append(digits, '1')
			q.Sub(q, one)
		case -2:
			digits = append(digits, '=')
		case -1:
			digits = append(digits, '-')
		case 0:
			digits = append(digits, '0')
		case 1:
			digits = append(digits, '1')
		case 2:
			digits = append(digits, '2')
		}
	}

	slices.Reverse(digits)
	return string(digits)
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	sum := new(big.Int)
	count := 0
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		val, err := parseSNAFU(ctx, line)
		if err != nil {
			return "", fmt.Errorf("line %d: %w", i+1, err)
		}
		sum.Add(sum, val)
		count++
	}

	if count == 0 {
		return "", fmt.Errorf("y2022 day25: empty input")
	}

	return formatSNAFU(sum), nil
}

package y2015

import (
	"context"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day25InitialCode int64 = 20151125
	day25Multiplier  int64 = 252533
	day25Modulus     int64 = 33554393
)

var (
	day25RowPattern = regexp.MustCompile(`(?i)\brow\b\s*(?:[:=]\s*)?([+-]?\d+(?:\.\d+)?)\b`)
	day25ColPattern = regexp.MustCompile(`(?i)\bcol(?:umn)?\b\s*(?:[:=]\s*)?([+-]?\d+(?:\.\d+)?)\b`)
)

func init() {
	registry.Register(2015, 25, 1, solveDay25Part1)
}

func parseDay25Field(input, label string, pattern *regexp.Regexp) (int64, error) {
	matches := pattern.FindAllStringSubmatch(input, -1)
	if len(matches) == 0 {
		return 0, fmt.Errorf("y2015 day25: missing %s coordinate", label)
	}
	if len(matches) > 1 {
		return 0, fmt.Errorf("y2015 day25: expected 1 %s coordinate, found %d", label, len(matches))
	}

	val, err := strconv.ParseInt(matches[0][1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("y2015 day25: invalid %s coordinate %q: %w", label, matches[0][1], err)
	}
	if val <= 0 {
		return 0, fmt.Errorf("y2015 day25: %s coordinate must be positive, got %d", label, val)
	}
	return val, nil
}

func parseDay25Coordinates(ctx context.Context, input string) (int64, int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if strings.TrimSpace(input) == "" {
		return 0, 0, fmt.Errorf("y2015 day25: empty input")
	}

	row, err := parseDay25Field(input, "row", day25RowPattern)
	if err != nil {
		return 0, 0, err
	}
	col, err := parseDay25Field(input, "column", day25ColPattern)
	if err != nil {
		return 0, 0, err
	}
	return row, col, nil
}

// day25CodeIndex returns the 1-based diagonal sequence index for (row, col).
func day25CodeIndex(row, col int64) *big.Int {
	d := big.NewInt(row)
	d.Add(d, big.NewInt(col))
	d.Sub(d, big.NewInt(1))

	dMinusOne := new(big.Int).Sub(d, big.NewInt(1))
	n := new(big.Int).Mul(dMinusOne, d)
	n.Div(n, big.NewInt(2))
	n.Add(n, big.NewInt(col))
	return n
}

func day25CodeAt(ctx context.Context, row, col int64) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if row <= 0 || col <= 0 {
		return 0, fmt.Errorf("y2015 day25: coordinates must be positive, got row=%d col=%d", row, col)
	}

	exp := day25CodeIndex(row, col)
	exp.Sub(exp, big.NewInt(1))

	mod := big.NewInt(day25Modulus)
	pow := new(big.Int).Exp(big.NewInt(day25Multiplier), exp, mod)

	code := new(big.Int).Mul(big.NewInt(day25InitialCode), pow)
	code.Mod(code, mod)
	return code.Int64(), nil
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	row, col, err := parseDay25Coordinates(ctx, input)
	if err != nil {
		return "", err
	}

	code, err := day25CodeAt(ctx, row, col)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(code, 10), nil
}

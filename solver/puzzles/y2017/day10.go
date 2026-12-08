package y2017

import (
	"context"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2017, 10, 1, solveDay10Part1)
	registry.Register(2017, 10, 2, solveDay10Part2)
}

func parseDay10Lengths(input string, listSize int) ([]int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2017 day10: empty input")
	}

	parts := strings.Split(trimmed, ",")
	lengths := make([]int, 0, len(parts))
	for i, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			return nil, fmt.Errorf("y2017 day10: empty length at index %d", i)
		}
		v, err := strconv.Atoi(token)
		if err != nil {
			return nil, fmt.Errorf("y2017 day10: invalid length %q at index %d: %w", token, i, err)
		}
		if v < 0 || v > listSize {
			return nil, fmt.Errorf("y2017 day10: length %d out of range [0, %d] at index %d", v, listSize, i)
		}
		lengths = append(lengths, v)
	}

	return lengths, nil
}

func knotHashRound(ctx context.Context, list []int, lengths []int, pos, skip int) (int, int, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	n := len(list)
	if n == 0 {
		return 0, 0, fmt.Errorf("y2017 day10: list must not be empty")
	}

	step := 0
	for idx, l := range lengths {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}
		step++

		if l < 0 || l > n {
			return 0, 0, fmt.Errorf("y2017 day10: length %d out of range [0, %d] at index %d", l, n, idx)
		}

		for i := 0; i < l/2; i++ {
			a := (pos + i) % n
			b := (pos + l - 1 - i) % n
			list[a], list[b] = list[b], list[a]
		}

		pos = (pos + l + skip) % n
		skip++
	}

	return pos, skip, nil
}

func solveDay10Part1WithSize(ctx context.Context, input string, listSize int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if listSize < 2 {
		return "", fmt.Errorf("y2017 day10: list size %d must be at least 2", listSize)
	}

	lengths, err := parseDay10Lengths(input, listSize)
	if err != nil {
		return "", err
	}

	list := make([]int, listSize)
	for i := range list {
		list[i] = i
	}

	if _, _, err := knotHashRound(ctx, list, lengths, 0, 0); err != nil {
		return "", err
	}

	return strconv.FormatInt(int64(list[0])*int64(list[1]), 10), nil
}

func solveDay10Part1(ctx context.Context, input string) (string, error) {
	return solveDay10Part1WithSize(ctx, input, 256)
}

var knotHashLengthSuffix = [...]int{17, 31, 73, 47, 23}

func parseDay10ASCIILengths(input string) []int {
	trimmed := strings.TrimSpace(input)
	lengths := make([]int, 0, len(trimmed)+len(knotHashLengthSuffix))
	for i := 0; i < len(trimmed); i++ {
		lengths = append(lengths, int(trimmed[i]))
	}
	lengths = append(lengths, knotHashLengthSuffix[:]...)
	return lengths
}

func knotDenseHash(sparse []int) ([16]byte, error) {
	var dense [16]byte
	if len(sparse) != 256 {
		return dense, fmt.Errorf("y2017 day10: sparse hash length %d must be 256", len(sparse))
	}
	for block := 0; block < 16; block++ {
		xor := 0
		base := block * 16
		for j := 0; j < 16; j++ {
			xor ^= sparse[base+j]
		}
		dense[block] = byte(xor)
	}
	return dense, nil
}

func knotHash(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lengths := parseDay10ASCIILengths(input)
	list := make([]int, 256)
	for i := range list {
		list[i] = i
	}

	pos, skip := 0, 0
	for round := 0; round < 64; round++ {
		var err error
		pos, skip, err = knotHashRound(ctx, list, lengths, pos, skip)
		if err != nil {
			return "", err
		}
	}

	dense, err := knotDenseHash(list)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(dense[:]), nil
}

func solveDay10Part2(ctx context.Context, input string) (string, error) {
	return knotHash(ctx, input)
}

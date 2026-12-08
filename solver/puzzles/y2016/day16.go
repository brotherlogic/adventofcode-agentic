package y2016

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 16, 1, solveDay16Part1)
}

const day16Part1DiskLen = 272

func parseDay16Input(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", errors.New("y2016 day16: empty input")
	}

	for i := 0; i < len(s); i++ {
		if s[i] != '0' && s[i] != '1' {
			return "", fmt.Errorf("y2016 day16: invalid character %q at index %d", s[i], i)
		}
	}

	return s, nil
}

func day16DragonStep(a []byte) []byte {
	n := len(a)
	out := make([]byte, 2*n+1)
	copy(out, a)
	out[n] = '0'
	for i := 0; i < n; i++ {
		if a[n-1-i] == '0' {
			out[n+1+i] = '1'
		} else {
			out[n+1+i] = '0'
		}
	}
	return out
}

func day16FillDisk(ctx context.Context, seed string, diskLen int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if diskLen <= 0 {
		return nil, fmt.Errorf("y2016 day16: invalid disk length %d", diskLen)
	}

	data := []byte(seed)
	for len(data) < diskLen {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data = day16DragonStep(data)
	}

	return data[:diskLen], nil
}

func day16Checksum(ctx context.Context, data []byte) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("y2016 day16: empty data for checksum")
	}

	cur := append([]byte(nil), data...)
	for len(cur)%2 == 0 {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		half := len(cur) / 2
		for i := 0; i < half; i++ {
			if cur[2*i] == cur[2*i+1] {
				cur[i] = '1'
			} else {
				cur[i] = '0'
			}
		}
		cur = cur[:half]
	}

	return string(cur), nil
}

func solveDay16(ctx context.Context, input string, diskLen int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	seed, err := parseDay16Input(input)
	if err != nil {
		return "", err
	}

	data, err := day16FillDisk(ctx, seed, diskLen)
	if err != nil {
		return "", err
	}

	return day16Checksum(ctx, data)
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	return solveDay16(ctx, input, day16Part1DiskLen)
}

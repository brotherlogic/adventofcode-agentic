package y2016

import (
	"context"
	"errors"
	"fmt"
	"math/bits"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 16, 1, solveDay16Part1)
	registry.Register(2016, 16, 2, solveDay16Part2)
}

const (
	day16Part1DiskLen = 272
	day16Part2DiskLen = 35651584
)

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

// day16DragonOnes returns the number of '1' bits among the first m dragon-curve
// separator bits d_1..d_m (1-indexed).
func day16DragonOnes(m int) int {
	total := 0
	for m > 0 {
		mid := 1 << (bits.Len(uint(m)) - 1)
		total += m - mid
		m = 2*mid - m - 1
	}
	return total
}

// day16PrefixOnes returns the number of '1' bits in the first pos bits of the
// dragon-expanded disk seeded by sPrefix / rPrefix.
func day16PrefixOnes(pos int, sPrefix, rPrefix []int) int {
	n := len(sPrefix) - 1
	period := n + 1
	full := pos / period
	rem := pos % period
	evenPeriods := (full + 1) / 2
	oddPeriods := full / 2
	ones := evenPeriods*sPrefix[n] + oddPeriods*rPrefix[n] + day16DragonOnes(full)
	if full%2 == 0 {
		ones += sPrefix[rem]
	} else {
		ones += rPrefix[rem]
	}
	return ones
}

func solveDay16(ctx context.Context, input string, diskLen int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if diskLen <= 0 {
		return "", fmt.Errorf("y2016 day16: invalid disk length %d", diskLen)
	}

	seed, err := parseDay16Input(input)
	if err != nil {
		return "", err
	}

	n := len(seed)
	sPrefix := make([]int, n+1)
	rPrefix := make([]int, n+1)
	for i := 0; i < n; i++ {
		sPrefix[i+1] = sPrefix[i]
		if seed[i] == '1' {
			sPrefix[i+1]++
		}
		rPrefix[i+1] = rPrefix[i]
		if seed[n-1-i] == '0' {
			rPrefix[i+1]++
		}
	}

	chunkSize := diskLen & -diskLen
	outLen := diskLen / chunkSize
	out := make([]byte, outLen)

	prev := 0
	for i := 0; i < outLen; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		cur := day16PrefixOnes((i+1)*chunkSize, sPrefix, rPrefix)
		ones := cur - prev
		prev = cur
		if chunkSize == 1 {
			if ones == 1 {
				out[i] = '1'
			} else {
				out[i] = '0'
			}
		} else if ones%2 == 0 {
			out[i] = '1'
		} else {
			out[i] = '0'
		}
	}

	return string(out), nil
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	return solveDay16(ctx, input, day16Part1DiskLen)
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	return solveDay16(ctx, input, day16Part2DiskLen)
}

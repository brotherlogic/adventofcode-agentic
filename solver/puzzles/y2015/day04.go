package y2015

import (
	"context"
	"crypto/md5"
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 4, 1, solveDay04Part1)
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	key := strings.TrimSpace(input)
	if key == "" {
		return "", errors.New("y2015 day04 part1: empty secret key")
	}

	buf := make([]byte, len(key), len(key)+20)
	copy(buf, key)

	for n := int64(1); ; n++ {
		if n&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		candidate := strconv.AppendInt(buf[:len(key)], n, 10)
		sum := md5.Sum(candidate)
		if sum[0] == 0 && sum[1] == 0 && sum[2]&0xf0 == 0 {
			return strconv.FormatInt(n, 10), nil
		}
		if n == math.MaxInt64 {
			break
		}
	}

	return "", errors.New("y2015 day04 part1: no matching hash found")
}

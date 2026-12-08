package y2016

import (
	"context"
	"crypto/md5"
	"errors"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 14, 1, solveDay14Part1)
}

const day14Lookahead = 1000

type day14HashInfo struct {
	triplet   int8
	quintMask uint16
}

func parseDay14Salt(input string) (string, error) {
	salt := strings.TrimSpace(input)
	if salt == "" {
		return "", errors.New("y2016 day14: empty salt")
	}
	return salt, nil
}

func day14ScanDigest(sum [md5.Size]byte) day14HashInfo {
	triplet := int8(-1)
	var quintMask uint16
	var prev byte = 0xff
	runLen := 0

	for i := range md5.Size * 2 {
		b := sum[i/2]
		var nib byte
		if i&1 == 0 {
			nib = b >> 4
		} else {
			nib = b & 0x0f
		}

		if nib == prev {
			runLen++
		} else {
			prev = nib
			runLen = 1
		}

		if runLen == 3 && triplet < 0 {
			triplet = int8(nib)
		}
		if runLen == 5 {
			quintMask |= uint16(1) << nib
		}
	}

	return day14HashInfo{
		triplet:   triplet,
		quintMask: quintMask,
	}
}

func day14NthKeyIndex(ctx context.Context, salt string, targetKeys int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if targetKeys <= 0 {
		return 0, errors.New("y2016 day14: targetKeys must be positive")
	}

	buf := make([]byte, len(salt), len(salt)+20)
	copy(buf, salt)

	computeInfo := func(idx int) day14HashInfo {
		candidate := strconv.AppendInt(buf[:len(salt)], int64(idx), 10)
		return day14ScanDigest(md5.Sum(candidate))
	}

	const ringLen = day14Lookahead + 1
	var ring [ringLen]day14HashInfo
	var quintCount [16]int

	addQuints := func(mask uint16, delta int) {
		for m := mask; m != 0; m &= m - 1 {
			quintCount[bits.TrailingZeros16(m)] += delta
		}
	}

	ring[0] = computeInfo(0)
	for k := 1; k <= day14Lookahead; k++ {
		if k&0xFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		info := computeInfo(k)
		ring[k] = info
		addQuints(info.quintMask, 1)
	}

	found := 0
	for i := 0; ; i++ {
		if i&0x3FF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := ring[i%ringLen]
		if cur.triplet >= 0 && quintCount[cur.triplet] > 0 {
			found++
			if found == targetKeys {
				return i, nil
			}
		}

		leaving := ring[(i+1)%ringLen]
		addQuints(leaving.quintMask, -1)

		enteringIdx := i + ringLen
		entering := computeInfo(enteringIdx)
		ring[enteringIdx%ringLen] = entering
		addQuints(entering.quintMask, 1)
	}
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	salt, err := parseDay14Salt(input)
	if err != nil {
		return "", err
	}

	idx, err := day14NthKeyIndex(ctx, salt, 64)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(idx), nil
}

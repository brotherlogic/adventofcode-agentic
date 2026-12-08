package y2016

import (
	"context"
	"crypto/md5"
	"errors"
	"math/bits"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 14, 1, solveDay14Part1)
	registry.Register(2016, 14, 2, solveDay14Part2)
}

const (
	day14Lookahead        = 1000
	day14Part2ExtraHashes = 2016
	day14HexDigits        = "0123456789abcdef"
	day14BatchSize        = 1024
	day14WorkerChunk      = 16
)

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

func day14StretchedDigest(buf []byte, salt string, idx int, extraHashes int) [md5.Size]byte {
	candidate := strconv.AppendInt(buf[:len(salt)], int64(idx), 10)
	sum := md5.Sum(candidate)
	if extraHashes <= 0 {
		return sum
	}

	var hexBuf [md5.Size * 2]byte
	for range extraHashes {
		for i, b := range sum {
			hexBuf[i*2] = day14HexDigits[b>>4]
			hexBuf[i*2+1] = day14HexDigits[b&0x0f]
		}
		sum = md5.Sum(hexBuf[:])
	}
	return sum
}

func day14FillBatch(ctx context.Context, salt string, extraHashes int, startIdx int, dst []day14HashInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(dst) == 0 {
		return nil
	}

	workers := min(max(runtime.GOMAXPROCS(0), 1), len(dst))
	var next atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()

			buf := make([]byte, len(salt), len(salt)+20)
			copy(buf, salt)

			for {
				off := int(next.Add(day14WorkerChunk) - day14WorkerChunk)
				if off >= len(dst) {
					return
				}
				end := min(off+day14WorkerChunk, len(dst))
				for j := off; j < end; j++ {
					if ctx.Err() != nil {
						return
					}
					dst[j] = day14ScanDigest(day14StretchedDigest(buf, salt, startIdx+j, extraHashes))
				}
			}
		}()
	}
	wg.Wait()

	return ctx.Err()
}

func day14NthKeyIndex(ctx context.Context, salt string, targetKeys int) (int, error) {
	return day14NthKeyIndexStretched(ctx, salt, targetKeys, 0)
}

func day14NthKeyIndexStretched(ctx context.Context, salt string, targetKeys int, extraHashes int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if targetKeys <= 0 {
		return 0, errors.New("y2016 day14: targetKeys must be positive")
	}
	if extraHashes < 0 {
		return 0, errors.New("y2016 day14: extraHashes must be non-negative")
	}

	var computeInfo func(idx int) (day14HashInfo, error)
	if extraHashes == 0 {
		buf := make([]byte, len(salt), len(salt)+20)
		copy(buf, salt)
		computeInfo = func(idx int) (day14HashInfo, error) {
			return day14ScanDigest(day14StretchedDigest(buf, salt, idx, 0)), nil
		}
	} else {
		batch := make([]day14HashInfo, day14BatchSize)
		batchStart := 0
		batchEnd := 0
		computeInfo = func(idx int) (day14HashInfo, error) {
			if idx >= batchEnd {
				if err := day14FillBatch(ctx, salt, extraHashes, idx, batch); err != nil {
					return day14HashInfo{}, err
				}
				batchStart = idx
				batchEnd = idx + len(batch)
			}
			return batch[idx-batchStart], nil
		}
	}

	const ringLen = day14Lookahead + 1
	var ring [ringLen]day14HashInfo
	var quintCount [16]int

	addQuints := func(mask uint16, delta int) {
		for m := mask; m != 0; m &= m - 1 {
			quintCount[bits.TrailingZeros16(m)] += delta
		}
	}

	first, err := computeInfo(0)
	if err != nil {
		return 0, err
	}
	ring[0] = first
	for k := 1; k <= day14Lookahead; k++ {
		if k&0xFF == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		info, err := computeInfo(k)
		if err != nil {
			return 0, err
		}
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
		entering, err := computeInfo(enteringIdx)
		if err != nil {
			return 0, err
		}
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

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	salt, err := parseDay14Salt(input)
	if err != nil {
		return "", err
	}

	idx, err := day14NthKeyIndexStretched(ctx, salt, 64, day14Part2ExtraHashes)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(idx), nil
}

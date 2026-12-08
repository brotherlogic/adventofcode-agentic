package y2016

import (
	"cmp"
	"context"
	"crypto/md5"
	"errors"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 5, 1, solveDay05Part1)
	registry.Register(2016, 5, 2, solveDay05Part2)
}

func parseDay05DoorID(input string) (string, error) {
	doorID := strings.TrimSpace(input)
	if doorID == "" {
		return "", errors.New("y2016 day05: empty door ID")
	}
	return doorID, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	doorID, err := parseDay05DoorID(input)
	if err != nil {
		return "", err
	}

	return mineDay05Part1(ctx, doorID, 8)
}

type day05Match struct {
	index int64
	ch    byte
}

func mineDay05Part1(ctx context.Context, doorID string, targetLen int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if targetLen <= 0 {
		return "", nil
	}

	const chunkSize int64 = 16384
	const hexDigits = "0123456789abcdef"

	workers := max(runtime.GOMAXPROCS(0), 1)

	var nextChunk atomic.Int64
	var cutoff atomic.Int64
	cutoff.Store(math.MaxInt64)

	var mu sync.Mutex
	matches := make([]day05Match, 0, targetLen)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()

			buf := make([]byte, len(doorID), len(doorID)+20)
			copy(buf, doorID)

			for {
				if ctx.Err() != nil {
					return
				}

				c := nextChunk.Add(1) - 1
				if c > math.MaxInt64/chunkSize {
					return
				}

				start := c * chunkSize
				if start >= cutoff.Load() {
					return
				}

				end := int64(math.MaxInt64)
				if start <= math.MaxInt64-(chunkSize-1) {
					end = start + chunkSize - 1
				}

				for n := start; n <= end; n++ {
					if (n-start)&1023 == 0 && (n >= cutoff.Load() || ctx.Err() != nil) {
						return
					}

					candidate := strconv.AppendInt(buf[:len(doorID)], n, 10)
					sum := md5.Sum(candidate)
					if sum[0] == 0 && sum[1] == 0 && sum[2]&0xf0 == 0 {
						mu.Lock()
						if len(matches) < targetLen || n < matches[targetLen-1].index {
							matches = append(matches, day05Match{
								index: n,
								ch:    hexDigits[sum[2]&0x0f],
							})
							slices.SortFunc(matches, func(a, b day05Match) int {
								return cmp.Compare(a.index, b.index)
							})
							if len(matches) > targetLen {
								matches = matches[:targetLen]
							}
							if len(matches) == targetLen {
								cutoff.Store(matches[targetLen-1].index)
							}
						}
						mu.Unlock()
					}

					if n == math.MaxInt64 {
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(matches) < targetLen {
		return "", errors.New("y2016 day05 part1: insufficient matching hashes found")
	}

	out := make([]byte, targetLen)
	for i := range targetLen {
		out[i] = matches[i].ch
	}
	return string(out), nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	doorID, err := parseDay05DoorID(input)
	if err != nil {
		return "", err
	}

	return mineDay05Part2(ctx, doorID)
}

func mineDay05Part2(ctx context.Context, doorID string) (string, error) {
	return mineDay05Part2Mask(ctx, doorID, 0xff)
}

func mineDay05Part2Mask(ctx context.Context, doorID string, requiredMask uint8) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if requiredMask == 0 {
		return "________", nil
	}

	const chunkSize int64 = 16384
	const hexDigits = "0123456789abcdef"

	workers := max(runtime.GOMAXPROCS(0), 1)

	var nextChunk atomic.Int64
	var cutoff atomic.Int64
	cutoff.Store(math.MaxInt64)

	var mu sync.Mutex
	var foundMask uint8
	var bestIndex [8]int64
	var bestChar [8]byte

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()

			buf := make([]byte, len(doorID), len(doorID)+20)
			copy(buf, doorID)

			for {
				if ctx.Err() != nil {
					return
				}

				c := nextChunk.Add(1) - 1
				if c > math.MaxInt64/chunkSize {
					return
				}

				start := c * chunkSize
				if start >= cutoff.Load() {
					return
				}

				end := int64(math.MaxInt64)
				if start <= math.MaxInt64-(chunkSize-1) {
					end = start + chunkSize - 1
				}

				for n := start; n <= end; n++ {
					if (n-start)&1023 == 0 && (n >= cutoff.Load() || ctx.Err() != nil) {
						return
					}

					candidate := strconv.AppendInt(buf[:len(doorID)], n, 10)
					sum := md5.Sum(candidate)
					if sum[0] == 0 && sum[1] == 0 && sum[2]&0xf0 == 0 {
						pos := sum[2] & 0x0f
						if pos < 8 && (requiredMask&(uint8(1)<<pos)) != 0 {
							mu.Lock()
							bit := uint8(1) << pos
							if (foundMask&bit) == 0 || n < bestIndex[pos] {
								foundMask |= bit
								bestIndex[pos] = n
								bestChar[pos] = hexDigits[sum[3]>>4]
								if foundMask == requiredMask {
									maxIdx := int64(-1)
									for p := range 8 {
										if requiredMask&(uint8(1)<<p) != 0 && bestIndex[p] > maxIdx {
											maxIdx = bestIndex[p]
										}
									}
									cutoff.Store(maxIdx)
								}
							}
							mu.Unlock()
						}
					}

					if n == math.MaxInt64 {
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return "", err
	}
	if foundMask != requiredMask {
		return "", errors.New("y2016 day05 part2: insufficient matching hashes found")
	}

	var out [8]byte
	for i := range 8 {
		if requiredMask&(uint8(1)<<i) != 0 {
			out[i] = bestChar[i]
		} else {
			out[i] = '_'
		}
	}
	return string(out[:]), nil
}

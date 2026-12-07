package y2015

import (
	"context"
	"crypto/md5"
	"errors"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 4, 1, solveDay04Part1)
	registry.Register(2015, 4, 2, solveDay04Part2)
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	return mineAdventCoin(ctx, input, "y2015 day04 part1", func(sum [16]byte) bool {
		return sum[0] == 0 && sum[1] == 0 && sum[2]&0xf0 == 0
	})
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	return mineAdventCoin(ctx, input, "y2015 day04 part2", func(sum [16]byte) bool {
		return sum[0] == 0 && sum[1] == 0 && sum[2] == 0
	})
}

func mineAdventCoin(ctx context.Context, input, errPrefix string, match func([16]byte) bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	key := strings.TrimSpace(input)
	if key == "" {
		return "", errors.New(errPrefix + ": empty secret key")
	}

	const chunkSize int64 = 4096
	workers := max(runtime.GOMAXPROCS(0), 1)

	var nextChunk atomic.Int64
	var best atomic.Int64
	best.Store(math.MaxInt64)

	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()

			buf := make([]byte, len(key), len(key)+20)
			copy(buf, key)

			for {
				if ctx.Err() != nil {
					return
				}

				c := nextChunk.Add(1) - 1
				if c > (math.MaxInt64-1)/chunkSize {
					return
				}

				start := c*chunkSize + 1
				if start >= best.Load() {
					return
				}

				end := int64(math.MaxInt64)
				if start <= math.MaxInt64-(chunkSize-1) {
					end = start + chunkSize - 1
				}

				for n := start; n <= end; n++ {
					if (n-start)&255 == 0 && (n >= best.Load() || ctx.Err() != nil) {
						return
					}

					candidate := strconv.AppendInt(buf[:len(key)], n, 10)
					if match(md5.Sum(candidate)) {
						for cur := best.Load(); n < cur; cur = best.Load() {
							if best.CompareAndSwap(cur, n) {
								break
							}
						}
						return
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

	ans := best.Load()
	if ans == math.MaxInt64 {
		return "", errors.New(errPrefix + ": no matching hash found")
	}

	return strconv.FormatInt(ans, 10), nil
}

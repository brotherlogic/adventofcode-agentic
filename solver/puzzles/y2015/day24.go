package y2015

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2015, 24, 1, solveDay24Part1)
	registry.Register(2015, 24, 2, solveDay24Part2)
}

func parseDay24Weights(ctx context.Context, input string) ([]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	var weights []int
	for i, rawLine := range strings.Split(normalized, "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		w, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("y2015 day24: line %d: invalid package weight %q: %w", i+1, line, err)
		}
		if w <= 0 {
			return nil, fmt.Errorf("y2015 day24: line %d: package weight must be positive, got %d", i+1, w)
		}
		weights = append(weights, w)
	}

	if len(weights) == 0 {
		return nil, fmt.Errorf("y2015 day24: empty input")
	}

	return weights, nil
}

func solveDay24Part1(ctx context.Context, input string) (string, error) {
	weights, err := parseDay24Weights(ctx, input)
	if err != nil {
		return "", err
	}

	qe, err := solveDay24Balance(ctx, weights, 3)
	if err != nil {
		return "", err
	}

	return qe.String(), nil
}

func solveDay24Part2(ctx context.Context, input string) (string, error) {
	weights, err := parseDay24Weights(ctx, input)
	if err != nil {
		return "", err
	}

	qe, err := solveDay24Balance(ctx, weights, 4)
	if err != nil {
		return "", err
	}

	return qe.String(), nil
}

// solveDay24Balance finds the minimum quantum entanglement for the smallest
// possible Group 1 such that all weights split evenly into the requested number
// of equal-weight groups.
func solveDay24Balance(ctx context.Context, weights []int, groups int) (*big.Int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if groups < 2 {
		return nil, fmt.Errorf("y2015 day24: groups must be at least 2, got %d", groups)
	}
	n := len(weights)
	if n < groups {
		return nil, fmt.Errorf("y2015 day24: need at least %d packages, got %d", groups, n)
	}

	total := 0
	for _, w := range weights {
		if w > math.MaxInt-total {
			return nil, fmt.Errorf("y2015 day24: total weight overflows int")
		}
		total += w
	}
	if total%groups != 0 {
		return nil, fmt.Errorf("y2015 day24: total weight %d is not divisible by %d", total, groups)
	}
	target := total / groups

	sorted := slices.Clone(weights)
	slices.SortFunc(sorted, func(a, b int) int {
		return b - a
	})
	if sorted[0] > target {
		return nil, fmt.Errorf("y2015 day24: package weight %d exceeds group target %d", sorted[0], target)
	}

	prefixSum := make([]int, n+1)
	wBig := make([]big.Int, n)
	for i, w := range sorted {
		prefixSum[i+1] = prefixSum[i] + w
		wBig[i].SetInt64(int64(w))
	}

	remaining := make([]int, 0, n)
	for k := 1; k <= n-(groups-1); k++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// Skip k immediately if even the k largest sum < target or k smallest sum > target.
		if prefixSum[k] < target || prefixSum[n]-prefixSum[n-k] > target {
			continue
		}

		prodStack := make([]big.Int, k+1)
		prodStack[0].SetInt64(1)
		used := make([]bool, n)

		var bestQE big.Int
		hasBest := false
		steps := 0

		var dfs func(idx, depth, remSum int) error
		dfs = func(idx, depth, remSum int) error {
			steps++
			if steps&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}

			if depth == k {
				if remSum != 0 {
					return nil
				}
				if hasBest && prodStack[depth].Cmp(&bestQE) >= 0 {
					return nil
				}

				remaining = remaining[:0]
				for i, u := range used {
					if !u {
						remaining = append(remaining, sorted[i])
					}
				}
				ok, err := canPartitionDay24(ctx, remaining, groups-1, target)
				if err != nil {
					return err
				}
				if ok {
					bestQE.Set(&prodStack[depth])
					hasBest = true
				}
				return nil
			}

			remCount := k - depth
			// Smallest possible sum of remCount remaining items is independent of start index.
			if prefixSum[n]-prefixSum[n-remCount] > remSum {
				return nil
			}

			for i := idx; i <= n-remCount; i++ {
				if i > idx && sorted[i] == sorted[i-1] {
					continue
				}
				// sorted is descending, so maximum possible sum starting at i decreases monotonically.
				if prefixSum[i+remCount]-prefixSum[i] < remSum {
					break
				}
				w := sorted[i]
				if w > remSum {
					continue
				}

				prodStack[depth+1].Mul(&prodStack[depth], &wBig[i])
				if hasBest && prodStack[depth+1].Cmp(&bestQE) >= 0 {
					continue
				}

				used[i] = true
				if err := dfs(i+1, depth+1, remSum-w); err != nil {
					used[i] = false
					return err
				}
				used[i] = false
			}
			return nil
		}

		if err := dfs(0, 0, target); err != nil {
			return nil, err
		}
		if hasBest {
			return new(big.Int).Set(&bestQE), nil
		}
	}

	return nil, fmt.Errorf("y2015 day24: no valid balanced configuration found")
}

// canPartitionDay24 reports whether weights (sorted descending) can be partitioned
// into groups subsets each summing to target.
func canPartitionDay24(ctx context.Context, weights []int, groups int, target int) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if groups <= 1 {
		return len(weights) > 0, nil
	}
	if groups == 2 {
		return hasSubsetSumDay24(ctx, weights, target)
	}
	if len(weights) < groups {
		return false, nil
	}

	// Fix weights[0] in the current bucket to eliminate group-permutation symmetry.
	if weights[0] > target {
		return false, nil
	}
	used := make([]bool, len(weights))
	used[0] = true

	suffixSum := make([]int, len(weights)+1)
	for i := len(weights) - 1; i >= 0; i-- {
		suffixSum[i] = suffixSum[i+1] + weights[i]
	}

	var searchBucket func(idx, remSum int) (bool, error)
	searchBucket = func(idx, remSum int) (bool, error) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if remSum == 0 {
			next := make([]int, 0, len(weights))
			for i, w := range weights {
				if !used[i] {
					next = append(next, w)
				}
			}
			return canPartitionDay24(ctx, next, groups-1, target)
		}
		if idx >= len(weights) || remSum > suffixSum[idx] {
			return false, nil
		}
		for i := idx; i < len(weights); i++ {
			if i > idx && weights[i] == weights[i-1] {
				continue
			}
			if weights[i] > remSum {
				continue
			}
			if suffixSum[i] < remSum {
				break
			}
			used[i] = true
			ok, err := searchBucket(i+1, remSum-weights[i])
			used[i] = false
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}

	return searchBucket(1, target-weights[0])
}

func hasSubsetSumDay24(ctx context.Context, weights []int, target int) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if target == 0 {
		return true, nil
	}

	const maxDPTarget = 200000
	if target <= maxDPTarget {
		dp := make([]bool, target+1)
		dp[0] = true
		maxReach := 0
		for _, w := range weights {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			if w > target {
				continue
			}
			limit := maxReach
			if limit > target-w {
				limit = target - w
			}
			for s := limit; s >= 0; s-- {
				if dp[s] {
					dp[s+w] = true
				}
			}
			if dp[target] {
				return true, nil
			}
			if maxReach+w < target {
				maxReach += w
			} else {
				maxReach = target
			}
		}
		return dp[target], nil
	}

	suffixSum := make([]int, len(weights)+1)
	for i := len(weights) - 1; i >= 0; i-- {
		suffixSum[i] = suffixSum[i+1] + weights[i]
	}

	steps := 0
	var dfs func(idx, remSum int) (bool, error)
	dfs = func(idx, remSum int) (bool, error) {
		steps++
		if steps&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		if remSum == 0 {
			return true, nil
		}
		if idx >= len(weights) || remSum > suffixSum[idx] {
			return false, nil
		}
		for i := idx; i < len(weights); i++ {
			if i > idx && weights[i] == weights[i-1] {
				continue
			}
			if weights[i] > remSum {
				continue
			}
			if suffixSum[i] < remSum {
				break
			}
			ok, err := dfs(i+1, remSum-weights[i])
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}

	return dfs(0, target)
}

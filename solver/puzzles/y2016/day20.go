package y2016

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 20, 1, solveDay20Part1)
	registry.Register(2016, 20, 2, solveDay20Part2)
}

const maxDay20IP uint64 = math.MaxUint32

type ipRange struct {
	start uint64
	end   uint64
}

// parseDay20Ranges parses newline-delimited inclusive 32-bit IP ranges (start-end).
func parseDay20Ranges(input string) ([]ipRange, error) {
	lines := strings.Split(input, "\n")
	ranges := make([]ipRange, 0, len(lines))

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("y2016 day20: invalid range on line %d: %q", i+1, line)
		}

		start, err := strconv.ParseUint(left, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("y2016 day20: invalid start on line %d (%q): %w", i+1, line, err)
		}

		end, err := strconv.ParseUint(right, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("y2016 day20: invalid end on line %d (%q): %w", i+1, line, err)
		}

		if start > end {
			return nil, fmt.Errorf("y2016 day20: range start exceeds end on line %d: %q", i+1, line)
		}

		ranges = append(ranges, ipRange{start: start, end: end})
	}

	if len(ranges) == 0 {
		return nil, errors.New("y2016 day20: empty input")
	}

	return ranges, nil
}

// mergeDay20Ranges sorts and merges overlapping or adjacent IP ranges without mutating the input slice.
func mergeDay20Ranges(ranges []ipRange) []ipRange {
	if len(ranges) == 0 {
		return nil
	}

	sorted := slices.Clone(ranges)
	slices.SortFunc(sorted, func(a, b ipRange) int {
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		return cmp.Compare(a.end, b.end)
	})

	merged := make([]ipRange, 0, len(sorted))
	merged = append(merged, sorted[0])
	for _, r := range sorted[1:] {
		last := &merged[len(merged)-1]
		// Adding 1 in uint64 cannot overflow for uint32 bounds.
		if r.start <= last.end+1 {
			if r.end > last.end {
				last.end = r.end
			}
			continue
		}
		merged = append(merged, r)
	}

	return merged
}

// lowestAllowedIP returns the smallest IP in [0, maxIP] not covered by any blocked range.
func lowestAllowedIP(ranges []ipRange, maxIP uint64) (uint64, error) {
	merged := mergeDay20Ranges(ranges)
	if len(merged) == 0 || merged[0].start > 0 {
		return 0, nil
	}
	if merged[0].end >= maxIP {
		return 0, errors.New("y2016 day20: no allowed IP found")
	}
	return merged[0].end + 1, nil
}

func solveDay20Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ranges, err := parseDay20Ranges(input)
	if err != nil {
		return "", err
	}

	ans, err := lowestAllowedIP(ranges, maxDay20IP)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(ans, 10), nil
}

// countAllowedIPs returns the number of IPs in [0, maxIP] not covered by any blocked range.
func countAllowedIPs(ranges []ipRange, maxIP uint64) uint64 {
	merged := mergeDay20Ranges(ranges)
	var allowed uint64
	var next uint64
	for _, r := range merged {
		if r.start > maxIP {
			break
		}
		if r.start > next {
			allowed += r.start - next
		}
		if r.end >= maxIP {
			return allowed
		}
		next = r.end + 1
	}
	if next <= maxIP {
		allowed += maxIP - next + 1
	}
	return allowed
}

func solveDay20Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	ranges, err := parseDay20Ranges(input)
	if err != nil {
		return "", err
	}

	ans := countAllowedIPs(ranges, maxDay20IP)
	return strconv.FormatUint(ans, 10), nil
}

package y2025

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 5, 1, solveDay05Part1)
	registry.Register(2025, 5, 2, solveDay05Part2)
}

type day05Range struct {
	start uint64
	end   uint64
}

func parseDay05RangeLine(lineNum int, trimmed string) (day05Range, error) {
	left, right, ok := strings.Cut(trimmed, "-")
	if !ok || strings.Contains(right, "-") {
		return day05Range{}, fmt.Errorf("y2025 day05: line %d: invalid range %q", lineNum, trimmed)
	}

	startStr := strings.TrimSpace(left)
	endStr := strings.TrimSpace(right)
	start, err := strconv.ParseUint(startStr, 10, 64)
	if err != nil {
		return day05Range{}, fmt.Errorf("y2025 day05: line %d: invalid range start %q: %w", lineNum, startStr, err)
	}
	end, err := strconv.ParseUint(endStr, 10, 64)
	if err != nil {
		return day05Range{}, fmt.Errorf("y2025 day05: line %d: invalid range end %q: %w", lineNum, endStr, err)
	}
	if start > end {
		return day05Range{}, fmt.Errorf("y2025 day05: line %d: range start %d > end %d", lineNum, start, end)
	}

	return day05Range{start: start, end: end}, nil
}

func parseDay05Database(ctx context.Context, input string) ([]day05Range, []uint64, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var ranges []day05Range
	var ids []uint64
	inIDs := false

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if len(ranges) > 0 && !inIDs {
				inIDs = true
			}
			continue
		}

		if !inIDs {
			r, err := parseDay05RangeLine(i+1, trimmed)
			if err != nil {
				return nil, nil, err
			}
			ranges = append(ranges, r)
			continue
		}

		id, err := strconv.ParseUint(trimmed, 10, 64)
		if err != nil {
			return nil, nil, fmt.Errorf("y2025 day05: line %d: invalid ingredient ID %q: %w", i+1, trimmed, err)
		}
		ids = append(ids, id)
	}

	if len(ranges) == 0 {
		return nil, nil, fmt.Errorf("y2025 day05: no fresh ID ranges provided")
	}
	if len(ids) == 0 {
		return nil, nil, fmt.Errorf("y2025 day05: no available ingredient IDs provided")
	}

	return ranges, ids, nil
}

func mergeDay05Ranges(ranges []day05Range) []day05Range {
	if len(ranges) == 0 {
		return nil
	}

	slices.SortFunc(ranges, func(a, b day05Range) int {
		if c := cmp.Compare(a.start, b.start); c != 0 {
			return c
		}
		return cmp.Compare(a.end, b.end)
	})

	merged := ranges[:1]
	for _, r := range ranges[1:] {
		last := &merged[len(merged)-1]
		if r.start <= last.end || (last.end < math.MaxUint64 && r.start <= last.end+1) {
			if r.end > last.end {
				last.end = r.end
			}
		} else {
			merged = append(merged, r)
		}
	}

	return merged
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	ranges, ids, err := parseDay05Database(ctx, input)
	if err != nil {
		return "", err
	}

	merged := mergeDay05Ranges(ranges)

	fresh := 0
	for i, id := range ids {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		idx := sort.Search(len(merged), func(j int) bool {
			return merged[j].start > id
		})
		if idx > 0 && id <= merged[idx-1].end {
			fresh++
		}
	}

	return strconv.Itoa(fresh), nil
}

func parseDay05Ranges(ctx context.Context, input string) ([]day05Range, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var ranges []day05Range
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if len(ranges) > 0 {
				break
			}
			continue
		}

		r, err := parseDay05RangeLine(i+1, trimmed)
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, r)
	}

	if len(ranges) == 0 {
		return nil, fmt.Errorf("y2025 day05: no fresh ID ranges provided")
	}

	return ranges, nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	ranges, err := parseDay05Ranges(ctx, input)
	if err != nil {
		return "", err
	}

	merged := mergeDay05Ranges(ranges)

	total := new(big.Int)
	span := new(big.Int)
	one := big.NewInt(1)
	for i, r := range merged {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		span.SetUint64(r.end - r.start)
		span.Add(span, one)
		total.Add(total, span)
	}

	return total.String(), nil
}

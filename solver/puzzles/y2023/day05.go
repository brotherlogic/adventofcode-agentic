package y2023

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 5, 1, solveDay05Part1)
	registry.Register(2023, 5, 2, solveDay05Part2)
}

type day05Range struct {
	dstStart int64
	srcStart int64
	length   int64
}

type day05Map struct {
	ranges []day05Range
}

func (m day05Map) lookup(v int64) int64 {
	for _, r := range m.ranges {
		if v >= r.srcStart && v-r.srcStart < r.length {
			return r.dstStart + (v - r.srcStart)
		}
	}
	return v
}

type day05Almanac struct {
	seeds []int64
	maps  []day05Map
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	almanac, err := parseDay05Almanac(ctx, input)
	if err != nil {
		return "", err
	}

	minLoc := int64(math.MaxInt64)
	for i, seed := range almanac.seeds {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		val := seed
		for _, m := range almanac.maps {
			val = m.lookup(val)
		}
		if i == 0 || val < minLoc {
			minLoc = val
		}
	}

	return strconv.FormatInt(minLoc, 10), nil
}

// day05Interval represents an inclusive integer range [start, end], avoiding
// exclusive-end overflow at math.MaxInt64.
type day05Interval struct {
	start int64
	end   int64
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	almanac, err := parseDay05Almanac(ctx, input)
	if err != nil {
		return "", err
	}

	intervals, err := parseDay05SeedIntervals(almanac.seeds)
	if err != nil {
		return "", fmt.Errorf("y2023 day05: %w", err)
	}

	for _, m := range almanac.maps {
		intervals, err = m.mapIntervals(ctx, intervals)
		if err != nil {
			return "", err
		}
	}

	if len(intervals) == 0 {
		return "", fmt.Errorf("y2023 day05: empty seed intervals")
	}

	minLoc := intervals[0].start
	for _, iv := range intervals[1:] {
		if iv.start < minLoc {
			minLoc = iv.start
		}
	}

	return strconv.FormatInt(minLoc, 10), nil
}

func parseDay05SeedIntervals(seeds []int64) ([]day05Interval, error) {
	if len(seeds)%2 != 0 {
		return nil, fmt.Errorf("odd number of seed range values: %d", len(seeds))
	}

	intervals := make([]day05Interval, 0, len(seeds)/2)
	for i := 0; i < len(seeds); i += 2 {
		start, length := seeds[i], seeds[i+1]
		if length <= 0 {
			return nil, fmt.Errorf("invalid seed range length %d", length)
		}
		if start > math.MaxInt64-(length-1) {
			return nil, fmt.Errorf("seed range overflow")
		}
		intervals = append(intervals, day05Interval{
			start: start,
			end:   start + (length - 1),
		})
	}

	return coalesceDay05Intervals(intervals), nil
}

func coalesceDay05Intervals(intervals []day05Interval) []day05Interval {
	if len(intervals) <= 1 {
		return intervals
	}

	slices.SortFunc(intervals, func(a, b day05Interval) int {
		if a.start != b.start {
			if a.start < b.start {
				return -1
			}
			return 1
		}
		if a.end < b.end {
			return -1
		}
		if a.end > b.end {
			return 1
		}
		return 0
	})

	merged := make([]day05Interval, 0, len(intervals))
	cur := intervals[0]
	for _, next := range intervals[1:] {
		if next.start <= cur.end || (cur.end < math.MaxInt64 && next.start == cur.end+1) {
			if next.end > cur.end {
				cur.end = next.end
			}
			continue
		}
		merged = append(merged, cur)
		cur = next
	}
	merged = append(merged, cur)
	return merged
}

func (m day05Map) mapIntervals(ctx context.Context, intervals []day05Interval) ([]day05Interval, error) {
	unmapped := intervals
	mapped := make([]day05Interval, 0, len(intervals))

	for _, r := range m.ranges {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		rStart := r.srcStart
		rEnd := r.srcStart + (r.length - 1)
		nextUnmapped := make([]day05Interval, 0, len(unmapped))

		for i, iv := range unmapped {
			if i&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}

			if iv.end < rStart || iv.start > rEnd {
				nextUnmapped = append(nextUnmapped, iv)
				continue
			}

			ovStart := max(iv.start, rStart)
			ovEnd := min(iv.end, rEnd)

			if iv.start < ovStart {
				nextUnmapped = append(nextUnmapped, day05Interval{
					start: iv.start,
					end:   ovStart - 1,
				})
			}
			if ovEnd < iv.end {
				nextUnmapped = append(nextUnmapped, day05Interval{
					start: ovEnd + 1,
					end:   iv.end,
				})
			}

			mapped = append(mapped, day05Interval{
				start: r.dstStart + (ovStart - rStart),
				end:   r.dstStart + (ovEnd - rStart),
			})
		}

		unmapped = nextUnmapped
		if len(unmapped) == 0 {
			break
		}
	}

	result := append(mapped, unmapped...)
	return coalesceDay05Intervals(result), nil
}

func parseDay05Almanac(ctx context.Context, input string) (day05Almanac, error) {
	if err := ctx.Err(); err != nil {
		return day05Almanac{}, err
	}

	lines := strings.Split(input, "\n")
	var almanac day05Almanac
	hasSeeds := false

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day05Almanac{}, err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if !hasSeeds {
			seedsBody, ok := strings.CutPrefix(trimmed, "seeds:")
			if !ok {
				return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: expected 'seeds:' header", i+1)
			}
			seeds, err := parseDay05Seeds(seedsBody)
			if err != nil {
				return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: %w", i+1, err)
			}
			almanac.seeds = seeds
			hasSeeds = true
			continue
		}

		if headerName, ok := strings.CutSuffix(trimmed, " map:"); ok {
			if err := validateDay05MapHeader(headerName); err != nil {
				return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: %w", i+1, err)
			}
			if n := len(almanac.maps); n > 0 && len(almanac.maps[n-1].ranges) == 0 {
				return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: empty map before next header", i+1)
			}
			almanac.maps = append(almanac.maps, day05Map{})
			continue
		}

		if len(almanac.maps) == 0 {
			return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: range entry before map header", i+1)
		}

		r, err := parseDay05Range(trimmed)
		if err != nil {
			return day05Almanac{}, fmt.Errorf("y2023 day05: line %d: %w", i+1, err)
		}
		last := &almanac.maps[len(almanac.maps)-1]
		last.ranges = append(last.ranges, r)
	}

	if !hasSeeds {
		return day05Almanac{}, fmt.Errorf("y2023 day05: empty input")
	}
	if len(almanac.maps) == 0 {
		return day05Almanac{}, fmt.Errorf("y2023 day05: missing maps")
	}
	if len(almanac.maps[len(almanac.maps)-1].ranges) == 0 {
		return day05Almanac{}, fmt.Errorf("y2023 day05: empty final map")
	}

	return almanac, nil
}

func parseDay05Seeds(body string) ([]int64, error) {
	fields := strings.Fields(body)
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty seeds list")
	}

	seeds := make([]int64, 0, len(fields))
	for _, tok := range fields {
		n, err := strconv.ParseInt(tok, 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("invalid seed %q", tok)
		}
		seeds = append(seeds, n)
	}
	return seeds, nil
}

func validateDay05MapHeader(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || strings.IndexFunc(name, unicode.IsSpace) >= 0 {
		return fmt.Errorf("invalid map header %q", name)
	}
	src, dst, ok := strings.Cut(name, "-to-")
	if !ok || src == "" || dst == "" || strings.Contains(dst, "-to-") {
		return fmt.Errorf("invalid map header %q", name)
	}
	return nil
}

func parseDay05Range(line string) (day05Range, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return day05Range{}, fmt.Errorf("expected 3 range fields, got %d", len(fields))
	}

	dstStart, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil || dstStart < 0 {
		return day05Range{}, fmt.Errorf("invalid destination start %q", fields[0])
	}
	srcStart, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || srcStart < 0 {
		return day05Range{}, fmt.Errorf("invalid source start %q", fields[1])
	}
	length, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil || length <= 0 {
		return day05Range{}, fmt.Errorf("invalid range length %q", fields[2])
	}

	if srcStart > math.MaxInt64-(length-1) {
		return day05Range{}, fmt.Errorf("source range overflow")
	}
	if dstStart > math.MaxInt64-(length-1) {
		return day05Range{}, fmt.Errorf("destination range overflow")
	}

	return day05Range{
		dstStart: dstStart,
		srcStart: srcStart,
		length:   length,
	}, nil
}

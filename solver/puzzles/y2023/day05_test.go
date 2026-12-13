package y2023

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day05SampleInput = "" +
	"seeds: 79 14 55 13\n" +
	"\n" +
	"seed-to-soil map:\n" +
	"50 98 2\n" +
	"52 50 48\n" +
	"\n" +
	"soil-to-fertilizer map:\n" +
	"0 15 37\n" +
	"37 52 2\n" +
	"39 0 15\n" +
	"\n" +
	"fertilizer-to-water map:\n" +
	"49 53 8\n" +
	"0 11 42\n" +
	"42 0 7\n" +
	"57 7 4\n" +
	"\n" +
	"water-to-light map:\n" +
	"88 18 7\n" +
	"18 25 70\n" +
	"\n" +
	"light-to-temperature map:\n" +
	"45 77 23\n" +
	"81 45 19\n" +
	"68 64 13\n" +
	"\n" +
	"temperature-to-humidity map:\n" +
	"0 69 1\n" +
	"1 0 69\n" +
	"\n" +
	"humidity-to-location map:\n" +
	"60 56 37\n" +
	"56 93 4\n"

func TestDay05Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 5, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day05SampleInput,
			want:  "35",
		},
		{
			name: "single_seed_unmapped",
			input: "" +
				"seeds: 42\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 10 5\n",
			want: "42",
		},
		{
			name: "range_boundaries",
			input: "" +
				"seeds: 9 10 14 15\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 10 5\n",
			want: "9",
		},
		{
			name: "range_boundaries_exact_start_and_end",
			input: "" +
				"seeds: 10 14\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 10 5\n",
			want: "100",
		},
		{
			name: "range_boundaries_just_after_end",
			input: "" +
				"seeds: 15\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 10 5\n",
			want: "15",
		},
		{
			name: "single_range_per_map",
			input: "" +
				"seeds: 10\n" +
				"\n" +
				"seed-to-location map:\n" +
				"50 10 5\n" +
				"200 50 5\n",
			want: "50",
		},
		{
			name: "large_64bit_values_and_maxint64_boundary",
			input: "" +
				"seeds: 4000000000 9223372036854775807\n" +
				"\n" +
				"seed-to-soil map:\n" +
				"5000000000 4000000000 10\n" +
				"9223372036854775802 9223372036854775802 6\n",
			want: "5000000000",
		},
		{
			name: "maxint64_only_seed",
			input: "" +
				"seeds: 9223372036854775807\n" +
				"\n" +
				"seed-to-location map:\n" +
				"9223372036854775802 9223372036854775802 6\n",
			want: "9223372036854775807",
		},
		{
			name: "zero_seed_mapped",
			input: "" +
				"seeds: 0 5\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 0 1\n" +
				"0 5 1\n",
			want: "0",
		},
		{
			name: "zero_seed_unmapped",
			input: "" +
				"seeds: 0\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 1 5\n",
			want: "0",
		},
		{
			name: "crlf_and_extra_whitespace",
			input: "\r\n  \r\nseeds:   79   14\t55 13  \r\n\r\n" +
				"  seed-to-soil map:  \r\n" +
				"  50   98\t2  \r\n" +
				"52 50 48\r\n\r\n" +
				"soil-to-location map:\r\n" +
				"0 15 37\r\n\r\n",
			want: "13",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay05Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_seeds_header", input: "79 14\nseed-to-soil map:\n50 98 2\n"},
		{name: "empty_seeds_list", input: "seeds:   \nseed-to-soil map:\n50 98 2\n"},
		{name: "non_numeric_seed", input: "seeds: 79 abc\nseed-to-soil map:\n50 98 2\n"},
		{name: "negative_seed", input: "seeds: -1\nseed-to-soil map:\n50 98 2\n"},
		{name: "no_maps", input: "seeds: 79 14\n"},
		{name: "range_before_map_header", input: "seeds: 79\n50 98 2\nseed-to-soil map:\n50 98 2\n"},
		{name: "malformed_map_header_no_to", input: "seeds: 79\nseed-soil map:\n50 98 2\n"},
		{name: "malformed_map_header_empty_left", input: "seeds: 79\n-to-soil map:\n50 98 2\n"},
		{name: "malformed_map_header_empty_right", input: "seeds: 79\nseed-to- map:\n50 98 2\n"},
		{name: "malformed_map_header_extra_to", input: "seeds: 79\na-to-b-to-c map:\n50 98 2\n"},
		{name: "malformed_map_header_whitespace", input: "seeds: 79\nseed to-to-soil map:\n50 98 2\n"},
		{name: "empty_map_before_next_header", input: "seeds: 79\nseed-to-soil map:\nsoil-to-location map:\n1 2 3\n"},
		{name: "empty_map_at_eof", input: "seeds: 79\nseed-to-soil map:\n"},
		{name: "range_too_few_fields", input: "seeds: 79\nseed-to-soil map:\n50 98\n"},
		{name: "range_too_many_fields", input: "seeds: 79\nseed-to-soil map:\n50 98 2 1\n"},
		{name: "non_numeric_range_field", input: "seeds: 79\nseed-to-soil map:\n50 x 2\n"},
		{name: "negative_dst_start", input: "seeds: 79\nseed-to-soil map:\n-1 98 2\n"},
		{name: "negative_src_start", input: "seeds: 79\nseed-to-soil map:\n50 -1 2\n"},
		{name: "zero_length", input: "seeds: 79\nseed-to-soil map:\n50 98 0\n"},
		{name: "negative_length", input: "seeds: 79\nseed-to-soil map:\n50 98 -2\n"},
		{name: "src_range_overflow", input: "seeds: 79\nseed-to-soil map:\n0 9223372036854775807 2\n"},
		{name: "dst_range_overflow", input: "seeds: 79\nseed-to-soil map:\n9223372036854775807 0 2\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day05SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay05Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2023, Day: 5, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay05Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day05SampleInput,
			want:  "46",
		},
		{
			name: "single_range_unmapped",
			input: "" +
				"seeds: 20 5\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 10 5\n",
			want: "20",
		},
		{
			name: "range_split_three_ways_left_wins",
			input: "" +
				"seeds: 10 15\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 15 5\n",
			want: "10",
		},
		{
			name: "range_split_three_ways_middle_wins",
			input: "" +
				"seeds: 10 15\n" +
				"\n" +
				"seed-to-location map:\n" +
				"1 15 5\n",
			want: "1",
		},
		{
			name: "range_split_three_ways_right_wins",
			input: "" +
				"seeds: 10 15\n" +
				"\n" +
				"seed-to-soil map:\n" +
				"50 15 5\n" +
				"\n" +
				"soil-to-location map:\n" +
				"200 10 5\n" +
				"1 20 5\n",
			want: "1",
		},
		{
			name: "single_match_per_stage",
			input: "" +
				"seeds: 10 5\n" +
				"\n" +
				"seed-to-location map:\n" +
				"50 10 5\n" +
				"1 50 5\n",
			want: "50",
		},
		{
			name: "multiple_rules_fragmenting_one_range",
			input: "" +
				"seeds: 10 20\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 22 4\n" +
				"3 12 3\n" +
				"50 17 3\n",
			want: "3",
		},
		{
			name: "huge_billion_scale_ranges",
			input: "" +
				"seeds: 1000000000 5000000000 7000000000 3000000000\n" +
				"\n" +
				"seed-to-soil map:\n" +
				"500000000 2000000000 1000000000\n" +
				"400000000 8000000000 500000000\n" +
				"\n" +
				"soil-to-location map:\n" +
				"123456789 450000000 100000000\n",
			want: "123456789",
		},
		{
			name: "maxint64_boundary_interval",
			input: "" +
				"seeds: 9223372036854775802 6\n" +
				"\n" +
				"seed-to-location map:\n" +
				"9223372036854775800 9223372036854775804 4\n",
			want: "9223372036854775800",
		},
		{
			name: "maxint64_boundary_interval_identity",
			input: "" +
				"seeds: 9223372036854775802 6\n" +
				"\n" +
				"seed-to-location map:\n" +
				"9223372036854775804 9223372036854775804 4\n",
			want: "9223372036854775802",
		},
		{
			name: "zero_start_range",
			input: "" +
				"seeds: 0 10\n" +
				"\n" +
				"seed-to-location map:\n" +
				"100 0 3\n",
			want: "3",
		},
		{
			name: "overlapping_and_adjacent_seed_ranges",
			input: "" +
				"seeds: 10 5 12 6 18 3\n" +
				"\n" +
				"seed-to-location map:\n" +
				"2 14 3\n",
			want: "2",
		},
		{
			name: "crlf_and_extra_whitespace",
			input: "\r\n  \r\nseeds:   79   14\t55 13  \r\n\r\n" +
				"  seed-to-soil map:  \r\n" +
				"  50   98\t2  \r\n" +
				"52 50 48\r\n\r\n" +
				"soil-to-location map:\r\n" +
				"0 15 37\r\n\r\n",
			want: "57",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay05Part2MatchesPart1BruteForce(t *testing.T) {
	mapsText := "" +
		"seed-to-soil map:\n" +
		"80 15 6\n" +
		"20 10 8\n" +
		"5 25 5\n" +
		"\n" +
		"soil-to-fertilizer map:\n" +
		"40 18 10\n" +
		"10 80 4\n" +
		"\n" +
		"fertilizer-to-location map:\n" +
		"1 22 5\n" +
		"90 5 7\n"

	pairs := [][2]int64{
		{8, 10},
		{16, 12},
		{29, 4},
	}

	var seedParts []string
	var expanded []string
	for _, p := range pairs {
		seedParts = append(seedParts, fmt.Sprintf("%d %d", p[0], p[1]))
		for s := p[0]; s < p[0]+p[1]; s++ {
			expanded = append(expanded, strconv.FormatInt(s, 10))
		}
	}

	part2Input := "seeds: " + strings.Join(seedParts, " ") + "\n\n" + mapsText
	part1Input := "seeds: " + strings.Join(expanded, " ") + "\n\n" + mapsText

	want, err := solveDay05Part1(context.Background(), part1Input)
	if err != nil {
		t.Fatalf("part1 brute-force failed: %v", err)
	}
	got, err := solveDay05Part2(context.Background(), part2Input)
	if err != nil {
		t.Fatalf("part2 failed: %v", err)
	}
	if got != want {
		t.Fatalf("part2 got %q, want brute-force %q", got, want)
	}
}

func TestDay05Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_seeds_header", input: "79 14\nseed-to-soil map:\n50 98 2\n"},
		{name: "empty_seeds_list", input: "seeds:   \nseed-to-soil map:\n50 98 2\n"},
		{name: "non_numeric_seed", input: "seeds: 79 abc\nseed-to-soil map:\n50 98 2\n"},
		{name: "negative_seed", input: "seeds: -1 2\nseed-to-soil map:\n50 98 2\n"},
		{name: "odd_seed_count", input: "seeds: 79 14 55\nseed-to-soil map:\n50 98 2\n"},
		{name: "zero_seed_range_length", input: "seeds: 79 0\nseed-to-soil map:\n50 98 2\n"},
		{name: "negative_seed_range_length", input: "seeds: 79 -5\nseed-to-soil map:\n50 98 2\n"},
		{name: "seed_range_overflow", input: "seeds: 9223372036854775807 2\nseed-to-soil map:\n50 98 2\n"},
		{name: "no_maps", input: "seeds: 79 14\n"},
		{name: "range_before_map_header", input: "seeds: 79 14\n50 98 2\nseed-to-soil map:\n50 98 2\n"},
		{name: "malformed_map_header_no_to", input: "seeds: 79 14\nseed-soil map:\n50 98 2\n"},
		{name: "empty_map_before_next_header", input: "seeds: 79 14\nseed-to-soil map:\nsoil-to-location map:\n1 2 3\n"},
		{name: "empty_map_at_eof", input: "seeds: 79 14\nseed-to-soil map:\n"},
		{name: "range_too_few_fields", input: "seeds: 79 14\nseed-to-soil map:\n50 98\n"},
		{name: "src_range_overflow", input: "seeds: 79 14\nseed-to-soil map:\n0 9223372036854775807 2\n"},
		{name: "dst_range_overflow", input: "seeds: 79 14\nseed-to-soil map:\n9223372036854775807 0 2\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay05Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 5, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day05SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

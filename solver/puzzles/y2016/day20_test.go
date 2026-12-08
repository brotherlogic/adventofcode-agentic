package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay20Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 20, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 20, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part1SampleAndEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "5-8\n0-2\n4-7\n",
			want:  "3",
		},
		{
			name:  "sample_crlf_whitespace_blank_lines",
			input: "\r\n  5-8 \r\n\r\n 0-2\t\r\n 4-7 \r\n\r\n",
			want:  "3",
		},
		{
			name:  "zero_not_blocked",
			input: "1-5\n6-10\n",
			want:  "0",
		},
		{
			name:  "single_ip_zero_blocked",
			input: "0-0\n",
			want:  "1",
		},
		{
			name:  "adjacent_touching_ranges",
			input: "0-2\n3-5\n7-9\n",
			want:  "6",
		},
		{
			name:  "nested_overlapping_duplicate_ranges",
			input: "0-10\n2-5\n0-10\n8-12\n",
			want:  "13",
		},
		{
			name:  "unsorted_large_uint32_ranges",
			input: "2147483648-4294967294\n0-2147483647\n",
			want:  "4294967295",
		},
		{
			name:  "gap_at_4294967294",
			input: "4294967295-4294967295\n0-4294967293\n",
			want:  "4294967294",
		},
		{
			name:  "high_bit_ranges_near_uint32_max",
			input: "4294967290-4294967295\n0-1\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceLowestAllowedIP(ranges []ipRange, maxIP uint64) (uint64, bool) {
	for ip := uint64(0); ip <= maxIP; ip++ {
		blocked := false
		for _, r := range ranges {
			if ip >= r.start && ip <= r.end {
				blocked = true
				break
			}
		}
		if !blocked {
			return ip, true
		}
	}
	return 0, false
}

func TestDay20Part1MatchesBruteForce(t *testing.T) {
	const domainMax = uint64(25)

	cases := []struct {
		name   string
		ranges []ipRange
	}{
		{
			name:   "sample_like",
			ranges: []ipRange{{5, 8}, {0, 2}, {4, 7}},
		},
		{
			name:   "zero_open",
			ranges: []ipRange{{1, 4}, {6, 10}, {12, 25}},
		},
		{
			name:   "adjacent_and_overlapping",
			ranges: []ipRange{{10, 15}, {0, 3}, {4, 6}, {5, 9}, {11, 12}, {20, 25}},
		},
		{
			name:   "duplicates_and_singletons",
			ranges: []ipRange{{0, 0}, {0, 0}, {1, 1}, {2, 5}, {3, 4}, {7, 7}},
		},
		{
			name:   "all_blocked",
			ranges: []ipRange{{10, 25}, {0, 5}, {4, 12}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.ranges)
			want, ok := bruteForceLowestAllowedIP(tc.ranges, domainMax)
			got, err := lowestAllowedIP(tc.ranges, domainMax)

			if !slices.Equal(tc.ranges, orig) {
				t.Fatalf("lowestAllowedIP mutated input slice: got %v, want %v", tc.ranges, orig)
			}

			if !ok {
				if err == nil {
					t.Fatalf("expected error when all IPs are blocked, got %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}

func TestDay20Part1Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "  \n\t "},
			{name: "missing_hyphen", input: "5"},
			{name: "extra_hyphen", input: "1-2-3"},
			{name: "negative_start", input: "-1-5"},
			{name: "non_numeric", input: "a-b"},
			{name: "out_of_range_uint32", input: "0-4294967296"},
			{name: "reversed_range", input: "8-5"},
			{name: "all_ips_blocked_single", input: "0-4294967295\n"},
			{name: "all_ips_blocked_split", input: "0-1000\n1001-4294967295\n"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay20Part1(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay20Part1(ctx, "5-8\n0-2\n4-7\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay20Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 20, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 20, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay20Part2SampleAndEdgeCases(t *testing.T) {
	t.Run("bounded_domain_examples", func(t *testing.T) {
		cases := []struct {
			name   string
			ranges []ipRange
			maxIP  uint64
			want   uint64
		}{
			{
				name:   "sample_domain_0_to_9",
				ranges: []ipRange{{5, 8}, {0, 2}, {4, 7}},
				maxIP:  9,
				want:   2,
			},
			{
				name:   "empty_ranges",
				ranges: nil,
				maxIP:  9,
				want:   10,
			},
			{
				name:   "ranges_extending_past_maxIP",
				ranges: []ipRange{{5, 12}, {15, 20}},
				maxIP:  9,
				want:   5,
			},
			{
				name:   "ranges_strictly_above_maxIP",
				ranges: []ipRange{{15, 20}},
				maxIP:  9,
				want:   10,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got := countAllowedIPs(tc.ranges, tc.maxIP)
				if got != tc.want {
					t.Fatalf("got %d, want %d", got, tc.want)
				}
			})
		}
	})

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "5-8\n0-2\n4-7\n",
			want:  "4294967288",
		},
		{
			name:  "sample_crlf_whitespace_blank_lines",
			input: "\r\n  5-8 \r\n\r\n 0-2\t\r\n 4-7 \r\n\r\n",
			want:  "4294967288",
		},
		{
			name:  "zero_not_blocked",
			input: "1-5\n6-10\n",
			want:  "4294967286",
		},
		{
			name:  "single_ip_zero_blocked",
			input: "0-0\n",
			want:  "4294967295",
		},
		{
			name:  "single_ip_max_blocked",
			input: "4294967295-4294967295\n",
			want:  "4294967295",
		},
		{
			name:  "all_ips_blocked_single",
			input: "0-4294967295\n",
			want:  "0",
		},
		{
			name:  "all_ips_blocked_split",
			input: "0-1000\n1001-4294967295\n",
			want:  "0",
		},
		{
			name:  "nested_overlapping_duplicate_ranges",
			input: "0-10\n2-5\n0-10\n8-12\n",
			want:  "4294967283",
		},
		{
			name:  "two_single_ip_gaps_high_uint32",
			input: "0-2147483647\n2147483649-4294967294\n",
			want:  "2",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay20Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceCountAllowedIPs(ranges []ipRange, maxIP uint64) uint64 {
	var count uint64
	for ip := uint64(0); ip <= maxIP; ip++ {
		blocked := false
		for _, r := range ranges {
			if ip >= r.start && ip <= r.end {
				blocked = true
				break
			}
		}
		if !blocked {
			count++
		}
	}
	return count
}

func TestDay20Part2MatchesBruteForce(t *testing.T) {
	const domainMax = uint64(25)

	cases := []struct {
		name   string
		ranges []ipRange
	}{
		{
			name:   "sample_like",
			ranges: []ipRange{{5, 8}, {0, 2}, {4, 7}},
		},
		{
			name:   "zero_open",
			ranges: []ipRange{{1, 4}, {6, 10}, {12, 25}},
		},
		{
			name:   "adjacent_and_overlapping",
			ranges: []ipRange{{10, 15}, {0, 3}, {4, 6}, {5, 9}, {11, 12}, {20, 25}},
		},
		{
			name:   "duplicates_and_singletons",
			ranges: []ipRange{{0, 0}, {0, 0}, {1, 1}, {2, 5}, {3, 4}, {7, 7}},
		},
		{
			name:   "all_blocked",
			ranges: []ipRange{{10, 25}, {0, 5}, {4, 12}},
		},
		{
			name:   "multiple_gaps",
			ranges: []ipRange{{0, 2}, {4, 7}, {10, 12}, {12, 18}, {22, 24}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := slices.Clone(tc.ranges)
			want := bruteForceCountAllowedIPs(tc.ranges, domainMax)
			got := countAllowedIPs(tc.ranges, domainMax)

			if !slices.Equal(tc.ranges, orig) {
				t.Fatalf("countAllowedIPs mutated input slice: got %v, want %v", tc.ranges, orig)
			}
			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}

func TestDay20Part2Errors(t *testing.T) {
	t.Run("invalid_inputs", func(t *testing.T) {
		inputs := []struct {
			name  string
			input string
		}{
			{name: "empty", input: ""},
			{name: "whitespace_only", input: "  \n\t "},
			{name: "missing_hyphen", input: "5"},
			{name: "extra_hyphen", input: "1-2-3"},
			{name: "negative_start", input: "-1-5"},
			{name: "non_numeric", input: "a-b"},
			{name: "out_of_range_uint32", input: "0-4294967296"},
			{name: "reversed_range", input: "8-5"},
		}

		for _, tc := range inputs {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := solveDay20Part2(context.Background(), tc.input); err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			})
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := solveDay20Part2(ctx, "5-8\n0-2\n4-7\n")
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

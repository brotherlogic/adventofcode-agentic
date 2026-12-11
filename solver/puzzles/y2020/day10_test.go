package y2020

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func formatDay10Lines(nums []int64) string {
	var b strings.Builder
	for _, n := range nums {
		fmt.Fprintf(&b, "%d\n", n)
	}
	return b.String()
}

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 1) to be registered")
	}

	smallSample := []int64{16, 10, 15, 5, 1, 11, 7, 19, 6, 12, 4}
	largeSample := []int64{
		28, 33, 18, 42, 31, 14, 46, 20, 48, 47, 24,
		23, 49, 45, 19, 38, 39, 11, 1, 32, 25, 35,
		8, 17, 7, 9, 4, 2, 34, 10, 3,
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_sample",
			input: formatDay10Lines(smallSample),
			want:  "35",
		},
		{
			name:  "large_sample",
			input: formatDay10Lines(largeSample),
			want:  "220",
		},
		{
			name:  "single_adapter_1",
			input: "1\n",
			want:  "1",
		},
		{
			name:  "single_adapter_3",
			input: "3\n",
			want:  "0",
		},
		{
			name:  "chain_with_2_jolt_jump",
			input: formatDay10Lines([]int64{1, 3, 4}),
			want:  "2",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, n := range smallSample {
					fmt.Fprintf(&b, "  %d  \r\n\r\n", n)
				}
				return b.String()
			}(),
			want: "35",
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

func TestDay10Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric", input: "1\nabc\n"},
		{name: "extra_tokens", input: "1 2\n"},
		{name: "zero_rating", input: "0\n"},
		{name: "negative_rating", input: "-1\n"},
		{name: "duplicate_rating", input: "1\n1\n"},
		{name: "gap_gt_3_from_outlet", input: "4\n"},
		{name: "gap_gt_3_between_adapters", input: "1\n5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay10Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 2) to be registered")
	}

	smallSample := []int64{16, 10, 15, 5, 1, 11, 7, 19, 6, 12, 4}
	largeSample := []int64{
		28, 33, 18, 42, 31, 14, 46, 20, 48, 47, 24,
		23, 49, 45, 19, 38, 39, 11, 1, 32, 25, 35,
		8, 17, 7, 9, 4, 2, 34, 10, 3,
	}

	// 23 isolated 4-adapter blocks separated by 3-jolt gaps yield 7^23 arrangements,
	// exceeding both MaxInt64 and MaxUint64.
	var largeBlocks []int64
	for m := int64(0); m < 23; m++ {
		base := 7 * m
		if m > 0 {
			largeBlocks = append(largeBlocks, base)
		}
		largeBlocks = append(largeBlocks, base+1, base+2, base+3, base+4)
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_sample",
			input: formatDay10Lines(smallSample),
			want:  "8",
		},
		{
			name:  "large_sample",
			input: formatDay10Lines(largeSample),
			want:  "19208",
		},
		{
			name:  "single_adapter_1",
			input: "1\n",
			want:  "1",
		},
		{
			name:  "single_adapter_3",
			input: "3\n",
			want:  "1",
		},
		{
			name:  "three_consecutive_adapters",
			input: formatDay10Lines([]int64{1, 2, 3}),
			want:  "4",
		},
		{
			name:  "chain_with_2_jolt_jump",
			input: formatDay10Lines([]int64{1, 3, 4}),
			want:  "3",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, n := range smallSample {
					fmt.Fprintf(&b, "  %d  \r\n\r\n", n)
				}
				return b.String()
			}(),
			want: "8",
		},
		{
			name:  "large_arrangement_count_exceeds_uint64",
			input: formatDay10Lines(largeBlocks),
			want:  "27368747340080916343",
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

func TestDay10Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric", input: "1\nabc\n"},
		{name: "extra_tokens", input: "1 2\n"},
		{name: "zero_rating", input: "0\n"},
		{name: "negative_rating", input: "-1\n"},
		{name: "duplicate_rating", input: "1\n1\n"},
		{name: "gap_gt_3_from_outlet", input: "4\n"},
		{name: "gap_gt_3_between_adapters", input: "1\n5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay10Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 10, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

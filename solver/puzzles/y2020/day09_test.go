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

func formatDay09Lines(nums []int64) string {
	var b strings.Builder
	for _, n := range nums {
		fmt.Fprintf(&b, "%d\n", n)
	}
	return b.String()
}

func makeDay09Range(start, end int64) []int64 {
	out := make([]int64, 0, end-start+1)
	for v := start; v <= end; v++ {
		out = append(out, v)
	}
	return out
}

func TestDay09Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 9, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part1Preamble5Sample(t *testing.T) {
	const sample = "35\n20\n15\n25\n47\n40\n62\n55\n65\n95\n102\n117\n150\n182\n127\n219\n299\n277\n309\n576\n"
	nums, err := parseDay09Numbers(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	got, err := findDay09FirstInvalid(context.Background(), nums, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 127 {
		t.Fatalf("got %d, want 127", got)
	}
}

func TestDay09Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 1) to be registered")
	}

	evictBase := append([]int64{20}, makeDay09Range(1, 19)...)
	evictBase = append(evictBase, makeDay09Range(21, 25)...)
	evictBase = append(evictBase, 45)

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "preamble_1_to_25_then_26_49_100",
			input: formatDay09Lines(append(makeDay09Range(1, 25), 26, 49, 100)),
			want:  "100",
		},
		{
			name:  "preamble_1_to_25_rejects_same_value_pair_50",
			input: formatDay09Lines(append(makeDay09Range(1, 25), 50)),
			want:  "50",
		},
		{
			name:  "duplicate_value_in_window_cannot_pair_with_itself",
			input: formatDay09Lines(append(append([]int64{25, 25}, makeDay09Range(1, 23)...), 50)),
			want:  "50",
		},
		{
			name:  "sliding_window_evicts_first_number",
			input: formatDay09Lines(append(slices.Clone(evictBase), 65)),
			want:  "65",
		},
		{
			name:  "sliding_window_valid_sums_then_invalid",
			input: formatDay09Lines(append(slices.Clone(evictBase), 26, 64, 66, 200)),
			want:  "200",
		},
		{
			name:  "large_int64_values",
			input: formatDay09Lines(append(makeDay09Range(10_000_000_001, 10_000_000_025), 20_000_000_026, 99_999_999_999)),
			want:  "99999999999",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				nums := append(makeDay09Range(1, 25), 26, 49, 100)
				var b strings.Builder
				b.WriteString("\r\n")
				for _, n := range nums {
					fmt.Fprintf(&b, "  %d  \r\n\r\n", n)
				}
				return b.String()
			}(),
			want: "100",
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

func TestDay09Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric_line", input: "1\nabc\n3\n"},
		{name: "extra_token_on_line", input: "1 2\n3\n"},
		{name: "fewer_than_26_numbers", input: formatDay09Lines(makeDay09Range(1, 25))},
		{name: "all_valid_after_preamble", input: formatDay09Lines(append(makeDay09Range(1, 25), 26, 27))},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	for _, badPreamble := range []int{0, -1} {
		t.Run(fmt.Sprintf("non_positive_preamble_%d", badPreamble), func(t *testing.T) {
			if got, err := findDay09FirstInvalid(context.Background(), []int64{1, 2, 3}, badPreamble); err == nil {
				t.Fatalf("expected error for preamble %d, got %d", badPreamble, got)
			}
		})
	}
}

func TestDay09Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, formatDay09Lines(append(makeDay09Range(1, 25), 100)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay09Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 9, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay09Part2Preamble5Sample(t *testing.T) {
	const sample = "35\n20\n15\n25\n47\n40\n62\n55\n65\n95\n102\n117\n150\n182\n127\n219\n299\n277\n309\n576\n"
	nums, err := parseDay09Numbers(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	got, err := findDay09EncryptionWeakness(context.Background(), nums, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 62 {
		t.Fatalf("got %d, want 62", got)
	}
}

func TestDay09Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "preamble_1_to_25_then_52",
			input: formatDay09Lines(append(makeDay09Range(1, 25), 52)),
			want:  "13",
		},
		{
			name:  "contiguous_range_after_invalid_and_unsorted",
			input: formatDay09Lines(append(makeDay09Range(1000, 1024), 50, 18, 12, 20)),
			want:  "32",
		},
		{
			name:  "large_int64_values",
			input: formatDay09Lines(append(makeDay09Range(10_000_000_001, 10_000_000_025), 30_000_000_006)),
			want:  "20000000004",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				nums := append(makeDay09Range(1, 25), 52)
				var b strings.Builder
				b.WriteString("\r\n")
				for _, n := range nums {
					fmt.Fprintf(&b, "  %d  \r\n\r\n", n)
				}
				return b.String()
			}(),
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

func TestDay09Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "non_numeric_line", input: "1\nabc\n3\n"},
		{name: "extra_token_on_line", input: "1 2\n3\n"},
		{name: "fewer_than_26_numbers", input: formatDay09Lines(makeDay09Range(1, 25))},
		{name: "all_valid_after_preamble", input: formatDay09Lines(append(makeDay09Range(1, 25), 26, 27))},
		{name: "no_contiguous_range_for_invalid", input: formatDay09Lines(append(makeDay09Range(100, 124), 50))},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	for _, badPreamble := range []int{0, -1} {
		t.Run(fmt.Sprintf("non_positive_preamble_%d", badPreamble), func(t *testing.T) {
			if got, err := findDay09EncryptionWeakness(context.Background(), []int64{1, 2, 3}, badPreamble); err == nil {
				t.Fatalf("expected error for preamble %d, got %d", badPreamble, got)
			}
		})
	}
}

func TestDay09Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 9, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, formatDay09Lines(append(makeDay09Range(1, 25), 52)))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

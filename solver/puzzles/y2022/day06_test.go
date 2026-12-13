package y2022

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "mjqjpqmgbljsphdztnvjfqwrcgsmlb",
			want:  "7",
		},
		{
			name:  "example_2",
			input: "bvwbjplbgvbhsrlpgdmjqwftvncz",
			want:  "5",
		},
		{
			name:  "example_3",
			input: "nppdvjthqldpwncqszvftbrmjlhg",
			want:  "6",
		},
		{
			name:  "example_4",
			input: "nznrnfrfntjfmvfwmzdfjlvtqnbhcprsg",
			want:  "10",
		},
		{
			name:  "example_5",
			input: "zcfzfwzzqfrljwzlrfnpqdbhtmscgvjw",
			want:  "11",
		},
		{
			name:  "marker_at_start",
			input: "abcd",
			want:  "4",
		},
		{
			name:  "marker_at_end",
			input: "aaaabcd",
			want:  "7",
		},
		{
			name:  "surrounding_whitespace_and_crlf",
			input: "  mjqjpqmgbljsphdztnvjfqwrcgsmlb\r\n",
			want:  "7",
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

func TestDay06Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "shorter_than_four", input: "abc"},
		{name: "no_distinct_four_pair_runs", input: "aabbccdd"},
		{name: "no_distinct_four_cycle", input: "abcaabca"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mjqjpqmgbljsphdztnvjfqwrcgsmlb")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "example_1",
			input: "mjqjpqmgbljsphdztnvjfqwrcgsmlb",
			want:  "19",
		},
		{
			name:  "example_2",
			input: "bvwbjplbgvbhsrlpgdmjqwftvncz",
			want:  "23",
		},
		{
			name:  "example_3",
			input: "nppdvjthqldpwncqszvftbrmjlhg",
			want:  "23",
		},
		{
			name:  "example_4",
			input: "nznrnfrfntjfmvfwmzdfjlvtqnbhcprsg",
			want:  "29",
		},
		{
			name:  "example_5",
			input: "zcfzfwzzqfrljwzlrfnpqdbhtmscgvjw",
			want:  "26",
		},
		{
			name:  "marker_at_start",
			input: "abcdefghijklmn",
			want:  "14",
		},
		{
			name:  "marker_at_end",
			input: "aaaabcdefghijklmn",
			want:  "17",
		},
		{
			name:  "surrounding_whitespace_and_crlf",
			input: "  mjqjpqmgbljsphdztnvjfqwrcgsmlb\r\n",
			want:  "19",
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

func TestDay06Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "shorter_than_fourteen", input: "abcdefghijklm"},
		{name: "no_distinct_fourteen_pair_runs", input: "aabbccddeeffgghhiijjkkllmmnn"},
		{name: "no_distinct_fourteen_cycle", input: "abcdefghijklmaabcdefghijklma"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mjqjpqmgbljsphdztnvjfqwrcgsmlb")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

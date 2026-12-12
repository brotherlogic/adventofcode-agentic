package y2021

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day06SampleInput = "3,4,3,1,2\n"

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06SimulateSteps(t *testing.T) {
	sampleCounts, err := parseDay06Input(context.Background(), day06SampleInput)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	sampleCases := []struct {
		days int
		want uint64
	}{
		{days: 0, want: 5},
		{days: 1, want: 5},
		{days: 2, want: 6},
		{days: 3, want: 7},
		{days: 4, want: 9},
		{days: 18, want: 26},
		{days: 80, want: 5934},
		{days: 256, want: 26984457539},
	}

	for _, tc := range sampleCases {
		got, err := simulateDay06(context.Background(), sampleCounts, tc.days)
		if err != nil {
			t.Fatalf("simulateDay06(sample, %d) error: %v", tc.days, err)
		}
		if got != tc.want {
			t.Fatalf("simulateDay06(sample, %d) = %d, want %d", tc.days, got, tc.want)
		}
	}

	singleCounts, err := parseDay06Input(context.Background(), "3")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	singleCases := []struct {
		days int
		want uint64
	}{
		{days: 1, want: 1},
		{days: 2, want: 1},
		{days: 3, want: 1},
		{days: 4, want: 2},
		{days: 5, want: 2},
	}

	for _, tc := range singleCases {
		got, err := simulateDay06(context.Background(), singleCounts, tc.days)
		if err != nil {
			t.Fatalf("simulateDay06(single, %d) error: %v", tc.days, err)
		}
		if got != tc.want {
			t.Fatalf("simulateDay06(single, %d) = %d, want %d", tc.days, got, tc.want)
		}
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day06SampleInput,
			want:  "5934",
		},
		{
			name:  "crlf_and_whitespace",
			input: " \r\n 3, 4, 3, 1, 2 \r\n ",
			want:  "5934",
		},
		{
			name:  "single_fish_timer_0",
			input: "0",
			want:  "1421",
		},
		{
			name:  "all_valid_timers_0_to_8",
			input: "0,1,2,3,4,5,6,7,8\n",
			want:  "9603",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "empty_token", input: "3,,4"},
		{name: "trailing_comma", input: "3,4,"},
		{name: "leading_comma", input: ",3,4"},
		{name: "non_integer", input: "3,abc,4"},
		{name: "negative_timer", input: "-1,2"},
		{name: "out_of_range_timer", input: "3,9,4"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day06SampleInput,
			want:  "26984457539",
		},
		{
			name:  "crlf_and_whitespace",
			input: " \r\n 3, 4, 3, 1, 2 \r\n ",
			want:  "26984457539",
		},
		{
			name:  "doubled_sample_linearity",
			input: "3,4,3,1,2,3,4,3,1,2\n",
			want:  "53968915078",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "empty_token", input: "3,,4"},
		{name: "trailing_comma", input: "3,4,"},
		{name: "leading_comma", input: ",3,4"},
		{name: "non_integer", input: "3,abc,4"},
		{name: "negative_timer", input: "-1,2"},
		{name: "out_of_range_timer", input: "3,9,4"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day06SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

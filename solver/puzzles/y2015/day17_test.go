package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17CountCombinations(t *testing.T) {
	tests := []struct {
		name       string
		capacities []int
		target     int
		want       int64
		wantErr    bool
	}{
		{
			name:       "spec_sample",
			capacities: []int{20, 15, 10, 5, 5},
			target:     25,
			want:       4,
		},
		{
			name:       "order_independent",
			capacities: []int{5, 5, 10, 15, 20},
			target:     25,
			want:       4,
		},
		{
			name:       "single_exact_container",
			capacities: []int{25},
			target:     25,
			want:       1,
		},
		{
			name:       "no_valid_combination",
			capacities: []int{10, 20},
			target:     25,
			want:       0,
		},
		{
			name:       "oversized_containers_ignored",
			capacities: []int{30, 20, 5, 100},
			target:     25,
			want:       1,
		},
		{
			name:       "identical_containers",
			capacities: []int{10, 10, 10, 10},
			target:     20,
			want:       6,
		},
		{
			name:       "zero_target",
			capacities: []int{10, 20},
			target:     0,
			want:       1,
		},
		{
			name:       "negative_target",
			capacities: []int{10, 20},
			target:     -1,
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countDay17Combinations(context.Background(), tc.capacities, tc.target)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDay17Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "scaled_sample",
			input: "120\n90\n60\n30\n30\n",
			want:  "4",
		},
		{
			name:  "single_container",
			input: "150\n",
			want:  "1",
		},
		{
			name:  "no_valid_combination",
			input: "100\n40\n",
			want:  "0",
		},
		{
			name:  "duplicate_containers",
			input: "50\n50\n50\n50\n",
			want:  "4",
		},
		{
			name:  "mixed_oversized_containers",
			input: "200\n150\n151\n",
			want:  "1",
		},
		{
			name:  "crlf_blank_lines_whitespace",
			input: "\r\n  120 \r\n\r\n90\r\n 60\t\r\n30\r\n30\r\n",
			want:  "4",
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

func TestDay17Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "non_integer", input: "abc"},
		{name: "zero_capacity", input: "0"},
		{name: "negative_capacity", input: "-10"},
		{name: "extra_tokens", input: "20 15"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay17Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, "120\n90\n60\n30\n30\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17CountMinContainerCombinations(t *testing.T) {
	tests := []struct {
		name       string
		capacities []int
		target     int
		want       int64
		wantErr    bool
	}{
		{
			name:       "spec_sample",
			capacities: []int{20, 15, 10, 5, 5},
			target:     25,
			want:       3,
		},
		{
			name:       "order_independent",
			capacities: []int{5, 5, 10, 15, 20},
			target:     25,
			want:       3,
		},
		{
			name:       "smaller_count_discovered_later",
			capacities: []int{5, 5, 5, 5, 10},
			target:     20,
			want:       6,
		},
		{
			name:       "single_exact_container_beats_multi",
			capacities: []int{10, 15, 25},
			target:     25,
			want:       1,
		},
		{
			name:       "multiple_single_exact_containers",
			capacities: []int{25, 10, 15, 25},
			target:     25,
			want:       2,
		},
		{
			name:       "no_valid_combination",
			capacities: []int{10, 20},
			target:     25,
			want:       0,
		},
		{
			name:       "oversized_containers_ignored",
			capacities: []int{30, 20, 5, 100},
			target:     25,
			want:       1,
		},
		{
			name:       "identical_containers",
			capacities: []int{10, 10, 10, 10},
			target:     20,
			want:       6,
		},
		{
			name:       "zero_target",
			capacities: []int{10, 20},
			target:     0,
			want:       1,
		},
		{
			name:       "negative_target",
			capacities: []int{10, 20},
			target:     -1,
			wantErr:    true,
		},
		{
			name:       "non_positive_capacity",
			capacities: []int{10, 0},
			target:     10,
			wantErr:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := countDay17MinContainerCombinations(context.Background(), tc.capacities, tc.target)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDay17Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "scaled_sample",
			input: "120\n90\n60\n30\n30\n",
			want:  "3",
		},
		{
			name:  "single_container_beats_pairs",
			input: "100\n50\n150\n",
			want:  "1",
		},
		{
			name:  "multiple_single_containers",
			input: "150\n75\n75\n150\n",
			want:  "2",
		},
		{
			name:  "no_valid_combination",
			input: "100\n40\n",
			want:  "0",
		},
		{
			name:  "duplicate_containers",
			input: "50\n50\n50\n50\n",
			want:  "4",
		},
		{
			name:  "crlf_blank_lines_whitespace",
			input: "\r\n  120 \r\n\r\n90\r\n 60\t\r\n30\r\n30\r\n",
			want:  "3",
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

func TestDay17Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "non_integer", input: "abc"},
		{name: "zero_capacity", input: "0"},
		{name: "negative_capacity", input: "-10"},
		{name: "extra_tokens", input: "20 15"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay17Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 17, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, "120\n90\n60\n30\n30\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

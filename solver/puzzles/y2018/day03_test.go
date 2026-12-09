package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay03Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 3, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample",
			input: "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n#3 @ 5,5: 2x2\n",
			want:  "4",
		},
		{
			name:  "single_claim",
			input: "#123 @ 3,2: 5x4\n",
			want:  "0",
		},
		{
			name:  "no_overlap_adjacent",
			input: "#1 @ 0,0: 2x2\n#2 @ 2,0: 2x2\n#3 @ 0,2: 2x2\n",
			want:  "0",
		},
		{
			name:  "triple_overlap_counted_once",
			input: "#1 @ 1,1: 3x3\n#2 @ 1,1: 3x3\n#3 @ 1,1: 3x3\n",
			want:  "9",
		},
		{
			name:  "identical_and_partial_overlaps",
			input: "#1 @ 0,0: 3x3\n#2 @ 1,1: 3x3\n#3 @ 1,1: 2x2\n#4 @ 2,2: 2x2\n",
			want:  "7",
		},
		{
			name:  "blank_lines_and_crlf",
			input: "  #1 @ 1,3: 4x4\r\n\r\n#2 @ 3,1: 4x4\n  #3 @ 5,5: 2x2  \r\n",
			want:  "4",
		},
		{
			name:  "beyond_1000_coordinates",
			input: "#1 @ 1200,1500: 3x3\n#2 @ 1201,1501: 3x3\n",
			want:  "4",
		},
		{
			name:  "sparse_large_coordinates",
			input: "#1 @ 0,0: 2x2\n#2 @ 100000,100000: 2x2\n#3 @ 100001,100001: 2x2\n",
			want:  "1",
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

func TestDay03Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_hash_prefix", input: "1 @ 1,3: 4x4"},
		{name: "missing_at", input: "#1 1,3: 4x4"},
		{name: "missing_colon", input: "#1 @ 1,3 4x4"},
		{name: "missing_comma", input: "#1 @ 13: 4x4"},
		{name: "missing_x", input: "#1 @ 1,3: 44"},
		{name: "non_numeric_id", input: "#abc @ 1,3: 4x4"},
		{name: "non_numeric_coord", input: "#1 @ a,3: 4x4"},
		{name: "non_numeric_size", input: "#1 @ 1,3: 4xb"},
		{name: "zero_id", input: "#0 @ 1,3: 4x4"},
		{name: "negative_id", input: "#-1 @ 1,3: 4x4"},
		{name: "negative_left", input: "#1 @ -1,3: 4x4"},
		{name: "negative_top", input: "#1 @ 1,-3: 4x4"},
		{name: "zero_width", input: "#1 @ 1,3: 0x4"},
		{name: "zero_height", input: "#1 @ 1,3: 4x0"},
		{name: "negative_width", input: "#1 @ 1,3: -2x4"},
		{name: "negative_height", input: "#1 @ 1,3: 2x-4"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay03Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 3, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay03Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "full_sample",
			input: "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n#3 @ 5,5: 2x2\n",
			want:  "3",
		},
		{
			name:  "single_claim",
			input: "#123 @ 3,2: 5x4\n",
			want:  "123",
		},
		{
			name:  "intact_adjacent_touching_edges",
			input: "#1 @ 0,0: 2x2\n#2 @ 1,1: 2x2\n#3 @ 3,0: 2x2\n",
			want:  "3",
		},
		{
			name:  "intact_first_claim_unsorted",
			input: "#99 @ 10,10: 2x2\n#1 @ 0,0: 3x3\n#2 @ 1,1: 3x3\n",
			want:  "99",
		},
		{
			name:  "chain_overlap_with_one_intact",
			input: "#1 @ 0,0: 3x3\n#2 @ 2,0: 3x3\n#3 @ 4,0: 3x3\n#4 @ 10,10: 1x1\n",
			want:  "4",
		},
		{
			name:  "large_sparse_coordinates_and_dimensions",
			input: "#1 @ 0,0: 100000x100000\n#2 @ 99999,99999: 100000x100000\n#42 @ 500000,500000: 100000x100000\n",
			want:  "42",
		},
		{
			name:  "blank_lines_and_crlf",
			input: "  #1 @ 1,3: 4x4\r\n\r\n#2 @ 3,1: 4x4\n  #3 @ 5,5: 2x2  \r\n",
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

func TestDay03Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_hash_prefix", input: "1 @ 1,3: 4x4"},
		{name: "missing_at", input: "#1 1,3: 4x4"},
		{name: "missing_colon", input: "#1 @ 1,3 4x4"},
		{name: "missing_comma", input: "#1 @ 13: 4x4"},
		{name: "missing_x", input: "#1 @ 1,3: 44"},
		{name: "non_numeric_id", input: "#abc @ 1,3: 4x4"},
		{name: "non_numeric_coord", input: "#1 @ a,3: 4x4"},
		{name: "non_numeric_size", input: "#1 @ 1,3: 4xb"},
		{name: "zero_id", input: "#0 @ 1,3: 4x4"},
		{name: "negative_id", input: "#-1 @ 1,3: 4x4"},
		{name: "negative_left", input: "#1 @ -1,3: 4x4"},
		{name: "negative_top", input: "#1 @ 1,-3: 4x4"},
		{name: "zero_width", input: "#1 @ 1,3: 0x4"},
		{name: "zero_height", input: "#1 @ 1,3: 4x0"},
		{name: "negative_width", input: "#1 @ 1,3: -2x4"},
		{name: "negative_height", input: "#1 @ 1,3: 2x-4"},
		{name: "all_overlapping", input: "#1 @ 0,0: 3x3\n#2 @ 1,1: 3x3\n"},
		{name: "multiple_intact", input: "#1 @ 0,0: 2x2\n#2 @ 2,0: 2x2\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay03Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 3, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n#3 @ 5,5: 2x2\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

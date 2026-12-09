package y2018

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay08Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 8, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 1) to be registered")
	}

	var deepBuilder strings.Builder
	for i := 0; i < 5000; i++ {
		deepBuilder.WriteString("1 1 ")
	}
	deepBuilder.WriteString("0 1 7")
	for i := 0; i < 5000; i++ {
		deepBuilder.WriteString(" 1")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2",
			want:  "138",
		},
		{
			name:  "sample_multiline_crlf",
			input: "\r\n  2\t3 0 3\r\n10 11 12\t\r\n1 1 0 1 99 2\r\n1 1 2  \r\n",
			want:  "138",
		},
		{
			name:  "single_leaf",
			input: "0 3 5 10 15",
			want:  "30",
		},
		{
			name:  "single_leaf_zero_metadata",
			input: "0 0",
			want:  "0",
		},
		{
			name:  "root_with_zero_metadata_and_children",
			input: "2 0 0 2 3 4 0 1 5",
			want:  "12",
		},
		{
			name:  "deep_nested_tree",
			input: deepBuilder.String(),
			want:  "5007",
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

func TestDay08Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "truncated_root_header", input: "0"},
		{name: "non_integer_token", input: "0 1 abc"},
		{name: "negative_child_count", input: "-1 0"},
		{name: "negative_metadata_count", input: "0 -1"},
		{name: "truncated_metadata", input: "0 3 1 2"},
		{name: "truncated_child_header", input: "1 0"},
		{name: "truncated_child_metadata", input: "1 1 0 2 5"},
		{name: "huge_declared_child_count", input: "1000000000 0"},
		{name: "trailing_extra_integers", input: "0 1 5 99"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay08Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 8, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay08Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 2) to be registered")
	}

	var deepBuilder strings.Builder
	for i := 0; i < 5000; i++ {
		deepBuilder.WriteString("1 1 ")
	}
	deepBuilder.WriteString("0 1 7")
	for i := 0; i < 5000; i++ {
		deepBuilder.WriteString(" 1")
	}

	var expBuilder strings.Builder
	for i := 0; i < 30; i++ {
		expBuilder.WriteString("1 2 ")
	}
	expBuilder.WriteString("0 1 1")
	for i := 0; i < 30; i++ {
		expBuilder.WriteString(" 1 1")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2",
			want:  "66",
		},
		{
			name:  "sample_multiline_crlf",
			input: "\r\n  2\t3 0 3\r\n10 11 12\t\r\n1 1 0 1 99 2\r\n1 1 2  \r\n",
			want:  "66",
		},
		{
			name:  "single_leaf",
			input: "0 3 5 10 15",
			want:  "30",
		},
		{
			name:  "single_leaf_zero_metadata",
			input: "0 0",
			want:  "0",
		},
		{
			name:  "root_with_zero_metadata_and_children",
			input: "2 0 0 2 3 4 0 1 5",
			want:  "0",
		},
		{
			name:  "zero_out_of_bounds_and_duplicate_refs",
			input: "2 6 0 2 4 5 0 1 7 0 2 3 2 1 99",
			want:  "23",
		},
		{
			name:  "deep_nested_tree",
			input: deepBuilder.String(),
			want:  "7",
		},
		{
			name:  "exponential_ref_chain_memoized",
			input: expBuilder.String(),
			want:  "1073741824",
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

func TestDay08Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n  "},
		{name: "truncated_root_header", input: "0"},
		{name: "non_integer_token", input: "0 1 abc"},
		{name: "negative_child_count", input: "-1 0"},
		{name: "negative_metadata_count", input: "0 -1"},
		{name: "truncated_metadata", input: "0 3 1 2"},
		{name: "truncated_child_header", input: "1 0"},
		{name: "truncated_child_metadata", input: "1 1 0 2 5"},
		{name: "huge_declared_child_count", input: "1000000000 0"},
		{name: "trailing_extra_integers", input: "0 1 5 99"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay08Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 8, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

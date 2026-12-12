package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13SampleInput = `6,10
0,14
9,10
0,3
10,4
4,11
6,0
6,12
4,1
0,13
10,12
3,4
3,0
8,4
1,10
2,14
8,10
9,0

fold along y=7
fold along x=5
`

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day13SampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day13SampleInput,
			want:  "17",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "17",
		},
		{
			name:  "first_fold_vertical_x",
			input: "0,0\n10,0\n2,1\n8,1\n4,2\n7,2\n\nfold along x=5\n",
			want:  "4",
		},
		{
			name:  "ignores_subsequent_folds",
			input: "0,0\n10,0\n0,8\n\nfold along y=5\nfold along x=5\n",
			want:  "3",
		},
		{
			name:  "duplicate_input_dots",
			input: "1,1\n1,1\n0,5\n\nfold along y=3\n",
			want:  "2",
		},
		{
			name:  "dots_all_on_unchanged_side",
			input: "0,0\n1,2\n2,3\n\nfold along y=5\n",
			want:  "3",
		},
		{
			name:  "dots_all_folded_over",
			input: "0,8\n0,8\n2,7\n\nfold along y=5\n",
			want:  "2",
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

func TestDay13Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_folds", input: "0,0\n1,2\n"},
		{name: "missing_dots", input: "fold along y=5\n"},
		{name: "dot_after_fold", input: "0,0\nfold along y=5\n1,1\n"},
		{name: "missing_comma", input: "10\nfold along y=5\n"},
		{name: "extra_comma", input: "1,2,3\nfold along y=5\n"},
		{name: "non_integer_x", input: "a,2\nfold along y=5\n"},
		{name: "non_integer_y", input: "1,b\nfold along y=5\n"},
		{name: "negative_x", input: "-1,2\nfold along y=5\n"},
		{name: "negative_y", input: "1,-2\nfold along y=5\n"},
		{name: "wrong_fold_prefix", input: "0,0\nfold y=5\n"},
		{name: "invalid_fold_axis", input: "0,0\nfold along z=3\n"},
		{name: "missing_fold_equals", input: "0,0\nfold along y 5\n"},
		{name: "non_integer_fold_pos", input: "0,0\nfold along y=abc\n"},
		{name: "negative_fold_pos", input: "0,0\nfold along x=-1\n"},
		{name: "dot_on_y_fold_line", input: "0,5\nfold along y=5\n"},
		{name: "dot_on_x_fold_line", input: "5,0\nfold along x=5\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay13Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 13, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

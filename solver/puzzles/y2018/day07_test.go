package y2018

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 7, 1) to be registered")
	}

	sample := "Step C must be finished before step A can begin.\n" +
		"Step C must be finished before step F can begin.\n" +
		"Step A must be finished before step B can begin.\n" +
		"Step A must be finished before step D can begin.\n" +
		"Step B must be finished before step E can begin.\n" +
		"Step D must be finished before step E can begin.\n" +
		"Step F must be finished before step E can begin.\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: sample,
			want:  "CABDFE",
		},
		{
			name: "sample_crlf_and_blank_lines",
			input: "\r\n  Step C must be finished before step A can begin.  \r\n" +
				"\r\n" +
				"Step C must be finished before step F can begin.\r\n" +
				"Step A must be finished before step B can begin.\r\n" +
				"Step A must be finished before step D can begin.\r\n" +
				"Step B must be finished before step E can begin.\r\n" +
				"Step D must be finished before step E can begin.\r\n" +
				"Step F must be finished before step E can begin.\r\n\r\n",
			want: "CABDFE",
		},
		{
			name:  "single_dependency",
			input: "Step B must be finished before step A can begin.\n",
			want:  "BA",
		},
		{
			name: "disconnected_components",
			input: "Step Z must be finished before step Y can begin.\n" +
				"Step B must be finished before step A can begin.\n",
			want: "BAZY",
		},
		{
			name:  "duplicate_edges",
			input: sample + "Step C must be finished before step A can begin.\n",
			want:  "CABDFE",
		},
		{
			name: "multi_prereq_unlocks_earlier_letter",
			input: "Step D must be finished before step A can begin.\n" +
				"Step C must be finished before step A can begin.\n" +
				"Step C must be finished before step B can begin.\n",
			want: "CBDA",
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

func TestDay07Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 7, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "malformed_line", input: "Step C before step A\n"},
		{name: "multi_char_step", input: "Step AB must be finished before step C can begin.\n"},
		{name: "lowercase_step", input: "Step a must be finished before step B can begin.\n"},
		{name: "digit_step", input: "Step 1 must be finished before step A can begin.\n"},
		{name: "self_loop", input: "Step A must be finished before step A can begin.\n"},
		{
			name: "two_node_cycle",
			input: "Step A must be finished before step B can begin.\n" +
				"Step B must be finished before step A can begin.\n",
		},
		{
			name: "partial_cycle",
			input: "Step A must be finished before step B can begin.\n" +
				"Step B must be finished before step C can begin.\n" +
				"Step C must be finished before step B can begin.\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay07Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Step C must be finished before step A can begin.\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

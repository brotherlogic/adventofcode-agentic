package y2021

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12SmallSampleInput = `start-A
start-b
A-c
A-b
b-d
A-end
b-end
`

const day12MediumSampleInput = `dc-end
HN-start
start-kj
dc-start
dc-HN
LN-dc
HN-end
kj-sa
kj-HN
kj-dc
`

const day12LargeSampleInput = `fs-end
he-DX
fs-he
start-DX
pj-DX
end-zg
zg-sl
zg-pj
pj-he
RW-he
fs-DX
pj-RW
zg-RW
start-pj
he-WI
zg-he
pj-fs
start-RW
`

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 1) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day12SmallSampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_sample",
			input: day12SmallSampleInput,
			want:  "10",
		},
		{
			name:  "medium_sample",
			input: day12MediumSampleInput,
			want:  "19",
		},
		{
			name:  "large_sample",
			input: day12LargeSampleInput,
			want:  "226",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "10",
		},
		{
			name:  "direct_start_to_end",
			input: "start-end\n",
			want:  "1",
		},
		{
			name:  "duplicate_edges_deduplicated",
			input: "start-A\nA-start\nA-end\nend-A\n",
			want:  "1",
		},
		{
			name:  "disconnected_start_end",
			input: "start-a\nb-end\n",
			want:  "0",
		},
		{
			name:  "dead_end_big_cycle_unreachable_to_end",
			input: "start-a\na-end\na-X\nX-Y\n",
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

func TestDay12Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_hyphen", input: "startA\n"},
		{name: "extra_hyphen", input: "start-A-end\n"},
		{name: "empty_left", input: "-end\n"},
		{name: "empty_right", input: "start-\n"},
		{name: "mixed_case", input: "start-Ab\nAb-end\n"},
		{name: "non_alpha", input: "start-a1\na1-end\n"},
		{name: "missing_start", input: "A-end\n"},
		{name: "missing_end", input: "start-A\n"},
		{name: "infinite_big_cave_cycle", input: "start-A\nA-B\nB-end\n"},
		{name: "infinite_big_cave_self_loop", input: "start-A\nA-A\nA-end\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day12SmallSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 2) to be registered")
	}

	crlfSample := "\r\n" + strings.ReplaceAll(strings.TrimSpace(day12SmallSampleInput), "\n", "\r\n\r\n") + "\r\n  \r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_sample",
			input: day12SmallSampleInput,
			want:  "36",
		},
		{
			name:  "medium_sample",
			input: day12MediumSampleInput,
			want:  "103",
		},
		{
			name:  "large_sample",
			input: day12LargeSampleInput,
			want:  "3509",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "36",
		},
		{
			name:  "direct_start_to_end",
			input: "start-end\n",
			want:  "1",
		},
		{
			name:  "duplicate_edges_deduplicated",
			input: "start-A\nA-start\nA-end\nend-A\n",
			want:  "1",
		},
		{
			name:  "disconnected_start_end",
			input: "start-a\nb-end\n",
			want:  "0",
		},
		{
			name:  "dead_end_big_cycle_unreachable_to_end",
			input: "start-a\na-end\na-b\nb-X\nX-Y\n",
			want:  "2",
		},
		{
			name:  "start_never_revisited",
			input: "start-a\na-end\n",
			want:  "1",
		},
		{
			name:  "end_terminates_immediately",
			input: "start-a\na-end\nend-b\n",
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

func TestDay12Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_hyphen", input: "startA\n"},
		{name: "extra_hyphen", input: "start-A-end\n"},
		{name: "empty_left", input: "-end\n"},
		{name: "empty_right", input: "start-\n"},
		{name: "mixed_case", input: "start-Ab\nAb-end\n"},
		{name: "non_alpha", input: "start-a1\na1-end\n"},
		{name: "missing_start", input: "A-end\n"},
		{name: "missing_end", input: "start-A\n"},
		{name: "infinite_big_cave_cycle", input: "start-A\nA-B\nB-end\n"},
		{name: "infinite_big_cave_self_loop", input: "start-A\nA-A\nA-end\n"},
		{name: "infinite_big_cave_cycle_via_small_revisit", input: "start-a\na-end\na-X\nX-Y\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay12Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 12, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day12SmallSampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

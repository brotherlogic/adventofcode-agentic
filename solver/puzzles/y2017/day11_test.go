package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "three_ne",
			input: "ne,ne,ne",
			want:  "3",
		},
		{
			name:  "ne_ne_sw_sw_origin",
			input: "ne,ne,sw,sw",
			want:  "0",
		},
		{
			name:  "ne_ne_s_s",
			input: "ne,ne,s,s",
			want:  "2",
		},
		{
			name:  "se_sw_se_sw_sw",
			input: "se,sw,se,sw,sw",
			want:  "3",
		},
		{
			name:  "single_n",
			input: "n",
			want:  "1",
		},
		{
			name:  "single_ne",
			input: "ne",
			want:  "1",
		},
		{
			name:  "single_se",
			input: "se",
			want:  "1",
		},
		{
			name:  "single_s",
			input: "s",
			want:  "1",
		},
		{
			name:  "single_sw",
			input: "sw",
			want:  "1",
		},
		{
			name:  "single_nw",
			input: "nw",
			want:  "1",
		},
		{
			name:  "full_six_step_loop",
			input: "n,ne,se,s,sw,nw",
			want:  "0",
		},
		{
			name:  "adjacent_n_se",
			input: "n,se",
			want:  "1",
		},
		{
			name:  "adjacent_ne_s",
			input: "ne,s",
			want:  "1",
		},
		{
			name:  "adjacent_se_sw",
			input: "se,sw",
			want:  "1",
		},
		{
			name:  "adjacent_s_nw",
			input: "s,nw",
			want:  "1",
		},
		{
			name:  "adjacent_sw_n",
			input: "sw,n",
			want:  "1",
		},
		{
			name:  "adjacent_nw_ne",
			input: "nw,ne",
			want:  "1",
		},
		{
			name:  "crlf_and_outer_whitespace",
			input: "\r\n  ne, ne, s, s \r\n",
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

func TestDay11Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "empty_element", input: "ne,,sw"},
		{name: "trailing_comma", input: "ne,sw,"},
		{name: "leading_comma", input: ",ne,sw"},
		{name: "east", input: "e"},
		{name: "west", input: "w"},
		{name: "north_word", input: "north"},
		{name: "uppercase", input: "NE"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "ne,ne,ne")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "three_ne",
			input: "ne,ne,ne",
			want:  "3",
		},
		{
			name:  "ne_ne_sw_sw_returns_to_origin",
			input: "ne,ne,sw,sw",
			want:  "2",
		},
		{
			name:  "ne_ne_s_s",
			input: "ne,ne,s,s",
			want:  "2",
		},
		{
			name:  "se_sw_se_sw_sw",
			input: "se,sw,se,sw,sw",
			want:  "3",
		},
		{
			name:  "peak_then_cross_origin",
			input: "n,n,n,s,s,s,s",
			want:  "3",
		},
		{
			name:  "full_six_step_loop",
			input: "n,ne,se,s,sw,nw",
			want:  "2",
		},
		{
			name:  "early_peak_then_oscillation",
			input: "ne,ne,ne,ne,sw,sw,sw,sw,n,s,n,s",
			want:  "4",
		},
		{
			name:  "mid_walk_peak",
			input: "n,s,se,se,se,nw,nw",
			want:  "3",
		},
		{
			name:  "single_n",
			input: "n",
			want:  "1",
		},
		{
			name:  "single_ne",
			input: "ne",
			want:  "1",
		},
		{
			name:  "single_se",
			input: "se",
			want:  "1",
		},
		{
			name:  "single_s",
			input: "s",
			want:  "1",
		},
		{
			name:  "single_sw",
			input: "sw",
			want:  "1",
		},
		{
			name:  "single_nw",
			input: "nw",
			want:  "1",
		},
		{
			name:  "crlf_and_outer_whitespace",
			input: "\r\n  ne, ne, sw, sw \r\n",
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

func TestDay11Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "empty_element", input: "ne,,sw"},
		{name: "trailing_comma", input: "ne,sw,"},
		{name: "leading_comma", input: ",ne,sw"},
		{name: "east", input: "e"},
		{name: "west", input: "w"},
		{name: "north_word", input: "north"},
		{name: "uppercase", input: "NE"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 11, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "ne,ne,ne")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

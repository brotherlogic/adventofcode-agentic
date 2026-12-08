package y2016

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay02Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 2, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: "ULL\nRRDDD\nLURDL\nUUUUD", want: "1985"},
		{name: "single_up", input: "U", want: "2"},
		{name: "clamp_up", input: "UUU", want: "2"},
		{name: "clamp_left", input: "LLLL", want: "4"},
		{name: "clamp_right", input: "RRRR", want: "6"},
		{name: "clamp_down", input: "DDDD", want: "8"},
		{name: "corners_and_persistence", input: "UUULLL\nDDDRRR\nUUURRR\nDDDLLL", want: "1937"},
		{name: "crlf_whitespace_blank_lines", input: "  ULL \r\n RRDDD\r\n\n LURDL\n UUUUD \n", want: "1985"},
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

func TestDay02Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "invalid_char", input: "ULX"},
		{name: "lowercase", input: "ull"},
		{name: "space_inside_line", input: "U L"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "ULL\nRRDDD\nLURDL\nUUUUD")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay02Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2016, Day: 2, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay02Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "sample", input: "ULL\nRRDDD\nLURDL\nUUUUD", want: "5DB3"},
		{name: "start_edges_from_5", input: "U\nD\nL", want: "555"},
		{name: "walk_all_extremes", input: "RRUU\nDDDD\nUURR\nLLLL", want: "1D95"},
		{name: "edge_clamp_all_boundaries", input: "RUU\nUL\nRR\nUR\nDD\nDR\nLL\nDL\nUU", want: "2244CCAA2"},
		{name: "top_tip_and_bottom_tip_clamps", input: "RRUU\nULR\nDDDD\nDLR", want: "11DD"},
		{name: "crlf_whitespace_blank_lines", input: "  ULL \r\n RRDDD\r\n\n LURDL\n UUUUD \n", want: "5DB3"},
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

func TestDay02Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t  "},
		{name: "invalid_char", input: "ULX"},
		{name: "lowercase", input: "ull"},
		{name: "space_inside_line", input: "U L"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay02Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2016, 2, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "ULL\nRRDDD\nLURDL\nUUUUD")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

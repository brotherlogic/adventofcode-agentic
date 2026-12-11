package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay17Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 17, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: ".#.\n..#\n###\n",
			want:  "112",
		},
		{
			name:  "crlf_and_whitespace",
			input: "  .#.\r\n..#\r\n###  \r\n",
			want:  "112",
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

func TestDay17Part1IntermediateCycles(t *testing.T) {
	initial, err := parseDay17Input(context.Background(), ".#.\n..#\n###\n")
	if err != nil {
		t.Fatalf("parseDay17Input failed: %v", err)
	}

	tests := []struct {
		cycles int
		want   int
	}{
		{cycles: 0, want: 5},
		{cycles: 1, want: 11},
		{cycles: 2, want: 21},
		{cycles: 3, want: 38},
		{cycles: 6, want: 112},
	}

	for _, tc := range tests {
		final, err := simulateDay173D(context.Background(), initial, tc.cycles)
		if err != nil {
			t.Fatalf("cycles=%d unexpected error: %v", tc.cycles, err)
		}
		if len(final) != tc.want {
			t.Fatalf("cycles=%d: got %d active cubes, want %d", tc.cycles, len(final), tc.want)
		}
	}
}

func TestDay17Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_inactive",
			input: "...\n...\n...",
			want:  "0",
		},
		{
			name:  "single_active_cube",
			input: "#",
			want:  "0",
		},
		{
			name:  "two_by_two_still_life",
			input: "##\n##",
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

func TestDay17Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_character", input: ".#.\n.X.\n###"},
		{name: "ragged_row_widths", input: ".#.\n..\n###"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay17Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, ".#.\n..#\n###\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay17Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 17, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay17Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: ".#.\n..#\n###\n",
			want:  "848",
		},
		{
			name:  "crlf_and_whitespace",
			input: "  .#.\r\n..#\r\n###  \r\n",
			want:  "848",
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

func TestDay17Part2IntermediateCycles(t *testing.T) {
	initial3D, err := parseDay17Input(context.Background(), ".#.\n..#\n###\n")
	if err != nil {
		t.Fatalf("parseDay17Input failed: %v", err)
	}
	initial := day17Initial4D(initial3D)

	tests := []struct {
		cycles int
		want   int
	}{
		{cycles: 0, want: 5},
		{cycles: 1, want: 29},
		{cycles: 2, want: 60},
		{cycles: 6, want: 848},
	}

	for _, tc := range tests {
		final, err := simulateDay174D(context.Background(), initial, tc.cycles)
		if err != nil {
			t.Fatalf("cycles=%d unexpected error: %v", tc.cycles, err)
		}
		if len(final) != tc.want {
			t.Fatalf("cycles=%d: got %d active cubes, want %d", tc.cycles, len(final), tc.want)
		}
	}
}

func TestDay17Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_inactive",
			input: "...\n...\n...",
			want:  "0",
		},
		{
			name:  "single_active_cube",
			input: "#",
			want:  "0",
		},
		{
			name:  "two_by_two_still_life",
			input: "##\n##",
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

func TestDay17Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "invalid_character", input: ".#.\n.X.\n###"},
		{name: "ragged_row_widths", input: ".#.\n..\n###"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay17Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 17, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, ".#.\n..#\n###\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

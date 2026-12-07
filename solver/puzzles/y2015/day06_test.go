package y2015

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "turn_on_all", input: "turn on 0,0 through 999,999", want: "1000000"},
		{name: "toggle_first_row", input: "toggle 0,0 through 999,0", want: "1000"},
		{name: "turn_off_middle_from_off", input: "turn off 499,499 through 500,500", want: "0"},
		{
			name:  "combined_spec_examples",
			input: "turn on 0,0 through 999,999\ntoggle 0,0 through 999,0\nturn off 499,499 through 500,500\n",
			want:  "998996",
		},
		{name: "single_light", input: "turn on 0,0 through 0,0", want: "1"},
		{name: "three_by_three", input: "turn on 0,0 through 2,2", want: "9"},
		{
			name:  "toggle_twice_cancels",
			input: "turn on 0,0 through 2,2\ntoggle 0,0 through 2,2\ntoggle 0,0 through 2,2\n",
			want:  "9",
		},
		{name: "reversed_corners", input: "turn on 2,2 through 0,0", want: "9"},
		{
			name:  "corner_bounds",
			input: "turn on 999,999 through 999,999\nturn on 0,999 through 0,999\nturn on 999,0 through 999,0\nturn on 0,0 through 0,0\n",
			want:  "4",
		},
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{
			name:  "crlf_and_blank_lines",
			input: "turn on 0,0 through 2,2\r\n\r\nturn off 1,1 through 1,1\r\n",
			want:  "8",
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

func TestDay06Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unknown_command", input: "blink 0,0 through 2,2"},
		{name: "missing_through", input: "turn on 0,0 to 2,2"},
		{name: "malformed_coordinate", input: "turn on 0,0,1 through 2,2"},
		{name: "non_numeric_coordinate", input: "turn on a,0 through 2,2"},
		{name: "negative_coordinate", input: "turn on -1,0 through 2,2"},
		{name: "out_of_bounds_coordinate", input: "turn on 0,0 through 1000,2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay06Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "turn on 0,0 through 2,2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "single_light", input: "turn on 0,0 through 0,0", want: "1"},
		{name: "toggle_all", input: "toggle 0,0 through 999,999", want: "2000000"},
		{name: "turn_off_middle_from_zero", input: "turn off 499,499 through 500,500", want: "0"},
		{
			name:  "brightness_floor_clamp",
			input: "turn on 0,0 through 1,1\nturn off 0,0 through 1,1\nturn off 0,0 through 1,1\n",
			want:  "0",
		},
		{
			name:  "accumulated_brightness",
			input: "turn on 0,0 through 1,1\ntoggle 0,0 through 1,1\nturn off 0,0 through 0,0\n",
			want:  "11",
		},
		{
			name:  "combined_overlapping_commands",
			input: "turn on 0,0 through 999,999\ntoggle 0,0 through 999,0\nturn off 499,499 through 500,500\n",
			want:  "1001996",
		},
		{name: "reversed_corners", input: "turn on 2,2 through 0,0", want: "9"},
		{name: "empty", input: "", want: "0"},
		{name: "whitespace_only", input: " \t\r\n ", want: "0"},
		{
			name:  "crlf_and_blank_lines",
			input: "turn on 0,0 through 2,2\r\n\r\nturn off 1,1 through 1,1\r\n",
			want:  "8",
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

func TestDay06Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "unknown_command", input: "blink 0,0 through 2,2"},
		{name: "missing_through", input: "turn on 0,0 to 2,2"},
		{name: "malformed_coordinate", input: "turn on 0,0,1 through 2,2"},
		{name: "non_numeric_coordinate", input: "turn on a,0 through 2,2"},
		{name: "negative_coordinate", input: "turn on -1,0 through 2,2"},
		{name: "out_of_bounds_coordinate", input: "turn on 0,0 through 1000,2"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay06Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "turn on 0,0 through 2,2")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

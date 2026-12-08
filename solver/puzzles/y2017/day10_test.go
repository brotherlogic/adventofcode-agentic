package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part1SmallListExample(t *testing.T) {
	got, err := solveDay10Part1WithSize(context.Background(), "3, 4, 1, 5", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}

	list := []int{0, 1, 2, 3, 4}
	pos, skip, err := knotHashRound(context.Background(), list, []int{3, 4, 1, 5}, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error from knotHashRound: %v", err)
	}

	wantList := []int{3, 4, 2, 1, 0}
	if !slices.Equal(list, wantList) {
		t.Fatalf("final list = %v, want %v", list, wantList)
	}
	if pos != 4 || skip != 4 {
		t.Fatalf("got (pos=%d, skip=%d), want (pos=4, skip=4)", pos, skip)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 10, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_lengths_on_256",
			input: "3,4,1,5",
			want:  "2",
		},
		{
			name:  "wrap_around_256",
			input: "200,100",
			want:  "58806",
		},
		{
			name:  "zero_length",
			input: "0",
			want:  "0",
		},
		{
			name:  "single_element_length",
			input: "1",
			want:  "0",
		},
		{
			name:  "full_list_reversal",
			input: "256",
			want:  "64770",
		},
		{
			name:  "crlf_and_outer_whitespace",
			input: "\r\n  3, 4, 1, 5 \r\n",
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

func TestDay10Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 10, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "empty_element", input: "3,,4"},
		{name: "trailing_comma", input: "3,4,"},
		{name: "leading_comma", input: ",3,4"},
		{name: "non_integer", input: "abc"},
		{name: "negative_length", input: "-1"},
		{name: "exceeds_list_size", input: "257"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	t.Run("exceeds_small_list_size", func(t *testing.T) {
		if got, err := solveDay10Part1WithSize(context.Background(), "6", 5); err == nil {
			t.Fatalf("expected error for length > listSize, got %q", got)
		}
	})

	t.Run("list_size_too_small", func(t *testing.T) {
		if got, err := solveDay10Part1WithSize(context.Background(), "0", 1); err == nil {
			t.Fatalf("expected error for listSize < 2, got %q", got)
		}
	})
}

func TestDay10Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "3,4,1,5")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

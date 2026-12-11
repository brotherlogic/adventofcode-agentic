package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay25Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 25, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 25, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay25Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 25, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_card_then_door",
			input: "5764801\n17807724\n",
			want:  "14897079",
		},
		{
			name:  "sample_door_then_card",
			input: "17807724\n5764801\n",
			want:  "14897079",
		},
		{
			name:  "crlf_blank_lines_and_spaces",
			input: "\r\n  5764801 \r\n\r\n 17807724  \r\n",
			want:  "14897079",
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

func TestDay25TransformAndLoopSize(t *testing.T) {
	transformTests := []struct {
		name     string
		subject  int64
		loopSize int64
		want     int64
	}{
		{name: "loop_zero", subject: 7, loopSize: 0, want: 1},
		{name: "card_sample", subject: 7, loopSize: 8, want: 5764801},
		{name: "door_sample", subject: 7, loopSize: 11, want: 17807724},
		{name: "enc_from_door_pub", subject: 17807724, loopSize: 8, want: 14897079},
		{name: "enc_from_card_pub", subject: 5764801, loopSize: 11, want: 14897079},
	}

	for _, tc := range transformTests {
		t.Run(tc.name, func(t *testing.T) {
			got := transformDay25(tc.subject, tc.loopSize)
			if got != tc.want {
				t.Fatalf("transformDay25(%d, %d) = %d, want %d", tc.subject, tc.loopSize, got, tc.want)
			}
		})
	}

	loopTests := []struct {
		name      string
		publicKey int64
		want      int64
	}{
		{name: "key_1", publicKey: 1, want: 0},
		{name: "key_7", publicKey: 7, want: 1},
		{name: "card_sample", publicKey: 5764801, want: 8},
		{name: "door_sample", publicKey: 17807724, want: 11},
		{name: "synthetic_123456", publicKey: transformDay25(7, 123456), want: 123456},
	}

	for _, tc := range loopTests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := findDay25LoopSize(context.Background(), tc.publicKey)
			if err != nil {
				t.Fatalf("findDay25LoopSize(%d) unexpected error: %v", tc.publicKey, err)
			}
			if got != tc.want {
				t.Fatalf("findDay25LoopSize(%d) = %d, want %d", tc.publicKey, got, tc.want)
			}
		})
	}
}

func TestDay25Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 25, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "identical_keys",
			input: "5764801\n5764801\n",
			want:  "16669039",
		},
		{
			name:  "loop_size_zero",
			input: "1\n17807724\n",
			want:  "1",
		},
		{
			name:  "loop_size_one",
			input: "7\n17807724\n",
			want:  "17807724",
		},
		{
			name:  "synthetic_larger_loops",
			input: "9165421\n5812120\n",
			want:  "4879593",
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

func TestDay25Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 25, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "single_key", input: "5764801\n"},
		{name: "three_keys", input: "5764801\n17807724\n12345\n"},
		{name: "non_integer", input: "5764801\nabc\n"},
		{name: "zero_key", input: "0\n17807724\n"},
		{name: "negative_key", input: "-5\n17807724\n"},
		{name: "modulus_key", input: "20201227\n17807724\n"},
		{name: "above_modulus_key", input: "20201228\n17807724\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := fn(ctx, "5764801\n17807724\n"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

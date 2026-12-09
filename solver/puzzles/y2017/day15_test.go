package y2017

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay15Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 15, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15FirstFivePairs(t *testing.T) {
	wantPairs := [][2]uint64{
		{1092455, 430625591},
		{1181022009, 1233683848},
		{245556042, 1431495498},
		{1744312007, 137874439},
		{1352636452, 285222916},
	}

	a := uint64(65)
	b := uint64(8921)
	for i, want := range wantPairs {
		a = day15Next(a, day15FactorA)
		b = day15Next(b, day15FactorB)
		if a != want[0] || b != want[1] {
			t.Fatalf("pair %d: got (%d, %d), want (%d, %d)", i+1, a, b, want[0], want[1])
		}
	}

	matches, err := countDay15Matches(context.Background(), 65, 8921, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if matches != 1 {
		t.Fatalf("got %d matches after 5 pairs, want 1", matches)
	}
}

func TestDay15NextMatchesModulo(t *testing.T) {
	values := []uint64{
		0,
		1,
		65,
		8921,
		123456789,
		1073741823,
		2147483645,
		day15Mod - 1,
	}
	factors := []uint64{day15FactorA, day15FactorB}

	for _, factor := range factors {
		for _, prev := range values {
			got := day15Next(prev, factor)
			want := (prev * factor) % day15Mod
			if got != want {
				t.Fatalf("day15Next(%d, %d) = %d, want %d", prev, factor, got, want)
			}
		}
	}
}

func TestDay15Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "Generator A starts with 65\nGenerator B starts with 8921\n",
			want:  "588",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: "  Generator   A   starts with 65 \r\n\r\n\tGenerator B starts with 8921\r\n",
			want:  "588",
		},
		{
			name:  "reversed_generator_order",
			input: "Generator B starts with 8921\nGenerator A starts with 65\n",
			want:  "588",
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

func TestDay15Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_generator_b", input: "Generator A starts with 65\n"},
		{name: "missing_generator_a", input: "Generator B starts with 8921\n"},
		{name: "duplicate_generator_a", input: "Generator A starts with 65\nGenerator A starts with 65\nGenerator B starts with 8921\n"},
		{name: "unknown_generator", input: "Generator C starts with 65\nGenerator B starts with 8921\n"},
		{name: "malformed_line", input: "Generator A starts 65\nGenerator B starts with 8921\n"},
		{name: "negative_starting_value", input: "Generator A starts with -1\nGenerator B starts with 8921\n"},
		{name: "non_numeric_starting_value", input: "Generator A starts with abc\nGenerator B starts with 8921\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Generator A starts with 65\nGenerator B starts with 8921\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay15Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 15, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay15Part2FirstFivePairsAndFirstMatch(t *testing.T) {
	wantPairs := [][2]uint64{
		{1352636452, 1233683848},
		{1992081072, 862516352},
		{530830436, 1159784568},
		{1980017072, 1616057672},
		{740335192, 412269392},
	}

	a := uint64(65)
	b := uint64(8921)
	for i := 1; i <= 1056; i++ {
		a = day15NextMultiple(a, day15FactorA, day15Part2MaskA)
		b = day15NextMultiple(b, day15FactorB, day15Part2MaskB)
		if i <= len(wantPairs) {
			want := wantPairs[i-1]
			if a != want[0] || b != want[1] {
				t.Fatalf("pair %d: got (%d, %d), want (%d, %d)", i, a, b, want[0], want[1])
			}
		}
		if i == 1056 {
			if a != 1023762912 || b != 896885216 {
				t.Fatalf("pair 1056: got (%d, %d), want (1023762912, 896885216)", a, b)
			}
			if (a & day15Low16Mask) != (b & day15Low16Mask) {
				t.Fatalf("pair 1056 low 16 bits do not match: %d vs %d", a, b)
			}
		}
	}

	for _, tc := range []struct {
		pairs int
		want  int
	}{
		{pairs: 5, want: 0},
		{pairs: 1055, want: 0},
		{pairs: 1056, want: 1},
	} {
		matches, err := countDay15Part2Matches(context.Background(), 65, 8921, tc.pairs)
		if err != nil {
			t.Fatalf("countDay15Part2Matches(%d) unexpected error: %v", tc.pairs, err)
		}
		if matches != tc.want {
			t.Fatalf("countDay15Part2Matches(%d) = %d, want %d", tc.pairs, matches, tc.want)
		}
	}
}

func TestDay15Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "official_sample",
			input: "Generator A starts with 65\nGenerator B starts with 8921\n",
			want:  "309",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: "  Generator   A   starts with 65 \r\n\r\n\tGenerator B starts with 8921\r\n",
			want:  "309",
		},
		{
			name:  "reversed_generator_order",
			input: "Generator B starts with 8921\nGenerator A starts with 65\n",
			want:  "309",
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

func TestDay15Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_generator_b", input: "Generator A starts with 65\n"},
		{name: "missing_generator_a", input: "Generator B starts with 8921\n"},
		{name: "duplicate_generator_a", input: "Generator A starts with 65\nGenerator A starts with 65\nGenerator B starts with 8921\n"},
		{name: "unknown_generator", input: "Generator C starts with 65\nGenerator B starts with 8921\n"},
		{name: "malformed_line", input: "Generator A starts 65\nGenerator B starts with 8921\n"},
		{name: "negative_starting_value", input: "Generator A starts with -1\nGenerator B starts with 8921\n"},
		{name: "non_numeric_starting_value", input: "Generator A starts with abc\nGenerator B starts with 8921\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay15Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 15, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "Generator A starts with 65\nGenerator B starts with 8921\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

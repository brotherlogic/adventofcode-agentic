package y2020

import (
	"context"
	"errors"
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day13SpecSample = "939\n7,13,x,x,59,x,31,19\n"

func TestDay13Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 13, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day13SpecSample,
			want:  "295",
		},
		{
			name:  "exact_departure_zero_wait",
			input: "14\n7,13,x,59\n",
			want:  "0",
		},
		{
			name:  "earliest_zero",
			input: "0\nx,13,7\n",
			want:  "0",
		},
		{
			name:  "single_bus",
			input: "10\n7\n",
			want:  "28",
		},
		{
			name:  "single_bus_with_x",
			input: "100\nx,x,17,x\n",
			want:  "34",
		},
		{
			name:  "large_timestamp_and_ids",
			input: "1000000000000\n997,1009,x,1013\n",
			want:  "506518",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n  939  \r\n\r\n  7, 13, x, x, 59, x, 31, 19  \r\n")
				return b.String()
			}(),
			want: "295",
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_second_line", input: "939\n"},
		{name: "extra_non_empty_line", input: "939\n7,13\nextra\n"},
		{name: "non_integer_earliest", input: "abc\n7,13\n"},
		{name: "negative_earliest", input: "-1\n7,13\n"},
		{name: "all_out_of_service", input: "939\nx,x,x\n"},
		{name: "zero_bus_id", input: "939\n7,0,13\n"},
		{name: "negative_bus_id", input: "939\n7,-5,13\n"},
		{name: "non_numeric_bus_token", input: "939\n7,foo,13\n"},
		{name: "empty_bus_token", input: "939\n7,,13\n"},
		{name: "trailing_comma", input: "939\n7,13,\n"},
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
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay13Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 13, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay13Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day13SpecSample,
			want:  "1068781",
		},
		{
			name:  "example_17_13_19",
			input: "0\n17,x,13,19\n",
			want:  "3417",
		},
		{
			name:  "example_67_7_59_61",
			input: "0\n67,7,59,61\n",
			want:  "754018",
		},
		{
			name:  "example_67_x_7_59_61",
			input: "0\n67,x,7,59,61\n",
			want:  "779210",
		},
		{
			name:  "example_67_7_x_59_61",
			input: "0\n67,7,x,59,61\n",
			want:  "1261476",
		},
		{
			name:  "example_1789_37_47_1889",
			input: "0\n1789,37,47,1889\n",
			want:  "1202161486",
		},
		{
			name:  "schedule_only_single_line",
			input: "17,x,13,19\n",
			want:  "3417",
		},
		{
			name:  "single_bus_offset_zero",
			input: "939\n7\n",
			want:  "0",
		},
		{
			name:  "single_bus_nonzero_offset",
			input: "939\nx,x,13\n",
			want:  "11",
		},
		{
			name:  "compatible_non_coprime",
			input: "0\n4,x,6\n",
			want:  "4",
		},
		{
			name:  "large_over_10_to_14",
			input: "0\n999999937,999999929\n",
			want:  "124999983125000567",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n  939  \r\n\r\n  7, 13, x, x, 59, x, 31, 19  \r\n")
				return b.String()
			}(),
			want: "1068781",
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

func TestDay13Part2ExceedsInt64(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 2) to be registered")
	}

	gotStr, err := fn(context.Background(), "0\n999999937,999999929,999999893\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := new(big.Int).SetString(gotStr, 10)
	if !ok {
		t.Fatalf("expected base-10 integer output, got %q", gotStr)
	}

	if got.Cmp(big.NewInt(math.MaxInt64)) <= 0 {
		t.Fatalf("expected result %s to exceed math.MaxInt64", got.String())
	}

	buses := []struct {
		id     int64
		offset int64
	}{
		{999999937, 0},
		{999999929, 1},
		{999999893, 2},
	}

	lcm := big.NewInt(1)
	for _, b := range buses {
		id := big.NewInt(b.id)
		lcm.Mul(lcm, id)
		rem := new(big.Int).Add(got, big.NewInt(b.offset))
		rem.Mod(rem, id)
		if rem.Sign() != 0 {
			t.Fatalf("timestamp %s fails congruence for bus %d offset %d: rem=%s", got.String(), b.id, b.offset, rem.String())
		}
	}

	if got.Cmp(lcm) >= 0 {
		t.Fatalf("expected earliest timestamp %s < lcm %s", got.String(), lcm.String())
	}
}

func TestDay13Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "extra_non_empty_line", input: "939\n7,13\nextra\n"},
		{name: "all_out_of_service", input: "939\nx,x,x\n"},
		{name: "zero_bus_id", input: "939\n7,0,13\n"},
		{name: "negative_bus_id", input: "939\n7,-5,13\n"},
		{name: "non_numeric_bus_token", input: "939\n7,foo,13\n"},
		{name: "empty_bus_token", input: "939\n7,,13\n"},
		{name: "trailing_comma", input: "939\n7,13,\n"},
		{name: "incompatible_non_coprime", input: "0\n4,6\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay13Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 13, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day13SpecSample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

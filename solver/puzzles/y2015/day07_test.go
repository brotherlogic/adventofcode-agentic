package y2015

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay07Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 7, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part1SampleCircuit(t *testing.T) {
	input := strings.Join([]string{
		"123 -> x",
		"456 -> y",
		"x AND y -> d",
		"x OR y -> e",
		"x LSHIFT 2 -> f",
		"y RSHIFT 2 -> g",
		"NOT x -> h",
		"NOT y -> i",
	}, "\n")

	circuit, err := parseDay07Circuit(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	expected := map[string]uint16{
		"d": 72,
		"e": 507,
		"f": 492,
		"g": 114,
		"h": 65412,
		"i": 65079,
		"x": 123,
		"y": 456,
	}

	for wire, want := range expected {
		got, err := evalDay07Wire(context.Background(), circuit, wire)
		if err != nil {
			t.Fatalf("wire %q evaluation error: %v", wire, err)
		}
		if got != want {
			t.Fatalf("wire %q: got %d, want %d", wire, got, want)
		}
	}
}

func TestDay07Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 1) to be registered")
	}

	sampleBase := "123 -> x\n456 -> y\nx AND y -> d\nx OR y -> e\nx LSHIFT 2 -> f\ny RSHIFT 2 -> g\nNOT x -> h\nNOT y -> i\n"

	wireName := func(i int) string {
		return fmt.Sprintf("w%c%c", 'a'+i/26, 'a'+i%26)
	}
	var diamondLines []string
	diamondLines = append(diamondLines, "1 -> "+wireName(0))
	for i := 1; i <= 40; i++ {
		prev := wireName(i - 1)
		diamondLines = append(diamondLines, fmt.Sprintf("%s OR %s -> %s", prev, prev, wireName(i)))
	}
	diamondLines = append(diamondLines, wireName(40)+" -> a")
	deepDiamond := strings.Join(diamondLines, "\n")

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "direct_constant", input: "123 -> a", want: "123"},
		{name: "sample_h_to_a", input: sampleBase + "h -> a\n", want: "65412"},
		{name: "sample_d_to_a", input: sampleBase + "d -> a\n", want: "72"},
		{name: "out_of_order", input: "b -> a\nx AND y -> b\n123 -> x\n456 -> y\n", want: "72"},
		{name: "literal_and", input: "123 -> x\n1 AND x -> a\n", want: "1"},
		{name: "literal_not", input: "NOT 123 -> a\n", want: "65412"},
		{name: "lshift_16", input: "123 -> x\nx LSHIFT 16 -> a\n", want: "0"},
		{name: "rshift_16", input: "123 -> x\nx RSHIFT 16 -> a\n", want: "0"},
		{name: "lshift_wrap_16bit", input: "65535 -> x\nx LSHIFT 1 -> a\n", want: "65534"},
		{name: "crlf_and_blank_lines", input: "123 -> x\r\n\r\n456 -> y\r\nx OR y -> a\r\n", want: "507"},
		{name: "deep_diamond_dag", input: deepDiamond, want: "1"},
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

func TestDay07Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_wire_a", input: "123 -> x"},
		{name: "undefined_wire", input: "b -> a"},
		{name: "duplicate_destination", input: "1 -> a\n2 -> a"},
		{name: "two_node_cycle", input: "b -> a\na -> b"},
		{name: "self_cycle", input: "a -> a"},
		{name: "missing_arrow", input: "123 a"},
		{name: "unknown_operator", input: "123 XOR 456 -> a"},
		{name: "extra_tokens", input: "1 AND 2 3 -> a"},
		{name: "uppercase_wire_operand", input: "A -> a"},
		{name: "numeric_destination", input: "x -> 123"},
		{name: "out_of_range_uint16", input: "65536 -> a"},
		{name: "negative_uint16", input: "-1 -> a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay07Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "123 -> a")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay07Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 7, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay07Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple_shift",
			input: "1 -> b\nb LSHIFT 1 -> a\n",
			want:  "4",
		},
		{
			name:  "multi_wire_reset",
			input: "123 -> b\n456 -> y\nb AND y -> d\nb OR y -> e\nd LSHIFT 2 -> f\ne RSHIFT 1 -> g\nf OR g -> a\n",
			want:  "2046",
		},
		{
			name:  "override_computed_wire_b",
			input: "10 -> x\nx LSHIFT 1 -> b\nNOT b -> c\nc RSHIFT 1 -> a\n",
			want:  "16389",
		},
		{
			name:  "direct_b_to_a",
			input: "123 -> b\nb -> a\n",
			want:  "123",
		},
		{
			name:  "no_wire_b_dependency",
			input: "123 -> a\n",
			want:  "123",
		},
		{
			name:  "out_of_order_crlf",
			input: "c -> a\r\n\r\nb LSHIFT 1 -> c\r\n3 -> b\r\n",
			want:  "12",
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

func TestDay07Part2InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "missing_wire_a", input: "123 -> x"},
		{name: "undefined_wire", input: "b -> a"},
		{name: "duplicate_destination", input: "1 -> a\n2 -> a"},
		{name: "two_node_cycle", input: "b -> a\na -> b"},
		{name: "self_cycle", input: "a -> a"},
		{name: "missing_arrow", input: "123 a"},
		{name: "unknown_operator", input: "123 XOR 456 -> a"},
		{name: "extra_tokens", input: "1 AND 2 3 -> a"},
		{name: "uppercase_wire_operand", input: "A -> a"},
		{name: "numeric_destination", input: "x -> 123"},
		{name: "out_of_range_uint16", input: "65536 -> a"},
		{name: "negative_uint16", input: "-1 -> a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay07Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 7, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "1 -> b\nb LSHIFT 1 -> a\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

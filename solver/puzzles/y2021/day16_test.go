package y2021

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2021, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16ParsePacketDetails(t *testing.T) {
	t.Run("literal_2021", func(t *testing.T) {
		bits, err := parseDay16Bits(context.Background(), "D2FE28")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		pkt, err := parseDay16Packet(context.Background(), &day16BitReader{bits: bits})
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if pkt.version != 6 || pkt.typeID != 4 || pkt.literal != 2021 || len(pkt.subPackets) != 0 {
			t.Fatalf("unexpected packet: %+v", pkt)
		}
	})

	t.Run("operator_length_type_0", func(t *testing.T) {
		bits, err := parseDay16Bits(context.Background(), "38006F45291200")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		pkt, err := parseDay16Packet(context.Background(), &day16BitReader{bits: bits})
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if pkt.version != 1 || pkt.typeID != 6 {
			t.Fatalf("got version=%d typeID=%d, want 1 and 6", pkt.version, pkt.typeID)
		}
		if len(pkt.subPackets) != 2 {
			t.Fatalf("got %d sub-packets, want 2", len(pkt.subPackets))
		}
		if pkt.subPackets[0].version != 6 || pkt.subPackets[0].typeID != 4 || pkt.subPackets[0].literal != 10 {
			t.Fatalf("unexpected first sub-packet: %+v", pkt.subPackets[0])
		}
		if pkt.subPackets[1].version != 2 || pkt.subPackets[1].typeID != 4 || pkt.subPackets[1].literal != 20 {
			t.Fatalf("unexpected second sub-packet: %+v", pkt.subPackets[1])
		}
	})

	t.Run("operator_length_type_1", func(t *testing.T) {
		bits, err := parseDay16Bits(context.Background(), "EE00D40C823060")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		pkt, err := parseDay16Packet(context.Background(), &day16BitReader{bits: bits})
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if pkt.version != 7 || pkt.typeID != 3 {
			t.Fatalf("got version=%d typeID=%d, want 7 and 3", pkt.version, pkt.typeID)
		}
		if len(pkt.subPackets) != 3 {
			t.Fatalf("got %d sub-packets, want 3", len(pkt.subPackets))
		}
		want := []struct {
			version uint8
			literal uint64
		}{
			{version: 2, literal: 1},
			{version: 4, literal: 2},
			{version: 1, literal: 3},
		}
		for i, w := range want {
			sub := pkt.subPackets[i]
			if sub.version != w.version || sub.typeID != 4 || sub.literal != w.literal {
				t.Fatalf("sub-packet %d: got %+v, want version=%d typeID=4 literal=%d", i, sub, w.version, w.literal)
			}
		}
	})
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "literal_packet",
			input: "D2FE28",
			want:  "6",
		},
		{
			name:  "operator_bit_length",
			input: "38006F45291200",
			want:  "9",
		},
		{
			name:  "operator_subpacket_count",
			input: "EE00D40C823060",
			want:  "14",
		},
		{
			name:  "nested_example_1",
			input: "8A004A801A8002F478",
			want:  "16",
		},
		{
			name:  "nested_example_2",
			input: "620080001611562C8802118E34",
			want:  "12",
		},
		{
			name:  "nested_example_3",
			input: "C0015000016115A2E0802F182340",
			want:  "23",
		},
		{
			name:  "nested_example_4",
			input: "A0016C880162017C3686B18A3D4780",
			want:  "31",
		},
		{
			name:  "lowercase_and_crlf_whitespace",
			input: "\r\n  a0016c880162017c3686b18a3d4780  \r\n",
			want:  "31",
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

func TestDay16Part1InvalidInput(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty_input",
			input: "",
		},
		{
			name:  "whitespace_only",
			input: "  \n\t\r\n",
		},
		{
			name:  "non_hex_character",
			input: "D2FZ28",
		},
		{
			name:  "internal_spaces",
			input: "D2 FE 28",
		},
		{
			name:  "truncated_header",
			input: "D",
		},
		{
			name:  "truncated_literal_group",
			input: "D2",
		},
		{
			name:  "truncated_operator_length_type_0",
			input: "3800",
		},
		{
			name:  "truncated_operator_length_type_1",
			input: "EE00",
		},
		{
			name:  "length_type_0_exceeds_remaining_bits",
			input: "38006F45",
		},
		{
			name:  "length_type_0_subpacket_overruns_boundary",
			// V=001 T=110 I=0 L=000000000001000 (8 bits), followed by 11-bit literal packet -> overruns 8-bit boundary
			// Bits: 001 110 0 000000000001000 11010001010 0 -> 0011 1000 0000 0000 0100 0110 1000 1010 0000 -> 3800468A0
			input: "3800468A0",
		},
		{
			name:  "length_type_1_more_subpackets_than_available",
			input: "EE00D40C",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay16Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2021, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "A0016C880162017C3686B18A3D4780")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

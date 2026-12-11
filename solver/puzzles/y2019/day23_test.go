package y2019

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func formatDay23Program(prog []int64) string {
	parts := make([]string, len(prog))
	for i, v := range prog {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

func TestDay23Part1DirectSend(t *testing.T) {
	// Computer 0 reads its address, verifies it is 0, and sends (255, 10, 42).
	// Other computers read their addresses and halt.
	prog := []int64{
		3, 100, // 0..1: read addr
		1008, 100, 0, 101, // 2..5: mem[101] = (addr == 0)
		1006, 101, 15, // 6..8: if addr != 0 jump to 15 (halt)
		104, 255, // 9..10: dest = 255
		104, 10, // 11..12: X = 10
		104, 42, // 13..14: Y = 42
		99, // 15: halt
	}

	got, err := solveDay23Part1(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestDay23Part1MultiHopRelay(t *testing.T) {
	// Computer 0 sends (10, 20, 30).
	// Computer 10 polls empty queue (-1) until receiving (20, 30), then sends (49, 50, 60).
	// Computer 49 polls empty queue (-1) until receiving (50, 60), then sends (255, 50, 110).
	// All other computers halt immediately.
	prog := []int64{
		// 0..23: dispatch by boot address
		3, 100,
		1008, 100, 0, 101,
		1005, 101, 30,
		1008, 100, 10, 101,
		1005, 101, 40,
		1008, 100, 49, 101,
		1005, 101, 70,
		99,
		// 24..29: padding
		0, 0, 0, 0, 0, 0,
		// 30..36: computer 0 sends (10, 20, 30)
		104, 10, 104, 20, 104, 30, 99,
		// 37..39: padding
		0, 0, 0,
		// 40..65: computer 10 polls until X != -1, reads Y, sends (49, X+Y, Y*2)
		3, 102,
		1008, 102, -1, 101,
		1005, 101, 40,
		3, 103,
		1, 102, 103, 104,
		1002, 103, 2, 105,
		104, 49, 4, 104, 4, 105,
		99,
		// 66..69: padding
		0, 0, 0, 0,
		// 70..91: computer 49 polls until X != -1, reads Y, sends (255, X, X+Y)
		3, 102,
		1008, 102, -1, 101,
		1005, 101, 70,
		3, 103,
		1, 102, 103, 104,
		104, 255, 4, 102, 4, 104,
		99,
	}

	got, err := solveDay23Part1(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "110" {
		t.Fatalf("got %q, want %q", got, "110")
	}
}

func TestDay23Part1NonBlockingEmptyPollAndFIFO(t *testing.T) {
	// Computer 5 polls an empty queue first (must receive -1 without blocking),
	// counts how many -1 polls occur before computer 0's packets arrive,
	// and also verifies FIFO ordering of two packets sent back-to-back by computer 0
	// before computer 5 reads them.
	//
	// Computer 0: sends (5, 100, 7), then (5, 200, 11), then halts.
	// Computer 5:
	//   - Reads initial input into mem[220] (expects -1 because queue is empty).
	//   - If mem[220] != -1, halts without sending to 255 (causes test failure).
	//   - Loops reading X1 until X1 != -1, then reads Y1.
	//   - Loops reading X2 until X2 != -1, then reads Y2.
	//   - Computes Y_out = Y1*1000 + Y2 + (X2 - X1) = 7000 + 11 + 100 = 7111.
	//   - Sends (255, X1, Y_out).
	prog := []int64{
		// 0..16: dispatch
		3, 200,
		1008, 200, 0, 201,
		1005, 201, 20,
		1008, 200, 5, 201,
		1005, 201, 50,
		// 16: halt
		99,
		// 17..19: padding
		0, 0, 0,
		// 20..41: computer 0 verifies empty queue returns -1, then sends two packets to 5 non-blockingly
		3, 210, // 20..21
		1008, 210, -1, 201, // 22..25
		1006, 201, 107, // 26..28: patched below to final 99
		104, 5, 104, 100, 104, 7, // 29..34
		104, 5, 104, 200, 104, 11, // 35..40
		99, // 41
		// 42..49: padding
		0, 0, 0, 0, 0, 0, 0, 0,
		// 50..107: computer 5
		// Verify first poll after boot address returns -1
		3, 220, // 50..51
		1008, 220, -1, 201, // 52..55
		1006, 201, 107, // 56..58: if first poll wasn't -1, jump to final 99
		// Poll for X1
		3, 221, // 59..60
		1008, 221, -1, 201, // 61..64
		1005, 201, 59, // 65..67
		3, 222, // 68..69: Y1
		// Poll for X2
		3, 223, // 70..71
		1008, 223, -1, 201, // 72..75
		1005, 201, 70, // 76..78
		3, 224, // 79..80: Y2
		// mem[225] = Y1 * 1000
		1002, 222, 1000, 225, // 81..84
		// mem[225] = mem[225] + Y2
		1, 225, 224, 225, // 85..88
		// mem[226] = X1 * -1
		1002, 221, -1, 226, // 89..92
		// mem[227] = X2 + (-X1)
		1, 223, 226, 227, // 93..96
		// mem[225] = mem[225] + mem[227]
		1, 225, 227, 225, // 97..100
		// send (255, X1, mem[225])
		104, 255, 4, 221, 4, 225, // 101..106
		99, // 107
	}
	// Fix halt targets
	prog[28] = int64(len(prog) - 1)
	prog[58] = int64(len(prog) - 1)

	got, err := solveDay23Part1(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7111" {
		t.Fatalf("got %q, want %q", got, "7111")
	}
}

func TestDay23Part1FirstPacketTo255WinsAndRelativeBase(t *testing.T) {
	// Computer 0 uses opcode 9 (relative base) and mode 2 read/write
	// to send two packets to 255; only the first packet's Y value (-9876543210123)
	// must be returned.
	prog := []int64{
		3, 100, // 0..1
		1005, 100, 19, // 2..4: non-zero addr -> halt at 19
		109, 50, // 5..6: relBase = 50
		203, 0, // 7..8: read -1 into mem[50] (empty queue)
		104, 255, // 9..10: dest = 255
		204, 0, // 11..12: X = mem[50] (-1)
		204, 1, // 13..14: Y = mem[51] (-9876543210123)
		104, 255, 104, 1, 104, 999999, // 15..20 -> shift halt to end
		99, // 21
	}
	prog[4] = int64(len(prog) - 1)
	// Extend memory so index 51 holds the large negative 64-bit value.
	full := make([]int64, 52)
	copy(full, prog)
	full[51] = -9876543210123

	got, err := solveDay23Part1(context.Background(), formatDay23Program(full))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "-9876543210123" {
		t.Fatalf("got %q, want %q", got, "-9876543210123")
	}
}

func TestDay23Part1SelfAddressedPacket(t *testing.T) {
	// Computer 7 sends a packet to itself (7, 123, 456), then reads it back
	// and forwards (255, X, Y) to 255.
	prog := []int64{
		3, 100, // 0..1
		1008, 100, 7, 101, // 2..5
		1006, 101, 22, // 6..8 -> halt at 22
		104, 7, 104, 123, 104, 456, // 9..14: send to self
		3, 102, // 15..16: read X
		3, 103, // 17..18: read Y
		104, 255, 4, 102, 4, 103, // 19..24 -> wait, fix halt!
		99, // 25
	}
	prog[8] = int64(len(prog) - 1)

	got, err := solveDay23Part1(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "456" {
		t.Fatalf("got %q, want %q", got, "456")
	}
}

func TestDay23Part1Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n",
		},
		{
			name:  "invalid token",
			input: "104,abc,99",
		},
		{
			name:  "all computers halt without packet to 255",
			input: "3,10,99",
		},
		{
			name:  "invalid negative destination address",
			input: "3,10,104,-1,104,0,104,0,99",
		},
		{
			name:  "invalid out-of-range destination address",
			input: "3,10,104,50,104,0,104,0,99",
		},
		{
			name:  "unknown opcode",
			input: "3,10,77,99",
		},
		{
			name:  "negative instruction",
			input: "-5,99",
		},
		{
			name:  "negative jump target",
			input: "1105,1,-3,99",
		},
		{
			name:  "unexpected mode digits",
			input: "10099",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("pre-cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay23Part1(ctx, "3,10,104,255,104,1,104,2,99"); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})

	t.Run("cancelled context on infinite polling loop", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		// Infinite loop polling input; triggers ctx cancellation in the round loop.
		prog := "3,10,1105,1,0"
		go func() {
			cancel()
		}()
		if _, err := solveDay23Part1(ctx, prog); err == nil {
			t.Fatal("expected error when context is cancelled during polling loop")
		}
	})
}

func TestDay23Part2NATOverwriteAndRepeat(t *testing.T) {
	// Computer 0 sends two packets to 255; NAT must overwrite (10, 111) with (20, 222).
	// Computer 0 then continuously polls input (ignoring delivered packets), while all
	// other computers halt. NAT delivers (20, 222) twice in a row on consecutive idles.
	prog := []int64{
		3, 100, // 0..1: read addr
		1005, 100, 22, // 2..4: non-zero addr -> halt at 22
		104, 255, 104, 10, 104, 111, // 5..10: send (255, 10, 111)
		104, 255, 104, 20, 104, 222, // 11..16: send (255, 20, 222)
		3, 101, // 17..18: poll input
		1105, 1, 17, // 19..21: loop polling
		99, // 22: halt
	}

	got, err := solveDay23Part2(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "222" {
		t.Fatalf("got %q, want %q", got, "222")
	}
}

func TestDay23Part2MultiComputerCascadeAndNonConsecutiveY(t *testing.T) {
	// All 50 computers remain running; computers 2..49 continuously poll -1.
	// Computer 0 sends (255, 1, 999) then (255, 1, 100), then loops forwarding any
	// received (X, Y) packet to computer 1.
	// Computer 1 responds to X=1 -> (255, 2, 200), X=2 -> (255, 3, 100) [non-consecutive],
	// X=3 -> (255, 4, 300), X=4 -> (255, 5, 300) [consecutive Y=300 repeat].
	prog := []int64{
		// 0..24: dispatch by boot address
		3, 200, // 0..1
		1008, 200, 0, 201, // 2..5
		1005, 201, 25, // 6..8: computer 0
		1008, 200, 1, 201, // 9..12
		1005, 201, 60, // 13..15: computer 1
		3, 202, // 16..17: computers 2..49 poll -1
		1105, 1, 16, // 18..20
		0, 0, 0, 0, // 21..24: padding

		// 25..59: computer 0
		104, 255, 104, 1, 104, 999, // 25..30
		104, 255, 104, 1, 104, 100, // 31..36
		3, 210, // 37..38: poll X
		1008, 210, -1, 201, // 39..42
		1005, 201, 37, // 43..45
		3, 211, // 46..47: read Y
		104, 1, 4, 210, 4, 211, // 48..53: forward (1, X, Y)
		1105, 1, 37, // 54..56: loop
		0, 0, 0, // 57..59: padding

		// 60..138: computer 1
		3, 210, // 60..61: poll X
		1008, 210, -1, 201, // 62..65
		1005, 201, 60, // 66..68
		3, 211, // 69..70: read Y
		1008, 210, 1, 201, // 71..74
		1005, 201, 100, // 75..77
		1008, 210, 2, 201, // 78..81
		1005, 201, 110, // 82..84
		1008, 210, 3, 201, // 85..88
		1005, 201, 120, // 89..91
		1008, 210, 4, 201, // 92..95
		1005, 201, 130, // 96..98
		99,                                              // 99: unexpected X
		104, 255, 104, 2, 104, 200, 1105, 1, 60, 0,      // 100..109
		104, 255, 104, 3, 104, 100, 1105, 1, 60, 0,      // 110..119
		104, 255, 104, 4, 104, 300, 1105, 1, 60, 0,      // 120..129
		104, 255, 104, 5, 104, 300, 1105, 1, 60,         // 130..138
	}

	got, err := solveDay23Part2(context.Background(), formatDay23Program(prog))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "300" {
		t.Fatalf("got %q, want %q", got, "300")
	}
}

func TestDay23Part2ZeroAndNegativeY(t *testing.T) {
	cases := []struct {
		name  string
		wantY int64
		want  string
	}{
		{name: "zero Y", wantY: 0, want: "0"},
		{name: "large negative Y", wantY: -9876543210123, want: "-9876543210123"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog := []int64{
				3, 100,
				1005, 100, 16,
				104, 255, 104, 7, 104, tc.wantY,
				3, 101,
				1105, 1, 11,
				99,
			}

			got, err := solveDay23Part2(context.Background(), formatDay23Program(prog))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay23Part2Errors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty input",
			input: "   \n",
		},
		{
			name:  "invalid token",
			input: "104,abc,99",
		},
		{
			name:  "all computers halt",
			input: "3,10,99",
		},
		{
			name:  "network idles before NAT receives any packet",
			input: "3,10,1105,1,0",
		},
		{
			name:  "computer 0 halts before NAT delivery while others idle",
			input: "3,100,1005,100,12,104,255,104,1,104,2,99,3,101,1105,1,12",
		},
		{
			name:  "invalid negative destination address",
			input: "3,10,104,-1,104,0,104,0,99",
		},
		{
			name:  "invalid out-of-range destination address",
			input: "3,10,104,50,104,0,104,0,99",
		},
		{
			name:  "unknown opcode",
			input: "3,10,77,99",
		},
		{
			name:  "negative instruction",
			input: "-5,99",
		},
		{
			name:  "negative jump target",
			input: "1105,1,-3,99",
		},
		{
			name:  "unexpected mode digits",
			input: "10099",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("pre-cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay23Part2(ctx, "3,10,104,255,104,1,104,2,3,11,1105,1,8"); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})

	t.Run("cancelled context on non-idle infinite computation loop", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			cancel()
		}()
		if _, err := solveDay23Part2(ctx, "1105,1,0"); err == nil {
			t.Fatal("expected error when context is cancelled during infinite loop")
		}
	})
}

func TestDay23RegisteredInDefaultRegistry(t *testing.T) {
	fn1, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 23, Part: 1})
	if !ok || fn1 == nil {
		t.Fatalf("expected (2019, 23, 1) to be registered")
	}
	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 23, Part: 2})
	if !ok || fn2 == nil {
		t.Fatalf("expected (2019, 23, 2) to be registered")
	}
}

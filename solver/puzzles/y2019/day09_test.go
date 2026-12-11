package y2019

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay09Examples(t *testing.T) {
	t.Run("quine", func(t *testing.T) {
		program := []int64{109, 1, 204, -1, 1001, 100, 1, 100, 1008, 100, 16, 101, 1006, 101, 0, 99}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(outputs, program) {
			t.Fatalf("got %v, want %v", outputs, program)
		}
	})

	t.Run("16-digit multiplication", func(t *testing.T) {
		program := []int64{1102, 34915192, 34915192, 7, 4, 7, 99, 0}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{1219070632396864}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
		if len(strconv.FormatInt(outputs[0], 10)) != 16 {
			t.Fatalf("expected 16-digit number, got %d", outputs[0])
		}
	})

	t.Run("large immediate number", func(t *testing.T) {
		program := []int64{104, 1125899906842624, 99}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{1125899906842624}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})
}

func TestDay09RelativeModeAndExtendedMemory(t *testing.T) {
	t.Run("relative base offset adjustment and read", func(t *testing.T) {
		// Initialize relBase=2000, adjust by +19 -> 2019, output mem[2019-34=1985] (uninitialized -> 0),
		// then write 777 at mem[1985] via relative mode and output mem[1985].
		program := []int64{
			109, 2000,
			109, 19,
			204, -34,
			21101, 700, 77, -34,
			204, -34,
			99,
		}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{0, 777}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})

	t.Run("opcode 3 position and relative mode writes", func(t *testing.T) {
		// Read input[0] into addr 100 (mode 0), set relBase=20, read input[1] into addr 20+5=25 (mode 2),
		// multiply addr 100 and addr 25 storing into addr 20-3=17 (mode 2), output addr 17.
		program := []int64{
			3, 100,
			109, 20,
			203, 5,
			22002, 100, 5, -3,
			4, 17,
			99,
		}
		outputs, err := runIntcodeDay09(context.Background(), program, []int64{6, 7})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{42}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})

	t.Run("opcodes 7 and 8 write in relative mode and opcode 9 uses mode 0 and mode 2", func(t *testing.T) {
		// mem[100]=5, mem[101]=5, mem[102]=9
		// Adjust relBase by mem[100] (mode 0 -> 5), then by mem[5+96=101] (mode 2 -> +5 -> relBase=10).
		// Test 1007, 1008 writing to relBase+90 (addr 100) and relBase+91 (addr 101), then output.
		program := []int64{
			1101, 5, 0, 100,
			1101, 5, 0, 101,
			1101, 9, 0, 102,
			9, 100,
			209, 96,
			22108, 5, 90, 90, // mem[100] == 5 -> write 1 to mem[100]
			22107, 1, 92, 91, // 1 < mem[102](9) -> write 1 to mem[101]
			204, 90,
			204, 91,
			99,
		}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{1, 1}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})

	t.Run("negative relative base resolving to non-negative address", func(t *testing.T) {
		// relBase becomes -10; relative param +21 resolves to address 11.
		program := []int64{
			109, -10,
			204, 21,
			21101, 12, 30, 21,
			4, 11,
			99, 123,
		}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{123, 42}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})

	t.Run("sparse large address and jump in relative mode", func(t *testing.T) {
		// Store 999 at address 1000000, jump over 104,0 via relative mode offset holding target 16,
		// then output address 1000000.
		program := []int64{
			109, 1000000,
			21101, 999, 0, 0,
			109, -999990, // relBase = 10
			2105, 1, 5, // target = mem[10+5] = mem[15] = 16 -> jumps to 16
			104, 0, 99,
			0, 16, // data at index 15
			4, 1000000,
			99,
		}
		outputs, err := runIntcodeDay09(context.Background(), program, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []int64{999}
		if !reflect.DeepEqual(outputs, want) {
			t.Fatalf("got %v, want %v", outputs, want)
		}
	})

	t.Run("jump into zero-initialized memory beyond program", func(t *testing.T) {
		// mem[0..2]=1105,1,5 -> jumps to 5; mem[5] is 0 (invalid opcode 0) after reading extended memory.
		program := []int64{1105, 1, 5}
		_, err := runIntcodeDay09(context.Background(), program, nil)
		if err == nil || !strings.Contains(err.Error(), "unknown opcode 0") {
			t.Fatalf("expected unknown opcode 0 error after jumping beyond program, got %v", err)
		}
	})
}

func TestDay09Errors(t *testing.T) {
	tests := []struct {
		name    string
		program []int64
		inputs  []int64
		wantErr string
	}{
		{
			name:    "empty program",
			program: nil,
			wantErr: "empty program",
		},
		{
			name:    "negative read address mode 0",
			program: []int64{4, -1, 99},
			wantErr: "negative memory address",
		},
		{
			name:    "negative read address mode 2",
			program: []int64{109, -5, 204, 4, 99},
			wantErr: "negative memory address",
		},
		{
			name:    "negative write address mode 0",
			program: []int64{1101, 1, 2, -1, 99},
			wantErr: "negative memory address",
		},
		{
			name:    "negative write address mode 2",
			program: []int64{109, -10, 203, 9, 99},
			inputs:  []int64{1},
			wantErr: "negative memory address",
		},
		{
			name:    "immediate mode write on opcode 3",
			program: []int64{103, 0, 99},
			inputs:  []int64{1},
			wantErr: "invalid write parameter mode 1",
		},
		{
			name:    "immediate mode write on opcode 1",
			program: []int64{10001, 1, 2, 3, 99},
			wantErr: "invalid write parameter mode 1",
		},
		{
			name:    "invalid read mode 3",
			program: []int64{304, 0, 99},
			wantErr: "invalid read parameter mode 3",
		},
		{
			name:    "unexpected high mode digits",
			program: []int64{100001, 0, 0, 0, 99},
			wantErr: "unexpected mode digits",
		},
		{
			name:    "negative instruction",
			program: []int64{-1},
			wantErr: "negative instruction",
		},
		{
			name:    "unknown opcode",
			program: []int64{12, 99},
			wantErr: "unknown opcode 12",
		},
		{
			name:    "invalid halt mode",
			program: []int64{199},
			wantErr: "invalid halt instruction",
		},
		{
			name:    "exhausted input",
			program: []int64{3, 5, 99},
			inputs:  nil,
			wantErr: "input exhausted",
		},
		{
			name:    "negative jump target",
			program: []int64{1105, 1, -3, 99},
			wantErr: "negative jump target",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := runIntcodeDay09(context.Background(), tc.program, tc.inputs)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestSolveDay09Part1(t *testing.T) {
	t.Run("synthetic BOOST test program with input 1", func(t *testing.T) {
		// Reads input into mem[1000] via relative mode (relBase=1000, offset 0).
		// Checks mem[1000] == 1; if not, outputs diagnostic 999 and halts.
		// Otherwise computes 1125899906842624 + 1000000 = 1125899907842624 and outputs it.
		input := "109,1000,203,0,2108,1,0,1001,1005,1001,14,104,999,99,1101,1125899906842624,1000000,1002,4,1002,99"
		got, err := solveDay09Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1125899907842624" {
			t.Fatalf("got %q, want %q", got, "1125899907842624")
		}
	})

	t.Run("rejects zero outputs", func(t *testing.T) {
		_, err := solveDay09Part1(context.Background(), "99")
		if err == nil || !strings.Contains(err.Error(), "no outputs") {
			t.Fatalf("expected no outputs error, got %v", err)
		}
	})

	t.Run("rejects multiple outputs", func(t *testing.T) {
		_, err := solveDay09Part1(context.Background(), "104,1,104,2,99")
		if err == nil || !strings.Contains(err.Error(), "expected single output") {
			t.Fatalf("expected multiple outputs error, got %v", err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay09Part1(ctx, "104,1,99")
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 9, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 9, 1) to be registered")
		}
	})
}

func TestSolveDay09Part2(t *testing.T) {
	t.Run("synthetic BOOST sensor boost program with input 2", func(t *testing.T) {
		input := "109,1000,203,0,2108,2,0,1001,1005,1001,14,104,999,99,1101,1125899906842624,2000000,1002,4,1002,99"
		gotPart2, err := solveDay09Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error for part 2: %v", err)
		}
		if gotPart2 != "1125899908842624" {
			t.Fatalf("part 2 got %q, want %q", gotPart2, "1125899908842624")
		}

		gotPart1, err := solveDay09Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error for part 1: %v", err)
		}
		if gotPart1 != "999" {
			t.Fatalf("part 1 got %q, want %q", gotPart1, "999")
		}
	})

	t.Run("rejects zero outputs", func(t *testing.T) {
		_, err := solveDay09Part2(context.Background(), "99")
		if err == nil || !strings.Contains(err.Error(), "no outputs") {
			t.Fatalf("expected no outputs error, got %v", err)
		}
	})

	t.Run("rejects multiple outputs", func(t *testing.T) {
		_, err := solveDay09Part2(context.Background(), "104,1,104,2,99")
		if err == nil || !strings.Contains(err.Error(), "expected single output") {
			t.Fatalf("expected multiple outputs error, got %v", err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay09Part2(ctx, "104,1,99")
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 9, Part: 2})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 9, 2) to be registered")
		}
	})
}

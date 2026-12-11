package y2019

import (
	"context"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11ExampleProgram = "3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,0,104,0,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,3,100,1006,100,63,104,0,104,1,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,99"

func TestDay11Example(t *testing.T) {
	t.Run("solveDay11Part1 returns 6 for spec example", func(t *testing.T) {
		got, err := solveDay11Part1(context.Background(), day11ExampleProgram+"\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "6" {
			t.Fatalf("got %q, want %q", got, "6")
		}
	})

	t.Run("runDay11Robot tracks final panel colors and count", func(t *testing.T) {
		program, err := parseDay05Program(context.Background(), day11ExampleProgram)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		panels, paintedCount, err := runDay11Robot(context.Background(), program, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if paintedCount != 6 {
			t.Fatalf("got paintedCount=%d, want 6", paintedCount)
		}

		wantPanels := map[day11Point]int64{
			{x: 0, y: 0}:  0,
			{x: -1, y: 0}: 0,
			{x: -1, y: 1}: 1,
			{x: 0, y: 1}:  1,
			{x: 1, y: 0}:  1,
			{x: 1, y: -1}: 1,
		}
		if len(panels) != len(wantPanels) {
			t.Fatalf("got %d panels (%v), want %d (%v)", len(panels), panels, len(wantPanels), wantPanels)
		}
		for pt, wantColor := range wantPanels {
			gotColor, ok := panels[pt]
			if !ok {
				t.Fatalf("missing panel %+v", pt)
			}
			if gotColor != wantColor {
				t.Fatalf("panel %+v color = %d, want %d", pt, gotColor, wantColor)
			}
		}
	})
}

func TestDay11RelativeBaseAnd64Bit(t *testing.T) {
	// Uses relative base (opcode 9), relative input (203), relative output (204),
	// and 64-bit multiplication to derive color 1 and turn 0/1 across two panels.
	// 1102, 1000000000, 1000000000, 100 -> mem[100] = 1000000000000000000
	// 109, 100 -> relBase = 100
	// 203, 1 -> mem[101] = camera(0)
	// 22108, 0, 1, 2 -> mem[102] = (mem[100] == mem[101]) ? 1 : 0 (0)
	// 22107, 1, 0, 3 -> mem[103] = (mem[101] < mem[100]) ? 1 : 0 (1)
	// 204, 3 -> paint 1
	// 204, 2 -> turn 0 (left) -> moves to (-1,0)
	// 203, 1 -> mem[101] = camera(0)
	// 204, 2 -> paint 0
	// 204, 3 -> turn 1 (right) -> moves to (-1,-1)
	// 99
	program := "1102,1000000000,1000000000,100,109,100,203,1,22108,0,1,2,22107,1,0,3,204,3,204,2,203,1,204,2,204,3,99"
	got, err := solveDay11Part1(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay11EdgeCases(t *testing.T) {
	t.Run("immediate halt paints zero panels", func(t *testing.T) {
		got, err := solveDay11Part1(context.Background(), "99")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("repainting same panel counts unique panels", func(t *testing.T) {
		// Step 1: (0,0) paint 1, turn right -> (1,0) facing Right
		// Step 2: (1,0) paint 1, turn right -> (1,1) facing Down
		// Step 3: (1,1) paint 0, turn right -> (0,1) facing Left
		// Step 4: (0,1) paint 1, turn right -> (0,0) facing Up
		// Step 5: (0,0) paint 0 (repaint!), turn left -> (-1,0) facing Left
		program := "104,1,104,1,104,1,104,1,104,0,104,1,104,1,104,1,3,50,104,0,104,0,99"
		got, err := solveDay11Part1(context.Background(), program)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "4" {
			t.Fatalf("got %q, want %q", got, "4")
		}
	})
}

func TestDay11ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "invalid paint color 2",
			input:   "104,2,104,0,99",
			wantErr: "invalid paint color",
		},
		{
			name:    "invalid paint color -1",
			input:   "104,-1,104,0,99",
			wantErr: "invalid paint color",
		},
		{
			name:    "invalid turn direction 2",
			input:   "104,1,104,2,99",
			wantErr: "invalid turn direction",
		},
		{
			name:    "invalid turn direction -1",
			input:   "104,1,104,-1,99",
			wantErr: "invalid turn direction",
		},
		{
			name:    "incomplete output pair",
			input:   "104,1,99",
			wantErr: "incomplete output pair",
		},
		{
			name:    "empty input",
			input:   "   \n",
			wantErr: "empty input",
		},
		{
			name:    "malformed integer",
			input:   "1,abc,99",
			wantErr: "invalid integer",
		},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay11Part1(context.Background(), tc.input)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay11Part1(ctx, day11ExampleProgram)
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 11, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 11, 1) to be registered")
		}
	})
}

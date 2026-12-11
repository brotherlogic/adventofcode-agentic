package y2019

import (
	"context"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay13ExampleAndMixedTiles(t *testing.T) {
	t.Run("spec example sequence draws paddle and ball with zero blocks", func(t *testing.T) {
		programSrc := "104,1,104,2,104,3,104,6,104,5,104,4,99\n"
		program, err := parseDay05Program(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}

		screen, err := runDay13Screen(context.Background(), program)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		wantScreen := map[day13Point]int64{
			{x: 1, y: 2}: day13TilePaddle,
			{x: 6, y: 5}: day13TileBall,
		}
		if len(screen) != len(wantScreen) {
			t.Fatalf("got %d screen entries (%v), want %d (%v)", len(screen), screen, len(wantScreen), wantScreen)
		}
		for pt, wantTile := range wantScreen {
			if gotTile, ok := screen[pt]; !ok || gotTile != wantTile {
				t.Fatalf("screen[%+v] = (%d, %v), want (%d, true)", pt, gotTile, ok, wantTile)
			}
		}

		got, err := solveDay13Part1(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("mixed tiles count only block tiles", func(t *testing.T) {
		// Outputs:
		// (0,0)->0 (empty), (1,0)->1 (wall), (2,0)->2 (block),
		// (3,0)->3 (paddle), (4,0)->4 (ball), (5,0)->2 (block), (6,0)->2 (block)
		programSrc := strings.Join([]string{
			"104,0,104,0,104,0",
			"104,1,104,0,104,1",
			"104,2,104,0,104,2",
			"104,3,104,0,104,3",
			"104,4,104,0,104,4",
			"104,5,104,0,104,2",
			"104,6,104,0,104,2",
			"99",
		}, ",")

		got, err := solveDay13Part1(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})
}

func TestDay13OverwritesAndSegmentDisplay(t *testing.T) {
	t.Run("tile overwrites update block count accurately", func(t *testing.T) {
		// (0,0): block(2) -> empty(0)  => not counted
		// (1,0): block(2) -> ball(4)   => not counted
		// (2,0): wall(1)  -> block(2)  => counted
		// (3,0): empty(0) -> block(2)  => counted
		// (4,0): block(2) -> block(2)  => counted once
		programSrc := strings.Join([]string{
			"104,0,104,0,104,2",
			"104,0,104,0,104,0",
			"104,1,104,0,104,2",
			"104,1,104,0,104,4",
			"104,2,104,0,104,1",
			"104,2,104,0,104,2",
			"104,3,104,0,104,0",
			"104,3,104,0,104,2",
			"104,4,104,0,104,2",
			"104,4,104,0,104,2",
			"99",
		}, ",")

		got, err := solveDay13Part1(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "3" {
			t.Fatalf("got %q, want %q", got, "3")
		}
	})

	t.Run("segment display output (-1, 0, val) is ignored", func(t *testing.T) {
		// (-1,0,2) must not be counted as a block; (-1,0,12345) must not fail tile validation.
		programSrc := strings.Join([]string{
			"104,-1,104,0,104,2",
			"104,-1,104,0,104,12345",
			"104,10,104,20,104,2",
			"99",
		}, ",")

		got, err := solveDay13Part1(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "1" {
			t.Fatalf("got %q, want %q", got, "1")
		}
	})

	t.Run("immediate halt produces zero blocks", func(t *testing.T) {
		got, err := solveDay13Part1(context.Background(), "99")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})
}

func TestDay13RelativeBaseSparseAnd64Bit(t *testing.T) {
	// Uses relative base (109), sparse high memory (addr 50000), 64-bit math,
	// and relative outputs (204) to draw two block tiles and one ball tile:
	// 0: 1102, 1000000000, 1000000000, 50000  -> mem[50000] = 10^18
	// 4: 109, 50000                            -> relBase = 50000
	// 6: 21101, 0, 1, 1                        -> mem[50001] = 1
	// 10: 22107, 1, 0, 2                       -> mem[50002] = (mem[50001] < mem[50000]) ? 1 : 0 = 1
	// 14: 22201, 2, 1, 3                       -> mem[50003] = mem[50002] + mem[50001] = 2 (block)
	// 18: 21101, 0, 4, 4                       -> mem[50004] = 4 (ball)
	// 22: 204, 0, 204, 1, 204, 3               -> tile (10^18, 1, 2)
	// 28: 204, 3, 204, 1, 204, 3               -> tile (2, 1, 2)
	// 34: 204, 4, 204, 1, 204, 4               -> tile (4, 1, 4)
	// 40: 99
	prog := strings.Join([]string{
		"1102,1000000000,1000000000,50000",
		"109,50000",
		"21101,0,1,1",
		"22107,1,0,2",
		"22201,2,1,3",
		"21101,0,4,4",
		"204,0,204,1,204,3",
		"204,3,204,1,204,3",
		"204,4,204,1,204,4",
		"99",
	}, ",")

	got, err := solveDay13Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestDay13ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "incomplete output triple 1 trailing",
			input:   "104,1,99",
			wantErr: "incomplete output triple",
		},
		{
			name:    "incomplete output triple 2 trailing",
			input:   "104,1,104,2,99",
			wantErr: "incomplete output triple",
		},
		{
			name:    "invalid tile id 5",
			input:   "104,1,104,2,104,5,99",
			wantErr: "invalid tile id",
		},
		{
			name:    "invalid tile id -1",
			input:   "104,1,104,2,104,-1,99",
			wantErr: "invalid tile id",
		},
		{
			name:    "unexpected input request",
			input:   "3,50,99",
			wantErr: "unexpected input request",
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
			_, err := solveDay13Part1(context.Background(), tc.input)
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
		_, err := solveDay13Part1(ctx, "104,1,104,2,104,2,99")
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 13, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 13, 1) to be registered")
		}
	})
}

func TestDay13Part2GameAndJoystick(t *testing.T) {
	t.Run("free play sets mem[0]=2 without mutating caller slice", func(t *testing.T) {
		program := []int64{1, 0, 0, 200, 104, -1, 104, 0, 104, 42, 99}
		score, err := runDay13Game(context.Background(), program)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if score != 42 {
			t.Fatalf("got score %d, want 42", score)
		}
		if program[0] != 1 {
			t.Fatalf("caller program[0] mutated to %d, want 1", program[0])
		}
	})

	t.Run("interactive mini-breakout tracks ball and paddle and returns final score", func(t *testing.T) {
		programSrc := strings.Join([]string{
			// Verify mem[0] was overwritten to 2: mem[200] = mem[0] * mem[0] == 4
			"1,0,0,200",
			"1008,200,4,201",
			"1005,201,12",
			"99",
			// Draw block (5,1), paddle (4,5), ball (2,3), initial score 0
			"104,5,104,1,104,2",
			"104,4,104,5,104,3",
			"104,2,104,3,104,4",
			"104,-1,104,0,104,0",
			// Ball 2 < Paddle 4 => expect joystick -1
			"3,202",
			"1008,202,-1,201",
			"1005,201,46",
			"99",
			// Move paddle to 3, ball to 6
			"104,3,104,5,104,3",
			"104,6,104,3,104,4",
			// Ball 6 > Paddle 3 => expect joystick 1
			"3,202",
			"1008,202,1,201",
			"1005,201,68",
			"99",
			// Move paddle to 6, ball to 6
			"104,6,104,5,104,3",
			"104,6,104,4,104,4",
			// Ball 6 == Paddle 6 => expect joystick 0
			"3,202",
			"1008,202,0,201",
			"1005,201,90",
			"99",
			// Clear block and report score 12345
			"104,5,104,1,104,0",
			"104,-1,104,0,104,12345",
			"99",
		}, ",")

		got, err := solveDay13Part2(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "12345" {
			t.Fatalf("got %q, want %q", got, "12345")
		}
	})

	t.Run("multiple score updates and 64-bit final score", func(t *testing.T) {
		programSrc := strings.Join([]string{
			"1,0,0,200",
			"1008,200,4,201",
			"1005,201,12",
			"99",
			"104,1,104,1,104,2",
			"104,2,104,1,104,2",
			"104,-1,104,0,104,0",
			"104,1,104,1,104,0",
			"104,-1,104,0,104,500",
			"104,2,104,1,104,0",
			"104,-1,104,0,104,9000000000",
			"99",
		}, ",")

		got, err := solveDay13Part2(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "9000000000" {
			t.Fatalf("got %q, want %q", got, "9000000000")
		}
	})

	t.Run("neutral input before ball and paddle are both drawn", func(t *testing.T) {
		programSrc := strings.Join([]string{
			"1,0,0,200",
			"3,202",
			"1008,202,0,201",
			"1005,201,14",
			"99",
			"104,3,104,4,104,4",
			"3,202",
			"1008,202,0,201",
			"1005,201,30",
			"99",
			"104,-1,104,0,104,77",
			"99",
		}, ",")

		got, err := solveDay13Part2(context.Background(), programSrc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "77" {
			t.Fatalf("got %q, want %q", got, "77")
		}
	})
}

func TestDay13Part2ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "game halts with blocks remaining",
			input:   "1,0,0,200,104,1,104,1,104,2,104,-1,104,0,104,10,99",
			wantErr: "blocks remaining",
		},
		{
			name:    "program halts without reporting a score",
			input:   "1,0,0,200,104,1,104,1,104,1,99",
			wantErr: "without reporting a score",
		},
		{
			name:    "incomplete output triple 1 trailing",
			input:   "1,0,0,200,104,1,99",
			wantErr: "incomplete output triple",
		},
		{
			name:    "incomplete output triple 2 trailing",
			input:   "1,0,0,200,104,1,104,2,99",
			wantErr: "incomplete output triple",
		},
		{
			name:    "invalid tile id 5",
			input:   "1,0,0,200,104,1,104,2,104,5,99",
			wantErr: "invalid tile id",
		},
		{
			name:    "invalid tile id -1",
			input:   "1,0,0,200,104,1,104,2,104,-1,99",
			wantErr: "invalid tile id",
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
			_, err := solveDay13Part2(context.Background(), tc.input)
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
		_, err := solveDay13Part2(ctx, "1,0,0,200,104,-1,104,0,104,1,99")
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 13, Part: 2})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 13, 2) to be registered")
		}
	})
}

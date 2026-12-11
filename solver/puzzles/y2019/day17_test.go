package y2019

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func buildDay17ASCIIProgram(view string) string {
	var parts []string
	for i := 0; i < len(view); i++ {
		parts = append(parts, fmt.Sprintf("104,%d", view[i]))
	}
	parts = append(parts, "99")
	return strings.Join(parts, ",")
}

func TestDay17SpecExample(t *testing.T) {
	baseView := strings.Join([]string{
		"..#..........",
		"..#..........",
		"#######...###",
		"#.#...#...#.#",
		"#############",
		"..#...#...#..",
		"..#####...^..",
	}, "\n")

	cases := []struct {
		name string
		view string
	}{
		{name: "single trailing newline", view: baseView + "\n"},
		{name: "double trailing newline", view: baseView + "\n\n"},
		{name: "no trailing newline", view: baseView},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(tc.view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "76" {
				t.Fatalf("got %q, want %q", got, "76")
			}
		})
	}
}

func TestDay17RobotCharactersAndTumbling(t *testing.T) {
	robotChars := []byte{'^', 'v', '<', '>'}

	for _, ch := range robotChars {
		t.Run(fmt.Sprintf("robot %c at intersection center", ch), func(t *testing.T) {
			view := strings.Join([]string{
				".#.",
				fmt.Sprintf("#%c#", ch),
				".#.",
			}, "\n") + "\n\n"
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("got %q, want %q", got, "1")
			}
		})

		t.Run(fmt.Sprintf("robot %c as intersection neighbor", ch), func(t *testing.T) {
			view := strings.Join([]string{
				".#.",
				fmt.Sprintf("%c##", ch),
				".#.",
			}, "\n") + "\n\n"
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "1" {
				t.Fatalf("got %q, want %q", got, "1")
			}
		})
	}

	t.Run("tumbling robot X breaks intersection", func(t *testing.T) {
		view := strings.Join([]string{
			".#.",
			"#X#",
			".#.",
		}, "\n") + "\n\n"
		got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("tumbling robot X neighbor breaks intersection", func(t *testing.T) {
		view := strings.Join([]string{
			".#.",
			"X##",
			".#.",
		}, "\n") + "\n\n"
		got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(view))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})
}

func TestDay17EdgeCasesAndRaggedRows(t *testing.T) {
	cases := []struct {
		name string
		view string
		want string
	}{
		{
			name: "corners and border scaffolds only",
			view: strings.Join([]string{
				"###",
				"#.#",
				"###",
			}, "\n") + "\n",
			want: "0",
		},
		{
			name: "T-junctions have only three neighbors",
			view: strings.Join([]string{
				".....",
				"..#..",
				".###.",
				".....",
			}, "\n") + "\n",
			want: "0",
		},
		{
			name: "ragged rows handled safely without panic",
			view: strings.Join([]string{
				".#",
				"###",
				".#...",
				".###.",
				"...#",
			}, "\n") + "\n",
			// Only (1,1) has four orthogonal scaffold neighbors; (3,3) has '.' above at (3,2).
			want: "1",
		},
		{
			name: "ragged shorter neighbor row does not panic",
			view: strings.Join([]string{
				"...",
				"#####",
				".#",
			}, "\n") + "\n",
			want: "0",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay17Part1(context.Background(), buildDay17ASCIIProgram(tc.view))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay17RelativeBaseAndSparseMemory(t *testing.T) {
	// Uses relative base (109), sparse memory at address 50000+, and relative outputs (204)
	// to emit ".#.\n###\n.#.\n\n".
	prog := strings.Join([]string{
		"109,50000",
		"21101,0,46,0",
		"21101,0,35,1",
		"21101,0,10,2",
		"204,0,204,1,204,0,204,2",
		"204,1,204,1,204,1,204,2",
		"204,0,204,1,204,0,204,2",
		"204,2",
		"99",
	}, ",")

	got, err := solveDay17Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestDay17ErrorsAndRegistry(t *testing.T) {
	errCases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "empty input",
			input:   "  \n ",
			wantErr: "empty input",
		},
		{
			name:    "malformed integer",
			input:   "1,abc,99",
			wantErr: "invalid integer",
		},
		{
			name:    "immediate halt",
			input:   "99",
			wantErr: "empty camera output",
		},
		{
			name:    "newlines only output",
			input:   "104,10,104,10,99",
			wantErr: "empty camera output",
		},
		{
			name:    "unexpected input request",
			input:   "3,50,99",
			wantErr: "unexpected input request",
		},
		{
			name:    "non-ASCII output above 127",
			input:   "104,200,99",
			wantErr: "non-ASCII",
		},
		{
			name:    "non-ASCII negative output",
			input:   "104,-1,99",
			wantErr: "non-ASCII",
		},
		{
			name:    "unexpected camera character",
			input:   "104,65,104,10,99",
			wantErr: "unexpected camera character",
		},
	}

	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := solveDay17Part1(context.Background(), tc.input)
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
		_, err := solveDay17Part1(ctx, buildDay17ASCIIProgram(".#.\n###\n.#.\n"))
		if err == nil {
			t.Fatalf("expected error on cancelled context, got nil")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 17, Part: 1})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 17, 1) to be registered")
		}
	})
}

func buildDay17Part2IntcodeProgram(view string, expectedDust int64) string {
	// Layout:
	// [0..3]:   op zeroAddr oneAddr modeAddr (mem[0]==1 -> ADD => mode=1; mem[0]==2 -> MUL => mode=0)
	// [4..]:    104, byte ... (camera view)
	//           1005, modeAddr, haltAddr
	//           104, byte ... ("Main:\n")
	// loopAddr: 3, chAddr
	//           1008, chAddr, 10, isNLAddr
	//           1005, isNLAddr, onNLAddr
	//           1001, chAddr, 0, prevChAddr
	//           1001, lineLenAddr, 1, lineLenAddr
	//           107, 20, lineLenAddr, tooLongAddr
	//           1005, tooLongAddr, haltAddr
	//           1105, 1, loopAddr
	// onNLAddr: 1001, nlCountAddr, 1, nlCountAddr
	//           1101, 0, 0, lineLenAddr
	//           1008, nlCountAddr, 5, doneAddr
	//           1006, doneAddr, loopAddr
	//           1008, prevChAddr, 110, feedOKAddr
	//           1006, feedOKAddr, haltAddr
	//           104, expectedDust
	// haltAddr: 99
	// data:     zero, one, mode, ch, isNL, prevCh, lineLen, tooLong, nlCount, done, feedOK
	prompt := "Main:\n"
	loopAddr := 4 + 2*len(view) + 3 + 2*len(prompt)
	onNLAddr := loopAddr + 2 + 4 + 3 + 4 + 4 + 4 + 3 + 3
	haltAddr := onNLAddr + 4 + 4 + 4 + 3 + 4 + 3 + 2
	dataStart := haltAddr + 1

	zeroAddr := int64(dataStart)
	oneAddr := int64(dataStart + 1)
	modeAddr := int64(dataStart + 2)
	chAddr := int64(dataStart + 3)
	isNLAddr := int64(dataStart + 4)
	prevChAddr := int64(dataStart + 5)
	lineLenAddr := int64(dataStart + 6)
	tooLongAddr := int64(dataStart + 7)
	nlCountAddr := int64(dataStart + 8)
	doneAddr := int64(dataStart + 9)
	feedOKAddr := int64(dataStart + 10)

	nums := []int64{1, zeroAddr, oneAddr, modeAddr}
	for i := 0; i < len(view); i++ {
		nums = append(nums, 104, int64(view[i]))
	}
	nums = append(nums, 1005, modeAddr, int64(haltAddr))
	for i := 0; i < len(prompt); i++ {
		nums = append(nums, 104, int64(prompt[i]))
	}

	// loopAddr
	nums = append(nums,
		3, chAddr,
		1008, chAddr, 10, isNLAddr,
		1005, isNLAddr, int64(onNLAddr),
		1001, chAddr, 0, prevChAddr,
		1001, lineLenAddr, 1, lineLenAddr,
		107, 20, lineLenAddr, tooLongAddr,
		1005, tooLongAddr, int64(haltAddr),
		1105, 1, int64(loopAddr),
	)

	// onNLAddr
	nums = append(nums,
		1001, nlCountAddr, 1, nlCountAddr,
		1101, 0, 0, lineLenAddr,
		1008, nlCountAddr, 5, doneAddr,
		1006, doneAddr, int64(loopAddr),
		1008, prevChAddr, 110, feedOKAddr,
		1006, feedOKAddr, int64(haltAddr),
		104, expectedDust,
		99,
		0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	)

	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = fmt.Sprintf("%d", n)
	}
	return strings.Join(parts, ",")
}

func simulateDay17Routine(t *testing.T, grid []string, r day17Routine) {
	t.Helper()

	for name, val := range map[string]string{
		"main": r.main,
		"A":    r.a,
		"B":    r.b,
		"C":    r.c,
	} {
		if len(val) == 0 || len(val) > day17MaxRoutineLen {
			t.Fatalf("routine %s=%q has invalid length %d", name, val, len(val))
		}
	}

	fnMap := map[string]string{
		"A": r.a,
		"B": r.b,
		"C": r.c,
	}

	var expanded []string
	for _, call := range strings.Split(r.main, ",") {
		body, ok := fnMap[call]
		if !ok {
			t.Fatalf("main routine contains unknown call %q in %q", call, r.main)
		}
		expanded = append(expanded, strings.Split(body, ",")...)
	}

	rx, ry, rdir := -1, -1, -1
	totalScaffolds := 0
	for y, row := range grid {
		for x := 0; x < len(row); x++ {
			if isDay17Scaffold(row[x]) {
				totalScaffolds++
				if dir, ok := day17RobotDir(row[x]); ok {
					rx, ry, rdir = x, y, dir
				}
			}
		}
	}
	if rx < 0 {
		t.Fatalf("no robot found in grid")
	}

	visited := map[[2]int]struct{}{{rx, ry}: {}}
	for _, tok := range expanded {
		switch tok {
		case "L":
			rdir = (rdir + 3) % 4
		case "R":
			rdir = (rdir + 1) % 4
		default:
			var steps int
			if _, err := fmt.Sscanf(tok, "%d", &steps); err != nil || steps <= 0 {
				t.Fatalf("invalid movement token %q", tok)
			}
			d := day17Dirs[rdir]
			for s := 0; s < steps; s++ {
				rx += d.x
				ry += d.y
				if !day17HasScaffold(grid, rx, ry) {
					t.Fatalf("robot stepped off scaffold at (%d,%d) during token %q", rx, ry, tok)
				}
				visited[[2]int{rx, ry}] = struct{}{}
			}
		}
	}

	if len(visited) != totalScaffolds {
		t.Fatalf("simulation visited %d of %d scaffold tiles", len(visited), totalScaffolds)
	}
}

func TestDay17Part2SpecExamplePathAndCompression(t *testing.T) {
	specView := strings.Join([]string{
		"#######...#####",
		"#.....#...#...#",
		"#.....#...#...#",
		"......#...#...#",
		"......#...###.#",
		"......#.....#.#",
		"^########...#.#",
		"......#.#...#.#",
		"......#########",
		"........#...#..",
		"....#########..",
		"....#...#......",
		"....#...#......",
		"....#...#......",
		"....#####......",
	}, "\n") + "\n\n"

	grid, err := parseDay17CameraGrid(specView)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	tokens, err := traceDay17ScaffoldPath(grid)
	if err != nil {
		t.Fatalf("unexpected trace error: %v", err)
	}

	wantPath := "R,8,R,8,R,4,R,4,R,8,L,6,L,2,R,4,R,4,R,8,R,8,R,8,L,6,L,2"
	if gotPath := strings.Join(tokens, ","); gotPath != wantPath {
		t.Fatalf("path = %q, want %q", gotPath, wantPath)
	}

	routine, err := compressDay17Path(tokens)
	if err != nil {
		t.Fatalf("unexpected compression error: %v", err)
	}
	simulateDay17Routine(t, grid, routine)

	prog := buildDay17Part2IntcodeProgram(specView, 987654)
	gotPart1, err := solveDay17Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("part 1 failed on shared program: %v", err)
	}
	if gotPart1 == "" {
		t.Fatalf("expected non-empty part 1 alignment sum")
	}

	gotPart2, err := solveDay17Part2(context.Background(), prog)
	if err != nil {
		t.Fatalf("part 2 failed: %v", err)
	}
	if gotPart2 != "987654" {
		t.Fatalf("got %q, want %q", gotPart2, "987654")
	}
}

func TestDay17Part2StartOrientationsAndClosedLoop(t *testing.T) {
	cases := []struct {
		name string
		view string
		dust int64
	}{
		{
			name: "robot facing straight ahead along scaffold",
			view: strings.Join([]string{
				">####",
				"....#",
				"....#",
			}, "\n") + "\n",
			dust: 1111,
		},
		{
			name: "robot facing 180 degrees away from scaffold",
			view: strings.Join([]string{
				"<####",
				"....#",
				"....#",
			}, "\n") + "\n",
			dust: 2222,
		},
		{
			name: "robot facing down",
			view: strings.Join([]string{
				"v..",
				"#..",
				"###",
			}, "\n") + "\n",
			dust: 3333,
		},
		{
			name: "robot facing left into vertical bend",
			view: strings.Join([]string{
				"###",
				"..#",
				"..<",
			}, "\n") + "\n",
			dust: 4444,
		},
		{
			name: "closed square loop avoids infinite walk",
			view: strings.Join([]string{
				"^##",
				"#.#",
				"###",
			}, "\n") + "\n",
			dust: 5555,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			grid, err := parseDay17CameraGrid(tc.view)
			if err != nil {
				t.Fatalf("parse grid error: %v", err)
			}
			tokens, err := traceDay17ScaffoldPath(grid)
			if err != nil {
				t.Fatalf("trace error: %v", err)
			}
			routine, err := compressDay17Path(tokens)
			if err != nil {
				t.Fatalf("compress error: %v", err)
			}
			simulateDay17Routine(t, grid, routine)

			got, err := solveDay17Part2(context.Background(), buildDay17Part2IntcodeProgram(tc.view, tc.dust))
			if err != nil {
				t.Fatalf("solve error: %v", err)
			}
			want := fmt.Sprintf("%d", tc.dust)
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestDay17Part2CompressionEdgeCases(t *testing.T) {
	t.Run("short single-function path", func(t *testing.T) {
		tokens := []string{"R", "4", "L", "2"}
		r, err := compressDay17Path(tokens)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(r.main) == 0 || len(r.a) == 0 || len(r.b) == 0 || len(r.c) == 0 {
			t.Fatalf("all routines must be non-empty: %+v", r)
		}
	})

	t.Run("realistic multi-digit path (~70 tokens)", func(t *testing.T) {
		// Pattern: A, B, A, C, B, A, C, B, C, A (10 calls)
		a := []string{"L", "12", "L", "12", "R", "4"}
		b := []string{"R", "10", "R", "6", "R", "4", "R", "4"}
		c := []string{"L", "6", "R", "12", "L", "6"}
		var tokens []string
		for _, fn := range [][]string{a, b, a, c, b, a, c, b, c, a} {
			tokens = append(tokens, fn...)
		}
		r, err := compressDay17Path(tokens)
		if err != nil {
			t.Fatalf("unexpected compression error on %d tokens: %v", len(tokens), err)
		}
		fnMap := map[string]string{"A": r.a, "B": r.b, "C": r.c}
		var expanded []string
		for _, call := range strings.Split(r.main, ",") {
			expanded = append(expanded, strings.Split(fnMap[call], ",")...)
		}
		if strings.Join(expanded, ",") != strings.Join(tokens, ",") {
			t.Fatalf("expanded mismatch: got %q, want %q", strings.Join(expanded, ","), strings.Join(tokens, ","))
		}
	})

	t.Run("backtracking needed when greedy longest A fails", func(t *testing.T) {
		// Prefix L,12,R,8,L,6,L,6 fits in 20 chars, but choosing shorter A=L,12,R,8
		// with B=L,6,L,6 and C=R,10 allows compressing the whole sequence.
		tokens := []string{
			"L", "12", "R", "8", "L", "6", "L", "6",
			"R", "10",
			"L", "12", "R", "8",
			"R", "10",
			"L", "6", "L", "6",
			"L", "12", "R", "8",
			"R", "10",
		}
		r, err := compressDay17Path(tokens)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		fnMap := map[string]string{"A": r.a, "B": r.b, "C": r.c}
		var expanded []string
		for _, call := range strings.Split(r.main, ",") {
			expanded = append(expanded, strings.Split(fnMap[call], ",")...)
		}
		if strings.Join(expanded, ",") != strings.Join(tokens, ",") {
			t.Fatalf("expanded mismatch: got %q, want %q", strings.Join(expanded, ","), strings.Join(tokens, ","))
		}
	})

	t.Run("uncompressible path returns error", func(t *testing.T) {
		var tokens []string
		for i := 1; i <= 25; i++ {
			tokens = append(tokens, "R", fmt.Sprintf("%d", i))
		}
		if _, err := compressDay17Path(tokens); err == nil {
			t.Fatalf("expected error for uncompressible path, got nil")
		}
	})
}

func TestDay17Part2ErrorsAndRegistry(t *testing.T) {
	simpleView := "^##\n"

	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay17Part2(context.Background(), " \n "); err == nil {
			t.Fatalf("expected error on empty input")
		}
	})

	t.Run("malformed integer", func(t *testing.T) {
		if _, err := solveDay17Part2(context.Background(), "1,bad,99"); err == nil {
			t.Fatalf("expected error on malformed integer")
		}
	})

	t.Run("missing robot", func(t *testing.T) {
		prog := buildDay17Part2IntcodeProgram("###\n", 100)
		if _, err := solveDay17Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error when no robot present")
		}
	})

	t.Run("tumbling robot X", func(t *testing.T) {
		prog := buildDay17Part2IntcodeProgram("#X#\n", 100)
		if _, err := solveDay17Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error when robot is tumbling")
		}
	})

	t.Run("multiple robots", func(t *testing.T) {
		prog := buildDay17Part2IntcodeProgram("^#v\n", 100)
		if _, err := solveDay17Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error when multiple robots present")
		}
	})

	t.Run("disconnected scaffold", func(t *testing.T) {
		prog := buildDay17Part2IntcodeProgram("^#...#\n", 100)
		if _, err := solveDay17Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error on disconnected scaffold")
		}
	})

	t.Run("woken program halts without dust", func(t *testing.T) {
		// mem[0]==1 emits simpleView and halts; mem[0]==2 just halts without emitting >127.
		prog := buildDay17ASCIIProgram(simpleView)
		if _, err := solveDay17Part2(context.Background(), prog); err == nil {
			t.Fatalf("expected error when woken program outputs no dust")
		}
	})

	t.Run("woken program emits negative output", func(t *testing.T) {
		// mem[0]==1 -> ADD writes 1 to modeAddr (halting); mem[0]==2 -> MUL writes 0 to modeAddr (emits -5)
		nums := []int64{1, 0, 0, 0}
		// Let's write a small explicit program using data slots after halt.
		// [0..3]: 1, zero, one, mode
		// [4..]: view
		// 1005, mode, halt
		// 104, -5, 99
		view := simpleView
		haltAddr := 4 + 2*len(view) + 3 + 2
		dataStart := haltAddr + 1
		nums = []int64{1, int64(dataStart), int64(dataStart + 1), int64(dataStart + 2)}
		for i := 0; i < len(view); i++ {
			nums = append(nums, 104, int64(view[i]))
		}
		nums = append(nums, 1005, int64(dataStart+2), int64(haltAddr), 104, -5, 99, 0, 1, 0)
		parts := make([]string, len(nums))
		for i, n := range nums {
			parts[i] = fmt.Sprintf("%d", n)
		}
		if _, err := solveDay17Part2(context.Background(), strings.Join(parts, ",")); err == nil {
			t.Fatalf("expected error on negative output")
		}
	})

	t.Run("woken program requests excess input", func(t *testing.T) {
		// After camera output, mem[0]==2 loops reading input forever until EOF.
		view := simpleView
		loopAddr := 4 + 2*len(view) + 3
		haltAddr := loopAddr + 4
		dataStart := haltAddr + 1
		nums := []int64{1, int64(dataStart), int64(dataStart + 1), int64(dataStart + 2)}
		for i := 0; i < len(view); i++ {
			nums = append(nums, 104, int64(view[i]))
		}
		nums = append(nums,
			1005, int64(dataStart+2), int64(haltAddr),
			3, int64(dataStart+3),
			1105, 1, int64(loopAddr),
			99,
			0, 1, 0, 0,
		)
		parts := make([]string, len(nums))
		for i, n := range nums {
			parts[i] = fmt.Sprintf("%d", n)
		}
		if _, err := solveDay17Part2(context.Background(), strings.Join(parts, ",")); err == nil {
			t.Fatalf("expected error on excess input request")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		prog := buildDay17Part2IntcodeProgram(simpleView, 12345)
		if _, err := solveDay17Part2(ctx, prog); err == nil {
			t.Fatalf("expected error on cancelled context")
		}
	})

	t.Run("registry registration", func(t *testing.T) {
		fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 17, Part: 2})
		if !ok || fn == nil {
			t.Fatalf("expected (2019, 17, 2) to be registered")
		}
	})
}

package y2024

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21SampleInput = "029A\n980A\n179A\n456A\n379A\n"

// simulateDay21Sequence executes a sequence of directional commands through dirRobots
// intermediate directional keypads onto the numeric keypad, ensuring no robot ever
// hovers over a keypad gap and returning the typed door code.
func simulateDay21Sequence(t *testing.T, seq string, dirRobots int) string {
	t.Helper()

	curSeq := seq
	for r := 0; r < dirRobots; r++ {
		curSeq = executeDay21Pad(t, curSeq, day21DirPos, day21DirGap, "directional")
	}
	return executeDay21Pad(t, curSeq, day21NumPos, day21NumGap, "numeric")
}

func executeDay21PadFrom(t *testing.T, start byte, seq string, coords map[byte]day21Coord, gap day21Coord, padName string) string {
	t.Helper()

	rev := make(map[day21Coord]byte, len(coords))
	for k, c := range coords {
		rev[c] = k
	}

	pos := coords[start]
	var out strings.Builder
	for i := 0; i < len(seq); i++ {
		switch seq[i] {
		case '^':
			pos.r--
		case 'v':
			pos.r++
		case '<':
			pos.c--
		case '>':
			pos.c++
		case 'A':
			ch, ok := rev[pos]
			if !ok {
				t.Fatalf("%s pad: pressed A over invalid coordinate %+v", padName, pos)
			}
			out.WriteByte(ch)
			continue
		default:
			t.Fatalf("%s pad: invalid command %q", padName, seq[i])
		}

		if pos == gap {
			t.Fatalf("%s pad: moved onto gap at %+v during sequence %q (step %d)", padName, gap, seq, i)
		}
		if _, ok := rev[pos]; !ok {
			t.Fatalf("%s pad: moved out of bounds to %+v during sequence %q (step %d)", padName, pos, seq, i)
		}
	}
	return out.String()
}

func executeDay21Pad(t *testing.T, seq string, coords map[byte]day21Coord, gap day21Coord, padName string) string {
	t.Helper()
	return executeDay21PadFrom(t, 'A', seq, coords, gap, padName)
}

func TestDay21SampleCodeLengths(t *testing.T) {
	memo := make(map[day21MemoKey]int64)

	if got := day21CodeLength("029A", 0, memo); got != 12 {
		t.Fatalf("029A at depth 0 = %d, want 12", got)
	}
	if got := day21CodeLength("029A", 1, memo); got != 28 {
		t.Fatalf("029A at depth 1 = %d, want 28", got)
	}

	tests := []struct {
		code string
		want int64
	}{
		{code: "029A", want: 68},
		{code: "980A", want: 60},
		{code: "179A", want: 68},
		{code: "456A", want: 64},
		{code: "379A", want: 64},
	}

	for _, tc := range tests {
		t.Run(tc.code, func(t *testing.T) {
			got := day21CodeLength(tc.code, day21Part1DirRobots, memo)
			if got != tc.want {
				t.Fatalf("day21CodeLength(%q, %d) = %d, want %d", tc.code, day21Part1DirRobots, got, tc.want)
			}
		})
	}
}

func TestSolveDay21Part1Sample(t *testing.T) {
	got, err := solveDay21Part1(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("solveDay21Part1 returned unexpected error: %v", err)
	}
	if got != "126384" {
		t.Fatalf("solveDay21Part1(sample) = %q, want %q", got, "126384")
	}
}

func TestDay21GapAvoidanceAndSimulation(t *testing.T) {
	// Transitions adjacent to numeric gap (3,0) and directional gap (0,0).
	codes := []string{
		"1A",
		"01A",
		"10A",
		"7A",
		"04A",
		"40A",
		"1470A",
		"029A",
	}

	for _, code := range codes {
		t.Run(code, func(t *testing.T) {
			// Verify all generated shortest numeric paths never step on the gap.
			cur := byte('A')
			for i := 0; i < len(code); i++ {
				paths := day21ShortestPaths(day21NumPos[cur], day21NumPos[code[i]], day21NumGap)
				if len(paths) == 0 {
					t.Fatalf("no numeric paths from %q to %q", cur, code[i])
				}
				for _, p := range paths {
					typed := executeDay21PadFrom(t, cur, p, day21NumPos, day21NumGap, "numeric")
					if typed != string(code[i]) {
						t.Fatalf("path %q from %q typed %q, want %q", p, cur, typed, string(code[i]))
					}
				}
				cur = code[i]
			}

			// Verify full greedy-valid path composition through 2 directional robots produces code.
			var numSeq strings.Builder
			cur = 'A'
			for i := 0; i < len(code); i++ {
				paths := day21ShortestPaths(day21NumPos[cur], day21NumPos[code[i]], day21NumGap)
				numSeq.WriteString(paths[0])
				cur = code[i]
			}
			curSeq := numSeq.String()
			for r := 0; r < day21Part1DirRobots; r++ {
				var nextSeq strings.Builder
				dCur := byte('A')
				for i := 0; i < len(curSeq); i++ {
					paths := day21ShortestPaths(day21DirPos[dCur], day21DirPos[curSeq[i]], day21DirGap)
					if len(paths) == 0 {
						t.Fatalf("no directional paths from %q to %q", dCur, curSeq[i])
					}
					nextSeq.WriteString(paths[0])
					dCur = curSeq[i]
				}
				curSeq = nextSeq.String()
			}
			gotTyped := simulateDay21Sequence(t, curSeq, day21Part1DirRobots)
			if gotTyped != code {
				t.Fatalf("simulated code = %q, want %q", gotTyped, code)
			}
		})
	}
}

func TestSolveDay21Part1LeadingZerosAndFormatting(t *testing.T) {
	gotZero, err := solveDay21Part1(context.Background(), "000A\n")
	if err != nil {
		t.Fatalf("solveDay21Part1(000A) returned error: %v", err)
	}
	if gotZero != "0" {
		t.Fatalf("solveDay21Part1(000A) = %q, want %q", gotZero, "0")
	}

	input := "\r\n  005A  \r\n\r\n000A\r\n"
	got, err := solveDay21Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("solveDay21Part1(formatted) returned error: %v", err)
	}
	memo := make(map[day21MemoKey]int64)
	wantLen := day21CodeLength("005A", day21Part1DirRobots, memo)
	if got != formatDay21Complexity(wantLen, 5) {
		t.Fatalf("solveDay21Part1(005A) = %q, want %d*5=%d", got, wantLen, wantLen*5)
	}
}

func formatDay21Complexity(seqLen, num int64) string {
	return strings.TrimSpace(
		func() string {
			v := seqLen * num
			if v == 0 {
				return "0"
			}
			var buf [32]byte
			i := len(buf)
			for v > 0 {
				i--
				buf[i] = byte('0' + v%10)
				v /= 10
			}
			return string(buf[i:])
		}(),
	)
}

func TestSolveDay21Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\r\n  "},
		{name: "missing trailing A", input: "029"},
		{name: "only A", input: "A"},
		{name: "invalid char", input: "02XA"},
		{name: "internal A", input: "1A2A"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay21Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay21Part1(ctx, day21SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay21Part1RegistryLookup(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 21, 1) to be registered")
	}
	got, err := fn(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("registered solver returned error: %v", err)
	}
	if got != "126384" {
		t.Fatalf("registered solver returned %q, want %q", got, "126384")
	}
}

func TestDay21Part2SampleCodeLengths(t *testing.T) {
	memo := make(map[day21MemoKey]int64)

	tests := []struct {
		code string
		want int64
	}{
		{code: "029A", want: 82050061710},
		{code: "980A", want: 72242026390},
		{code: "179A", want: 81251039228},
		{code: "456A", want: 80786362258},
		{code: "379A", want: 77985628636},
	}

	for _, tc := range tests {
		t.Run(tc.code, func(t *testing.T) {
			got := day21CodeLength(tc.code, day21Part2DirRobots, memo)
			if got != tc.want {
				t.Fatalf("day21CodeLength(%q, %d) = %d, want %d", tc.code, day21Part2DirRobots, got, tc.want)
			}
		})
	}
}

func TestSolveDay21Part2Sample(t *testing.T) {
	got, err := solveDay21Part2(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("solveDay21Part2 returned unexpected error: %v", err)
	}
	if got != "154115708116294" {
		t.Fatalf("solveDay21Part2(sample) = %q, want %q", got, "154115708116294")
	}
}

func TestDay21Part2BottomUpDPVerification(t *testing.T) {
	dirButtons := []byte{'^', 'A', '<', 'v', '>'}

	// Build bottom-up pair transition costs from depth 0 up to day21Part2DirRobots.
	costs := make([]map[[2]byte]int64, day21Part2DirRobots+1)
	costs[0] = make(map[[2]byte]int64, len(dirButtons)*len(dirButtons))
	for _, a := range dirButtons {
		for _, b := range dirButtons {
			costs[0][[2]byte{a, b}] = 1
		}
	}

	for d := 1; d <= day21Part2DirRobots; d++ {
		costs[d] = make(map[[2]byte]int64, len(dirButtons)*len(dirButtons))
		for _, a := range dirButtons {
			for _, b := range dirButtons {
				paths := day21ShortestPaths(day21DirPos[a], day21DirPos[b], day21DirGap)
				best := int64(-1)
				for _, p := range paths {
					var sum int64
					cur := byte('A')
					for i := 0; i < len(p); i++ {
						sum += costs[d-1][[2]byte{cur, p[i]}]
						cur = p[i]
					}
					if best == -1 || sum < best {
						best = sum
					}
				}
				costs[d][[2]byte{a, b}] = best
			}
		}
	}

	bottomUpCodeLen := func(code string, depth int) int64 {
		var total int64
		cur := byte('A')
		for i := 0; i < len(code); i++ {
			paths := day21ShortestPaths(day21NumPos[cur], day21NumPos[code[i]], day21NumGap)
			best := int64(-1)
			for _, p := range paths {
				var sum int64
				dCur := byte('A')
				for j := 0; j < len(p); j++ {
					sum += costs[depth][[2]byte{dCur, p[j]}]
					dCur = p[j]
				}
				if best == -1 || sum < best {
					best = sum
				}
			}
			total += best
			cur = code[i]
		}
		return total
	}

	memo := make(map[day21MemoKey]int64)
	codes := []string{"029A", "980A", "179A", "456A", "379A"}
	checkDepths := []int{2, 3, day21Part2DirRobots}

	for _, code := range codes {
		var prev int64
		for d := 0; d <= day21Part2DirRobots; d++ {
			curLen := bottomUpCodeLen(code, d)
			if d > 0 && curLen <= prev {
				t.Fatalf("expected strictly increasing length for %s at depth %d: prev=%d cur=%d", code, d, prev, curLen)
			}
			prev = curLen
		}
		for _, depth := range checkDepths {
			got := day21CodeLength(code, depth, memo)
			want := bottomUpCodeLen(code, depth)
			if got != want {
				t.Fatalf("code %s at depth %d: memo=%d, bottom-up=%d", code, depth, got, want)
			}
		}
	}
}

func TestSolveDay21Part2InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\r\n  "},
		{name: "missing trailing A", input: "029"},
		{name: "invalid char", input: "02XA"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay21Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay21Part2(ctx, day21SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay21Part2RegistryLookup(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 21, 2) to be registered")
	}
	got, err := fn(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("registered solver returned error: %v", err)
	}
	if got != "154115708116294" {
		t.Fatalf("registered solver returned %q, want %q", got, "154115708116294")
	}
}

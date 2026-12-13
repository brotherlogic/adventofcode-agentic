package y2022

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

const day10SmallExample = `noop
addx 3
addx -5`

const day10LargerExample = `addx 15
addx -11
addx 6
addx -3
addx 5
addx -1
addx -8
addx 13
addx 4
noop
addx -1
addx 5
addx -1
addx 5
addx -1
addx 5
addx -1
addx 5
addx -1
addx -35
addx 1
addx 24
addx -19
addx 1
addx 16
addx -11
noop
noop
addx 21
addx -15
noop
noop
addx -3
addx 9
addx 1
addx -3
addx 8
addx 1
addx 5
noop
noop
noop
noop
noop
addx -36
noop
addx 1
addx 7
noop
noop
noop
addx 2
addx 6
noop
noop
noop
noop
noop
addx 1
noop
noop
addx 7
addx 1
noop
addx -13
addx 13
addx 7
noop
addx 1
addx -33
noop
noop
noop
addx 2
noop
noop
noop
addx 8
noop
addx -1
addx 2
addx 1
noop
addx 17
addx -9
addx 1
addx 1
addx -3
addx 11
noop
noop
addx 1
noop
addx 1
noop
noop
addx -13
addx -19
addx 1
addx 3
addx 26
addx -30
addx 12
addx -1
addx 3
addx 1
noop
noop
noop
addx -9
addx 18
addx 1
addx 2
noop
noop
addx 9
noop
noop
noop
addx -1
addx 2
addx -37
addx 1
addx 3
noop
addx 15
addx -21
addx 22
addx -6
addx 1
noop
addx 2
addx 1
noop
addx -10
noop
noop
addx 20
addx 1
addx 2
addx 2
addx -6
addx -11
noop
noop
noop`

func TestDay10TraceSmallExample(t *testing.T) {
	instrs, err := parseDay10Instructions(context.Background(), day10SmallExample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	xDuring, finalX, err := traceDay10RegisterX(context.Background(), instrs)
	if err != nil {
		t.Fatalf("unexpected trace error: %v", err)
	}

	wantDuring := []int{1, 1, 1, 4, 4}
	if !slices.Equal(xDuring, wantDuring) {
		t.Fatalf("xDuring = %v, want %v", xDuring, wantDuring)
	}
	if finalX != -1 {
		t.Fatalf("finalX = %d, want -1", finalX)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	crlfLarger := "\r\n  " + strings.ReplaceAll(day10LargerExample, "\n", " \r\n\r\n") + "\r\n\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_larger_example",
			input: day10LargerExample,
			want:  "13140",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfLarger,
			want:  "13140",
		},
		{
			name:  "short_program_under_20_cycles",
			input: day10SmallExample,
			want:  "0",
		},
		{
			name:  "exactly_20_cycles_addx_boundary",
			input: strings.Repeat("addx 1\n", 9) + "addx 5",
			want:  "200",
		},
		{
			name:  "program_longer_than_260_cycles_ignores_after_220",
			input: strings.Repeat("noop\n", 265),
			want:  "720",
		},
		{
			name:  "negative_register_values",
			input: strings.Repeat("addx -1\n", 10),
			want:  "-160",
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

func TestDay10LargerExampleSignalCycles(t *testing.T) {
	instrs, err := parseDay10Instructions(context.Background(), day10LargerExample)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	xDuring, _, err := traceDay10RegisterX(context.Background(), instrs)
	if err != nil {
		t.Fatalf("unexpected trace error: %v", err)
	}

	expected := map[int]int{
		20:  21,
		60:  19,
		100: 18,
		140: 21,
		180: 16,
		220: 18,
	}
	for cycle, wantX := range expected {
		if cycle > len(xDuring) {
			t.Fatalf("expected at least %d cycles, got %d", cycle, len(xDuring))
		}
		if got := xDuring[cycle-1]; got != wantX {
			t.Fatalf("cycle %d: got X=%d, want %d", cycle, got, wantX)
		}
	}
}

func TestDay10Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "unknown_opcode", input: "subx 3"},
		{name: "uppercase_opcode", input: "NOOP"},
		{name: "noop_with_argument", input: "noop 1"},
		{name: "addx_missing_value", input: "addx"},
		{name: "addx_extra_tokens", input: "addx 1 2"},
		{name: "addx_non_numeric", input: "addx abc"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay10Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day10LargerExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2022, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10RenderCRTLargerExample(t *testing.T) {
	want := strings.Join([]string{
		"##..##..##..##..##..##..##..##..##..##..",
		"###...###...###...###...###...###...###.",
		"####....####....####....####....####....",
		"#####.....#####.....#####.....#####.....",
		"######......######......######......####",
		"#######.......#######.......#######.....",
	}, "\n")

	got, err := renderDay10CRT(context.Background(), day10LargerExample)
	if err != nil {
		t.Fatalf("unexpected render error: %v", err)
	}
	if got != want {
		t.Fatalf("CRT mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}

	crlfInput := "\r\n  " + strings.ReplaceAll(day10LargerExample, "\n", " \r\n\r\n") + "\r\n\r\n"
	gotCRLF, err := renderDay10CRT(context.Background(), crlfInput)
	if err != nil {
		t.Fatalf("unexpected render error on CRLF input: %v", err)
	}
	if gotCRLF != want {
		t.Fatalf("CRLF CRT mismatch:\ngot:\n%s\nwant:\n%s", gotCRLF, want)
	}
}

func makeDay10GridFromGlyph(glyph string) []bool {
	lines := strings.Split(glyph, "\n")
	grid := make([]bool, day10CRTPixels)
	for y := 0; y < day10CRTHeight && y < len(lines); y++ {
		for x := 0; x < len(lines[y]) && x < day10CRTWidth; x++ {
			if lines[y][x] == '#' {
				grid[y*day10CRTWidth+x] = true
			}
		}
	}
	return grid
}

func makeDay10GridFromWord5x6(t *testing.T, word string) []bool {
	t.Helper()
	glyphByChar := make(map[byte][]string)
	for glyph, ch := range day10Font5x6 {
		if _, exists := glyphByChar[ch]; !exists {
			glyphByChar[ch] = strings.Split(glyph, "\n")
		}
	}

	if len(word) > day10CRTWidth/day10CellWidth {
		t.Fatalf("word %q exceeds %d cells", word, day10CRTWidth/day10CellWidth)
	}

	grid := make([]bool, day10CRTPixels)
	for cell := 0; cell < len(word); cell++ {
		rows, ok := glyphByChar[word[cell]]
		if !ok {
			t.Fatalf("missing 5x6 glyph for %c", word[cell])
		}
		for y := 0; y < day10CRTHeight; y++ {
			for dx := 0; dx < day10CellWidth; dx++ {
				if rows[y][dx] == '#' {
					grid[y*day10CRTWidth+cell*day10CellWidth+dx] = true
				}
			}
		}
	}
	return grid
}

func TestDay10FontIntegrityAndRoundTrip(t *testing.T) {
	t.Run("5x6_font", func(t *testing.T) {
		for glyph, ch := range day10Font5x6 {
			lines := strings.Split(glyph, "\n")
			if len(lines) != day10CRTHeight {
				t.Fatalf("5x6 glyph for %c has %d lines, want %d", ch, len(lines), day10CRTHeight)
			}
			for y, line := range lines {
				if len(line) != day10CellWidth {
					t.Fatalf("5x6 glyph for %c row %d has len %d, want %d", ch, y, len(line), day10CellWidth)
				}
			}

			grid := makeDay10GridFromGlyph(glyph)
			got, err := decodeDay10CRT(grid)
			if err != nil {
				t.Fatalf("decodeDay10CRT failed for 5x6 glyph %c: %v", ch, err)
			}
			if got != string(ch) {
				t.Fatalf("5x6 glyph %c decoded as %q", ch, got)
			}
		}
	})

	t.Run("tight_font", func(t *testing.T) {
		for glyph, ch := range day10TightFont6 {
			lines := strings.Split(glyph, "\n")
			if len(lines) != day10CRTHeight {
				t.Fatalf("tight glyph for %c has %d lines, want %d", ch, len(lines), day10CRTHeight)
			}
			w := len(lines[0])
			if w == 0 {
				t.Fatalf("tight glyph for %c has empty first line", ch)
			}
			for y, line := range lines {
				if len(line) != w {
					t.Fatalf("tight glyph for %c row %d len %d != %d", ch, y, len(line), w)
				}
			}

			grid := makeDay10GridFromGlyph(glyph)
			got, err := decodeDay10CRT(grid)
			if err != nil {
				t.Fatalf("decodeDay10CRT failed for tight glyph %c: %v", ch, err)
			}
			if got != string(ch) {
				t.Fatalf("tight glyph %c decoded as %q", ch, got)
			}
		}
	})
}

func TestDay10DecodeCRTWords(t *testing.T) {
	words := []string{
		"ABCDEFGH",
		"IJKLOYRS",
		"PUZEGHBF",
		"RZBPFEHL",
	}

	for _, word := range words {
		t.Run(word, func(t *testing.T) {
			grid := makeDay10GridFromWord5x6(t, word)
			got, err := decodeDay10CRT(grid)
			if err != nil {
				t.Fatalf("decodeDay10CRT(%q) failed: %v", word, err)
			}
			if got != word {
				t.Fatalf("got %q, want %q", got, word)
			}
		})
	}
}

func buildDay10ProgramFromRows(t *testing.T, rowSpecs []string) string {
	t.Helper()
	if len(rowSpecs) != day10CRTHeight {
		t.Fatalf("expected %d rows, got %d", day10CRTHeight, len(rowSpecs))
	}

	var b strings.Builder
	// Each 5-column cell in rowSpecs uses one of:
	// '4' => "####." (requires entering X = base+1)
	// '3' => "###.." (requires entering X = base+1)
	// '1' => "#...." (requires entering X = base-1)
	// First row starts with X=1, so row 0 cell 0 must be '4' or '3'.
	curX := 1
	for r, spec := range rowSpecs {
		if len(spec) != 8 {
			t.Fatalf("row %d spec %q must have 8 cells", r, spec)
		}
		for c := 0; c < 8; c++ {
			colBase := c * day10CellWidth
			var wantEnterX int
			switch spec[c] {
			case '4', '3':
				wantEnterX = colBase + 1
			case '1':
				wantEnterX = colBase - 1
			default:
				t.Fatalf("unsupported cell spec %q", spec[c])
			}
			if curX != wantEnterX {
				t.Fatalf("row %d col %d: curX=%d, want %d", r, c, curX, wantEnterX)
			}

			// Determine next cell's entering X so the trailing addx prepares it cleanly.
			var nextEnterX int
			if r == day10CRTHeight-1 && c == 7 {
				nextEnterX = curX
			} else {
				nr, nc := r, c+1
				if nc == 8 {
					nr++
					nc = 0
				}
				nextColBase := nc * day10CellWidth
				switch rowSpecs[nr][nc] {
				case '4', '3':
					nextEnterX = nextColBase + 1
				case '1':
					nextEnterX = nextColBase - 1
				}
			}

			switch spec[c] {
			case '4':
				// cols colBase,colBase+1: X=colBase+1 -> ##; then X=colBase+2
				b.WriteString("addx 1\n")
				// col colBase+2: X=colBase+2 -> #
				b.WriteString("noop\n")
				// cols colBase+3,colBase+4: X=colBase+2 -> #.
				delta := nextEnterX - (colBase + 2)
				b.WriteString("addx ")
				b.WriteString(strconvItoa(delta))
				b.WriteByte('\n')
				curX = nextEnterX
			case '3':
				// cols colBase..colBase+2: X=colBase+1 -> ###
				b.WriteString("noop\nnoop\nnoop\n")
				// cols colBase+3,colBase+4: X=colBase+1 -> ..
				delta := nextEnterX - (colBase + 1)
				b.WriteString("addx ")
				b.WriteString(strconvItoa(delta))
				b.WriteByte('\n')
				curX = nextEnterX
			case '1':
				// cols colBase..colBase+2: X=colBase-1 -> #..
				b.WriteString("noop\nnoop\nnoop\n")
				// cols colBase+3,colBase+4: X=colBase-1 -> ..
				delta := nextEnterX - (colBase - 1)
				b.WriteString("addx ")
				b.WriteString(strconvItoa(delta))
				b.WriteByte('\n')
				curX = nextEnterX
			}
		}
	}
	return b.String()
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestDay10Part2EndToEndPrograms(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 2) to be registered")
	}

	progE := buildDay10ProgramFromRows(t, []string{
		"44444444",
		"11111111",
		"33333333",
		"11111111",
		"11111111",
		"44444444",
	})

	progF := buildDay10ProgramFromRows(t, []string{
		"44444444",
		"11111111",
		"33333333",
		"11111111",
		"11111111",
		"11111111",
	})

	progMixed := buildDay10ProgramFromRows(t, []string{
		"44444444", // E F E F E F E F
		"11111111",
		"33333333",
		"11111111",
		"11111111",
		"41414141",
	})

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_E",
			input: progE,
			want:  "EEEEEEEE",
		},
		{
			name:  "all_F",
			input: progF,
			want:  "FFFFFFFF",
		},
		{
			name:  "alternating_EF",
			input: progMixed,
			want:  "EFEFEFEF",
		},
		{
			name:  "crlf_and_trailing_cycles_ignored",
			input: "\r\n" + strings.ReplaceAll(progMixed, "\n", "\r\n") + "noop\r\naddx 10\r\n",
			want:  "EFEFEFEF",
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

func TestDay10Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \r\n\t  "},
		{name: "unknown_opcode", input: "subx 3"},
		{name: "short_program_small", input: day10SmallExample},
		{name: "short_program_239_cycles", input: strings.Repeat("noop\n", 239)},
		{name: "unrecognized_larger_example_stripes", input: day10LargerExample},
		{name: "unrecognized_all_noops_240", input: strings.Repeat("noop\n", 240)},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %s, got %q", tc.name, got)
			}
		})
	}
}

func TestDay10Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2022, 10, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, day10LargerExample)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

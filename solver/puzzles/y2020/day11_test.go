package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day11SpecSample = `L.LL.LL.LL
LLLLLLL.LL
L.L.L..L..
LLLL.LL.LL
L.LL.LL.LL
L.LLLLL.LL
..L.L.....
LLLLLLLLLL
L.LLLLLL.L
L.LLLLL.LL
`

func formatDay11Grid(grid [][]byte) string {
	var b strings.Builder
	for _, row := range grid {
		b.Write(row)
		b.WriteByte('\n')
	}
	return b.String()
}

func TestDay11Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 11, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day11SpecSample,
			want:  "37",
		},
		{
			name:  "single_empty_seat",
			input: "L\n",
			want:  "1",
		},
		{
			name:  "single_occupied_seat",
			input: "#\n",
			want:  "1",
		},
		{
			name:  "floor_only",
			input: "...\n...\n",
			want:  "0",
		},
		{
			name:  "two_by_two_all_empty",
			input: "LL\nLL\n",
			want:  "4",
		},
		{
			name:  "three_by_three_all_empty",
			input: "LLL\nLLL\nLLL\n",
			want:  "4",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, line := range strings.Split(strings.TrimSpace(day11SpecSample), "\n") {
					b.WriteString("  ")
					b.WriteString(line)
					b.WriteString("  \r\n\r\n")
				}
				return b.String()
			}(),
			want: "37",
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

func TestDay11Part1StepRounds(t *testing.T) {
	rounds := []string{
		`#.##.##.##
#######.##
#.#.#..#..
####.##.##
#.##.##.##
#.#####.##
..#.#.....
##########
#.######.#
#.#####.##
`,
		`#.LL.L#.##
#LLLLLL.L#
L.L.L..L..
#LLL.LL.L#
#.LL.LL.LL
#.LLLL#.##
..L.L.....
#LLLLLLLL#
#.LLLLLL.L
#.#LLLL.##
`,
		`#.##.L#.##
#L###LL.L#
L.#.#..#..
#L##.##.L#
#.##.LL.LL
#.###L#.##
..#.#.....
#L######L#
#.LL###L.L
#.#L###.##
`,
		`#.#L.L#.##
#LLL#LL.L#
L.L.L..#..
#LLL.##.L#
#.LL.LL.LL
#.LL#L#.##
..L.L.....
#L#LLLL#L#
#.LLLLLL.L
#.#L#L#.##
`,
		`#.#L.L#.##
#LLL#LL.L#
L.#.L..#..
#L##.##.L#
#.#L.LL.LL
#.#L#L#.##
..L.L.....
#L#L##L#L#
#.LLLLLL.L
#.#L#L#.##
`,
	}

	cur, err := parseDay11Grid(context.Background(), day11SpecSample)
	if err != nil {
		t.Fatalf("parseDay11Grid error: %v", err)
	}
	next := make([][]byte, len(cur))
	for r := range cur {
		next[r] = make([]byte, len(cur[r]))
	}

	for i, want := range rounds {
		changed, err := stepDay11Adjacent(context.Background(), cur, next)
		if err != nil {
			t.Fatalf("round %d stepDay11Adjacent error: %v", i+1, err)
		}
		if !changed {
			t.Fatalf("round %d expected changed=true, got false", i+1)
		}
		got := formatDay11Grid(next)
		if got != want {
			t.Fatalf("round %d mismatch:\ngot:\n%s\nwant:\n%s", i+1, got, want)
		}
		cur, next = next, cur
	}

	changed, err := stepDay11Adjacent(context.Background(), cur, next)
	if err != nil {
		t.Fatalf("round 6 stepDay11Adjacent error: %v", err)
	}
	if changed {
		t.Fatalf("round 6 expected changed=false, got true")
	}
}

func TestDay11Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "ragged_width", input: "L.L\nLL\n"},
		{name: "invalid_char", input: "L.X\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "L\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay11Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 11, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay11Part2VisibleOccupied(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		r, c int
		want int
	}{
		{
			name: "eight_occupied_visible",
			raw: `.......#.
...#.....
.#.......
.........
..#L....#
....#....
.........
#........
...#.....
`,
			r:    4,
			c:    3,
			want: 8,
		},
		{
			name: "blocked_by_first_empty_seat",
			raw: `.............
.L.L.#.#.#.#.
.............
`,
			r:    1,
			c:    1,
			want: 0,
		},
		{
			name: "zero_occupied_visible",
			raw: `.##.##.
#.#.#.#
##...##
...L...
##...##
#.#.#.#
.##.##.
`,
			r:    3,
			c:    3,
			want: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			grid, err := parseDay11Grid(context.Background(), tc.raw)
			if err != nil {
				t.Fatalf("parseDay11Grid error: %v", err)
			}
			got := countDay11VisibleOccupied(grid, tc.r, tc.c)
			if got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDay11Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_sample",
			input: day11SpecSample,
			want:  "26",
		},
		{
			name:  "single_empty_seat",
			input: "L\n",
			want:  "1",
		},
		{
			name:  "single_occupied_seat",
			input: "#\n",
			want:  "1",
		},
		{
			name:  "floor_only",
			input: "...\n...\n",
			want:  "0",
		},
		{
			name:  "two_by_two_all_empty",
			input: "LL\nLL\n",
			want:  "4",
		},
		{
			name:  "three_by_three_all_empty",
			input: "LLL\nLLL\nLLL\n",
			want:  "4",
		},
		{
			name:  "three_by_three_center_floor",
			input: "LLL\nL.L\nLLL\n",
			want:  "4",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: func() string {
				var b strings.Builder
				b.WriteString("\r\n")
				for _, line := range strings.Split(strings.TrimSpace(day11SpecSample), "\n") {
					b.WriteString("  ")
					b.WriteString(line)
					b.WriteString("  \r\n\r\n")
				}
				return b.String()
			}(),
			want: "26",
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

func TestDay11Part2StepRounds(t *testing.T) {
	rounds := []string{
		`#.##.##.##
#######.##
#.#.#..#..
####.##.##
#.##.##.##
#.#####.##
..#.#.....
##########
#.######.#
#.#####.##
`,
		`#.LL.LL.L#
#LLLLLL.LL
L.L.L..L..
LLLL.LL.LL
L.LL.LL.LL
L.LLLLL.LL
..L.L.....
LLLLLLLLL#
#.LLLLLL.L
#.LLLLL.L#
`,
		`#.L#.##.L#
#L#####.LL
L.#.#..#..
##L#.##.##
#.##.#L.##
#.#####.#L
..#.#.....
LLL####LL#
#.L#####.L
#.L####.L#
`,
		`#.L#.L#.L#
#LLLLLL.LL
L.L.L..#..
##LL.LL.L#
L.LL.LL.L#
#.LLLLL.LL
..L.L.....
LLLLLLLLL#
#.LLLLL#.L
#.L#LL#.L#
`,
		`#.L#.L#.L#
#LLLLLL.LL
L.L.L..#..
##L#.#L.L#
L.L#.#L.L#
#.L####.LL
..#.#.....
LLL###LLL#
#.LLLLL#.L
#.L#LL#.L#
`,
		`#.L#.L#.L#
#LLLLLL.LL
L.L.L..#..
##L#.#L.L#
L.L#.LL.L#
#.LLLL#.LL
..#.L.....
LLL###LLL#
#.LLLLL#.L
#.L#LL#.L#
`,
	}

	cur, err := parseDay11Grid(context.Background(), day11SpecSample)
	if err != nil {
		t.Fatalf("parseDay11Grid error: %v", err)
	}
	next := make([][]byte, len(cur))
	for r := range cur {
		next[r] = make([]byte, len(cur[r]))
		copy(next[r], cur[r])
	}

	graph, err := buildDay11VisibleGraph(context.Background(), cur)
	if err != nil {
		t.Fatalf("buildDay11VisibleGraph error: %v", err)
	}

	for i, want := range rounds {
		changed, err := stepDay11Visible(context.Background(), graph, cur, next)
		if err != nil {
			t.Fatalf("round %d stepDay11Visible error: %v", i+1, err)
		}
		if !changed {
			t.Fatalf("round %d expected changed=true, got false", i+1)
		}
		got := formatDay11Grid(next)
		if got != want {
			t.Fatalf("round %d mismatch:\ngot:\n%s\nwant:\n%s", i+1, got, want)
		}
		cur, next = next, cur
	}

	changed, err := stepDay11Visible(context.Background(), graph, cur, next)
	if err != nil {
		t.Fatalf("round 7 stepDay11Visible error: %v", err)
	}
	if changed {
		t.Fatalf("round 7 expected changed=false, got true")
	}
}

func TestDay11Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "ragged_width", input: "L.L\nLL\n"},
		{name: "invalid_char", input: "L.X\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay11Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 11, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "L\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

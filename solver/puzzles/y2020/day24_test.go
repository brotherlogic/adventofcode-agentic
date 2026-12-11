package y2020

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day24SampleInput = `sesenwnenenewseeswwswswwnenewsewsw
neeenesenwnwwswnenewnwwsewnenwseswesw
seswneswswsenwwnwse
nwnwneseeswswnenewneswwnewseswneseene
swweswneswnenwsewnwneneseenw
eesenwseswswnenwswnwnwsewwnwsene
sewnenenenesenwsewnenwwwse
wenwwweseeeweswwwnwwe
wsweesenenewnwwnwsenewsenwwsesesenwne
neeswseenwwswnwswswnw
nenwswwsewswnenenewsenwsenwnesesenew
enewnwewneswsewnwswenweswnenwsenwsw
sweneswneswneneenwnewenewwneswswnese
swwesenesewenwneswnwwneseswwne
enesenwswwswneneswsenwnewswseenwsese
wnwnesenesenenwwnenwsewesewsesesew
nenewswnwewswnenesenwnesewesw
eneswnwswnwsenenwnwnwwseeswneewsenese
neswnwewnwnwseenwseesewsenwsweewe
wseweeenwnesenwwwswnew`

func TestDay24Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 24, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 1) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(day24SampleInput, "\n", " \r\n\r\n ") + "\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "twenty_line_sample",
			input: day24SampleInput,
			want:  "10",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "10",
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

func TestDay24ParseTile(t *testing.T) {
	tests := []struct {
		name string
		line string
		want day24Hex
	}{
		{name: "east", line: "e", want: day24Hex{q: 1, r: 0}},
		{name: "west", line: "w", want: day24Hex{q: -1, r: 0}},
		{name: "northeast", line: "ne", want: day24Hex{q: 1, r: -1}},
		{name: "southwest", line: "sw", want: day24Hex{q: -1, r: 1}},
		{name: "northwest", line: "nw", want: day24Hex{q: 0, r: -1}},
		{name: "southeast", line: "se", want: day24Hex{q: 0, r: 1}},
		{name: "esew_adjacent_to_origin", line: "esew", want: day24Hex{q: 0, r: 1}},
		{name: "nwwswee_returns_to_origin", line: "nwwswee", want: day24Hex{q: 0, r: 0}},
		{name: "esenee", line: "esenee", want: day24Hex{q: 3, r: 0}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDay24Tile(tc.line)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("parseDay24Tile(%q) = %+v, want %+v", tc.line, got, tc.want)
			}
		})
	}
}

func TestDay24Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_tile_flipped_once",
			input: "esew",
			want:  "1",
		},
		{
			name:  "reference_tile_flipped_twice",
			input: "nwwswee\new\n",
			want:  "0",
		},
		{
			name:  "reference_tile_flipped_three_times",
			input: "ew\nnwwswee\nnesw\n",
			want:  "1",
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

func TestDay24Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "invalid_char_x", input: "x"},
		{name: "invalid_char_after_e", input: "ex"},
		{name: "truncated_n", input: "en"},
		{name: "truncated_s", input: "es"},
		{name: "invalid_nn", input: "nn"},
		{name: "invalid_ns", input: "ns"},
		{name: "invalid_sn", input: "sn"},
		{name: "invalid_ss", input: "ss"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := fn(ctx, "esew"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

func TestDay24Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 24, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay24Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 2) to be registered")
	}

	crlfSample := "\r\n  " + strings.ReplaceAll(day24SampleInput, "\n", " \r\n\r\n ") + "\r\n"

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "twenty_line_sample",
			input: day24SampleInput,
			want:  "2208",
		},
		{
			name:  "crlf_and_blank_lines",
			input: crlfSample,
			want:  "2208",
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

func TestDay24SimulateIntermediateDays(t *testing.T) {
	initial, err := parseDay24BlackTiles(context.Background(), day24SampleInput)
	if err != nil {
		t.Fatalf("parseDay24BlackTiles failed: %v", err)
	}

	checkpoints := []struct {
		days int
		want int
	}{
		{days: 1, want: 15},
		{days: 2, want: 12},
		{days: 3, want: 25},
		{days: 4, want: 14},
		{days: 5, want: 23},
		{days: 6, want: 28},
		{days: 7, want: 41},
		{days: 8, want: 37},
		{days: 9, want: 49},
		{days: 10, want: 37},
		{days: 20, want: 132},
		{days: 30, want: 259},
		{days: 40, want: 406},
		{days: 50, want: 566},
		{days: 60, want: 788},
		{days: 70, want: 1106},
		{days: 80, want: 1373},
		{days: 90, want: 1844},
		{days: 100, want: 2208},
	}

	for _, cp := range checkpoints {
		got, err := simulateDay24(context.Background(), initial, cp.days)
		if err != nil {
			t.Fatalf("simulateDay24(days=%d) error: %v", cp.days, err)
		}
		if len(got) != cp.want {
			t.Fatalf("after %d days: got %d black tiles, want %d", cp.days, len(got), cp.want)
		}
	}
}

func TestDay24Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single_tile_dies_immediately",
			input: "esew",
			want:  "0",
		},
		{
			name:  "zero_initial_black_tiles",
			input: "nwwswee\new\n",
			want:  "0",
		},
		{
			name:  "two_distant_tiles_die",
			input: "e\nwwww\n",
			want:  "0",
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

func TestDay24Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 24, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "invalid_char_x", input: "x"},
		{name: "truncated_n", input: "en"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := fn(ctx, "esew"); !errors.Is(err, context.Canceled) {
			t.Fatalf("got err=%v, want context.Canceled", err)
		}
	})
}

package y2017

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay16Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 16, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16DanceFiveProgramsExample(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "spin_three", input: "s3", want: "cdeab"},
		{name: "spin_one", input: "s1", want: "eabcd"},
		{name: "spin_and_exchange", input: "s1,x3/4", want: "eabdc"},
		{name: "full_sample", input: "s1,x3/4,pe/b", want: "baedc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			moves, err := parseDay16Moves(tc.input, 5)
			if err != nil {
				t.Fatalf("parseDay16Moves(%q) unexpected error: %v", tc.input, err)
			}
			got, err := danceDay16(context.Background(), 5, moves)
			if err != nil {
				t.Fatalf("danceDay16(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay16Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_moves_on_sixteen_programs",
			input: "s1,x3/4,pe/b\n",
			want:  "paedcbfghijklmno",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: "  s1 , x3/4 , pe/b \r\n",
			want:  "paedcbfghijklmno",
		},
		{
			name:  "identity_spin_zero",
			input: "s0",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "identity_spin_full",
			input: "s16",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "multi_digit_spin_and_exchange",
			input: "s10,x10/15,pa/p",
			want:  "ghijklmnoafbcdep",
		},
		{
			name:  "self_swaps",
			input: "x5/5,pa/a",
			want:  "abcdefghijklmnop",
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

func TestDay16Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_move", input: "z1"},
		{name: "trailing_comma", input: "s1,"},
		{name: "empty_move_segment", input: "s1,,x0/1"},
		{name: "negative_spin", input: "s-1"},
		{name: "out_of_range_spin", input: "s17"},
		{name: "non_numeric_spin", input: "sa"},
		{name: "exchange_missing_slash", input: "x1"},
		{name: "exchange_too_many_slashes", input: "x1/2/3"},
		{name: "exchange_negative_index", input: "x-1/2"},
		{name: "exchange_out_of_range_index", input: "x0/16"},
		{name: "exchange_non_numeric", input: "x0/a"},
		{name: "partner_missing_slash", input: "pa"},
		{name: "partner_too_many_slashes", input: "pa/b/c"},
		{name: "partner_multi_char_name", input: "pab/c"},
		{name: "partner_out_of_range_name", input: "pa/q"},
		{name: "partner_uppercase_name", input: "pA/b"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "s1,x3/4,pe/b\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay16Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 16, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay16DanceRepeatFiveProgramsExample(t *testing.T) {
	moves, err := parseDay16Moves("s1,x3/4,pe/b", 5)
	if err != nil {
		t.Fatalf("parseDay16Moves unexpected error: %v", err)
	}

	tests := []struct {
		rounds int
		want   string
	}{
		{rounds: 0, want: "abcde"},
		{rounds: 1, want: "baedc"},
		{rounds: 2, want: "ceadb"},
		{rounds: 3, want: "ecbda"},
		{rounds: 4, want: "abcde"},
		{rounds: 1_000_000_000, want: "abcde"},
	}

	for _, tc := range tests {
		got, err := danceDay16Repeat(context.Background(), 5, moves, tc.rounds)
		if err != nil {
			t.Fatalf("danceDay16Repeat(rounds=%d) unexpected error: %v", tc.rounds, err)
		}
		if got != tc.want {
			t.Fatalf("rounds=%d: got %q, want %q", tc.rounds, got, tc.want)
		}
	}
}

func simulateDay16Naive(n int, moves []day16Move, rounds int) string {
	line := make([]byte, n)
	for i := 0; i < n; i++ {
		line[i] = 'a' + byte(i)
	}
	buf := make([]byte, n)

	for r := 0; r < rounds; r++ {
		for _, mv := range moves {
			switch mv.kind {
			case day16Spin:
				if mv.a > 0 && mv.a < n {
					copy(buf[:mv.a], line[n-mv.a:])
					copy(buf[mv.a:], line[:n-mv.a])
					line, buf = buf, line
				}
			case day16Exchange:
				line[mv.a], line[mv.b] = line[mv.b], line[mv.a]
			case day16Partner:
				idxA := bytes.IndexByte(line, mv.progA)
				idxB := bytes.IndexByte(line, mv.progB)
				line[idxA], line[idxB] = line[idxB], line[idxA]
			}
		}
	}
	return string(line)
}

func TestDay16DanceRepeatMatchesDirectSimulation(t *testing.T) {
	cases := []struct {
		name  string
		n     int
		input string
	}{
		{
			name:  "five_programs_interleaved",
			n:     5,
			input: "pa/b,s1,x0/1,pb/c,x2/4,pc/d",
		},
		{
			name:  "sixteen_programs_interleaved",
			n:     16,
			input: "s10,x10/15,pa/p,pb/c,s3,x0/7,pc/d,x1/14,pd/a",
		},
	}

	roundsList := []int{0, 1, 2, 3, 5, 7, 12, 37, 100}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			moves, err := parseDay16Moves(tc.input, tc.n)
			if err != nil {
				t.Fatalf("parseDay16Moves unexpected error: %v", err)
			}
			for _, rounds := range roundsList {
				want := simulateDay16Naive(tc.n, moves, rounds)
				got, err := danceDay16Repeat(context.Background(), tc.n, moves, rounds)
				if err != nil {
					t.Fatalf("rounds=%d unexpected error: %v", rounds, err)
				}
				if got != want {
					t.Fatalf("rounds=%d: got %q, want %q", rounds, got, want)
				}
			}
		})
	}
}

func TestDay16Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample_moves_on_sixteen_programs",
			input: "s1,x3/4,pe/b\n",
			want:  "ghidjklmnopabcef",
		},
		{
			name:  "crlf_and_extra_whitespace",
			input: "  s1 , x3/4 , pe/b \r\n",
			want:  "ghidjklmnopabcef",
		},
		{
			name:  "identity_spin_zero",
			input: "s0",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "identity_spin_full",
			input: "s16",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "spin_one_period_divides_billion",
			input: "s1",
			want:  "abcdefghijklmnop",
		},
		{
			name:  "self_swaps",
			input: "x5/5,pa/a",
			want:  "abcdefghijklmnop",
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

func TestDay16Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n "},
		{name: "unknown_move", input: "z1"},
		{name: "trailing_comma", input: "s1,"},
		{name: "empty_move_segment", input: "s1,,x0/1"},
		{name: "negative_spin", input: "s-1"},
		{name: "out_of_range_spin", input: "s17"},
		{name: "non_numeric_spin", input: "sa"},
		{name: "exchange_missing_slash", input: "x1"},
		{name: "exchange_too_many_slashes", input: "x1/2/3"},
		{name: "exchange_negative_index", input: "x-1/2"},
		{name: "exchange_out_of_range_index", input: "x0/16"},
		{name: "exchange_non_numeric", input: "x0/a"},
		{name: "partner_missing_slash", input: "pa"},
		{name: "partner_too_many_slashes", input: "pa/b/c"},
		{name: "partner_multi_char_name", input: "pab/c"},
		{name: "partner_out_of_range_name", input: "pa/q"},
		{name: "partner_uppercase_name", input: "pA/b"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay16Part2NegativeRounds(t *testing.T) {
	moves, err := parseDay16Moves("s1", day16ProgramCount)
	if err != nil {
		t.Fatalf("parseDay16Moves unexpected error: %v", err)
	}
	if got, err := danceDay16Repeat(context.Background(), day16ProgramCount, moves, -1); err == nil {
		t.Fatalf("expected error for negative rounds, got %q", got)
	}
}

func TestDay16Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 16, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "s1,x3/4,pe/b\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

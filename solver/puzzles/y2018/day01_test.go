package y2018

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay01Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 1, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "newline_example_1", input: "+1\n-2\n+3\n+1\n", want: "3"},
		{name: "newline_example_2", input: "+1\n+1\n+1\n", want: "3"},
		{name: "newline_example_3", input: "+1\n+1\n-2\n", want: "0"},
		{name: "newline_example_4", input: "-1\n-2\n-3\n", want: "-6"},
		{name: "comma_example_1", input: "+1, -2, +3, +1", want: "3"},
		{name: "comma_example_2", input: "+1, +1, +1", want: "3"},
		{name: "comma_example_3", input: "+1, +1, -2", want: "0"},
		{name: "comma_example_4", input: "-1, -2, -3", want: "-6"},
		{name: "single_positive", input: "+7", want: "7"},
		{name: "single_negative", input: "-4", want: "-4"},
		{name: "single_zero", input: "0", want: "0"},
		{name: "unsigned_int", input: "10\n-3\n", want: "7"},
		{name: "blank_lines_and_crlf", input: "  +1\r\n\r\n-2\t+3\n+1  ", want: "3"},
		{name: "large_int64", input: "+10000000000\n-5000000000\n", want: "5000000000"},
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

func TestDay01Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "commas_and_spaces_only", input: ", , "},
		{name: "non_numeric_token", input: "+1\nabc\n"},
		{name: "bare_plus", input: "+"},
		{name: "bare_minus", input: "-"},
		{name: "double_minus", input: "--1"},
		{name: "double_plus", input: "++1"},
		{name: "decimal", input: "+1.5"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "+1\n-2\n+3\n+1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay01Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 1, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay01Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "newline_example_1", input: "+1\n-2\n+3\n+1\n", want: "2"},
		{name: "newline_example_2", input: "+1\n-1\n", want: "0"},
		{name: "newline_example_3", input: "+3\n+3\n+4\n-2\n-4\n", want: "10"},
		{name: "newline_example_4", input: "-6\n+3\n+8\n+5\n-6\n", want: "5"},
		{name: "newline_example_5", input: "+7\n+7\n-2\n-7\n-4\n", want: "14"},
		{name: "comma_example_1", input: "+1, -2, +3, +1", want: "2"},
		{name: "comma_example_2", input: "+1, -1", want: "0"},
		{name: "comma_example_3", input: "+3, +3, +4, -2, -4", want: "10"},
		{name: "comma_example_4", input: "-6, +3, +8, +5, -6", want: "5"},
		{name: "comma_example_5", input: "+7, +7, -2, -7, -4", want: "14"},
		{name: "negative_cycle_sum_1", input: "-1, +2, -3, -1", want: "-2"},
		{name: "negative_cycle_sum_2", input: "+2, -3", want: "0"},
		{name: "single_zero", input: "0", want: "0"},
		{name: "duplicate_first_pass", input: "+5\n-2\n+2\n+10\n", want: "5"},
		{name: "large_gap_high_wrap", input: "+1000000000\n-999999999\n", want: "1000000000"},
		{name: "blank_lines_and_crlf", input: "  +1\r\n\r\n-2\t+3\n+1  ", want: "2"},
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

func bruteForceDay01Part2(changes []int64, maxSteps int) (int64, bool) {
	seen := map[int64]struct{}{0: {}}
	var freq int64
	for step := 0; step < maxSteps; step++ {
		freq += changes[step%len(changes)]
		if _, ok := seen[freq]; ok {
			return freq, true
		}
		seen[freq] = struct{}{}
	}
	return 0, false
}

func TestDay01Part2MatchesBruteForce(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 2) to be registered")
	}

	cases := [][]int64{
		{1, -2, 3, 1},
		{1, -1},
		{3, 3, 4, -2, -4},
		{-6, 3, 8, 5, -6},
		{7, 7, -2, -7, -4},
		{0},
		{5, -5, 1},
		{2, 2, -3},
		{-2, -2, 3},
		{4, 1, -2, 1},   // positive sum, multiple tie candidates on k=1
		{-4, -1, 2, -1}, // negative sum, multiple tie candidates on k=1
		{3, 3, -5},
		{-3, -3, 5},
		{10, -3, -3, -3},
		{-10, 3, 3, 3},
	}

	for idx, changes := range cases {
		var parts []string
		for _, c := range changes {
			parts = append(parts, strconv.FormatInt(c, 10))
		}
		input := strings.Join(parts, "\n")

		wantVal, ok := bruteForceDay01Part2(changes, 10000)
		if !ok {
			t.Fatalf("case %d (%v): brute force did not find repeat", idx, changes)
		}

		got, err := fn(context.Background(), input)
		if err != nil {
			t.Fatalf("case %d (%v): unexpected error: %v", idx, changes, err)
		}
		if got != strconv.FormatInt(wantVal, 10) {
			t.Fatalf("case %d (%v): got %q, want %d", idx, changes, got, wantVal)
		}
	}
}

func TestDay01Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t "},
		{name: "commas_and_spaces_only", input: ", , "},
		{name: "non_numeric_token", input: "+1\nabc\n"},
		{name: "bare_plus", input: "+"},
		{name: "bare_minus", input: "-"},
		{name: "double_minus", input: "--1"},
		{name: "double_plus", input: "++1"},
		{name: "decimal", input: "+1.5"},
		{name: "no_repeat_single_positive", input: "+1"},
		{name: "no_repeat_single_negative", input: "-5"},
		{name: "no_repeat_two_positives", input: "+2\n+2\n"},
		{name: "no_repeat_disjoint_residues", input: "+1\n+2\n"},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay01Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 1, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "+1\n-2\n+3\n+1\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

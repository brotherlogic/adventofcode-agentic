package y2018

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day12SpecExample = `initial state: #..#.#..##......###...###

...## => #
..#.. => #
.#... => #
.#.#. => #
.#.## => #
.##.. => #
.#### => #
#.#.# => #
#.### => #
##.#. => #
##.## => #
###.. => #
###.# => #
####. => #`

func TestDay12Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 12, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func plantPositions(offset int64, plants []bool) []int64 {
	var pos []int64
	for i, hasPlant := range plants {
		if hasPlant {
			pos = append(pos, offset+int64(i))
		}
	}
	return pos
}

func TestDay12StepAndGenerations(t *testing.T) {
	parsed, err := parseDay12Input(day12SpecExample)
	if err != nil {
		t.Fatalf("parseDay12Input failed: %v", err)
	}

	offset, plants := parsed.offset, parsed.plants
	offset, plants = stepDay12(offset, plants, &parsed.rules)

	wantGen1 := []int64{0, 4, 9, 15, 18, 21, 24}
	gotGen1 := plantPositions(offset, plants)
	if !slices.Equal(gotGen1, wantGen1) {
		t.Fatalf("gen 1 plant positions = %v, want %v", gotGen1, wantGen1)
	}

	for gen := 2; gen <= 20; gen++ {
		offset, plants = stepDay12(offset, plants, &parsed.rules)
	}

	if offset != -2 {
		t.Fatalf("gen 20 leftmost pot = %d, want -2", offset)
	}
	rightmost := offset + int64(len(plants)-1)
	if rightmost != 34 {
		t.Fatalf("gen 20 rightmost pot = %d, want 34", rightmost)
	}
	if sum := sumDay12Plants(offset, plants); sum != 325 {
		t.Fatalf("gen 20 sum = %d, want 325", sum)
	}
}

func bruteForceDay12(initial string, rules map[string]bool, generations int) int64 {
	pots := make(map[int64]bool)
	for i, ch := range initial {
		if ch == '#' {
			pots[int64(i)] = true
		}
	}

	for gen := 0; gen < generations; gen++ {
		if len(pots) == 0 {
			break
		}
		var minPot, maxPot int64
		first := true
		for p := range pots {
			if first || p < minPot {
				minPot = p
			}
			if first || p > maxPot {
				maxPot = p
			}
			first = false
		}

		next := make(map[int64]bool)
		var buf [5]byte
		for p := minPot - 2; p <= maxPot+2; p++ {
			for d := int64(-2); d <= 2; d++ {
				if pots[p+d] {
					buf[d+2] = '#'
				} else {
					buf[d+2] = '.'
				}
			}
			if rules[string(buf[:])] {
				next[p] = true
			}
		}
		pots = next
	}

	var sum int64
	for p := range pots {
		sum += p
	}
	return sum
}

func withAllExplicitRules(input string) string {
	lines := strings.Split(input, "\n")
	ruleMap := make(map[string]bool)
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		parts := strings.Split(trimmed, "=>")
		ruleMap[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1]) == "#"
	}

	var b strings.Builder
	b.WriteString(lines[0])
	b.WriteString("\r\n\r\n")
	for mask := 0; mask < 32; mask++ {
		var pat [5]byte
		for bit := 0; bit < 5; bit++ {
			if mask&(1<<(4-bit)) != 0 {
				pat[bit] = '#'
			} else {
				pat[bit] = '.'
			}
		}
		pStr := string(pat[:])
		out := "."
		if ruleMap[pStr] {
			out = "#"
		}
		b.WriteString(fmt.Sprintf("%s => %s\r\n", pStr, out))
	}
	return b.String()
}

func TestDay12Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day12SpecExample,
			want:  "325",
		},
		{
			name:  "spec_example_crlf_and_all_32_rules",
			input: withAllExplicitRules(day12SpecExample),
			want:  "325",
		},
		{
			name: "extinction",
			input: "initial state: #..#.#\n\n" +
				"..#.. => .\n" +
				".#... => .\n",
			want: "0",
		},
		{
			name: "leftward_shift_negative_sum",
			input: "initial state: #\n\n" +
				"....# => #\n",
			want: "-40",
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

	t.Run("matches_bruteforce_synthetic_cases", func(t *testing.T) {
		cases := []struct {
			initial string
			rules   []string
		}{
			{
				initial: "..##.#...##.",
				rules:   []string{"....#", "..#..", ".#.#.", "###..", "##..#"},
			},
			{
				initial: "#...#..###",
				rules:   []string{"#....", ".##..", "..###", "#.#.#", "##.##"},
			},
		}

		for idx, c := range cases {
			ruleMap := make(map[string]bool)
			var sb strings.Builder
			sb.WriteString("initial state: ")
			sb.WriteString(c.initial)
			sb.WriteString("\n\n")
			for _, r := range c.rules {
				ruleMap[r] = true
				sb.WriteString(r)
				sb.WriteString(" => #\n")
			}

			got, err := fn(context.Background(), sb.String())
			if err != nil {
				t.Fatalf("case %d unexpected error: %v", idx, err)
			}
			want := fmt.Sprintf("%d", bruteForceDay12(c.initial, ruleMap, 20))
			if got != want {
				t.Fatalf("case %d got %q, want %q", idx, got, want)
			}
		}
	})
}

func TestDay12Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 1) to be registered")
	}

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_initial_state_prefix", input: "#..#\n\n..#.. => #\n"},
		{name: "empty_initial_state", input: "initial state:\n\n..#.. => #\n"},
		{name: "invalid_char_in_initial_state", input: "initial state: #.?#\n\n..#.. => #\n"},
		{name: "no_rules", input: "initial state: #..#\n"},
		{name: "malformed_rule_missing_arrow", input: "initial state: #..#\n\n..#.. #\n"},
		{name: "malformed_rule_extra_arrow", input: "initial state: #..#\n\n..#.. => # => .\n"},
		{name: "malformed_rule_short_pattern", input: "initial state: #..#\n\n..#. => #\n"},
		{name: "malformed_rule_long_pattern", input: "initial state: #..#\n\n..#... => #\n"},
		{name: "malformed_rule_invalid_pattern_char", input: "initial state: #..#\n\n..x.. => #\n"},
		{name: "malformed_rule_invalid_output", input: "initial state: #..#\n\n..#.. => x\n"},
		{name: "conflicting_duplicate_rules", input: "initial state: #..#\n\n..#.. => #\n..#.. => .\n"},
		{name: "unbounded_empty_growth", input: "initial state: #..#\n\n..... => #\n"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, day12SpecExample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func TestDay12Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2018, Day: 12, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay12Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_example",
			input: day12SpecExample,
			want:  "999999999374",
		},
		{
			name:  "spec_example_crlf_and_all_32_rules",
			input: withAllExplicitRules(day12SpecExample),
			want:  "999999999374",
		},
		{
			name: "extinction",
			input: "initial state: #..#.#\n\n" +
				"..#.. => .\n" +
				".#... => .\n",
			want: "0",
		},
		{
			name: "leftward_shift_negative_sum",
			input: "initial state: #\n\n" +
				"....# => #\n",
			want: "-100000000000",
		},
		{
			name: "stationary_still_life",
			input: "initial state: ..#\n\n" +
				"..#.. => #\n",
			want: "2",
		},
		{
			name: "period_2_oscillator_with_drift",
			input: "initial state: #\n\n" +
				"..#.. => #\n" +
				".#... => #\n" +
				".##.. => #\n",
			want: "25000000000",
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

	t.Run("period_2_oscillator_odd_and_even_generations", func(t *testing.T) {
		oscInput := "initial state: #\n\n" +
			"..#.. => #\n" +
			".#... => #\n" +
			".##.. => #\n"
		oscRules := map[string]bool{
			"..#..": true,
			".#...": true,
			".##..": true,
		}

		genCases := []struct {
			generations int64
			want        string
		}{
			{generations: 0, want: "0"},
			{generations: 5, want: "5"},
			{generations: 6, want: "3"},
			{generations: 101, want: "101"},
			{generations: 102, want: "51"},
		}

		for _, gc := range genCases {
			got, err := solveDay12ForGenerations(context.Background(), oscInput, gc.generations)
			if err != nil {
				t.Fatalf("generations %d unexpected error: %v", gc.generations, err)
			}
			if got != gc.want {
				t.Fatalf("generations %d got %q, want %q", gc.generations, got, gc.want)
			}
			bfWant := fmt.Sprintf("%d", bruteForceDay12("#", oscRules, int(gc.generations)))
			if got != bfWant {
				t.Fatalf("generations %d got %q, bruteForce want %q", gc.generations, got, bfWant)
			}
		}
	})

	t.Run("matches_bruteforce_small_generations", func(t *testing.T) {
		ruleMap := map[string]bool{
			"...##": true,
			"..#..": true,
			".#...": true,
			".#.#.": true,
			".#.##": true,
			".##..": true,
			".####": true,
			"#.#.#": true,
			"#.###": true,
			"##.#.": true,
			"##.##": true,
			"###..": true,
			"###.#": true,
			"####.": true,
		}
		const initial = "#..#.#..##......###...###"

		for _, gens := range []int{5, 6, 20, 100} {
			got, err := solveDay12ForGenerations(context.Background(), day12SpecExample, int64(gens))
			if err != nil {
				t.Fatalf("generations %d unexpected error: %v", gens, err)
			}
			want := fmt.Sprintf("%d", bruteForceDay12(initial, ruleMap, gens))
			if got != want {
				t.Fatalf("generations %d got %q, want %q", gens, got, want)
			}
		}
	})
}

func TestDay12Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2018, 12, 2) to be registered")
	}

	errorCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\n"},
		{name: "missing_initial_state_prefix", input: "#..#\n\n..#.. => #\n"},
		{name: "empty_initial_state", input: "initial state:\n\n..#.. => #\n"},
		{name: "invalid_char_in_initial_state", input: "initial state: #.?#\n\n..#.. => #\n"},
		{name: "no_rules", input: "initial state: #..#\n"},
		{name: "malformed_rule_missing_arrow", input: "initial state: #..#\n\n..#.. #\n"},
		{name: "malformed_rule_extra_arrow", input: "initial state: #..#\n\n..#.. => # => .\n"},
		{name: "malformed_rule_short_pattern", input: "initial state: #..#\n\n..#. => #\n"},
		{name: "malformed_rule_long_pattern", input: "initial state: #..#\n\n..#... => #\n"},
		{name: "malformed_rule_invalid_pattern_char", input: "initial state: #..#\n\n..x.. => #\n"},
		{name: "malformed_rule_invalid_output", input: "initial state: #..#\n\n..#.. => x\n"},
		{name: "conflicting_duplicate_rules", input: "initial state: #..#\n\n..#.. => #\n..#.. => .\n"},
		{name: "unbounded_empty_growth", input: "initial state: #..#\n\n..... => #\n"},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("negative_generations", func(t *testing.T) {
		if _, err := solveDay12ForGenerations(context.Background(), day12SpecExample, -1); err == nil {
			t.Fatalf("expected error for negative generations, got nil")
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := fn(ctx, day12SpecExample)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

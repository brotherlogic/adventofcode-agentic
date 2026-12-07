package y2015

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day19SampleRules = "" +
	"H => HO\n" +
	"H => OH\n" +
	"O => HH\n"

const day19Part2SampleRules = "" +
	"e => H\n" +
	"e => O\n" +
	day19SampleRules

func TestDay19Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 19, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_hoh",
			input: day19SampleRules + "\nHOH\n",
			want:  "4",
		},
		{
			name:  "spec_hohoho",
			input: day19SampleRules + "\nHOHOHO\n",
			want:  "7",
		},
		{
			name:  "spec_h2o_ignores_surrounding",
			input: "H => OO\n\nH2O\n",
			want:  "1",
		},
		{
			name:  "overlapping_matches",
			input: "AA => B\n\nAAA\n",
			want:  "2",
		},
		{
			name:  "multi_char_symbols",
			input: "Ca => CaCa\nCa => PB\n\nCaCa\n",
			want:  "3",
		},
		{
			name:  "duplicate_rules_deduplicated",
			input: "H => HO\nH => HO\nO => HH\n\nHOH\n",
			want:  "3",
		},
		{
			name:  "no_matching_rules",
			input: "X => Y\n\nHOH\n",
			want:  "0",
		},
		{
			name:  "crlf_and_extra_blank_lines",
			input: "\r\n  H => HO  \r\n\r\nH => OH\t\r\nO => HH\r\n\r\n  HOH  \r\n\r\n",
			want:  "4",
		},
		{
			name:  "no_blank_line_between_rules_and_molecule",
			input: day19SampleRules + "HOH\n",
			want:  "4",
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

func TestDay19Part1Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_molecule", input: "H => HO\nO => HH\n"},
		{name: "missing_rules", input: "HOH\n"},
		{name: "multiple_molecules", input: "H => HO\n\nHOH\nHOHO\n"},
		{name: "rule_after_molecule", input: "H => HO\n\nHOH\nO => HH\n"},
		{name: "empty_lhs", input: " => HO\n\nHOH\n"},
		{name: "empty_rhs", input: "H => \n\nHOH\n"},
		{name: "multiple_arrows", input: "H => HO => OH\n\nHOH\n"},
		{name: "whitespace_in_lhs", input: "H X => HO\n\nHOH\n"},
		{name: "whitespace_in_rhs", input: "H => H O\n\nHOH\n"},
		{name: "whitespace_in_molecule", input: "H => HO\n\nH OH\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay19Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day19SampleRules+"\nHOH\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay19Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2015, Day: 19, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay19Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_hoh",
			input: day19Part2SampleRules + "\nHOH\n",
			want:  "3",
		},
		{
			name:  "spec_hohoho",
			input: day19Part2SampleRules + "\nHOHOHO\n",
			want:  "6",
		},
		{
			name:  "already_electron",
			input: day19Part2SampleRules + "\ne\n",
			want:  "0",
		},
		{
			name:  "single_step_from_e",
			input: "e => H\nH => HO\n\nH\n",
			want:  "1",
		},
		{
			name:  "chained_unary_rules",
			input: "e => A\nA => B\nB => C\n\nC\n",
			want:  "3",
		},
		{
			name:  "unary_cycle_and_shortest_path",
			input: "e => A\nA => B\nB => A\nA => CD\nB => CD\n\nCD\n",
			want:  "2",
		},
		{
			name: "multi_token_rn_ar_y_grammar",
			input: "" +
				"e => AaBb\n" +
				"e => EeBb\n" +
				"Aa => AaRnCcYDdAr\n" +
				"Ee => EeRnCcYDdAr\n" +
				"Aa => Ee\n" +
				"Cc => EeFf\n" +
				"Dd => Gg\n\n" +
				"EeRnEeFfYGgArBb\n",
			want: "4",
		},
		{
			name:  "non_cfg_fallback_digits",
			input: "e => H2\nH2 => H2O\n\nH2O\n",
			want:  "2",
		},
		{
			name:  "non_cfg_fallback_multitoken_lhs",
			input: "e => AA\nAA => BBB\nBB => C\n\nCB\n",
			want:  "3",
		},
		{
			name:  "duplicate_rules_and_crlf",
			input: "\r\n  e => H  \r\ne => H\r\ne => O\r\nH => HO\r\nH => OH\r\nO => HH\r\n\r\n  HOH  \r\n\r\n",
			want:  "3",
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

	t.Run("large_synthetic_aoc_shaped_molecule", func(t *testing.T) {
		type ruleDef struct {
			from string
			to   []string
		}
		rules := []ruleDef{
			{from: "e", to: []string{"Ca", "Ti"}},
			{from: "Ca", to: []string{"Ca", "Si"}},
			{from: "Ca", to: []string{"Si", "Rn", "Mg", "Ar"}},
			{from: "Ti", to: []string{"Ti", "Rn", "Ca", "Y", "Al", "Ar"}},
			{from: "Si", to: []string{"Si", "Rn", "Ca", "Y", "Mg", "Y", "Al", "Ar"}},
			{from: "Mg", to: []string{"Mg", "Al"}},
			{from: "Al", to: []string{"Th", "Pb"}},
			{from: "Th", to: []string{"Th", "Ca"}},
			{from: "Pb", to: []string{"Pb", "Fe"}},
			{from: "Fe", to: []string{"Fe", "Ca"}},
		}

		tokens := []string{"e"}
		steps := 0
		for len(tokens) < 260 {
			var candidates []struct {
				pos int
				to  []string
			}
			for pos, tok := range tokens {
				for _, r := range rules {
					if tok == r.from {
						candidates = append(candidates, struct {
							pos int
							to  []string
						}{pos: pos, to: r.to})
					}
				}
			}
			pick := candidates[(steps*7+3)%len(candidates)]
			next := make([]string, 0, len(tokens)+len(pick.to)-1)
			next = append(next, tokens[:pick.pos]...)
			next = append(next, pick.to...)
			next = append(next, tokens[pick.pos+1:]...)
			tokens = next
			steps++
		}

		rnCount, arCount, yCount := 0, 0, 0
		for _, tok := range tokens {
			switch tok {
			case "Rn":
				rnCount++
			case "Ar":
				arCount++
			case "Y":
				yCount++
			}
		}
		if formulaSteps := len(tokens) - rnCount - arCount - 2*yCount - 1; formulaSteps != steps {
			t.Fatalf("synthetic generator invariant mismatch: formula=%d, steps=%d", formulaSteps, steps)
		}

		var sb strings.Builder
		for _, r := range rules {
			sb.WriteString(r.from)
			sb.WriteString(" => ")
			for _, tok := range r.to {
				sb.WriteString(tok)
			}
			sb.WriteByte('\n')
		}
		sb.WriteByte('\n')
		for _, tok := range tokens {
			sb.WriteString(tok)
		}
		sb.WriteByte('\n')

		got, err := fn(context.Background(), sb.String())
		if err != nil {
			t.Fatalf("unexpected error on large synthetic molecule: %v", err)
		}
		want := strconv.Itoa(steps)
		if got != want {
			t.Fatalf("got %q, want %q (tokens=%d)", got, want, len(tokens))
		}
	})
}

func TestDay19Part2Errors(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty_input", input: ""},
		{name: "whitespace_only", input: "  \n\t\r\n"},
		{name: "missing_molecule", input: "e => H\nH => HO\n"},
		{name: "missing_rules", input: "HOH\n"},
		{name: "multiple_molecules", input: "e => H\n\nHOH\nHOHO\n"},
		{name: "rule_after_molecule", input: "e => H\n\nHOH\nO => HH\n"},
		{name: "empty_lhs", input: " => HO\n\nHOH\n"},
		{name: "empty_rhs", input: "e => \n\nHOH\n"},
		{name: "multiple_arrows", input: "e => HO => OH\n\nHOH\n"},
		{name: "whitespace_in_lhs", input: "H X => HO\n\nHOH\n"},
		{name: "whitespace_in_rhs", input: "e => H O\n\nHOH\n"},
		{name: "whitespace_in_molecule", input: "e => H\n\nH OH\n"},
		{name: "unreachable_molecule", input: "e => H\nH => HH\n\nO\n"},
		{name: "missing_e_rule", input: "H => HO\n\nHOH\n"},
		{name: "unreachable_non_cfg_fallback", input: "e => H2\nH2 => H2H2\n\nH3\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay19Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2015, 19, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fn(ctx, day19Part2SampleRules+"\nHOH\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

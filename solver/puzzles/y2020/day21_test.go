package y2020

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay21Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 21, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay21Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "mxmxvkd kfcds sqjhc nhms (contains dairy, fish)\n" +
				"trh fvjkl sbzzf mxmxvkd (contains dairy)\n" +
				"sqjhc fvjkl (contains soy)\n" +
				"sqjhc mxmxvkd sbzzf (contains fish)\n",
			want: "5",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  mxmxvkd   kfcds sqjhc nhms (contains dairy, fish)  \r\n\r\n" +
				"\ttrh fvjkl sbzzf mxmxvkd (contains dairy)\r\n" +
				"sqjhc fvjkl (contains soy)\r\n" +
				"  sqjhc mxmxvkd sbzzf (contains fish)  \r\n\r\n",
			want: "5",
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

func TestDay21Part1EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "food_without_contains_clause",
			input: "a b (contains x)\n" +
				"b c\n" +
				"a c (contains x)\n",
			want: "4",
		},
		{
			name: "single_allergen_narrowing_across_foods",
			input: "alpha beta gamma (contains nuts)\n" +
				"beta delta (contains nuts)\n" +
				"gamma delta\n",
			want: "5",
		},
		{
			name: "all_ingredients_possible_allergen_carriers",
			input: "a b (contains x)\n" +
				"b c (contains y)\n",
			want: "0",
		},
		{
			name: "duplicate_ingredient_on_same_line",
			input: "a b b (contains x)\n" +
				"a c (contains x)\n",
			want: "3",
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

func TestDay21Part1InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 1) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_ingredients", input: "(contains dairy)"},
		{name: "unclosed_paren", input: "a b (contains dairy"},
		{name: "stray_close_paren", input: "a b contains dairy)"},
		{name: "wrong_clause_prefix", input: "a b (has dairy)"},
		{name: "empty_allergen_list", input: "a b (contains )"},
		{name: "trailing_comma_in_allergens", input: "a b (contains dairy, )"},
		{name: "leading_comma_in_allergens", input: "a b (contains , dairy)"},
		{name: "extra_text_after_paren", input: "a b (contains dairy) extra"},
		{name: "nested_parens", input: "a b ((contains dairy))"},
		{name: "allergen_with_space", input: "a b (contains dairy fish)"},
		{
			name: "contradictory_allergen_intersection",
			input: "a b (contains x)\n" +
				"c d (contains x)\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay21Part1CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mxmxvkd kfcds (contains dairy)")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay21Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2020, Day: 21, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay21Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample",
			input: "mxmxvkd kfcds sqjhc nhms (contains dairy, fish)\n" +
				"trh fvjkl sbzzf mxmxvkd (contains dairy)\n" +
				"sqjhc fvjkl (contains soy)\n" +
				"sqjhc mxmxvkd sbzzf (contains fish)\n",
			want: "mxmxvkd,sqjhc,fvjkl",
		},
		{
			name: "crlf_blank_lines_and_whitespace",
			input: "\r\n  mxmxvkd   kfcds sqjhc nhms (contains dairy, fish)  \r\n\r\n" +
				"\ttrh fvjkl sbzzf mxmxvkd (contains dairy)\r\n" +
				"sqjhc fvjkl (contains soy)\r\n" +
				"  sqjhc mxmxvkd sbzzf (contains fish)  \r\n\r\n",
			want: "mxmxvkd,sqjhc,fvjkl",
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

func TestDay21Part2EdgeCases(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "single_allergen",
			input: "a b (contains zeta)\n" +
				"b c (contains zeta)\n",
			want: "b",
		},
		{
			name: "multi_step_elimination_and_sorting",
			input: "ing1 ing2 ing3 (contains beta)\n" +
				"ing1 ing2 (contains alpha)\n" +
				"ing2 (contains gamma)\n" +
				"extra other\n",
			want: "ing1,ing3,ing2",
		},
		{
			name: "duplicate_allergen_and_ingredient_on_same_line",
			input: "a b b (contains x, x)\n" +
				"a c (contains x)\n",
			want: "a",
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

func TestDay21Part2InvalidInputs(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 2) to be registered")
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \n\t\r\n"},
		{name: "missing_ingredients", input: "(contains dairy)"},
		{name: "unclosed_paren", input: "a b (contains dairy"},
		{name: "wrong_clause_prefix", input: "a b (has dairy)"},
		{
			name: "no_allergens",
			input: "a b\n" +
				"c d\n",
		},
		{
			name: "contradictory_allergen_intersection",
			input: "a b (contains x)\n" +
				"c d (contains x)\n",
		},
		{
			name: "conflicting_singletons",
			input: "a (contains x)\n" +
				"a (contains y)\n",
		},
		{
			name:  "ambiguous_mapping",
			input: "a b (contains x, y)\n",
		},
		{
			name: "overconstrained_no_matching",
			input: "a b (contains x)\n" +
				"a b (contains y)\n" +
				"a b (contains z)\n",
		},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := fn(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got %q", tc.input, got)
			}
		})
	}
}

func TestDay21Part2CanceledContext(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2020, 21, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "mxmxvkd kfcds (contains dairy)")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

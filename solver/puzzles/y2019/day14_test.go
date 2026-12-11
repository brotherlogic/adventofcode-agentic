package y2019

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestSolveDay14Part1Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "example1_31",
			input: strings.Join([]string{
				"10 ORE => 10 A",
				"1 ORE => 1 B",
				"7 A, 1 B => 1 C",
				"7 A, 1 C => 1 D",
				"7 A, 1 D => 1 E",
				"7 A, 1 E => 1 FUEL",
			}, "\n"),
			want: "31",
		},
		{
			name: "example2_165",
			input: strings.Join([]string{
				"9 ORE => 2 A",
				"8 ORE => 3 B",
				"7 ORE => 5 C",
				"3 A, 4 B => 1 AB",
				"5 B, 7 C => 1 BC",
				"4 C, 1 A => 1 CA",
				"2 AB, 3 BC, 4 CA => 1 FUEL",
			}, "\n"),
			want: "165",
		},
		{
			name: "example3_13312",
			input: strings.Join([]string{
				"157 ORE => 5 NZVS",
				"165 ORE => 6 DCFZ",
				"44 XJWVT, 5 KHKGT, 1 QDVJ, 29 NZVS, 9 GPVTF, 48 HKGWZ => 1 FUEL",
				"12 HKGWZ, 1 GPVTF, 8 PSHF => 9 QDVJ",
				"179 ORE => 7 PSHF",
				"177 ORE => 5 HKGWZ",
				"7 DCFZ, 7 PSHF => 2 XJWVT",
				"165 ORE => 2 GPVTF",
				"3 DCFZ, 7 NZVS, 5 HKGWZ, 10 PSHF => 8 KHKGT",
			}, "\n"),
			want: "13312",
		},
		{
			name: "example4_180697",
			input: strings.Join([]string{
				"2 VPVL, 7 FWMGM, 2 CXFTF, 11 MNCFX => 1 STKFG",
				"17 NVRVD, 3 JNWZP => 8 VPVL",
				"53 STKFG, 6 MNCFX, 46 VJHF, 81 HVMC, 68 CXFTF, 25 GNMV => 1 FUEL",
				"22 VJHF, 37 MNCFX => 5 FWMGM",
				"139 ORE => 4 NVRVD",
				"144 ORE => 7 JNWZP",
				"5 MNCFX, 7 RFSQX, 2 FWMGM, 2 VPVL, 19 CXFTF => 3 HVMC",
				"5 VJHF, 7 MNCFX, 9 VPVL, 37 CXFTF => 6 GNMV",
				"145 ORE => 6 MNCFX",
				"1 NVRVD => 8 CXFTF",
				"1 VJHF, 6 MNCFX => 4 RFSQX",
				"176 ORE => 6 VJHF",
			}, "\n"),
			want: "180697",
		},
		{
			name: "example5_2210736",
			input: strings.Join([]string{
				"171 ORE => 8 CNZTR",
				"7 ZLQW, 3 BMBT, 9 XCVML, 26 XMNCP, 1 WPTQ, 2 MZWV, 1 RJRHP => 4 PLWSL",
				"114 ORE => 4 BHXH",
				"14 VRPVC => 6 BMBT",
				"6 BHXH, 18 KTJDG, 12 WPTQ, 7 PLWSL, 31 FHTLT, 37 ZDVW => 1 FUEL",
				"6 WPTQ, 2 BMBT, 8 ZLQW, 18 KTJDG, 1 XMNCP, 6 MZWV, 1 RJRHP => 6 FHTLT",
				"15 XDBXC, 2 LTCX, 1 VRPVC => 6 ZLQW",
				"13 WPTQ, 10 LTCX, 3 RJRHP, 14 XMNCP, 2 MZWV, 1 ZLQW => 1 ZDVW",
				"5 BMBT => 4 WPTQ",
				"189 ORE => 9 KTJDG",
				"1 MZWV, 17 XDBXC, 3 XCVML => 2 XMNCP",
				"12 VRPVC, 27 CNZTR => 2 XDBXC",
				"15 KTJDG, 12 BHXH => 5 XCVML",
				"3 BHXH, 2 VRPVC => 7 MZWV",
				"121 ORE => 7 VRPVC",
				"7 XCVML => 6 RJRHP",
				"5 BHXH, 4 VRPVC => 5 LTCX",
			}, "\n"),
			want: "2210736",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part1 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay14Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "direct_one_fuel",
			input: "5 ORE => 1 FUEL\n",
			want:  "5",
		},
		{
			name:  "direct_excess_fuel",
			input: "5 ORE => 2 FUEL\n",
			want:  "5",
		},
		{
			name: "crlf_and_blank_lines",
			input: "10 ORE => 10 A\r\n\r\n" +
				"1 ORE => 1 B\r\n" +
				"7 A, 1 B => 1 C\r\n\r\n" +
				"7 A, 1 C => 1 D\r\n" +
				"7 A, 1 D => 1 E\r\n" +
				"7 A, 1 E => 1 FUEL\r\n\r\n",
			want: "31",
		},
		{
			name: "unused_unreachable_reactions_ignored",
			input: strings.Join([]string{
				"10 ORE => 10 A",
				"3 UNUSED => 1 DEAD",
				"5 DEAD => 1 ALSO_DEAD",
				"2 A => 1 FUEL",
			}, "\n"),
			want: "10",
		},
		{
			name: "diamond_dag_surplus_reuse",
			// FUEL needs 1 B and 1 C.
			// B needs 3 A; C needs 3 A.
			// Total A needed is 6, produced in batches of 4 -> 2 runs -> 8 A -> 2*5 = 10 ORE.
			// Without pooling A across branches, B would request 4 A (5 ORE) and C would request 4 A (5 ORE)
			// (which happens to be 10 here), so make batches of 5 A costing 7 ORE:
			// Pooled: 6 A -> 2 runs -> 14 ORE.
			// Non-pooled: 3 A -> 1 run (7 ORE) + 3 A -> 1 run (7 ORE) = 14 ORE;
			// Instead use 2 A + 2 A = 4 A in batches of 5 A:
			// Pooled: 4 A -> 1 run -> 7 ORE.
			// Non-pooled: 2 A -> 1 run (7 ORE) + 2 A -> 1 run (7 ORE) = 14 ORE!
			input: strings.Join([]string{
				"7 ORE => 5 A",
				"2 A => 1 B",
				"2 A => 1 C",
				"1 B, 1 C => 1 FUEL",
			}, "\n"),
			want: "7",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part1 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay14Part1Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_arrow", input: "1 ORE 1 FUEL"},
		{name: "multiple_arrows", input: "1 ORE => 1 A => 1 FUEL"},
		{name: "invalid_qty", input: "abc ORE => 1 FUEL"},
		{name: "zero_input_qty", input: "0 ORE => 1 FUEL"},
		{name: "negative_input_qty", input: "-2 ORE => 1 FUEL"},
		{name: "zero_output_qty", input: "1 ORE => 0 FUEL"},
		{name: "negative_output_qty", input: "1 ORE => -1 FUEL"},
		{name: "missing_chemical_name", input: "1 => 1 FUEL"},
		{name: "extra_tokens_in_chemical", input: "1 ORE EXTRA => 1 FUEL"},
		{name: "empty_input_list", input: " => 1 FUEL"},
		{name: "empty_input_item", input: "1 ORE, => 1 FUEL"},
		{name: "duplicate_output_chemical", input: "1 ORE => 1 A\n2 ORE => 1 A\n1 A => 1 FUEL"},
		{name: "reaction_outputs_ore", input: "1 A => 1 ORE\n1 ORE => 1 FUEL"},
		{name: "missing_fuel_reaction", input: "1 ORE => 1 A"},
		{name: "missing_intermediate_reaction", input: "1 A => 1 FUEL"},
		{name: "cycle_in_intermediates", input: "1 A => 1 FUEL\n1 B => 1 A\n1 A => 1 B"},
		{name: "cycle_involving_fuel", input: "1 A => 1 FUEL\n1 FUEL => 1 A"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSolveDay14Part1CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part1(ctx, "1 ORE => 1 FUEL")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestSolveDay14Part2Examples(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "example3_13312_to_82892753",
			input: strings.Join([]string{
				"157 ORE => 5 NZVS",
				"165 ORE => 6 DCFZ",
				"44 XJWVT, 5 KHKGT, 1 QDVJ, 29 NZVS, 9 GPVTF, 48 HKGWZ => 1 FUEL",
				"12 HKGWZ, 1 GPVTF, 8 PSHF => 9 QDVJ",
				"179 ORE => 7 PSHF",
				"177 ORE => 5 HKGWZ",
				"7 DCFZ, 7 PSHF => 2 XJWVT",
				"165 ORE => 2 GPVTF",
				"3 DCFZ, 7 NZVS, 5 HKGWZ, 10 PSHF => 8 KHKGT",
			}, "\n"),
			want: "82892753",
		},
		{
			name: "example4_180697_to_5586022",
			input: strings.Join([]string{
				"2 VPVL, 7 FWMGM, 2 CXFTF, 11 MNCFX => 1 STKFG",
				"17 NVRVD, 3 JNWZP => 8 VPVL",
				"53 STKFG, 6 MNCFX, 46 VJHF, 81 HVMC, 68 CXFTF, 25 GNMV => 1 FUEL",
				"22 VJHF, 37 MNCFX => 5 FWMGM",
				"139 ORE => 4 NVRVD",
				"144 ORE => 7 JNWZP",
				"5 MNCFX, 7 RFSQX, 2 FWMGM, 2 VPVL, 19 CXFTF => 3 HVMC",
				"5 VJHF, 7 MNCFX, 9 VPVL, 37 CXFTF => 6 GNMV",
				"145 ORE => 6 MNCFX",
				"1 NVRVD => 8 CXFTF",
				"1 VJHF, 6 MNCFX => 4 RFSQX",
				"176 ORE => 6 VJHF",
			}, "\n"),
			want: "5586022",
		},
		{
			name: "example5_2210736_to_460664",
			input: strings.Join([]string{
				"171 ORE => 8 CNZTR",
				"7 ZLQW, 3 BMBT, 9 XCVML, 26 XMNCP, 1 WPTQ, 2 MZWV, 1 RJRHP => 4 PLWSL",
				"114 ORE => 4 BHXH",
				"14 VRPVC => 6 BMBT",
				"6 BHXH, 18 KTJDG, 12 WPTQ, 7 PLWSL, 31 FHTLT, 37 ZDVW => 1 FUEL",
				"6 WPTQ, 2 BMBT, 8 ZLQW, 18 KTJDG, 1 XMNCP, 6 MZWV, 1 RJRHP => 6 FHTLT",
				"15 XDBXC, 2 LTCX, 1 VRPVC => 6 ZLQW",
				"13 WPTQ, 10 LTCX, 3 RJRHP, 14 XMNCP, 2 MZWV, 1 ZLQW => 1 ZDVW",
				"5 BMBT => 4 WPTQ",
				"189 ORE => 9 KTJDG",
				"1 MZWV, 17 XDBXC, 3 XCVML => 2 XMNCP",
				"12 VRPVC, 27 CNZTR => 2 XDBXC",
				"15 KTJDG, 12 BHXH => 5 XCVML",
				"3 BHXH, 2 VRPVC => 7 MZWV",
				"121 ORE => 7 VRPVC",
				"7 XCVML => 6 RJRHP",
				"5 BHXH, 4 VRPVC => 5 LTCX",
			}, "\n"),
			want: "460664",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part2 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay14Part2EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "one_to_one",
			input: "1 ORE => 1 FUEL\n",
			want:  "1000000000000",
		},
		{
			name:  "exact_batch_pooling",
			input: "5 ORE => 2 FUEL\n",
			want:  "400000000000",
		},
		{
			name:  "remainder_batch_pooling",
			input: "3 ORE => 2 FUEL\n",
			want:  "666666666666",
		},
		{
			name:  "cannot_afford_one_fuel",
			input: "1000000000001 ORE => 1 FUEL\n",
			want:  "0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay14Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("solveDay14Part2 failed: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("max_fuel_boundaries", func(t *testing.T) {
		rxns, err := parseDay14Reactions("5 ORE => 1 FUEL\n")
		if err != nil {
			t.Fatalf("parseDay14Reactions failed: %v", err)
		}

		cases := []struct {
			limit int64
			want  int64
		}{
			{limit: 0, want: 0},
			{limit: 4, want: 0},
			{limit: 5, want: 1},
			{limit: 9, want: 1},
			{limit: 10, want: 2},
		}
		for _, c := range cases {
			got, err := day14MaxFuel(context.Background(), rxns, c.limit)
			if err != nil {
				t.Fatalf("day14MaxFuel(%d) failed: %v", c.limit, err)
			}
			if got != c.want {
				t.Fatalf("day14MaxFuel(%d) = %d, want %d", c.limit, got, c.want)
			}
		}
	})

	t.Run("diamond_dag_surplus_reuse", func(t *testing.T) {
		rxns, err := parseDay14Reactions(strings.Join([]string{
			"7 ORE => 5 A",
			"2 A => 1 B",
			"2 A => 1 C",
			"1 B, 1 C => 1 FUEL",
		}, "\n"))
		if err != nil {
			t.Fatalf("parseDay14Reactions failed: %v", err)
		}
		// 1 FUEL needs 4 A -> 1 run of A (7 ORE).
		// 2 FUEL needs 8 A -> 2 runs of A (14 ORE).
		// 3 FUEL needs 12 A -> 3 runs of A (21 ORE).
		// With 14 ORE limit, max FUEL is 2 (and remainder A from 10 produced covers 2 FUEL).
		got, err := day14MaxFuel(context.Background(), rxns, 14)
		if err != nil {
			t.Fatalf("day14MaxFuel failed: %v", err)
		}
		if got != 2 {
			t.Fatalf("got %d, want 2", got)
		}
	})
}

func TestSolveDay14Part2Errors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing_fuel_reaction", input: "1 ORE => 1 A"},
		{name: "missing_intermediate_reaction", input: "1 A => 1 FUEL"},
		{name: "cycle_in_intermediates", input: "1 A => 1 FUEL\n1 B => 1 A\n1 A => 1 B"},
		{name: "int64_fuel_overflow", input: "1 ORE => 1000000000 FUEL"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay14Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	t.Run("negative_ore_limit", func(t *testing.T) {
		rxns, err := parseDay14Reactions("1 ORE => 1 FUEL")
		if err != nil {
			t.Fatalf("parseDay14Reactions failed: %v", err)
		}
		if _, err := day14MaxFuel(context.Background(), rxns, -1); err == nil {
			t.Fatalf("expected error for negative ore limit, got nil")
		}
	})
}

func TestSolveDay14Part2CancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay14Part2(ctx, "1 ORE => 1 FUEL")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

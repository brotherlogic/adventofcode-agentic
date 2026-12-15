package y2026

import (
	"context"
	"errors"
	"math/big"
	"sort"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestSolveDay05Part1Sample(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]\n"
	got, err := solveDay05Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4268" {
		t.Fatalf("got %q, want %q", got, "4268")
	}

	buttons, err := parseDay05Buttons(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay05Buttons error: %v", err)
	}
	visU64, visBig, err := solveDay05Reachable(context.Background(), buttons, 3)
	if err != nil {
		t.Fatalf("solveDay05Reachable error: %v", err)
	}
	if len(visBig) != 0 {
		t.Fatalf("expected no big values in sample, got %v", visBig)
	}

	wantValues := []uint64{
		0, 1, 2, 4, 5, 8, 9, 11, 13, 36, 40,
		49, 81, 89, 99, 119, 121, 143, 729, 819, 891, 999,
	}
	if len(visU64) != len(wantValues) {
		t.Fatalf("got %d distinct values, want %d", len(visU64), len(wantValues))
	}
	for _, w := range wantValues {
		if _, ok := visU64[w]; !ok {
			t.Fatalf("missing expected reachable value %d", w)
		}
	}
}

func TestDay05ButtonOperations(t *testing.T) {
	applySeq := func(t *testing.T, btnStr string, start string, steps int) string {
		t.Helper()
		btns, err := parseDay05Buttons(context.Background(), btnStr)
		if err != nil {
			t.Fatalf("parseDay05Buttons(%q) failed: %v", btnStr, err)
		}
		if len(btns) != 1 {
			t.Fatalf("expected 1 button for %q, got %d", btnStr, len(btns))
		}
		btn := btns[0]

		cur := start
		var scratch [24]byte
		for i := 0; i < steps; i++ {
			if u, ok := day05ParseU64([]byte(cur)); ok {
				nu, ns, isU64 := applyDay05ButtonU64(u, btn, &scratch)
				if isU64 {
					cur = strconvUint(nu)
				} else {
					cur = ns
				}
			} else {
				nu, ns, isU64 := applyDay05ButtonBig(cur, btn)
				if isU64 {
					cur = strconvUint(nu)
				} else {
					cur = ns
				}
			}
		}
		return cur
	}

	tests := []struct {
		name  string
		btn   string
		start string
		steps int
		want  string
	}{
		{name: "append_from_0", btn: "[3]", start: "0", steps: 1, want: "3"},
		{name: "append_twice", btn: "[3]", start: "0", steps: 2, want: "33"},
		{name: "append_multidigit_from_0", btn: "[12]", start: "0", steps: 1, want: "12"},
		{name: "append_multidigit_twice", btn: "[12]", start: "0", steps: 2, want: "1212"},
		{name: "append_zero_on_zero", btn: "[0]", start: "0", steps: 1, want: "0"},
		{name: "append_zero_on_3", btn: "[0]", start: "3", steps: 1, want: "30"},
		{name: "mul_on_zero", btn: "[*11]", start: "0", steps: 1, want: "0"},
		{name: "mul_123_by_11", btn: "[*11]", start: "123", steps: 1, want: "1353"},
		{name: "mul_by_zero", btn: "[*0]", start: "123", steps: 1, want: "0"},
		{name: "div_118_by_7_once", btn: "[/7]", start: "118", steps: 1, want: "16"},
		{name: "div_118_by_7_twice", btn: "[/7]", start: "118", steps: 2, want: "2"},
		{name: "replace_101_1_to_8", btn: "[1->8]", start: "101", steps: 1, want: "808"},
		{name: "replace_0_0_to_8", btn: "[0->8]", start: "0", steps: 1, want: "8"},
		{name: "replace_101_1_to_0_collapse", btn: "[1->0]", start: "101", steps: 1, want: "0"},
		{name: "replace_123_1_to_0_strip_leading", btn: "[1->0]", start: "123", steps: 1, want: "23"},
		{name: "replace_multidigit", btn: "[12->34]", start: "1212", steps: 1, want: "3434"},
		{name: "replace_non_overlapping", btn: "[11->2]", start: "111", steps: 1, want: "21"},
		{name: "oct_zero", btn: "[oct]", start: "0", steps: 1, want: "0"},
		{name: "oct_123_once", btn: "[oct]", start: "123", steps: 1, want: "173"},
		{name: "oct_123_twice", btn: "[oct]", start: "123", steps: 2, want: "255"},
		{name: "bksp_26_once", btn: "[bksp]", start: "26", steps: 1, want: "2"},
		{name: "bksp_26_twice", btn: "[bksp]", start: "26", steps: 2, want: "0"},
		{name: "bksp_26_thrice", btn: "[bksp]", start: "26", steps: 3, want: "0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := applySeq(t, tc.btn, tc.start, tc.steps)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func strconvUint(u uint64) string {
	return new(big.Int).SetUint64(u).String()
}

func TestSolveDay05Part1EdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "replace_zero_leaves_zero",
			input: "[0->8]",
			// 0 -> 8 -> 8 -> 8 => {0, 8} => 8
			want: "8",
		},
		{
			name:  "multiline_tabs_crlf_adjacent",
			input: "\t[9][*9]\r\n[/2]   [1->9]\n[oct][bksp]\r\n",
			want:  "4268",
		},
		{
			name:  "duplicate_buttons",
			input: "[9] [9] [*9] [/2] [1->9] [oct] [bksp]",
			want:  "4268",
		},
		{
			name:  "stuck_at_zero",
			input: "[*5] [/2] [oct] [bksp]",
			want:  "0",
		},
		{
			name:  "overflow_and_shrink_back_no_double_count",
			input: "[1000000000] [*1000000000] [*1000] [/1000000000] [bksp]",
			want:  bruteForceDay05Part1(t, "[1000000000] [*1000000000] [*1000] [/1000000000] [bksp]"),
		},
		{
			name:  "overflow_append_and_replace_zero",
			input: "[9999999999] [9999999999] [9->0]",
			want:  bruteForceDay05Part1(t, "[9999999999] [9999999999] [9->0]"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay05Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay05Part1(t *testing.T, input string) string {
	t.Helper()
	var tokens []string
	i := 0
	for i < len(input) {
		for i < len(input) && (input[i] == ' ' || input[i] == '\t' || input[i] == '\r' || input[i] == '\n') {
			i++
		}
		if i >= len(input) {
			break
		}
		if input[i] != '[' {
			t.Fatalf("unexpected char %q", input[i])
		}
		j := i + 1
		for j < len(input) && input[j] != ']' {
			j++
		}
		if j >= len(input) {
			t.Fatalf("unclosed bracket")
		}
		tokens = append(tokens, strings.TrimSpace(input[i+1:j]))
		i = j + 1
	}

	applyNaive := func(val string, tok string) string {
		n, ok := new(big.Int).SetString(val, 10)
		if !ok {
			t.Fatalf("bad val %q", val)
		}
		switch {
		case tok == "oct":
			return n.Text(8)
		case tok == "bksp":
			if len(val) <= 1 {
				return "0"
			}
			return val[:len(val)-1]
		case strings.HasPrefix(tok, "*"):
			m, ok := new(big.Int).SetString(tok[1:], 10)
			if !ok {
				t.Fatalf("bad mul %q", tok)
			}
			return new(big.Int).Mul(n, m).String()
		case strings.HasPrefix(tok, "/"):
			d, ok := new(big.Int).SetString(tok[1:], 10)
			if !ok {
				t.Fatalf("bad div %q", tok)
			}
			return new(big.Int).Quo(n, d).String()
		case strings.Contains(tok, "->"):
			parts := strings.Split(tok, "->")
			replaced := strings.ReplaceAll(val, parts[0], parts[1])
			r, ok := new(big.Int).SetString(replaced, 10)
			if !ok {
				t.Fatalf("bad replace result %q", replaced)
			}
			return r.String()
		default:
			var next string
			if val == "0" {
				next = tok
			} else {
				next = val + tok
			}
			r, ok := new(big.Int).SetString(next, 10)
			if !ok {
				t.Fatalf("bad append %q", next)
			}
			return r.String()
		}
	}

	seen := map[string]struct{}{"0": {}}
	var dfs func(val string, depth int)
	dfs = func(val string, depth int) {
		if depth == 3 {
			return
		}
		for _, tok := range tokens {
			nxt := applyNaive(val, tok)
			seen[nxt] = struct{}{}
			dfs(nxt, depth+1)
		}
	}
	dfs("0", 0)

	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	sum := new(big.Int)
	for _, k := range keys {
		v, _ := new(big.Int).SetString(k, 10)
		sum.Add(sum, v)
	}
	return sum.String()
}

func TestSolveDay05Part1MatchesBruteForce(t *testing.T) {
	inputs := []string{
		"[9] [*9] [/2] [1->9] [oct] [bksp]",
		"[0] [12] [*3] [/5] [12->34] [oct] [bksp]",
		"[0->7] [7->0] [*0] [5] [/2]",
		"[11] [11->2] [*11] [oct] [bksp]",
		"[12345] [*9999999999999999] [/10] [oct] [bksp]",
		"[9999999999999999999] [9->1] [*2] [/3] [bksp]",
		"[007] [0->1] [*10] [/1] [bksp]",
	}

	for _, inp := range inputs {
		want := bruteForceDay05Part1(t, inp)
		got, err := solveDay05Part1(context.Background(), inp)
		if err != nil {
			t.Fatalf("solveDay05Part1(%q) error: %v", inp, err)
		}
		if got != want {
			t.Fatalf("solveDay05Part1(%q) = %q, want %q", inp, got, want)
		}
	}
}

func TestSolveDay05Part1InvalidInputs(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: " \t\r\n"},
		{name: "unclosed_bracket", input: "[9"},
		{name: "stray_token", input: "9"},
		{name: "empty_bracket", input: "[]"},
		{name: "unknown_button", input: "[abc]"},
		{name: "missing_mul_operand", input: "[*]"},
		{name: "missing_div_operand", input: "[/]"},
		{name: "div_by_zero", input: "[/0]"},
		{name: "div_by_multiple_zeros", input: "[/00]"},
		{name: "missing_replace_rhs", input: "[1->]"},
		{name: "missing_replace_lhs", input: "[->2]"},
		{name: "multiple_arrows", input: "[1->2->3]"},
		{name: "negative_number", input: "[-5]"},
		{name: "non_digit_in_mul", input: "[*1a]"},
		{name: "nested_brackets", input: "[[9]]"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay05Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestSolveDay05Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := solveDay05Part1(ctx, "[9] [*9] [/2]\n"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay05Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2026, 5, 1) to be registered")
	}

	got, err := fn(context.Background(), "[9] [*9] [/2] [1->9] [oct] [bksp]\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4268" {
		t.Fatalf("got %q, want %q", got, "4268")
	}
}

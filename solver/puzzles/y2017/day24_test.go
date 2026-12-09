package y2017

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func lookupDay24Part1(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 24, 1) to be registered in default registry")
	}
	return fn
}

func TestDay24Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 24, Part: 1}
	fn := lookupDay24Part1(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}

	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestDay24Part1Sample(t *testing.T) {
	fn := lookupDay24Part1(t)
	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestDay24Part1OrientationAndWhitespace(t *testing.T) {
	fn := lookupDay24Part1(t)
	input := "\r\n  2/0 \r\n\r\n 2 / 2 \r\n 3/2\r\n 4/3\r\n 5/3\r\n 1/0\r\n 1/10\r\n 10/9 \r\n\r\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestDay24Part1SelfLoopsAndCycles(t *testing.T) {
	fn := lookupDay24Part1(t)

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "zero_self_loop_only",
			input: "0/0\n",
			want:  "0",
		},
		{
			name:  "multiple_self_loops_same_port",
			input: "0/5\n5/5\n5/5\n",
			want:  "25",
		},
		{
			name:  "cycle_revisiting_port_with_self_loop",
			input: "0/2\n2/2\n2/3\n3/2\n2/10\n",
			want:  "28",
		},
		{
			name:  "backtracking_across_branches_sharing_self_loop",
			input: "0/1\n0/2\n1/5\n2/5\n5/5\n5/10\n",
			want:  "34",
		},
	}

	for _, tc := range cases {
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

func TestDay24Part1DuplicateComponents(t *testing.T) {
	fn := lookupDay24Part1(t)
	input := "0/2\n0/2\n0/5\n2/5\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestDay24Part1NoZeroPort(t *testing.T) {
	fn := lookupDay24Part1(t)
	input := "1/2\n2/3\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func bruteForceDay24Part1(input string) int64 {
	type comp struct {
		a, b int64
	}
	var comps []comp
	for _, raw := range strings.Split(input, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "/")
		a, _ := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		b, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		comps = append(comps, comp{a: a, b: b})
	}

	used := make([]bool, len(comps))
	var best int64
	var dfs func(port int64, strength int64)
	dfs = func(port int64, strength int64) {
		if strength > best {
			best = strength
		}
		for i, c := range comps {
			if used[i] {
				continue
			}
			if c.a == port {
				used[i] = true
				dfs(c.b, strength+c.a+c.b)
				used[i] = false
			} else if c.b == port {
				used[i] = true
				dfs(c.a, strength+c.a+c.b)
				used[i] = false
			}
		}
	}
	dfs(0, 0)
	return best
}

func TestDay24Part1MatchesBruteForce(t *testing.T) {
	inputs := []string{
		"0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n",
		"0/0\n0/3\n3/3\n3/3\n3/7\n7/3\n7/1\n",
		"0/1\n0/1\n1/2\n1/2\n2/2\n2/4\n4/0\n",
		"0/4\n4/5\n5/6\n6/4\n4/4\n0/5\n5/5\n5/9\n",
		"0/8\n8/1\n1/3\n3/8\n8/8\n3/3\n1/9\n9/2\n",
	}

	for i, input := range inputs {
		want := strconv.FormatInt(bruteForceDay24Part1(input), 10)
		got, err := solveDay24Part1(context.Background(), input)
		if err != nil {
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		if got != want {
			t.Fatalf("case %d: got %q, want %q", i, got, want)
		}
	}
}

func TestDay24Part1InvalidInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_slash", input: "12\n"},
		{name: "extra_slash", input: "1/2/3\n"},
		{name: "empty_left_port", input: "/2\n"},
		{name: "empty_right_port", input: "0/\n"},
		{name: "non_integer", input: "a/2\n"},
		{name: "negative_left_port", input: "-1/2\n"},
		{name: "negative_right_port", input: "0/-3\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay24Part1ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part1(ctx, "0/2\n2/3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func lookupDay24Part2(t *testing.T) registry.SolveFunc {
	t.Helper()
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2017, 24, 2) to be registered in default registry")
	}
	return fn
}

func TestDay24Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2017, Day: 24, Part: 2}
	fn := lookupDay24Part2(t)

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}

	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestDay24Part2Sample(t *testing.T) {
	fn := lookupDay24Part2(t)
	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestDay24Part2PrefersLongerOverStronger(t *testing.T) {
	fn := lookupDay24Part2(t)

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "longer_weaker_beats_shorter_stronger",
			input: "0/10\n0/1\n1/2\n",
			want:  "4",
		},
		{
			name:  "tie_break_on_equal_longest_length",
			input: "0/2\n2/3\n2/5\n",
			want:  "9",
		},
	}

	for _, tc := range cases {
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

func TestDay24Part2OrientationAndWhitespace(t *testing.T) {
	fn := lookupDay24Part2(t)
	input := "\r\n  2/0 \r\n\r\n 2 / 2 \r\n 3/2\r\n 4/3\r\n 5/3\r\n 1/0\r\n 1/10\r\n 10/9 \r\n\r\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestDay24Part2SelfLoopsAndCycles(t *testing.T) {
	fn := lookupDay24Part2(t)

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "zero_self_loop_only",
			input: "0/0\n",
			want:  "0",
		},
		{
			name:  "zero_self_loop_extends_bridge",
			input: "0/0\n0/5\n",
			want:  "5",
		},
		{
			name:  "multiple_self_loops_same_port",
			input: "0/1\n1/1\n1/1\n0/10\n",
			want:  "5",
		},
		{
			name:  "cycle_revisiting_port_with_self_loop",
			input: "0/2\n2/2\n2/3\n3/2\n2/10\n",
			want:  "28",
		},
		{
			name:  "backtracking_across_branches_sharing_self_loop",
			input: "0/1\n0/2\n1/5\n2/5\n5/5\n5/10\n",
			want:  "26",
		},
	}

	for _, tc := range cases {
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

func TestDay24Part2DuplicateComponents(t *testing.T) {
	fn := lookupDay24Part2(t)
	input := "0/2\n0/2\n0/5\n2/5\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestDay24Part2NoZeroPort(t *testing.T) {
	fn := lookupDay24Part2(t)
	input := "1/2\n2/3\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func bruteForceDay24Part2(input string) int64 {
	type comp struct {
		a, b int64
	}
	var comps []comp
	for _, raw := range strings.Split(input, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "/")
		a, _ := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
		b, _ := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		comps = append(comps, comp{a: a, b: b})
	}

	used := make([]bool, len(comps))
	bestLen := 0
	var bestStrength int64
	var dfs func(port int64, length int, strength int64)
	dfs = func(port int64, length int, strength int64) {
		if length > bestLen || (length == bestLen && strength > bestStrength) {
			bestLen = length
			bestStrength = strength
		}
		for i, c := range comps {
			if used[i] {
				continue
			}
			if c.a == port {
				used[i] = true
				dfs(c.b, length+1, strength+c.a+c.b)
				used[i] = false
			} else if c.b == port {
				used[i] = true
				dfs(c.a, length+1, strength+c.a+c.b)
				used[i] = false
			}
		}
	}
	dfs(0, 0, 0)
	return bestStrength
}

func TestDay24Part2MatchesBruteForce(t *testing.T) {
	inputs := []string{
		"0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n",
		"0/10\n0/1\n1/2\n",
		"0/0\n0/3\n3/3\n3/3\n3/7\n7/3\n7/1\n",
		"0/1\n0/1\n1/2\n1/2\n2/2\n2/4\n4/0\n",
		"0/4\n4/5\n5/6\n6/4\n4/4\n0/5\n5/5\n5/9\n",
		"0/8\n8/1\n1/3\n3/8\n8/8\n3/3\n1/9\n9/2\n",
		"0/20\n0/1\n1/1\n1/1\n1/2\n",
	}

	for i, input := range inputs {
		want := strconv.FormatInt(bruteForceDay24Part2(input), 10)
		got, err := solveDay24Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		if got != want {
			t.Fatalf("case %d: got %q, want %q", i, got, want)
		}
	}
}

func TestDay24Part2InvalidInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace_only", input: "   \n\t\r\n  "},
		{name: "missing_slash", input: "12\n"},
		{name: "extra_slash", input: "1/2/3\n"},
		{name: "empty_left_port", input: "/2\n"},
		{name: "empty_right_port", input: "0/\n"},
		{name: "non_integer", input: "a/2\n"},
		{name: "negative_left_port", input: "-1/2\n"},
		{name: "negative_right_port", input: "0/-3\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay24Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for input %q, got nil", tc.input)
			}
		})
	}
}

func TestDay24Part2ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay24Part2(ctx, "0/2\n2/3\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

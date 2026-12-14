package y2024

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay10Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 10, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 10, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 10, 1) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "small_single_trailhead",
			input: "0123\n1234\n8765\n9876\n",
			want:  "1",
		},
		{
			name:  "forked_score_2",
			input: "...0...\n...1...\n...2...\n6543456\n7.....7\n8.....8\n9.....9\n",
			want:  "2",
		},
		{
			name:  "impassable_score_4",
			input: "..90..9\n...1.98\n...2..7\n6543456\n765.987\n876....\n987....\n",
			want:  "4",
		},
		{
			name:  "two_trailheads_score_3",
			input: "10..9..\n2...8..\n3...7..\n4567654\n...8..3\n...9..2\n.....01\n",
			want:  "3",
		},
		{
			name:  "large_example_score_36",
			input: "89010123\n78121874\n87430965\n96549874\n45678903\n32019012\n01329801\n10456732\n",
			want:  "36",
		},
		{
			name:  "diamond_multiple_paths_same_nine",
			input: "0123\n1234\n2345\n3456\n4567\n5678\n6789\n",
			want:  "1",
		},
		{
			name:  "shared_nine_between_two_trailheads",
			input: "0123456789876543210",
			want:  "2",
		},
		{
			name:  "no_trailheads",
			input: "123456789",
			want:  "0",
		},
		{
			name:  "dead_end_no_nine",
			input: "012345678",
			want:  "0",
		},
		{
			name:  "diagonal_not_allowed_short",
			input: "0..\n.1.\n..2\n",
			want:  "0",
		},
		{
			name:  "diagonal_not_allowed_to_nine",
			input: "0.........\n.1........\n..2.......\n...3......\n....4.....\n.....5....\n......6...\n.......7..\n........8.\n.........9\n",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n89010123\r\n78121874\r\n87430965\r\n96549874\r\n\r\n45678903\r\n32019012\r\n01329801\r\n10456732\r\n\r\n",
			want:  "36",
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

func TestDay10Part1InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "0123\n123\n",
		},
		{
			name:  "alpha_char",
			input: "01a3\n1234\n",
		},
		{
			name:  "hash_char",
			input: "01#3\n1234\n",
		},
		{
			name:  "dash_char",
			input: "01-3\n1234\n",
		},
		{
			name:  "internal_space",
			input: "01 3\n1234\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part1ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay10Part1(ctx, "0123\n1234\n8765\n9876\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestDay10Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 10, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 10, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay10Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 10, 2) to be registered")
	}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "spec_rating_3",
			input: ".....0.\n..4321.\n..5..2.\n..6543.\n..7..4.\n..8765.\n..9....\n",
			want:  "3",
		},
		{
			name:  "spec_rating_13",
			input: "..90..9\n...1.98\n...2..7\n6543456\n765.987\n876....\n987....\n",
			want:  "13",
		},
		{
			name:  "spec_rating_227",
			input: "012345\n123456\n234567\n345678\n4.6789\n56789.\n",
			want:  "227",
		},
		{
			name:  "spec_large_example_81",
			input: "89010123\n78121874\n87430965\n96549874\n45678903\n32019012\n01329801\n10456732\n",
			want:  "81",
		},
		{
			name:  "small_single_trailhead",
			input: "0123\n1234\n8765\n9876\n",
			want:  "16",
		},
		{
			name:  "diamond_multiple_paths_same_nine",
			input: "0123\n1234\n2345\n3456\n4567\n5678\n6789\n",
			want:  "84",
		},
		{
			name:  "shared_nine_between_two_trailheads",
			input: "0123456789876543210",
			want:  "2",
		},
		{
			name:  "no_trailheads",
			input: "123456789",
			want:  "0",
		},
		{
			name:  "dead_end_no_nine",
			input: "012345678",
			want:  "0",
		},
		{
			name:  "diagonal_not_allowed_to_nine",
			input: "0.........\n.1........\n..2.......\n...3......\n....4.....\n.....5....\n......6...\n.......7..\n........8.\n.........9\n",
			want:  "0",
		},
		{
			name:  "empty_input",
			input: "",
			want:  "0",
		},
		{
			name:  "whitespace_only",
			input: "  \r\n\t ",
			want:  "0",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n89010123\r\n78121874\r\n87430965\r\n96549874\r\n\r\n45678903\r\n32019012\r\n01329801\r\n10456732\r\n\r\n",
			want:  "81",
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

func bruteForceDay10Ratings(t *testing.T, input string) string {
	t.Helper()
	grid, err := parseDay10Grid(context.Background(), input)
	if err != nil {
		t.Fatalf("parseDay10Grid failed: %v", err)
	}
	var dfs func(idx int) int64
	dfs = func(idx int) int64 {
		h := grid.heights[idx]
		if h == 9 {
			return 1
		}
		var count int64
		r := idx / grid.cols
		c := idx % grid.cols
		nextH := h + 1
		if r > 0 && grid.heights[idx-grid.cols] == nextH {
			count += dfs(idx - grid.cols)
		}
		if r+1 < grid.rows && grid.heights[idx+grid.cols] == nextH {
			count += dfs(idx + grid.cols)
		}
		if c > 0 && grid.heights[idx-1] == nextH {
			count += dfs(idx - 1)
		}
		if c+1 < grid.cols && grid.heights[idx+1] == nextH {
			count += dfs(idx + 1)
		}
		return count
	}
	var total int64
	for _, start := range grid.trailheads {
		total += dfs(start)
	}
	return strconv.FormatInt(total, 10)
}

func TestDay10Part2MatchesBruteForceDFS(t *testing.T) {
	inputs := []struct {
		name  string
		input string
	}{
		{
			name:  "spec_rating_3",
			input: ".....0.\n..4321.\n..5..2.\n..6543.\n..7..4.\n..8765.\n..9....\n",
		},
		{
			name:  "spec_rating_13",
			input: "..90..9\n...1.98\n...2..7\n6543456\n765.987\n876....\n987....\n",
		},
		{
			name:  "spec_rating_227",
			input: "012345\n123456\n234567\n345678\n4.6789\n56789.\n",
		},
		{
			name:  "spec_large_example_81",
			input: "89010123\n78121874\n87430965\n96549874\n45678903\n32019012\n01329801\n10456732\n",
		},
		{
			name:  "diamond_multiple_paths_same_nine",
			input: "0123\n1234\n2345\n3456\n4567\n5678\n6789\n",
		},
		{
			name:  "small_single_trailhead",
			input: "0123\n1234\n8765\n9876\n",
		},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			want := bruteForceDay10Ratings(t, tc.input)
			got, err := solveDay10Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != want {
				t.Fatalf("got %q, want %q (brute-force DFS)", got, want)
			}
		})
	}
}

func TestDay10Part2InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "ragged_rows",
			input: "0123\n123\n",
		},
		{
			name:  "alpha_char",
			input: "01a3\n1234\n",
		},
		{
			name:  "hash_char",
			input: "01#3\n1234\n",
		},
		{
			name:  "dash_char",
			input: "01-3\n1234\n",
		},
		{
			name:  "internal_space",
			input: "01 3\n1234\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay10Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestDay10Part2ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay10Part2(ctx, "0123\n1234\n8765\n9876\n")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

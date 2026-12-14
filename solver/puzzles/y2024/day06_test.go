package y2024

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestDay06Part1Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 6, Part: 1}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part1Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered")
	}

	sampleLines := []string{
		"....#.....",
		".........#",
		"..........",
		"..#.......",
		".......#..",
		"..........",
		".#..^.....",
		"........#.",
		"#.........",
		"......#...",
	}
	sampleInput := strings.Join(sampleLines, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "41",
		},
		{
			name:  "immediate_exit_single_cell",
			input: "^",
			want:  "1",
		},
		{
			name:  "straight_line_exit_up",
			input: ".\n.\n^",
			want:  "3",
		},
		{
			name:  "start_facing_right",
			input: ">..",
			want:  "3",
		},
		{
			name:  "start_facing_down",
			input: "v\n.\n.",
			want:  "3",
		},
		{
			name:  "start_facing_left",
			input: "..<",
			want:  "3",
		},
		{
			name:  "corner_double_turn_180",
			input: ".#.\n..#\n.^.",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.Join(sampleLines, " \r\n") + "\r\n\r\n",
			want:  "41",
		},
		{
			name:    "empty_input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace_only",
			input:   "   \n\t\r\n  ",
			wantErr: true,
		},
		{
			name:    "missing_guard",
			input:   "...\n.#.\n...",
			wantErr: true,
		},
		{
			name:    "multiple_guards",
			input:   "^..\n..v",
			wantErr: true,
		},
		{
			name:    "ragged_grid",
			input:   "...\n..",
			wantErr: true,
		},
		{
			name:    "invalid_character",
			input:   "...\n.^x\n...",
			wantErr: true,
		},
		{
			name:    "patrol_loop_boxed_in",
			input:   ".#.\n#^#\n.#.",
			wantErr: true,
		},
		{
			name:    "patrol_loop_cycle",
			input:   ".#...\n....#\n.^...\n#....\n...#.",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay06Part1ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 1) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "....#.....\n.^........")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

func TestDay06Part2Registered(t *testing.T) {
	key := registry.Key{Year: 2024, Day: 6, Part: 2}
	fn, ok := registry.Default().Lookup(key)
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 2) to be registered in default registry")
	}

	caps := registry.Default().Capabilities()
	if !slices.Contains(caps, key) {
		t.Fatalf("expected Capabilities() %v to contain %v", caps, key)
	}
}

func TestDay06Part2Examples(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 2) to be registered")
	}

	sampleLines := []string{
		"....#.....",
		".........#",
		"..........",
		"..#.......",
		".......#..",
		"..........",
		".#..^.....",
		"........#.",
		"#.........",
		"......#...",
	}
	sampleInput := strings.Join(sampleLines, "\n")

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "sample",
			input: sampleInput,
			want:  "6",
		},
		{
			name:  "immediate_exit_single_cell",
			input: "^",
			want:  "0",
		},
		{
			name:  "straight_line_no_obstacles",
			input: ".\n.\n^",
			want:  "0",
		},
		{
			name:  "no_possible_loop_small",
			input: ".#.\n...\n.^.",
			want:  "0",
		},
		{
			name:  "single_loop_heading_up",
			input: ".#..\n...#\n#^..\n....",
			want:  "1",
		},
		{
			name:  "single_loop_heading_right",
			input: ".#..\n.>.#\n....\n..#.",
			want:  "1",
		},
		{
			name:  "single_loop_heading_down",
			input: "....\n..v#\n#...\n..#.",
			want:  "1",
		},
		{
			name:  "single_loop_heading_left",
			input: ".#..\n....\n#.<.\n..#.",
			want:  "1",
		},
		{
			name:  "start_position_excluded",
			input: ".##..\n....#\n.^...\n...#.",
			want:  "1",
		},
		{
			name:  "double_turn_180_loop",
			input: ".#..\n#..#\n.^..\n....",
			want:  "1",
		},
		{
			name:  "self_crossing_first_visit_only",
			input: "..#..\n.....\n>...#\n.#..#\n...#.",
			want:  "2",
		},
		{
			name:  "crlf_and_blank_lines",
			input: "\r\n" + strings.Join(sampleLines, " \r\n") + "\r\n\r\n",
			want:  "6",
		},
		{
			name:    "empty_input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace_only",
			input:   "   \n\t\r\n  ",
			wantErr: true,
		},
		{
			name:    "missing_guard",
			input:   "...\n.#.\n...",
			wantErr: true,
		},
		{
			name:    "multiple_guards",
			input:   "^..\n..v",
			wantErr: true,
		},
		{
			name:    "ragged_grid",
			input:   "...\n..",
			wantErr: true,
		},
		{
			name:    "invalid_character",
			input:   "...\n.^x\n...",
			wantErr: true,
		},
		{
			name:    "patrol_loop_boxed_in",
			input:   ".#.\n#^#\n.#.",
			wantErr: true,
		},
		{
			name:    "patrol_loop_cycle",
			input:   ".#...\n....#\n.^...\n#....\n...#.",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (result %q)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func bruteForceDay06Part2(t *testing.T, input string) int {
	t.Helper()
	m, err := parseDay06Input(context.Background(), input)
	if err != nil {
		t.Fatalf("bruteForceDay06Part2 parse failed: %v", err)
	}

	loops := func(extraR, extraC int) bool {
		seen := make([]uint8, m.rows*m.cols)
		r, c, dir := m.startRow, m.startCol, m.startDir
		seen[r*m.cols+c] = 1 << dir
		for {
			nr := r + day06Dirs[dir][0]
			nc := c + day06Dirs[dir][1]
			if nr < 0 || nr >= m.rows || nc < 0 || nc >= m.cols {
				return false
			}
			if m.grid[nr][nc] == '#' || (nr == extraR && nc == extraC) {
				dir = (dir + 1) & 3
				mask := uint8(1 << dir)
				idx := r*m.cols + c
				if seen[idx]&mask != 0 {
					return true
				}
				seen[idx] |= mask
				continue
			}
			r, c = nr, nc
			mask := uint8(1 << dir)
			idx := r*m.cols + c
			if seen[idx]&mask != 0 {
				return true
			}
			seen[idx] |= mask
		}
	}

	count := 0
	for r := 0; r < m.rows; r++ {
		for c := 0; c < m.cols; c++ {
			if m.grid[r][c] != '.' {
				continue
			}
			if loops(r, c) {
				count++
			}
		}
	}
	return count
}

func TestDay06Part2MatchesBruteForce(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 2) to be registered")
	}

	grids := []struct {
		name  string
		input string
	}{
		{
			name: "sample",
			input: strings.Join([]string{
				"....#.....",
				".........#",
				"..........",
				"..#.......",
				".......#..",
				"..........",
				".#..^.....",
				"........#.",
				"#.........",
				"......#...",
			}, "\n"),
		},
		{
			name:  "start_position_excluded",
			input: ".##..\n....#\n.^...\n...#.",
		},
		{
			name:  "self_crossing",
			input: "..#..\n.....\n>...#\n.#..#\n...#.",
		},
		{
			name:  "double_turn_180",
			input: ".#..\n#..#\n.^..\n....",
		},
		{
			name:  "dense_medium_v",
			input: ".#....\n.....#\n..v...\n#.....\n...#..\n....#.",
		},
		{
			name:  "dense_medium_left",
			input: "..#...\n.....#\n.....<\n.#....\n....#.\n..#...",
		},
		{
			name: "multi_loop_7x7",
			input: strings.Join([]string{
				".#...#.",
				"......#",
				"#......",
				"...^...",
				".#....#",
				".......",
				"...#...",
			}, "\n"),
		},
	}

	for _, g := range grids {
		t.Run(g.name, func(t *testing.T) {
			want := bruteForceDay06Part2(t, g.input)
			gotStr, err := fn(context.Background(), g.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotStr != strconv.Itoa(want) {
				t.Fatalf("got %s, want %d", gotStr, want)
			}
		})
	}
}

func TestDay06Part2ContextCanceled(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2024, 6, 2) to be registered")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := fn(ctx, "....#.....\n.^........")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got err=%v, want context.Canceled", err)
	}
}

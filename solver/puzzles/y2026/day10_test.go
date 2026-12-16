package y2026

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const day10SampleRegion1 = `###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################`

const day10SampleRegion2 = `#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################`

const day10SampleRegion3 = `#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`

const day10SampleInput = day10SampleRegion1 + "\n\n" + day10SampleRegion2 + "\n\n" + day10SampleRegion3 + "\n"

func bruteForceMultiRobotRegion(t *testing.T, reg day10Region) int64 {
	t.Helper()

	type stateNode struct {
		positions []int
		dist      int64
	}

	maxCols := 0
	for _, row := range reg.grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	if maxCols == 0 {
		t.Fatalf("empty grid in brute force test")
	}

	encodePos := func(p day10Pos) int {
		return p.r*maxCols + p.c
	}
	decodePos := func(id int) day10Pos {
		return day10Pos{r: id / maxCols, c: id % maxCols}
	}
	encodeKey := func(pos []int) string {
		var sb strings.Builder
		for i, v := range pos {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(strconv.Itoa(v))
		}
		return sb.String()
	}

	start := make([]int, len(reg.robots))
	for i, r := range reg.robots {
		start[i] = encodePos(r)
	}
	sort.Ints(start)

	isGoal := func(pos []int) bool {
		for _, id := range pos {
			p := decodePos(id)
			if reg.grid[p.r][p.c] != 'S' {
				return false
			}
		}
		return true
	}

	if isGoal(start) {
		return 0
	}

	visited := map[string]bool{encodeKey(start): true}
	queue := []stateNode{{positions: start, dist: 0}}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		occupied := make(map[int]bool, len(cur.positions))
		for _, id := range cur.positions {
			occupied[id] = true
		}

		for i, id := range cur.positions {
			p := decodePos(id)
			for _, d := range day10Dirs {
				nr, nc := p.r+d.r, p.c+d.c
				if nr < 0 || nr >= len(reg.grid) || nc < 0 || nc >= len(reg.grid[nr]) {
					continue
				}
				if reg.grid[nr][nc] == '#' {
					continue
				}
				nid := encodePos(day10Pos{r: nr, c: nc})
				if occupied[nid] {
					continue
				}

				next := make([]int, len(cur.positions))
				copy(next, cur.positions)
				next[i] = nid
				sort.Ints(next)

				if isGoal(next) {
					return cur.dist + 1
				}

				key := encodeKey(next)
				if !visited[key] {
					visited[key] = true
					queue = append(queue, stateNode{positions: next, dist: cur.dist + 1})
				}
			}
		}
	}

	t.Fatalf("brute force found no solution")
	return -1
}

func bruteForceMatching(cost [][]int) int64 {
	k := len(cost)
	if k == 0 {
		return 0
	}
	m := len(cost[0])
	used := make([]bool, m)
	best := int64(1 << 60)

	var dfs func(row int, acc int64)
	dfs = func(row int, acc int64) {
		if acc >= best {
			return
		}
		if row == k {
			best = acc
			return
		}
		for col := 0; col < m; col++ {
			if used[col] {
				continue
			}
			used[col] = true
			dfs(row+1, acc+int64(cost[row][col]))
			used[col] = false
		}
	}

	dfs(0, 0)
	return best
}

func TestSolveDay10Part1Sample(t *testing.T) {
	got, err := solveDay10Part1(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "48384" {
		t.Fatalf("got %q, want %q", got, "48384")
	}

	cases := []struct {
		name   string
		region string
		want   string
	}{
		{name: "region_1", region: day10SampleRegion1, want: "28"},
		{name: "region_2", region: day10SampleRegion2, want: "36"},
		{name: "region_3", region: day10SampleRegion3, want: "48"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotReg, err := solveDay10Part1(context.Background(), tc.region)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotReg != tc.want {
				t.Fatalf("got %q, want %q", gotReg, tc.want)
			}
		})
	}
}

func TestSolveDay10Part1MatchesBruteForceMultiRobot(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "corridor_blocking_robot_and_intermediate_shelter",
			input: "#@.@.SS#",
		},
		{
			name:  "corridor_adjacent_shelters",
			input: "#@.@SS#",
		},
		{
			name:  "corridor_adjacent_robots_with_shelters",
			input: "#@@.SS#",
		},
		{
			name:  "corridor_interleaved_robots_and_shelters",
			input: "#@.S@.S#",
		},
		{
			name: "2d_t_junction_suboptimal_greedy",
			input: strings.Join([]string{
				"#######",
				"#@....#",
				"###.###",
				"#@.S.S#",
				"#######",
			}, "\n"),
		},
		{
			name: "2d_three_robots_four_shelters_bottleneck",
			input: strings.Join([]string{
				"#########",
				"#@..#..S#",
				"#.#.#.#.#",
				"#@....S.#",
				"#.#.###.#",
				"#@..S..S#",
				"#########",
			}, "\n"),
		},
		{
			name: "2d_three_robots_shared_chamber_and_corridor",
			input: strings.Join([]string{
				"########",
				"#@@.S..#",
				"#.##.#.#",
				"#@...S.#",
				"#....S.#",
				"########",
			}, "\n"),
		},
		{
			name: "mixed_multi_component_with_zero_one_two_robots",
			input: strings.Join([]string{
				"###########",
				"#@..S#...S#",
				"###########",
				"#@.@..S..S#",
				"###########",
				"#..S.#@.S.#",
				"###########",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			regs, err := parseDay10Regions(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			if len(regs) != 1 {
				t.Fatalf("expected 1 region, got %d", len(regs))
			}

			got, err := solveDay10Region(context.Background(), regs[0])
			if err != nil {
				t.Fatalf("solveDay10Region failed: %v", err)
			}
			want := bruteForceMultiRobotRegion(t, regs[0])
			if got != want {
				t.Fatalf("got %d, want %d\ngrid:\n%s", got, want, tc.input)
			}
		})
	}
}

func TestMinWeightMatchingMatchesBruteForce(t *testing.T) {
	matrices := []struct {
		name string
		cost [][]int
	}{
		{
			name: "single_element",
			cost: [][]int{{7}},
		},
		{
			name: "square_with_zeros_and_ties",
			cost: [][]int{
				{0, 2, 2},
				{2, 0, 2},
				{2, 2, 0},
			},
		},
		{
			name: "square_3x3_nontrivial",
			cost: [][]int{
				{1, 2, 3},
				{2, 4, 6},
				{3, 6, 9},
			},
		},
		{
			name: "rectangular_3x5_ties",
			cost: [][]int{
				{4, 1, 7, 1, 9},
				{3, 1, 5, 8, 2},
				{0, 6, 2, 2, 4},
			},
		},
		{
			name: "rectangular_4x6_mixed",
			cost: [][]int{
				{10, 5, 13, 15, 2, 9},
				{3, 9, 18, 13, 6, 7},
				{10, 7, 2, 2, 11, 4},
				{7, 11, 9, 7, 8, 1},
			},
		},
	}

	for _, tc := range matrices {
		t.Run(tc.name, func(t *testing.T) {
			got, err := minWeightMatching(context.Background(), tc.cost)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := bruteForceMatching(tc.cost)
			if got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		})
	}
}

func TestSolveDay10Part1BigProductOverflow(t *testing.T) {
	const singleCost10 = "#@.........S#"
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(singleCost10)
	}

	got, err := solveDay10Part1(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1" + strings.Repeat("0", 30)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay10Part1ErrorsAndFormatting(t *testing.T) {
	t.Run("crlf_and_extra_blank_lines", func(t *testing.T) {
		crlf := "\r\n\r\n" +
			strings.ReplaceAll(day10SampleRegion1, "\n", "\r\n") +
			"\r\n\r\n   \r\n" +
			strings.ReplaceAll(day10SampleRegion2, "\n", "\r\n") +
			"\r\n\r\n"
		got, err := solveDay10Part1(context.Background(), crlf)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := fmt.Sprintf("%d", 28*36)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("empty_input", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), " \n\r\n\t "); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("invalid_character", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), "#@X.S#"); err == nil {
			t.Fatalf("expected error for invalid character")
		}
	})

	t.Run("no_robots", func(t *testing.T) {
		if _, err := solveDay10Part1(context.Background(), "#..S#"); err == nil {
			t.Fatalf("expected error for region without robots")
		}
	})

	t.Run("disconnected_component_insufficient_shelters", func(t *testing.T) {
		input := strings.Join([]string{
			"######",
			"#@@.S#",
			"######",
			"#...S#",
			"######",
		}, "\n")
		if _, err := solveDay10Part1(context.Background(), input); err == nil {
			t.Fatalf("expected error when component has 2 robots and 1 shelter")
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part1(ctx, day10SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

func bruteForceBroadcastRegion(t *testing.T, reg day10Region) (int64, bool) {
	t.Helper()

	type stateNode struct {
		positions []int
		dist      int64
	}

	maxCols := 0
	for _, row := range reg.grid {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	if maxCols == 0 {
		t.Fatalf("empty grid in brute force test")
	}

	encodePos := func(p day10Pos) int {
		return p.r*maxCols + p.c
	}
	decodePos := func(id int) day10Pos {
		return day10Pos{r: id / maxCols, c: id % maxCols}
	}
	encodeKey := func(pos []int) string {
		var sb strings.Builder
		for i, v := range pos {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(strconv.Itoa(v))
		}
		return sb.String()
	}

	start := make([]int, len(reg.robots))
	for i, r := range reg.robots {
		start[i] = encodePos(r)
	}
	sort.Ints(start)

	isGoal := func(pos []int) bool {
		for _, id := range pos {
			p := decodePos(id)
			if reg.grid[p.r][p.c] != 'S' {
				return false
			}
		}
		return true
	}

	if isGoal(start) {
		return 0, true
	}

	visited := map[string]bool{encodeKey(start): true}
	queue := []stateNode{{positions: start, dist: 0}}

	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range day10Dirs {
			ordered := make([]day10Pos, len(cur.positions))
			for i, id := range cur.positions {
				ordered[i] = decodePos(id)
			}
			sort.Slice(ordered, func(i, j int) bool {
				a, b := ordered[i], ordered[j]
				switch {
				case d.r < 0:
					if a.r != b.r {
						return a.r < b.r
					}
					return a.c < b.c
				case d.r > 0:
					if a.r != b.r {
						return a.r > b.r
					}
					return a.c < b.c
				case d.c < 0:
					if a.c != b.c {
						return a.c < b.c
					}
					return a.r < b.r
				default:
					if a.c != b.c {
						return a.c > b.c
					}
					return a.r < b.r
				}
			})

			settled := make(map[int]bool, len(ordered))
			next := make([]int, len(ordered))
			for i, p := range ordered {
				nid := encodePos(p)
				nr, nc := p.r+d.r, p.c+d.c
				if nr >= 0 && nr < len(reg.grid) && nc >= 0 && nc < len(reg.grid[nr]) && reg.grid[nr][nc] != '#' {
					cand := encodePos(day10Pos{r: nr, c: nc})
					if !settled[cand] {
						nid = cand
					}
				}
				settled[nid] = true
				next[i] = nid
			}
			sort.Ints(next)

			if isGoal(next) {
				return cur.dist + 1, true
			}

			key := encodeKey(next)
			if !visited[key] {
				visited[key] = true
				queue = append(queue, stateNode{positions: next, dist: cur.dist + 1})
			}
		}
	}

	return 0, false
}

func TestSolveDay10Part2Sample(t *testing.T) {
	got, err := solveDay10Part2(context.Background(), day10SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11424" {
		t.Fatalf("got %q, want %q", got, "11424")
	}

	cases := []struct {
		name   string
		region string
		want   string
	}{
		{name: "region_1", region: day10SampleRegion1, want: "21"},
		{name: "region_2", region: day10SampleRegion2, want: "16"},
		{name: "region_3", region: day10SampleRegion3, want: "34"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotReg, err := solveDay10Part2(context.Background(), tc.region)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotReg != tc.want {
				t.Fatalf("got %q, want %q", gotReg, tc.want)
			}
		})
	}
}

func TestSolveDay10Part2MatchesBruteForceBFS(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "sample_region_1",
			input: day10SampleRegion1,
		},
		{
			name:  "sample_region_2",
			input: day10SampleRegion2,
		},
		{
			name:  "sample_region_3",
			input: day10SampleRegion3,
		},
		{
			name: "single_robot_maze",
			input: strings.Join([]string{
				"#######",
				"#@#...#",
				"#.#.#.#",
				"#...#S#",
				"#######",
			}, "\n"),
		},
		{
			name: "two_isolated_robots",
			input: strings.Join([]string{
				"###########",
				"#@..S#...S#",
				"#.###.###.#",
				"#....#...@#",
				"###########",
			}, "\n"),
		},
		{
			name: "two_identical_isolated_components",
			input: strings.Join([]string{
				"###########",
				"#@..S#@..S#",
				"#.#.#.#.#.#",
				"#...#.#...#",
				"###########",
			}, "\n"),
		},
		{
			name: "three_robots_two_identical_one_different",
			input: strings.Join([]string{
				"#################",
				"#@..S#@..S#...S.#",
				"#.#.#.#.#.#.###.#",
				"#...#.#...#.@...#",
				"#################",
			}, "\n"),
		},
		{
			name: "isolated_robot_leaves_and_reenters_shelter",
			input: strings.Join([]string{
				"#############",
				"#@..S.#@....#",
				"#####.#.###.#",
				"#.....#...S.#",
				"#############",
			}, "\n"),
		},
		{
			name: "isolated_component_multiple_shelters",
			input: strings.Join([]string{
				"###########",
				"#@..S#..S.#",
				"#.#.#.#.#.#",
				"#..S.#.@..#",
				"###########",
			}, "\n"),
		},
		{
			name:  "shared_corridor_chain_blocking_1",
			input: "#@.@.SS#",
		},
		{
			name:  "shared_corridor_chain_blocking_2",
			input: "#@@.SS#",
		},
		{
			name: "shared_2d_bumper_alignment",
			input: strings.Join([]string{
				"#######",
				"#@..@.#",
				"#.....#",
				"#.S..S#",
				"#######",
			}, "\n"),
		},
		{
			name: "shared_three_robots_single_component",
			input: strings.Join([]string{
				"########",
				"#@.@..@#",
				"#..#...#",
				"#SS.S..#",
				"########",
			}, "\n"),
		},
		{
			name: "mixed_shared_and_isolated_components",
			input: strings.Join([]string{
				"#################",
				"#@.@.S.S#@..#..S#",
				"#.......#.#.#.#.#",
				"#.......#.S.#.@.#",
				"#################",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			regs, err := parseDay10Regions(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			if len(regs) != 1 {
				t.Fatalf("expected 1 region, got %d", len(regs))
			}

			want, ok := bruteForceBroadcastRegion(t, regs[0])
			if !ok {
				t.Fatalf("test case %s unexpectedly unsolvable in brute force", tc.name)
			}
			got, err := solveDay10RegionPart2(context.Background(), regs[0])
			if err != nil {
				t.Fatalf("solveDay10RegionPart2 failed: %v", err)
			}
			if got != want {
				t.Fatalf("got %d, want %d\ngrid:\n%s", got, want, tc.input)
			}
		})
	}
}

func TestSolveDay10Part2AdaptiveTriplePDB(t *testing.T) {
	regs, err := parseDay10Regions(context.Background(), day10SampleRegion2)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	got, err := solveDay10RegionPart2WithTrigger(context.Background(), regs[0], 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 16 {
		t.Fatalf("got %d, want 16", got)
	}
}

func buildDistinctIsolatedRegion(count int) string {
	// Each isolated component has distinct walkable length >= 4 (up to 4 + count)
	// so deduplication keeps all of them distinct.
	maxWidth := 4 + count
	var lines []string
	for i := 0; i < count; i++ {
		w := 4 + i
		var sb strings.Builder
		sb.WriteByte('#')
		sb.WriteByte('@')
		for k := 0; k < w-3; k++ {
			sb.WriteByte('.')
		}
		sb.WriteByte('S')
		for k := w; k <= maxWidth; k++ {
			sb.WriteByte('#')
		}
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}

func TestSolveDay10Part2StatePackingPaths(t *testing.T) {
	t.Run("two_uint64_words", func(t *testing.T) {
		input := buildDistinctIsolatedRegion(20)
		got, err := solveDay10Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := strconv.Itoa(2 + 20 - 1)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("string_fallback_key", func(t *testing.T) {
		input := buildDistinctIsolatedRegion(30)
		got, err := solveDay10Part2(context.Background(), input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := strconv.Itoa(2 + 30 - 1)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestSolveDay10Part2BigProductOverflow(t *testing.T) {
	const singleCost10 = "#@.........S#"
	var sb strings.Builder
	for i := 0; i < 30; i++ {
		if i > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(singleCost10)
	}

	got, err := solveDay10Part2(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "1" + strings.Repeat("0", 30)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay10Part2ErrorsAndFormatting(t *testing.T) {
	t.Run("unsolvable_broadcast_opposite_corridors", func(t *testing.T) {
		input := strings.Join([]string{
			"#########",
			"#@.S#S.@#",
			"#########",
		}, "\n")
		if _, err := solveDay10Part2(context.Background(), input); err == nil {
			t.Fatalf("expected error for unsolvable broadcast region")
		}
	})

	t.Run("crlf_and_extra_blank_lines", func(t *testing.T) {
		crlf := "\r\n\r\n" +
			strings.ReplaceAll(day10SampleRegion1, "\n", "\r\n") +
			"\r\n\r\n   \r\n" +
			strings.ReplaceAll(day10SampleRegion2, "\n", "\r\n") +
			"\r\n\r\n"
		got, err := solveDay10Part2(context.Background(), crlf)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := fmt.Sprintf("%d", 21*16)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("empty_input", func(t *testing.T) {
		if _, err := solveDay10Part2(context.Background(), " \n\r\n\t "); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("invalid_character", func(t *testing.T) {
		if _, err := solveDay10Part2(context.Background(), "#@X.S#"); err == nil {
			t.Fatalf("expected error for invalid character")
		}
	})

	t.Run("no_robots", func(t *testing.T) {
		if _, err := solveDay10Part2(context.Background(), "#..S#"); err == nil {
			t.Fatalf("expected error for region without robots")
		}
	})

	t.Run("disconnected_component_insufficient_shelters", func(t *testing.T) {
		input := strings.Join([]string{
			"######",
			"#@@.S#",
			"######",
			"#...S#",
			"######",
		}, "\n")
		if _, err := solveDay10Part2(context.Background(), input); err == nil {
			t.Fatalf("expected error when component has 2 robots and 1 shelter")
		}
	})

	t.Run("canceled_context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay10Part2(ctx, day10SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	})
}

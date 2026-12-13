package y2021

import (
	"container/heap"
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day23SampleInput = `#############
#...........#
###B#C#B#D###
  #A#D#C#A#
  #########
`

func TestSolveDay23Part1Sample(t *testing.T) {
	got, err := solveDay23Part1(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12521" {
		t.Fatalf("got %q, want %q", got, "12521")
	}
}

func TestSolveDay23Part1IntermediateStates(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "already solved",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###A#B#C#D###",
				"  #A#B#C#D#",
				"  #########",
			}, "\n"),
			want: "0",
		},
		{
			name: "final single A move from hallway 9",
			input: strings.Join([]string{
				"#############",
				"#.........A.#",
				"###.#B#C#D###",
				"  #A#B#C#D#",
				"  #########",
			}, "\n"),
			want: "8",
		},
		{
			name: "two Ds and one A in hallway",
			input: strings.Join([]string{
				"#############",
				"#.....D.D.A.#",
				"###.#B#C#.###",
				"  #A#B#C#.#",
				"  #########",
			}, "\n"),
			want: "7008",
		},
		{
			name: "after first B move from sample",
			input: strings.Join([]string{
				"#############",
				"#...B.......#",
				"###B#C#.#D###",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
			want: "12481",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

type day23OracleNode struct {
	state day23State
	cost  int
}

type day23OracleHeap []day23OracleNode

func (h day23OracleHeap) Len() int           { return len(h) }
func (h day23OracleHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h day23OracleHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *day23OracleHeap) Push(x any)        { *h = append(*h, x.(day23OracleNode)) }
func (h *day23OracleHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// plainDijkstraDay23Part1 solves Day 23 Part 1 without heuristic or forced-home pruning
// to serve as an independent reference oracle in tests.
func plainDijkstraDay23Part1(t *testing.T, input string) string {
	t.Helper()
	start, err := parseDay23Input(input)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	goal := day23State{
		rooms: [4][2]uint8{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
	}
	roomHall := [4]int{2, 4, 6, 8}
	stepCost := [5]int{0, 1, 10, 100, 1000}

	dist := map[day23State]int{start: 0}
	pq := &day23OracleHeap{{state: start, cost: 0}}
	heap.Init(pq)

	relax := func(next day23State, newCost int) {
		if prev, ok := dist[next]; !ok || newCost < prev {
			dist[next] = newCost
			heap.Push(pq, day23OracleNode{state: next, cost: newCost})
		}
	}

	pathClear := func(hall [11]uint8, from, to int) bool {
		if from < to {
			for p := from + 1; p <= to; p++ {
				if hall[p] != 0 {
					return false
				}
			}
			return true
		}
		for p := from - 1; p >= to; p-- {
			if hall[p] != 0 {
				return false
			}
		}
		return true
	}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(day23OracleNode)
		if cur.cost > dist[cur.state] {
			continue
		}
		if cur.state == goal {
			return strconv.Itoa(cur.cost)
		}

		// Hallway -> destination room moves.
		for h := 0; h < 11; h++ {
			a := cur.state.hall[h]
			if a == 0 {
				continue
			}
			destRoom := int(a) - 1
			if cur.state.rooms[destRoom][0] != 0 {
				continue
			}
			if cur.state.rooms[destRoom][1] != 0 && cur.state.rooms[destRoom][1] != a {
				continue
			}
			destHall := roomHall[destRoom]
			if !pathClear(cur.state.hall, h, destHall) {
				continue
			}
			depth := 1
			if cur.state.rooms[destRoom][1] == a {
				depth = 0
			}
			steps := h - destHall
			if steps < 0 {
				steps = -steps
			}
			steps += depth + 1
			next := cur.state
			next.hall[h] = 0
			next.rooms[destRoom][depth] = a
			relax(next, cur.cost+steps*stepCost[a])
		}

		// Room -> hallway moves (for any room with an amphipod not yet permanently settled).
		for r := 0; r < 4; r++ {
			want := uint8(r + 1)
			r0, r1 := cur.state.rooms[r][0], cur.state.rooms[r][1]
			if (r0 == 0 && r1 == 0) || (r0 == 0 && r1 == want) || (r0 == want && r1 == want) {
				continue
			}
			srcDepth := 0
			a := r0
			if a == 0 {
				srcDepth = 1
				a = r1
			}
			startHall := roomHall[r]
			for p := startHall - 1; p >= 0; p-- {
				if cur.state.hall[p] != 0 {
					break
				}
				if p == 2 || p == 4 || p == 6 || p == 8 {
					continue
				}
				next := cur.state
				next.rooms[r][srcDepth] = 0
				next.hall[p] = a
				steps := (srcDepth + 1) + (startHall - p)
				relax(next, cur.cost+steps*stepCost[a])
			}
			for p := startHall + 1; p < 11; p++ {
				if cur.state.hall[p] != 0 {
					break
				}
				if p == 2 || p == 4 || p == 6 || p == 8 {
					continue
				}
				next := cur.state
				next.rooms[r][srcDepth] = 0
				next.hall[p] = a
				steps := (srcDepth + 1) + (p - startHall)
				relax(next, cur.cost+steps*stepCost[a])
			}
		}
	}

	t.Fatalf("oracle found no solution for input:\n%s", input)
	return ""
}

func TestSolveDay23Part1MatchesPlainDijkstra(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "sample input",
			input: day23SampleInput,
		},
		{
			name: "already organized",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###A#B#C#D###",
				"  #A#B#C#D#",
				"  #########",
			}, "\n"),
		},
		{
			name: "reversed rooms",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###D#C#B#A###",
				"  #D#C#B#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "own-type blocking foreign amphipod below",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###A#B#C#D###",
				"  #B#A#D#C#",
				"  #########",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay23Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := plainDijkstraDay23Part1(t, tc.input)
			if got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestSolveDay23Part1WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  #############  \r\n" +
		"\r\n  #...........#\r\n" +
		"###B#C#B#D###  \r\n" +
		"    #A#D#C#A#\r\n" +
		"  #########  \r\n\r\n"

	got, err := solveDay23Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12521" {
		t.Fatalf("got %q, want %q", got, "12521")
	}
}

func TestSolveDay23Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "  \n\t\r\n  "},
		{
			name: "too few lines",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###B#C#B#D###",
				"  #########",
			}, "\n"),
		},
		{
			name: "too many lines",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###B#C#B#D###",
				"  #A#D#C#A#",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "malformed top wall",
			input: strings.Join([]string{
				"############",
				"#...........#",
				"###B#C#B#D###",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "malformed room border",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"##.B#C#B#D###",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "malformed bottom wall",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###B#C#B#D###",
				"  #A#D#C#A#",
				"  ########.",
			}, "\n"),
		},
		{
			name: "invalid character",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###B#C#B#E###",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "wrong amphipod counts",
			input: strings.Join([]string{
				"#############",
				"#...........#",
				"###A#C#B#D###",
				"  #A#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "amphipod standing on room entrance in hallway",
			input: strings.Join([]string{
				"#############",
				"#..A........#",
				"###B#C#B#D###",
				"  #.#D#C#A#",
				"  #########",
			}, "\n"),
		},
		{
			name: "floating amphipod in room",
			input: strings.Join([]string{
				"#############",
				"#A..........#",
				"###B#C#B#D###",
				"  #.#D#C#A#",
				"  #########",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay23Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay23Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay23Part1(ctx, day23SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay23RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 23, 1) to be registered")
	}

	got, err := fn(context.Background(), day23SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12521" {
		t.Fatalf("got %q, want %q", got, "12521")
	}
}

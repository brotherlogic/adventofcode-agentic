package y2021

import (
	"container/heap"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 23, 1, solveDay23Part1)
}

var (
	day23RoomHallway = [4]int{2, 4, 6, 8}
	day23StepEnergy  = [5]int{0, 1, 10, 100, 1000}
	day23GoalState   = day23State{
		rooms: [4][2]uint8{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
	}
)

type day23State struct {
	hall  [11]uint8
	rooms [4][2]uint8
}

type day23HeapItem struct {
	state day23State
	g     int
	f     int
}

type day23MinHeap []day23HeapItem

func (h day23MinHeap) Len() int { return len(h) }
func (h day23MinHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	return h[i].g > h[j].g
}
func (h day23MinHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *day23MinHeap) Push(x any)   { *h = append(*h, x.(day23HeapItem)) }
func (h *day23MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func day23Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func day23IsEntrance(pos int) bool {
	return pos == 2 || pos == 4 || pos == 6 || pos == 8
}

func parseDay23Cell(ch byte) (uint8, error) {
	switch ch {
	case '.':
		return 0, nil
	case 'A':
		return 1, nil
	case 'B':
		return 2, nil
	case 'C':
		return 3, nil
	case 'D':
		return 4, nil
	default:
		return 0, fmt.Errorf("y2021 day23: invalid burrow cell %q", ch)
	}
}

func parseDay23Input(input string) (day23State, error) {
	rawLines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line != "" {
			lines = append(lines, line)
		}
	}

	if len(lines) != 5 {
		return day23State{}, fmt.Errorf("y2021 day23: expected 5 non-empty lines, got %d", len(lines))
	}
	if lines[0] != "#############" {
		return day23State{}, fmt.Errorf("y2021 day23: invalid top wall %q", lines[0])
	}
	if len(lines[1]) != 13 || lines[1][0] != '#' || lines[1][12] != '#' {
		return day23State{}, fmt.Errorf("y2021 day23: invalid hallway line %q", lines[1])
	}
	if len(lines[2]) != 13 {
		return day23State{}, fmt.Errorf("y2021 day23: invalid upper room line %q", lines[2])
	}
	for _, wallIdx := range [...]int{0, 1, 2, 4, 6, 8, 10, 11, 12} {
		if lines[2][wallIdx] != '#' {
			return day23State{}, fmt.Errorf("y2021 day23: invalid upper room border %q", lines[2])
		}
	}
	if len(lines[3]) != 9 {
		return day23State{}, fmt.Errorf("y2021 day23: invalid lower room line %q", lines[3])
	}
	for _, wallIdx := range [...]int{0, 2, 4, 6, 8} {
		if lines[3][wallIdx] != '#' {
			return day23State{}, fmt.Errorf("y2021 day23: invalid lower room border %q", lines[3])
		}
	}
	if lines[4] != "#########" {
		return day23State{}, fmt.Errorf("y2021 day23: invalid bottom wall %q", lines[4])
	}

	var st day23State
	var counts [5]int

	for h := 0; h < 11; h++ {
		cell, err := parseDay23Cell(lines[1][h+1])
		if err != nil {
			return day23State{}, err
		}
		if cell != 0 && day23IsEntrance(h) {
			return day23State{}, fmt.Errorf("y2021 day23: amphipod cannot occupy entrance hallway slot %d", h)
		}
		st.hall[h] = cell
		counts[cell]++
	}

	for r := 0; r < 4; r++ {
		top, err := parseDay23Cell(lines[2][3+2*r])
		if err != nil {
			return day23State{}, err
		}
		bottom, err := parseDay23Cell(lines[3][1+2*r])
		if err != nil {
			return day23State{}, err
		}
		if top != 0 && bottom == 0 {
			return day23State{}, fmt.Errorf("y2021 day23: floating amphipod in room %d", r)
		}
		st.rooms[r][0] = top
		st.rooms[r][1] = bottom
		counts[top]++
		counts[bottom]++
	}

	for a := 1; a <= 4; a++ {
		if counts[a] != 2 {
			return day23State{}, fmt.Errorf("y2021 day23: expected 2 amphipods of type %c, got %d", 'A'+a-1, counts[a])
		}
	}

	return st, nil
}

func day23Heuristic(st day23State) int {
	h := 0

	for r := 0; r < 4; r++ {
		want := uint8(r + 1)
		settledFrom := 2
		for d := 1; d >= 0; d-- {
			if st.rooms[r][d] == want {
				settledFrom = d
			} else {
				break
			}
		}

		unsettledCount := settledFrom
		h += day23StepEnergy[r+1] * (unsettledCount * (unsettledCount + 1) / 2)

		for d := 0; d < settledFrom; d++ {
			a := st.rooms[r][d]
			if a == 0 {
				continue
			}
			dest := int(a) - 1
			horiz := 2
			if r != dest {
				horiz = day23Abs(day23RoomHallway[r] - day23RoomHallway[dest])
			}
			h += day23StepEnergy[a] * (d + 1 + horiz)
		}
	}

	for pos := 0; pos < 11; pos++ {
		a := st.hall[pos]
		if a == 0 {
			continue
		}
		dest := int(a) - 1
		h += day23StepEnergy[a] * day23Abs(pos-day23RoomHallway[dest])
	}

	return h
}

func day23HallwayPathClear(hall [11]uint8, from, to int) bool {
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

func day23RoomTargetDepth(room [2]uint8, amph uint8) int {
	for d := 0; d < 2; d++ {
		if room[d] != 0 && room[d] != amph {
			return -1
		}
	}
	for d := 1; d >= 0; d-- {
		if room[d] == 0 {
			return d
		}
	}
	return -1
}

func day23RoomHasForeign(room [2]uint8, roomIdx int) bool {
	want := uint8(roomIdx + 1)
	for d := 0; d < 2; d++ {
		if room[d] != 0 && room[d] != want {
			return true
		}
	}
	return false
}

func solveDay23MinEnergy(ctx context.Context, start day23State) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	dist := map[day23State]int{start: 0}
	pq := &day23MinHeap{{state: start, g: 0, f: day23Heuristic(start)}}
	heap.Init(pq)

	relax := func(next day23State, newG int) {
		if prev, ok := dist[next]; !ok || newG < prev {
			dist[next] = newG
			heap.Push(pq, day23HeapItem{
				state: next,
				g:     newG,
				f:     newG + day23Heuristic(next),
			})
		}
	}

	iter := 0
	for pq.Len() > 0 {
		iter++
		if iter&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := heap.Pop(pq).(day23HeapItem)
		if cur.g > dist[cur.state] {
			continue
		}
		if cur.state == day23GoalState {
			return cur.g, nil
		}

		// Forced-home move 1: hallway amphipod moving directly into its destination room.
		movedHome := false
		for pos := 0; pos < 11; pos++ {
			a := cur.state.hall[pos]
			if a == 0 {
				continue
			}
			destRoom := int(a) - 1
			targetDepth := day23RoomTargetDepth(cur.state.rooms[destRoom], a)
			if targetDepth < 0 {
				continue
			}
			destHall := day23RoomHallway[destRoom]
			if !day23HallwayPathClear(cur.state.hall, pos, destHall) {
				continue
			}
			steps := day23Abs(pos-destHall) + targetDepth + 1
			next := cur.state
			next.hall[pos] = 0
			next.rooms[destRoom][targetDepth] = a
			relax(next, cur.g+steps*day23StepEnergy[a])
			movedHome = true
			break
		}
		if movedHome {
			continue
		}

		// Forced-home move 2: top amphipod in a non-destination room moving directly home.
		for r := 0; r < 4; r++ {
			srcDepth := -1
			var a uint8
			if cur.state.rooms[r][0] != 0 {
				srcDepth = 0
				a = cur.state.rooms[r][0]
			} else if cur.state.rooms[r][1] != 0 {
				srcDepth = 1
				a = cur.state.rooms[r][1]
			}
			if srcDepth < 0 {
				continue
			}
			destRoom := int(a) - 1
			if destRoom == r {
				continue
			}
			targetDepth := day23RoomTargetDepth(cur.state.rooms[destRoom], a)
			if targetDepth < 0 {
				continue
			}
			srcHall := day23RoomHallway[r]
			destHall := day23RoomHallway[destRoom]
			if !day23HallwayPathClear(cur.state.hall, srcHall, destHall) {
				continue
			}
			steps := (srcDepth + 1) + day23Abs(srcHall-destHall) + (targetDepth + 1)
			next := cur.state
			next.rooms[r][srcDepth] = 0
			next.rooms[destRoom][targetDepth] = a
			relax(next, cur.g+steps*day23StepEnergy[a])
			movedHome = true
			break
		}
		if movedHome {
			continue
		}

		// Room -> hallway moves for rooms still containing a foreign amphipod.
		for r := 0; r < 4; r++ {
			if !day23RoomHasForeign(cur.state.rooms[r], r) {
				continue
			}
			srcDepth := 0
			a := cur.state.rooms[r][0]
			if a == 0 {
				srcDepth = 1
				a = cur.state.rooms[r][1]
			}
			startHall := day23RoomHallway[r]

			for p := startHall - 1; p >= 0; p-- {
				if cur.state.hall[p] != 0 {
					break
				}
				if day23IsEntrance(p) {
					continue
				}
				steps := (srcDepth + 1) + (startHall - p)
				next := cur.state
				next.rooms[r][srcDepth] = 0
				next.hall[p] = a
				relax(next, cur.g+steps*day23StepEnergy[a])
			}

			for p := startHall + 1; p < 11; p++ {
				if cur.state.hall[p] != 0 {
					break
				}
				if day23IsEntrance(p) {
					continue
				}
				steps := (srcDepth + 1) + (p - startHall)
				next := cur.state
				next.rooms[r][srcDepth] = 0
				next.hall[p] = a
				relax(next, cur.g+steps*day23StepEnergy[a])
			}
		}
	}

	return 0, fmt.Errorf("y2021 day23: no solution found")
}

func solveDay23Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	start, err := parseDay23Input(input)
	if err != nil {
		return "", err
	}
	energy, err := solveDay23MinEnergy(ctx, start)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(energy), nil
}

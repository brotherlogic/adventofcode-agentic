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
	registry.Register(2021, 23, 2, solveDay23Part2)
}

var (
	day23RoomHallway = [4]int{2, 4, 6, 8}
	day23StepEnergy  = [5]int{0, 1, 10, 100, 1000}
	day23Part2Insert = [4][2]uint8{
		{4, 4}, // D, D
		{3, 2}, // C, B
		{2, 1}, // B, A
		{1, 3}, // A, C
	}
)

type day23State struct {
	hall  [11]uint8
	rooms [4][4]uint8
}

func day23GoalState(depth int) day23State {
	var goal day23State
	for r := 0; r < 4; r++ {
		for d := 0; d < depth; d++ {
			goal.rooms[r][d] = uint8(r + 1)
		}
	}
	return goal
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

func parseDay23State(input string, depth int) (day23State, error) {
	if depth < 1 || depth > 4 {
		return day23State{}, fmt.Errorf("y2021 day23: unsupported room depth %d", depth)
	}

	rawLines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(rawLines))
	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line != "" {
			lines = append(lines, line)
		}
	}

	expectedLines := depth + 3
	if len(lines) != expectedLines {
		return day23State{}, fmt.Errorf("y2021 day23: expected %d non-empty lines, got %d", expectedLines, len(lines))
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
	for d := 1; d < depth; d++ {
		row := lines[2+d]
		if len(row) != 9 {
			return day23State{}, fmt.Errorf("y2021 day23: invalid lower room line %q", row)
		}
		for _, wallIdx := range [...]int{0, 2, 4, 6, 8} {
			if row[wallIdx] != '#' {
				return day23State{}, fmt.Errorf("y2021 day23: invalid lower room border %q", row)
			}
		}
	}
	if lines[depth+2] != "#########" {
		return day23State{}, fmt.Errorf("y2021 day23: invalid bottom wall %q", lines[depth+2])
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
		st.rooms[r][0] = top
		counts[top]++

		seenAmph := top != 0
		for d := 1; d < depth; d++ {
			cell, err := parseDay23Cell(lines[2+d][1+2*r])
			if err != nil {
				return day23State{}, err
			}
			if seenAmph && cell == 0 {
				return day23State{}, fmt.Errorf("y2021 day23: floating amphipod in room %d", r)
			}
			if cell != 0 {
				seenAmph = true
			}
			st.rooms[r][d] = cell
			counts[cell]++
		}
	}

	for a := 1; a <= 4; a++ {
		if counts[a] != depth {
			return day23State{}, fmt.Errorf("y2021 day23: expected %d amphipods of type %c, got %d", depth, 'A'+a-1, counts[a])
		}
	}

	return st, nil
}

func parseDay23Input(input string) (day23State, error) {
	return parseDay23State(input, 2)
}

func unfoldDay23Part2(folded day23State) (day23State, error) {
	out := day23State{hall: folded.hall}
	for r := 0; r < 4; r++ {
		if folded.rooms[r][1] == 0 {
			return day23State{}, fmt.Errorf("y2021 day23: cannot unfold empty lower room %d", r)
		}
		out.rooms[r] = [4]uint8{
			folded.rooms[r][0],
			day23Part2Insert[r][0],
			day23Part2Insert[r][1],
			folded.rooms[r][1],
		}
	}
	return out, nil
}

func day23Heuristic(st day23State, depth int) int {
	h := 0

	for r := 0; r < 4; r++ {
		want := uint8(r + 1)
		settledFrom := depth
		for d := depth - 1; d >= 0; d-- {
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

func day23RoomTargetDepth(room [4]uint8, amph uint8, depth int) int {
	for d := 0; d < depth; d++ {
		if room[d] != 0 && room[d] != amph {
			return -1
		}
	}
	for d := depth - 1; d >= 0; d-- {
		if room[d] == 0 {
			return d
		}
	}
	return -1
}

func day23RoomHasForeign(room [4]uint8, roomIdx, depth int) bool {
	want := uint8(roomIdx + 1)
	for d := 0; d < depth; d++ {
		if room[d] != 0 && room[d] != want {
			return true
		}
	}
	return false
}

func day23TopAmphipod(room [4]uint8, depth int) (int, uint8) {
	for d := 0; d < depth; d++ {
		if room[d] != 0 {
			return d, room[d]
		}
	}
	return -1, 0
}

func solveDay23MinEnergy(ctx context.Context, start day23State, depth int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	goal := day23GoalState(depth)
	dist := map[day23State]int{start: 0}
	pq := &day23MinHeap{{state: start, g: 0, f: day23Heuristic(start, depth)}}
	heap.Init(pq)

	relax := func(next day23State, newG int) {
		if prev, ok := dist[next]; !ok || newG < prev {
			dist[next] = newG
			heap.Push(pq, day23HeapItem{
				state: next,
				g:     newG,
				f:     newG + day23Heuristic(next, depth),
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
		if cur.state == goal {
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
			targetDepth := day23RoomTargetDepth(cur.state.rooms[destRoom], a, depth)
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
			srcDepth, a := day23TopAmphipod(cur.state.rooms[r], depth)
			if srcDepth < 0 {
				continue
			}
			destRoom := int(a) - 1
			if destRoom == r {
				continue
			}
			targetDepth := day23RoomTargetDepth(cur.state.rooms[destRoom], a, depth)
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
			if !day23RoomHasForeign(cur.state.rooms[r], r, depth) {
				continue
			}
			srcDepth, a := day23TopAmphipod(cur.state.rooms[r], depth)
			if srcDepth < 0 {
				continue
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
	energy, err := solveDay23MinEnergy(ctx, start, 2)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(energy), nil
}

func solveDay23Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	folded, err := parseDay23Input(input)
	if err != nil {
		return "", err
	}
	start, err := unfoldDay23Part2(folded)
	if err != nil {
		return "", err
	}
	energy, err := solveDay23MinEnergy(ctx, start, 4)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(energy), nil
}

package y2018

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day15InitialHP         = 200
	day15DefaultAttack     = 3
	day15MinPart2ElfAttack = 4
)

func init() {
	registry.Register(2018, 15, 1, solveDay15Part1)
	registry.Register(2018, 15, 2, solveDay15Part2)
}

type day15Unit struct {
	kind  byte
	pos   int
	hp    int
	atk   int
	alive bool
}

type day15BFSNode struct {
	pos       int
	dist      int
	firstStep int
}

type day15Arena struct {
	rows   int
	cols   int
	walls  []bool
	unitAt []int
	units  []day15Unit

	// Reusable scratch state for round simulation and BFS.
	order        []int
	visited      []int
	visitStamp   int
	inRange      []int
	inRangeStamp int
	queue        []day15BFSNode
}

func parseDay15Input(input string) (*day15Arena, error) {
	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	start := 0
	for start < len(rawLines) && strings.TrimSpace(rawLines[start]) == "" {
		start++
	}
	end := len(rawLines)
	for end > start && strings.TrimSpace(rawLines[end-1]) == "" {
		end--
	}
	if start >= end {
		return nil, fmt.Errorf("y2018 day15: empty input")
	}

	lines := rawLines[start:end]
	rows := len(lines)
	cols := len(lines[0])
	if cols == 0 {
		return nil, fmt.Errorf("y2018 day15: empty map row")
	}

	totalCells := rows * cols
	walls := make([]bool, totalCells)
	unitAt := make([]int, totalCells)
	for i := range unitAt {
		unitAt[i] = -1
	}
	var units []day15Unit

	for r, line := range lines {
		if line == "" {
			return nil, fmt.Errorf("y2018 day15: empty interior line at row %d", r)
		}
		if len(line) != cols {
			return nil, fmt.Errorf("y2018 day15: jagged row %d length %d (expected %d)", r, len(line), cols)
		}
		rowOffset := r * cols
		for c := range cols {
			pos := rowOffset + c
			ch := line[c]
			switch ch {
			case '#':
				walls[pos] = true
			case '.':
			case 'E', 'G':
				unitAt[pos] = len(units)
				units = append(units, day15Unit{
					kind:  ch,
					pos:   pos,
					hp:    day15InitialHP,
					atk:   day15DefaultAttack,
					alive: true,
				})
			default:
				return nil, fmt.Errorf("y2018 day15: unexpected character %q at (%d, %d)", ch, r, c)
			}
		}
	}

	if len(units) == 0 {
		return nil, fmt.Errorf("y2018 day15: map contains no units")
	}

	return &day15Arena{
		rows:    rows,
		cols:    cols,
		walls:   walls,
		unitAt:  unitAt,
		units:   units,
		order:   make([]int, 0, len(units)),
		visited: make([]int, totalCells),
		inRange: make([]int, totalCells),
		queue:   make([]day15BFSNode, 0, totalCells),
	}, nil
}

// appendNeighbors writes orthogonal neighbors of pos in reading order (up, left, right, down).
func (a *day15Arena) appendNeighbors(pos int, buf *[4]int) int {
	n := 0
	r, c := pos/a.cols, pos%a.cols
	if r > 0 {
		buf[n] = pos - a.cols
		n++
	}
	if c > 0 {
		buf[n] = pos - 1
		n++
	}
	if c+1 < a.cols {
		buf[n] = pos + 1
		n++
	}
	if r+1 < a.rows {
		buf[n] = pos + a.cols
		n++
	}
	return n
}

func (a *day15Arena) hasLivingEnemy(kind byte) bool {
	for i := range a.units {
		if a.units[i].alive && a.units[i].kind != kind {
			return true
		}
	}
	return false
}

func (a *day15Arena) findAttackTarget(pos int, myKind byte) int {
	var nbrs [4]int
	n := a.appendNeighbors(pos, &nbrs)
	bestID := -1
	bestHP := 0
	for i := range n {
		uid := a.unitAt[nbrs[i]]
		if uid < 0 {
			continue
		}
		target := &a.units[uid]
		if !target.alive || target.kind == myKind {
			continue
		}
		if bestID == -1 || target.hp < bestHP {
			bestID = uid
			bestHP = target.hp
		}
	}
	return bestID
}

func (a *day15Arena) chooseNextStep(startPos int, myKind byte) (int, bool) {
	a.inRangeStamp++
	hasInRange := false
	var nbrs [4]int

	for i := range a.units {
		enemy := &a.units[i]
		if !enemy.alive || enemy.kind == myKind {
			continue
		}
		n := a.appendNeighbors(enemy.pos, &nbrs)
		for j := range n {
			npos := nbrs[j]
			if !a.walls[npos] && a.unitAt[npos] == -1 {
				a.inRange[npos] = a.inRangeStamp
				hasInRange = true
			}
		}
	}
	if !hasInRange {
		return -1, false
	}

	a.visitStamp++
	a.visited[startPos] = a.visitStamp
	a.queue = a.queue[:0]

	n := a.appendNeighbors(startPos, &nbrs)
	for i := range n {
		npos := nbrs[i]
		if !a.walls[npos] && a.unitAt[npos] == -1 {
			a.visited[npos] = a.visitStamp
			a.queue = append(a.queue, day15BFSNode{
				pos:       npos,
				dist:      1,
				firstStep: npos,
			})
		}
	}

	bestDist := -1
	bestTarget := -1
	bestStep := -1

	for head := 0; head < len(a.queue); head++ {
		cur := a.queue[head]
		if bestDist != -1 && cur.dist > bestDist {
			break
		}
		if a.inRange[cur.pos] == a.inRangeStamp {
			if bestDist == -1 || cur.pos < bestTarget {
				bestDist = cur.dist
				bestTarget = cur.pos
				bestStep = cur.firstStep
			}
		}
		if bestDist != -1 && cur.dist == bestDist {
			continue
		}

		m := a.appendNeighbors(cur.pos, &nbrs)
		for i := range m {
			npos := nbrs[i]
			if !a.walls[npos] && a.unitAt[npos] == -1 && a.visited[npos] != a.visitStamp {
				a.visited[npos] = a.visitStamp
				a.queue = append(a.queue, day15BFSNode{
					pos:       npos,
					dist:      cur.dist + 1,
					firstStep: cur.firstStep,
				})
			}
		}
	}

	if bestDist == -1 {
		return -1, false
	}
	return bestStep, true
}

func stepDay15Round(a *day15Arena) (combatEnded bool, progressed bool) {
	combatEnded, progressed, _ = stepDay15RoundWithOptions(a, false)
	return combatEnded, progressed
}

func stepDay15RoundWithOptions(a *day15Arena, stopOnElfDeath bool) (combatEnded bool, progressed bool, elfDied bool) {
	a.order = a.order[:0]
	for i := range a.units {
		if a.units[i].alive {
			a.order = append(a.order, i)
		}
	}
	slices.SortFunc(a.order, func(i, j int) int {
		return cmp.Compare(a.units[i].pos, a.units[j].pos)
	})

	for _, uid := range a.order {
		u := &a.units[uid]
		if !u.alive {
			continue
		}
		if !a.hasLivingEnemy(u.kind) {
			return true, progressed, false
		}

		targetID := a.findAttackTarget(u.pos, u.kind)
		if targetID == -1 {
			if nextPos, ok := a.chooseNextStep(u.pos, u.kind); ok {
				a.unitAt[u.pos] = -1
				u.pos = nextPos
				a.unitAt[nextPos] = uid
				progressed = true
				targetID = a.findAttackTarget(u.pos, u.kind)
			}
		}

		if targetID != -1 {
			progressed = true
			target := &a.units[targetID]
			target.hp -= u.atk
			if target.hp <= 0 {
				target.alive = false
				a.unitAt[target.pos] = -1
				if stopOnElfDeath && target.kind == 'E' {
					return false, true, true
				}
			}
		}
	}

	return false, progressed, false
}

func simulateDay15(ctx context.Context, a *day15Arena) (rounds int, totalHP int, err error) {
	rounds, totalHP, _, err = simulateDay15WithOptions(ctx, a, false)
	return rounds, totalHP, err
}

func simulateDay15WithOptions(ctx context.Context, a *day15Arena, stopOnElfDeath bool) (rounds int, totalHP int, elfDied bool, err error) {
	for {
		if err := ctx.Err(); err != nil {
			return 0, 0, false, err
		}

		ended, progressed, died := stepDay15RoundWithOptions(a, stopOnElfDeath)
		if died {
			return 0, 0, true, nil
		}
		if ended {
			hpSum := 0
			for i := range a.units {
				if a.units[i].alive {
					hpSum += a.units[i].hp
				}
			}
			return rounds, hpSum, false, nil
		}
		if !progressed {
			return 0, 0, false, fmt.Errorf("y2018 day15: combat stalemated with unreachable enemies")
		}
		rounds++
	}
}

func (a *day15Arena) reset(initialUnits []day15Unit, elfAttack int) {
	for i := range a.unitAt {
		a.unitAt[i] = -1
	}
	for i, u := range initialUnits {
		atk := day15DefaultAttack
		if u.kind == 'E' {
			atk = elfAttack
		}
		a.units[i] = day15Unit{
			kind:  u.kind,
			pos:   u.pos,
			hp:    day15InitialHP,
			atk:   atk,
			alive: true,
		}
		a.unitAt[u.pos] = i
	}
}

func findMinElfAttackOutcome(ctx context.Context, arena *day15Arena) (elfAttack int, rounds int, totalHP int, err error) {
	elfCount := 0
	for i := range arena.units {
		if arena.units[i].kind == 'E' {
			elfCount++
		}
	}
	if elfCount == 0 {
		return 0, 0, 0, fmt.Errorf("y2018 day15: map contains no elves")
	}

	initialUnits := slices.Clone(arena.units)
	// Linear search is required because Elf survival is non-monotonic with respect to attack power.
	for atk := day15MinPart2ElfAttack; atk <= day15InitialHP; atk++ {
		if err := ctx.Err(); err != nil {
			return 0, 0, 0, err
		}
		arena.reset(initialUnits, atk)
		rounds, totalHP, elfDied, err := simulateDay15WithOptions(ctx, arena, true)
		if err != nil {
			return 0, 0, 0, err
		}
		if !elfDied {
			return atk, rounds, totalHP, nil
		}
	}

	return 0, 0, 0, fmt.Errorf("y2018 day15: elves cannot win without losses")
}

func renderDay15(a *day15Arena) string {
	var sb strings.Builder
	sb.Grow(a.rows * (a.cols + 1))
	for r := range a.rows {
		rowOffset := r * a.cols
		for c := range a.cols {
			pos := rowOffset + c
			switch {
			case a.walls[pos]:
				sb.WriteByte('#')
			case a.unitAt[pos] >= 0:
				sb.WriteByte(a.units[a.unitAt[pos]].kind)
			default:
				sb.WriteByte('.')
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

func solveDay15Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	arena, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	rounds, totalHP, err := simulateDay15(ctx, arena)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(rounds * totalHP), nil
}

func solveDay15Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	arena, err := parseDay15Input(input)
	if err != nil {
		return "", err
	}

	_, rounds, totalHP, err := findMinElfAttackOutcome(ctx, arena)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(rounds * totalHP), nil
}

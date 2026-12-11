package y2019

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day25MaxASCII            = 127
	day25MaxStepsPerCommand  = 2_000_000
	day25MaxOutputBytes      = 65536
	day25MaxExplorationSteps = 5000
	day25MaxItems            = 20
	day25SensorSentinel      = "Pressure-Sensitive Floor"
)

var (
	day25TypingPasswordRe  = regexp.MustCompile(`(?i)typing\s+(\d+)\s+on\s+the\s+keypad`)
	day25AirlockPasswordRe = regexp.MustCompile(`(?i)(?:password|code)[^0-9\n]{0,40}(\d+)`)
	day25DigitsRe          = regexp.MustCompile(`\d+`)
)

func init() {
	registry.Register(2019, 25, 1, solveDay25Part1)
}

type day25RunResult struct {
	output          string
	waitingForInput bool
	halted          bool
	limitExceeded   bool
}

// day25VM wraps an Intcode VM with pause-on-input and deep-cloning support.
type day25VM struct {
	vm     *day09IntcodeVM
	halted bool
}

func newDay25VM(program []int64) (*day25VM, error) {
	vm, err := newDay09IntcodeVM(program)
	if err != nil {
		return nil, fmt.Errorf("y2019 day25: %w", err)
	}
	return &day25VM{vm: vm}, nil
}

func (d *day25VM) clone() *day25VM {
	return &day25VM{
		vm:     cloneDay15VM(d.vm),
		halted: d.halted,
	}
}

func (d *day25VM) sendCommand(ctx context.Context, cmd string) (day25RunResult, error) {
	if cmd != "" && !strings.HasSuffix(cmd, "\n") {
		cmd += "\n"
	}
	return d.run(ctx, cmd, day25MaxStepsPerCommand, day25MaxOutputBytes)
}

func (d *day25VM) run(ctx context.Context, input string, maxSteps, maxOut int) (day25RunResult, error) {
	if err := ctx.Err(); err != nil {
		return day25RunResult{}, err
	}
	if d.halted {
		return day25RunResult{halted: true}, nil
	}

	vm := d.vm
	inputIdx := 0
	var out strings.Builder

	for steps := 0; steps < maxSteps; steps++ {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day25RunResult{}, err
			}
		}

		inst, err := vm.readMem(vm.ip)
		if err != nil {
			return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
		}
		if inst < 0 {
			return day25RunResult{}, fmt.Errorf("y2019 day25: negative instruction %d at ip=%d", inst, vm.ip)
		}

		opcode := inst % 100
		modes := inst / 100

		switch opcode {
		case 99:
			if modes != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: invalid halt instruction %d at ip=%d", inst, vm.ip)
			}
			d.halted = true
			return day25RunResult{output: out.String(), halted: true}, nil

		case 1, 2, 7, 8:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			mode3 := (modes / 100) % 10
			if modes/1000 != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			dst, err := vm.resolveWriteAddr(3, mode3)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}

			var res int64
			switch opcode {
			case 1:
				res = v1 + v2
			case 2:
				res = v1 * v2
			case 7:
				if v1 < v2 {
					res = 1
				}
			case 8:
				if v1 == v2 {
					res = 1
				}
			}
			if err := vm.writeMem(dst, res); err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			vm.ip += 4

		case 5, 6:
			mode1 := modes % 10
			mode2 := (modes / 10) % 10
			if modes/100 != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}

			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			v2, err := vm.readParam(2, mode2)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}

			if (opcode == 5 && v1 != 0) || (opcode == 6 && v1 == 0) {
				if v2 < 0 {
					return day25RunResult{}, fmt.Errorf("y2019 day25: negative jump target %d at ip=%d", v2, vm.ip)
				}
				vm.ip = v2
			} else {
				vm.ip += 3
			}

		case 3:
			mode1 := modes % 10
			if modes/10 != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			if inputIdx >= len(input) {
				return day25RunResult{output: out.String(), waitingForInput: true}, nil
			}
			dst, err := vm.resolveWriteAddr(1, mode1)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			if err := vm.writeMem(dst, int64(input[inputIdx])); err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			inputIdx++
			vm.ip += 2

		case 4:
			mode1 := modes % 10
			if modes/10 != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			if v1 < 0 || v1 > day25MaxASCII {
				return day25RunResult{}, fmt.Errorf("y2019 day25: non-ASCII output %d at ip=%d", v1, vm.ip)
			}
			vm.ip += 2
			out.WriteByte(byte(v1))
			if out.Len() >= maxOut {
				return day25RunResult{output: out.String(), limitExceeded: true}, nil
			}

		case 9:
			mode1 := modes % 10
			if modes/10 != 0 {
				return day25RunResult{}, fmt.Errorf("y2019 day25: unexpected mode digits in instruction %d at ip=%d", inst, vm.ip)
			}
			v1, err := vm.readParam(1, mode1)
			if err != nil {
				return day25RunResult{}, fmt.Errorf("y2019 day25: %w", err)
			}
			vm.relBase += v1
			vm.ip += 2

		default:
			return day25RunResult{}, fmt.Errorf("y2019 day25: unknown opcode %d at ip=%d", opcode, vm.ip)
		}
	}

	return day25RunResult{output: out.String(), limitExceeded: true}, nil
}

type day25RoomView struct {
	name  string
	doors []string
	items []string
}

func parseDay25RoomViews(output string) []day25RoomView {
	const (
		sectionNone = iota
		sectionDoors
		sectionItems
	)

	var views []day25RoomView
	section := sectionNone

	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if strings.HasPrefix(line, "== ") && strings.HasSuffix(line, " ==") && len(line) > 6 {
			views = append(views, day25RoomView{
				name: strings.TrimSpace(line[3 : len(line)-3]),
			})
			section = sectionNone
			continue
		}
		if len(views) == 0 {
			continue
		}

		switch {
		case line == "Doors here lead:":
			section = sectionDoors
		case line == "Items here:":
			section = sectionItems
		case strings.HasPrefix(line, "- "):
			entry := strings.TrimSpace(line[2:])
			if entry == "" {
				continue
			}
			cur := &views[len(views)-1]
			switch section {
			case sectionDoors:
				cur.doors = append(cur.doors, entry)
			case sectionItems:
				cur.items = append(cur.items, entry)
			}
		default:
			section = sectionNone
		}
	}

	return views
}

func extractDay25Password(output string, halted bool) (string, bool) {
	lower := strings.ToLower(output)
	if strings.Contains(lower, "alert!") || strings.Contains(lower, "ejected back to") {
		return "", false
	}

	if m := day25TypingPasswordRe.FindStringSubmatch(output); len(m) == 2 {
		return m[1], true
	}
	if m := day25AirlockPasswordRe.FindStringSubmatch(output); len(m) == 2 {
		return m[1], true
	}

	if halted && (strings.Contains(lower, "analysis complete") ||
		strings.Contains(lower, "you may proceed") ||
		strings.Contains(lower, "main airlock") ||
		strings.Contains(lower, "keypad")) {
		searchSpace := output
		if idx := strings.Index(lower, "analysis complete"); idx >= 0 {
			searchSpace = output[idx:]
		}
		if matches := day25DigitsRe.FindAllString(searchSpace, -1); len(matches) > 0 {
			return matches[len(matches)-1], true
		}
	}

	return "", false
}

type day25Room struct {
	name  string
	doors []string
	edges map[string]string
	items []string
}

type day25Explorer struct {
	vm             *day25VM
	rooms          map[string]*day25Room
	currentRoom    string
	lastMoveDir    string
	inventory      map[string]bool
	unsafeItems    map[string]bool
	checkpointRoom string
	sensorDir      string
}

func newDay25Explorer(vm *day25VM) *day25Explorer {
	return &day25Explorer{
		vm:          vm,
		rooms:       make(map[string]*day25Room),
		inventory:   make(map[string]bool),
		unsafeItems: make(map[string]bool),
	}
}

func (e *day25Explorer) upsertRoom(view day25RoomView) *day25Room {
	room, ok := e.rooms[view.name]
	if !ok {
		room = &day25Room{
			name:  view.name,
			doors: append([]string(nil), view.doors...),
			edges: make(map[string]string),
			items: append([]string(nil), view.items...),
		}
		e.rooms[view.name] = room
		return room
	}

	existingDoors := make(map[string]bool, len(room.doors))
	for _, d := range room.doors {
		existingDoors[d] = true
	}
	for _, d := range view.doors {
		if !existingDoors[d] {
			room.doors = append(room.doors, d)
			existingDoors[d] = true
		}
	}
	room.items = append([]string(nil), view.items...)
	return room
}

func oppositeDay25Dir(dir string) string {
	switch dir {
	case "north":
		return "south"
	case "south":
		return "north"
	case "east":
		return "west"
	case "west":
		return "east"
	default:
		return ""
	}
}

func (e *day25Explorer) chooseProbeDir(room *day25Room) string {
	if len(room.doors) == 0 {
		return ""
	}
	isKnownSensor := func(d string) bool {
		if e.checkpointRoom == room.name && e.sensorDir == d {
			return true
		}
		return room.edges[d] == day25SensorSentinel
	}

	for _, d := range room.doors {
		if dest, ok := room.edges[d]; ok && dest != day25SensorSentinel {
			return d
		}
	}
	if opp := oppositeDay25Dir(e.lastMoveDir); opp != "" {
		for _, d := range room.doors {
			if d == opp && !isKnownSensor(d) {
				return d
			}
		}
	}
	for _, d := range room.doors {
		if !isKnownSensor(d) {
			return d
		}
	}
	return room.doors[0]
}

// probeAndCollectSafeItems dynamically sandbox-tests each item in the current room
// on a cloned VM before taking it on the real VM.
func (e *day25Explorer) probeAndCollectSafeItems(ctx context.Context) (string, bool, error) {
	room := e.rooms[e.currentRoom]
	if room == nil || len(room.items) == 0 {
		return "", false, nil
	}

	remaining := make([]string, 0, len(room.items))
	for _, item := range room.items {
		if e.inventory[item] || e.unsafeItems[item] {
			remaining = append(remaining, item)
			continue
		}

		safe, pw, won := e.isItemSafe(ctx, room, item)
		if won {
			return pw, true, nil
		}
		if !safe {
			e.unsafeItems[item] = true
			remaining = append(remaining, item)
			continue
		}

		res, err := e.vm.sendCommand(ctx, "take "+item)
		if err != nil {
			return "", false, err
		}
		if pw, ok := extractDay25Password(res.output, res.halted); ok {
			return pw, true, nil
		}
		if res.limitExceeded || res.halted || !res.waitingForInput {
			return "", false, fmt.Errorf("y2019 day25: unexpected VM state taking safe item %q", item)
		}
		e.inventory[item] = true
	}
	room.items = remaining
	return "", false, nil
}

func (e *day25Explorer) isItemSafe(ctx context.Context, room *day25Room, item string) (safe bool, password string, won bool) {
	probe := e.vm.clone()
	res, err := probe.sendCommand(ctx, "take "+item)
	if err != nil || res.limitExceeded || res.halted || !res.waitingForInput {
		return false, "", false
	}

	testDir := e.chooseProbeDir(room)
	if testDir == "" {
		return true, "", false
	}

	moveRes, err := probe.sendCommand(ctx, testDir)
	if err != nil {
		return false, "", false
	}
	if pw, ok := extractDay25Password(moveRes.output, moveRes.halted); ok {
		return true, pw, true
	}
	if moveRes.limitExceeded || moveRes.halted || !moveRes.waitingForInput {
		return false, "", false
	}
	lowerMove := strings.ToLower(moveRes.output)
	if strings.Contains(lowerMove, "can't move") || strings.Contains(lowerMove, "cannot move") {
		return false, "", false
	}
	if len(parseDay25RoomViews(moveRes.output)) == 0 {
		return false, "", false
	}
	return true, "", false
}

type day25BFSNode struct {
	room string
	path []string
}

func (e *day25Explorer) findNearestUnexploredEdge(start string) ([]string, string, bool) {
	visited := map[string]bool{start: true}
	queue := []day25BFSNode{{room: start}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		room := e.rooms[cur.room]
		if room == nil {
			continue
		}
		for _, d := range room.doors {
			if _, known := room.edges[d]; !known {
				return cur.path, d, true
			}
		}
		for _, d := range room.doors {
			nextRoom, known := room.edges[d]
			if !known || nextRoom == day25SensorSentinel || visited[nextRoom] {
				continue
			}
			visited[nextRoom] = true
			nextPath := make([]string, len(cur.path)+1)
			copy(nextPath, cur.path)
			nextPath[len(cur.path)] = d
			queue = append(queue, day25BFSNode{room: nextRoom, path: nextPath})
		}
	}

	return nil, "", false
}

func (e *day25Explorer) findShortestPath(start, goal string) ([]string, bool) {
	if start == goal {
		return nil, true
	}
	visited := map[string]bool{start: true}
	queue := []day25BFSNode{{room: start}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		room := e.rooms[cur.room]
		if room == nil {
			continue
		}
		for _, d := range room.doors {
			nextRoom, known := room.edges[d]
			if !known || nextRoom == day25SensorSentinel || visited[nextRoom] {
				continue
			}
			nextPath := make([]string, len(cur.path)+1)
			copy(nextPath, cur.path)
			nextPath[len(cur.path)] = d
			if nextRoom == goal {
				return nextPath, true
			}
			visited[nextRoom] = true
			queue = append(queue, day25BFSNode{room: nextRoom, path: nextPath})
		}
	}

	return nil, false
}

func (e *day25Explorer) moveStep(ctx context.Context, dir string) (string, bool, error) {
	fromRoom := e.currentRoom
	res, err := e.vm.sendCommand(ctx, dir)
	if err != nil {
		return "", false, err
	}
	if pw, ok := extractDay25Password(res.output, res.halted); ok {
		return pw, true, nil
	}
	if res.limitExceeded || res.halted || !res.waitingForInput {
		return "", false, fmt.Errorf("y2019 day25: unexpected VM state moving %q from %q", dir, fromRoom)
	}

	views := parseDay25RoomViews(res.output)
	lower := strings.ToLower(res.output)
	ejected := len(views) >= 2 || strings.Contains(lower, "ejected") || strings.Contains(lower, "alert!")

	if ejected {
		cpName := fromRoom
		if len(views) > 0 && views[len(views)-1].name != "" {
			cpName = views[len(views)-1].name
		}
		e.checkpointRoom = cpName
		e.sensorDir = dir
		if r := e.rooms[fromRoom]; r != nil {
			r.edges[dir] = day25SensorSentinel
		}
		e.currentRoom = cpName
		if len(views) > 0 {
			e.upsertRoom(views[len(views)-1])
		}
		return "", false, nil
	}

	if len(views) == 0 {
		return "", false, fmt.Errorf("y2019 day25: no room header after moving %q from %q", dir, fromRoom)
	}

	nextView := views[len(views)-1]
	if r := e.rooms[fromRoom]; r != nil {
		r.edges[dir] = nextView.name
	}
	e.upsertRoom(nextView)
	e.currentRoom = nextView.name
	e.lastMoveDir = dir
	return "", false, nil
}

func (e *day25Explorer) walkPath(ctx context.Context, path []string) (string, bool, error) {
	for _, dir := range path {
		if pw, won, err := e.moveStep(ctx, dir); err != nil || won {
			return pw, won, err
		}
	}
	return "", false, nil
}

func (e *day25Explorer) exploreAndCollect(ctx context.Context) (string, bool, error) {
	bootRes, err := e.vm.run(ctx, "", day25MaxStepsPerCommand, day25MaxOutputBytes)
	if err != nil {
		return "", false, err
	}
	if pw, ok := extractDay25Password(bootRes.output, bootRes.halted); ok {
		return pw, true, nil
	}
	if bootRes.limitExceeded || bootRes.halted || !bootRes.waitingForInput {
		return "", false, fmt.Errorf("y2019 day25: program did not reach initial command prompt")
	}

	views := parseDay25RoomViews(bootRes.output)
	if len(views) == 0 {
		return "", false, fmt.Errorf("y2019 day25: missing initial room description")
	}
	startView := views[len(views)-1]
	e.upsertRoom(startView)
	e.currentRoom = startView.name

	for step := 0; step < day25MaxExplorationSteps; step++ {
		if pw, won, err := e.probeAndCollectSafeItems(ctx); err != nil || won {
			return pw, won, err
		}

		path, dir, ok := e.findNearestUnexploredEdge(e.currentRoom)
		if !ok {
			return "", false, nil
		}

		if pw, won, err := e.walkPath(ctx, path); err != nil || won {
			return pw, won, err
		}
		if pw, won, err := e.moveStep(ctx, dir); err != nil || won {
			return pw, won, err
		}
	}

	return "", false, fmt.Errorf("y2019 day25: exploration exceeded %d steps", day25MaxExplorationSteps)
}

func (e *day25Explorer) bypassSensor(ctx context.Context) (string, error) {
	if e.checkpointRoom == "" || e.sensorDir == "" {
		return "", fmt.Errorf("y2019 day25: pressure-sensitive floor not found")
	}

	if e.currentRoom != e.checkpointRoom {
		path, ok := e.findShortestPath(e.currentRoom, e.checkpointRoom)
		if !ok {
			return "", fmt.Errorf("y2019 day25: no path from %q to checkpoint %q", e.currentRoom, e.checkpointRoom)
		}
		if pw, won, err := e.walkPath(ctx, path); err != nil {
			return "", err
		} else if won {
			return pw, nil
		}
	}

	items := make([]string, 0, len(e.inventory))
	for item := range e.inventory {
		items = append(items, item)
	}
	sort.Strings(items)

	n := len(items)
	if n > day25MaxItems {
		return "", fmt.Errorf("y2019 day25: too many items (%d > %d)", n, day25MaxItems)
	}

	if n == 0 {
		res, err := e.vm.sendCommand(ctx, e.sensorDir)
		if err != nil {
			return "", err
		}
		if pw, ok := extractDay25Password(res.output, res.halted); ok {
			return pw, nil
		}
		return "", fmt.Errorf("y2019 day25: failed to pass pressure-sensitive floor with empty inventory")
	}

	curMask := (1 << n) - 1
	total := 1 << n
	pruned := make([]bool, total)
	tried := make([]bool, total)

	tryMask := func(targetMask int) (password string, won, tooHeavy, tooLight bool, err error) {
		diff := curMask ^ targetMask
		for i := 0; i < n; i++ {
			bit := 1 << i
			if diff&bit == 0 {
				continue
			}
			var cmd string
			if curMask&bit != 0 {
				cmd = "drop " + items[i]
			} else {
				cmd = "take " + items[i]
			}
			res, err := e.vm.sendCommand(ctx, cmd)
			if err != nil {
				return "", false, false, false, err
			}
			if res.limitExceeded || res.halted || !res.waitingForInput {
				return "", false, false, false, fmt.Errorf("y2019 day25: unexpected VM state during %q", cmd)
			}
		}
		curMask = targetMask

		res, err := e.vm.sendCommand(ctx, e.sensorDir)
		if err != nil {
			return "", false, false, false, err
		}
		if pw, ok := extractDay25Password(res.output, res.halted); ok {
			return pw, true, false, false, nil
		}
		if res.limitExceeded || res.halted || !res.waitingForInput {
			return "", false, false, false, fmt.Errorf("y2019 day25: unexpected VM state at pressure-sensitive floor")
		}

		lower := strings.ToLower(res.output)
		// "Droids on this ship are lighter than the detected value" => droid is too heavy.
		if strings.Contains(lower, "lighter than the detected value") {
			tooHeavy = true
		}
		// "Droids on this ship are heavier than the detected value" => droid is too light.
		if strings.Contains(lower, "heavier than the detected value") {
			tooLight = true
		}
		return "", false, tooHeavy, tooLight, nil
	}

	fullMask := (1 << n) - 1
	for g := 0; g < total; g++ {
		mask := fullMask ^ (g ^ (g >> 1))
		if pruned[mask] {
			continue
		}
		tried[mask] = true
		pw, won, tooHeavy, tooLight, err := tryMask(mask)
		if err != nil {
			return "", err
		}
		if won {
			return pw, nil
		}
		if tooHeavy {
			rem := fullMask ^ mask
			for add := rem; ; add = (add - 1) & rem {
				pruned[mask|add] = true
				if add == 0 {
					break
				}
			}
		}
		if tooLight {
			for sub := mask; ; sub = (sub - 1) & mask {
				pruned[sub] = true
				if sub == 0 {
					break
				}
			}
		}
	}

	// Fallback pass in case sensor feedback is non-monotonic.
	for g := 0; g < total; g++ {
		mask := fullMask ^ (g ^ (g >> 1))
		if tried[mask] {
			continue
		}
		pw, won, _, _, err := tryMask(mask)
		if err != nil {
			return "", err
		}
		if won {
			return pw, nil
		}
	}

	return "", fmt.Errorf("y2019 day25: no item combination satisfied pressure-sensitive floor")
}

func solveDay25Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day25: %w", err)
	}

	vm, err := newDay25VM(program)
	if err != nil {
		return "", err
	}

	explorer := newDay25Explorer(vm)
	if pw, won, err := explorer.exploreAndCollect(ctx); err != nil {
		return "", err
	} else if won {
		return pw, nil
	}

	return explorer.bypassSensor(ctx)
}

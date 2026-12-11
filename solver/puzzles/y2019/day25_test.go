package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

type day25TestItemKind int

const (
	day25TestItemNormal day25TestItemKind = iota
	day25TestItemHalt
	day25TestItemLoop
	day25TestItemStuck
)

type day25TestRoom struct {
	name  string
	desc  string
	doors map[string]int
}

type day25TestItem struct {
	name  string
	room  int
	kind  day25TestItemKind
	weight int64
}

type day25TestShip struct {
	rooms          []day25TestRoom
	items          []day25TestItem
	sensorRoom     int
	checkpointRoom int
	targetWeight   int64
	password       string
	exactMask      *int // optional: if set, only this exact item bitmask wins (non-monotonic test)
}

type day25IntcodeAsm struct {
	mem    []int64
	labels map[string]int64
	fixups []day25AsmFixup
}

type day25AsmFixup struct {
	pos   int
	label string
}

func newDay25IntcodeAsm() *day25IntcodeAsm {
	return &day25IntcodeAsm{
		labels: make(map[string]int64),
	}
}

func (a *day25IntcodeAsm) here() int64 {
	return int64(len(a.mem))
}

func (a *day25IntcodeAsm) label(name string) {
	if _, exists := a.labels[name]; exists {
		panic("duplicate label: " + name)
	}
	a.labels[name] = a.here()
}

func (a *day25IntcodeAsm) emit(vals ...int64) {
	a.mem = append(a.mem, vals...)
}

func (a *day25IntcodeAsm) emitLabelRef(label string) {
	pos := len(a.mem)
	a.mem = append(a.mem, 0)
	a.fixups = append(a.fixups, day25AsmFixup{pos: pos, label: label})
}

func (a *day25IntcodeAsm) emitString(label, s string) {
	a.label(label)
	for i := 0; i < len(s); i++ {
		a.mem = append(a.mem, int64(s[i]))
	}
	a.mem = append(a.mem, 0)
}

func (a *day25IntcodeAsm) allocVar(name string, initVal int64) {
	a.label(name)
	a.emit(initVal)
}

func (a *day25IntcodeAsm) allocBuf(name string, size int) {
	a.label(name)
	for i := 0; i < size; i++ {
		a.emit(0)
	}
}

func (a *day25IntcodeAsm) jump(target string) {
	a.emit(1105, 1)
	a.emitLabelRef(target)
}

func (a *day25IntcodeAsm) jz(addrLabel, target string) {
	a.emit(1006)
	a.emitLabelRef(addrLabel)
	a.emitLabelRef(target)
}

func (a *day25IntcodeAsm) jnz(addrLabel, target string) {
	a.emit(1005)
	a.emitLabelRef(addrLabel)
	a.emitLabelRef(target)
}

func (a *day25IntcodeAsm) jeqImm(addrLabel string, val int64, target string) {
	a.emit(1008)
	a.emitLabelRef(addrLabel)
	a.emit(val)
	a.emitLabelRef("tmp")
	a.jnz("tmp", target)
}

func (a *day25IntcodeAsm) setImm(addrLabel string, val int64) {
	a.emit(1101, val, 0)
	a.emitLabelRef(addrLabel)
}

func (a *day25IntcodeAsm) setLabelAddr(addrLabel, valLabel string) {
	a.emit(1101)
	a.emitLabelRef(valLabel)
	a.emit(0)
	a.emitLabelRef(addrLabel)
}

func (a *day25IntcodeAsm) addImm(addrLabel string, delta int64) {
	a.emit(1001)
	a.emitLabelRef(addrLabel)
	a.emit(delta)
	a.emitLabelRef(addrLabel)
}

func (a *day25IntcodeAsm) addVar(dstLabel, srcLabel string) {
	a.emit(1)
	a.emitLabelRef(dstLabel)
	a.emitLabelRef(srcLabel)
	a.emitLabelRef(dstLabel)
}

func (a *day25IntcodeAsm) finalize() string {
	for _, f := range a.fixups {
		addr, ok := a.labels[f.label]
		if !ok {
			panic("unresolved label: " + f.label)
		}
		a.mem[f.pos] = addr
	}
	parts := make([]string, len(a.mem))
	for i, v := range a.mem {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

// buildDay25TestProgram compiles a synthetic Cryostasis text-adventure ship into
// an Intcode program string for end-to-end testing.
func buildDay25TestProgram(ship day25TestShip) string {
	a := newDay25IntcodeAsm()
	seq := 0
	nextLabel := func(prefix string) string {
		seq++
		return fmt.Sprintf("%s_%d", prefix, seq)
	}

	printStr := func(strLabel string) {
		ret := nextLabel("after_print")
		a.emit(1101)
		a.emitLabelRef(strLabel)
		a.emit(0)
		a.emitLabelRef("print_ptr_operand")
		a.emit(1101)
		a.emitLabelRef(ret)
		a.emit(0)
		a.emitLabelRef("print_ret_target")
		a.jump("print_sub")
		a.label(ret)
	}

	matchCmdInline := func(strLabel, onMatch string) {
		cmpLoop := nextLabel("cmp_loop")
		noMatch := nextLabel("no_match")
		ptrA := nextLabel("ptr_a")
		ptrB := nextLabel("ptr_b")

		a.emit(1101)
		a.emitLabelRef("cmd_buf")
		a.emit(0)
		a.emitLabelRef(ptrA)

		a.emit(1101)
		a.emitLabelRef(strLabel)
		a.emit(0)
		a.emitLabelRef(ptrB)

		a.label(cmpLoop)
		a.emit(1)
		a.label(ptrA)
		a.emit(0)
		a.emitLabelRef("zero")
		a.emitLabelRef("tmpA")

		a.emit(1)
		a.label(ptrB)
		a.emit(0)
		a.emitLabelRef("zero")
		a.emitLabelRef("tmpB")

		a.emit(8)
		a.emitLabelRef("tmpA")
		a.emitLabelRef("tmpB")
		a.emitLabelRef("tmp")
		a.jz("tmp", noMatch)
		a.jz("tmpA", onMatch)
		a.addImm(ptrA, 1)
		a.addImm(ptrB, 1)
		a.jump(cmpLoop)
		a.label(noMatch)
	}

	// Start at main_loop entry.
	a.jump("boot")

	// Subroutine: print null-terminated string pointed to by print_ptr_operand.
	a.label("print_sub")
	a.emit(1)
	a.label("print_ptr_operand")
	a.emit(0)
	a.emitLabelRef("zero")
	a.emitLabelRef("ch")
	a.jz("ch", "print_ret")
	a.emit(4)
	a.emitLabelRef("ch")
	a.addImm("print_ptr_operand", 1)
	a.jump("print_sub")
	a.label("print_ret")
	a.emit(1105, 1)
	a.label("print_ret_target")
	a.emit(0)

	// Infinite loop for trap items.
	a.label("infinite_loop_trap")
	a.jump("infinite_loop_trap")

	// Boot: describe room 0 and enter prompt loop.
	a.label("boot")
	a.jump("describe_cur_room")

	a.label("describe_cur_room")
	for rIdx := range ship.rooms {
		a.jeqImm("cur_room", int64(rIdx), fmt.Sprintf("desc_room_%d", rIdx))
	}
	a.emit(99)

	dirOrder := []string{"north", "east", "south", "west"}
	for rIdx := range ship.rooms {
		a.label(fmt.Sprintf("desc_room_%d", rIdx))
		printStr(fmt.Sprintf("str_room_%d_hdr", rIdx))

		// Check if any item is in this room to print "Items here:\n".
		if len(ship.items) > 0 {
			afterItemsHdr := nextLabel("after_items_hdr")
			showItemsHdr := nextLabel("show_items_hdr")
			for iIdx := range ship.items {
				a.jeqImm(fmt.Sprintf("item_loc_%d", iIdx), int64(rIdx), showItemsHdr)
			}
			a.jump(afterItemsHdr)
			a.label(showItemsHdr)
			printStr("str_items_here")
			for iIdx := range ship.items {
				skipItem := nextLabel("skip_item")
				a.emit(1008)
				a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
				a.emit(int64(rIdx))
				a.emitLabelRef("tmp")
				a.jz("tmp", skipItem)
				printStr(fmt.Sprintf("str_item_bullet_%d", iIdx))
				a.label(skipItem)
			}
			printStr("str_nl")
			a.label(afterItemsHdr)
		}
		a.jump("prompt_loop")
	}

	a.label("prompt_loop")
	printStr("str_command")

	// Read line into cmd_buf.
	a.emit(1101)
	a.emitLabelRef("cmd_buf")
	a.emit(0)
	a.emitLabelRef("store_char_dst")
	a.label("read_loop")
	a.emit(3)
	a.emitLabelRef("ch")
	a.jeqImm("ch", 10, "read_done")
	a.emit(1001)
	a.emitLabelRef("ch")
	a.emit(0)
	a.label("store_char_dst")
	a.emit(0)
	a.addImm("store_char_dst", 1)
	a.jump("read_loop")

	a.label("read_done")
	a.emit(1001)
	a.emitLabelRef("store_char_dst")
	a.emit(0)
	a.emitLabelRef("store_zero_dst")
	a.emit(1101, 0, 0)
	a.label("store_zero_dst")
	a.emit(0)

	// Dispatch movement commands.
	for _, d := range dirOrder {
		matchCmdInline("str_cmd_"+d, "handle_"+d)
	}
	// Dispatch take/drop commands.
	for iIdx := range ship.items {
		matchCmdInline(fmt.Sprintf("str_take_%d", iIdx), fmt.Sprintf("handle_take_%d", iIdx))
		matchCmdInline(fmt.Sprintf("str_drop_%d", iIdx), fmt.Sprintf("handle_drop_%d", iIdx))
	}
	matchCmdInline("str_cmd_inv", "handle_inv")

	printStr("str_unrecognized")
	a.jump("prompt_loop")

	// Movement handlers.
	for _, d := range dirOrder {
		a.label("handle_" + d)
		a.jnz("stuck", "handle_stuck_move")
		for rIdx, r := range ship.rooms {
			nextRoom, ok := r.doors[d]
			if !ok {
				continue
			}
			notThis := nextLabel("not_this_room")
			a.emit(1008)
			a.emitLabelRef("cur_room")
			a.emit(int64(rIdx))
			a.emitLabelRef("tmp")
			a.jz("tmp", notThis)
			if nextRoom == ship.sensorRoom {
				a.jump("check_sensor")
			} else {
				a.setImm("cur_room", int64(nextRoom))
				a.jump("describe_cur_room")
			}
			a.label(notThis)
		}
		printStr("str_cant_go")
		a.jump("prompt_loop")
	}

	a.label("handle_stuck_move")
	printStr("str_cant_move")
	a.jump("prompt_loop")

	// Take / drop handlers.
	for iIdx, it := range ship.items {
		a.label(fmt.Sprintf("handle_take_%d", iIdx))
		notHere := nextLabel("not_here")
		a.emit(8)
		a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
		a.emitLabelRef("cur_room")
		a.emitLabelRef("tmp")
		a.jz("tmp", notHere)
		switch it.kind {
		case day25TestItemHalt:
			printStr(fmt.Sprintf("str_taken_%d", iIdx))
			printStr("str_melt")
			a.emit(99)
		case day25TestItemLoop:
			a.jump("infinite_loop_trap")
		case day25TestItemStuck:
			a.setImm(fmt.Sprintf("item_loc_%d", iIdx), -1)
			a.setImm("stuck", 1)
			printStr(fmt.Sprintf("str_taken_%d", iIdx))
			a.jump("prompt_loop")
		default:
			a.setImm(fmt.Sprintf("item_loc_%d", iIdx), -1)
			printStr(fmt.Sprintf("str_taken_%d", iIdx))
			a.jump("prompt_loop")
		}
		a.label(notHere)
		printStr("str_not_see")
		a.jump("prompt_loop")

		a.label(fmt.Sprintf("handle_drop_%d", iIdx))
		notCarried := nextLabel("not_carried")
		a.emit(1008)
		a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
		a.emit(-1)
		a.emitLabelRef("tmp")
		a.jz("tmp", notCarried)
		a.emit(1001)
		a.emitLabelRef("cur_room")
		a.emit(0)
		a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
		if it.kind == day25TestItemStuck {
			a.setImm("stuck", 0)
		}
		printStr(fmt.Sprintf("str_dropped_%d", iIdx))
		a.jump("prompt_loop")
		a.label(notCarried)
		printStr("str_not_have")
		a.jump("prompt_loop")
	}

	a.label("handle_inv")
	printStr("str_inv_hdr")
	for iIdx := range ship.items {
		skip := nextLabel("skip_inv")
		a.emit(1008)
		a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
		a.emit(-1)
		a.emitLabelRef("tmp")
		a.jz("tmp", skip)
		printStr(fmt.Sprintf("str_item_bullet_%d", iIdx))
		a.label(skip)
	}
	printStr("str_nl")
	a.jump("prompt_loop")

	// Pressure-Sensitive Floor check.
	a.label("check_sensor")
	printStr("str_sensor_hdr")
	if ship.exactMask != nil {
		// Non-monotonic exact-mask mode: compute bitmask of normal items held.
		a.setImm("weight_sum", 0)
		bit := int64(1)
		for iIdx, it := range ship.items {
			if it.kind != day25TestItemNormal {
				continue
			}
			skip := nextLabel("skip_bit")
			a.emit(1008)
			a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
			a.emit(-1)
			a.emitLabelRef("tmp")
			a.jz("tmp", skip)
			a.addImm("weight_sum", bit)
			a.label(skip)
			bit <<= 1
		}
		a.jeqImm("weight_sum", int64(*ship.exactMask), "sensor_win")
		// Intentionally emit misleading heavier/lighter feedback to test unpruned fallback!
		a.emit(1007)
		a.emitLabelRef("weight_sum")
		a.emit(int64(*ship.exactMask))
		a.emitLabelRef("tmp")
		a.jnz("tmp", "sensor_too_heavy_misleading")
		a.jump("sensor_too_light")
	} else {
		a.setImm("weight_sum", 0)
		for iIdx, it := range ship.items {
			if it.weight == 0 {
				continue
			}
			skip := nextLabel("skip_w")
			a.emit(1008)
			a.emitLabelRef(fmt.Sprintf("item_loc_%d", iIdx))
			a.emit(-1)
			a.emitLabelRef("tmp")
			a.jz("tmp", skip)
			a.addImm("weight_sum", it.weight)
			a.label(skip)
		}
		a.jeqImm("weight_sum", ship.targetWeight, "sensor_win")
		a.emit(1007)
		a.emitLabelRef("weight_sum")
		a.emit(ship.targetWeight)
		a.emitLabelRef("tmp")
		a.jnz("tmp", "sensor_too_light")
		a.jump("sensor_too_heavy")
	}

	a.label("sensor_too_light")
	printStr("str_too_light")
	a.setImm("cur_room", int64(ship.checkpointRoom))
	a.jump("describe_cur_room")

	a.label("sensor_too_heavy")
	printStr("str_too_heavy")
	a.setImm("cur_room", int64(ship.checkpointRoom))
	a.jump("describe_cur_room")

	a.label("sensor_too_heavy_misleading")
	printStr("str_too_heavy")
	a.setImm("cur_room", int64(ship.checkpointRoom))
	a.jump("describe_cur_room")

	a.label("sensor_win")
	printStr("str_win")
	a.emit(99)

	// Variables and buffers.
	a.allocVar("zero", 0)
	a.allocVar("cur_room", 0)
	a.allocVar("stuck", 0)
	a.allocVar("ch", 0)
	a.allocVar("tmp", 0)
	a.allocVar("tmpA", 0)
	a.allocVar("tmpB", 0)
	a.allocVar("weight_sum", 0)
	a.allocBuf("cmd_buf", 64)
	for iIdx, it := range ship.items {
		a.allocVar(fmt.Sprintf("item_loc_%d", iIdx), int64(it.room))
	}

	// String table.
	for rIdx, r := range ship.rooms {
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("\n\n== %s ==\n%s\n\nDoors here lead:\n", r.name, r.desc))
		for _, d := range dirOrder {
			if _, ok := r.doors[d]; ok {
				sb.WriteString("- " + d + "\n")
			}
		}
		sb.WriteString("\n")
		a.emitString(fmt.Sprintf("str_room_%d_hdr", rIdx), sb.String())
	}
	for iIdx, it := range ship.items {
		a.emitString(fmt.Sprintf("str_item_bullet_%d", iIdx), "- "+it.name+"\n")
		a.emitString(fmt.Sprintf("str_take_%d", iIdx), "take "+it.name)
		a.emitString(fmt.Sprintf("str_drop_%d", iIdx), "drop "+it.name)
		a.emitString(fmt.Sprintf("str_taken_%d", iIdx), "You take the "+it.name+".\n\n")
		a.emitString(fmt.Sprintf("str_dropped_%d", iIdx), "You drop the "+it.name+".\n\n")
	}
	for _, d := range dirOrder {
		a.emitString("str_cmd_"+d, d)
	}
	a.emitString("str_cmd_inv", "inv")
	a.emitString("str_items_here", "Items here:\n")
	a.emitString("str_nl", "\n")
	a.emitString("str_command", "Command?\n")
	a.emitString("str_unrecognized", "Unrecognized command.\n\n")
	a.emitString("str_cant_go", "You can't go that way.\n\n")
	a.emitString("str_cant_move", "You can't move!!\n\n")
	a.emitString("str_melt", "The molten lava is way too hot! You melt!\n")
	a.emitString("str_not_see", "You don't see that item here.\n\n")
	a.emitString("str_not_have", "You aren't carrying that.\n\n")
	a.emitString("str_inv_hdr", "Items in your inventory:\n")
	a.emitString("str_sensor_hdr", "\n\n== Pressure-Sensitive Floor ==\nAnalyzing...\n\nDoors here lead:\n- south\n\n")
	a.emitString("str_too_light", "A loud, robotic voice says \"Alert! Droids on this ship are heavier than the detected value!\" and you are ejected back to the checkpoint.\n")
	a.emitString("str_too_heavy", "A loud, robotic voice says \"Alert! Droids on this ship are lighter than the detected value!\" and you are ejected back to the checkpoint.\n")
	a.emitString("str_win", fmt.Sprintf("A loud, robotic voice says \"Analysis complete! You may proceed.\" and you enter the cockpit.\n\"Oh, hello! You should be able to get in by typing %s on the keypad at the main airlock.\"\n", ship.password))

	return a.finalize()
}

func TestParseDay25RoomViews(t *testing.T) {
	t.Run("single room with doors and items", func(t *testing.T) {
		out := `
== Hull Breach ==
You got in through a hole in the floor here.

Doors here lead:
- north
- east
- west

Items here:
- spool of cat6
- klein bottle

Command?
`
		views := parseDay25RoomViews(out)
		if len(views) != 1 {
			t.Fatalf("got %d views, want 1", len(views))
		}
		if views[0].name != "Hull Breach" {
			t.Fatalf("got name %q, want %q", views[0].name, "Hull Breach")
		}
		wantDoors := []string{"north", "east", "west"}
		if strings.Join(views[0].doors, ",") != strings.Join(wantDoors, ",") {
			t.Fatalf("got doors %v, want %v", views[0].doors, wantDoors)
		}
		wantItems := []string{"spool of cat6", "klein bottle"}
		if strings.Join(views[0].items, ",") != strings.Join(wantItems, ",") {
			t.Fatalf("got items %v, want %v", views[0].items, wantItems)
		}
	})

	t.Run("pressure sensor ejection emits two headers", func(t *testing.T) {
		out := `
== Pressure-Sensitive Floor ==
Analyzing...

Doors here lead:
- south

A loud, robotic voice says "Alert! Droids on this ship are heavier than the detected value!" and you are ejected back to the checkpoint.


== Security Checkpoint ==
In the next room, a pressure-sensitive floor will verify your identity.

Doors here lead:
- south
- east

Command?
`
		views := parseDay25RoomViews(out)
		if len(views) != 2 {
			t.Fatalf("got %d views, want 2", len(views))
		}
		if views[0].name != "Pressure-Sensitive Floor" {
			t.Fatalf("views[0].name = %q", views[0].name)
		}
		if views[1].name != "Security Checkpoint" {
			t.Fatalf("views[1].name = %q", views[1].name)
		}
	})
}

func TestExtractDay25Password(t *testing.T) {
	cases := []struct {
		name   string
		output string
		halted bool
		want   string
		wantOK bool
	}{
		{
			name:   "real keypad phrase",
			output: "\"Oh, hello! You should be able to get in by typing 25165824 on the keypad at the main airlock.\"\n",
			halted: true,
			want:   "25165824",
			wantOK: true,
		},
		{
			name:   "ejection alert rejected",
			output: "A loud, robotic voice says \"Alert! Droids on this ship are lighter than the detected value!\" and you are ejected back to the checkpoint.\nCode 12345",
			halted: false,
			wantOK: false,
		},
		{
			name:   "digits in item name ignored",
			output: "== Storage ==\nItems here:\n- spool of cat6\n",
			halted: false,
			wantOK: false,
		},
		{
			name:   "halted trap without keypad ignored",
			output: "You take the photons.\nIt is pitch black. You are likely to be eaten by a grue in 5 seconds.\n",
			halted: true,
			wantOK: false,
		},
		{
			name:   "halted analysis complete fallback",
			output: "Analysis complete! You may proceed. Airlock 987654321 unlocked.",
			halted: true,
			want:   "987654321",
			wantOK: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := extractDay25Password(tc.output, tc.halted)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (got=%q)", ok, tc.wantOK, got)
			}
			if ok && got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSolveDay25Part1FullShipWithTrapsAndCycles(t *testing.T) {
	// Ship layout:
	// 0: Hull Breach --north--> 1, --east--> 2 (bent corridor: 2 --south--> 0)
	// 1: Observatory --south--> 0, --east--> 3, --west--> 4
	// 2: Kitchen     --south--> 0, --north--> 3 (creates cycle 0-1-3-2-0)
	// 3: Storage     --west--> 1, --south--> 2
	// 4: Security Checkpoint --east--> 1, --north--> 5 (Pressure-Sensitive Floor)
	// Items:
	// - "spool of cat6" (weight 1, room 0) [digits in name!]
	// - "molten lava" (halt trap, room 1)
	// - "klein bottle" (weight 2, room 1)
	// - "infinite loop" (loop trap, room 2)
	// - "mug" (weight 4, room 2)
	// - "giant electromagnet" (stuck trap, room 3)
	// - "ornament" (weight 8, room 3)
	// Target weight: 11 (1 + 2 + 8 -> spool of cat6 + klein bottle + ornament).
	ship := day25TestShip{
		rooms: []day25TestRoom{
			{
				name:  "Hull Breach",
				desc:  "Entryway into the starship.",
				doors: map[string]int{"north": 1, "east": 2},
			},
			{
				name:  "Observatory",
				desc:  "A dome of frozen stars.",
				doors: map[string]int{"south": 0, "east": 3, "west": 4},
			},
			{
				name:  "Kitchen",
				desc:  "Frost covers the counters.",
				doors: map[string]int{"south": 0, "north": 3},
			},
			{
				name:  "Storage",
				desc:  "Crates stacked neatly.",
				doors: map[string]int{"west": 1, "south": 2},
			},
			{
				name:  "Security Checkpoint",
				desc:  "A sensor guards the door north.",
				doors: map[string]int{"east": 1, "north": 5},
			},
		},
		items: []day25TestItem{
			{name: "spool of cat6", room: 0, kind: day25TestItemNormal, weight: 1},
			{name: "molten lava", room: 1, kind: day25TestItemHalt},
			{name: "klein bottle", room: 1, kind: day25TestItemNormal, weight: 2},
			{name: "infinite loop", room: 2, kind: day25TestItemLoop},
			{name: "mug", room: 2, kind: day25TestItemNormal, weight: 4},
			{name: "giant electromagnet", room: 3, kind: day25TestItemStuck},
			{name: "ornament", room: 3, kind: day25TestItemNormal, weight: 8},
		},
		sensorRoom:     5,
		checkpointRoom: 4,
		targetWeight:   11,
		password:       "25165824",
	}

	prog := buildDay25TestProgram(ship)
	got, err := solveDay25Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25165824" {
		t.Fatalf("got %q, want %q", got, "25165824")
	}
}

func TestSolveDay25Part1EarlyWinAndZeroItem(t *testing.T) {
	t.Run("early win during exploration", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Hull Breach", desc: "Start.", doors: map[string]int{"north": 1}},
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"south": 0, "north": 2}},
			},
			items: []day25TestItem{
				{name: "coin", room: 0, kind: day25TestItemNormal, weight: 5},
				{name: "badge", room: 1, kind: day25TestItemNormal, weight: 7},
			},
			sensorRoom:     2,
			checkpointRoom: 1,
			targetWeight:   12,
			password:       "424242",
		}
		got, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "424242" {
			t.Fatalf("got %q, want %q", got, "424242")
		}
	})

	t.Run("zero-item target weight", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"north": 1}},
			},
			items: []day25TestItem{
				{name: "heavy rock", room: 0, kind: day25TestItemNormal, weight: 10},
			},
			sensorRoom:     1,
			checkpointRoom: 0,
			targetWeight:   0,
			password:       "777111",
		}
		got, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "777111" {
			t.Fatalf("got %q, want %q", got, "777111")
		}
	})

	t.Run("zero safe items total", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"north": 1}},
			},
			items:          nil,
			sensorRoom:     1,
			checkpointRoom: 0,
			targetWeight:   0,
			password:       "90001",
		}
		got, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "90001" {
			t.Fatalf("got %q, want %q", got, "90001")
		}
	})

	t.Run("single-room winning probe", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"north": 1}},
			},
			items: []day25TestItem{
				{name: "keycard", room: 0, kind: day25TestItemNormal, weight: 10},
			},
			sensorRoom:     1,
			checkpointRoom: 0,
			targetWeight:   10,
			password:       "555999",
		}
		got, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "555999" {
			t.Fatalf("got %q, want %q", got, "555999")
		}
	})

	t.Run("non-monotonic fallback finds exact combination", func(t *testing.T) {
		exact := 2 // only item index 1 ("b") wins, while feedback misleads
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"north": 1}},
			},
			items: []day25TestItem{
				{name: "a", room: 0, kind: day25TestItemNormal, weight: 1},
				{name: "b", room: 0, kind: day25TestItemNormal, weight: 2},
				{name: "c", room: 0, kind: day25TestItemNormal, weight: 4},
			},
			sensorRoom:     1,
			checkpointRoom: 0,
			exactMask:      &exact,
			password:       "314159",
		}
		got, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "314159" {
			t.Fatalf("got %q, want %q", got, "314159")
		}
	})
}

func TestSolveDay25Part1Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay25Part1(context.Background(), "   "); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("invalid intcode", func(t *testing.T) {
		if _, err := solveDay25Part1(context.Background(), "1,abc,99"); err == nil {
			t.Fatalf("expected error for invalid intcode")
		}
	})

	t.Run("missing pressure-sensitive floor", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Hull Breach", desc: "Nowhere to go.", doors: map[string]int{}},
			},
			sensorRoom:     99,
			checkpointRoom: 0,
			targetWeight:   1,
			password:       "123",
		}
		if _, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship)); err == nil {
			t.Fatalf("expected error when pressure-sensitive floor is absent")
		}
	})

	t.Run("unsatisfiable weight", func(t *testing.T) {
		ship := day25TestShip{
			rooms: []day25TestRoom{
				{name: "Security Checkpoint", desc: "Checkpoint.", doors: map[string]int{"north": 1}},
			},
			items: []day25TestItem{
				{name: "pebble", room: 0, kind: day25TestItemNormal, weight: 2},
			},
			sensorRoom:     1,
			checkpointRoom: 0,
			targetWeight:   99,
			password:       "123",
		}
		if _, err := solveDay25Part1(context.Background(), buildDay25TestProgram(ship)); err == nil {
			t.Fatalf("expected error for unsatisfiable weight")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay25Part1(ctx, "4,3,99,65"); err == nil {
			t.Fatalf("expected error for cancelled context")
		}
	})
}

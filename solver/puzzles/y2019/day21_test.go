package y2019

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func evalDay21WalkScript(script string, a, b, c, d bool) (bool, error) {
	if !strings.HasSuffix(script, "\n") {
		return false, fmt.Errorf("script must end with newline")
	}

	lines := strings.Split(strings.TrimSuffix(script, "\n"), "\n")
	if len(lines) == 0 || lines[len(lines)-1] != "WALK" {
		return false, fmt.Errorf("script must end with WALK")
	}
	insts := lines[:len(lines)-1]
	if len(insts) == 0 || len(insts) > 15 {
		return false, fmt.Errorf("invalid instruction count %d (must be 1..15)", len(insts))
	}

	regs := map[string]bool{
		"A": a,
		"B": b,
		"C": c,
		"D": d,
		"T": false,
		"J": false,
	}

	for i, line := range insts {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return false, fmt.Errorf("line %d %q: expected 3 fields", i+1, line)
		}
		op, src, dst := fields[0], fields[1], fields[2]
		if dst != "T" && dst != "J" {
			return false, fmt.Errorf("line %d %q: destination %q must be T or J", i+1, line, dst)
		}
		srcVal, ok := regs[src]
		if !ok {
			return false, fmt.Errorf("line %d %q: unknown source register %q", i+1, line, src)
		}

		switch op {
		case "AND":
			regs[dst] = srcVal && regs[dst]
		case "OR":
			regs[dst] = srcVal || regs[dst]
		case "NOT":
			regs[dst] = !srcVal
		default:
			return false, fmt.Errorf("line %d %q: unknown instruction %q", i+1, line, op)
		}
	}

	return regs["J"], nil
}

func simulateDay21Hull(script, hull string) (bool, error) {
	if len(hull) == 0 {
		return false, fmt.Errorf("empty hull")
	}
	sensor := func(idx int) bool {
		if idx < 0 || idx >= len(hull) {
			return true
		}
		return hull[idx] == '#'
	}

	pos := 0
	for steps := 0; steps < len(hull)+10; steps++ {
		if pos >= len(hull) {
			return true, nil
		}
		if hull[pos] != '#' {
			return false, nil
		}
		jump, err := evalDay21WalkScript(
			script,
			sensor(pos+1),
			sensor(pos+2),
			sensor(pos+3),
			sensor(pos+4),
		)
		if err != nil {
			return false, err
		}
		if jump {
			pos += 4
		} else {
			pos++
		}
	}

	return false, fmt.Errorf("simulation exceeded step limit")
}

func buildDay21MockIntcode(prompt, expectedScript, failASCII string, damage int64) string {
	// Start by jumping over two scratch cells at addresses 3 and 4.
	mem := []int64{1105, 1, 5, 0, 0}
	for i := 0; i < len(prompt); i++ {
		mem = append(mem, 104, int64(prompt[i]))
	}

	var failFixups []int
	for i := 0; i < len(expectedScript); i++ {
		mem = append(mem,
			3, 3,
			1008, 3, int64(expectedScript[i]), 4,
			1006, 4, 0,
		)
		failFixups = append(failFixups, len(mem)-1)
	}

	successMsg := "Walking...\n\n"
	for i := 0; i < len(successMsg); i++ {
		mem = append(mem, 104, int64(successMsg[i]))
	}
	mem = append(mem, 104, damage, 99)

	failTarget := int64(len(mem))
	for _, idx := range failFixups {
		mem[idx] = failTarget
	}
	for i := 0; i < len(failASCII); i++ {
		mem = append(mem, 104, int64(failASCII[i]))
	}
	mem = append(mem, 99)

	parts := make([]string, len(mem))
	for i, v := range mem {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

func TestDay21SpecExamples(t *testing.T) {
	jumpAnyFour := "NOT D J\nWALK\n"
	ok, err := simulateDay21Hull(jumpAnyFour, "#####.###########")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected NOT D J to fall into hole")
	}

	threeHoleOnly := strings.Join([]string{
		"NOT A J",
		"NOT B T",
		"AND T J",
		"NOT C T",
		"AND T J",
		"AND D J",
		"WALK",
		"",
	}, "\n")
	ok, err = simulateDay21Hull(threeHoleOnly, "#####...#########")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatalf("expected 3-hole script to cross 3-tile hole")
	}
	ok, err = simulateDay21Hull(threeHoleOnly, "#####.###########")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected 3-hole script to fall on 1-tile hole")
	}

	for a := 0; a <= 1; a++ {
		for b := 0; b <= 1; b++ {
			for c := 0; c <= 1; c++ {
				for d := 0; d <= 1; d++ {
					ba, bb, bc, bd := a == 1, b == 1, c == 1, d == 1
					got, err := evalDay21WalkScript(day21Part1PrimaryScript, ba, bb, bc, bd)
					if err != nil {
						t.Fatalf("primary script eval failed: %v", err)
					}
					want := (!ba || !bb || !bc) && bd
					if got != want {
						t.Fatalf("primary script (%v,%v,%v,%v) = %v, want %v", ba, bb, bc, bd, got, want)
					}
				}
			}
		}
	}

	hulls := []string{
		"################",
		"#####.###########",
		"#####..##########",
		"#####...#########",
		"####.#..####",
		"####..#.####",
		"####.#...####",
		"####.##..####",
		"####...#...####",
		"####.##.##..####",
		"####.##.###",
	}
	for _, hull := range hulls {
		crossed, err := simulateDay21Hull(day21Part1PrimaryScript, hull)
		if err != nil {
			t.Fatalf("hull %q simulation error: %v", hull, err)
		}
		if !crossed {
			t.Fatalf("expected primary script to cross %q", hull)
		}
	}
}

func TestDay21CandidateScriptsValidity(t *testing.T) {
	if len(day21Part1CandidateScripts) == 0 {
		t.Fatalf("expected non-empty candidate scripts")
	}
	if day21Part1CandidateScripts[0] != day21Part1PrimaryScript {
		t.Fatalf("expected primary script to be first candidate")
	}

	for idx, script := range day21Part1CandidateScripts {
		for a := 0; a <= 1; a++ {
			for b := 0; b <= 1; b++ {
				for c := 0; c <= 1; c++ {
					for d := 0; d <= 1; d++ {
						ba, bb, bc, bd := a == 1, b == 1, c == 1, d == 1
						jump, err := evalDay21WalkScript(script, ba, bb, bc, bd)
						if err != nil {
							t.Fatalf("candidate %d eval failed: %v", idx, err)
						}
						if !bd && jump {
							t.Fatalf("candidate %d jumped with D=false at (%v,%v,%v,%v)", idx, ba, bb, bc, bd)
						}
						if !ba && bd && !jump {
							t.Fatalf("candidate %d failed to jump with A=false,D=true at (%v,%v,%v,%v)", idx, ba, bb, bc, bd)
						}
						if ba && bb && bc && bd && jump {
							t.Fatalf("candidate %d jumped unnecessarily on solid ground", idx)
						}
					}
				}
			}
		}
	}
}

func TestDay21Part1IntcodeSuccess(t *testing.T) {
	prog := buildDay21MockIntcode("Input instructions:\n", day21Part1PrimaryScript, "Didn't make it across:\n", 19357507)
	got, err := solveDay21Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19357507" {
		t.Fatalf("got %q, want %q", got, "19357507")
	}
}

func TestDay21Part1IntcodeFallback(t *testing.T) {
	fallbackScript := strings.Join([]string{
		"NOT A J",
		"NOT B T",
		"OR T J",
		"AND D J",
		"WALK",
		"",
	}, "\n")
	prog := buildDay21MockIntcode("Input instructions:\n", fallbackScript, "Didn't make it across:\n", 19357508)
	got, err := solveDay21Part1(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19357508" {
		t.Fatalf("got %q, want %q", got, "19357508")
	}
}

func TestDay21Part1Errors(t *testing.T) {
	t.Run("always falls into space", func(t *testing.T) {
		msg := "Didn't make it across:\n.....@.....\n"
		var parts []string
		for i := 0; i < len(msg); i++ {
			parts = append(parts, fmt.Sprintf("104,%d", msg[i]))
		}
		parts = append(parts, "99")
		if _, err := solveDay21Part1(context.Background(), strings.Join(parts, ",")); err == nil {
			t.Fatalf("expected error when droid always falls")
		}
	})

	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "   \n"); err == nil {
			t.Fatalf("expected error for empty input")
		}
	})

	t.Run("invalid intcode integer", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "1,bad,99"); err == nil {
			t.Fatalf("expected error for invalid intcode token")
		}
	})

	t.Run("negative intcode output", func(t *testing.T) {
		if _, err := solveDay21Part1(context.Background(), "104,-5,99"); err == nil {
			t.Fatalf("expected error for negative intcode output")
		}
	})

	t.Run("unexpected extra input request", func(t *testing.T) {
		// Read more bytes than any candidate script contains before halting.
		var parts []string
		for i := 0; i < 200; i++ {
			parts = append(parts, "3,200")
		}
		parts = append(parts, "99")
		for len(parts) <= 200 {
			parts = append(parts, "0")
		}
		if _, err := solveDay21Part1(context.Background(), strings.Join(parts, ",")); err == nil {
			t.Fatalf("expected error when program requests input past end of script")
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		prog := buildDay21MockIntcode("Input instructions:\n", day21Part1PrimaryScript, "Fail\n", 19357507)
		if _, err := solveDay21Part1(ctx, prog); !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	})
}

func TestDay21Part1Registration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2019, 21, 1) to be registered")
	}
}

package y2016

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 11, 1, solveDay11Part1)
	registry.Register(2016, 11, 2, solveDay11Part2)
}

type day11Pair struct {
	gen  uint8
	chip uint8
}

// day11State encodes canonical counts of (generator floor, microchip floor) pairs
// in indices 0..15 via (gen<<2)|chip, and the elevator floor in index 16.
type day11State [17]uint8

var (
	day11LinePrefixRe = regexp.MustCompile(`^The (first|second|third|fourth) floor contains (.+)$`)
	day11GenRe        = regexp.MustCompile(`^an?\s+([a-zA-Z]+)\s+generator$`)
	day11ChipRe       = regexp.MustCompile(`^an?\s+([a-zA-Z]+)-compatible\s+microchip$`)
)

func parseDay11FloorOrdinal(ordinal string) (uint8, error) {
	switch ordinal {
	case "first":
		return 0, nil
	case "second":
		return 1, nil
	case "third":
		return 2, nil
	case "fourth":
		return 3, nil
	default:
		return 0, fmt.Errorf("unknown floor ordinal %q", ordinal)
	}
}

func parseDay11Input(input string) ([]day11Pair, error) {
	lines := strings.Split(input, "\n")
	var seenFloors [4]bool
	gens := make(map[string]uint8)
	chips := make(map[string]uint8)
	nonEmpty := 0

	for lineIdx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		nonEmpty++

		matches := day11LinePrefixRe.FindStringSubmatch(line)
		if matches == nil {
			return nil, fmt.Errorf("y2016 day11: malformed floor line %d: %q", lineIdx+1, line)
		}

		floor, err := parseDay11FloorOrdinal(matches[1])
		if err != nil {
			return nil, fmt.Errorf("y2016 day11: line %d: %w", lineIdx+1, err)
		}
		if seenFloors[floor] {
			return nil, fmt.Errorf("y2016 day11: duplicate %s floor on line %d", matches[1], lineIdx+1)
		}
		seenFloors[floor] = true

		rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(matches[2]), "."))
		if rest == "nothing relevant" {
			continue
		}

		normalized := strings.ReplaceAll(rest, ", and ", ", ")
		normalized = strings.ReplaceAll(normalized, " and ", ", ")
		parts := strings.Split(normalized, ",")
		for _, part := range parts {
			item := strings.TrimSpace(part)
			if item == "" {
				return nil, fmt.Errorf("y2016 day11: empty item on line %d: %q", lineIdx+1, line)
			}
			if m := day11GenRe.FindStringSubmatch(item); m != nil {
				elem := strings.ToLower(m[1])
				if _, exists := gens[elem]; exists {
					return nil, fmt.Errorf("y2016 day11: duplicate generator for %q", elem)
				}
				gens[elem] = floor
				continue
			}
			if m := day11ChipRe.FindStringSubmatch(item); m != nil {
				elem := strings.ToLower(m[1])
				if _, exists := chips[elem]; exists {
					return nil, fmt.Errorf("y2016 day11: duplicate microchip for %q", elem)
				}
				chips[elem] = floor
				continue
			}
			return nil, fmt.Errorf("y2016 day11: malformed item %q on line %d", item, lineIdx+1)
		}
	}

	if nonEmpty == 0 {
		return nil, fmt.Errorf("y2016 day11: empty input")
	}
	for f, seen := range seenFloors {
		if !seen {
			return nil, fmt.Errorf("y2016 day11: missing floor %d", f+1)
		}
	}

	if len(gens) != len(chips) {
		return nil, fmt.Errorf("y2016 day11: mismatched generator count (%d) and microchip count (%d)", len(gens), len(chips))
	}

	elements := make([]string, 0, len(gens))
	for elem := range gens {
		elements = append(elements, elem)
	}
	sort.Strings(elements)

	if len(elements) > 255 {
		return nil, fmt.Errorf("y2016 day11: too many element pairs (%d > 255)", len(elements))
	}

	pairs := make([]day11Pair, 0, len(elements))
	for _, elem := range elements {
		chipFloor, ok := chips[elem]
		if !ok {
			return nil, fmt.Errorf("y2016 day11: generator %q has no matching microchip", elem)
		}
		pairs = append(pairs, day11Pair{
			gen:  gens[elem],
			chip: chipFloor,
		})
	}

	return pairs, nil
}

func day11FloorSafe(s day11State, floor uint8) bool {
	base := floor << 2
	hasGen := s[base] != 0 || s[base|1] != 0 || s[base|2] != 0 || s[base|3] != 0
	if !hasGen {
		return true
	}
	for g := uint8(0); g < 4; g++ {
		if g != floor && s[(g<<2)|floor] != 0 {
			return false
		}
	}
	return true
}

type day11Node struct {
	state day11State
	steps int
}

func solveDay11MinSteps(ctx context.Context, pairs []day11Pair) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(pairs) > 255 {
		return 0, fmt.Errorf("y2016 day11: too many element pairs (%d > 255)", len(pairs))
	}

	var start day11State
	for _, p := range pairs {
		start[(p.gen<<2)|p.chip]++
	}
	start[16] = 0

	for f := uint8(0); f < 4; f++ {
		if !day11FloorSafe(start, f) {
			return 0, fmt.Errorf("y2016 day11: initial state is unsafe on floor %d", f+1)
		}
	}

	numPairs := uint8(len(pairs))
	const goalIdx = (3 << 2) | 3
	if start[goalIdx] == numPairs {
		return 0, nil
	}

	queue := []day11Node{{state: start, steps: 0}}
	visited := map[day11State]struct{}{start: {}}

	for head := 0; head < len(queue); head++ {
		if head&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		cur := queue[head]
		from := cur.state[16]

		var nextFloors [2]uint8
		nNext := 0
		if from < 3 {
			nextFloors[nNext] = from + 1
			nNext++
		}
		if from > 0 {
			nextFloors[nNext] = from - 1
			nNext++
		}

		for i := 0; i < nNext; i++ {
			to := nextFloors[i]
			nextSteps := cur.steps + 1

			tryCandidate := func(cand day11State) (int, bool) {
				if !day11FloorSafe(cand, from) || !day11FloorSafe(cand, to) {
					return 0, false
				}
				cand[16] = to
				if cand[goalIdx] == numPairs {
					return nextSteps, true
				}
				if _, seen := visited[cand]; !seen {
					visited[cand] = struct{}{}
					queue = append(queue, day11Node{state: cand, steps: nextSteps})
				}
				return 0, false
			}

			// 1. Move 1 generator.
			for c := uint8(0); c < 4; c++ {
				p := (from << 2) | c
				if cur.state[p] > 0 {
					cand := cur.state
					cand[p]--
					cand[(to<<2)|c]++
					if ans, done := tryCandidate(cand); done {
						return ans, nil
					}
				}
			}

			// 2. Move 1 microchip.
			for g := uint8(0); g < 4; g++ {
				p := (g << 2) | from
				if cur.state[p] > 0 {
					cand := cur.state
					cand[p]--
					cand[(g<<2)|to]++
					if ans, done := tryCandidate(cand); done {
						return ans, nil
					}
				}
			}

			// 3. Move 2 generators.
			for c1 := uint8(0); c1 < 4; c1++ {
				for c2 := c1; c2 < 4; c2++ {
					p1 := (from << 2) | c1
					p2 := (from << 2) | c2
					if (c1 == c2 && cur.state[p1] >= 2) || (c1 != c2 && cur.state[p1] >= 1 && cur.state[p2] >= 1) {
						cand := cur.state
						cand[p1]--
						cand[p2]--
						cand[(to<<2)|c1]++
						cand[(to<<2)|c2]++
						if ans, done := tryCandidate(cand); done {
							return ans, nil
						}
					}
				}
			}

			// 4. Move 2 microchips.
			for g1 := uint8(0); g1 < 4; g1++ {
				for g2 := g1; g2 < 4; g2++ {
					p1 := (g1 << 2) | from
					p2 := (g2 << 2) | from
					if (g1 == g2 && cur.state[p1] >= 2) || (g1 != g2 && cur.state[p1] >= 1 && cur.state[p2] >= 1) {
						cand := cur.state
						cand[p1]--
						cand[p2]--
						cand[(g1<<2)|to]++
						cand[(g2<<2)|to]++
						if ans, done := tryCandidate(cand); done {
							return ans, nil
						}
					}
				}
			}

			// 5. Move 1 matched pair (generator and its own microchip).
			both := (from << 2) | from
			if cur.state[both] > 0 {
				cand := cur.state
				cand[both]--
				cand[(to<<2)|to]++
				if ans, done := tryCandidate(cand); done {
					return ans, nil
				}
			}

			// 6. Move 1 unmatched generator and 1 microchip.
			for c1 := uint8(0); c1 < 4; c1++ {
				for g2 := uint8(0); g2 < 4; g2++ {
					p1 := (from << 2) | c1
					p2 := (g2 << 2) | from
					if (p1 == p2 && cur.state[p1] >= 2) || (p1 != p2 && cur.state[p1] >= 1 && cur.state[p2] >= 1) {
						cand := cur.state
						cand[p1]--
						cand[p2]--
						cand[(to<<2)|c1]++
						cand[(g2<<2)|to]++
						if ans, done := tryCandidate(cand); done {
							return ans, nil
						}
					}
				}
			}
		}
	}

	return 0, fmt.Errorf("y2016 day11: no valid solution found")
}

func solveDay11Part1(ctx context.Context, input string) (string, error) {
	pairs, err := parseDay11Input(input)
	if err != nil {
		return "", err
	}
	steps, err := solveDay11MinSteps(ctx, pairs)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(steps), nil
}

func solveDay11Part2(ctx context.Context, input string) (string, error) {
	pairs, err := parseDay11Input(input)
	if err != nil {
		return "", err
	}
	// Part 2 adds two extra matched pairs (elerium and dilithium) on floor 1.
	pairs = append(pairs,
		day11Pair{gen: 0, chip: 0},
		day11Pair{gen: 0, chip: 0},
	)
	steps, err := solveDay11MinSteps(ctx, pairs)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(steps), nil
}

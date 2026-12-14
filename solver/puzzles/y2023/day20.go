package y2023

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 20, 1, solveDay20Part1)
}

type day20Kind uint8

const (
	day20Untyped day20Kind = iota
	day20Broadcaster
	day20FlipFlop
	day20Conjunction
)

type day20Module struct {
	name      string
	kind      day20Kind
	dests     []int
	flipOn    bool
	memory    map[int]bool
	highCount int
}

type day20Network struct {
	modules       []day20Module
	broadcasterID int
}

type day20Pulse struct {
	from int
	to   int
	high bool
}

type day20ParsedSpec struct {
	name  string
	kind  day20Kind
	dests []string
}

// solveDay20Part1 simulates 1000 button presses on the pulse propagation network
// and returns the product of total low and high pulses sent.
func solveDay20Part1(ctx context.Context, input string) (string, error) {
	net, err := parseDay20Input(ctx, input)
	if err != nil {
		return "", err
	}

	lowCount, highCount, err := simulateDay20Part1(ctx, net, 1000)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(lowCount*highCount, 10), nil
}

func parseDay20Input(ctx context.Context, input string) (*day20Network, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var specs []day20ParsedSpec
	seen := make(map[string]struct{})
	broadcasterIdx := -1

	for i, rawLine := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		spec, err := parseDay20Line(line)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[spec.name]; exists {
			return nil, fmt.Errorf("y2023 day20: duplicate module %q", spec.name)
		}
		seen[spec.name] = struct{}{}
		if spec.kind == day20Broadcaster {
			broadcasterIdx = len(specs)
		}
		specs = append(specs, spec)
	}

	if len(specs) == 0 {
		return nil, fmt.Errorf("y2023 day20: empty input")
	}
	if broadcasterIdx < 0 {
		return nil, fmt.Errorf("y2023 day20: missing broadcaster module")
	}

	modules := make([]day20Module, len(specs))
	ids := make(map[string]int, len(specs))
	for i, spec := range specs {
		ids[spec.name] = i
		var memory map[int]bool
		if spec.kind == day20Conjunction {
			memory = make(map[int]bool)
		}
		modules[i] = day20Module{
			name:   spec.name,
			kind:   spec.kind,
			memory: memory,
		}
	}

	for srcID, spec := range specs {
		destIDs := make([]int, len(spec.dests))
		for j, destName := range spec.dests {
			destID, ok := ids[destName]
			if !ok {
				destID = len(modules)
				ids[destName] = destID
				modules = append(modules, day20Module{
					name: destName,
					kind: day20Untyped,
				})
			}
			destIDs[j] = destID
			if modules[destID].kind == day20Conjunction {
				modules[destID].memory[srcID] = false
			}
		}
		modules[srcID].dests = destIDs
	}

	return &day20Network{
		modules:       modules,
		broadcasterID: broadcasterIdx,
	}, nil
}

func parseDay20Line(line string) (day20ParsedSpec, error) {
	lhsRaw, rhsRaw, ok := strings.Cut(line, "->")
	if !ok {
		return day20ParsedSpec{}, fmt.Errorf("y2023 day20: missing '->' in line %q", line)
	}
	if strings.Contains(rhsRaw, "->") {
		return day20ParsedSpec{}, fmt.Errorf("y2023 day20: extra '->' in line %q", line)
	}

	lhs := strings.TrimSpace(lhsRaw)
	kind, name, err := parseDay20ModuleHeader(lhs)
	if err != nil {
		return day20ParsedSpec{}, err
	}

	destParts := strings.Split(rhsRaw, ",")
	dests := make([]string, 0, len(destParts))
	for _, part := range destParts {
		dest := strings.TrimSpace(part)
		if dest == "" {
			return day20ParsedSpec{}, fmt.Errorf("y2023 day20: empty destination in line %q", line)
		}
		if hasDay20Whitespace(dest) {
			return day20ParsedSpec{}, fmt.Errorf("y2023 day20: whitespace in destination %q", dest)
		}
		dests = append(dests, dest)
	}

	return day20ParsedSpec{
		name:  name,
		kind:  kind,
		dests: dests,
	}, nil
}

func parseDay20ModuleHeader(lhs string) (day20Kind, string, error) {
	if lhs == "broadcaster" {
		return day20Broadcaster, lhs, nil
	}
	if len(lhs) == 0 {
		return day20Untyped, "", fmt.Errorf("y2023 day20: empty module name")
	}

	var kind day20Kind
	switch lhs[0] {
	case '%':
		kind = day20FlipFlop
	case '&':
		kind = day20Conjunction
	default:
		return day20Untyped, "", fmt.Errorf("y2023 day20: invalid module definition %q", lhs)
	}

	name := lhs[1:]
	if name == "" {
		return day20Untyped, "", fmt.Errorf("y2023 day20: empty module name in %q", lhs)
	}
	if hasDay20Whitespace(name) {
		return day20Untyped, "", fmt.Errorf("y2023 day20: whitespace in module name %q", name)
	}
	return kind, name, nil
}

func hasDay20Whitespace(s string) bool {
	return strings.IndexFunc(s, unicode.IsSpace) >= 0
}

func simulateDay20Part1(ctx context.Context, net *day20Network, presses int) (int64, int64, error) {
	var lowCount, highCount int64
	var queue []day20Pulse

	for press := 0; press < presses; press++ {
		if err := ctx.Err(); err != nil {
			return 0, 0, err
		}

		queue = append(queue[:0], day20Pulse{
			from: -1,
			to:   net.broadcasterID,
			high: false,
		})
		lowCount++

		for head := 0; head < len(queue); head++ {
			if head&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return 0, 0, err
				}
			}

			pulse := queue[head]
			mod := &net.modules[pulse.to]

			var outHigh bool
			var send bool

			switch mod.kind {
			case day20Broadcaster:
				outHigh = pulse.high
				send = true
			case day20FlipFlop:
				if !pulse.high {
					mod.flipOn = !mod.flipOn
					outHigh = mod.flipOn
					send = true
				}
			case day20Conjunction:
				prev := mod.memory[pulse.from]
				if prev != pulse.high {
					mod.memory[pulse.from] = pulse.high
					if pulse.high {
						mod.highCount++
					} else {
						mod.highCount--
					}
				}
				outHigh = mod.highCount != len(mod.memory)
				send = true
			case day20Untyped:
				// Sink modules absorb pulses without emitting outgoing signals.
			}

			if !send {
				continue
			}

			for _, d := range mod.dests {
				queue = append(queue, day20Pulse{
					from: pulse.to,
					to:   d,
					high: outHigh,
				})
			}
			if outHigh {
				highCount += int64(len(mod.dests))
			} else {
				lowCount += int64(len(mod.dests))
			}
		}
	}

	return lowCount, highCount, nil
}

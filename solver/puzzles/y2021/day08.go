package y2021

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 8, 1, solveDay08Part1)
	registry.Register(2021, 8, 2, solveDay08Part2)
}

type day08Entry struct {
	patterns [10]uint8
	outputs  [4]uint8
}

func parseDay08Pattern(raw string) (uint8, error) {
	if len(raw) < 2 || len(raw) > 7 {
		return 0, fmt.Errorf("y2021 day08: invalid pattern length %q", raw)
	}

	var mask uint8
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < 'a' || c > 'g' {
			return 0, fmt.Errorf("y2021 day08: invalid segment %q in pattern %q", c, raw)
		}
		bit := uint8(1 << (c - 'a'))
		if mask&bit != 0 {
			return 0, fmt.Errorf("y2021 day08: duplicate segment %q in pattern %q", c, raw)
		}
		mask |= bit
	}

	return mask, nil
}

func parseDay08Input(ctx context.Context, input string) ([]day08Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	entries := make([]day08Entry, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) != 2 {
			return nil, fmt.Errorf("y2021 day08: line %d invalid delimiter", i+1)
		}

		left := strings.Fields(parts[0])
		if len(left) != 10 {
			return nil, fmt.Errorf("y2021 day08: line %d expected 10 signal patterns, got %d", i+1, len(left))
		}

		right := strings.Fields(parts[1])
		if len(right) != 4 {
			return nil, fmt.Errorf("y2021 day08: line %d expected 4 output values, got %d", i+1, len(right))
		}

		var entry day08Entry
		var seen [128]bool
		for j, tok := range left {
			mask, err := parseDay08Pattern(tok)
			if err != nil {
				return nil, fmt.Errorf("y2021 day08: line %d pattern %d: %w", i+1, j+1, err)
			}
			if seen[mask] {
				return nil, fmt.Errorf("y2021 day08: line %d duplicate signal pattern %q", i+1, tok)
			}
			seen[mask] = true
			entry.patterns[j] = mask
		}

		for j, tok := range right {
			mask, err := parseDay08Pattern(tok)
			if err != nil {
				return nil, fmt.Errorf("y2021 day08: line %d output %d: %w", i+1, j+1, err)
			}
			entry.outputs[j] = mask
		}

		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("y2021 day08: empty input")
	}

	return entries, nil
}

func solveDay08Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay08Input(ctx, input)
	if err != nil {
		return "", err
	}

	var count int64
	for i, entry := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for _, out := range entry.outputs {
			n := bits.OnesCount8(out)
			if n == 2 || n == 3 || n == 4 || n == 7 {
				count++
			}
		}
	}

	return strconv.FormatInt(count, 10), nil
}

func decodeDay08Entry(entry day08Entry) (int64, error) {
	var d [10]uint8
	var have [10]bool
	var len5 [3]uint8
	var len6 [3]uint8
	var n5, n6 int

	for _, p := range entry.patterns {
		switch bits.OnesCount8(p) {
		case 2:
			if have[1] {
				return 0, fmt.Errorf("duplicate 2-segment pattern")
			}
			d[1] = p
			have[1] = true
		case 3:
			if have[7] {
				return 0, fmt.Errorf("duplicate 3-segment pattern")
			}
			d[7] = p
			have[7] = true
		case 4:
			if have[4] {
				return 0, fmt.Errorf("duplicate 4-segment pattern")
			}
			d[4] = p
			have[4] = true
		case 7:
			if have[8] {
				return 0, fmt.Errorf("duplicate 7-segment pattern")
			}
			d[8] = p
			have[8] = true
		case 5:
			if n5 >= len(len5) {
				return 0, fmt.Errorf("too many 5-segment patterns")
			}
			len5[n5] = p
			n5++
		case 6:
			if n6 >= len(len6) {
				return 0, fmt.Errorf("too many 6-segment patterns")
			}
			len6[n6] = p
			n6++
		default:
			return 0, fmt.Errorf("unexpected segment count %d", bits.OnesCount8(p))
		}
	}

	if !have[1] || !have[7] || !have[4] || !have[8] || n5 != 3 || n6 != 3 {
		return 0, fmt.Errorf("invalid signal pattern length distribution")
	}

	for _, p := range len6 {
		switch {
		case p&d[4] == d[4]:
			if have[9] {
				return 0, fmt.Errorf("ambiguous 9 pattern")
			}
			d[9] = p
			have[9] = true
		case p&d[1] == d[1]:
			if have[0] {
				return 0, fmt.Errorf("ambiguous 0 pattern")
			}
			d[0] = p
			have[0] = true
		default:
			if have[6] {
				return 0, fmt.Errorf("ambiguous 6 pattern")
			}
			d[6] = p
			have[6] = true
		}
	}

	if !have[0] || !have[6] || !have[9] {
		return 0, fmt.Errorf("failed to deduce 6-segment digits")
	}

	for _, p := range len5 {
		switch {
		case p&d[1] == d[1]:
			if have[3] {
				return 0, fmt.Errorf("ambiguous 3 pattern")
			}
			d[3] = p
			have[3] = true
		case p&d[6] == p:
			if have[5] {
				return 0, fmt.Errorf("ambiguous 5 pattern")
			}
			d[5] = p
			have[5] = true
		default:
			if have[2] {
				return 0, fmt.Errorf("ambiguous 2 pattern")
			}
			d[2] = p
			have[2] = true
		}
	}

	if !have[2] || !have[3] || !have[5] {
		return 0, fmt.Errorf("failed to deduce 5-segment digits")
	}

	segA := d[7] &^ d[1]
	segC := d[8] &^ d[6]
	segF := d[1] &^ segC
	segD := d[8] &^ d[0]
	segE := d[8] &^ d[9]
	segB := d[4] &^ (d[1] | segD)
	segG := d[8] &^ (segA | segB | segC | segD | segE | segF)

	segs := [7]uint8{segA, segB, segC, segD, segE, segF, segG}
	var allSegs uint8
	for _, seg := range segs {
		if bits.OnesCount8(seg) != 1 {
			return 0, fmt.Errorf("inconsistent segment wiring")
		}
		allSegs |= seg
	}
	if allSegs != 0x7f {
		return 0, fmt.Errorf("incomplete segment bijection")
	}

	expected := [10]uint8{
		segA | segB | segC | segE | segF | segG,
		segC | segF,
		segA | segC | segD | segE | segG,
		segA | segC | segD | segF | segG,
		segB | segC | segD | segF,
		segA | segB | segD | segF | segG,
		segA | segB | segD | segE | segF | segG,
		segA | segC | segF,
		segA | segB | segC | segD | segE | segF | segG,
		segA | segB | segC | segD | segF | segG,
	}
	for digit := range 10 {
		if expected[digit] != d[digit] {
			return 0, fmt.Errorf("pattern mismatch for digit %d", digit)
		}
	}

	var lookup [128]int8
	for i := range lookup {
		lookup[i] = -1
	}
	for digit := range 10 {
		lookup[d[digit]] = int8(digit)
	}

	var val int64
	for _, out := range entry.outputs {
		digit := lookup[out]
		if digit < 0 {
			return 0, fmt.Errorf("output pattern %07b not in signal patterns", out)
		}
		val = val*10 + int64(digit)
	}

	return val, nil
}

func solveDay08Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	entries, err := parseDay08Input(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, entry := range entries {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		val, err := decodeDay08Entry(entry)
		if err != nil {
			return "", fmt.Errorf("y2021 day08: line %d: %w", i+1, err)
		}
		total += val
	}

	return strconv.FormatInt(total, 10), nil
}

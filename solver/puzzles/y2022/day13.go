package y2022

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2022, 13, 1, solveDay13Part1)
	registry.Register(2022, 13, 2, solveDay13Part2)
}

type day13Packet struct {
	isInt bool
	val   int
	list  []day13Packet
}

type day13Pair struct {
	left  day13Packet
	right day13Packet
}

type day13Parser struct {
	s   string
	pos int
}

func solveDay13Part1(ctx context.Context, input string) (string, error) {
	pairs, err := parseDay13Pairs(ctx, input)
	if err != nil {
		return "", err
	}

	sum := 0
	for i, pair := range pairs {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if compareDay13Packets(pair.left, pair.right) < 0 {
			sum += i + 1
		}
	}

	return strconv.Itoa(sum), nil
}

type day13TaggedPacket struct {
	pkt     day13Packet
	divider int
}

func day13DividerPacket(val int) day13Packet {
	return day13Packet{
		list: []day13Packet{
			{
				list: []day13Packet{
					{isInt: true, val: val},
				},
			},
		},
	}
}

func solveDay13Part2(ctx context.Context, input string) (string, error) {
	packets, err := parseDay13Packets(ctx, input)
	if err != nil {
		return "", err
	}

	tagged := make([]day13TaggedPacket, 0, len(packets)+2)
	for _, pkt := range packets {
		tagged = append(tagged, day13TaggedPacket{pkt: pkt})
	}
	tagged = append(tagged,
		day13TaggedPacket{pkt: day13DividerPacket(2), divider: 1},
		day13TaggedPacket{pkt: day13DividerPacket(6), divider: 2},
	)

	if err := ctx.Err(); err != nil {
		return "", err
	}

	slices.SortStableFunc(tagged, func(a, b day13TaggedPacket) int {
		return compareDay13Packets(a.pkt, b.pkt)
	})

	var pos2, pos6 int
	for i, item := range tagged {
		switch item.divider {
		case 1:
			pos2 = i + 1
		case 2:
			pos6 = i + 1
		}
	}

	return strconv.Itoa(pos2 * pos6), nil
}

// parseDay13Packets parses all non-empty packet lines, ignoring blank lines.
func parseDay13Packets(ctx context.Context, input string) ([]day13Packet, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var packets []day13Packet
	for i, raw := range lines {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		pkt, err := parseDay13Packet(trimmed)
		if err != nil {
			return nil, fmt.Errorf("y2022 day13: line %d: %w", i+1, err)
		}
		packets = append(packets, pkt)
	}

	if len(packets) == 0 {
		return nil, fmt.Errorf("y2022 day13: empty input")
	}

	return packets, nil
}

// parseDay13Pairs parses blank-line-separated pairs of distress signal packets.
func parseDay13Pairs(ctx context.Context, input string) ([]day13Pair, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var blocks [][]string
	var cur []string
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			if len(cur) > 0 {
				blocks = append(blocks, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, trimmed)
	}
	if len(cur) > 0 {
		blocks = append(blocks, cur)
	}

	if len(blocks) == 0 {
		return nil, fmt.Errorf("y2022 day13: empty input")
	}

	pairs := make([]day13Pair, 0, len(blocks))
	for i, block := range blocks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(block) != 2 {
			return nil, fmt.Errorf("y2022 day13: pair %d has %d lines, want 2", i+1, len(block))
		}
		left, err := parseDay13Packet(block[0])
		if err != nil {
			return nil, fmt.Errorf("y2022 day13: pair %d left: %w", i+1, err)
		}
		right, err := parseDay13Packet(block[1])
		if err != nil {
			return nil, fmt.Errorf("y2022 day13: pair %d right: %w", i+1, err)
		}
		pairs = append(pairs, day13Pair{left: left, right: right})
	}

	return pairs, nil
}

// parseDay13Packet parses a single packet line, which must be a list of integers and nested lists.
func parseDay13Packet(line string) (day13Packet, error) {
	p := &day13Parser{s: line}
	pkt, err := p.parseList()
	if err != nil {
		return day13Packet{}, err
	}
	if p.pos != len(p.s) {
		return day13Packet{}, fmt.Errorf("y2022 day13: unexpected trailing character %q at pos %d", p.s[p.pos], p.pos)
	}
	return pkt, nil
}

func (p *day13Parser) parseList() (day13Packet, error) {
	if p.pos >= len(p.s) || p.s[p.pos] != '[' {
		return day13Packet{}, fmt.Errorf("y2022 day13: expected '[' at pos %d", p.pos)
	}
	p.pos++

	if p.pos < len(p.s) && p.s[p.pos] == ']' {
		p.pos++
		return day13Packet{list: []day13Packet{}}, nil
	}

	var items []day13Packet
	for {
		val, err := p.parseValue()
		if err != nil {
			return day13Packet{}, err
		}
		items = append(items, val)

		if p.pos >= len(p.s) {
			return day13Packet{}, fmt.Errorf("y2022 day13: unclosed list at pos %d", p.pos)
		}
		switch p.s[p.pos] {
		case ',':
			p.pos++
		case ']':
			p.pos++
			return day13Packet{list: items}, nil
		default:
			return day13Packet{}, fmt.Errorf("y2022 day13: expected ',' or ']' at pos %d, got %q", p.pos, p.s[p.pos])
		}
	}
}

func (p *day13Parser) parseValue() (day13Packet, error) {
	if p.pos >= len(p.s) {
		return day13Packet{}, fmt.Errorf("y2022 day13: unexpected end of packet at pos %d", p.pos)
	}
	if p.s[p.pos] == '[' {
		return p.parseList()
	}

	start := p.pos
	if p.s[p.pos] == '-' {
		p.pos++
	}
	digitStart := p.pos
	for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		p.pos++
	}
	if p.pos == digitStart {
		return day13Packet{}, fmt.Errorf("y2022 day13: invalid value at pos %d", start)
	}

	n, err := strconv.Atoi(p.s[start:p.pos])
	if err != nil {
		return day13Packet{}, fmt.Errorf("y2022 day13: parse int %q: %w", p.s[start:p.pos], err)
	}
	return day13Packet{isInt: true, val: n}, nil
}

// compareDay13Packets returns -1 if left < right (right order), 1 if left > right, and 0 if equal.
func compareDay13Packets(left, right day13Packet) int {
	switch {
	case left.isInt && right.isInt:
		if left.val < right.val {
			return -1
		}
		if left.val > right.val {
			return 1
		}
		return 0
	case left.isInt:
		return compareDay13Packets(day13Packet{list: []day13Packet{left}}, right)
	case right.isInt:
		return compareDay13Packets(left, day13Packet{list: []day13Packet{right}})
	}

	n := min(len(left.list), len(right.list))
	for i := 0; i < n; i++ {
		if cmp := compareDay13Packets(left.list[i], right.list[i]); cmp != 0 {
			return cmp
		}
	}

	if len(left.list) < len(right.list) {
		return -1
	}
	if len(left.list) > len(right.list) {
		return 1
	}
	return 0
}

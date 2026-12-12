package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 16, 1, solveDay16Part1)
	registry.Register(2021, 16, 2, solveDay16Part2)
}

func parseDay16Bits(ctx context.Context, input string) ([]uint8, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, fmt.Errorf("y2021 day16: empty input")
	}

	bits := make([]uint8, 0, len(trimmed)*4)
	for i := 0; i < len(trimmed); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		ch := trimmed[i]
		var val uint8
		switch {
		case ch >= '0' && ch <= '9':
			val = ch - '0'
		case ch >= 'A' && ch <= 'F':
			val = ch - 'A' + 10
		case ch >= 'a' && ch <= 'f':
			val = ch - 'a' + 10
		default:
			return nil, fmt.Errorf("y2021 day16: invalid hex character %q at index %d", ch, i)
		}

		bits = append(bits,
			(val>>3)&1,
			(val>>2)&1,
			(val>>1)&1,
			val&1,
		)
	}

	return bits, nil
}

type day16BitReader struct {
	bits []uint8
	pos  int
}

func (r *day16BitReader) remaining() int {
	return len(r.bits) - r.pos
}

func (r *day16BitReader) readUint(n int) (uint64, error) {
	if n < 0 || n > 64 {
		return 0, fmt.Errorf("y2021 day16: invalid bit width %d", n)
	}
	if r.remaining() < n {
		return 0, fmt.Errorf("y2021 day16: unexpected end of bits (need %d, have %d)", n, r.remaining())
	}

	var v uint64
	for i := 0; i < n; i++ {
		v = (v << 1) | uint64(r.bits[r.pos+i])
	}
	r.pos += n
	return v, nil
}

type day16Packet struct {
	version    uint8
	typeID     uint8
	literal    uint64
	subPackets []day16Packet
}

func parseDay16Packet(ctx context.Context, r *day16BitReader) (day16Packet, error) {
	if err := ctx.Err(); err != nil {
		return day16Packet{}, err
	}

	ver, err := r.readUint(3)
	if err != nil {
		return day16Packet{}, err
	}
	typ, err := r.readUint(3)
	if err != nil {
		return day16Packet{}, err
	}

	pkt := day16Packet{
		version: uint8(ver),
		typeID:  uint8(typ),
	}

	if pkt.typeID == 4 {
		var literal uint64
		for {
			if err := ctx.Err(); err != nil {
				return day16Packet{}, err
			}
			more, err := r.readUint(1)
			if err != nil {
				return day16Packet{}, err
			}
			nibble, err := r.readUint(4)
			if err != nil {
				return day16Packet{}, err
			}
			literal = (literal << 4) | nibble
			if more == 0 {
				break
			}
		}
		pkt.literal = literal
		return pkt, nil
	}

	lenTypeID, err := r.readUint(1)
	if err != nil {
		return day16Packet{}, err
	}

	if lenTypeID == 0 {
		subLen, err := r.readUint(15)
		if err != nil {
			return day16Packet{}, err
		}
		if int(subLen) > r.remaining() {
			return day16Packet{}, fmt.Errorf("y2021 day16: sub-packet length %d exceeds remaining %d bits", subLen, r.remaining())
		}
		endPos := r.pos + int(subLen)
		for r.pos < endPos {
			sub, err := parseDay16Packet(ctx, r)
			if err != nil {
				return day16Packet{}, err
			}
			pkt.subPackets = append(pkt.subPackets, sub)
		}
		if r.pos != endPos {
			return day16Packet{}, fmt.Errorf("y2021 day16: sub-packets overran declared length (pos=%d, end=%d)", r.pos, endPos)
		}
		return pkt, nil
	}

	subCount, err := r.readUint(11)
	if err != nil {
		return day16Packet{}, err
	}
	for i := uint64(0); i < subCount; i++ {
		sub, err := parseDay16Packet(ctx, r)
		if err != nil {
			return day16Packet{}, err
		}
		pkt.subPackets = append(pkt.subPackets, sub)
	}
	return pkt, nil
}

func day16VersionSum(pkt day16Packet) int64 {
	sum := int64(pkt.version)
	for _, sub := range pkt.subPackets {
		sum += day16VersionSum(sub)
	}
	return sum
}

func solveDay16Part1(ctx context.Context, input string) (string, error) {
	bits, err := parseDay16Bits(ctx, input)
	if err != nil {
		return "", err
	}

	pkt, err := parseDay16Packet(ctx, &day16BitReader{bits: bits})
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(day16VersionSum(pkt), 10), nil
}

func evalDay16Packet(ctx context.Context, pkt day16Packet) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if pkt.typeID == 4 {
		return pkt.literal, nil
	}

	vals := make([]uint64, len(pkt.subPackets))
	for i, sub := range pkt.subPackets {
		v, err := evalDay16Packet(ctx, sub)
		if err != nil {
			return 0, err
		}
		vals[i] = v
	}

	switch pkt.typeID {
	case 0:
		if len(vals) == 0 {
			return 0, fmt.Errorf("y2021 day16: sum packet requires at least 1 sub-packet")
		}
		var sum uint64
		for _, v := range vals {
			sum += v
		}
		return sum, nil
	case 1:
		if len(vals) == 0 {
			return 0, fmt.Errorf("y2021 day16: product packet requires at least 1 sub-packet")
		}
		prod := uint64(1)
		for _, v := range vals {
			prod *= v
		}
		return prod, nil
	case 2:
		if len(vals) == 0 {
			return 0, fmt.Errorf("y2021 day16: minimum packet requires at least 1 sub-packet")
		}
		minVal := vals[0]
		for _, v := range vals[1:] {
			if v < minVal {
				minVal = v
			}
		}
		return minVal, nil
	case 3:
		if len(vals) == 0 {
			return 0, fmt.Errorf("y2021 day16: maximum packet requires at least 1 sub-packet")
		}
		maxVal := vals[0]
		for _, v := range vals[1:] {
			if v > maxVal {
				maxVal = v
			}
		}
		return maxVal, nil
	case 5:
		if len(vals) != 2 {
			return 0, fmt.Errorf("y2021 day16: greater-than packet requires exactly 2 sub-packets, got %d", len(vals))
		}
		if vals[0] > vals[1] {
			return 1, nil
		}
		return 0, nil
	case 6:
		if len(vals) != 2 {
			return 0, fmt.Errorf("y2021 day16: less-than packet requires exactly 2 sub-packets, got %d", len(vals))
		}
		if vals[0] < vals[1] {
			return 1, nil
		}
		return 0, nil
	case 7:
		if len(vals) != 2 {
			return 0, fmt.Errorf("y2021 day16: equal-to packet requires exactly 2 sub-packets, got %d", len(vals))
		}
		if vals[0] == vals[1] {
			return 1, nil
		}
		return 0, nil
	default:
		return 0, fmt.Errorf("y2021 day16: unknown packet type ID %d", pkt.typeID)
	}
}

func solveDay16Part2(ctx context.Context, input string) (string, error) {
	bits, err := parseDay16Bits(ctx, input)
	if err != nil {
		return "", err
	}

	pkt, err := parseDay16Packet(ctx, &day16BitReader{bits: bits})
	if err != nil {
		return "", err
	}

	val, err := evalDay16Packet(ctx, pkt)
	if err != nil {
		return "", err
	}

	return strconv.FormatUint(val, 10), nil
}

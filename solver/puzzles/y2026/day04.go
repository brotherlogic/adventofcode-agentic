package y2026

import (
	"context"
	"fmt"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day04NTTMod          uint64 = 998244353 // 119*2^23 + 1
	day04NTTRoot         uint64 = 3
	day04NTTMaxLen              = 1 << 23
	day04DirectThreshold        = 512
)

func init() {
	registry.Register(2026, 4, 1, solveDay04Part1)
	registry.Register(2026, 4, 2, solveDay04Part2)
}

func day04ColorIndex(ch byte) (int, bool) {
	switch ch {
	case 'r':
		return 0, true
	case 'o':
		return 1, true
	case 'y':
		return 2, true
	case 'g':
		return 3, true
	case 'b':
		return 4, true
	case 'v':
		return 5, true
	case '?':
		return -1, true
	default:
		return -1, false
	}
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var total int64
	barcodeCount := 0

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		period, err := minBarcodePeriod(ctx, trimmed, i+1)
		if err != nil {
			return "", err
		}

		total += int64(period)
		barcodeCount++
	}

	if barcodeCount == 0 {
		return "", fmt.Errorf("y2026 day04: empty input")
	}

	return strconv.FormatInt(total, 10), nil
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	var sb strings.Builder
	sb.Grow(len(normalized))

	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		sb.WriteString(trimmed)
	}

	if sb.Len() == 0 {
		return "", fmt.Errorf("y2026 day04: empty input")
	}

	period, err := minBarcodePeriod(ctx, sb.String(), 1)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(period), nil
}

func minBarcodePeriod(ctx context.Context, barcode string, lineNum int) (int, error) {
	n := len(barcode)
	knownPos := make([]int, 0, n)
	knownColor := make([]uint8, 0, n)
	var colorMask uint8

	for i := 0; i < n; i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}

		idx, ok := day04ColorIndex(barcode[i])
		if !ok {
			return 0, fmt.Errorf("y2026 day04: line %d: invalid barcode character %q", lineNum, barcode[i])
		}
		if idx >= 0 {
			knownPos = append(knownPos, i)
			knownColor = append(knownColor, uint8(idx))
			colorMask |= 1 << idx
		}
	}

	if bits.OnesCount8(colorMask) <= 1 {
		return 1, nil
	}

	if len(knownPos) > day04DirectThreshold {
		size := 1
		target := 2*n - 1
		for size < target {
			size <<= 1
		}
		if size <= day04NTTMaxLen {
			return minBarcodePeriodNTT(ctx, n, knownPos, knownColor, colorMask)
		}
	}

	return minBarcodePeriodDirect(ctx, n, knownPos, knownColor)
}

func minBarcodePeriodDirect(ctx context.Context, n int, knownPos []int, knownColor []uint8) (int, error) {
	badDiff := make([]bool, n)
	k := len(knownPos)

	for i := 0; i < k; i++ {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		pi := knownPos[i]
		ci := knownColor[i]
		for j := i + 1; j < k; j++ {
			if knownColor[j] != ci {
				badDiff[knownPos[j]-pi] = true
			}
		}
	}

	return minPeriodFromBadDiff(badDiff, n), nil
}

func minBarcodePeriodNTT(ctx context.Context, n int, knownPos []int, knownColor []uint8, colorMask uint8) (int, error) {
	size := 1
	target := 2*n - 1
	for size < target {
		size <<= 1
	}

	bufF := make([]uint32, size)
	sumF := make([]uint32, size)
	sumDiag := make([]uint32, size)

	for c := 0; c < 6; c++ {
		if colorMask&(1<<c) == 0 {
			continue
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		clear(bufF)
		for idx, pos := range knownPos {
			if knownColor[idx] == uint8(c) {
				bufF[pos] = 1
			}
		}

		day04NTT(bufF, false)

		for w := 0; w < size; w++ {
			rev := (size - w) & (size - 1)

			sf := uint64(sumF[w]) + uint64(bufF[w])
			if sf >= day04NTTMod {
				sf -= day04NTTMod
			}
			sumF[w] = uint32(sf)

			diag := (uint64(sumDiag[w]) + uint64(bufF[w])*uint64(bufF[rev])) % day04NTTMod
			sumDiag[w] = uint32(diag)
		}
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	for w := 0; w < size; w++ {
		rev := (size - w) & (size - 1)
		prod := (uint64(sumF[w]) * uint64(sumF[rev])) % day04NTTMod
		bufF[w] = uint32((prod + day04NTTMod - uint64(sumDiag[w])) % day04NTTMod)
	}

	day04NTT(bufF, true)

	badDiff := make([]bool, n)
	for d := 1; d < n; d++ {
		if bufF[d] != 0 {
			badDiff[d] = true
		}
	}

	return minPeriodFromBadDiff(badDiff, n), nil
}

func minPeriodFromBadDiff(badDiff []bool, n int) int {
	for p := 1; p < n; p++ {
		valid := true
		for d := p; d < n; d += p {
			if badDiff[d] {
				valid = false
				break
			}
		}
		if valid {
			return p
		}
	}
	return n
}

func day04NTT(a []uint32, invert bool) {
	m := len(a)
	for i, j := 1, 0; i < m; i++ {
		bit := m >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}

	for length := 2; length <= m; length <<= 1 {
		wlen := day04ModPow(day04NTTRoot, (day04NTTMod-1)/uint64(length))
		if invert {
			wlen = day04ModPow(wlen, day04NTTMod-2)
		}
		half := length >> 1
		for i := 0; i < m; i += length {
			w := uint64(1)
			for j := 0; j < half; j++ {
				u := uint64(a[i+j])
				v := (uint64(a[i+j+half]) * w) % day04NTTMod
				sum := u + v
				if sum >= day04NTTMod {
					sum -= day04NTTMod
				}
				diff := u + day04NTTMod - v
				if diff >= day04NTTMod {
					diff -= day04NTTMod
				}
				a[i+j] = uint32(sum)
				a[i+j+half] = uint32(diff)
				w = (w * wlen) % day04NTTMod
			}
		}
	}

	if invert {
		invM := day04ModPow(uint64(m), day04NTTMod-2)
		for i := range a {
			a[i] = uint32((uint64(a[i]) * invM) % day04NTTMod)
		}
	}
}

func day04ModPow(base, exp uint64) uint64 {
	res := uint64(1)
	base %= day04NTTMod
	for exp > 0 {
		if exp&1 != 0 {
			res = (res * base) % day04NTTMod
		}
		base = (base * base) % day04NTTMod
		exp >>= 1
	}
	return res
}

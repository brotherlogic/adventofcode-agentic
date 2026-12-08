package y2016

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 9, 1, solveDay09Part1)
}

func stripDay09Whitespace(input string) []rune {
	out := make([]rune, 0, len(input))
	for _, r := range input {
		if !unicode.IsSpace(r) {
			out = append(out, r)
		}
	}
	return out
}

func parseDay09UnsignedInt64(s string) (int64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid non-negative integer %q", s)
		}
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid non-negative integer %q: %w", s, err)
	}
	return v, nil
}

func parseDay09Marker(data []rune, openIdx int) (length int, repeat int64, dataStart int, err error) {
	closeIdx := -1
	for j := openIdx + 1; j < len(data); j++ {
		if data[j] == ')' {
			closeIdx = j
			break
		}
	}
	if closeIdx == -1 {
		return 0, 0, 0, fmt.Errorf("y2016 day09: unclosed marker at offset %d", openIdx)
	}

	marker := string(data[openIdx+1 : closeIdx])
	lenStr, repStr, ok := strings.Cut(marker, "x")
	if !ok {
		return 0, 0, 0, fmt.Errorf("y2016 day09: malformed marker %q", marker)
	}

	length64, err := parseDay09UnsignedInt64(lenStr)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("y2016 day09: invalid marker length in %q: %w", marker, err)
	}
	repeat, err = parseDay09UnsignedInt64(repStr)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("y2016 day09: invalid marker repeat in %q: %w", marker, err)
	}

	dataStart = closeIdx + 1
	remaining := int64(len(data) - dataStart)
	if length64 > remaining {
		return 0, 0, 0, fmt.Errorf("y2016 day09: marker (%dx%d) exceeds remaining input (%d)", length64, repeat, remaining)
	}

	return int(length64), repeat, dataStart, nil
}

func addDay09Length(total, delta int64) (int64, error) {
	if delta > math.MaxInt64-total {
		return 0, fmt.Errorf("y2016 day09: decompressed length overflows int64")
	}
	return total + delta, nil
}

func decompressedLengthV1(ctx context.Context, data []rune) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if len(data) == 0 {
		return 0, fmt.Errorf("y2016 day09: empty input")
	}

	var total int64
	steps := 0
	for i := 0; i < len(data); {
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		steps++

		if data[i] != '(' {
			var err error
			total, err = addDay09Length(total, 1)
			if err != nil {
				return 0, err
			}
			i++
			continue
		}

		length, repeat, dataStart, err := parseDay09Marker(data, i)
		if err != nil {
			return 0, err
		}

		if length > 0 && repeat > 0 {
			len64 := int64(length)
			if repeat > math.MaxInt64/len64 {
				return 0, fmt.Errorf("y2016 day09: decompressed length overflows int64")
			}
			total, err = addDay09Length(total, len64*repeat)
			if err != nil {
				return 0, err
			}
		}
		i = dataStart + length
	}

	return total, nil
}

func solveDay09Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data := stripDay09Whitespace(input)
	total, err := decompressedLengthV1(ctx, data)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(total, 10), nil
}

package y2020

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day14BitWidth        = 36
	day14Mask36   uint64 = (uint64(1) << day14BitWidth) - 1
)

func init() {
	registry.Register(2020, 14, 1, solveDay14Part1)
	registry.Register(2020, 14, 2, solveDay14Part2)
}

type day14Mask struct {
	orMask    uint64
	andMask   uint64
	floatMask uint64
}

func parseDay14Mask(raw string) (day14Mask, error) {
	if len(raw) != day14BitWidth {
		return day14Mask{}, fmt.Errorf("y2020 day14: expected %d-bit mask, got length %d", day14BitWidth, len(raw))
	}

	orMask := uint64(0)
	andMask := day14Mask36
	floatMask := uint64(0)
	for i := 0; i < day14BitWidth; i++ {
		bit := uint64(1) << (day14BitWidth - 1 - i)
		switch raw[i] {
		case '1':
			orMask |= bit
		case '0':
			andMask &^= bit
		case 'X':
			floatMask |= bit
		default:
			return day14Mask{}, fmt.Errorf("y2020 day14: invalid mask character %q at index %d", raw[i], i)
		}
	}

	return day14Mask{
		orMask:    orMask,
		andMask:   andMask,
		floatMask: floatMask,
	}, nil
}

func parseDay14MemWrite(lhs, rhs string) (uint64, uint64, error) {
	if !strings.HasPrefix(lhs, "mem[") || !strings.HasSuffix(lhs, "]") {
		return 0, 0, fmt.Errorf("y2020 day14: invalid memory target %q", lhs)
	}

	addrStr := strings.TrimSpace(lhs[len("mem[") : len(lhs)-1])
	addr, err := strconv.ParseUint(addrStr, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2020 day14: invalid memory address %q: %w", addrStr, err)
	}
	if addr > day14Mask36 {
		return 0, 0, fmt.Errorf("y2020 day14: memory address %d exceeds 36 bits", addr)
	}

	val, err := strconv.ParseUint(rhs, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("y2020 day14: invalid value %q: %w", rhs, err)
	}
	if val > day14Mask36 {
		return 0, 0, fmt.Errorf("y2020 day14: value %d exceeds 36 bits", val)
	}

	return addr, val, nil
}

func solveDay14Part1(ctx context.Context, input string) (string, error) {
	return solveDay14(ctx, input, func(_ context.Context, mem map[uint64]uint64, mask day14Mask, addr, val uint64) error {
		mem[addr] = (val & mask.andMask) | mask.orMask
		return nil
	})
}

func solveDay14Part2(ctx context.Context, input string) (string, error) {
	return solveDay14(ctx, input, func(ctx context.Context, mem map[uint64]uint64, mask day14Mask, addr, val uint64) error {
		base := (addr | mask.orMask) &^ mask.floatMask
		sub := mask.floatMask
		writes := 0
		for {
			if writes&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			writes++
			target := base | sub
			if val == 0 {
				delete(mem, target)
			} else {
				mem[target] = val
			}
			if sub == 0 {
				break
			}
			sub = (sub - 1) & mask.floatMask
		}
		return nil
	})
}

func solveDay14(
	ctx context.Context,
	input string,
	writeFn func(ctx context.Context, mem map[uint64]uint64, mask day14Mask, addr, val uint64) error,
) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rawLines := strings.Split(input, "\n")
	hasInstruction := false
	hasMask := false
	var curMask day14Mask
	mem := make(map[uint64]uint64)

	for i, raw := range rawLines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		lhs, rhs, ok := strings.Cut(line, "=")
		if !ok {
			return "", fmt.Errorf("y2020 day14: missing '=' in line %q", line)
		}
		lhs = strings.TrimSpace(lhs)
		rhs = strings.TrimSpace(rhs)

		if lhs == "mask" {
			mask, err := parseDay14Mask(rhs)
			if err != nil {
				return "", err
			}
			curMask = mask
			hasMask = true
			hasInstruction = true
			continue
		}

		if strings.HasPrefix(lhs, "mem[") {
			if !hasMask {
				return "", fmt.Errorf("y2020 day14: memory write %q before initial mask", line)
			}
			addr, val, err := parseDay14MemWrite(lhs, rhs)
			if err != nil {
				return "", err
			}
			if err := writeFn(ctx, mem, curMask, addr, val); err != nil {
				return "", err
			}
			hasInstruction = true
			continue
		}

		return "", fmt.Errorf("y2020 day14: unknown instruction %q", line)
	}

	if !hasInstruction {
		return "", fmt.Errorf("y2020 day14: empty input")
	}

	sum := new(big.Int)
	var term big.Int
	i := 0
	for _, val := range mem {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		i++
		term.SetUint64(val)
		sum.Add(sum, &term)
	}

	return sum.String(), nil
}

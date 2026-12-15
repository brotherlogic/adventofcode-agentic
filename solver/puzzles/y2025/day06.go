package y2025

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2025, 6, 1, solveDay06Part1)
	registry.Register(2025, 6, 2, solveDay06Part2)
}

type day06Span struct {
	start int
	end   int
}

type day06Problem struct {
	nums []*big.Int
	op   byte
}

func normalizeDay06Lines(ctx context.Context, input string) ([]string, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		if start&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		start++
	}

	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		if end&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		end--
	}

	lines = lines[start:end]
	if len(lines) < 2 {
		return nil, 0, fmt.Errorf("y2025 day06: expected at least 2 non-empty lines, got %d", len(lines))
	}

	maxWidth := 0
	for i, line := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		if strings.TrimSpace(line) == "" {
			return nil, 0, fmt.Errorf("y2025 day06: unexpected blank line at row %d", i+1)
		}
		if len(line) > maxWidth {
			maxWidth = len(line)
		}
	}

	return lines, maxWidth, nil
}

func findDay06Spans(ctx context.Context, lines []string, maxWidth int) ([]day06Span, error) {
	var spans []day06Span
	inSpan := false
	spanStart := 0

	for c := 0; c < maxWidth; c++ {
		if c&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		isSep := true
		for _, line := range lines {
			if c < len(line) && line[c] != ' ' {
				isSep = false
				break
			}
		}

		if isSep {
			if inSpan {
				spans = append(spans, day06Span{start: spanStart, end: c})
				inSpan = false
			}
		} else if !inSpan {
			spanStart = c
			inSpan = true
		}
	}

	if inSpan {
		spans = append(spans, day06Span{start: spanStart, end: maxWidth})
	}

	if len(spans) == 0 {
		return nil, fmt.Errorf("y2025 day06: no problem columns found")
	}

	return spans, nil
}

func sliceDay06Cell(line string, span day06Span) string {
	if span.start >= len(line) {
		return ""
	}
	end := min(span.end, len(line))
	return strings.TrimSpace(line[span.start:end])
}

func parseDay06Uint(s string) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("empty integer")
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return nil, fmt.Errorf("invalid digit %q in %q", s[i], s)
		}
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return nil, fmt.Errorf("failed to parse integer %q", s)
	}
	return n, nil
}

func parseDay06Problems(ctx context.Context, input string) ([]day06Problem, error) {
	lines, maxWidth, err := normalizeDay06Lines(ctx, input)
	if err != nil {
		return nil, err
	}

	spans, err := findDay06Spans(ctx, lines, maxWidth)
	if err != nil {
		return nil, err
	}

	opRow := lines[len(lines)-1]
	numRows := lines[:len(lines)-1]
	problems := make([]day06Problem, 0, len(spans))

	for idx, span := range spans {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		opStr := sliceDay06Cell(opRow, span)
		if opStr != "+" && opStr != "*" {
			return nil, fmt.Errorf("y2025 day06: problem %d: invalid operator %q", idx+1, opStr)
		}

		nums := make([]*big.Int, 0, len(numRows))
		for rowIdx, row := range numRows {
			cell := sliceDay06Cell(row, span)
			if cell == "" {
				continue
			}
			n, err := parseDay06Uint(cell)
			if err != nil {
				return nil, fmt.Errorf("y2025 day06: problem %d row %d: %w", idx+1, rowIdx+1, err)
			}
			nums = append(nums, n)
		}

		if len(nums) == 0 {
			return nil, fmt.Errorf("y2025 day06: problem %d: no numbers provided", idx+1)
		}

		problems = append(problems, day06Problem{
			nums: nums,
			op:   opStr[0],
		})
	}

	return problems, nil
}

func parseDay06Part2Problems(ctx context.Context, input string) ([]day06Problem, error) {
	lines, maxWidth, err := normalizeDay06Lines(ctx, input)
	if err != nil {
		return nil, err
	}

	spans, err := findDay06Spans(ctx, lines, maxWidth)
	if err != nil {
		return nil, err
	}

	opRow := lines[len(lines)-1]
	numRows := lines[:len(lines)-1]
	problems := make([]day06Problem, 0, len(spans))
	digits := make([]byte, 0, len(numRows))

	for idx := len(spans) - 1; idx >= 0; idx-- {
		if idx&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		span := spans[idx]
		opStr := sliceDay06Cell(opRow, span)
		if opStr != "+" && opStr != "*" {
			return nil, fmt.Errorf("y2025 day06: problem %d: invalid operator %q", idx+1, opStr)
		}

		nums := make([]*big.Int, 0, span.end-span.start)
		for col := span.end - 1; col >= span.start; col-- {
			if col&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}

			digits = digits[:0]
			for rowIdx, row := range numRows {
				if col >= len(row) || row[col] == ' ' {
					continue
				}
				ch := row[col]
				if ch < '0' || ch > '9' {
					return nil, fmt.Errorf("y2025 day06: problem %d row %d col %d: invalid character %q", idx+1, rowIdx+1, col+1, ch)
				}
				digits = append(digits, ch)
			}

			if len(digits) == 0 {
				continue
			}

			n, err := parseDay06Uint(string(digits))
			if err != nil {
				return nil, fmt.Errorf("y2025 day06: problem %d col %d: %w", idx+1, col+1, err)
			}
			nums = append(nums, n)
		}

		if len(nums) == 0 {
			return nil, fmt.Errorf("y2025 day06: problem %d: no numbers provided", idx+1)
		}

		problems = append(problems, day06Problem{
			nums: nums,
			op:   opStr[0],
		})
	}

	return problems, nil
}

func evalDay06Problems(ctx context.Context, problems []day06Problem) (string, error) {
	grandTotal := new(big.Int)
	for i, p := range problems {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		var acc *big.Int
		switch p.op {
		case '+':
			acc = new(big.Int)
			for _, n := range p.nums {
				acc.Add(acc, n)
			}
		case '*':
			acc = big.NewInt(1)
			for _, n := range p.nums {
				acc.Mul(acc, n)
			}
		default:
			return "", fmt.Errorf("y2025 day06: unsupported operator %q", p.op)
		}
		grandTotal.Add(grandTotal, acc)
	}

	return grandTotal.String(), nil
}

func solveDay06Part1(ctx context.Context, input string) (string, error) {
	problems, err := parseDay06Problems(ctx, input)
	if err != nil {
		return "", err
	}
	return evalDay06Problems(ctx, problems)
}

func solveDay06Part2(ctx context.Context, input string) (string, error) {
	problems, err := parseDay06Part2Problems(ctx, input)
	if err != nil {
		return "", err
	}
	return evalDay06Problems(ctx, problems)
}

package y2023

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 12, 1, solveDay12Part1)
	registry.Register(2023, 12, 2, solveDay12Part2)
}

type day12Row struct {
	pattern string
	groups  []int
}

func solveDay12Part1(ctx context.Context, input string) (string, error) {
	return solveDay12(ctx, input, 1)
}

func solveDay12Part2(ctx context.Context, input string) (string, error) {
	return solveDay12(ctx, input, 5)
}

func solveDay12(ctx context.Context, input string, copies int) (string, error) {
	rows, err := parseDay12Rows(ctx, input)
	if err != nil {
		return "", err
	}

	var total int64
	for i, row := range rows {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		unfolded := unfoldDay12Row(row, copies)
		ways, err := countDay12Arrangements(unfolded.pattern, unfolded.groups)
		if err != nil {
			return "", fmt.Errorf("y2023 day12: row %d: %w", i+1, err)
		}

		total, err = addInt64Checked(total, ways)
		if err != nil {
			return "", fmt.Errorf("y2023 day12: total sum: %w", err)
		}
	}

	return strconv.FormatInt(total, 10), nil
}

func unfoldDay12Row(row day12Row, copies int) day12Row {
	if copies <= 1 {
		return row
	}

	var pb strings.Builder
	pb.Grow(len(row.pattern)*copies + copies - 1)
	groups := make([]int, 0, len(row.groups)*copies)

	for c := 0; c < copies; c++ {
		if c > 0 {
			pb.WriteByte('?')
		}
		pb.WriteString(row.pattern)
		groups = append(groups, row.groups...)
	}

	return day12Row{
		pattern: pb.String(),
		groups:  groups,
	}
}

func parseDay12Rows(ctx context.Context, input string) ([]day12Row, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	rawLines := strings.Split(input, "\n")
	rows := make([]day12Row, 0, len(rawLines))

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

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2023 day12: line %d: expected 2 fields, got %d", i+1, len(fields))
		}

		pattern := fields[0]
		if pattern == "" {
			return nil, fmt.Errorf("y2023 day12: line %d: empty pattern", i+1)
		}
		for idx := 0; idx < len(pattern); idx++ {
			switch pattern[idx] {
			case '.', '#', '?':
			default:
				return nil, fmt.Errorf("y2023 day12: line %d: invalid spring state %q at index %d", i+1, pattern[idx], idx)
			}
		}

		groupTokens := strings.Split(fields[1], ",")
		if len(groupTokens) == 0 {
			return nil, fmt.Errorf("y2023 day12: line %d: empty groups list", i+1)
		}

		groups := make([]int, len(groupTokens))
		for j, tok := range groupTokens {
			if tok == "" {
				return nil, fmt.Errorf("y2023 day12: line %d: empty group token at index %d", i+1, j)
			}
			val, err := strconv.Atoi(tok)
			if err != nil || val <= 0 {
				return nil, fmt.Errorf("y2023 day12: line %d: invalid group size %q", i+1, tok)
			}
			groups[j] = val
		}

		rows = append(rows, day12Row{
			pattern: pattern,
			groups:  groups,
		})
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("y2023 day12: empty input")
	}

	return rows, nil
}

func countDay12Arrangements(pattern string, groups []int) (int64, error) {
	n := len(pattern)
	m := len(groups)

	dotPrefix := make([]int, n+1)
	hashPrefix := make([]int, n+1)
	for k := 0; k < n; k++ {
		dotPrefix[k+1] = dotPrefix[k]
		hashPrefix[k+1] = hashPrefix[k]
		switch pattern[k] {
		case '.':
			dotPrefix[k+1]++
		case '#':
			hashPrefix[k+1]++
		}
	}

	next := make([]int64, n+1)
	curr := make([]int64, n+1)

	for i := 0; i <= n; i++ {
		if hashPrefix[n] == hashPrefix[i] {
			next[i] = 1
		}
	}

	for j := m - 1; j >= 0; j-- {
		g := groups[j]
		curr[n] = 0

		for i := n - 1; i >= 0; i-- {
			var ways int64
			if pattern[i] == '.' || pattern[i] == '?' {
				ways = curr[i+1]
			}

			if i+g <= n && dotPrefix[i+g]-dotPrefix[i] == 0 {
				var add int64
				var matched bool
				if i+g == n {
					add = next[n]
					matched = true
				} else if pattern[i+g] != '#' {
					add = next[i+g+1]
					matched = true
				}
				if matched {
					var err error
					ways, err = addInt64Checked(ways, add)
					if err != nil {
						return 0, err
					}
				}
			}

			curr[i] = ways
		}

		next, curr = curr, next
	}

	return next[0], nil
}

func addInt64Checked(a, b int64) (int64, error) {
	if (b > 0 && a > math.MaxInt64-b) || (b < 0 && a < math.MinInt64-b) {
		return 0, fmt.Errorf("int64 overflow adding %d and %d", a, b)
	}
	return a + b, nil
}

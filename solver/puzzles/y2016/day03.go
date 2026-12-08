package y2016

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2016, 3, 1, solveDay03Part1)
	registry.Register(2016, 3, 2, solveDay03Part2)
}

func parseDay03Triangles(input string) ([][3]int64, error) {
	rawLines := strings.Split(input, "\n")
	triangles := make([][3]int64, 0, len(rawLines))

	for i, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("y2016 day03: line %d has %d fields, expected 3", i+1, len(fields))
		}

		var tri [3]int64
		for j := 0; j < 3; j++ {
			v, err := strconv.ParseInt(fields[j], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2016 day03: line %d field %d: %w", i+1, j+1, err)
			}
			tri[j] = v
		}
		triangles = append(triangles, tri)
	}

	if len(triangles) == 0 {
		return nil, fmt.Errorf("y2016 day03: empty input")
	}

	return triangles, nil
}

func isValidTriangle(a, b, c int64) bool {
	return a > 0 && b > 0 && c > 0 && a > c-b && a > b-c && b > a-c
}

func solveDay03Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	triangles, err := parseDay03Triangles(input)
	if err != nil {
		return "", err
	}

	count := 0
	for i, t := range triangles {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if isValidTriangle(t[0], t[1], t[2]) {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

func solveDay03Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	rows, err := parseDay03Triangles(input)
	if err != nil {
		return "", err
	}
	if len(rows)%3 != 0 {
		return "", fmt.Errorf("y2016 day03 part 2: row count %d is not a multiple of 3", len(rows))
	}

	count := 0
	for i := 0; i < len(rows); i += 3 {
		if (i/3)&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		for col := 0; col < 3; col++ {
			if isValidTriangle(rows[i][col], rows[i+1][col], rows[i+2][col]) {
				count++
			}
		}
	}

	return strconv.Itoa(count), nil
}

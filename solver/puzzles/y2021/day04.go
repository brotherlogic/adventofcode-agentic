package y2021

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2021, 4, 1, solveDay04Part1)
	registry.Register(2021, 4, 2, solveDay04Part2)
}

type day04Board struct {
	nums   [5][5]int64
	marked [5][5]bool
}

func (b *day04Board) mark(draw int64) bool {
	won := false
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			if b.nums[r][c] == draw {
				b.marked[r][c] = true
				if b.rowComplete(r) || b.colComplete(c) {
					won = true
				}
			}
		}
	}
	return won
}

func (b *day04Board) rowComplete(row int) bool {
	for c := 0; c < 5; c++ {
		if !b.marked[row][c] {
			return false
		}
	}
	return true
}

func (b *day04Board) colComplete(col int) bool {
	for r := 0; r < 5; r++ {
		if !b.marked[r][col] {
			return false
		}
	}
	return true
}

func (b *day04Board) unmarkedSum() *big.Int {
	sum := new(big.Int)
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			if !b.marked[r][c] {
				sum.Add(sum, big.NewInt(b.nums[r][c]))
			}
		}
	}
	return sum
}

func parseDay04Draws(line string) ([]int64, error) {
	parts := strings.Split(line, ",")
	draws := make([]int64, 0, len(parts))
	for i, part := range parts {
		tok := strings.TrimSpace(part)
		if tok == "" {
			return nil, fmt.Errorf("y2021 day04: empty draw token at index %d", i)
		}
		val, err := strconv.ParseInt(tok, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("y2021 day04: invalid draw integer %q at index %d: %w", tok, i, err)
		}
		draws = append(draws, val)
	}
	if len(draws) == 0 {
		return nil, fmt.Errorf("y2021 day04: empty draw list")
	}
	return draws, nil
}

func parseDay04Board(rows []string, boardIndex int) (day04Board, error) {
	var board day04Board
	if len(rows) != 5 {
		return board, fmt.Errorf("y2021 day04: board %d has %d rows, want 5", boardIndex+1, len(rows))
	}
	for r, row := range rows {
		fields := strings.Fields(row)
		if len(fields) != 5 {
			return board, fmt.Errorf("y2021 day04: board %d row %d has %d columns, want 5", boardIndex+1, r+1, len(fields))
		}
		for c, field := range fields {
			val, err := strconv.ParseInt(field, 10, 64)
			if err != nil {
				return board, fmt.Errorf("y2021 day04: board %d row %d col %d invalid integer %q: %w", boardIndex+1, r+1, c+1, field, err)
			}
			board.nums[r][c] = val
		}
	}
	return board, nil
}

func parseDay04Input(ctx context.Context, input string) ([]int64, []day04Board, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	lines := strings.Split(input, "\n")
	var draws []int64
	hasDraws := false
	var currentRows []string
	var boards []day04Board

	flushBoard := func() error {
		if len(currentRows) == 0 {
			return nil
		}
		board, err := parseDay04Board(currentRows, len(boards))
		if err != nil {
			return err
		}
		boards = append(boards, board)
		currentRows = currentRows[:0]
		return nil
	}

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		line := strings.TrimSpace(rawLine)
		if line == "" {
			if err := flushBoard(); err != nil {
				return nil, nil, err
			}
			continue
		}

		if !hasDraws {
			var err error
			draws, err = parseDay04Draws(line)
			if err != nil {
				return nil, nil, err
			}
			hasDraws = true
			continue
		}

		currentRows = append(currentRows, line)
	}

	if err := flushBoard(); err != nil {
		return nil, nil, err
	}

	if !hasDraws {
		return nil, nil, fmt.Errorf("y2021 day04: empty input")
	}
	if len(boards) == 0 {
		return nil, nil, fmt.Errorf("y2021 day04: no boards provided")
	}

	return draws, boards, nil
}

func solveDay04Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	draws, boards, err := parseDay04Input(ctx, input)
	if err != nil {
		return "", err
	}

	for i, draw := range draws {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for b := range boards {
			if b&255 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			if boards[b].mark(draw) {
				score := boards[b].unmarkedSum()
				score.Mul(score, big.NewInt(draw))
				return score.String(), nil
			}
		}
	}

	return "", fmt.Errorf("y2021 day04: no board won after %d draws", len(draws))
}

func solveDay04Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	draws, boards, err := parseDay04Input(ctx, input)
	if err != nil {
		return "", err
	}

	won := make([]bool, len(boards))
	remaining := len(boards)
	var lastScore *big.Int

	for i, draw := range draws {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		for b := range boards {
			if b&255 == 0 {
				if err := ctx.Err(); err != nil {
					return "", err
				}
			}
			if won[b] {
				continue
			}
			if boards[b].mark(draw) {
				won[b] = true
				remaining--
				score := boards[b].unmarkedSum()
				score.Mul(score, big.NewInt(draw))
				lastScore = score
				if remaining == 0 {
					return lastScore.String(), nil
				}
			}
		}
	}

	if lastScore != nil {
		return lastScore.String(), nil
	}

	return "", fmt.Errorf("y2021 day04: no board won after %d draws", len(draws))
}

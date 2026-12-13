package y2021

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21TrackSize  = 10
	day21DieSides   = 100
	day21Part1Limit = 1000
)

func init() {
	registry.Register(2021, 21, 1, solveDay21Part1)
}

type day21DeterministicDie struct {
	next  int
	rolls int
}

func (d *day21DeterministicDie) roll() int {
	val := d.next
	d.next = (d.next % day21DieSides) + 1
	d.rolls++
	return val
}

func (d *day21DeterministicDie) rollThree() int {
	return d.roll() + d.roll() + d.roll()
}

func parseDay21Input(input string) ([2]int, error) {
	var start [2]int
	var seen [2]bool

	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	count := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		count++

		var idx int
		var rest string
		switch {
		case strings.HasPrefix(line, "Player 1 starting position:"):
			idx = 0
			rest = strings.TrimPrefix(line, "Player 1 starting position:")
		case strings.HasPrefix(line, "Player 2 starting position:"):
			idx = 1
			rest = strings.TrimPrefix(line, "Player 2 starting position:")
		default:
			return start, fmt.Errorf("y2021 day21: unexpected line %q", line)
		}

		if seen[idx] {
			return start, fmt.Errorf("y2021 day21: duplicate player %d starting position", idx+1)
		}

		pos, err := strconv.Atoi(strings.TrimSpace(rest))
		if err != nil {
			return start, fmt.Errorf("y2021 day21: invalid starting position %q: %w", strings.TrimSpace(rest), err)
		}
		if pos < 1 || pos > day21TrackSize {
			return start, fmt.Errorf("y2021 day21: starting position %d out of range [1, %d]", pos, day21TrackSize)
		}

		start[idx] = pos
		seen[idx] = true
	}

	if count == 0 {
		return start, fmt.Errorf("y2021 day21: empty input")
	}
	if !seen[0] || !seen[1] {
		return start, fmt.Errorf("y2021 day21: expected both Player 1 and Player 2 starting positions")
	}

	return start, nil
}

func playDay21Part1(ctx context.Context, start [2]int) (loserScore, rolls int, err error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}

	pos := start
	var scores [2]int
	die := day21DeterministicDie{next: 1}
	turn := 0

	for step := 0; ; step++ {
		if step&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, 0, err
			}
		}

		move := die.rollThree()
		pos[turn] = (pos[turn]-1+move)%day21TrackSize + 1
		scores[turn] += pos[turn]
		if scores[turn] >= day21Part1Limit {
			return scores[1-turn], die.rolls, nil
		}
		turn = 1 - turn
	}
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	start, err := parseDay21Input(input)
	if err != nil {
		return "", err
	}

	loserScore, rolls, err := playDay21Part1(ctx, start)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(loserScore * rolls), nil
}

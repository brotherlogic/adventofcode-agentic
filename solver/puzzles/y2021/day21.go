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
	day21Part2Limit = 21
)

func init() {
	registry.Register(2021, 21, 1, solveDay21Part1)
	registry.Register(2021, 21, 2, solveDay21Part2)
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

var day21DiracRollCounts = [7]struct {
	sum   int
	count uint64
}{
	{sum: 3, count: 1},
	{sum: 4, count: 3},
	{sum: 5, count: 6},
	{sum: 6, count: 7},
	{sum: 7, count: 6},
	{sum: 8, count: 3},
	{sum: 9, count: 1},
}

type day21QuantumMemoEntry struct {
	done bool
	wins [2]uint64
}

func playDay21Part2WithLimit(ctx context.Context, start [2]int, limit int) (uint64, uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	if limit <= 0 {
		return 0, 0, fmt.Errorf("y2021 day21: limit %d must be positive", limit)
	}

	memo := make([]day21QuantumMemoEntry, day21TrackSize*limit*day21TrackSize*limit)
	steps := 0

	var dfs func(currPos, currScore, otherPos, otherScore int) ([2]uint64, error)
	dfs = func(currPos, currScore, otherPos, otherScore int) ([2]uint64, error) {
		steps++
		if steps&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return [2]uint64{}, err
			}
		}

		idx := (((currPos-1)*limit+currScore)*day21TrackSize+(otherPos-1))*limit + otherScore
		if memo[idx].done {
			return memo[idx].wins, nil
		}

		var wins [2]uint64
		for _, rc := range day21DiracRollCounts {
			nextPos := (currPos-1+rc.sum)%day21TrackSize + 1
			nextScore := currScore + nextPos
			if nextScore >= limit {
				wins[0] += rc.count
				continue
			}

			sub, err := dfs(otherPos, otherScore, nextPos, nextScore)
			if err != nil {
				return [2]uint64{}, err
			}
			wins[0] += rc.count * sub[1]
			wins[1] += rc.count * sub[0]
		}

		memo[idx] = day21QuantumMemoEntry{done: true, wins: wins}
		return wins, nil
	}

	wins, err := dfs(start[0], 0, start[1], 0)
	if err != nil {
		return 0, 0, err
	}
	return wins[0], wins[1], nil
}

func playDay21Part2(ctx context.Context, start [2]int) (uint64, uint64, error) {
	return playDay21Part2WithLimit(ctx, start, day21Part2Limit)
}

func solveDay21Part2(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	start, err := parseDay21Input(input)
	if err != nil {
		return "", err
	}

	p1Wins, p2Wins, err := playDay21Part2(ctx, start)
	if err != nil {
		return "", err
	}

	winnerWins := p1Wins
	if p2Wins > winnerWins {
		winnerWins = p2Wins
	}
	return strconv.FormatUint(winnerWins, 10), nil
}

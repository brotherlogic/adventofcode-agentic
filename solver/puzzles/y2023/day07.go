package y2023

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2023, 7, 1, solveDay07Part1)
}

const (
	day07HandHighCard uint32 = iota
	day07HandOnePair
	day07HandTwoPair
	day07HandThreeKind
	day07HandFullHouse
	day07HandFourKind
	day07HandFiveKind
)

type day07Hand struct {
	sortKey uint32
	bid     int64
}

func solveDay07Part1(ctx context.Context, input string) (string, error) {
	hands, err := parseDay07Hands(ctx, input)
	if err != nil {
		return "", err
	}

	slices.SortFunc(hands, func(a, b day07Hand) int {
		if c := cmp.Compare(a.sortKey, b.sortKey); c != 0 {
			return c
		}
		return cmp.Compare(a.bid, b.bid)
	})

	var total uint64
	for i, hand := range hands {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		rank := uint64(i + 1)
		hi, term := bits.Mul64(rank, uint64(hand.bid))
		if hi > 0 || term > math.MaxInt64 {
			return "", fmt.Errorf("y2023 day07: winnings overflow at rank %d", rank)
		}

		sum, carry := bits.Add64(total, term, 0)
		if carry > 0 || sum > math.MaxInt64 {
			return "", fmt.Errorf("y2023 day07: total winnings overflow")
		}
		total = sum
	}

	return strconv.FormatInt(int64(total), 10), nil
}

func parseDay07Hands(ctx context.Context, input string) ([]day07Hand, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	lines := strings.Split(input, "\n")
	hands := make([]day07Hand, 0, len(lines))

	for i, rawLine := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("y2023 day07: expected 2 fields in line %q, got %d", line, len(fields))
		}

		handStr := fields[0]
		if len(handStr) != 5 {
			return nil, fmt.Errorf("y2023 day07: expected 5-card hand, got %q", handStr)
		}

		var cards [5]uint32
		for j := 0; j < 5; j++ {
			s, ok := day07CardStrength(handStr[j])
			if !ok {
				return nil, fmt.Errorf("y2023 day07: invalid card %q in hand %q", handStr[j], handStr)
			}
			cards[j] = s
		}

		bid, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || bid < 0 {
			return nil, fmt.Errorf("y2023 day07: invalid non-negative bid %q", fields[1])
		}

		handType := day07ClassifyHand(cards)
		sortKey := (handType << 20) | (cards[0] << 16) | (cards[1] << 12) | (cards[2] << 8) | (cards[3] << 4) | cards[4]
		hands = append(hands, day07Hand{
			sortKey: sortKey,
			bid:     bid,
		})
	}

	if len(hands) == 0 {
		return nil, fmt.Errorf("y2023 day07: no hands in input")
	}

	return hands, nil
}

func day07CardStrength(b byte) (uint32, bool) {
	if b >= '2' && b <= '9' {
		return uint32(b - '2'), true
	}
	switch b {
	case 'T':
		return 8, true
	case 'J':
		return 9, true
	case 'Q':
		return 10, true
	case 'K':
		return 11, true
	case 'A':
		return 12, true
	default:
		return 0, false
	}
}

func day07ClassifyHand(cards [5]uint32) uint32 {
	var counts [13]int
	for _, c := range cards {
		counts[c]++
	}

	maxCount := 0
	distinct := 0
	for _, cnt := range counts {
		if cnt > 0 {
			distinct++
			if cnt > maxCount {
				maxCount = cnt
			}
		}
	}

	switch {
	case maxCount == 5:
		return day07HandFiveKind
	case maxCount == 4:
		return day07HandFourKind
	case maxCount == 3 && distinct == 2:
		return day07HandFullHouse
	case maxCount == 3:
		return day07HandThreeKind
	case maxCount == 2 && distinct == 3:
		return day07HandTwoPair
	case maxCount == 2:
		return day07HandOnePair
	default:
		return day07HandHighCard
	}
}

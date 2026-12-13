package y2023

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day07SampleInput = "" +
	"32T3K 765\n" +
	"T55J5 684\n" +
	"KK677 28\n" +
	"KTJJT 220\n" +
	"QQQJA 483\n"

func TestDay07Part1Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 7, 1) solver to be registered")
	}
}

func TestSolveDay07Part1Sample(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day07SampleInput,
			want:  "6440",
		},
		{
			name:  "crlf and blank lines",
			input: "\r\n" + strings.ReplaceAll(day07SampleInput, "\n", "\r\n\r\n") + "   \r\n",
			want:  "6440",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part1(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay07HandClassificationAndOrdering(t *testing.T) {
	// Ordered strictly weakest to strongest across all 7 hand types.
	ordered := []struct {
		hand     string
		wantType uint32
	}{
		{hand: "23456", wantType: 0}, // High card
		{hand: "A23A4", wantType: 1}, // One pair
		{hand: "23432", wantType: 2}, // Two pair
		{hand: "TTT98", wantType: 3}, // Three of a kind
		{hand: "23332", wantType: 4}, // Full house
		{hand: "AA8AA", wantType: 5}, // Four of a kind
		{hand: "AAAAA", wantType: 6}, // Five of a kind
	}

	var prevKey uint32
	for i, tc := range ordered {
		var cards [5]uint32
		for j := 0; j < 5; j++ {
			s, ok := day07CardStrength(tc.hand[j])
			if !ok {
				t.Fatalf("unexpected invalid card %q in %q", tc.hand[j], tc.hand)
			}
			cards[j] = s
		}
		gotType := day07ClassifyHand(cards)
		if gotType != tc.wantType {
			t.Fatalf("hand %q: got type %d, want %d", tc.hand, gotType, tc.wantType)
		}

		// Verify end-to-end ordering via solveDay07Part1:
		// If ordered weakest-to-strongest, assigning bids 1, 10, 100, ... makes
		// each rank position unambiguous.
		key := (gotType << 20) | (cards[0] << 16) | (cards[1] << 12) | (cards[2] << 8) | (cards[3] << 4) | cards[4]
		if i > 0 && !(prevKey < key) {
			t.Fatalf("expected %q (key %#x) > previous key %#x", tc.hand, key, prevKey)
		}
		prevKey = key
	}

	// Verify end-to-end ordering across all 7 types with reversed input order.
	var sb strings.Builder
	for i := len(ordered) - 1; i >= 0; i-- {
		bid := 1
		for p := 0; p < i; p++ {
			bid *= 10
		}
		fmt.Fprintf(&sb, "%s %d\n", ordered[i].hand, bid)
	}
	// Expected: sum_{i=0..6} (i+1) * 10^i = 7654321
	got, err := solveDay07Part1(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7654321" {
		t.Fatalf("got %q, want %q", got, "7654321")
	}
}

func TestDay07PositionalTieBreakingAndCardOrder(t *testing.T) {
	tieCases := []struct {
		name   string
		weaker string
		strong string
	}{
		{name: "four of a kind 1st card", weaker: "2AAAA", strong: "33332"},
		{name: "full house 3rd card", weaker: "77788", strong: "77888"},
		{name: "two pair 2nd card", weaker: "KTJJT", strong: "KK677"},
		{name: "three of a kind 1st card", weaker: "T55J5", strong: "QQQJA"},
		{name: "high card 5th card", weaker: "23456", strong: "23457"},
	}

	for _, tc := range tieCases {
		t.Run(tc.name, func(t *testing.T) {
			input := fmt.Sprintf("%s 10\n%s 1\n", tc.strong, tc.weaker)
			// weak gets rank 1 (*1 = 1), strong gets rank 2 (*10 = 20) => 21
			got, err := solveDay07Part1(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "21" {
				t.Fatalf("got %q, want %q", got, "21")
			}
		})
	}

	// Complete card strength order: 2 < 3 < 4 < 5 < 6 < 7 < 8 < 9 < T < J < Q < K < A.
	cardOrder := "23456789TJQKA"
	var sb strings.Builder
	var want int64
	// Use distinct high-card hands differing in the first card, padded with 2345 or 3456.
	// Note: 23456 vs 34567 etc. Let's build valid high-card hands starting with each card
	// and picking 4 distinct remaining cards from the lowest/fixed pool so all are High Card.
	tails := []string{
		"3456", // for 2
		"2456", // for 3
		"2356", // for 4
		"2346", // for 5
		"2345", // for 6
		"2345", // for 7
		"2345", // for 8
		"2345", // for 9
		"2345", // for T
		"2345", // for J
		"2345", // for Q
		"2345", // for K
		"2345", // for A
	}
	for i := len(cardOrder) - 1; i >= 0; i-- {
		rank := int64(i + 1)
		bid := int64(100 + i)
		fmt.Fprintf(&sb, "%c%s %d\n", cardOrder[i], tails[i], bid)
		want += rank * bid
	}

	got, err := solveDay07Part1(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.FormatInt(want, 10) {
		t.Fatalf("got %q, want %q", got, strconv.FormatInt(want, 10))
	}
}

func TestSolveDay07Part1EdgeCases(t *testing.T) {
	t.Run("single hand", func(t *testing.T) {
		got, err := solveDay07Part1(context.Background(), "AAAAA 42\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "42" {
			t.Fatalf("got %q, want %q", got, "42")
		}
	})

	t.Run("zero bid", func(t *testing.T) {
		got, err := solveDay07Part1(context.Background(), "23456 0\nAAAAA 0\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "0" {
			t.Fatalf("got %q, want %q", got, "0")
		}
	})

	t.Run("large bids within int64", func(t *testing.T) {
		// Rank 1: 1_000_000_000_000, Rank 2: 2_000_000_000_000 -> total 5_000_000_000_000
		got, err := solveDay07Part1(context.Background(), "AAAAA 2000000000000\n23456 1000000000000\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "5000000000000" {
			t.Fatalf("got %q, want %q", got, "5000000000000")
		}
	})

	t.Run("multiply overflow at rank 2", func(t *testing.T) {
		input := fmt.Sprintf("23456 1\nAAAAA %d\n", math.MaxInt64)
		_, err := solveDay07Part1(context.Background(), input)
		if err == nil {
			t.Fatalf("expected overflow error, got nil")
		}
	})

	t.Run("sum overflow", func(t *testing.T) {
		input := fmt.Sprintf("23456 %d\nAAAAA 1\n", math.MaxInt64)
		_, err := solveDay07Part1(context.Background(), input)
		if err == nil {
			t.Fatalf("expected sum overflow error, got nil")
		}
	})
}

func TestSolveDay07Part1InvalidInputs(t *testing.T) {
	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\r\n"},
		{name: "missing bid", input: "32T3K\n"},
		{name: "extra column", input: "32T3K 765 extra\n"},
		{name: "hand too short", input: "32T3 765\n"},
		{name: "hand too long", input: "32T3KA 765\n"},
		{name: "invalid card 1", input: "12345 765\n"},
		{name: "invalid card X", input: "32X3K 765\n"},
		{name: "invalid lowercase card", input: "32t3K 765\n"},
		{name: "negative bid", input: "32T3K -5\n"},
		{name: "non-integer bid", input: "32T3K abc\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay07Part1(ctx, day07SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

func TestDay07Part2Registered(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected (2023, 7, 2) solver to be registered")
	}
}

func TestSolveDay07Part2Sample(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "sample",
			input: day07SampleInput,
			want:  "5905",
		},
		{
			name:  "crlf and blank lines",
			input: "\r\n" + strings.ReplaceAll(day07SampleInput, "\n", "\r\n\r\n") + "   \r\n",
			want:  "5905",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay07Part2(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDay07Part2JokerClassification(t *testing.T) {
	cases := []struct {
		hand     string
		wantType uint32
	}{
		// 5 jokers
		{hand: "JJJJJ", wantType: day07HandFiveKind},
		// 4 jokers
		{hand: "JJJJA", wantType: day07HandFiveKind},
		// 3 jokers
		{hand: "JJJAA", wantType: day07HandFiveKind},
		{hand: "JJJA2", wantType: day07HandFourKind},
		// 2 jokers
		{hand: "JJAAA", wantType: day07HandFiveKind},
		{hand: "QJJQ2", wantType: day07HandFourKind},
		{hand: "KTJJT", wantType: day07HandFourKind},
		{hand: "JJ234", wantType: day07HandThreeKind},
		// 1 joker
		{hand: "JAAAA", wantType: day07HandFiveKind},
		{hand: "T55J5", wantType: day07HandFourKind},
		{hand: "QQQJA", wantType: day07HandFourKind},
		{hand: "22J33", wantType: day07HandFullHouse},
		{hand: "22J34", wantType: day07HandThreeKind},
		{hand: "2345J", wantType: day07HandOnePair},
		// 0 jokers
		{hand: "32T3K", wantType: day07HandOnePair},
		{hand: "KK677", wantType: day07HandTwoPair},
		{hand: "23456", wantType: day07HandHighCard},
	}

	for _, tc := range cases {
		t.Run(tc.hand, func(t *testing.T) {
			var cards [5]uint32
			for j := 0; j < 5; j++ {
				s, ok := day07CardStrengthPart2(tc.hand[j])
				if !ok {
					t.Fatalf("unexpected invalid card %q in %q", tc.hand[j], tc.hand)
				}
				cards[j] = s
			}
			gotType := day07ClassifyHandPart2(cards)
			if gotType != tc.wantType {
				t.Fatalf("hand %q: got type %d, want %d", tc.hand, gotType, tc.wantType)
			}
		})
	}
}

func TestDay07Part2TieBreakingAndCardOrder(t *testing.T) {
	tieCases := []struct {
		name   string
		weaker string
		strong string
	}{
		{name: "joker weakest in tie break JKKK2 vs QQQQ2", weaker: "JKKK2", strong: "QQQQ2"},
		{name: "five jokers weaker than five twos", weaker: "JJJJJ", strong: "22222"},
		{name: "sample four of a kind T55J5 vs QQQJA", weaker: "T55J5", strong: "QQQJA"},
		{name: "sample four of a kind QQQJA vs KTJJT", weaker: "QQQJA", strong: "KTJJT"},
	}

	for _, tc := range tieCases {
		t.Run(tc.name, func(t *testing.T) {
			input := fmt.Sprintf("%s 10\n%s 1\n", tc.strong, tc.weaker)
			got, err := solveDay07Part2(context.Background(), input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != "21" {
				t.Fatalf("got %q, want %q", got, "21")
			}
		})
	}

	// Complete Part 2 card strength order: J < 2 < 3 < 4 < 5 < 6 < 7 < 8 < 9 < T < Q < K < A.
	cardOrder := "J23456789TQKA"
	var sb strings.Builder
	var want int64
	for i := len(cardOrder) - 1; i >= 0; i-- {
		s, ok := day07CardStrengthPart2(cardOrder[i])
		if !ok || s != uint32(i) {
			t.Fatalf("card %q: got (%d, %v), want (%d, true)", cardOrder[i], s, ok, i)
		}
		rank := int64(i + 1)
		bid := int64(100 + i)
		c := cardOrder[i]
		fmt.Fprintf(&sb, "%c%c%c%c%c %d\n", c, c, c, c, c, bid)
		want += rank * bid
	}

	got, err := solveDay07Part2(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != strconv.FormatInt(want, 10) {
		t.Fatalf("got %q, want %q", got, strconv.FormatInt(want, 10))
	}
}

func TestSolveDay07Part2EdgeCasesAndInvalidInputs(t *testing.T) {
	t.Run("single hand", func(t *testing.T) {
		got, err := solveDay07Part2(context.Background(), "JJJJJ 42\n")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "42" {
			t.Fatalf("got %q, want %q", got, "42")
		}
	})

	t.Run("multiply overflow at rank 2", func(t *testing.T) {
		input := fmt.Sprintf("JJJJJ 1\nAAAAA %d\n", math.MaxInt64)
		_, err := solveDay07Part2(context.Background(), input)
		if err == nil {
			t.Fatalf("expected overflow error, got nil")
		}
	})

	t.Run("sum overflow", func(t *testing.T) {
		input := fmt.Sprintf("JJJJJ %d\nAAAAA 1\n", math.MaxInt64)
		_, err := solveDay07Part2(context.Background(), input)
		if err == nil {
			t.Fatalf("expected sum overflow error, got nil")
		}
	})

	invalidCases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing bid", input: "32T3K\n"},
		{name: "hand too short", input: "32T3 765\n"},
		{name: "invalid card 1", input: "12345 765\n"},
		{name: "invalid lowercase card j", input: "32j3K 765\n"},
		{name: "negative bid", input: "32T3K -5\n"},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay07Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
		})
	}

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := solveDay07Part2(ctx, day07SampleInput)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got error %v, want context.Canceled", err)
		}
	})
}

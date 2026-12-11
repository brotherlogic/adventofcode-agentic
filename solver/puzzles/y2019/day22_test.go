package y2019

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func simulateDay22Deck(deckSize int, steps []day22Step) []int {
	deck := make([]int, deckSize)
	for i := 0; i < deckSize; i++ {
		deck[i] = i
	}

	for _, step := range steps {
		switch step.op {
		case day22OpDealNewStack:
			for i, j := 0, deckSize-1; i < j; i, j = i+1, j-1 {
				deck[i], deck[j] = deck[j], deck[i]
			}
		case day22OpCut:
			n := int(step.arg % int64(deckSize))
			if n < 0 {
				n += deckSize
			}
			next := make([]int, deckSize)
			copy(next, deck[n:])
			copy(next[deckSize-n:], deck[:n])
			deck = next
		case day22OpDealIncrement:
			next := make([]int, deckSize)
			pos := 0
			inc := int(step.arg)
			for _, card := range deck {
				next[pos] = card
				pos = (pos + inc) % deckSize
			}
			deck = next
		}
	}
	return deck
}

func TestDay22Examples10CardDeck(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		input string
		want  []int
	}{
		{
			name:  "deal into new stack",
			input: "deal into new stack",
			want:  []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
		},
		{
			name:  "cut 3",
			input: "cut 3",
			want:  []int{3, 4, 5, 6, 7, 8, 9, 0, 1, 2},
		},
		{
			name:  "cut -4",
			input: "cut -4",
			want:  []int{6, 7, 8, 9, 0, 1, 2, 3, 4, 5},
		},
		{
			name:  "deal with increment 3",
			input: "deal with increment 3",
			want:  []int{0, 7, 4, 1, 8, 5, 2, 9, 6, 3},
		},
		{
			name: "combined example 1",
			input: strings.Join([]string{
				"deal with increment 7",
				"deal into new stack",
				"deal into new stack",
			}, "\n"),
			want: []int{0, 3, 6, 9, 2, 5, 8, 1, 4, 7},
		},
		{
			name: "combined example 2",
			input: strings.Join([]string{
				"cut 6",
				"deal with increment 7",
				"deal into new stack",
			}, "\n"),
			want: []int{3, 0, 7, 4, 1, 8, 5, 2, 9, 6},
		},
		{
			name: "combined example 3",
			input: strings.Join([]string{
				"deal with increment 7",
				"deal with increment 9",
				"cut -2",
			}, "\n"),
			want: []int{6, 3, 0, 7, 4, 1, 8, 5, 2, 9},
		},
		{
			name: "combined example 4",
			input: strings.Join([]string{
				"deal into new stack",
				"cut -2",
				"deal with increment 7",
				"cut 8",
				"cut -4",
				"deal with increment 7",
				"cut 3",
				"deal with increment 9",
				"deal with increment 3",
				"cut -1",
			}, "\n"),
			want: []int{9, 2, 5, 8, 1, 4, 7, 0, 3, 6},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			steps, err := parseDay22Steps(ctx, tc.input)
			if err != nil {
				t.Fatalf("parseDay22Steps error: %v", err)
			}

			simDeck := simulateDay22Deck(10, steps)
			if !reflect.DeepEqual(simDeck, tc.want) {
				t.Fatalf("simulator got %v, want %v", simDeck, tc.want)
			}

			gotDeck := make([]int, 10)
			for i := range gotDeck {
				gotDeck[i] = -1
			}
			for card := int64(0); card < 10; card++ {
				pos, err := day22CardPosition(ctx, 10, card, steps)
				if err != nil {
					t.Fatalf("day22CardPosition(%d) error: %v", card, err)
				}
				gotDeck[pos] = int(card)
			}

			if !reflect.DeepEqual(gotDeck, tc.want) {
				t.Fatalf("affine deck got %v, want %v", gotDeck, tc.want)
			}
		})
	}
}

func TestDay22Part1Synthetic10007(t *testing.T) {
	ctx := context.Background()
	input := strings.Join([]string{
		"",
		"deal into new stack",
		"cut 25000",
		"deal with increment 13",
		"",
		"cut -25000",
		"cut 0",
		"deal with increment 37",
		"deal into new stack",
		"cut -1234",
		"deal with increment 101",
		"cut 4321",
		"",
	}, "\r\n")

	steps, err := parseDay22Steps(ctx, input)
	if err != nil {
		t.Fatalf("parseDay22Steps error: %v", err)
	}

	simDeck := simulateDay22Deck(int(day22Part1DeckSize), steps)
	wantPos := -1
	for idx, card := range simDeck {
		if card == int(day22Part1TargetCard) {
			wantPos = idx
			break
		}
	}
	if wantPos < 0 {
		t.Fatalf("card %d not found in simulated deck", day22Part1TargetCard)
	}

	got, err := solveDay22Part1(ctx, input)
	if err != nil {
		t.Fatalf("solveDay22Part1 error: %v", err)
	}
	want := strconv.Itoa(wantPos)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDay22Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "   \n\t\n"); err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("unrecognized instruction", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "shuffle randomly"); err == nil {
			t.Fatal("expected error for unrecognized instruction")
		}
	})

	t.Run("invalid cut integer", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "cut abc"); err == nil {
			t.Fatal("expected error for invalid cut integer")
		}
	})

	t.Run("invalid increment non-integer", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "deal with increment xyz"); err == nil {
			t.Fatal("expected error for non-integer increment")
		}
	})

	t.Run("zero increment", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "deal with increment 0"); err == nil {
			t.Fatal("expected error for zero increment")
		}
	})

	t.Run("negative increment", func(t *testing.T) {
		if _, err := solveDay22Part1(context.Background(), "deal with increment -3"); err == nil {
			t.Fatal("expected error for negative increment")
		}
	})

	t.Run("non-coprime increment", func(t *testing.T) {
		steps, err := parseDay22Steps(context.Background(), "deal with increment 2")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, err := day22CardPosition(context.Background(), 10, 3, steps); err == nil {
			t.Fatal("expected error for non-coprime increment")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay22Part1(ctx, "deal into new stack"); err == nil {
			t.Fatal("expected error for cancelled context")
		}
	})
}

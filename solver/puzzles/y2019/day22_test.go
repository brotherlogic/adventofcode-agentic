package y2019

import (
	"context"
	"math/big"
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

func TestDay22Part2MatchesSimulation(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name     string
		deckSize int
		repeats  int64
		input    string
	}{
		{
			name:     "example 1 deck 10 repeat 0",
			deckSize: 10,
			repeats:  0,
			input:    "deal with increment 7\ndeal into new stack\ndeal into new stack\n",
		},
		{
			name:     "example 1 deck 10 repeat 3",
			deckSize: 10,
			repeats:  3,
			input:    "deal with increment 7\ndeal into new stack\ndeal into new stack\n",
		},
		{
			name:     "example 2 deck 10 repeat 5",
			deckSize: 10,
			repeats:  5,
			input:    "cut 6\ndeal with increment 7\ndeal into new stack\n",
		},
		{
			name:     "example 3 deck 10 repeat 2",
			deckSize: 10,
			repeats:  2,
			input:    "deal with increment 7\ndeal with increment 9\ncut -2\n",
		},
		{
			name:     "example 4 deck 10 repeat 17",
			deckSize: 10,
			repeats:  17,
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
		},
		{
			name:     "mixed shuffle deck 101 repeat 1",
			deckSize: 101,
			repeats:  1,
			input:    "deal into new stack\ncut 35\ndeal with increment 13\ncut -42\n",
		},
		{
			name:     "mixed shuffle deck 101 repeat 17",
			deckSize: 101,
			repeats:  17,
			input:    "deal into new stack\ncut 35\ndeal with increment 13\ncut -42\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			steps, err := parseDay22Steps(ctx, tc.input)
			if err != nil {
				t.Fatalf("parseDay22Steps error: %v", err)
			}

			deck := make([]int, tc.deckSize)
			for i := range deck {
				deck[i] = i
			}
			for r := int64(0); r < tc.repeats; r++ {
				next := make([]int, tc.deckSize)
				for idx, card := range deck {
					next[idx] = card
				}
				// Apply one shuffle directly to current deck order.
				for _, step := range steps {
					switch step.op {
					case day22OpDealNewStack:
						for i, j := 0, tc.deckSize-1; i < j; i, j = i+1, j-1 {
							next[i], next[j] = next[j], next[i]
						}
					case day22OpCut:
						n := int(step.arg % int64(tc.deckSize))
						if n < 0 {
							n += tc.deckSize
						}
						cutDeck := make([]int, tc.deckSize)
						copy(cutDeck, next[n:])
						copy(cutDeck[tc.deckSize-n:], next[:n])
						next = cutDeck
					case day22OpDealIncrement:
						dealt := make([]int, tc.deckSize)
						pos := 0
						inc := int(step.arg)
						for _, card := range next {
							dealt[pos] = card
							pos = (pos + inc) % tc.deckSize
						}
						next = dealt
					}
				}
				deck = next
			}

			for pos := 0; pos < tc.deckSize; pos++ {
				got, err := day22CardAtPosition(ctx, int64(tc.deckSize), tc.repeats, int64(pos), steps)
				if err != nil {
					t.Fatalf("day22CardAtPosition(pos=%d) error: %v", pos, err)
				}
				if got != int64(deck[pos]) {
					t.Fatalf("pos %d: got card %d, want %d", pos, got, deck[pos])
				}
			}
		})
	}
}

func bigRepeatAffine(a, b, mod, repeats int64) (*big.Int, *big.Int) {
	m := big.NewInt(mod)
	resA := big.NewInt(1)
	resA.Mod(resA, m)
	resB := big.NewInt(0)

	curA := big.NewInt(a)
	curA.Mod(curA, m)
	curB := big.NewInt(b)
	curB.Mod(curB, m)

	for exp := repeats; exp > 0; exp >>= 1 {
		if exp&1 == 1 {
			resA.Mul(curA, resA).Mod(resA, m)
			resB.Mul(curA, resB).Add(resB, curB).Mod(resB, m)
		}
		oldCurB := new(big.Int).Set(curB)
		curB.Mul(curA, curB).Add(curB, oldCurB).Mod(curB, m)
		curA.Mul(curA, curA).Mod(curA, m)
	}
	return resA, resB
}

func TestDay22Part2BigDeckAndClosedForms(t *testing.T) {
	ctx := context.Background()

	closedCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "deal into new stack",
			input: "deal into new stack\n",
			want:  "119315717512026",
		},
		{
			name:  "cut 1",
			input: "cut 1\n",
			want:  "101741582078681",
		},
		{
			name:  "cut -1",
			input: "cut -1\n",
			want:  "17574135439406",
		},
	}

	for _, tc := range closedCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := solveDay22Part2(ctx, tc.input)
			if err != nil {
				t.Fatalf("solveDay22Part2 error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("multi-step synthetic input verified via math/big", func(t *testing.T) {
		input := strings.Join([]string{
			"",
			"deal into new stack",
			"cut 9876543210123",
			"deal with increment 17",
			"",
			"cut -42",
			"deal with increment 65537",
			"deal into new stack",
			"cut 0",
			"deal with increment 31",
			"",
		}, "\r\n")

		gotStr, err := solveDay22Part2(ctx, input)
		if err != nil {
			t.Fatalf("solveDay22Part2 error: %v", err)
		}

		card, err := strconv.ParseInt(gotStr, 10, 64)
		if err != nil {
			t.Fatalf("invalid int output %q: %v", gotStr, err)
		}
		if card < 0 || card >= day22Part2DeckSize {
			t.Fatalf("card %d out of range [0, %d)", card, day22Part2DeckSize)
		}

		steps, err := parseDay22Steps(ctx, input)
		if err != nil {
			t.Fatalf("parseDay22Steps error: %v", err)
		}
		a, b, err := composeDay22Shuffle(ctx, day22Part2DeckSize, steps)
		if err != nil {
			t.Fatalf("composeDay22Shuffle error: %v", err)
		}

		repA, repB := bigRepeatAffine(a, b, day22Part2DeckSize, day22Part2ShuffleCount)
		m := big.NewInt(day22Part2DeckSize)

		// Verify forward mapping: repA * card + repB == 2020 (mod M).
		pos := new(big.Int).Mul(repA, big.NewInt(card))
		pos.Add(pos, repB).Mod(pos, m)
		if pos.Int64() != day22Part2TargetPosition {
			t.Fatalf("forward mapping of card %d gave position %s, want %d", card, pos.String(), day22Part2TargetPosition)
		}

		// Verify exact match against big.Int ModInverse.
		invA := new(big.Int).ModInverse(repA, m)
		if invA == nil {
			t.Fatalf("repA=%s not invertible mod %d", repA.String(), day22Part2DeckSize)
		}
		wantCard := new(big.Int).Sub(big.NewInt(day22Part2TargetPosition), repB)
		wantCard.Mul(wantCard, invA).Mod(wantCard, m)
		if wantCard.Int64() != card {
			t.Fatalf("got card %d, big.Int inverse gave %s", card, wantCard.String())
		}
	})

	t.Run("edge cases for affine repeat and mod inverse", func(t *testing.T) {
		// a == 1 (pure cut), no division by (a - 1).
		repA, repB, err := day22RepeatAffine(ctx, 1, 7, 100, 15)
		if err != nil {
			t.Fatalf("day22RepeatAffine error: %v", err)
		}
		if repA != 1 || repB != 5 {
			t.Fatalf("got (%d, %d), want (1, 5)", repA, repB)
		}

		// repeats == 0 is identity.
		repA, repB, err = day22RepeatAffine(ctx, 7, 3, 10, 0)
		if err != nil {
			t.Fatalf("day22RepeatAffine(repeats=0) error: %v", err)
		}
		if repA != 1 || repB != 0 {
			t.Fatalf("got (%d, %d), want (1, 0)", repA, repB)
		}

		// deckSize == 1 always maps 0 -> 0.
		repA, repB, err = day22RepeatAffine(ctx, 1, 0, 1, 5)
		if err != nil {
			t.Fatalf("day22RepeatAffine(deckSize=1) error: %v", err)
		}
		if repA != 0 || repB != 0 {
			t.Fatalf("got (%d, %d), want (0, 0)", repA, repB)
		}
		steps, err := parseDay22Steps(ctx, "cut 1")
		if err != nil {
			t.Fatalf("parseDay22Steps error: %v", err)
		}
		card, err := day22CardAtPosition(ctx, 1, 5, 0, steps)
		if err != nil || card != 0 {
			t.Fatalf("deckSize=1 got (%d, %v), want (0, nil)", card, err)
		}

		// day22ModInv positive, negative, and non-coprime.
		inv, err := day22ModInv(3, 11)
		if err != nil || inv != 4 {
			t.Fatalf("day22ModInv(3, 11) = (%d, %v), want (4, nil)", inv, err)
		}
		inv, err = day22ModInv(-3, 11)
		if err != nil || inv != 7 {
			t.Fatalf("day22ModInv(-3, 11) = (%d, %v), want (7, nil)", inv, err)
		}
		if _, err := day22ModInv(4, 12); err == nil {
			t.Fatal("expected error for non-coprime day22ModInv(4, 12)")
		}
	})
}

func TestDay22Part2Errors(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "   \n\t\n"); err == nil {
			t.Fatal("expected error for empty input")
		}
	})

	t.Run("unrecognized instruction", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "shuffle randomly"); err == nil {
			t.Fatal("expected error for unrecognized instruction")
		}
	})

	t.Run("invalid cut integer", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "cut abc"); err == nil {
			t.Fatal("expected error for invalid cut integer")
		}
	})

	t.Run("invalid increment non-integer", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "deal with increment xyz"); err == nil {
			t.Fatal("expected error for non-integer increment")
		}
	})

	t.Run("zero increment", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "deal with increment 0"); err == nil {
			t.Fatal("expected error for zero increment")
		}
	})

	t.Run("negative increment", func(t *testing.T) {
		if _, err := solveDay22Part2(context.Background(), "deal with increment -3"); err == nil {
			t.Fatal("expected error for negative increment")
		}
	})

	t.Run("non-coprime increment", func(t *testing.T) {
		steps, err := parseDay22Steps(context.Background(), "deal with increment 2")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, err := day22CardAtPosition(context.Background(), 10, 3, 2, steps); err == nil {
			t.Fatal("expected error for non-coprime increment")
		}
	})

	t.Run("target position out of range", func(t *testing.T) {
		steps, err := parseDay22Steps(context.Background(), "cut 1")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, err := day22CardAtPosition(context.Background(), 10, 1, -1, steps); err == nil {
			t.Fatal("expected error for negative target position")
		}
		if _, err := day22CardAtPosition(context.Background(), 10, 1, 10, steps); err == nil {
			t.Fatal("expected error for target position >= deckSize")
		}
	})

	t.Run("negative repeats", func(t *testing.T) {
		steps, err := parseDay22Steps(context.Background(), "cut 1")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, err := day22CardAtPosition(context.Background(), 10, -1, 0, steps); err == nil {
			t.Fatal("expected error for negative repeats")
		}
	})

	t.Run("invalid deck size", func(t *testing.T) {
		steps, err := parseDay22Steps(context.Background(), "cut 1")
		if err != nil {
			t.Fatalf("unexpected parse error: %v", err)
		}
		if _, err := day22CardAtPosition(context.Background(), 0, 1, 0, steps); err == nil {
			t.Fatal("expected error for zero deck size")
		}
		if _, _, err := day22RepeatAffine(context.Background(), 1, 0, 0, 1); err == nil {
			t.Fatal("expected error for zero deck size in day22RepeatAffine")
		}
		if _, err := day22ModInv(1, 0); err == nil {
			t.Fatal("expected error for zero modulus in day22ModInv")
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := solveDay22Part2(ctx, "deal into new stack"); err == nil {
			t.Fatal("expected error for cancelled context")
		}
		if _, _, err := day22RepeatAffine(ctx, 1, 0, 10, 5); err == nil {
			t.Fatal("expected error for cancelled context in day22RepeatAffine")
		}
	})
}

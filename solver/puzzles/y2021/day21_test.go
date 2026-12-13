package y2021

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const day21SampleInput = "Player 1 starting position: 4\nPlayer 2 starting position: 8\n"

func TestSolveDay21Part1Sample(t *testing.T) {
	got, err := solveDay21Part1(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "739785" {
		t.Fatalf("got %q, want %q", got, "739785")
	}

	loserScore, rolls, err := playDay21Part1(context.Background(), [2]int{4, 8})
	if err != nil {
		t.Fatalf("unexpected play error: %v", err)
	}
	if loserScore != 745 || rolls != 993 {
		t.Fatalf("got loserScore=%d rolls=%d, want loserScore=745 rolls=993", loserScore, rolls)
	}
}

func TestSolveDay21Part1WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  Player 1 starting position:   4  \r\n\r\n  Player 2 starting position:   8 \r\n\r\n"
	got, err := solveDay21Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "739785" {
		t.Fatalf("got %q, want %q", got, "739785")
	}

	reordered := "Player 2 starting position: 8\nPlayer 1 starting position: 4\n"
	got, err = solveDay21Part1(context.Background(), reordered)
	if err != nil {
		t.Fatalf("unexpected error for reordered input: %v", err)
	}
	if got != "739785" {
		t.Fatalf("got %q, want %q", got, "739785")
	}
}

func TestSolveDay21Part1Player2Wins(t *testing.T) {
	input := "Player 1 starting position: 1\nPlayer 2 starting position: 9\n"
	got, err := solveDay21Part1(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "598416" {
		t.Fatalf("got %q, want %q", got, "598416")
	}

	loserScore, rolls, err := playDay21Part1(context.Background(), [2]int{1, 9})
	if err != nil {
		t.Fatalf("unexpected play error: %v", err)
	}
	if loserScore != 548 || rolls != 1092 {
		t.Fatalf("got loserScore=%d rolls=%d, want loserScore=548 rolls=1092", loserScore, rolls)
	}
}

func TestSolveDay21Part1DieWrapAround(t *testing.T) {
	die := day21DeterministicDie{next: 99}
	wantRolls := []int{99, 100, 1, 2}
	for i, want := range wantRolls {
		got := die.roll()
		if got != want {
			t.Fatalf("roll %d: got %d, want %d", i+1, got, want)
		}
	}
	if die.rolls != 4 {
		t.Fatalf("got rolls=%d, want 4", die.rolls)
	}

	die2 := day21DeterministicDie{next: 99}
	if sum := die2.rollThree(); sum != 99+100+1 {
		t.Fatalf("got rollThree=%d, want %d", sum, 200)
	}
	if die2.rolls != 3 || die2.next != 2 {
		t.Fatalf("got rolls=%d next=%d, want rolls=3 next=2", die2.rolls, die2.next)
	}
}

func TestSolveDay21Part1InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "whitespace only", input: "   \n\t\n  "},
		{name: "missing player 2", input: "Player 1 starting position: 4\n"},
		{name: "missing player 1", input: "Player 2 starting position: 8\n"},
		{name: "duplicate player 1", input: "Player 1 starting position: 4\nPlayer 1 starting position: 8\n"},
		{name: "extra line", input: "Player 1 starting position: 4\nPlayer 2 starting position: 8\nPlayer 3 starting position: 1\n"},
		{name: "malformed prefix", input: "P1 starting position: 4\nPlayer 2 starting position: 8\n"},
		{name: "non-integer position", input: "Player 1 starting position: four\nPlayer 2 starting position: 8\n"},
		{name: "position zero", input: "Player 1 starting position: 0\nPlayer 2 starting position: 8\n"},
		{name: "negative position", input: "Player 1 starting position: -1\nPlayer 2 starting position: 8\n"},
		{name: "position above 10", input: "Player 1 starting position: 4\nPlayer 2 starting position: 11\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part1(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay21Part1CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay21Part1(ctx, day21SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

func TestDay21RegistryRegistration(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatal("expected (2021, 21, 1) to be registered")
	}

	got, err := fn(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "739785" {
		t.Fatalf("got %q, want %q", got, "739785")
	}

	fn2, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 21, Part: 2})
	if !ok || fn2 == nil {
		t.Fatal("expected (2021, 21, 2) to be registered")
	}

	got2, err := fn2(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("unexpected part 2 error: %v", err)
	}
	if got2 != "444356092776315" {
		t.Fatalf("part 2 got %q, want %q", got2, "444356092776315")
	}
}

func TestSolveDay21Part2Sample(t *testing.T) {
	got, err := solveDay21Part2(context.Background(), day21SampleInput)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "444356092776315" {
		t.Fatalf("got %q, want %q", got, "444356092776315")
	}

	p1Wins, p2Wins, err := playDay21Part2(context.Background(), [2]int{4, 8})
	if err != nil {
		t.Fatalf("unexpected play error: %v", err)
	}
	if p1Wins != 444356092776315 || p2Wins != 341960390180808 {
		t.Fatalf("got p1Wins=%d p2Wins=%d, want p1Wins=444356092776315 p2Wins=341960390180808", p1Wins, p2Wins)
	}
}

func TestSolveDay21Part2WhitespaceAndCRLF(t *testing.T) {
	input := "\r\n  Player 1 starting position:   4  \r\n\r\n  Player 2 starting position:   8 \r\n\r\n"
	got, err := solveDay21Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "444356092776315" {
		t.Fatalf("got %q, want %q", got, "444356092776315")
	}

	reordered := "Player 2 starting position: 8\nPlayer 1 starting position: 4\n"
	got, err = solveDay21Part2(context.Background(), reordered)
	if err != nil {
		t.Fatalf("unexpected error for reordered input: %v", err)
	}
	if got != "444356092776315" {
		t.Fatalf("got %q, want %q", got, "444356092776315")
	}
}

func TestSolveDay21Part2SmallLimitExact(t *testing.T) {
	p1Wins, p2Wins, err := playDay21Part2WithLimit(context.Background(), [2]int{1, 2}, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p1Wins != 27 || p2Wins != 0 {
		t.Fatalf("got p1Wins=%d p2Wins=%d, want p1Wins=27 p2Wins=0", p1Wins, p2Wins)
	}

	p1Wins, p2Wins, err = playDay21Part2WithLimit(context.Background(), [2]int{5, 1}, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p1Wins != 11 || p2Wins != 432 {
		t.Fatalf("got p1Wins=%d p2Wins=%d, want p1Wins=11 p2Wins=432", p1Wins, p2Wins)
	}
}

func TestSolveDay21Part2Player2Wins(t *testing.T) {
	input := "Player 1 starting position: 5\nPlayer 2 starting position: 1\n"
	p1Wins, p2Wins, err := playDay21Part2(context.Background(), [2]int{5, 1})
	if err != nil {
		t.Fatalf("unexpected play error: %v", err)
	}
	if p2Wins <= p1Wins {
		t.Fatalf("expected p2Wins > p1Wins, got p1Wins=%d p2Wins=%d", p1Wins, p2Wins)
	}

	got, err := solveDay21Part2(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := strconv.FormatUint(p2Wins, 10)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSolveDay21Part2InvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "missing player 2", input: "Player 1 starting position: 4\n"},
		{name: "duplicate player 1", input: "Player 1 starting position: 4\nPlayer 1 starting position: 8\n"},
		{name: "invalid position", input: "Player 1 starting position: 0\nPlayer 2 starting position: 8\n"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := solveDay21Part2(context.Background(), tc.input); err == nil {
				t.Fatalf("expected error for %s input", tc.name)
			}
		})
	}
}

func TestSolveDay21Part2CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := solveDay21Part2(ctx, day21SampleInput)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
}

package y2020

import (
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 22, 1, solveDay22Part1)
	registry.Register(2020, 22, 2, solveDay22Part2)
}

type day22Deck struct {
	buf  []int
	head int
	size int
}

func newDay22Deck(cards []int, capacity int) day22Deck {
	buf := make([]int, capacity)
	copy(buf, cards)
	return day22Deck{
		buf:  buf,
		head: 0,
		size: len(cards),
	}
}

func (d *day22Deck) pop() int {
	val := d.buf[d.head]
	d.head++
	if d.head == len(d.buf) {
		d.head = 0
	}
	d.size--
	return val
}

func (d *day22Deck) push(val int) {
	tail := d.head + d.size
	if tail >= len(d.buf) {
		tail -= len(d.buf)
	}
	d.buf[tail] = val
	d.size++
}

func (d *day22Deck) cards() []int {
	return d.copyPrefix(d.size)
}

func (d *day22Deck) copyPrefix(n int) []int {
	out := make([]int, n)
	if n == 0 {
		return out
	}
	first := len(d.buf) - d.head
	if first >= n {
		copy(out, d.buf[d.head:d.head+n])
		return out
	}
	copy(out, d.buf[d.head:])
	copy(out[first:], d.buf[:n-first])
	return out
}

func (d *day22Deck) writeBytes(dst []byte) {
	if d.size == 0 {
		return
	}
	first := len(d.buf) - d.head
	if first >= d.size {
		for i, card := range d.buf[d.head : d.head+d.size] {
			dst[i] = byte(card)
		}
		return
	}
	for i, card := range d.buf[d.head:] {
		dst[i] = byte(card)
	}
	rem := d.size - first
	for i, card := range d.buf[:rem] {
		dst[first+i] = byte(card)
	}
}

func (d *day22Deck) appendUvarints(dst []byte) []byte {
	if d.size == 0 {
		return dst
	}
	first := len(d.buf) - d.head
	if first >= d.size {
		for _, card := range d.buf[d.head : d.head+d.size] {
			dst = binary.AppendUvarint(dst, uint64(card))
		}
		return dst
	}
	for _, card := range d.buf[d.head:] {
		dst = binary.AppendUvarint(dst, uint64(card))
	}
	for _, card := range d.buf[:d.size-first] {
		dst = binary.AppendUvarint(dst, uint64(card))
	}
	return dst
}

func parseDay22Decks(ctx context.Context, input string) ([]int, []int, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	const (
		stateExpectPlayer1 = iota
		stateInPlayer1
		stateInPlayer2
	)

	state := stateExpectPlayer1
	var p1, p2 []int
	seen := make(map[int]struct{})

	lines := strings.Split(input, "\n")
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		switch state {
		case stateExpectPlayer1:
			if line != "Player 1:" {
				return nil, nil, fmt.Errorf("expected Player 1 header, got %q", line)
			}
			state = stateInPlayer1
		case stateInPlayer1:
			if line == "Player 2:" {
				if len(p1) == 0 {
					return nil, nil, fmt.Errorf("player 1 deck is empty")
				}
				state = stateInPlayer2
				continue
			}
			if strings.HasPrefix(line, "Player ") {
				return nil, nil, fmt.Errorf("unexpected header %q in player 1 deck", line)
			}
			card, err := parseDay22Card(line, seen)
			if err != nil {
				return nil, nil, err
			}
			p1 = append(p1, card)
		case stateInPlayer2:
			if strings.HasPrefix(line, "Player ") {
				return nil, nil, fmt.Errorf("unexpected header %q in player 2 deck", line)
			}
			card, err := parseDay22Card(line, seen)
			if err != nil {
				return nil, nil, err
			}
			p2 = append(p2, card)
		}
	}

	if state != stateInPlayer2 {
		return nil, nil, fmt.Errorf("missing Player 2 section")
	}
	if len(p2) == 0 {
		return nil, nil, fmt.Errorf("player 2 deck is empty")
	}

	return p1, p2, nil
}

func parseDay22Card(line string, seen map[int]struct{}) (int, error) {
	card, err := strconv.Atoi(line)
	if err != nil {
		return 0, fmt.Errorf("invalid card %q: %w", line, err)
	}
	if card <= 0 {
		return 0, fmt.Errorf("card value must be positive, got %d", card)
	}
	if _, exists := seen[card]; exists {
		return 0, fmt.Errorf("duplicate card value %d", card)
	}
	seen[card] = struct{}{}
	return card, nil
}

func playDay22Combat(ctx context.Context, p1Cards, p2Cards []int) ([]int, error) {
	total := len(p1Cards) + len(p2Cards)
	d1 := newDay22Deck(p1Cards, total)
	d2 := newDay22Deck(p2Cards, total)

	for round := 0; d1.size > 0 && d2.size > 0; round++ {
		if round&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		c1 := d1.pop()
		c2 := d2.pop()
		if c1 == c2 {
			return nil, fmt.Errorf("tie card value %d", c1)
		}
		if c1 > c2 {
			d1.push(c1)
			d1.push(c2)
		} else {
			d2.push(c2)
			d2.push(c1)
		}
	}

	if d1.size > 0 {
		return d1.cards(), nil
	}
	return d2.cards(), nil
}

func scoreDay22Deck(deck []int) int64 {
	var score int64
	n := len(deck)
	for i, card := range deck {
		score += int64(card) * int64(n-i)
	}
	return score
}

func solveDay22Part1(ctx context.Context, input string) (string, error) {
	p1, p2, err := parseDay22Decks(ctx, input)
	if err != nil {
		return "", err
	}

	winner, err := playDay22Combat(ctx, p1, p2)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(scoreDay22Deck(winner), 10), nil
}

func encodeDay22State(d1, d2 *day22Deck, smallCards bool, scratch []byte) []byte {
	if smallCards {
		buf := scratch[:d1.size+1+d2.size]
		d1.writeBytes(buf[:d1.size])
		buf[d1.size] = 0
		d2.writeBytes(buf[d1.size+1:])
		return buf
	}

	buf := scratch[:0]
	buf = binary.AppendUvarint(buf, uint64(d1.size))
	buf = d1.appendUvarints(buf)
	buf = d2.appendUvarints(buf)
	return buf
}

func playDay22RecursiveCombat(ctx context.Context, p1Cards, p2Cards []int, isRoot, smallCards bool) (int, []int, error) {
	if err := ctx.Err(); err != nil {
		return 0, nil, err
	}

	total := len(p1Cards) + len(p2Cards)
	if !isRoot {
		max1 := p1Cards[0]
		for _, c := range p1Cards[1:] {
			if c > max1 {
				max1 = c
			}
		}
		max2 := p2Cards[0]
		for _, c := range p2Cards[1:] {
			if c > max2 {
				max2 = c
			}
		}
		// Player 1 holding the unique largest card that exceeds total-2 can never trigger a sub-game with it,
		// so Player 1 can never lose that card and either takes all cards or wins via loop prevention.
		if max1 > max2 && max1 > total-2 {
			return 1, nil, nil
		}
	}

	d1 := newDay22Deck(p1Cards, total)
	d2 := newDay22Deck(p2Cards, total)
	seen := make(map[string]struct{})

	var scratch []byte
	if smallCards {
		scratch = make([]byte, total+1)
	} else {
		scratch = make([]byte, 0, (total+1)*binary.MaxVarintLen64)
	}

	for round := 0; d1.size > 0 && d2.size > 0; round++ {
		if round&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, nil, err
			}
		}

		key := encodeDay22State(&d1, &d2, smallCards, scratch)
		if _, exists := seen[string(key)]; exists {
			if isRoot {
				return 1, d1.cards(), nil
			}
			return 1, nil, nil
		}
		seen[string(key)] = struct{}{}

		c1 := d1.pop()
		c2 := d2.pop()

		var roundWinner int
		if d1.size >= c1 && d2.size >= c2 {
			sub1 := d1.copyPrefix(c1)
			sub2 := d2.copyPrefix(c2)
			winner, _, err := playDay22RecursiveCombat(ctx, sub1, sub2, false, smallCards)
			if err != nil {
				return 0, nil, err
			}
			roundWinner = winner
		} else {
			if c1 == c2 {
				return 0, nil, fmt.Errorf("tie card value %d", c1)
			}
			if c1 > c2 {
				roundWinner = 1
			} else {
				roundWinner = 2
			}
		}

		if roundWinner == 1 {
			d1.push(c1)
			d1.push(c2)
		} else {
			d2.push(c2)
			d2.push(c1)
		}
	}

	if d1.size > 0 {
		if isRoot {
			return 1, d1.cards(), nil
		}
		return 1, nil, nil
	}
	if isRoot {
		return 2, d2.cards(), nil
	}
	return 2, nil, nil
}

func solveDay22Part2(ctx context.Context, input string) (string, error) {
	p1, p2, err := parseDay22Decks(ctx, input)
	if err != nil {
		return "", err
	}

	smallCards := true
	for _, c := range p1 {
		if c > 255 {
			smallCards = false
			break
		}
	}
	if smallCards {
		for _, c := range p2 {
			if c > 255 {
				smallCards = false
				break
			}
		}
	}

	_, winnerDeck, err := playDay22RecursiveCombat(ctx, p1, p2, true, smallCards)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(scoreDay22Deck(winnerDeck), 10), nil
}

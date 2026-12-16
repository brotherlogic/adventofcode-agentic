package puzzles

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func TestAllRegistersDay00Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 0, Day: 0, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (0, 0, 1)")
	}

	got, err := fn(context.Background(), "smoke")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "123" {
		t.Fatalf("got %q, want %q", got, "123")
	}
}

func TestAllRegisters2015Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 1, 1)")
	}

	got, err := fn(context.Background(), "(((")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2015Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 1, 2)")
	}

	got, err := fn(context.Background(), "()())")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2015Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 2, 1)")
	}

	got, err := fn(context.Background(), "2x3x4\n1x1x10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "101" {
		t.Fatalf("got %q, want %q", got, "101")
	}
}

func TestAllRegisters2015Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 2, 2)")
	}

	got, err := fn(context.Background(), "2x3x4\n1x1x10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "48" {
		t.Fatalf("got %q, want %q", got, "48")
	}
}

func TestAllRegisters2015Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 3, 1)")
	}

	got, err := fn(context.Background(), "^>v<")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 3, 2)")
	}

	got, err := fn(context.Background(), "^v^v^v^v^v")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11" {
		t.Fatalf("got %q, want %q", got, "11")
	}
}

func TestAllRegisters2015Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 4, 1)")
	}

	got, err := fn(context.Background(), "abcdef")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "609043" {
		t.Fatalf("got %q, want %q", got, "609043")
	}
}

func TestAllRegisters2015Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 4, 2)")
	}

	got, err := fn(context.Background(), "abcdef674283")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2015Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 5, 1)")
	}

	got, err := fn(context.Background(), "ugknbfddgicrmopn\naaa\njchzalrnumimnmhp\nhaegwjzuvuyypxyu\ndvszwmarrgswjxmb\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2015Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 5, 2)")
	}

	got, err := fn(context.Background(), "qjhvhtzxzqqjkmpb\nxxyxx\nuurcxstgmygtbstg\nieodomkazucvgmuy\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2015Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 6, 1)")
	}

	got, err := fn(context.Background(), "turn on 0,0 through 999,999\ntoggle 0,0 through 999,0\nturn off 499,499 through 500,500\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "998996" {
		t.Fatalf("got %q, want %q", got, "998996")
	}
}

func TestAllRegisters2015Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 6, 2)")
	}

	got, err := fn(context.Background(), "turn on 0,0 through 0,0\ntoggle 0,0 through 999,999\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2000001" {
		t.Fatalf("got %q, want %q", got, "2000001")
	}
}

func TestAllRegisters2015Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 7, 1)")
	}

	got, err := fn(context.Background(), "123 -> x\n456 -> y\nx AND y -> a\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "72" {
		t.Fatalf("got %q, want %q", got, "72")
	}
}

func TestAllRegisters2015Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 7, 2)")
	}

	got, err := fn(context.Background(), "1 -> b\nb LSHIFT 1 -> a\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 8, 1)")
	}

	got, err := fn(context.Background(), "\"\"\n\"abc\"\n\"aaa\\\"aaa\"\n\"\\x27\"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2015Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 8, 2)")
	}

	got, err := fn(context.Background(), "\"\"\n\"abc\"\n\"aaa\\\"aaa\"\n\"\\x27\"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestAllRegisters2015Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 9, 1)")
	}

	got, err := fn(context.Background(), "London to Dublin = 464\nLondon to Belfast = 518\nDublin to Belfast = 141\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "605" {
		t.Fatalf("got %q, want %q", got, "605")
	}
}

func TestAllRegisters2015Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 9, 2)")
	}

	got, err := fn(context.Background(), "London to Dublin = 464\nLondon to Belfast = 518\nDublin to Belfast = 141\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "982" {
		t.Fatalf("got %q, want %q", got, "982")
	}
}

func TestAllRegisters2015Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 10, 1)")
	}

	got, err := fn(context.Background(), "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "82350" {
		t.Fatalf("got %q, want %q", got, "82350")
	}
}

func TestAllRegisters2015Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 10, 2)")
	}

	got, err := fn(context.Background(), "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1166642" {
		t.Fatalf("got %q, want %q", got, "1166642")
	}
}

func TestAllRegisters2015Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 11, 1)")
	}

	got, err := fn(context.Background(), "abcdefgh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "abcdffaa" {
		t.Fatalf("got %q, want %q", got, "abcdffaa")
	}
}

func TestAllRegisters2015Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 11, 2)")
	}

	got, err := fn(context.Background(), "abcdefgh")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "abcdffbb" {
		t.Fatalf("got %q, want %q", got, "abcdffbb")
	}
}

func TestAllRegisters2015Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 12, 1)")
	}

	got, err := fn(context.Background(), `{"a":{"b":4},"c":-1}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2015Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 12, 2)")
	}

	got, err := fn(context.Background(), `[1,{"c":"red","b":2},3]`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 13, 1)")
	}

	sample := "Alice would gain 54 happiness units by sitting next to Bob.\n" +
		"Alice would lose 79 happiness units by sitting next to Carol.\n" +
		"Alice would lose 2 happiness units by sitting next to David.\n" +
		"Bob would gain 83 happiness units by sitting next to Alice.\n" +
		"Bob would lose 7 happiness units by sitting next to Carol.\n" +
		"Bob would lose 63 happiness units by sitting next to David.\n" +
		"Carol would lose 62 happiness units by sitting next to Alice.\n" +
		"Carol would gain 60 happiness units by sitting next to Bob.\n" +
		"Carol would gain 55 happiness units by sitting next to David.\n" +
		"David would gain 46 happiness units by sitting next to Alice.\n" +
		"David would lose 7 happiness units by sitting next to Bob.\n" +
		"David would gain 41 happiness units by sitting next to Carol.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "330" {
		t.Fatalf("got %q, want %q", got, "330")
	}
}

func TestAllRegisters2015Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 13, 2)")
	}

	sample := "Alice would gain 54 happiness units by sitting next to Bob.\n" +
		"Alice would lose 79 happiness units by sitting next to Carol.\n" +
		"Alice would lose 2 happiness units by sitting next to David.\n" +
		"Bob would gain 83 happiness units by sitting next to Alice.\n" +
		"Bob would lose 7 happiness units by sitting next to Carol.\n" +
		"Bob would lose 63 happiness units by sitting next to David.\n" +
		"Carol would lose 62 happiness units by sitting next to Alice.\n" +
		"Carol would gain 60 happiness units by sitting next to Bob.\n" +
		"Carol would gain 55 happiness units by sitting next to David.\n" +
		"David would gain 46 happiness units by sitting next to Alice.\n" +
		"David would lose 7 happiness units by sitting next to Bob.\n" +
		"David would gain 41 happiness units by sitting next to Carol.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "286" {
		t.Fatalf("got %q, want %q", got, "286")
	}
}

func TestAllRegisters2015Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 14, 1)")
	}

	sample := "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds.\n" +
		"Dancer can fly 16 km/s for 11 seconds, but then must rest for 162 seconds.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2660" {
		t.Fatalf("got %q, want %q", got, "2660")
	}
}

func TestAllRegisters2015Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 14, 2)")
	}

	sample := "Comet can fly 14 km/s for 10 seconds, but then must rest for 127 seconds.\n" +
		"Dancer can fly 16 km/s for 11 seconds, but then must rest for 162 seconds.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1564" {
		t.Fatalf("got %q, want %q", got, "1564")
	}
}

func TestAllRegisters2015Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 15, 1)")
	}

	sample := "Butterscotch: capacity -1, durability -2, flavor 6, texture 3, calories 8\n" +
		"Cinnamon: capacity 2, durability 3, flavor -2, texture -1, calories 3\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "62842880" {
		t.Fatalf("got %q, want %q", got, "62842880")
	}
}

func TestAllRegisters2015Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 15, 2)")
	}

	sample := "Butterscotch: capacity -1, durability -2, flavor 6, texture 3, calories 8\n" +
		"Cinnamon: capacity 2, durability 3, flavor -2, texture -1, calories 3\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "57600000" {
		t.Fatalf("got %q, want %q", got, "57600000")
	}
}

func TestAllRegisters2015Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 16, 1)")
	}

	sample := "Sue 1: cars: 9, akitas: 3, goldfish: 0\n" +
		"Sue 2: akitas: 0, children: 3, trees: 3\n" +
		"Sue 3: vizslas: 1, perfumes: 1, samoyeds: 2\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2015Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 16, 2)")
	}

	sample := "Sue 1: cats: 7, goldfish: 5, children: 3\n" +
		"Sue 2: cats: 8, goldfish: 4, children: 3\n" +
		"Sue 3: trees: 3, pomeranians: 3, cars: 2\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2015Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 17, 1)")
	}

	got, err := fn(context.Background(), "120\n90\n60\n30\n30\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 17, 2)")
	}

	got, err := fn(context.Background(), "120\n90\n60\n30\n30\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2015Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 18, 1)")
	}

	got, err := fn(context.Background(), ".#.#.#\n...##.\n#....#\n..#...\n#.#..#\n####..\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 18, 2)")
	}

	got, err := fn(context.Background(), "......\n......\n..##..\n..##..\n......\n......\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2015Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 19, 1)")
	}

	got, err := fn(context.Background(), "H => HO\nH => OH\nO => HH\n\nHOH\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2015Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 19, 2)")
	}

	got, err := fn(context.Background(), "e => H\ne => O\nH => HO\nH => OH\nO => HH\n\nHOH\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2015Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 20, 1)")
	}

	got, err := fn(context.Background(), "150\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2015Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 20, 2)")
	}

	got, err := fn(context.Background(), "165\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2015Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 21, 1)")
	}

	got, err := fn(context.Background(), "Hit Points: 100\nDamage: 8\nArmor: 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "91" {
		t.Fatalf("got %q, want %q", got, "91")
	}
}

func TestAllRegisters2015Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 21, 2)")
	}

	got, err := fn(context.Background(), "Hit Points: 100\nDamage: 8\nArmor: 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "158" {
		t.Fatalf("got %q, want %q", got, "158")
	}
}

func TestAllRegisters2015Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 22, 1)")
	}

	got, err := fn(context.Background(), "Hit Points: 14\nDamage: 8\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "212" {
		t.Fatalf("got %q, want %q", got, "212")
	}
}

func TestAllRegisters2015Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 22, 2)")
	}

	got, err := fn(context.Background(), "Hit Points: 14\nDamage: 8\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "212" {
		t.Fatalf("got %q, want %q", got, "212")
	}
}

func TestAllRegisters2015Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 23, 1)")
	}

	sample := "inc a\ninc a\ntpl a\njio a, +8\ninc b\njie a, +4\ntpl a\ninc a\njmp +2\nhlf a\njmp -7\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2015Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 23, 2)")
	}

	sample := "jio a, +4\ninc a\ninc a\njmp +3\ntpl a\njmp +1\njio a, +8\ninc b\njie a, +4\ntpl a\ninc a\njmp +2\nhlf a\njmp -7\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2015Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 24, 1)")
	}

	sample := "1\n2\n3\n4\n5\n7\n8\n9\n10\n11\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "99" {
		t.Fatalf("got %q, want %q", got, "99")
	}
}

func TestAllRegisters2015Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 24, 2)")
	}

	sample := "1\n2\n3\n4\n5\n7\n8\n9\n10\n11\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "44" {
		t.Fatalf("got %q, want %q", got, "44")
	}
}

func TestAllRegisters2015Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2015, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2015, 25, 1)")
	}

	got, err := fn(context.Background(), "Enter the code at row 4, column 2.\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "32451966" {
		t.Fatalf("got %q, want %q", got, "32451966")
	}
}

func TestAllRegisters2016Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 1, 1)")
	}

	got, err := fn(context.Background(), "R5, L5, R5, R3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2016Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 1, 2)")
	}

	got, err := fn(context.Background(), "R8, R4, R4, R8")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2016Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 2, 1)")
	}

	got, err := fn(context.Background(), "ULL\nRRDDD\nLURDL\nUUUUD\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1985" {
		t.Fatalf("got %q, want %q", got, "1985")
	}
}

func TestAllRegisters2016Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 2, 2)")
	}

	got, err := fn(context.Background(), "ULL\nRRDDD\nLURDL\nUUUUD\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5DB3" {
		t.Fatalf("got %q, want %q", got, "5DB3")
	}
}

func TestAllRegisters2016Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 3, 1)")
	}

	got, err := fn(context.Background(), "  5  10  25\n  3   4   5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2016Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 3, 2)")
	}

	sample := "101 301 501\n102 302 502\n103 303 503\n201 401 601\n202 402 602\n203 403 603\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2016Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 4, 1)")
	}

	sample := "aaaaa-bbb-z-y-x-123[abxyz]\n" +
		"a-b-c-d-e-f-g-h-987[abcde]\n" +
		"not-a-real-room-404[oarel]\n" +
		"totally-real-room-200[decoy]\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1514" {
		t.Fatalf("got %q, want %q", got, "1514")
	}
}

func TestAllRegisters2016Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 4, 2)")
	}

	sample := "mnqsgonkd-naidbs-rsnqzfd-53[abcde]\n" +
		"aaaaa-bbb-z-y-x-123[abxyz]\n" +
		"mnqsgonkd-naidbs-rsnqzfd-27[ndsqa]\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "27" {
		t.Fatalf("got %q, want %q", got, "27")
	}
}

func TestAllRegisters2016Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 5, 1)")
	}

	got, err := fn(context.Background(), "abc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18f47a30" {
		t.Fatalf("got %q, want %q", got, "18f47a30")
	}
}

func TestAllRegisters2016Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 5, 2)")
	}

	got, err := fn(context.Background(), "abc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "05ace8e3" {
		t.Fatalf("got %q, want %q", got, "05ace8e3")
	}
}

func TestAllRegisters2016Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 6, 1)")
	}

	sample := "eedadn\n" +
		"drvtee\n" +
		"eandsr\n" +
		"raavrd\n" +
		"atevrs\n" +
		"tsrnev\n" +
		"sdttsa\n" +
		"rasrtv\n" +
		"nssdts\n" +
		"ntnada\n" +
		"svetve\n" +
		"tesnvt\n" +
		"vntsnd\n" +
		"vrdear\n" +
		"dvrsen\n" +
		"enarar\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "easter" {
		t.Fatalf("got %q, want %q", got, "easter")
	}
}

func TestAllRegisters2016Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 6, 2)")
	}

	sample := "eedadn\n" +
		"drvtee\n" +
		"eandsr\n" +
		"raavrd\n" +
		"atevrs\n" +
		"tsrnev\n" +
		"sdttsa\n" +
		"rasrtv\n" +
		"nssdts\n" +
		"ntnada\n" +
		"svetve\n" +
		"tesnvt\n" +
		"vntsnd\n" +
		"vrdear\n" +
		"dvrsen\n" +
		"enarar\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "advent" {
		t.Fatalf("got %q, want %q", got, "advent")
	}
}

func TestAllRegisters2016Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 7, 1)")
	}

	sample := "abba[mnop]qrst\n" +
		"abcd[bddb]xyyx\n" +
		"aaaa[qwer]tyui\n" +
		"ioxxoj[asdfgh]zxcvbn\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2016Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 7, 2)")
	}

	sample := "aba[bab]xyz\n" +
		"xyx[xyx]xyx\n" +
		"aaa[kek]eke\n" +
		"zazbz[bzb]cdb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2016Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 8, 1)")
	}

	sample := "rect 3x2\n" +
		"rotate column x=1 by 1\n" +
		"rotate row y=0 by 4\n" +
		"rotate column x=1 by 1\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2016Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 8, 2)")
	}

	sample := "rect 4x1\n" +
		"rotate column x=1 by 5\n" +
		"rotate column x=2 by 5\n" +
		"rotate column x=3 by 5\n" +
		"rect 1x6\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "L" {
		t.Fatalf("got %q, want %q", got, "L")
	}
}

func TestAllRegisters2016Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 9, 1)")
	}

	got, err := fn(context.Background(), "X(8x2)(3x3)ABCY\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18" {
		t.Fatalf("got %q, want %q", got, "18")
	}
}

func TestAllRegisters2016Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 9, 2)")
	}

	got, err := fn(context.Background(), "(25x3)(3x3)ABC(2x3)XY(5x2)PQRSTX(18x9)(3x2)TWO(5x7)SEVEN\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "445" {
		t.Fatalf("got %q, want %q", got, "445")
	}
}

func TestAllRegisters2016Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 10, 1)")
	}

	sample := "value 61 goes to bot 2\n" +
		"bot 2 gives low to bot 1 and high to bot 0\n" +
		"value 3 goes to bot 1\n" +
		"bot 1 gives low to output 1 and high to bot 0\n" +
		"bot 0 gives low to output 2 and high to output 0\n" +
		"value 17 goes to bot 2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2016Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 10, 2)")
	}

	sample := "value 5 goes to bot 2\n" +
		"bot 2 gives low to bot 1 and high to bot 0\n" +
		"value 3 goes to bot 1\n" +
		"bot 1 gives low to output 1 and high to bot 0\n" +
		"bot 0 gives low to output 2 and high to output 0\n" +
		"value 2 goes to bot 2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "30" {
		t.Fatalf("got %q, want %q", got, "30")
	}
}

func TestAllRegisters2016Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 11, 1)")
	}

	sample := "The first floor contains a hydrogen-compatible microchip and a lithium-compatible microchip.\n" +
		"The second floor contains a hydrogen generator.\n" +
		"The third floor contains a lithium generator.\n" +
		"The fourth floor contains nothing relevant.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11" {
		t.Fatalf("got %q, want %q", got, "11")
	}
}

func TestAllRegisters2016Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 11, 2)")
	}

	sample := "The first floor contains nothing relevant.\n" +
		"The second floor contains nothing relevant.\n" +
		"The third floor contains nothing relevant.\n" +
		"The fourth floor contains nothing relevant.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "15" {
		t.Fatalf("got %q, want %q", got, "15")
	}
}

func TestAllRegisters2016Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 12, 1)")
	}

	sample := "cpy 41 a\n" +
		"inc a\n" +
		"inc a\n" +
		"dec a\n" +
		"jnz a 2\n" +
		"dec a\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestAllRegisters2016Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 12, 2)")
	}

	sample := "cpy 1 a\n" +
		"jnz c 2\n" +
		"jnz 1 2\n" +
		"inc a\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2016Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 13, 1)")
	}

	got, err := fn(context.Background(), "31\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "74" {
		t.Fatalf("got %q, want %q", got, "74")
	}
}

func TestAllRegisters2016Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 13, 2)")
	}

	got, err := fn(context.Background(), "10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "151" {
		t.Fatalf("got %q, want %q", got, "151")
	}
}

func TestAllRegisters2016Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 14, 1)")
	}

	got, err := fn(context.Background(), "abc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "22728" {
		t.Fatalf("got %q, want %q", got, "22728")
	}
}

func TestAllRegisters2016Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 14, 2)")
	}

	got, err := fn(context.Background(), "abc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "22551" {
		t.Fatalf("got %q, want %q", got, "22551")
	}
}

func TestAllRegisters2016Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 15, 1)")
	}

	sample := "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
		"Disc #2 has 2 positions; at time=0, it is at position 1.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2016Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 15, 2)")
	}

	sample := "Disc #1 has 5 positions; at time=0, it is at position 4.\n" +
		"Disc #2 has 2 positions; at time=0, it is at position 1.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "85" {
		t.Fatalf("got %q, want %q", got, "85")
	}
}

func TestAllRegisters2016Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 16, 1)")
	}

	got, err := fn(context.Background(), "10000\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11010011110011010" {
		t.Fatalf("got %q, want %q", got, "11010011110011010")
	}
}

func TestAllRegisters2016Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 16, 2)")
	}

	got, err := fn(context.Background(), "10000\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10111110011110111" {
		t.Fatalf("got %q, want %q", got, "10111110011110111")
	}
}

func TestAllRegisters2016Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 17, 1)")
	}

	got, err := fn(context.Background(), "ihgpwlah\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "DDRRRD" {
		t.Fatalf("got %q, want %q", got, "DDRRRD")
	}
}

func TestAllRegisters2016Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 17, 2)")
	}

	got, err := fn(context.Background(), "ihgpwlah\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "370" {
		t.Fatalf("got %q, want %q", got, "370")
	}
}

func TestAllRegisters2016Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 18, 1)")
	}

	got, err := fn(context.Background(), ".^^.^.^^^^\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "185" {
		t.Fatalf("got %q, want %q", got, "185")
	}
}

func TestAllRegisters2016Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 18, 2)")
	}

	got, err := fn(context.Background(), ".^^.^.^^^^\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1935478" {
		t.Fatalf("got %q, want %q", got, "1935478")
	}
}

func TestAllRegisters2016Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 19, 1)")
	}

	got, err := fn(context.Background(), "5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2016Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 19, 2)")
	}

	got, err := fn(context.Background(), "5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2016Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 20, 1)")
	}

	got, err := fn(context.Background(), "5-8\n0-2\n4-7\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2016Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 20, 2)")
	}

	got, err := fn(context.Background(), "5-8\n0-2\n4-7\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4294967288" {
		t.Fatalf("got %q, want %q", got, "4294967288")
	}
}

func TestAllRegisters2016Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 21, 1)")
	}

	sample := "swap position 4 with position 0\n" +
		"swap letter d with letter b\n" +
		"reverse positions 0 through 4\n" +
		"rotate left 1 step\n" +
		"move position 1 to position 4\n" +
		"move position 3 to position 0\n" +
		"rotate based on position of letter b\n" +
		"rotate based on position of letter d\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "fbdecgha" {
		t.Fatalf("got %q, want %q", got, "fbdecgha")
	}
}

func TestAllRegisters2016Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 21, 2)")
	}

	sample := "swap position 4 with position 0\n" +
		"swap letter d with letter b\n" +
		"reverse positions 0 through 4\n" +
		"rotate left 1 step\n" +
		"move position 1 to position 4\n" +
		"move position 3 to position 0\n" +
		"rotate based on position of letter b\n" +
		"rotate based on position of letter d\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "efghdabc" {
		t.Fatalf("got %q, want %q", got, "efghdabc")
	}
}

func TestAllRegisters2016Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 22, 1)")
	}

	sample := "root@ebhq-gridcenter# df -h\n" +
		"Filesystem              Size  Used  Avail  Use%\n" +
		"/dev/grid/node-x0-y0     10T    8T     2T   80%\n" +
		"/dev/grid/node-x0-y1     11T    6T     5T   54%\n" +
		"/dev/grid/node-x0-y2     32T   28T     4T   87%\n" +
		"/dev/grid/node-x1-y0      9T    7T     2T   77%\n" +
		"/dev/grid/node-x1-y1      8T    0T     8T    0%\n" +
		"/dev/grid/node-x1-y2     11T    7T     4T   63%\n" +
		"/dev/grid/node-x2-y0     10T    6T     4T   60%\n" +
		"/dev/grid/node-x2-y1      9T    8T     1T   88%\n" +
		"/dev/grid/node-x2-y2      9T    6T     3T   66%\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2016Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 22, 2)")
	}

	sample := "root@ebhq-gridcenter# df -h\n" +
		"Filesystem              Size  Used  Avail  Use%\n" +
		"/dev/grid/node-x0-y0     10T    8T     2T   80%\n" +
		"/dev/grid/node-x0-y1     11T    6T     5T   54%\n" +
		"/dev/grid/node-x0-y2     32T   28T     4T   87%\n" +
		"/dev/grid/node-x1-y0      9T    7T     2T   77%\n" +
		"/dev/grid/node-x1-y1      8T    0T     8T    0%\n" +
		"/dev/grid/node-x1-y2     11T    7T     4T   63%\n" +
		"/dev/grid/node-x2-y0     10T    6T     4T   60%\n" +
		"/dev/grid/node-x2-y1      9T    8T     1T   88%\n" +
		"/dev/grid/node-x2-y2      9T    6T     3T   66%\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2016Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 23, 1)")
	}

	sample := "cpy 2 a\n" +
		"tgl a\n" +
		"tgl a\n" +
		"tgl a\n" +
		"cpy 1 a\n" +
		"dec a\n" +
		"dec a\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2016Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 23, 2)")
	}

	sample := "cpy a b\n" +
		"inc b\n" +
		"cpy b a\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2016Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 24, 1)")
	}

	sample := "###########\n" +
		"#0.1.....2#\n" +
		"#.#######.#\n" +
		"#4.......3#\n" +
		"###########\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}

func TestAllRegisters2016Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 24, 2)")
	}

	sample := "###########\n" +
		"#0.1.....2#\n" +
		"#.#######.#\n" +
		"#4.......3#\n" +
		"###########\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20" {
		t.Fatalf("got %q, want %q", got, "20")
	}
}

func TestAllRegisters2016Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2016, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2016, 25, 1)")
	}

	sample := "cpy a d\n" +
		"cpy 2 c\n" +
		"cpy 3 b\n" +
		"inc d\n" +
		"dec b\n" +
		"jnz b -2\n" +
		"dec c\n" +
		"jnz c -5\n" +
		"cpy d a\n" +
		"jnz 0 0\n" +
		"cpy a b\n" +
		"cpy 0 a\n" +
		"cpy 2 c\n" +
		"jnz b 2\n" +
		"jnz 1 6\n" +
		"dec b\n" +
		"dec c\n" +
		"jnz c -4\n" +
		"inc a\n" +
		"jnz 1 -7\n" +
		"cpy 2 b\n" +
		"jnz c 2\n" +
		"jnz 1 4\n" +
		"dec b\n" +
		"dec c\n" +
		"jnz 1 -4\n" +
		"jnz 0 0\n" +
		"out b\n" +
		"jnz a -19\n" +
		"jnz 1 -21\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2017Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 1, 1)")
	}

	got, err := fn(context.Background(), "91212129")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2017Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 1, 2)")
	}

	got, err := fn(context.Background(), "12131415")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2017Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 2, 1)")
	}

	got, err := fn(context.Background(), "5 1 9 5\n7 5 3\n2 4 6 8\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18" {
		t.Fatalf("got %q, want %q", got, "18")
	}
}

func TestAllRegisters2017Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 2, 2)")
	}

	got, err := fn(context.Background(), "5 9 2 8\n9 4 7 3\n3 8 6 5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2017Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 3, 1)")
	}

	got, err := fn(context.Background(), "1024\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2017Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 3, 2)")
	}

	got, err := fn(context.Background(), "747\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "806" {
		t.Fatalf("got %q, want %q", got, "806")
	}
}

func TestAllRegisters2017Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 4, 1)")
	}

	got, err := fn(context.Background(), "aa bb cc dd ee\naa bb cc dd aa\naa bb cc dd aaa\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2017Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 4, 2)")
	}

	got, err := fn(context.Background(), "abcde fghij\nabcde xyz ecdab\na ab abc abd abf abj\niiii oiii ooii oooi oooo\noiii ioii iioi iiio\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2017Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 5, 1)")
	}

	got, err := fn(context.Background(), "0\n3\n0\n1\n-3\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2017Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 5, 2)")
	}

	got, err := fn(context.Background(), "0\n3\n0\n1\n-3\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2017Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 6, 1)")
	}

	got, err := fn(context.Background(), "0\t2\t7\t0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2017Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 6, 2)")
	}

	got, err := fn(context.Background(), "0\t2\t7\t0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2017Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 7, 1)")
	}

	const sample = "pbga (66)\nxhth (57)\nebii (61)\nhavc (66)\nktlj (57)\n" +
		"fwft (72) -> ktlj, cntj, xhth\nqoyq (66)\npadx (45) -> pbga, havc, qoyq\n" +
		"tknk (41) -> ugml, padx, fwft\njptl (61)\nugml (68) -> gyxo, ebii, jptl\n" +
		"gyxo (61)\ncntj (57)\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "tknk" {
		t.Fatalf("got %q, want %q", got, "tknk")
	}
}

func TestAllRegisters2017Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 7, 2)")
	}

	const sample = "pbga (66)\nxhth (57)\nebii (61)\nhavc (66)\nktlj (57)\n" +
		"fwft (72) -> ktlj, cntj, xhth\nqoyq (66)\npadx (45) -> pbga, havc, qoyq\n" +
		"tknk (41) -> ugml, padx, fwft\njptl (61)\nugml (68) -> gyxo, ebii, jptl\n" +
		"gyxo (61)\ncntj (57)\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "60" {
		t.Fatalf("got %q, want %q", got, "60")
	}
}

func TestAllRegisters2017Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 8, 1)")
	}

	const sample = "b inc 5 if a > 1\n" +
		"a inc 1 if b < 5\n" +
		"c dec -10 if a >= 1\n" +
		"c inc -20 if c == 10\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2017Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 8, 2)")
	}

	const sample = "b inc 5 if a > 1\n" +
		"a inc 1 if b < 5\n" +
		"c dec -10 if a >= 1\n" +
		"c inc -20 if c == 10\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2017Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 9, 1)")
	}

	const sample = "{{{},{},{{}}}}"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestAllRegisters2017Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 9, 2)")
	}

	const sample = "<{o\"i!a,<{i<a>"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2017Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 10, 1)")
	}

	const sample = "200,100"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "58806" {
		t.Fatalf("got %q, want %q", got, "58806")
	}
}

func TestAllRegisters2017Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 10, 2)")
	}

	const sample = "AoC 2017"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33efeb34ea91902bb2f59c9920caa6cd" {
		t.Fatalf("got %q, want %q", got, "33efeb34ea91902bb2f59c9920caa6cd")
	}
}

func TestAllRegisters2017Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 11, 1)")
	}

	const sample = "se,sw,se,sw,sw"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2017Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 11, 2)")
	}

	const sample = "ne,ne,sw,sw"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2017Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 12, 1)")
	}

	const sample = "0 <-> 2\n1 <-> 1\n2 <-> 0, 3, 4\n3 <-> 2, 4\n4 <-> 2, 3, 6\n5 <-> 6\n6 <-> 4, 5"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2017Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 12, 2)")
	}

	const sample = "0 <-> 2\n1 <-> 1\n2 <-> 0, 3, 4\n3 <-> 2, 4\n4 <-> 2, 3, 6\n5 <-> 6\n6 <-> 4, 5"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2017Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 13, 1)")
	}

	const sample = "0: 3\n1: 2\n4: 4\n6: 4"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}

func TestAllRegisters2017Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 13, 2)")
	}

	const sample = "0: 3\n1: 2\n4: 4\n6: 4"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2017Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 14, 1)")
	}

	got, err := fn(context.Background(), "flqrgnkx\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8108" {
		t.Fatalf("got %q, want %q", got, "8108")
	}
}

func TestAllRegisters2017Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 14, 2)")
	}

	got, err := fn(context.Background(), "flqrgnkx\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1242" {
		t.Fatalf("got %q, want %q", got, "1242")
	}
}

func TestAllRegisters2017Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 15, 1)")
	}

	got, err := fn(context.Background(), "Generator A starts with 65\nGenerator B starts with 8921\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "588" {
		t.Fatalf("got %q, want %q", got, "588")
	}
}

func TestAllRegisters2017Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 15, 2)")
	}

	got, err := fn(context.Background(), "Generator A starts with 65\nGenerator B starts with 8921\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "309" {
		t.Fatalf("got %q, want %q", got, "309")
	}
}

func TestAllRegisters2017Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 16, 1)")
	}

	got, err := fn(context.Background(), "s1,x3/4,pe/b\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "paedcbfghijklmno" {
		t.Fatalf("got %q, want %q", got, "paedcbfghijklmno")
	}
}

func TestAllRegisters2017Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 16, 2)")
	}

	got, err := fn(context.Background(), "s1,x3/4,pe/b\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ghidjklmnopabcef" {
		t.Fatalf("got %q, want %q", got, "ghidjklmnopabcef")
	}
}

func TestAllRegisters2017Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 17, 1)")
	}

	got, err := fn(context.Background(), "3\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "638" {
		t.Fatalf("got %q, want %q", got, "638")
	}
}

func TestAllRegisters2017Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 17, 2)")
	}

	got, err := fn(context.Background(), "3\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1222153" {
		t.Fatalf("got %q, want %q", got, "1222153")
	}
}

func TestAllRegisters2017Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 18, 1)")
	}

	sample := "set a 1\nadd a 2\nmul a a\nmod a 5\nsnd a\nset a 0\nrcv a\njgz a -1\nset a 1\njgz a -2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2017Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 18, 2)")
	}

	sample := "snd 1\nsnd 2\nsnd p\nrcv a\nrcv b\nrcv c\nrcv d\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2017Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 19, 1)")
	}

	sample := "" +
		"     |          \n" +
		"     |  +--+    \n" +
		"     A  |  C    \n" +
		" F---|----E|--+ \n" +
		"     |  |  |  D \n" +
		"     +B-+  +--+ \n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "ABCDEF" {
		t.Fatalf("got %q, want %q", got, "ABCDEF")
	}
}

func TestAllRegisters2017Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 19, 2)")
	}

	sample := "" +
		"     |          \n" +
		"     |  +--+    \n" +
		"     A  |  C    \n" +
		" F---|--|-E---+ \n" +
		"     |  |  |  D \n" +
		"     +B-+  +--+ \n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "38" {
		t.Fatalf("got %q, want %q", got, "38")
	}
}

func TestAllRegisters2017Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 20, 1)")
	}

	sample := "" +
		"p=< 3,0,0>, v=< 2,0,0>, a=<-1,0,0>\n" +
		"p=< 4,0,0>, v=< 0,0,0>, a=<-2,0,0>\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func TestAllRegisters2017Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 20, 2)")
	}

	sample := "" +
		"p=<-6,0,0>, v=< 3,0,0>, a=< 0,0,0>\n" +
		"p=<-4,0,0>, v=< 2,0,0>, a=< 0,0,0>\n" +
		"p=<-2,0,0>, v=< 1,0,0>, a=< 0,0,0>\n" +
		"p=< 3,0,0>, v=<-1,0,0>, a=< 0,0,0>\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2017Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 21, 1)")
	}

	sample := "" +
		".#./..#/### => #..#/..../..../#..#\n" +
		"../.# => ###/###/###\n" +
		"##/## => #../#../#..\n" +
		"#../#../#.. => ..../..../..../###.\n" +
		"../.. => .../.../...\n" +
		"../## => #../.../...\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "90" {
		t.Fatalf("got %q, want %q", got, "90")
	}
}

func TestAllRegisters2017Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 21, 2)")
	}

	sample := "" +
		".#./..#/### => #.../...#/..../....\n" +
		"#../.../..# => ..../..../..../....\n" +
		".../.../... => #..#/..../..../#..#\n" +
		"../.# => ###/###/###\n" +
		"../.. => .../.../...\n" +
		"##/## => .#./..#/###\n" +
		"../## => #../.../..#\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1546938" {
		t.Fatalf("got %q, want %q", got, "1546938")
	}
}

func TestAllRegisters2017Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 22, 1)")
	}

	sample := "" +
		"..#\n" +
		"#..\n" +
		"...\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5587" {
		t.Fatalf("got %q, want %q", got, "5587")
	}
}

func TestAllRegisters2017Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 22, 2)")
	}

	sample := "" +
		"..#\n" +
		"#..\n" +
		"...\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2511944" {
		t.Fatalf("got %q, want %q", got, "2511944")
	}
}

func TestAllRegisters2017Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 23, 1)")
	}

	sample := "set b 5\nset c 3\nmul b c\nsub c 1\njnz c -2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2017Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 23, 2)")
	}

	sample := "" +
		"set b 4\n" +
		"set c b\n" +
		"jnz a 2\n" +
		"jnz 1 5\n" +
		"mul b 1\n" +
		"sub b 0\n" +
		"set c b\n" +
		"sub c -6\n" +
		"set f 1\n" +
		"set d 2\n" +
		"set e 2\n" +
		"set g d\n" +
		"mul g e\n" +
		"sub g b\n" +
		"jnz g 2\n" +
		"set f 0\n" +
		"sub e -1\n" +
		"set g e\n" +
		"sub g b\n" +
		"jnz g -8\n" +
		"sub d -1\n" +
		"set g d\n" +
		"sub g b\n" +
		"jnz g -13\n" +
		"jnz f 2\n" +
		"sub h -1\n" +
		"set g b\n" +
		"sub g c\n" +
		"jnz g 2\n" +
		"jnz 1 3\n" +
		"sub b -1\n" +
		"jnz 1 -23\n"

	// b iterates 4..10 inclusive: composites are 4, 6, 8, 9, 10 (5 total).
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2017Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 24, 1)")
	}

	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2017Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 24, 2)")
	}

	sample := "0/2\n2/2\n2/3\n3/4\n3/5\n0/1\n10/1\n9/10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestAllRegisters2017Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2017, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2017, 25, 1)")
	}

	sample := "" +
		"Begin in state A.\n" +
		"Perform a diagnostic checksum after 6 steps.\n\n" +
		"In state A:\n" +
		"  If the current value is 0:\n" +
		"    - Write the value 1.\n" +
		"    - Move one slot to the right.\n" +
		"    - Continue with state B.\n" +
		"  If the current value is 1:\n" +
		"    - Write the value 0.\n" +
		"    - Move one slot to the left.\n" +
		"    - Continue with state B.\n\n" +
		"In state B:\n" +
		"  If the current value is 0:\n" +
		"    - Write the value 1.\n" +
		"    - Move one slot to the left.\n" +
		"    - Continue with state A.\n" +
		"  If the current value is 1:\n" +
		"    - Write the value 1.\n" +
		"    - Move one slot to the right.\n" +
		"    - Continue with state A.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2018Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 1, 1)")
	}

	got, err := fn(context.Background(), "+1\n-2\n+3\n+1\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2018Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 1, 2)")
	}

	got, err := fn(context.Background(), "+1\n-2\n+3\n+1\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2018Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 2, 1)")
	}

	sample := "abcdef\nbababc\nabbcde\nabcccd\naabcdd\nabcdee\nababab\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2018Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 2, 2)")
	}

	sample := "abcde\nfghij\nklmno\npqrst\nfguij\naxcye\nwvxyz\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "fgij" {
		t.Fatalf("got %q, want %q", got, "fgij")
	}
}

func TestAllRegisters2018Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 3, 1)")
	}

	sample := "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n#3 @ 5,5: 2x2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2018Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 3, 2)")
	}

	sample := "#1 @ 1,3: 4x4\n#2 @ 3,1: 4x4\n#3 @ 5,5: 2x2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2018Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 4, 1)")
	}

	sample := "" +
		"[1518-11-01 00:00] Guard #10 begins shift\n" +
		"[1518-11-01 00:05] falls asleep\n" +
		"[1518-11-01 00:25] wakes up\n" +
		"[1518-11-01 00:30] falls asleep\n" +
		"[1518-11-01 00:55] wakes up\n" +
		"[1518-11-01 23:58] Guard #99 begins shift\n" +
		"[1518-11-02 00:40] falls asleep\n" +
		"[1518-11-02 00:50] wakes up\n" +
		"[1518-11-03 00:05] Guard #10 begins shift\n" +
		"[1518-11-03 00:24] falls asleep\n" +
		"[1518-11-03 00:29] wakes up\n" +
		"[1518-11-04 00:02] Guard #99 begins shift\n" +
		"[1518-11-04 00:36] falls asleep\n" +
		"[1518-11-04 00:46] wakes up\n" +
		"[1518-11-05 00:03] Guard #99 begins shift\n" +
		"[1518-11-05 00:45] falls asleep\n" +
		"[1518-11-05 00:55] wakes up\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "240" {
		t.Fatalf("got %q, want %q", got, "240")
	}
}

func TestAllRegisters2018Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 4, 2)")
	}

	sample := "" +
		"[1518-11-01 00:00] Guard #10 begins shift\n" +
		"[1518-11-01 00:05] falls asleep\n" +
		"[1518-11-01 00:25] wakes up\n" +
		"[1518-11-01 00:30] falls asleep\n" +
		"[1518-11-01 00:55] wakes up\n" +
		"[1518-11-01 23:58] Guard #99 begins shift\n" +
		"[1518-11-02 00:40] falls asleep\n" +
		"[1518-11-02 00:50] wakes up\n" +
		"[1518-11-03 00:05] Guard #10 begins shift\n" +
		"[1518-11-03 00:24] falls asleep\n" +
		"[1518-11-03 00:29] wakes up\n" +
		"[1518-11-04 00:02] Guard #99 begins shift\n" +
		"[1518-11-04 00:36] falls asleep\n" +
		"[1518-11-04 00:46] wakes up\n" +
		"[1518-11-05 00:03] Guard #99 begins shift\n" +
		"[1518-11-05 00:45] falls asleep\n" +
		"[1518-11-05 00:55] wakes up\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4455" {
		t.Fatalf("got %q, want %q", got, "4455")
	}
}

func TestAllRegisters2018Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 5, 1)")
	}

	got, err := fn(context.Background(), "dabAcCaCBAcCcaDA\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2018Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 5, 2)")
	}

	got, err := fn(context.Background(), "dabAcCaCBAcCcaDA\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2018Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 6, 1)")
	}

	sample := "1, 1\n1, 6\n8, 3\n3, 4\n5, 5\n8, 9\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "17" {
		t.Fatalf("got %q, want %q", got, "17")
	}
}

func TestAllRegisters2018Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 6, 2)")
	}

	got, err := fn(context.Background(), "0, 0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "199980001" {
		t.Fatalf("got %q, want %q", got, "199980001")
	}
}

func TestAllRegisters2018Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 7, 1)")
	}

	sample := "Step C must be finished before step A can begin.\n" +
		"Step C must be finished before step F can begin.\n" +
		"Step A must be finished before step B can begin.\n" +
		"Step A must be finished before step D can begin.\n" +
		"Step B must be finished before step E can begin.\n" +
		"Step D must be finished before step E can begin.\n" +
		"Step F must be finished before step E can begin.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "CABDFE" {
		t.Fatalf("got %q, want %q", got, "CABDFE")
	}
}

func TestAllRegisters2018Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 7, 2)")
	}

	sample := "Step C must be finished before step A can begin.\n" +
		"Step C must be finished before step F can begin.\n" +
		"Step A must be finished before step B can begin.\n" +
		"Step A must be finished before step D can begin.\n" +
		"Step B must be finished before step E can begin.\n" +
		"Step D must be finished before step E can begin.\n" +
		"Step F must be finished before step E can begin.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "253" {
		t.Fatalf("got %q, want %q", got, "253")
	}
}

func TestAllRegisters2018Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 8, 1)")
	}

	got, err := fn(context.Background(), "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "138" {
		t.Fatalf("got %q, want %q", got, "138")
	}
}

func TestAllRegisters2018Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 8, 2)")
	}

	got, err := fn(context.Background(), "2 3 0 3 10 11 12 1 1 0 1 99 2 1 1 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "66" {
		t.Fatalf("got %q, want %q", got, "66")
	}
}

func TestAllRegisters2018Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 9, 1)")
	}

	got, err := fn(context.Background(), "10 players; last marble is worth 1618 points\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8317" {
		t.Fatalf("got %q, want %q", got, "8317")
	}
}

func TestAllRegisters2018Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 9, 2)")
	}

	got, err := fn(context.Background(), "9 players; last marble is worth 25 points\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "22563" {
		t.Fatalf("got %q, want %q", got, "22563")
	}
}

func TestAllRegisters2018Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 10, 1)")
	}

	sample := "" +
		"position=< 9,  1> velocity=< 0,  2>\n" +
		"position=< 7,  0> velocity=<-1,  0>\n" +
		"position=< 3, -2> velocity=<-1,  1>\n" +
		"position=< 6, 10> velocity=<-2, -1>\n" +
		"position=< 2, -4> velocity=< 2,  2>\n" +
		"position=<-6, 10> velocity=< 2, -2>\n" +
		"position=< 1,  8> velocity=< 1, -1>\n" +
		"position=< 1,  7> velocity=< 1,  0>\n" +
		"position=<-3, 11> velocity=< 1, -2>\n" +
		"position=< 7,  6> velocity=<-1, -1>\n" +
		"position=<-2,  3> velocity=< 1,  0>\n" +
		"position=<-4,  3> velocity=< 2,  0>\n" +
		"position=<10, -3> velocity=<-1,  1>\n" +
		"position=< 5, 11> velocity=< 1, -2>\n" +
		"position=< 4,  7> velocity=< 0, -1>\n" +
		"position=< 8, -2> velocity=< 0,  1>\n" +
		"position=<15,  0> velocity=<-2,  0>\n" +
		"position=< 1,  6> velocity=< 1,  0>\n" +
		"position=< 8,  9> velocity=< 0, -1>\n" +
		"position=< 3,  3> velocity=<-1,  1>\n" +
		"position=< 0,  5> velocity=< 0, -1>\n" +
		"position=<-2,  2> velocity=< 2,  0>\n" +
		"position=< 5, -2> velocity=< 1,  2>\n" +
		"position=< 1,  4> velocity=< 2,  1>\n" +
		"position=<-2,  7> velocity=< 2, -2>\n" +
		"position=< 3,  6> velocity=<-1, -1>\n" +
		"position=< 5,  0> velocity=< 1,  0>\n" +
		"position=<-6,  0> velocity=< 2,  0>\n" +
		"position=< 5,  9> velocity=< 1, -2>\n" +
		"position=<14,  7> velocity=<-2,  0>\n" +
		"position=<-3,  6> velocity=< 2, -1>\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "HI" {
		t.Fatalf("got %q, want %q", got, "HI")
	}
}

func TestAllRegisters2018Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 10, 2)")
	}

	sample := "" +
		"position=< 9,  1> velocity=< 0,  2>\n" +
		"position=< 7,  0> velocity=<-1,  0>\n" +
		"position=< 3, -2> velocity=<-1,  1>\n" +
		"position=< 6, 10> velocity=<-2, -1>\n" +
		"position=< 2, -4> velocity=< 2,  2>\n" +
		"position=<-6, 10> velocity=< 2, -2>\n" +
		"position=< 1,  8> velocity=< 1, -1>\n" +
		"position=< 1,  7> velocity=< 1,  0>\n" +
		"position=<-3, 11> velocity=< 1, -2>\n" +
		"position=< 7,  6> velocity=<-1, -1>\n" +
		"position=<-2,  3> velocity=< 1,  0>\n" +
		"position=<-4,  3> velocity=< 2,  0>\n" +
		"position=<10, -3> velocity=<-1,  1>\n" +
		"position=< 5, 11> velocity=< 1, -2>\n" +
		"position=< 4,  7> velocity=< 0, -1>\n" +
		"position=< 8, -2> velocity=< 0,  1>\n" +
		"position=<15,  0> velocity=<-2,  0>\n" +
		"position=< 1,  6> velocity=< 1,  0>\n" +
		"position=< 8,  9> velocity=< 0, -1>\n" +
		"position=< 3,  3> velocity=<-1,  1>\n" +
		"position=< 0,  5> velocity=< 0, -1>\n" +
		"position=<-2,  2> velocity=< 2,  0>\n" +
		"position=< 5, -2> velocity=< 1,  2>\n" +
		"position=< 1,  4> velocity=< 2,  1>\n" +
		"position=<-2,  7> velocity=< 2, -2>\n" +
		"position=< 3,  6> velocity=<-1, -1>\n" +
		"position=< 5,  0> velocity=< 1,  0>\n" +
		"position=<-6,  0> velocity=< 2,  0>\n" +
		"position=< 5,  9> velocity=< 1, -2>\n" +
		"position=<14,  7> velocity=<-2,  0>\n" +
		"position=<-3,  6> velocity=< 2, -1>\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2018Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 11, 1)")
	}

	got, err := fn(context.Background(), "18\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33,45" {
		t.Fatalf("got %q, want %q", got, "33,45")
	}
}

func TestAllRegisters2018Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 11, 2)")
	}

	got, err := fn(context.Background(), "18\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "90,269,16" {
		t.Fatalf("got %q, want %q", got, "90,269,16")
	}
}

func TestAllRegisters2018Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 12, 1)")
	}

	sample := "" +
		"initial state: #..#.#..##......###...###\n\n" +
		"...## => #\n" +
		"..#.. => #\n" +
		".#... => #\n" +
		".#.#. => #\n" +
		".#.## => #\n" +
		".##.. => #\n" +
		".#### => #\n" +
		"#.#.# => #\n" +
		"#.### => #\n" +
		"##.#. => #\n" +
		"##.## => #\n" +
		"###.. => #\n" +
		"###.# => #\n" +
		"####. => #\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "325" {
		t.Fatalf("got %q, want %q", got, "325")
	}
}

func TestAllRegisters2018Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 12, 2)")
	}

	sample := "" +
		"initial state: #..#.#..##......###...###\n\n" +
		"...## => #\n" +
		"..#.. => #\n" +
		".#... => #\n" +
		".#.#. => #\n" +
		".#.## => #\n" +
		".##.. => #\n" +
		".#### => #\n" +
		"#.#.# => #\n" +
		"#.### => #\n" +
		"##.#. => #\n" +
		"##.## => #\n" +
		"###.. => #\n" +
		"###.# => #\n" +
		"####. => #\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "999999999374" {
		t.Fatalf("got %q, want %q", got, "999999999374")
	}
}

func TestAllRegisters2018Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 13, 1)")
	}

	sample := "" +
		"/->-\\        \n" +
		"|   |  /----\\\n" +
		"| /-+--+-\\  |\n" +
		"| | |  | v  |\n" +
		"\\-+-/  \\-+--/\n" +
		"  \\------/   \n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7,3" {
		t.Fatalf("got %q, want %q", got, "7,3")
	}
}

func TestAllRegisters2018Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 13, 2)")
	}

	sample := "" +
		"/>-<\\  \n" +
		"|   |  \n" +
		"| /<+-\\\n" +
		"| | | v\n" +
		"\\>+</ |\n" +
		"  |   ^\n" +
		"  \\<->/\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6,4" {
		t.Fatalf("got %q, want %q", got, "6,4")
	}
}

func TestAllRegisters2018Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 14, 1)")
	}

	got, err := fn(context.Background(), "9")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5158916779" {
		t.Fatalf("got %q, want %q", got, "5158916779")
	}
}

func TestAllRegisters2018Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 14, 2)")
	}

	got, err := fn(context.Background(), "51589")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2018Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 15, 1)")
	}

	sample := "" +
		"#######\n" +
		"#.G...#\n" +
		"#...EG#\n" +
		"#.#.#G#\n" +
		"#..G#E#\n" +
		"#.....#\n" +
		"#######\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "27730" {
		t.Fatalf("got %q, want %q", got, "27730")
	}
}

func TestAllRegisters2018Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 15, 2)")
	}

	sample := "" +
		"#######\n" +
		"#.G...#\n" +
		"#...EG#\n" +
		"#.#.#G#\n" +
		"#..G#E#\n" +
		"#.....#\n" +
		"#######\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4988" {
		t.Fatalf("got %q, want %q", got, "4988")
	}
}

func TestAllRegisters2018Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 16, 1)")
	}

	sample := "" +
		"Before: [3, 2, 1, 1]\n" +
		"9 2 1 2\n" +
		"After:  [3, 2, 2, 1]\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2018Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 16, 2)")
	}

	sample := "" +
		"Before: [3, 5, 7, 0]\n0 1 2 3\nAfter:  [3, 5, 7, 12]\n\n" +
		"Before: [1, 3, 7, 0]\n1 2 5 3\nAfter:  [1, 3, 7, 12]\n\n" +
		"Before: [3, 5, 7, 0]\n2 1 2 3\nAfter:  [3, 5, 7, 35]\n\n" +
		"Before: [1, 3, 6, 0]\n3 2 5 3\nAfter:  [1, 3, 6, 30]\n\n" +
		"Before: [3, 5, 6, 0]\n4 1 2 3\nAfter:  [3, 5, 6, 4]\n\n" +
		"Before: [1, 3, 6, 0]\n5 2 5 3\nAfter:  [1, 3, 6, 4]\n\n" +
		"Before: [3, 5, 6, 0]\n6 1 0 3\nAfter:  [3, 5, 6, 7]\n\n" +
		"Before: [1, 3, 6, 0]\n7 2 5 3\nAfter:  [1, 3, 6, 7]\n\n" +
		"Before: [1, 3, 6, 0]\n8 2 5 3\nAfter:  [1, 3, 6, 6]\n\n" +
		"Before: [1, 2, 3, 4]\n9 99 7 0\nAfter:  [99, 2, 3, 4]\n\n" +
		"Before: [0, 0, 0, 0]\n10 5 0 3\nAfter:  [0, 0, 0, 1]\n\n" +
		"Before: [5, 0, 0, 0]\n11 0 4 3\nAfter:  [5, 0, 0, 1]\n\n" +
		"Before: [6, 3, 0, 0]\n12 0 1 3\nAfter:  [6, 3, 0, 1]\n\n" +
		"Before: [5, 0, 0, 0]\n13 5 0 3\nAfter:  [5, 0, 0, 1]\n\n" +
		"Before: [4, 0, 0, 0]\n14 0 4 3\nAfter:  [4, 0, 0, 1]\n\n" +
		"Before: [6, 6, 0, 0]\n15 0 1 3\nAfter:  [6, 6, 0, 1]\n\n\n" +
		"9 5 0 0\n" +
		"1 0 3 1\n" +
		"2 0 1 0\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestAllRegisters2018Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 17, 1)")
	}

	sample := "" +
		"x=495, y=2..7\n" +
		"y=7, x=495..501\n" +
		"x=501, y=3..7\n" +
		"x=498, y=2..4\n" +
		"x=506, y=1..2\n" +
		"x=498, y=10..13\n" +
		"x=504, y=10..13\n" +
		"y=13, x=498..504\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "57" {
		t.Fatalf("got %q, want %q", got, "57")
	}
}

func TestAllRegisters2018Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 17, 2)")
	}

	sample := "" +
		"x=495, y=2..7\n" +
		"y=7, x=495..501\n" +
		"x=501, y=3..7\n" +
		"x=498, y=2..4\n" +
		"x=506, y=1..2\n" +
		"x=498, y=10..13\n" +
		"x=504, y=10..13\n" +
		"y=13, x=498..504\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "29" {
		t.Fatalf("got %q, want %q", got, "29")
	}
}

func TestAllRegisters2018Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 18, 1)")
	}

	sample := "" +
		".#.#...|#.\n" +
		".....#|##|\n" +
		".|..|...#.\n" +
		"..|#.....#\n" +
		"#.#|||#|#|\n" +
		"...#.||...\n" +
		".|....|...\n" +
		"||...#|.#|\n" +
		"|.||||..|.\n" +
		"...#.|..|.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1147" {
		t.Fatalf("got %q, want %q", got, "1147")
	}
}

func TestAllRegisters2018Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 18, 2)")
	}

	cyclic := "" +
		"#.|#|#.|##\n" +
		".....#.#..\n" +
		"..|.#||..|\n" +
		"||..#|##|#\n" +
		"#.|.#...##\n" +
		"..####.|||\n" +
		"|#.#||#|||\n" +
		"#.|||..||.\n" +
		"#|.#|.####\n" +
		"|.|.|#||..\n"

	gotCyclic, err := fn(context.Background(), cyclic)
	if err != nil {
		t.Fatalf("unexpected error on cyclic input: %v", err)
	}
	if gotCyclic != "64" {
		t.Fatalf("cyclic got %q, want %q", gotCyclic, "64")
	}

	sample := "" +
		".#.#...|#.\n" +
		".....#|##|\n" +
		".|..|...#.\n" +
		"..|#.....#\n" +
		"#.#|||#|#|\n" +
		"...#.||...\n" +
		".|....|...\n" +
		"||...#|.#|\n" +
		"|.||||..|.\n" +
		"...#.|..|.\n"

	gotSample, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error on sample input: %v", err)
	}
	if gotSample != "0" {
		t.Fatalf("sample got %q, want %q", gotSample, "0")
	}
}

func TestAllRegisters2018Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 19, 1)")
	}

	sample := "" +
		"#ip 0\n" +
		"seti 5 0 1\n" +
		"seti 6 0 2\n" +
		"addi 0 1 0\n" +
		"addr 1 2 3\n" +
		"setr 1 0 0\n" +
		"seti 8 0 4\n" +
		"seti 9 0 5\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2018Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 19, 2)")
	}

	sample := "" +
		"#ip 0\n" +
		"seti 5 0 1\n" +
		"seti 6 0 2\n" +
		"addi 0 1 0\n" +
		"addr 1 2 3\n" +
		"setr 1 0 0\n" +
		"seti 8 0 4\n" +
		"seti 9 0 5\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}

	r0Sensitive := "#ip 5\naddr 5 0 5\nseti 3 0 5\nseti 99 0 0\nseti 10 0 5\nseti 42 0 0\n"
	gotSensitive, err := fn(context.Background(), r0Sensitive)
	if err != nil {
		t.Fatalf("unexpected error on r0-sensitive program: %v", err)
	}
	if gotSensitive != "99" {
		t.Fatalf("got %q, want %q", gotSensitive, "99")
	}
}

func TestAllRegisters2018Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 20, 1)")
	}

	got, err := fn(context.Background(), "^ENWWW(NEEE|SSE(EE|N))$")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2018Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 20, 2)")
	}

	got, err := fn(context.Background(), "^"+strings.Repeat("E", 1002)+"$")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2018Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 21, 1)")
	}

	sample := "#ip 5\nseti 42 0 1\neqrr 1 0 2\naddr 2 5 5\nseti 0 0 5\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestAllRegisters2018Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 21, 2)")
	}

	sample := "#ip 5\nseti 42 0 1\neqrr 1 0 2\naddr 2 5 5\naddi 5 1 5\nseti 99 0 5\nseti 99 0 1\neqrr 1 0 2\naddr 2 5 5\naddi 5 1 5\nseti 99 0 5\nseti 9 0 5\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "99" {
		t.Fatalf("got %q, want %q", got, "99")
	}
}

func TestAllRegisters2018Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 22, 1)")
	}

	got, err := fn(context.Background(), "depth: 510\ntarget: 10,10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "114" {
		t.Fatalf("got %q, want %q", got, "114")
	}
}

func TestAllRegisters2018Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 22, 2)")
	}

	got, err := fn(context.Background(), "depth: 510\ntarget: 10,10\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

func TestAllRegisters2018Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 23, 1)")
	}

	sample := "" +
		"pos=<0,0,0>, r=4\n" +
		"pos=<1,0,0>, r=1\n" +
		"pos=<4,0,0>, r=3\n" +
		"pos=<0,2,0>, r=1\n" +
		"pos=<0,5,0>, r=3\n" +
		"pos=<0,0,3>, r=1\n" +
		"pos=<1,1,1>, r=1\n" +
		"pos=<1,1,2>, r=1\n" +
		"pos=<1,3,1>, r=1\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2018Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 23, 2)")
	}

	sample := "" +
		"pos=<10,12,12>, r=2\n" +
		"pos=<12,14,12>, r=2\n" +
		"pos=<16,12,12>, r=4\n" +
		"pos=<14,14,14>, r=6\n" +
		"pos=<50,50,50>, r=200\n" +
		"pos=<10,10,10>, r=5\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "36" {
		t.Fatalf("got %q, want %q", got, "36")
	}
}

func TestAllRegisters2018Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 24, 1)")
	}

	sample := "" +
		"Immune System:\n" +
		"17 units each with 5390 hit points (weak to radiation, bludgeoning) with an attack that does 4507 fire damage at initiative 2\n" +
		"989 units each with 1274 hit points (immune to fire; weak to bludgeoning, slashing) with an attack that does 25 slashing damage at initiative 3\n" +
		"\n" +
		"Infection:\n" +
		"801 units each with 4706 hit points (weak to radiation) with an attack that does 116 bludgeoning damage at initiative 1\n" +
		"4485 units each with 2961 hit points (immune to radiation; weak to fire, cold) with an attack that does 12 slashing damage at initiative 4\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5216" {
		t.Fatalf("got %q, want %q", got, "5216")
	}
}

func TestAllRegisters2018Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 24, 2)")
	}

	sample := "" +
		"Immune System:\n" +
		"17 units each with 5390 hit points (weak to radiation, bludgeoning) with an attack that does 4507 fire damage at initiative 2\n" +
		"989 units each with 1274 hit points (immune to fire; weak to bludgeoning, slashing) with an attack that does 25 slashing damage at initiative 3\n" +
		"\n" +
		"Infection:\n" +
		"801 units each with 4706 hit points (weak to radiation) with an attack that does 116 bludgeoning damage at initiative 1\n" +
		"4485 units each with 2961 hit points (immune to radiation; weak to fire, cold) with an attack that does 12 slashing damage at initiative 4\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "51" {
		t.Fatalf("got %q, want %q", got, "51")
	}
}

func TestAllRegisters2018Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2018, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2018, 25, 1)")
	}

	sample := "" +
		" 0,0,0,0\n" +
		" 3,0,0,0\n" +
		" 0,3,0,0\n" +
		" 0,0,3,0\n" +
		" 0,0,0,3\n" +
		" 0,0,0,6\n" +
		" 9,0,0,0\n" +
		"12,0,0,0\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2019Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 1, 1)")
	}

	got, err := fn(context.Background(), "12\n14\n1969\n100756\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "34241" {
		t.Fatalf("got %q, want %q", got, "34241")
	}
}

func TestAllRegisters2019Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 1, 2)")
	}

	got, err := fn(context.Background(), "14\n1969\n100756\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "51314" {
		t.Fatalf("got %q, want %q", got, "51314")
	}
}

func TestAllRegisters2019Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 2, 1)")
	}

	got, err := fn(context.Background(), "1,99,99,3,2,3,11,0,99,30,40,50,70\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3600" {
		t.Fatalf("got %q, want %q", got, "3600")
	}
}

func TestAllRegisters2019Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 2, 2)")
	}

	got, err := fn(context.Background(), "1,0,0,19,2,1,17,19,1,19,2,19,1,19,18,0,99,1000000,7690718,0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1202" {
		t.Fatalf("got %q, want %q", got, "1202")
	}
}

func TestAllRegisters2019Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 3, 1)")
	}

	got, err := fn(context.Background(), "R8,U5,L5,D3\nU7,R6,D4,L4\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2019Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 3, 2)")
	}

	got, err := fn(context.Background(), "R8,U5,L5,D3\nU7,R6,D4,L4\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "30" {
		t.Fatalf("got %q, want %q", got, "30")
	}
}

func TestAllRegisters2019Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 4, 1)")
	}

	got, err := fn(context.Background(), "111110-111122\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2019Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 4, 2)")
	}

	got, err := fn(context.Background(), "111110-111122\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2019Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 5, 1)")
	}

	got, err := fn(context.Background(), "3,21,1002,21,1,21,104,0,4,22,1001,21,41,21,4,21,99,0,0,0,0,0,0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestAllRegisters2019Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 5, 2)")
	}

	got, err := fn(context.Background(), "3,21,1008,21,8,20,1005,20,22,107,8,21,20,1006,20,31,1106,0,36,98,0,0,1002,21,125,20,4,20,1105,1,46,104,999,1105,1,46,1101,1000,1,20,4,20,1105,1,46,98,99\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "999" {
		t.Fatalf("got %q, want %q", got, "999")
	}
}

func TestAllRegisters2019Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 6, 1)")
	}

	got, err := fn(context.Background(), "COM)B\nB)C\nC)D\nD)E\nE)F\nB)G\nG)H\nD)I\nE)J\nJ)K\nK)L\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestAllRegisters2019Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 6, 2)")
	}

	got, err := fn(context.Background(), "COM)B\nB)C\nC)D\nD)E\nE)F\nB)G\nG)H\nD)I\nE)J\nJ)K\nK)L\nK)YOU\nI)SAN\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2019Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 7, 1)")
	}

	got, err := fn(context.Background(), "3,15,3,16,1002,16,10,16,1,16,15,15,4,15,99,0,0\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "43210" {
		t.Fatalf("got %q, want %q", got, "43210")
	}
}

func TestAllRegisters2019Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 7, 2)")
	}

	got, err := fn(context.Background(), "3,26,1001,26,-4,26,3,27,1002,27,2,27,1,27,26,27,4,27,1001,28,-1,28,1005,28,6,99,0,0,5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "139629729" {
		t.Fatalf("got %q, want %q", got, "139629729")
	}
}

func TestAllRegisters2019Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 8, 1)")
	}

	layer1 := strings.Repeat("0", 10) + strings.Repeat("1", 5) + strings.Repeat("2", 4) + strings.Repeat("3", 131)
	layer2 := strings.Repeat("0", 2) + strings.Repeat("1", 7) + strings.Repeat("2", 6) + strings.Repeat("3", 135)
	got, err := fn(context.Background(), layer1+layer2+"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "42" {
		t.Fatalf("got %q, want %q", got, "42")
	}
}

func TestAllRegisters2019Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 8, 2)")
	}

	// Encodes "HEYUZ" in 25x6 glyphs across two layers (transparent '2' in layer 1 falls through to layer 2).
	rows := []string{
		"#..#.####.#...##..#.####.",
		"#..#.#....#...##..#....#.",
		"####.###...#.#.#..#...#..",
		"#..#.#......#..#..#..#...",
		"#..#.#......#..#..#.#....",
		"#..#.####...#...##..####.",
	}
	flat := make([]byte, 0, 150)
	for _, row := range rows {
		for i := 0; i < len(row); i++ {
			if row[i] == '#' {
				flat = append(flat, '1')
			} else {
				flat = append(flat, '0')
			}
		}
	}
	layer1 := make([]byte, 150)
	layer2 := make([]byte, 150)
	for i, b := range flat {
		if i%2 == 0 {
			layer1[i] = b
			layer2[i] = '0'
		} else {
			layer1[i] = '2'
			layer2[i] = b
		}
	}

	got, err := fn(context.Background(), string(layer1)+string(layer2)+"\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "HEYUZ" {
		t.Fatalf("got %q, want %q", got, "HEYUZ")
	}
}

func TestAllRegisters2019Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 9, 1)")
	}

	got, err := fn(context.Background(), "109,500,203,0,2102,1125899906842624,0,501,4,501,99\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1125899906842624" {
		t.Fatalf("got %q, want %q", got, "1125899906842624")
	}
}

func TestAllRegisters2019Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 9, 2)")
	}

	got, err := fn(context.Background(), "109,500,203,0,2102,1125899906842624,0,501,4,501,99\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2251799813685248" {
		t.Fatalf("got %q, want %q", got, "2251799813685248")
	}
}

func TestAllRegisters2019Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 10, 1)")
	}

	got, err := fn(context.Background(), ".#..#\n.....\n#####\n....#\n...##\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2019Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 10, 2)")
	}

	largeMap := `.#..##.###...#######
##.############..##.
.#.######.########.#
.###.#######.####.#.
#####.##.#.##.###.##
..#####..#.#########
####################
#.####....###.#.#.##
##.#################
#####.##.###..####..
..######..##.#######
####.##.####...##..#
.#####..#.######.###
##...#.##########...
#.##########.#######
.####.#.###.###.#.##
....##.##.###..#####
.#.#.###########.###
#.#.#.#####.####.###
###.##.####.##.#..##
`
	got, err := fn(context.Background(), largeMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "802" {
		t.Fatalf("got %q, want %q", got, "802")
	}
}

func TestAllRegisters2019Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 11, 1)")
	}

	example := "3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,0,104,0,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,3,100,1006,100,63,104,0,104,1,3,100,1005,100,63,104,1,104,0,3,100,1005,100,63,104,1,104,0,99\n"
	got, err := fn(context.Background(), example)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2019Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 11, 2)")
	}

	// Reads initial panel (0,0) into mem[80], halts early if 0, otherwise paints a 6-tall 'L' (height 6, width 4).
	// (0,0)=# -> down to (0,5)=# -> right to (3,5)=# (with (0,1)..(0,4) painted # and (1,5),(2,5) painted #).
	// Check start == 1: 3,80, 1006,80,33
	// Paint (0,0)=1, turn left (0 -> Left), wait: start facing Up.
	// Turn left 2x to face Down:
	// At (0,0): paint 1, turn 0 (Left) -> (-1,0)
	// At (-1,0): paint 0, turn 0 (Down) -> (-1,1)
	// At (-1,1): paint 0, turn 0 (Right) -> (0,1)
	// At (0,1): paint 1, turn 1 (Down) -> (0,2)
	// Wait: after turn 1 at (0,1) facing Right, (dir+1)%4 = Down, moves to (0,2)!
	// At (0,2): paint 1, turn 0 (Right) -> (1,2)
	// At (1,2): paint 0, turn 1 (Down) -> (1,3)
	// At (1,3): paint 0, turn 1 (Left) -> (0,3)
	// At (0,3): paint 1, turn 0 (Down) -> (0,4)
	// At (0,4): paint 1, turn 0 (Right) -> (1,4)
	// At (1,4): paint 0, turn 1 (Down) -> (1,5)
	// At (1,5): paint 1, turn 0 (Right) -> (2,5)
	// At (2,5): paint 1, turn 0 (Up) -> (2,4)
	// Wait, simpler: from (0,5) go straight right via zig-zag or just step carefully:
	// Let's trace carefully:
	// 1. (0,0) dir=0(U): paint 1, turn 0 -> dir=3(L), pos=(-1,0)
	// 2. (-1,0) dir=3(L): paint 0, turn 0 -> dir=2(D), pos=(-1,1)
	// 3. (-1,1) dir=2(D): paint 0, turn 0 -> dir=1(R), pos=(0,1)
	// 4. (0,1) dir=1(R): paint 1, turn 1 -> dir=2(D), pos=(0,2)
	// 5. (0,2) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(1,2)
	// 6. (1,2) dir=1(R): paint 0, turn 1 -> dir=2(D), pos=(1,3)
	// 7. (1,3) dir=2(D): paint 0, turn 1 -> dir=3(L), pos=(0,3)
	// 8. (0,3) dir=3(L): paint 1, turn 0 -> dir=2(D), pos=(0,4)
	// 9. (0,4) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(1,4)
	// 10. (1,4) dir=1(R): paint 0, turn 1 -> dir=2(D), pos=(1,5)
	// 11. (1,5) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(2,5)
	// 12. (2,5) dir=1(R): paint 1, turn 0 -> dir=0(U), pos=(2,4)
	// 13. (2,4) dir=0(U): paint 0, turn 1 -> dir=1(R), pos=(3,4)
	// 14. (3,4) dir=1(R): paint 0, turn 1 -> dir=2(D), pos=(3,5)
	// 15. (3,5) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(4,5)
	// 16. (4,5) dir=1(R): paint 0, turn 0 -> dir=0(U), pos=(4,4)
	//Wait: (0,5) wasn't painted yet! Let's fix step 9-11:
	// 9. (0,4) dir=2(D): paint 1, turn 1 -> dir=3(L), pos=(-1,4)
	// 10. (-1,4) dir=3(L): paint 0, turn 0 -> dir=2(D), pos=(-1,5)
	// 11. (-1,5) dir=2(D): paint 0, turn 0 -> dir=1(R), pos=(0,5)
	// 12. (0,5) dir=1(R): paint 1, turn 0 -> dir=0(U), pos=(0,4) -> wait (0,4) is already 1!
	// 13. (0,4) dir=0(U): paint 1, turn 1 -> dir=1(R), pos=(1,4)
	// 14. (1,4) dir=1(R): paint 0, turn 1 -> dir=2(D), pos=(1,5)
	// 15. (1,5) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(2,5)
	// 16. (2,5) dir=1(R): paint 1, turn 0 -> dir=0(U), pos=(2,4)
	// 17. (2,4) dir=0(U): paint 0, turn 1 -> dir=1(R), pos=(3,4)
	// 18. (3,4) dir=1(R): paint 0, turn 1 -> dir=2(D), pos=(3,5)
	// 19. (3,5) dir=2(D): paint 1, turn 0 -> dir=1(R), pos=(4,5)
	// Halt!
	// White panels: (0,0),(0,1),(0,2),(0,3),(0,4),(0,5),(1,5),(2,5),(3,5) -> exact 4x6 'L'!
	prog := strings.Join([]string{
		"3,90,1006,90,81",
		"104,1,104,0",
		"104,0,104,0",
		"104,0,104,0",
		"104,1,104,1",
		"104,1,104,0",
		"104,0,104,1",
		"104,0,104,1",
		"104,1,104,0",
		"104,1,104,1",
		"104,0,104,0",
		"104,0,104,0",
		"104,1,104,0",
		"104,1,104,1",
		"104,0,104,1",
		"104,1,104,0",
		"104,1,104,0",
		"104,0,104,1",
		"104,0,104,1",
		"104,1,104,0",
		"99",
	}, ",")
	got, err := fn(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "L" {
		t.Fatalf("got %q, want %q", got, "L")
	}
}

func TestAllRegisters2019Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 12, 1)")
	}

	input := "<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=0, y=0, z=0>\n<x=4, y=4, z=4>\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "54" {
		t.Fatalf("got %q, want %q", got, "54")
	}
}

func TestAllRegisters2019Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 12, 2)")
	}

	input := "<x=-1, y=0, z=2>\n<x=2, y=-10, z=-7>\n<x=4, y=-8, z=8>\n<x=3, y=5, z=-1>\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2772" {
		t.Fatalf("got %q, want %q", got, "2772")
	}
}

func TestAllRegisters2019Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 13, 1)")
	}

	program := strings.Join([]string{
		"104,0,104,0,104,1",
		"104,1,104,0,104,2",
		"104,2,104,0,104,2",
		"104,1,104,0,104,0",
		"104,3,104,1,104,2",
		"99",
	}, ",")
	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2019Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 13, 2)")
	}

	program := strings.Join([]string{
		"1,0,0,100",
		"1008,100,4,101",
		"1005,101,12",
		"99",
		"104,2,104,1,104,2",
		"104,1,104,5,104,3",
		"104,2,104,3,104,4",
		"3,102",
		"1008,102,1,101",
		"1005,101,40",
		"99",
		"104,2,104,1,104,0",
		"104,-1,104,0,104,420",
		"99",
	}, ",")
	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "420" {
		t.Fatalf("got %q, want %q", got, "420")
	}
}

func TestAllRegisters2019Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 14, 1)")
	}

	input := strings.Join([]string{
		"10 ORE => 10 A",
		"1 ORE => 1 B",
		"7 A, 1 B => 1 C",
		"7 A, 1 C => 1 D",
		"7 A, 1 D => 1 E",
		"7 A, 1 E => 1 FUEL",
	}, "\n")
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2019Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 14, 2)")
	}

	input := strings.Join([]string{
		"157 ORE => 5 NZVS",
		"165 ORE => 6 DCFZ",
		"44 XJWVT, 5 KHKGT, 1 QDVJ, 29 NZVS, 9 GPVTF, 48 HKGWZ => 1 FUEL",
		"12 HKGWZ, 1 GPVTF, 8 PSHF => 9 QDVJ",
		"179 ORE => 7 PSHF",
		"177 ORE => 5 HKGWZ",
		"7 DCFZ, 7 PSHF => 2 XJWVT",
		"165 ORE => 2 GPVTF",
		"3 DCFZ, 7 NZVS, 5 HKGWZ, 10 PSHF => 8 KHKGT",
	}, "\n")
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "82892753" {
		t.Fatalf("got %q, want %q", got, "82892753")
	}
}

func TestAllRegisters2019Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 15, 1)")
	}

	program := strings.Join([]string{
		"3,43,9,43,2101,0,48,44,1002,43,-1,45,9,45",
		"1,42,44,46,9,46,2101,0,53,47,1002,46,-1,45,9,45",
		"4,47,1006,47,0,1001,46,0,42,1105,1,0",
		"5,0,0,0,0,0,0,-4,4,-1,1",
		"0,0,0,0",
		"0,1,1,0",
		"0,0,2,0",
		"0,0,0,0",
	}, ",")
	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2019Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 15, 2)")
	}

	program := strings.Join([]string{
		"3,43,9,43,2101,0,48,44,1002,43,-1,45,9,45",
		"1,42,44,46,9,46,2101,0,53,47,1002,46,-1,45,9,45",
		"4,47,1006,47,0,1001,46,0,42,1105,1,0",
		"7,0,0,0,0,0,0,-6,6,-1,1",
		"0,0,0,0,0,0",
		"0,1,1,0,0,0",
		"0,1,0,1,1,0",
		"0,1,2,1,0,0",
		"0,0,0,0,0,0",
	}, ",")
	got, err := fn(context.Background(), program)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2019Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 16, 1)")
	}

	got, err := fn(context.Background(), "80871224585914546619083218645595")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24176176" {
		t.Fatalf("got %q, want %q", got, "24176176")
	}
}

func TestAllRegisters2019Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 16, 2)")
	}

	got, err := fn(context.Background(), "03036732577212944063491565474664")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "84462026" {
		t.Fatalf("got %q, want %q", got, "84462026")
	}
}

func TestAllRegisters2019Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 17, 1)")
	}

	view := strings.Join([]string{
		"..#..........",
		"..#..........",
		"#######...###",
		"#.#...#...#.#",
		"#############",
		"..#...#...#..",
		"..#####...^..",
	}, "\n") + "\n\n"

	var parts []string
	for i := 0; i < len(view); i++ {
		parts = append(parts, fmt.Sprintf("104,%d", view[i]))
	}
	parts = append(parts, "99")

	got, err := fn(context.Background(), strings.Join(parts, ","))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "76" {
		t.Fatalf("got %q, want %q", got, "76")
	}
}

func TestAllRegisters2019Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 17, 2)")
	}

	view := strings.Join([]string{
		"^##",
		"..#",
		"..#",
	}, "\n") + "\n\n"

	prompt := "Main:\n"
	loopAddr := 4 + 2*len(view) + 3 + 2*len(prompt)
	onNLAddr := loopAddr + 2 + 4 + 3 + 4 + 4 + 4 + 3 + 3
	haltAddr := onNLAddr + 4 + 4 + 4 + 3 + 4 + 3 + 2
	dataStart := haltAddr + 1

	zeroAddr := int64(dataStart)
	oneAddr := int64(dataStart + 1)
	modeAddr := int64(dataStart + 2)
	chAddr := int64(dataStart + 3)
	isNLAddr := int64(dataStart + 4)
	prevChAddr := int64(dataStart + 5)
	lineLenAddr := int64(dataStart + 6)
	tooLongAddr := int64(dataStart + 7)
	nlCountAddr := int64(dataStart + 8)
	doneAddr := int64(dataStart + 9)
	feedOKAddr := int64(dataStart + 10)

	nums := []int64{1, zeroAddr, oneAddr, modeAddr}
	for i := 0; i < len(view); i++ {
		nums = append(nums, 104, int64(view[i]))
	}
	nums = append(nums, 1005, modeAddr, int64(haltAddr))
	for i := 0; i < len(prompt); i++ {
		nums = append(nums, 104, int64(prompt[i]))
	}
	nums = append(nums,
		3, chAddr,
		1008, chAddr, 10, isNLAddr,
		1005, isNLAddr, int64(onNLAddr),
		1001, chAddr, 0, prevChAddr,
		1001, lineLenAddr, 1, lineLenAddr,
		107, 20, lineLenAddr, tooLongAddr,
		1005, tooLongAddr, int64(haltAddr),
		1105, 1, int64(loopAddr),
		1001, nlCountAddr, 1, nlCountAddr,
		1101, 0, 0, lineLenAddr,
		1008, nlCountAddr, 5, doneAddr,
		1006, doneAddr, int64(loopAddr),
		1008, prevChAddr, 110, feedOKAddr,
		1006, feedOKAddr, int64(haltAddr),
		104, 543210,
		99,
		0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	)

	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = fmt.Sprintf("%d", n)
	}

	got, err := fn(context.Background(), strings.Join(parts, ","))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "543210" {
		t.Fatalf("got %q, want %q", got, "543210")
	}
}

func TestAllRegisters2019Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 18, 1)")
	}

	input := strings.Join([]string{
		"#########",
		"#b.A.@.a#",
		"#########",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2019Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 18, 2)")
	}

	input := strings.Join([]string{
		"#######",
		"#a.#Cd#",
		"##...##",
		"##.@.##",
		"##...##",
		"#cB#Ab#",
		"#######",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2019Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 19, 1)")
	}

	got, err := fn(context.Background(), "3,30,3,31,1007,30,4,32,1007,31,10,33,2,32,33,34,4,34,99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestAllRegisters2019Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 19, 2)")
	}

	got, err := fn(context.Background(), "3,50,3,51,1002,51,1,52,1002,50,1,53,7,53,52,54,1008,54,0,54,1002,50,1,55,1002,51,2,56,7,56,55,57,1008,57,0,57,2,54,57,58,4,58,99")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2970198" {
		t.Fatalf("got %q, want %q", got, "2970198")
	}
}

func TestAllRegisters2019Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 20, 1)")
	}

	input := strings.Join([]string{
		"         A           ",
		"         A           ",
		"  #######.#########  ",
		"  #######.........#  ",
		"  #######.#######.#  ",
		"  #######.#######.#  ",
		"  #######.#######.#  ",
		"  #####  B    ###.#  ",
		"BC...##  C    ###.#  ",
		"  ##.##       ###.#  ",
		"  ##...DE  F  ###.#  ",
		"  #####    G  ###.#  ",
		"  #########.#####.#  ",
		"DE..#######...###.#  ",
		"  #.#########.###.#  ",
		"FG..#########.....#  ",
		"  ###########.#####  ",
		"             Z       ",
		"             Z       ",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestAllRegisters2019Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 20, 2)")
	}

	input := strings.Join([]string{
		"             Z L X W       C                 ",
		"             Z P Q B       K                 ",
		"  ###########.#.#.#.#######.###############  ",
		"  #...#.......#.#.......#.#.......#.#.#...#  ",
		"  ###.#.#.#.#.#.#.#.###.#.#.#######.#.#.###  ",
		"  #.#...#.#.#...#.#.#...#...#...#.#.......#  ",
		"  #.###.#######.###.###.#.###.###.#.#######  ",
		"  #...#.......#.#...#...#.............#...#  ",
		"  #.#########.#######.#.#######.#######.###  ",
		"  #...#.#    F       R I       Z    #.#.#.#  ",
		"  #.###.#    D       E C       H    #.#.#.#  ",
		"  #.#...#                           #...#.#  ",
		"  #.###.#                           #.###.#  ",
		"  #.#....OA                       WB..#.#..ZH",
		"  #.###.#                           #.#.#.#  ",
		"CJ......#                           #.....#  ",
		"  #######                           #######  ",
		"  #.#....CK                         #......IC",
		"  #.###.#                           #.###.#  ",
		"  #.....#                           #...#.#  ",
		"  ###.###                           #.#.#.#  ",
		"XF....#.#                         RF..#.#.#  ",
		"  #####.#                           #######  ",
		"  #......CJ                       NM..#...#  ",
		"  ###.#.#                           #.###.#  ",
		"RE....#.#                           #......RF",
		"  ###.###        X   X       L      #.#.#.#  ",
		"  #.....#        F   Q       P      #.#.#.#  ",
		"  ###.###########.###.#######.#########.###  ",
		"  #.....#...#.....#.......#...#.....#.#...#  ",
		"  #####.#.###.#######.#######.###.###.#.#.#  ",
		"  #.......#.......#.#.#.#.#...#...#...#.#.#  ",
		"  #####.###.#####.#.#.#.#.###.###.#.###.###  ",
		"  #.......#.....#.#...#...............#...#  ",
		"  #############.#.#.###.###################  ",
		"               A O F   N                     ",
		"               A A D   M                     ",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "396" {
		t.Fatalf("got %q, want %q", got, "396")
	}
}

func TestAllRegisters2019Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 21, 1)")
	}

	prompt := "Input instructions:\n"
	expected := strings.Join([]string{
		"NOT A J",
		"NOT B T",
		"OR T J",
		"NOT C T",
		"OR T J",
		"AND D J",
		"WALK",
		"",
	}, "\n")

	mem := []int64{1105, 1, 5, 0, 0}
	for i := 0; i < len(prompt); i++ {
		mem = append(mem, 104, int64(prompt[i]))
	}
	var failFixups []int
	for i := 0; i < len(expected); i++ {
		mem = append(mem,
			3, 3,
			1008, 3, int64(expected[i]), 4,
			1006, 4, 0,
		)
		failFixups = append(failFixups, len(mem)-1)
	}
	walking := "Walking...\n\n"
	for i := 0; i < len(walking); i++ {
		mem = append(mem, 104, int64(walking[i]))
	}
	mem = append(mem, 104, 19357507, 99)

	failTarget := int64(len(mem))
	for _, idx := range failFixups {
		mem[idx] = failTarget
	}
	mem = append(mem, 104, 'F', 104, '\n', 99)

	parts := make([]string, len(mem))
	for i, v := range mem {
		parts[i] = fmt.Sprintf("%d", v)
	}

	got, err := fn(context.Background(), strings.Join(parts, ","))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19357507" {
		t.Fatalf("got %q, want %q", got, "19357507")
	}
}

func TestAllRegisters2019Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 21, 2)")
	}

	prompt := "Input instructions:\n"
	expected := strings.Join([]string{
		"OR A J",
		"AND B J",
		"AND C J",
		"NOT J J",
		"AND D J",
		"OR E T",
		"OR H T",
		"AND T J",
		"RUN",
		"",
	}, "\n")

	mem := []int64{1105, 1, 5, 0, 0}
	for i := 0; i < len(prompt); i++ {
		mem = append(mem, 104, int64(prompt[i]))
	}
	var failFixups []int
	for i := 0; i < len(expected); i++ {
		mem = append(mem,
			3, 3,
			1008, 3, int64(expected[i]), 4,
			1006, 4, 0,
		)
		failFixups = append(failFixups, len(mem)-1)
	}
	running := "Running...\n\n"
	for i := 0; i < len(running); i++ {
		mem = append(mem, 104, int64(running[i]))
	}
	mem = append(mem, 104, 1141901823, 99)

	failTarget := int64(len(mem))
	for _, idx := range failFixups {
		mem[idx] = failTarget
	}
	mem = append(mem, 104, 'F', 104, '\n', 99)

	parts := make([]string, len(mem))
	for i, v := range mem {
		parts[i] = fmt.Sprintf("%d", v)
	}

	got, err := fn(context.Background(), strings.Join(parts, ","))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1141901823" {
		t.Fatalf("got %q, want %q", got, "1141901823")
	}
}

func TestAllRegisters2019Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 22, 1)")
	}

	got, err := fn(context.Background(), "deal into new stack\ncut 3\ndeal with increment 7\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5853" {
		t.Fatalf("got %q, want %q", got, "5853")
	}
}

func TestAllRegisters2019Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 22, 2)")
	}

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "cut 1",
			input: "cut 1\n",
			want:  "101741582078681",
		},
		{
			name:  "deal into new stack",
			input: "deal into new stack\n",
			want:  "119315717512026",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAllRegisters2019Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 23, 1)")
	}

	// Computer 0 sends (1, 7, 13); computer 1 polls -1 until receiving (7, 13)
	// and sends (255, 7, 20); all other computers halt.
	prog := strings.Join([]string{
		"3,100",
		"1008,100,0,101",
		"1005,101,20",
		"1008,100,1,101",
		"1005,101,30",
		"99",
		"0,0,0",
		"104,1,104,7,104,13,99",
		"0,0,0",
		"3,102,1008,102,-1,101,1005,101,30,3,103,1,102,103,104,104,255,4,102,4,104,99",
	}, ",")

	got, err := fn(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20" {
		t.Fatalf("got %q, want %q", got, "20")
	}
}

func TestAllRegisters2019Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 23, 2)")
	}

	// Computer 0 sends (255, 42, 777) and polls input while all others halt;
	// NAT delivers 777 twice in a row on consecutive idle rounds.
	prog := "3,100,1005,100,16,104,255,104,42,104,777,3,101,1105,1,11,99"

	got, err := fn(context.Background(), prog)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "777" {
		t.Fatalf("got %q, want %q", got, "777")
	}
}

func TestAllRegisters2019Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 24, 1)")
	}

	input := "....#\n#..#.\n#..##\n..#..\n#....\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2129920" {
		t.Fatalf("got %q, want %q", got, "2129920")
	}
}

func TestAllRegisters2019Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 24, 2)")
	}

	input := "....#\n#..#.\n#..##\n..#..\n#....\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1922" {
		t.Fatalf("got %q, want %q", got, "1922")
	}
}

func TestAllRegisters2019Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2019, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2019, 25, 1)")
	}

	// Minimal Intcode Cryostasis machine:
	// - Boots in Security Checkpoint (door: north, item: key).
	// - "take..." sets hasKey=1; "drop..." sets hasKey=0.
	// - "north..." while hasKey==1 ejects back (too heavy); while hasKey==0 wins with 1234567.
	var mem []int64
	labels := map[string]int64{}
	type fixup struct {
		pos   int
		label string
	}
	var fixups []fixup
	emit := func(vals ...int64) { mem = append(mem, vals...) }
	emitRef := func(lbl string) {
		fixups = append(fixups, fixup{pos: len(mem), label: lbl})
		mem = append(mem, 0)
	}
	label := func(lbl string) { labels[lbl] = int64(len(mem)) }
	emitStr := func(lbl, s string) {
		label(lbl)
		for i := 0; i < len(s); i++ {
			mem = append(mem, int64(s[i]))
		}
		mem = append(mem, 0)
	}
	printAndJump := func(strLbl, nextLbl string) {
		emit(1101)
		emitRef(strLbl)
		emit(0)
		emitRef("print_ptr")
		emit(1101)
		emitRef(nextLbl)
		emit(0)
		emitRef("print_ret")
		emit(1105, 1)
		emitRef("print_sub")
	}

	// Boot
	emit(1105, 1)
	emitRef("boot")

	// Print subroutine
	label("print_sub")
	emit(1)
	label("print_ptr")
	emit(0)
	emitRef("zero")
	emitRef("ch")
	emit(1006)
	emitRef("ch")
	emitRef("print_done")
	emit(4)
	emitRef("ch")
	emit(1001)
	emitRef("print_ptr")
	emit(1)
	emitRef("print_ptr")
	emit(1105, 1)
	emitRef("print_sub")
	label("print_done")
	emit(1105, 1)
	label("print_ret")
	emit(0)

	label("boot")
	printAndJump("str_boot", "prompt")

	label("prompt")
	emit(3)
	emitRef("first_ch")
	label("drain_nl")
	emit(3)
	emitRef("ch")
	emit(1008)
	emitRef("ch")
	emit(10)
	emitRef("tmp")
	emit(1006)
	emitRef("tmp")
	emitRef("drain_nl")

	// Dispatch on first character: 't'=116, 'd'=100, 'n'=110
	emit(1008)
	emitRef("first_ch")
	emit(116)
	emitRef("tmp")
	emit(1005)
	emitRef("tmp")
	emitRef("do_take")

	emit(1008)
	emitRef("first_ch")
	emit(100)
	emitRef("tmp")
	emit(1005)
	emitRef("tmp")
	emitRef("do_drop")

	emit(1008)
	emitRef("first_ch")
	emit(110)
	emitRef("tmp")
	emit(1005)
	emitRef("tmp")
	emitRef("do_north")

	emit(1105, 1)
	emitRef("prompt")

	label("do_take")
	emit(1101, 1, 0)
	emitRef("has_key")
	printAndJump("str_take", "prompt")

	label("do_drop")
	emit(1101, 0, 0)
	emitRef("has_key")
	printAndJump("str_drop", "prompt")

	label("do_north")
	emit(1005)
	emitRef("has_key")
	emitRef("eject")
	printAndJump("str_win", "halt")

	label("eject")
	printAndJump("str_eject", "prompt")

	label("halt")
	emit(99)

	label("zero")
	emit(0)
	label("has_key")
	emit(0)
	label("ch")
	emit(0)
	label("first_ch")
	emit(0)
	label("tmp")
	emit(0)

	emitStr("str_boot", "== Security Checkpoint ==\nDoors here lead:\n- north\n\nItems here:\n- key\n\nCommand?\n")
	emitStr("str_take", "You take the key.\n\nCommand?\n")
	emitStr("str_drop", "You drop the key.\n\nCommand?\n")
	emitStr("str_eject", "== Pressure-Sensitive Floor ==\nAlert! Droids on this ship are lighter than the detected value!\n\n== Security Checkpoint ==\nDoors here lead:\n- north\n\nCommand?\n")
	emitStr("str_win", "== Pressure-Sensitive Floor ==\nAnalysis complete! You may proceed.\n\"Oh, hello! You should be able to get in by typing 1234567 on the keypad at the main airlock.\"\n")

	for _, f := range fixups {
		mem[f.pos] = labels[f.label]
	}
	parts := make([]string, len(mem))
	for i, v := range mem {
		parts[i] = fmt.Sprintf("%d", v)
	}

	got, err := fn(context.Background(), strings.Join(parts, ","))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1234567" {
		t.Fatalf("got %q, want %q", got, "1234567")
	}
}

func TestAllRegisters2020Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 1, 1)")
	}

	got, err := fn(context.Background(), "1721\n979\n366\n299\n675\n1456\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "514579" {
		t.Fatalf("got %q, want %q", got, "514579")
	}
}

func TestAllRegisters2020Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 1, 2)")
	}

	got, err := fn(context.Background(), "1721\n979\n366\n299\n675\n1456\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "241861950" {
		t.Fatalf("got %q, want %q", got, "241861950")
	}
}

func TestAllRegisters2020Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 2, 1)")
	}

	got, err := fn(context.Background(), "1-3 a: abcde\n1-3 b: cdefg\n2-9 c: ccccccccc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2020Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 2, 2)")
	}

	got, err := fn(context.Background(), "1-3 a: abcde\n1-3 b: cdefg\n2-9 c: ccccccccc\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2020Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 3, 1)")
	}

	sample := "..##.......\n#...#...#..\n.#....#..#.\n..#.#...#.#\n.#...##..#.\n..#.##.....\n.#.#.#....#\n.#........#\n#.##...#...\n#...##....#\n.#..#...#.#\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2020Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 3, 2)")
	}

	sample := "..##.......\n#...#...#..\n.#....#..#.\n..#.#...#.#\n.#...##..#.\n..#.##.....\n.#.#.#....#\n.#........#\n#.##...#...\n#...##....#\n.#..#...#.#\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "336" {
		t.Fatalf("got %q, want %q", got, "336")
	}
}

func TestAllRegisters2020Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 4, 1)")
	}

	sample := "ecl:gry pid:860033327 eyr:2020 hcl:#fffffd\n" +
		"byr:1937 iyr:2017 cid:147 hgt:183cm\n\n" +
		"iyr:2013 ecl:amb cid:350 eyr:2023 pid:028048884\n" +
		"hcl:#cfa07d byr:1929\n\n" +
		"hcl:#ae17e1 iyr:2013\n" +
		"eyr:2024\n" +
		"ecl:brn pid:760753108 byr:1931\n" +
		"hgt:179cm\n\n" +
		"hcl:#cfa07d eyr:2025 pid:166559648\n" +
		"iyr:2011 ecl:brn hgt:59in\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2020Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 4, 2)")
	}

	sample := "eyr:1972 cid:100\n" +
		"hcl:#18171d ecl:amb hgt:170 pid:186cm iyr:2018 byr:1926\n\n" +
		"pid:087499704 hgt:74in ecl:grn iyr:2012 eyr:2030 byr:1980\n" +
		"hcl:#623a2f\n\n" +
		"iyr:2010 hgt:158cm hcl:#b6652a ecl:blu byr:1944 eyr:2021 pid:093154719\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2020Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 5, 1)")
	}

	sample := "FBFBBFFRLR\nBFFFBBFRRR\nFFFBBBFRRR\nBBFFBBFRLL\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "820" {
		t.Fatalf("got %q, want %q", got, "820")
	}
}

func TestAllRegisters2020Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 5, 2)")
	}

	sample := "FBFBBFFRLL\nFBFBBFFRRL\nFBFBBFFRRR\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "357" {
		t.Fatalf("got %q, want %q", got, "357")
	}
}

func TestAllRegisters2020Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 6, 1)")
	}

	sample := "abc\n\na\nb\nc\n\nab\nac\n\na\na\na\na\n\nb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11" {
		t.Fatalf("got %q, want %q", got, "11")
	}
}

func TestAllRegisters2020Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 6, 2)")
	}

	sample := "abc\n\na\nb\nc\n\nab\nac\n\na\na\na\na\n\nb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2020Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 7, 1)")
	}

	sample := "light red bags contain 1 bright white bag, 2 muted yellow bags.\n" +
		"dark orange bags contain 3 bright white bags, 4 muted yellow bags.\n" +
		"bright white bags contain 1 shiny gold bag.\n" +
		"muted yellow bags contain 2 shiny gold bags, 9 faded blue bags.\n" +
		"shiny gold bags contain 1 dark olive bag, 2 vibrant plum bags.\n" +
		"dark olive bags contain 3 faded blue bags, 4 dotted black bags.\n" +
		"vibrant plum bags contain 5 faded blue bags, 6 dotted black bags.\n" +
		"faded blue bags contain no other bags.\n" +
		"dotted black bags contain no other bags.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2020Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 7, 2)")
	}

	sample := "shiny gold bags contain 2 dark red bags.\n" +
		"dark red bags contain 2 dark orange bags.\n" +
		"dark orange bags contain 2 dark yellow bags.\n" +
		"dark yellow bags contain 2 dark green bags.\n" +
		"dark green bags contain 2 dark blue bags.\n" +
		"dark blue bags contain 2 dark violet bags.\n" +
		"dark violet bags contain no other bags.\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "126" {
		t.Fatalf("got %q, want %q", got, "126")
	}
}

func TestAllRegisters2020Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 8, 1)")
	}

	sample := "nop +0\nacc +1\njmp +4\nacc +3\njmp -3\nacc -99\nacc +1\njmp -4\nacc +6\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2020Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 8, 2)")
	}

	sample := "nop +0\nacc +1\njmp +4\nacc +3\njmp -3\nacc -99\nacc +1\njmp -4\nacc +6\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2020Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 9, 1)")
	}

	var b strings.Builder
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&b, "%d\n", i)
	}
	b.WriteString("26\n49\n100\n")

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "100" {
		t.Fatalf("got %q, want %q", got, "100")
	}
}

func TestAllRegisters2020Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 9, 2)")
	}

	var b strings.Builder
	for i := 1; i <= 25; i++ {
		fmt.Fprintf(&b, "%d\n", i)
	}
	b.WriteString("52\n")

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2020Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 10, 1)")
	}

	sample := "16\n10\n15\n5\n1\n11\n7\n19\n6\n12\n4\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}
}

func TestAllRegisters2020Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 10, 2)")
	}

	sample := "16\n10\n15\n5\n1\n11\n7\n19\n6\n12\n4\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2020Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 11, 1)")
	}

	sample := "L.LL.LL.LL\nLLLLLLL.LL\nL.L.L..L..\nLLLL.LL.LL\nL.LL.LL.LL\nL.LLLLL.LL\n..L.L.....\nLLLLLLLLLL\nL.LLLLLL.L\nL.LLLLL.LL\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37" {
		t.Fatalf("got %q, want %q", got, "37")
	}
}

func TestAllRegisters2020Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 11, 2)")
	}

	sample := "L.LL.LL.LL\nLLLLLLL.LL\nL.L.L..L..\nLLLL.LL.LL\nL.LL.LL.LL\nL.LLLLL.LL\n..L.L.....\nLLLLLLLLLL\nL.LLLLLL.L\nL.LLLLL.LL\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestAllRegisters2020Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 12, 1)")
	}

	sample := "F10\nN3\nF7\nR90\nF11\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25" {
		t.Fatalf("got %q, want %q", got, "25")
	}
}

func TestAllRegisters2020Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 12, 2)")
	}

	sample := "F10\nN3\nF7\nR90\nF11\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "286" {
		t.Fatalf("got %q, want %q", got, "286")
	}
}

func TestAllRegisters2020Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 13, 1)")
	}

	sample := "939\n7,13,x,x,59,x,31,19\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "295" {
		t.Fatalf("got %q, want %q", got, "295")
	}
}

func TestAllRegisters2020Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 13, 2)")
	}

	sample := "939\n7,13,x,x,59,x,31,19\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1068781" {
		t.Fatalf("got %q, want %q", got, "1068781")
	}
}

func TestAllRegisters2020Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 14, 1)")
	}

	sample := "mask = XXXXXXXXXXXXXXXXXXXXXXXXXXXXX1XXXX0X\nmem[8] = 11\nmem[7] = 101\nmem[8] = 0\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "165" {
		t.Fatalf("got %q, want %q", got, "165")
	}
}

func TestAllRegisters2020Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 14, 2)")
	}

	sample := "mask = 000000000000000000000000000000X1001X\nmem[42] = 100\nmask = 00000000000000000000000000000000X0XX\nmem[26] = 1\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "208" {
		t.Fatalf("got %q, want %q", got, "208")
	}
}

func TestAllRegisters2020Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 15, 1)")
	}

	sample := "0,3,6\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "436" {
		t.Fatalf("got %q, want %q", got, "436")
	}
}

func TestAllRegisters2020Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 15, 2)")
	}

	sample := "0,3,6\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "175594" {
		t.Fatalf("got %q, want %q", got, "175594")
	}
}

func TestAllRegisters2020Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 16, 1)")
	}

	sample := "class: 1-3 or 5-7\nrow: 6-11 or 33-44\nseat: 13-40 or 45-50\n\nyour ticket:\n7,1,14\n\nnearby tickets:\n7,3,47\n40,4,50\n55,2,20\n38,6,12\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "71" {
		t.Fatalf("got %q, want %q", got, "71")
	}
}

func TestAllRegisters2020Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 16, 2)")
	}

	sample := "departure class: 0-1 or 4-19\ndeparture row: 0-5 or 8-19\nseat: 0-13 or 16-19\n\nyour ticket:\n11,12,13\n\nnearby tickets:\n3,9,18\n15,1,5\n5,14,9\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "132" {
		t.Fatalf("got %q, want %q", got, "132")
	}
}

func TestAllRegisters2020Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 17, 1)")
	}

	sample := ".#.\n..#\n###\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "112" {
		t.Fatalf("got %q, want %q", got, "112")
	}
}

func TestAllRegisters2020Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 17, 2)")
	}

	sample := ".#.\n..#\n###\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "848" {
		t.Fatalf("got %q, want %q", got, "848")
	}
}

func TestAllRegisters2020Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 18, 1)")
	}

	sample := "1 + 2 * 3 + 4 * 5 + 6\n" +
		"1 + (2 * 3) + (4 * (5 + 6))\n" +
		"2 * 3 + (4 * 5)\n" +
		"5 + (8 * 3 + 9 + 3 * 4 * 3)\n" +
		"5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))\n" +
		"((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26457" {
		t.Fatalf("got %q, want %q", got, "26457")
	}
}

func TestAllRegisters2020Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 18, 2)")
	}

	sample := "1 + 2 * 3 + 4 * 5 + 6\n" +
		"1 + (2 * 3) + (4 * (5 + 6))\n" +
		"2 * 3 + (4 * 5)\n" +
		"5 + (8 * 3 + 9 + 3 * 4 * 3)\n" +
		"5 * 9 * (7 * 3 * 3 + 9 * 3 + (8 + 6 * 4))\n" +
		"((2 + 4 * 9) * (6 + 9 * 8 + 6) + 6) + 2 + 4 * 2\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "694173" {
		t.Fatalf("got %q, want %q", got, "694173")
	}
}

func TestAllRegisters2020Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 19, 1)")
	}

	sample := "0: 4 1 5\n" +
		"1: 2 3 | 3 2\n" +
		"2: 4 4 | 5 5\n" +
		"3: 4 5 | 5 4\n" +
		"4: \"a\"\n" +
		"5: \"b\"\n\n" +
		"ababbb\nbababa\nabbbab\naaabbb\naaaabbb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2020Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 19, 2)")
	}

	sample := "42: 9 14 | 10 1\n" +
		"9: 14 27 | 1 26\n" +
		"10: 23 14 | 28 1\n" +
		"1: \"a\"\n" +
		"11: 42 31\n" +
		"5: 1 14 | 15 1\n" +
		"19: 14 1 | 14 14\n" +
		"12: 24 14 | 19 1\n" +
		"16: 15 1 | 14 14\n" +
		"31: 14 17 | 1 13\n" +
		"6: 14 14 | 1 14\n" +
		"2: 1 24 | 14 4\n" +
		"0: 8 11\n" +
		"13: 14 3 | 1 12\n" +
		"15: 1 | 14\n" +
		"17: 14 2 | 1 7\n" +
		"23: 25 1 | 22 14\n" +
		"28: 16 1\n" +
		"4: 1 1\n" +
		"20: 14 14 | 1 15\n" +
		"3: 5 14 | 16 1\n" +
		"27: 1 6 | 14 18\n" +
		"14: \"b\"\n" +
		"21: 14 1 | 1 14\n" +
		"25: 1 1 | 1 14\n" +
		"22: 14 14\n" +
		"8: 42\n" +
		"26: 14 22 | 1 20\n" +
		"18: 15 15\n" +
		"7: 14 5 | 1 21\n" +
		"24: 14 1\n\n" +
		"abbbbbabbbaaaababbaabbbbabababbbabbbbbbabaaaa\n" +
		"bbabbbbaabaabba\n" +
		"babbbbaabbbbbabbbbbbaabaaabaaa\n" +
		"aaabbbbbbaaaabaababaabababbabaaabbababababaaa\n" +
		"bbbbbbbaaaabbbbaaabbabaaa\n" +
		"bbbababbbbaaaaaaaabbababaaababaabab\n" +
		"ababaaaaaabaaab\n" +
		"ababaaaaabbbaba\n" +
		"baabbaaaabbaaaababbaababb\n" +
		"abbbbabbbbaaaababbbbbbaaaababb\n" +
		"aaaaabbaabaaaaababaa\n" +
		"aaaabbaaaabbaaa\n" +
		"aaaabbaabbaaaaaaabbbabbbaaabbaabaaa\n" +
		"babaaabbbaaabaababbaabababaaab\n" +
		"aabbbbbaabbbaaaaaabbbbbababaaaaabbaaabba\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2020Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 20, 1)")
	}

	sample := "Tile 2311:\n" +
		"..##.#..#.\n##..#.....\n#...##..#.\n####.#...#\n##.##.###.\n##...#.###\n.#.#.#..##\n..#....#..\n###...#.#.\n..###..###\n\n" +
		"Tile 1951:\n" +
		"#.##...##.\n#.####...#\n.....#..##\n#...######\n.##.#....#\n.###.#####\n###.##.##.\n.###....#.\n..#.#..#.#\n#...##.#..\n\n" +
		"Tile 1171:\n" +
		"####...##.\n#..##.#..#\n##.#..#.#.\n.###.####.\n..###.####\n.##....##.\n.#...####.\n#.##.####.\n####..#...\n.....##...\n\n" +
		"Tile 1427:\n" +
		"###.##.#..\n.#..#.##..\n.#.##.#..#\n#.#.#.##.#\n....#...##\n...##..##.\n...#.#####\n.#.####.#.\n..#..###.#\n..##.#..#.\n\n" +
		"Tile 1489:\n" +
		"##.#.#....\n..##...#..\n.##..##...\n..#...#...\n#####...#.\n#..#.#.#.#\n...#.#.#..\n##.#...##.\n..##.##.##\n###.##.#..\n\n" +
		"Tile 2473:\n" +
		"#....####.\n#..#.##...\n#.##..#...\n######.#.#\n.#...#.#.#\n.#########\n.###.#..#.\n########.#\n##...##.#.\n..###.#.#.\n\n" +
		"Tile 2971:\n" +
		"..#.#....#\n#...###...\n#.#.###...\n##.##..#..\n.#####..##\n.#..####.#\n#..#.#..#.\n..####.###\n..#.#.###.\n...#.#.#.#\n\n" +
		"Tile 2729:\n" +
		"...#.#.#.#\n####.#....\n..#.#.....\n....#..#.#\n.##..##.#.\n.#.####...\n####.#.#..\n##.####...\n##..#.##..\n#.##...##.\n\n" +
		"Tile 3079:\n" +
		"#.#.#####.\n.#..######\n..#.......\n######....\n####.#..#.\n.#...#.##.\n#.#####.##\n..#.###...\n..#.......\n..#.###...\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20899048083289" {
		t.Fatalf("got %q, want %q", got, "20899048083289")
	}
}

func TestAllRegisters2020Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 20, 2)")
	}

	sample := "Tile 2311:\n" +
		"..##.#..#.\n##..#.....\n#...##..#.\n####.#...#\n##.##.###.\n##...#.###\n.#.#.#..##\n..#....#..\n###...#.#.\n..###..###\n\n" +
		"Tile 1951:\n" +
		"#.##...##.\n#.####...#\n.....#..##\n#...######\n.##.#....#\n.###.#####\n###.##.##.\n.###....#.\n..#.#..#.#\n#...##.#..\n\n" +
		"Tile 1171:\n" +
		"####...##.\n#..##.#..#\n##.#..#.#.\n.###.####.\n..###.####\n.##....##.\n.#...####.\n#.##.####.\n####..#...\n.....##...\n\n" +
		"Tile 1427:\n" +
		"###.##.#..\n.#..#.##..\n.#.##.#..#\n#.#.#.##.#\n....#...##\n...##..##.\n...#.#####\n.#.####.#.\n..#..###.#\n..##.#..#.\n\n" +
		"Tile 1489:\n" +
		"##.#.#....\n..##...#..\n.##..##...\n..#...#...\n#####...#.\n#..#.#.#.#\n...#.#.#..\n##.#...##.\n..##.##.##\n###.##.#..\n\n" +
		"Tile 2473:\n" +
		"#....####.\n#..#.##...\n#.##..#...\n######.#.#\n.#...#.#.#\n.#########\n.###.#..#.\n########.#\n##...##.#.\n..###.#.#.\n\n" +
		"Tile 2971:\n" +
		"..#.#....#\n#...###...\n#.#.###...\n##.##..#..\n.#####..##\n.#..####.#\n#..#.#..#.\n..####.###\n..#.#.###.\n...#.#.#.#\n\n" +
		"Tile 2729:\n" +
		"...#.#.#.#\n####.#....\n..#.#.....\n....#..#.#\n.##..##.#.\n.#.####...\n####.#.#..\n##.####...\n##..#.##..\n#.##...##.\n\n" +
		"Tile 3079:\n" +
		"#.#.#####.\n.#..######\n..#.......\n######....\n####.#..#.\n.#...#.##.\n#.#####.##\n..#.###...\n..#.......\n..#.###...\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "273" {
		t.Fatalf("got %q, want %q", got, "273")
	}
}

func TestAllRegisters2020Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 21, 1)")
	}

	sample := "mxmxvkd kfcds sqjhc nhms (contains dairy, fish)\n" +
		"trh fvjkl sbzzf mxmxvkd (contains dairy)\n" +
		"sqjhc fvjkl (contains soy)\n" +
		"sqjhc mxmxvkd sbzzf (contains fish)\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2020Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 21, 2)")
	}

	sample := "mxmxvkd kfcds sqjhc nhms (contains dairy, fish)\n" +
		"trh fvjkl sbzzf mxmxvkd (contains dairy)\n" +
		"sqjhc fvjkl (contains soy)\n" +
		"sqjhc mxmxvkd sbzzf (contains fish)\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "mxmxvkd,sqjhc,fvjkl" {
		t.Fatalf("got %q, want %q", got, "mxmxvkd,sqjhc,fvjkl")
	}
}

func TestAllRegisters2020Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 22, 1)")
	}

	sample := "Player 1:\n9\n2\n6\n3\n1\n\nPlayer 2:\n5\n8\n4\n7\n10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "306" {
		t.Fatalf("got %q, want %q", got, "306")
	}
}

func TestAllRegisters2020Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 22, 2)")
	}

	sample := "Player 1:\n9\n2\n6\n3\n1\n\nPlayer 2:\n5\n8\n4\n7\n10\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "291" {
		t.Fatalf("got %q, want %q", got, "291")
	}
}

func TestAllRegisters2020Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 23, 1)")
	}

	got, err := fn(context.Background(), "389125467\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "67384529" {
		t.Fatalf("got %q, want %q", got, "67384529")
	}
}

func TestAllRegisters2020Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 23, 2)")
	}

	got, err := fn(context.Background(), "389125467\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "149245887792" {
		t.Fatalf("got %q, want %q", got, "149245887792")
	}
}

func TestAllRegisters2020Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 24, 1)")
	}

	sample := strings.Join([]string{
		"sesenwnenenewseeswwswswwnenewsewsw",
		"neeenesenwnwwswnenewnwwsewnenwseswesw",
		"seswneswswsenwwnwse",
		"nwnwneseeswswnenewneswwnewseswneseene",
		"swweswneswnenwsewnwneneseenw",
		"eesenwseswswnenwswnwnwsewwnwsene",
		"sewnenenenesenwsewnenwwwse",
		"wenwwweseeeweswwwnwwe",
		"wsweesenenewnwwnwsenewsenwwsesesenwne",
		"neeswseenwwswnwswswnw",
		"nenwswwsewswnenenewsenwsenwnesesenew",
		"enewnwewneswsewnwswenweswnenwsenwsw",
		"sweneswneswneneenwnewenewwneswswnese",
		"swwesenesewenwneswnwwneseswwne",
		"enesenwswwswneneswsenwnewswseenwsese",
		"wnwnesenesenenwwnenwsewesewsesesew",
		"nenewswnwewswnenesenwnesewesw",
		"eneswnwswnwsenenwnwnwwseeswneewsenese",
		"neswnwewnwnwseenwseesewsenwsweewe",
		"wseweeenwnesenwwwswnew",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2020Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 24, 2)")
	}

	sample := strings.Join([]string{
		"sesenwnenenewseeswwswswwnenewsewsw",
		"neeenesenwnwwswnenewnwwsewnenwseswesw",
		"seswneswswsenwwnwse",
		"nwnwneseeswswnenewneswwnewseswneseene",
		"swweswneswnenwsewnwneneseenw",
		"eesenwseswswnenwswnwnwsewwnwsene",
		"sewnenenenesenwsewnenwwwse",
		"wenwwweseeeweswwwnwwe",
		"wsweesenenewnwwnwsenewsenwwsesesenwne",
		"neeswseenwwswnwswswnw",
		"nenwswwsewswnenenewsenwsenwnesesenew",
		"enewnwewneswsewnwswenweswnenwsenwsw",
		"sweneswneswneneenwnewenewwneswswnese",
		"swwesenesewenwneswnwwneseswwne",
		"enesenwswwswneneswsenwnewswseenwsese",
		"wnwnesenesenenwwnenwsewesewsesesew",
		"nenewswnwewswnenesenwnesewesw",
		"eneswnwswnwsenenwnwnwwseeswneewsenese",
		"neswnwewnwnwseenwseesewsenwsweewe",
		"wseweeenwnesenwwwswnew",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2208" {
		t.Fatalf("got %q, want %q", got, "2208")
	}
}

func TestAllRegisters2020Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2020, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2020, 25, 1)")
	}

	got, err := fn(context.Background(), "5764801\n17807724\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14897079" {
		t.Fatalf("got %q, want %q", got, "14897079")
	}
}

func TestAllRegisters2021Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 1, 1)")
	}

	got, err := fn(context.Background(), "199\n200\n208\n210\n200\n207\n240\n269\n260\n263\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2021Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 1, 2)")
	}

	got, err := fn(context.Background(), "199\n200\n208\n210\n200\n207\n240\n269\n260\n263\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2021Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 2, 1)")
	}

	got, err := fn(context.Background(), "forward 5\ndown 5\nforward 8\nup 3\ndown 8\nforward 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "150" {
		t.Fatalf("got %q, want %q", got, "150")
	}
}

func TestAllRegisters2021Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 2, 2)")
	}

	got, err := fn(context.Background(), "forward 5\ndown 5\nforward 8\nup 3\ndown 8\nforward 2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "900" {
		t.Fatalf("got %q, want %q", got, "900")
	}
}

func TestAllRegisters2021Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 3, 1)")
	}

	got, err := fn(context.Background(), "00100\n11110\n10110\n10111\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n01010\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "198" {
		t.Fatalf("got %q, want %q", got, "198")
	}
}

func TestAllRegisters2021Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 3, 2)")
	}

	got, err := fn(context.Background(), "00100\n11110\n10110\n10111\n10101\n01111\n00111\n11100\n10000\n11001\n00010\n01010\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "230" {
		t.Fatalf("got %q, want %q", got, "230")
	}
}

func TestAllRegisters2021Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 4, 1)")
	}

	sample := `7,4,9,5,11,17,23,2,0,14,21,24,10,16,13,6,15,25,12,22,18,20,8,19,3,26,1

22 13 17 11  0
 8  2 23  4 24
21  9 14 16  7
 6 10  3 18  5
 1 12 20 15 19

 3 15  0  2 22
 9 18 13 17  5
19  8  7 25 23
20 11 10 24  4
14 21 16 12  6

14 21 17 24  4
10 16 15  9 19
18  8 23 26 20
22 11 13  6  5
 2  0 12  3  7
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4512" {
		t.Fatalf("got %q, want %q", got, "4512")
	}
}

func TestAllRegisters2021Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 4, 2)")
	}

	sample := `7,4,9,5,11,17,23,2,0,14,21,24,10,16,13,6,15,25,12,22,18,20,8,19,3,26,1

22 13 17 11  0
 8  2 23  4 24
21  9 14 16  7
 6 10  3 18  5
 1 12 20 15 19

 3 15  0  2 22
 9 18 13 17  5
19  8  7 25 23
20 11 10 24  4
14 21 16 12  6

14 21 17 24  4
10 16 15  9 19
18  8 23 26 20
22 11 13  6  5
 2  0 12  3  7
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1924" {
		t.Fatalf("got %q, want %q", got, "1924")
	}
}

func TestAllRegisters2021Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 5, 1)")
	}

	sample := `0,9 -> 5,9
8,0 -> 0,8
9,4 -> 3,4
2,2 -> 2,1
7,0 -> 7,4
6,4 -> 2,0
0,9 -> 2,9
3,4 -> 1,4
0,0 -> 8,8
5,5 -> 8,2
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2021Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 5, 2)")
	}

	sample := `0,9 -> 5,9
8,0 -> 0,8
9,4 -> 3,4
2,2 -> 2,1
7,0 -> 7,4
6,4 -> 2,0
0,9 -> 2,9
3,4 -> 1,4
0,0 -> 8,8
5,5 -> 8,2
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2021Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 6, 1)")
	}

	got, err := fn(context.Background(), "3,4,3,1,2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5934" {
		t.Fatalf("got %q, want %q", got, "5934")
	}
}

func TestAllRegisters2021Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 6, 2)")
	}

	got, err := fn(context.Background(), "3,4,3,1,2\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26984457539" {
		t.Fatalf("got %q, want %q", got, "26984457539")
	}
}

func TestAllRegisters2021Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 7, 1)")
	}

	got, err := fn(context.Background(), "16,1,2,0,4,2,7,1,2,14\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37" {
		t.Fatalf("got %q, want %q", got, "37")
	}
}

func TestAllRegisters2021Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 7, 2)")
	}

	got, err := fn(context.Background(), "16,1,2,0,4,2,7,1,2,14\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "168" {
		t.Fatalf("got %q, want %q", got, "168")
	}
}

func TestAllRegisters2021Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 8, 1)")
	}

	sample := "be cfbegad cbdgef fgaecd cgeb fdcge agebfd fecdb fabcd edb | fdgacbe cefdb cefbgd gcbe\n" +
		"edbfga begcd cbg gc gcadebf fbgde acbgfd abcde gfcbed gfec | fcgedb cgb dgebacf gc\n" +
		"fgaebd cg bdaec gdafb agbcfd gdcbef bgcad gfac gcb cdgabef | cg cg fdcagb cbg\n" +
		"fbegcd cbd adcefb dageb afcb bc aefdc ecdab fgdeca fcdbega | efabcd cedba gadfec cb\n" +
		"aecbfdg fbg gf bafeg dbefa fcge gcbea fcaegb dgceab fcbdga | gecf egdcabf bgf bfgea\n" +
		"fgeab ca afcebg bdacfeg cfaedg gcfdb baec bfadeg bafgc acf | gebdcfa ecba ca fadegcb\n" +
		"dbcfg fgd bdegcaf fgec aegbdf ecdfab fbedc dacgb gdcebf gf | cefg dcbef fcge gbcadfe\n" +
		"bdfegc cbegaf gecbf dfcage bdacg ed bedf ced adcbefg gebcd | ed bcgafe cdgba cbgef\n" +
		"egadfb cdbfeg cegd fecab cgb gbdefca cg fgcdab egfdb bfceg | gbdfcae bgc cg cgb\n" +
		"gcafb gcf dcaebfg ecagb gf abcdeg gaef cafbge fdbac fegbdc | fgae cfgab fg bagce\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestAllRegisters2021Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 8, 2)")
	}

	sample := "be cfbegad cbdgef fgaecd cgeb fdcge agebfd fecdb fabcd edb | fdgacbe cefdb cefbgd gcbe\n" +
		"edbfga begcd cbg gc gcadebf fbgde acbgfd abcde gfcbed gfec | fcgedb cgb dgebacf gc\n" +
		"fgaebd cg bdaec gdafb agbcfd gdcbef bgcad gfac gcb cdgabef | cg cg fdcagb cbg\n" +
		"fbegcd cbd adcefb dageb afcb bc aefdc ecdab fgdeca fcdbega | efabcd cedba gadfec cb\n" +
		"aecbfdg fbg gf bafeg dbefa fcge gcbea fcaegb dgceab fcbdga | gecf egdcabf bgf bfgea\n" +
		"fgeab ca afcebg bdacfeg cfaedg gcfdb baec bfadeg bafgc acf | gebdcfa ecba ca fadegcb\n" +
		"dbcfg fgd bdegcaf fgec aegbdf ecdfab fbedc dacgb gdcebf gf | cefg dcbef fcge gbcadfe\n" +
		"bdfegc cbegaf gecbf dfcage bdacg ed bedf ced adcbefg gebcd | ed bcgafe cdgba cbgef\n" +
		"egadfb cdbfeg cegd fecab cgb gbdefca cg fgcdab egfdb bfceg | gbdfcae bgc cg cgb\n" +
		"gcafb gcf dcaebfg ecagb gf abcdeg gaef cafbge fdbac fegbdc | fgae cfgab fg bagce\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "61229" {
		t.Fatalf("got %q, want %q", got, "61229")
	}
}

func TestAllRegisters2021Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 9, 1)")
	}

	sample := "2199943210\n" +
		"3987894921\n" +
		"9856789892\n" +
		"8767896789\n" +
		"9899965678\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "15" {
		t.Fatalf("got %q, want %q", got, "15")
	}
}

func TestAllRegisters2021Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 9, 2)")
	}

	sample := "2199943210\n" +
		"3987894921\n" +
		"9856789892\n" +
		"8767896789\n" +
		"9899965678\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1134" {
		t.Fatalf("got %q, want %q", got, "1134")
	}
}

func TestAllRegisters2021Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 10, 1)")
	}

	sample := "[({(<(())[]>[[{[]{<()<>>\n" +
		"[(()[<>])]({[<{<<[]>>(\n" +
		"{([(<{}[<>[]}>{[]{[(<()>\n" +
		"(((({<>}<{<{<>}{[]{[]{}\n" +
		"[[<[([]))<([[{}[[()]]]\n" +
		"[{[{({}]{}}([{[{{{}}([]\n" +
		"{<[[]]>}<{[{[{[]{()[[[]\n" +
		"[<(<(<(<{}))><([]([]()\n" +
		"<{([([[(<>()){}]>(<<{{\n" +
		"<{([{{}}[<[[[<>{}]]]>[]]\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26397" {
		t.Fatalf("got %q, want %q", got, "26397")
	}
}

func TestAllRegisters2021Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 10, 2)")
	}

	sample := "[({(<(())[]>[[{[]{<()<>>\n" +
		"[(()[<>])]({[<{<<[]>>(\n" +
		"{([(<{}[<>[]}>{[]{[(<()>\n" +
		"(((({<>}<{<{<>}{[]{[]{}\n" +
		"[[<[([]))<([[{}[[()]]]\n" +
		"[{[{({}]{}}([{[{{{}}([]\n" +
		"{<[[]]>}<{[{[{[]{()[[[]\n" +
		"[<(<(<(<{}))><([]([]()\n" +
		"<{([([[(<>()){}]>(<<{{\n" +
		"<{([{{}}[<[[[<>{}]]]>[]]\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "288957" {
		t.Fatalf("got %q, want %q", got, "288957")
	}
}

func TestAllRegisters2021Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 11, 1)")
	}

	sample := "5483143223\n" +
		"2745854711\n" +
		"5264556173\n" +
		"6141336146\n" +
		"6357385478\n" +
		"4167524645\n" +
		"2176841721\n" +
		"6882881134\n" +
		"4846848554\n" +
		"5283751526\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1656" {
		t.Fatalf("got %q, want %q", got, "1656")
	}
}

func TestAllRegisters2021Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 11, 2)")
	}

	sample := "5483143223\n" +
		"2745854711\n" +
		"5264556173\n" +
		"6141336146\n" +
		"6357385478\n" +
		"4167524645\n" +
		"2176841721\n" +
		"6882881134\n" +
		"4846848554\n" +
		"5283751526\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "195" {
		t.Fatalf("got %q, want %q", got, "195")
	}
}

func TestAllRegisters2021Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 12, 1)")
	}

	sample := "start-A\n" +
		"start-b\n" +
		"A-c\n" +
		"A-b\n" +
		"b-d\n" +
		"A-end\n" +
		"b-end\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2021Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 12, 2)")
	}

	sample := "start-A\n" +
		"start-b\n" +
		"A-c\n" +
		"A-b\n" +
		"b-d\n" +
		"A-end\n" +
		"b-end\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "36" {
		t.Fatalf("got %q, want %q", got, "36")
	}
}

func TestAllRegisters2021Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 13, 1)")
	}

	sample := "6,10\n" +
		"0,14\n" +
		"9,10\n" +
		"0,3\n" +
		"10,4\n" +
		"4,11\n" +
		"6,0\n" +
		"6,12\n" +
		"4,1\n" +
		"0,13\n" +
		"10,12\n" +
		"3,4\n" +
		"3,0\n" +
		"8,4\n" +
		"1,10\n" +
		"2,14\n" +
		"8,10\n" +
		"9,0\n" +
		"\n" +
		"fold along y=7\n" +
		"fold along x=5\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "17" {
		t.Fatalf("got %q, want %q", got, "17")
	}
}

func TestAllRegisters2021Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 13, 2)")
	}

	// Encodes "HI" after folding along y=7 and x=10 (H at x=0..3, I at x=5..7, y=0..5).
	sample := "0,14\n3,0\n0,1\n17,1\n0,2\n1,2\n2,2\n3,2\n0,3\n3,3\n0,4\n3,4\n0,5\n3,5\n" +
		"15,0\n6,14\n7,0\n6,1\n6,2\n6,3\n6,4\n5,5\n6,5\n13,5\n" +
		"\n" +
		"fold along y=7\n" +
		"fold along x=10\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "HI" {
		t.Fatalf("got %q, want %q", got, "HI")
	}
}

func TestAllRegisters2021Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 14, 1)")
	}

	sample := "NNCB\n\n" +
		"CH -> B\n" +
		"HH -> N\n" +
		"CB -> H\n" +
		"NH -> C\n" +
		"HB -> C\n" +
		"HC -> B\n" +
		"HN -> C\n" +
		"NN -> C\n" +
		"BH -> H\n" +
		"NC -> B\n" +
		"NB -> B\n" +
		"BN -> B\n" +
		"BB -> N\n" +
		"BC -> B\n" +
		"CC -> N\n" +
		"CN -> C\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1588" {
		t.Fatalf("got %q, want %q", got, "1588")
	}
}

func TestAllRegisters2021Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 14, 2)")
	}

	sample := "NNCB\n\n" +
		"CH -> B\n" +
		"HH -> N\n" +
		"CB -> H\n" +
		"NH -> C\n" +
		"HB -> C\n" +
		"HC -> B\n" +
		"HN -> C\n" +
		"NN -> C\n" +
		"BH -> H\n" +
		"NC -> B\n" +
		"NB -> B\n" +
		"BN -> B\n" +
		"BB -> N\n" +
		"BC -> B\n" +
		"CC -> N\n" +
		"CN -> C\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2188189693529" {
		t.Fatalf("got %q, want %q", got, "2188189693529")
	}
}

func TestAllRegisters2021Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 15, 1)")
	}

	sample := "1163751742\n" +
		"1381373672\n" +
		"2136511328\n" +
		"3694931569\n" +
		"7463417111\n" +
		"1319128137\n" +
		"1359912421\n" +
		"3125421639\n" +
		"1293138521\n" +
		"2311944581\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestAllRegisters2021Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 15, 2)")
	}

	sample := "1163751742\n" +
		"1381373672\n" +
		"2136511328\n" +
		"3694931569\n" +
		"7463417111\n" +
		"1319128137\n" +
		"1359912421\n" +
		"3125421639\n" +
		"1293138521\n" +
		"2311944581\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "315" {
		t.Fatalf("got %q, want %q", got, "315")
	}
}

func TestAllRegisters2021Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 16, 1)")
	}

	got, err := fn(context.Background(), "A0016C880162017C3686B18A3D4780\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2021Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 16, 2)")
	}

	got, err := fn(context.Background(), "9C0141080250320F1802104A08\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2021Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 17, 1)")
	}

	got, err := fn(context.Background(), "target area: x=20..30, y=-10..-5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

func TestAllRegisters2021Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 17, 2)")
	}

	got, err := fn(context.Background(), "target area: x=20..30, y=-10..-5\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "112" {
		t.Fatalf("got %q, want %q", got, "112")
	}
}

func TestAllRegisters2021Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 18, 1)")
	}

	sample := `[[[0,[5,8]],[[1,7],[9,6]]],[[4,[1,2]],[[1,4],2]]]
[[[5,[2,8]],4],[5,[[9,9],0]]]
[6,[[[6,2],[5,6]],[[7,6],[4,7]]]]
[[[6,[0,7]],[0,9]],[4,[9,[9,0]]]]
[[[7,[6,4]],[3,[1,3]]],[[[5,5],1],9]]
[[6,[[7,3],[3,2]]],[[[3,8],[5,7]],4]]
[[[[5,4],[7,7]],8],[[8,3],8]]
[[9,3],[[9,9],[6,[4,9]]]]
[[2,[[7,7],7]],[[5,8],[[9,3],[0,2]]]]
[[[[5,2],5],[8,[3,7]]],[[5,[7,5]],[4,4]]]
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4140" {
		t.Fatalf("got %q, want %q", got, "4140")
	}
}

func TestAllRegisters2021Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 18, 2)")
	}

	sample := `[[[0,[5,8]],[[1,7],[9,6]]],[[4,[1,2]],[[1,4],2]]]
[[[5,[2,8]],4],[5,[[9,9],0]]]
[6,[[[6,2],[5,6]],[[7,6],[4,7]]]]
[[[6,[0,7]],[0,9]],[4,[9,[9,0]]]]
[[[7,[6,4]],[3,[1,3]]],[[[5,5],1],9]]
[[6,[[7,3],[3,2]]],[[[3,8],[5,7]],4]]
[[[[5,4],[7,7]],8],[[8,3],8]]
[[9,3],[[9,9],[6,[4,9]]]]
[[2,[[7,7],7]],[[5,8],[[9,3],[0,2]]]]
[[[[5,2],5],[8,[3,7]]],[[5,[7,5]],[4,4]]]
`
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3993" {
		t.Fatalf("got %q, want %q", got, "3993")
	}
}

func day19SampleInput() string {
	return strings.Join([]string{
		"--- scanner 0 ---",
		"404,-588,-901",
		"528,-643,409",
		"-838,591,734",
		"390,-675,-793",
		"-537,-823,-458",
		"-485,-357,347",
		"-345,-311,381",
		"-661,-816,-575",
		"-876,649,763",
		"-618,-824,-621",
		"553,345,-567",
		"474,580,667",
		"-447,-329,318",
		"-584,868,-557",
		"544,-627,-890",
		"564,392,-477",
		"455,729,728",
		"-892,524,684",
		"-689,845,-530",
		"423,-701,434",
		"7,-33,-71",
		"630,319,-379",
		"443,580,662",
		"-789,900,-551",
		"459,-707,401",
		"",
		"--- scanner 1 ---",
		"686,422,578",
		"605,423,415",
		"515,917,-361",
		"-336,658,858",
		"95,138,22",
		"-476,619,847",
		"-340,-569,-846",
		"567,-361,727",
		"-460,603,-452",
		"669,-402,600",
		"729,430,532",
		"-500,-761,534",
		"-322,571,750",
		"-466,-666,-811",
		"-429,-592,574",
		"-355,545,-477",
		"703,-491,-529",
		"-328,-685,520",
		"413,935,-424",
		"-391,539,-444",
		"586,-435,557",
		"-364,-763,-893",
		"807,-499,-711",
		"755,-354,-619",
		"553,889,-390",
		"",
		"--- scanner 2 ---",
		"649,640,665",
		"682,-795,504",
		"-784,533,-524",
		"-644,584,-595",
		"-588,-843,648",
		"-30,6,44",
		"-674,560,763",
		"500,723,-460",
		"609,671,-379",
		"-555,-800,653",
		"-675,-892,-343",
		"697,-426,-610",
		"578,704,681",
		"493,664,-388",
		"-671,-858,530",
		"-667,343,800",
		"571,-461,-707",
		"-138,-166,112",
		"-889,563,-600",
		"646,-828,498",
		"640,759,510",
		"-630,509,768",
		"-681,-892,-333",
		"673,-379,-804",
		"-742,-814,-386",
		"577,-820,562",
		"",
		"--- scanner 3 ---",
		"-589,542,597",
		"605,-692,669",
		"-500,565,-823",
		"-660,373,557",
		"-458,-679,-417",
		"-488,449,543",
		"-626,468,-788",
		"338,-750,-386",
		"528,-832,-391",
		"562,-778,733",
		"-938,-730,414",
		"543,643,-506",
		"-524,371,-870",
		"407,773,750",
		"-104,29,83",
		"378,-903,-323",
		"-778,-728,485",
		"426,699,580",
		"-438,-605,-362",
		"-469,-447,-387",
		"509,732,623",
		"647,635,-688",
		"-868,-804,481",
		"614,-800,639",
		"595,780,-596",
		"",
		"--- scanner 4 ---",
		"727,592,562",
		"-293,-554,779",
		"441,611,-461",
		"-714,465,-776",
		"-743,427,-804",
		"-660,-479,-426",
		"832,-632,460",
		"927,-485,-438",
		"408,393,-506",
		"466,436,-512",
		"110,16,151",
		"-258,-428,682",
		"-393,719,612",
		"-211,-452,876",
		"808,-476,-593",
		"-575,615,604",
		"-485,667,467",
		"-680,325,-822",
		"-627,-443,-432",
		"872,-547,-609",
		"833,512,582",
		"807,604,487",
		"839,-516,451",
		"891,-625,532",
		"-652,-548,-490",
		"30,-46,-14",
	}, "\n")
}

func TestAllRegisters2021Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 19, 1)")
	}

	got, err := fn(context.Background(), day19SampleInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "79" {
		t.Fatalf("got %q, want %q", got, "79")
	}
}

func TestAllRegisters2021Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 19, 2)")
	}

	got, err := fn(context.Background(), day19SampleInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3621" {
		t.Fatalf("got %q, want %q", got, "3621")
	}
}

func TestAllRegisters2021Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 20, 1)")
	}

	sample := strings.Join([]string{
		"..#.#..#####.#.#.#.###.##.....###.##.#..###.####..#####..#....#..#..##..##",
		"#..######.###...####..#..#####..##..#.#####...##.#.#..#.##..#.#......#.###",
		".######.###.####...#.##.##..#..#..#####.....#.#....###..#.##......#.....#.",
		".#..#..##..#...##.######.####.####.#.#...#.......#..#.#.#...####.##.#.....",
		".#..#...##.#.##..#...##.#.##..###.#......#.#.......#.#.#.####.###.##...#..",
		"...####.#..#..#.##.#....##..#.####....##...##..#...#......#.#.......#.....",
		"..##..####..#...#.#.#...##..#.#..###..#####........#..####......#..#",
		"",
		"#..#.",
		"#....",
		"##..#",
		"..#..",
		"..###",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}
}

func TestAllRegisters2021Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 20, 2)")
	}

	sample := strings.Join([]string{
		"..#.#..#####.#.#.#.###.##.....###.##.#..###.####..#####..#....#..#..##..##",
		"#..######.###...####..#..#####..##..#.#####...##.#.#..#.##..#.#......#.###",
		".######.###.####...#.##.##..#..#..#####.....#.#....###..#.##......#.....#.",
		".#..#..##..#...##.######.####.####.#.#...#.......#..#.#.#...####.##.#.....",
		".#..#...##.#.##..#...##.#.##..###.#......#.#.......#.#.#.####.###.##...#..",
		"...####.#..#..#.##.#....##..#.####....##...##..#...#......#.#.......#.....",
		"..##..####..#...#.#.#...##..#.#..###..#####........#..####......#..#",
		"",
		"#..#.",
		"#....",
		"##..#",
		"..#..",
		"..###",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3351" {
		t.Fatalf("got %q, want %q", got, "3351")
	}
}

func TestAllRegisters2021Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 21, 1)")
	}

	sample := "Player 1 starting position: 4\nPlayer 2 starting position: 8\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "739785" {
		t.Fatalf("got %q, want %q", got, "739785")
	}
}

func TestAllRegisters2021Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 21, 2)")
	}

	sample := "Player 1 starting position: 4\nPlayer 2 starting position: 8\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "444356092776315" {
		t.Fatalf("got %q, want %q", got, "444356092776315")
	}
}

func TestAllRegisters2021Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 22, 1)")
	}

	sample := strings.Join([]string{
		"on x=10..12,y=10..12,z=10..12",
		"on x=11..13,y=11..13,z=11..13",
		"off x=9..11,y=9..11,z=9..11",
		"on x=10..10,y=10..10,z=10..10",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39" {
		t.Fatalf("got %q, want %q", got, "39")
	}
}

func TestAllRegisters2021Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 22, 2)")
	}

	sample := strings.Join([]string{
		"on x=100..102,y=100..102,z=100..102",
		"off x=101..101,y=101..101,z=101..101",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "26" {
		t.Fatalf("got %q, want %q", got, "26")
	}
}

func TestAllRegisters2021Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 23, 1)")
	}

	sample := strings.Join([]string{
		"#############",
		"#...........#",
		"###B#C#B#D###",
		"  #A#D#C#A#",
		"  #########",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12521" {
		t.Fatalf("got %q, want %q", got, "12521")
	}
}

func TestAllRegisters2021Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 23, 2)")
	}

	sample := strings.Join([]string{
		"#############",
		"#...........#",
		"###B#C#B#D###",
		"  #A#D#C#A#",
		"  #########",
	}, "\n")
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "44169" {
		t.Fatalf("got %q, want %q", got, "44169")
	}
}

func TestAllRegisters2021Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 24, 1)")
	}

	params := [][3]int64{
		{1, 11, 6},
		{1, 13, 14},
		{1, 15, 13},
		{26, -7, 1},
		{1, 11, 6},
		{1, 10, 13},
		{26, -12, 6},
		{26, -6, 3},
		{1, 14, 8},
		{26, -8, 14},
		{26, -11, 4},
		{1, 12, 5},
		{26, -9, 7},
		{26, -1, 12},
	}
	var b strings.Builder
	for _, p := range params {
		fmt.Fprintf(&b, "inp w\nmul x 0\nadd x z\nmod x 26\ndiv z %d\nadd x %d\neql x w\neql x 0\n", p[0], p[1])
		fmt.Fprintf(&b, "mul y 0\nadd y 25\nmul y x\nadd y 1\nmul z y\nmul y 0\nadd y w\nadd y %d\nmul y x\nadd z y\n", p[2])
	}

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "46399899999959" {
		t.Fatalf("got %q, want %q", got, "46399899999959")
	}
}

func TestAllRegisters2021Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 24, 2)")
	}

	params := [][3]int64{
		{1, 11, 6},
		{1, 13, 14},
		{1, 15, 13},
		{26, -7, 1},
		{1, 11, 6},
		{1, 10, 13},
		{26, -12, 6},
		{26, -6, 3},
		{1, 14, 8},
		{26, -8, 14},
		{26, -11, 4},
		{1, 12, 5},
		{26, -9, 7},
		{26, -1, 12},
	}
	var b strings.Builder
	for _, p := range params {
		fmt.Fprintf(&b, "inp w\nmul x 0\nadd x z\nmod x 26\ndiv z %d\nadd x %d\neql x w\neql x 0\n", p[0], p[1])
		fmt.Fprintf(&b, "mul y 0\nadd y 25\nmul y x\nadd y 1\nmul z y\nmul y 0\nadd y w\nadd y %d\nmul y x\nadd z y\n", p[2])
	}

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11171121114516" {
		t.Fatalf("got %q, want %q", got, "11171121114516")
	}
}

func TestAllRegisters2021Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2021, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2021, 25, 1)")
	}

	input := strings.Join([]string{
		"v...>>.vv>",
		".vv>>.vv..",
		">>.>v>...v",
		">>v>>.>.v.",
		"v>v.vv.v..",
		">.>>..v...",
		".vv..>.>v.",
		"v.v..>>v.v",
		"....v..v.>",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "58" {
		t.Fatalf("got %q, want %q", got, "58")
	}
}

func TestAllRegisters2022Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 1, 1)")
	}

	input := "1000\n2000\n3000\n\n4000\n\n5000\n6000\n\n7000\n8000\n9000\n\n10000\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24000" {
		t.Fatalf("got %q, want %q", got, "24000")
	}
}

func TestAllRegisters2022Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 1, 2)")
	}

	input := "1000\n2000\n3000\n\n4000\n\n5000\n6000\n\n7000\n8000\n9000\n\n10000\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45000" {
		t.Fatalf("got %q, want %q", got, "45000")
	}
}

func TestAllRegisters2022Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 2, 1)")
	}

	input := "A Y\nB X\nC Z\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "15" {
		t.Fatalf("got %q, want %q", got, "15")
	}
}

func TestAllRegisters2022Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 2, 2)")
	}

	input := "A Y\nB X\nC Z\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "12" {
		t.Fatalf("got %q, want %q", got, "12")
	}
}

func TestAllRegisters2022Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 3, 1)")
	}

	input := "vJrwpWtwJgWrhcsFMMfFFhFp\n" +
		"jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL\n" +
		"PmmdzqPrVvPwwTWBwg\n" +
		"wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn\n" +
		"ttgJtRGJQctTZtZT\n" +
		"CrZsJsPPZsGzwwsLwLmpwMDw\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "157" {
		t.Fatalf("got %q, want %q", got, "157")
	}
}

func TestAllRegisters2022Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 3, 2)")
	}

	input := "vJrwpWtwJgWrhcsFMMfFFhFp\n" +
		"jqHRNqRjqzjGDLGLrsFMfFZSrLrFZsSL\n" +
		"PmmdzqPrVvPwwTWBwg\n" +
		"wMqvLMZHhHMvwLHjbvcjnnSBnvTQFn\n" +
		"ttgJtRGJQctTZtZT\n" +
		"CrZsJsPPZsGzwwsLwLmpwMDw\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "70" {
		t.Fatalf("got %q, want %q", got, "70")
	}
}

func TestAllRegisters2022Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 4, 1)")
	}

	input := "2-4,6-8\n" +
		"2-3,4-5\n" +
		"5-7,7-9\n" +
		"2-8,3-7\n" +
		"6-6,4-6\n" +
		"2-6,4-8\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2022Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 4, 2)")
	}

	input := "2-4,6-8\n" +
		"2-3,4-5\n" +
		"5-7,7-9\n" +
		"2-8,3-7\n" +
		"6-6,4-6\n" +
		"2-6,4-8\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2022Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 5, 1)")
	}

	input := "    [D]    \n" +
		"[N] [C]    \n" +
		"[Z] [M] [P]\n" +
		" 1   2   3 \n" +
		"\n" +
		"move 1 from 2 to 1\n" +
		"move 3 from 1 to 3\n" +
		"move 2 from 2 to 1\n" +
		"move 1 from 1 to 2\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "CMZ" {
		t.Fatalf("got %q, want %q", got, "CMZ")
	}
}

func TestAllRegisters2022Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 5, 2)")
	}

	input := "    [D]    \n" +
		"[N] [C]    \n" +
		"[Z] [M] [P]\n" +
		" 1   2   3 \n" +
		"\n" +
		"move 1 from 2 to 1\n" +
		"move 3 from 1 to 3\n" +
		"move 2 from 2 to 1\n" +
		"move 1 from 1 to 2\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "MCD" {
		t.Fatalf("got %q, want %q", got, "MCD")
	}
}

func TestAllRegisters2022Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 6, 1)")
	}

	got, err := fn(context.Background(), "mjqjpqmgbljsphdztnvjfqwrcgsmlb\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2022Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 6, 2)")
	}

	got, err := fn(context.Background(), "mjqjpqmgbljsphdztnvjfqwrcgsmlb\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19" {
		t.Fatalf("got %q, want %q", got, "19")
	}
}

func TestAllRegisters2022Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 7, 1)")
	}

	input := "$ cd /\n" +
		"$ ls\n" +
		"dir a\n" +
		"14848514 b.txt\n" +
		"8504156 c.dat\n" +
		"dir d\n" +
		"$ cd a\n" +
		"$ ls\n" +
		"dir e\n" +
		"29116 f\n" +
		"2557 g\n" +
		"62596 h.lst\n" +
		"$ cd e\n" +
		"$ ls\n" +
		"584 i\n" +
		"$ cd ..\n" +
		"$ cd ..\n" +
		"$ cd d\n" +
		"$ ls\n" +
		"4060174 j\n" +
		"8033020 d.log\n" +
		"5626152 d.ext\n" +
		"7214296 k\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "95437" {
		t.Fatalf("got %q, want %q", got, "95437")
	}
}

func TestAllRegisters2022Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 7, 2)")
	}

	input := "$ cd /\n" +
		"$ ls\n" +
		"dir a\n" +
		"14848514 b.txt\n" +
		"8504156 c.dat\n" +
		"dir d\n" +
		"$ cd a\n" +
		"$ ls\n" +
		"dir e\n" +
		"29116 f\n" +
		"2557 g\n" +
		"62596 h.lst\n" +
		"$ cd e\n" +
		"$ ls\n" +
		"584 i\n" +
		"$ cd ..\n" +
		"$ cd ..\n" +
		"$ cd d\n" +
		"$ ls\n" +
		"4060174 j\n" +
		"8033020 d.log\n" +
		"5626152 d.ext\n" +
		"7214296 k\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24933642" {
		t.Fatalf("got %q, want %q", got, "24933642")
	}
}

func TestAllRegisters2022Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 8, 1)")
	}

	input := "30373\n25512\n65332\n33549\n35390\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestAllRegisters2022Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 8, 2)")
	}

	input := "30373\n25512\n65332\n33549\n35390\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2022Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 9, 1)")
	}

	input := "R 4\nU 4\nL 3\nD 1\nR 4\nD 1\nL 5\nR 2\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2022Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 9, 2)")
	}

	input := "R 5\nU 8\nL 8\nD 3\nR 17\nD 10\nL 25\nU 20\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "36" {
		t.Fatalf("got %q, want %q", got, "36")
	}
}

func TestAllRegisters2022Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 10, 1)")
	}

	input := strings.Repeat("addx 1\n", 9) + "addx 5\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "200" {
		t.Fatalf("got %q, want %q", got, "200")
	}
}

func TestAllRegisters2022Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 10, 2)")
	}

	// Render "FFFFFFFF" across 240 CRT cycles:
	// Row 0: ####. repeated 8 times (X starts at 1, resets to -1 for row 1).
	// Rows 1,3,4,5: #.... repeated 8 times.
	// Row 2: ###.. repeated 8 times.
	var b strings.Builder
	// Row 0 (cells 0..7): ####.
	for c := 0; c < 7; c++ {
		b.WriteString("addx 1\nnoop\naddx 4\n")
	}
	b.WriteString("addx 1\nnoop\naddx -38\n")
	// Row 1 (cells 0..7): #....
	for c := 0; c < 7; c++ {
		b.WriteString("noop\nnoop\nnoop\naddx 5\n")
	}
	b.WriteString("noop\nnoop\nnoop\naddx -33\n")
	// Row 2 (cells 0..7): ###..
	for c := 0; c < 7; c++ {
		b.WriteString("noop\nnoop\nnoop\naddx 5\n")
	}
	b.WriteString("noop\nnoop\nnoop\naddx -37\n")
	// Rows 3..5 (cells 0..7): #....
	for r := 3; r <= 5; r++ {
		for c := 0; c < 7; c++ {
			b.WriteString("noop\nnoop\nnoop\naddx 5\n")
		}
		b.WriteString("noop\nnoop\nnoop\naddx -35\n")
	}

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "FFFFFFFF" {
		t.Fatalf("got %q, want %q", got, "FFFFFFFF")
	}
}

func TestAllRegisters2022Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 11, 1)")
	}

	input := strings.Join([]string{
		"Monkey 0:",
		"  Starting items: 79, 98",
		"  Operation: new = old * 19",
		"  Test: divisible by 23",
		"    If true: throw to monkey 2",
		"    If false: throw to monkey 3",
		"",
		"Monkey 1:",
		"  Starting items: 54, 65, 75, 74",
		"  Operation: new = old + 6",
		"  Test: divisible by 19",
		"    If true: throw to monkey 2",
		"    If false: throw to monkey 0",
		"",
		"Monkey 2:",
		"  Starting items: 79, 60, 97",
		"  Operation: new = old * old",
		"  Test: divisible by 13",
		"    If true: throw to monkey 1",
		"    If false: throw to monkey 3",
		"",
		"Monkey 3:",
		"  Starting items: 74",
		"  Operation: new = old + 3",
		"  Test: divisible by 17",
		"    If true: throw to monkey 0",
		"    If false: throw to monkey 1",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10605" {
		t.Fatalf("got %q, want %q", got, "10605")
	}
}

func TestAllRegisters2022Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 11, 2)")
	}

	input := strings.Join([]string{
		"Monkey 0:",
		"  Starting items: 79, 98",
		"  Operation: new = old * 19",
		"  Test: divisible by 23",
		"    If true: throw to monkey 2",
		"    If false: throw to monkey 3",
		"",
		"Monkey 1:",
		"  Starting items: 54, 65, 75, 74",
		"  Operation: new = old + 6",
		"  Test: divisible by 19",
		"    If true: throw to monkey 2",
		"    If false: throw to monkey 0",
		"",
		"Monkey 2:",
		"  Starting items: 79, 60, 97",
		"  Operation: new = old * old",
		"  Test: divisible by 13",
		"    If true: throw to monkey 1",
		"    If false: throw to monkey 3",
		"",
		"Monkey 3:",
		"  Starting items: 74",
		"  Operation: new = old + 3",
		"  Test: divisible by 17",
		"    If true: throw to monkey 0",
		"    If false: throw to monkey 1",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2713310158" {
		t.Fatalf("got %q, want %q", got, "2713310158")
	}
}

func TestAllRegisters2022Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 12, 1)")
	}

	input := strings.Join([]string{
		"Sabqponm",
		"abcryxxl",
		"accszExk",
		"acctuvwj",
		"abdefghi",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2022Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 12, 2)")
	}

	input := strings.Join([]string{
		"Sabqponm",
		"abcryxxl",
		"accszExk",
		"acctuvwj",
		"abdefghi",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "29" {
		t.Fatalf("got %q, want %q", got, "29")
	}
}

func TestAllRegisters2022Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 13, 1)")
	}

	input := strings.Join([]string{
		"[1,1,3,1,1]",
		"[1,1,5,1,1]",
		"",
		"[[1],[2,3,4]]",
		"[[1],4]",
		"",
		"[9]",
		"[[8,7,6]]",
		"",
		"[[4,4],4,4]",
		"[[4,4],4,4,4]",
		"",
		"[7,7,7,7]",
		"[7,7,7]",
		"",
		"[]",
		"[3]",
		"",
		"[[[]]]",
		"[[]]",
		"",
		"[1,[2,[3,[4,[5,6,7]]]],8,9]",
		"[1,[2,[3,[4,[5,6,0]]]],8,9]",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2022Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 13, 2)")
	}

	input := strings.Join([]string{
		"[1,1,3,1,1]",
		"[1,1,5,1,1]",
		"",
		"[[1],[2,3,4]]",
		"[[1],4]",
		"",
		"[9]",
		"[[8,7,6]]",
		"",
		"[[4,4],4,4]",
		"[[4,4],4,4,4]",
		"",
		"[7,7,7,7]",
		"[7,7,7]",
		"",
		"[]",
		"[3]",
		"",
		"[[[]]]",
		"[[]]",
		"",
		"[1,[2,[3,[4,[5,6,7]]]],8,9]",
		"[1,[2,[3,[4,[5,6,0]]]],8,9]",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "140" {
		t.Fatalf("got %q, want %q", got, "140")
	}
}

func TestAllRegisters2022Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 14, 1)")
	}

	input := strings.Join([]string{
		"498,4 -> 498,6 -> 496,6",
		"503,4 -> 502,4 -> 502,9 -> 494,9",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}

func TestAllRegisters2022Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 14, 2)")
	}

	input := strings.Join([]string{
		"498,4 -> 498,6 -> 496,6",
		"503,4 -> 502,4 -> 502,9 -> 494,9",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "93" {
		t.Fatalf("got %q, want %q", got, "93")
	}
}

func TestAllRegisters2022Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 15, 1)")
	}

	input := strings.Join([]string{
		"Sensor at x=0, y=2000000: closest beacon is at x=3, y=2000000",
		"Sensor at x=4, y=2000002: closest beacon is at x=4, y=2000006",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2022Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 15, 2)")
	}

	got, err := fn(context.Background(), "Sensor at x=0, y=0: closest beacon is at x=4000000, y=3999999\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16000004000000" {
		t.Fatalf("got %q, want %q", got, "16000004000000")
	}
}

func TestAllRegisters2022Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 16, 1)")
	}

	input := strings.Join([]string{
		"Valve AA has flow rate=0; tunnel leads to valve BB",
		"Valve BB has flow rate=5; tunnel leads to valve AA",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "140" {
		t.Fatalf("got %q, want %q", got, "140")
	}
}

func TestAllRegisters2022Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 16, 2)")
	}

	input := strings.Join([]string{
		"Valve AA has flow rate=0; tunnel leads to valve BB",
		"Valve BB has flow rate=5; tunnel leads to valve AA",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "120" {
		t.Fatalf("got %q, want %q", got, "120")
	}
}

func TestAllRegisters2022Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 17, 1)")
	}

	got, err := fn(context.Background(), ">>><<><>><<<>><>>><<<>>><<<><<<>><>><<>>\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3068" {
		t.Fatalf("got %q, want %q", got, "3068")
	}
}

func TestAllRegisters2022Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 17, 2)")
	}

	got, err := fn(context.Background(), ">>><<><>><<<>><>>><<<>>><<<><<<>><>><<>>\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1514285714288" {
		t.Fatalf("got %q, want %q", got, "1514285714288")
	}
}

func TestAllRegisters2022Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 18, 1)")
	}

	input := strings.Join([]string{
		"2,2,2",
		"1,2,2",
		"3,2,2",
		"2,1,2",
		"2,3,2",
		"2,2,1",
		"2,2,3",
		"2,2,4",
		"2,2,6",
		"1,2,5",
		"3,2,5",
		"2,1,5",
		"2,3,5",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "64" {
		t.Fatalf("got %q, want %q", got, "64")
	}
}

func TestAllRegisters2022Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 18, 2)")
	}

	input := strings.Join([]string{
		"2,2,2",
		"1,2,2",
		"3,2,2",
		"2,1,2",
		"2,3,2",
		"2,2,1",
		"2,2,3",
		"2,2,4",
		"2,2,6",
		"1,2,5",
		"3,2,5",
		"2,1,5",
		"2,3,5",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "58" {
		t.Fatalf("got %q, want %q", got, "58")
	}
}

func TestAllRegisters2022Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 19, 1)")
	}

	input := strings.Join([]string{
		"Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		"Blueprint 2: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33" {
		t.Fatalf("got %q, want %q", got, "33")
	}
}

func TestAllRegisters2022Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 19, 2)")
	}

	input := strings.Join([]string{
		"Blueprint 1: Each ore robot costs 4 ore. Each clay robot costs 2 ore. Each obsidian robot costs 3 ore and 14 clay. Each geode robot costs 2 ore and 7 obsidian.",
		"Blueprint 2: Each ore robot costs 2 ore. Each clay robot costs 3 ore. Each obsidian robot costs 3 ore and 8 clay. Each geode robot costs 3 ore and 12 obsidian.",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3472" {
		t.Fatalf("got %q, want %q", got, "3472")
	}
}

func TestAllRegisters2022Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 20, 1)")
	}

	input := strings.Join([]string{
		"1",
		"2",
		"-3",
		"3",
		"-2",
		"0",
		"4",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2022Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 20, 2)")
	}

	input := strings.Join([]string{
		"1",
		"2",
		"-3",
		"3",
		"-2",
		"0",
		"4",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1623178306" {
		t.Fatalf("got %q, want %q", got, "1623178306")
	}
}

func TestAllRegisters2022Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 21, 1)")
	}

	input := strings.Join([]string{
		"root: pppw + sjmn",
		"dbpl: 5",
		"cczh: sllz + lgvd",
		"zczc: 2",
		"ptdq: humn - dvpt",
		"dvpt: 3",
		"lfqf: 4",
		"humn: 5",
		"ljgn: 2",
		"sjmn: drzm * dbpl",
		"sllz: 4",
		"pppw: cczh / lfqf",
		"lgvd: ljgn * ptdq",
		"drzm: hmdt - zczc",
		"hmdt: 32",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "152" {
		t.Fatalf("got %q, want %q", got, "152")
	}
}

func TestAllRegisters2022Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 21, 2)")
	}

	input := strings.Join([]string{
		"root: pppw + sjmn",
		"dbpl: 5",
		"cczh: sllz + lgvd",
		"zczc: 2",
		"ptdq: humn - dvpt",
		"dvpt: 3",
		"lfqf: 4",
		"humn: 5",
		"ljgn: 2",
		"sjmn: drzm * dbpl",
		"sllz: 4",
		"pppw: cczh / lfqf",
		"lgvd: ljgn * ptdq",
		"drzm: hmdt - zczc",
		"hmdt: 32",
	}, "\n")

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "301" {
		t.Fatalf("got %q, want %q", got, "301")
	}
}

func TestAllRegisters2022Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 22, 1)")
	}

	input := "" +
		"        ...#\n" +
		"        .#..\n" +
		"        #...\n" +
		"        ....\n" +
		"...#.......#\n" +
		"........#...\n" +
		"..#....#....\n" +
		"..........#.\n" +
		"        ...#....\n" +
		"        .....#..\n" +
		"        .#......\n" +
		"        ......#.\n" +
		"\n" +
		"10R5L5R10L4R5L5\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6032" {
		t.Fatalf("got %q, want %q", got, "6032")
	}
}

func TestAllRegisters2022Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 22, 2)")
	}

	input := "" +
		"        ...#\n" +
		"        .#..\n" +
		"        #...\n" +
		"        ....\n" +
		"...#.......#\n" +
		"........#...\n" +
		"..#....#....\n" +
		"..........#.\n" +
		"        ...#....\n" +
		"        .....#..\n" +
		"        .#......\n" +
		"        ......#.\n" +
		"\n" +
		"10R5L5R10L4R5L5\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5031" {
		t.Fatalf("got %q, want %q", got, "5031")
	}
}

func TestAllRegisters2022Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 23, 1)")
	}

	input := "" +
		"....#..\n" +
		"..###.#\n" +
		"#...#.#\n" +
		".#...##\n" +
		"#.###..\n" +
		"##.#.##\n" +
		".#..#..\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "110" {
		t.Fatalf("got %q, want %q", got, "110")
	}
}

func TestAllRegisters2022Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 23, 2)")
	}

	input := "" +
		"....#..\n" +
		"..###.#\n" +
		"#...#.#\n" +
		".#...##\n" +
		"#.###..\n" +
		"##.#.##\n" +
		".#..#..\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "20" {
		t.Fatalf("got %q, want %q", got, "20")
	}
}

func TestAllRegisters2022Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 24, 1)")
	}

	input := "" +
		"#.######\n" +
		"#>>.<^<#\n" +
		"#.<..<<#\n" +
		"#>v.><>#\n" +
		"#<^v^^>#\n" +
		"######.#\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18" {
		t.Fatalf("got %q, want %q", got, "18")
	}
}

func TestAllRegisters2022Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 24, 2)")
	}

	input := "" +
		"#.######\n" +
		"#>>.<^<#\n" +
		"#.<..<<#\n" +
		"#>v.><>#\n" +
		"#<^v^^>#\n" +
		"######.#\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "54" {
		t.Fatalf("got %q, want %q", got, "54")
	}
}

func TestAllRegisters2022Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2022, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2022, 25, 1)")
	}

	input := "" +
		"1=-0-2\n" +
		"12111\n" +
		"2=0=\n" +
		"21\n" +
		"2=01\n" +
		"111\n" +
		"20012\n" +
		"112\n" +
		"1=-1=\n" +
		"1-12\n" +
		"12\n" +
		"1=\n" +
		"122\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2=-1=0" {
		t.Fatalf("got %q, want %q", got, "2=-1=0")
	}
}

func TestAllRegisters2023Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 1, 1)")
	}

	input := "1abc2\npqr3stu8vwx\na1b2c3d4e5f\ntreb7uchet\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "142" {
		t.Fatalf("got %q, want %q", got, "142")
	}
}

func TestAllRegisters2023Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 1, 2)")
	}

	input := "two1nine\neightwothree\nabcone2threexyz\nxtwone3four\n4nineeightseven2\nzoneight234\n7pqrstsixteen\n"
	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "281" {
		t.Fatalf("got %q, want %q", got, "281")
	}
}

func TestAllRegisters2023Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 2, 1)")
	}

	input := "" +
		"Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green\n" +
		"Game 2: 1 blue, 2 green; 3 green, 4 blue, 1 red; 1 green, 1 blue\n" +
		"Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red\n" +
		"Game 4: 1 green, 3 red, 6 blue; 3 green, 6 red; 3 green, 15 blue, 14 red\n" +
		"Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2023Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 2, 2)")
	}

	input := "" +
		"Game 1: 3 blue, 4 red; 1 red, 2 green, 6 blue; 2 green\n" +
		"Game 2: 1 blue, 2 green; 3 green, 4 blue, 1 red; 1 green, 1 blue\n" +
		"Game 3: 8 green, 6 blue, 20 red; 5 blue, 4 red, 13 green; 5 green, 1 red\n" +
		"Game 4: 1 green, 3 red, 6 blue; 3 green, 6 red; 3 green, 15 blue, 14 red\n" +
		"Game 5: 6 red, 1 blue, 3 green; 2 blue, 1 red, 2 green\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2286" {
		t.Fatalf("got %q, want %q", got, "2286")
	}
}

func TestAllRegisters2023Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 3, 1)")
	}

	input := "" +
		"467..114..\n" +
		"...*......\n" +
		"..35..633.\n" +
		"......#...\n" +
		"617*......\n" +
		".....+.58.\n" +
		"..592.....\n" +
		"......755.\n" +
		"...$.*....\n" +
		".664.598..\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4361" {
		t.Fatalf("got %q, want %q", got, "4361")
	}
}

func TestAllRegisters2023Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 3, 2)")
	}

	input := "" +
		"467..114..\n" +
		"...*......\n" +
		"..35..633.\n" +
		"......#...\n" +
		"617*......\n" +
		".....+.58.\n" +
		"..592.....\n" +
		"......755.\n" +
		"...$.*....\n" +
		".664.598..\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "467835" {
		t.Fatalf("got %q, want %q", got, "467835")
	}
}

func TestAllRegisters2023Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 4, 1)")
	}

	input := "" +
		"Card 1: 41 48 83 86 17 | 83 86  6 31 17  9 48 53\n" +
		"Card 2: 13 32 20 16 61 | 61 30 68 82 17 32 24 19\n" +
		"Card 3:  1 21 53 59 44 | 69 82 63 72 16 21 14  1\n" +
		"Card 4: 41 92 73 84 69 | 59 84 76 51 58  5 54 83\n" +
		"Card 5: 87 83 26 28 32 | 88 30 70 12 93 22 82 36\n" +
		"Card 6: 31 18 13 56 72 | 74 77 10 23 35 67 36 11\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2023Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 4, 2)")
	}

	input := "" +
		"Card 1: 41 48 83 86 17 | 83 86  6 31 17  9 48 53\n" +
		"Card 2: 13 32 20 16 61 | 61 30 68 82 17 32 24 19\n" +
		"Card 3:  1 21 53 59 44 | 69 82 63 72 16 21 14  1\n" +
		"Card 4: 41 92 73 84 69 | 59 84 76 51 58  5 54 83\n" +
		"Card 5: 87 83 26 28 32 | 88 30 70 12 93 22 82 36\n" +
		"Card 6: 31 18 13 56 72 | 74 77 10 23 35 67 36 11\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "30" {
		t.Fatalf("got %q, want %q", got, "30")
	}
}

func TestAllRegisters2023Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 5, 1)")
	}

	input := "" +
		"seeds: 79 14 55 13\n" +
		"\n" +
		"seed-to-soil map:\n" +
		"50 98 2\n" +
		"52 50 48\n" +
		"\n" +
		"soil-to-fertilizer map:\n" +
		"0 15 37\n" +
		"37 52 2\n" +
		"39 0 15\n" +
		"\n" +
		"fertilizer-to-water map:\n" +
		"49 53 8\n" +
		"0 11 42\n" +
		"42 0 7\n" +
		"57 7 4\n" +
		"\n" +
		"water-to-light map:\n" +
		"88 18 7\n" +
		"18 25 70\n" +
		"\n" +
		"light-to-temperature map:\n" +
		"45 77 23\n" +
		"81 45 19\n" +
		"68 64 13\n" +
		"\n" +
		"temperature-to-humidity map:\n" +
		"0 69 1\n" +
		"1 0 69\n" +
		"\n" +
		"humidity-to-location map:\n" +
		"60 56 37\n" +
		"56 93 4\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35" {
		t.Fatalf("got %q, want %q", got, "35")
	}
}

func TestAllRegisters2023Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 5, 2)")
	}

	input := "" +
		"seeds: 79 14 55 13\n" +
		"\n" +
		"seed-to-soil map:\n" +
		"50 98 2\n" +
		"52 50 48\n" +
		"\n" +
		"soil-to-fertilizer map:\n" +
		"0 15 37\n" +
		"37 52 2\n" +
		"39 0 15\n" +
		"\n" +
		"fertilizer-to-water map:\n" +
		"49 53 8\n" +
		"0 11 42\n" +
		"42 0 7\n" +
		"57 7 4\n" +
		"\n" +
		"water-to-light map:\n" +
		"88 18 7\n" +
		"18 25 70\n" +
		"\n" +
		"light-to-temperature map:\n" +
		"45 77 23\n" +
		"81 45 19\n" +
		"68 64 13\n" +
		"\n" +
		"temperature-to-humidity map:\n" +
		"0 69 1\n" +
		"1 0 69\n" +
		"\n" +
		"humidity-to-location map:\n" +
		"60 56 37\n" +
		"56 93 4\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "46" {
		t.Fatalf("got %q, want %q", got, "46")
	}
}

func TestAllRegisters2023Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 6, 1)")
	}

	input := "" +
		"Time:      7  15   30\n" +
		"Distance:  9  40  200\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "288" {
		t.Fatalf("got %q, want %q", got, "288")
	}
}

func TestAllRegisters2023Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 6, 2)")
	}

	input := "" +
		"Time:      7  15   30\n" +
		"Distance:  9  40  200\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "71503" {
		t.Fatalf("got %q, want %q", got, "71503")
	}
}

func TestAllRegisters2023Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 7, 1)")
	}

	input := "" +
		"32T3K 765\n" +
		"T55J5 684\n" +
		"KK677 28\n" +
		"KTJJT 220\n" +
		"QQQJA 483\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6440" {
		t.Fatalf("got %q, want %q", got, "6440")
	}
}

func TestAllRegisters2023Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 7, 2)")
	}

	input := "" +
		"32T3K 765\n" +
		"T55J5 684\n" +
		"KK677 28\n" +
		"KTJJT 220\n" +
		"QQQJA 483\n"

	got, err := fn(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5905" {
		t.Fatalf("got %q, want %q", got, "5905")
	}
}

func TestAllRegisters2023Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 8, 1)")
	}

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "sample 1",
			input: "" +
				"RL\n\n" +
				"AAA = (BBB, CCC)\n" +
				"BBB = (DDD, EEE)\n" +
				"CCC = (ZZZ, GGG)\n" +
				"DDD = (DDD, DDD)\n" +
				"EEE = (EEE, EEE)\n" +
				"GGG = (GGG, GGG)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
			want: "2",
		},
		{
			name: "sample 2",
			input: "" +
				"LLR\n\n" +
				"AAA = (BBB, BBB)\n" +
				"BBB = (AAA, ZZZ)\n" +
				"ZZZ = (ZZZ, ZZZ)\n",
			want: "6",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fn(context.Background(), tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAllRegisters2023Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 8, 2)")
	}

	sample := "" +
		"LR\n\n" +
		"11A = (11B, XXX)\n" +
		"11B = (XXX, 11Z)\n" +
		"11Z = (11B, XXX)\n" +
		"22A = (22B, XXX)\n" +
		"22B = (22C, 22C)\n" +
		"22C = (22Z, 22Z)\n" +
		"22Z = (22B, 22B)\n" +
		"XXX = (XXX, XXX)\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2023Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 9, 1)")
	}

	sample := "" +
		"0 3 6 9 12 15\n" +
		"1 3 6 10 15 21\n" +
		"10 13 16 21 30 45\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "114" {
		t.Fatalf("got %q, want %q", got, "114")
	}
}

func TestAllRegisters2023Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 9, 2)")
	}

	sample := "" +
		"0 3 6 9 12 15\n" +
		"1 3 6 10 15 21\n" +
		"10 13 16 21 30 45\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2023Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 10, 1)")
	}

	sample := "" +
		"7-F7-\n" +
		".FJ|7\n" +
		"SJLL7\n" +
		"|F--J\n" +
		"LJ.LJ\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "8" {
		t.Fatalf("got %q, want %q", got, "8")
	}
}

func TestAllRegisters2023Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 10, 2)")
	}

	sample := "" +
		"FF7FSF7F7F7F7F7F---7\n" +
		"L|LJ||||||||||||F--J\n" +
		"FL-7LJLJ||||||LJL-77\n" +
		"F--JF--7||LJLJ7F7FJ-\n" +
		"L---JF-JLJ.||-FJLJJ7\n" +
		"|F|F-JF---7F7-L7L|7|\n" +
		"|FFJF7L7F-JF7|JL---7\n" +
		"7-L-JL7||F7|L7F-7F7|\n" +
		"L.L7LFJ|||||FJL7||LJ\n" +
		"L7JLJL-JLJLJL--JLJ.L\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10" {
		t.Fatalf("got %q, want %q", got, "10")
	}
}

func TestAllRegisters2023Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 11, 1)")
	}

	sample := "" +
		"...#......\n" +
		".......#..\n" +
		"#.........\n" +
		"..........\n" +
		"......#...\n" +
		".#........\n" +
		".........#\n" +
		"..........\n" +
		".......#..\n" +
		"#...#.....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "374" {
		t.Fatalf("got %q, want %q", got, "374")
	}
}

func TestAllRegisters2023Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 11, 2)")
	}

	sample := "" +
		"...#......\n" +
		".......#..\n" +
		"#.........\n" +
		"..........\n" +
		"......#...\n" +
		".#........\n" +
		".........#\n" +
		"..........\n" +
		".......#..\n" +
		"#...#.....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "82000210" {
		t.Fatalf("got %q, want %q", got, "82000210")
	}
}

func TestAllRegisters2023Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 12, 1)")
	}

	sample := "" +
		"???.### 1,1,3\n" +
		".??..??...?##. 1,1,3\n" +
		"?#?#?#?#?#?#?#? 1,3,1,6\n" +
		"????.#...#... 4,1,1\n" +
		"????.######..#####. 1,6,5\n" +
		"?###???????? 3,2,1\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestAllRegisters2023Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 12, 2)")
	}

	sample := "" +
		"???.### 1,1,3\n" +
		".??..??...?##. 1,1,3\n" +
		"?#?#?#?#?#?#?#? 1,3,1,6\n" +
		"????.#...#... 4,1,1\n" +
		"????.######..#####. 1,6,5\n" +
		"?###???????? 3,2,1\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "525152" {
		t.Fatalf("got %q, want %q", got, "525152")
	}
}

func TestAllRegisters2023Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 13, 1)")
	}

	sample := "" +
		"#.##..##.\n" +
		"..#.##.#.\n" +
		"##......#\n" +
		"##......#\n" +
		"..#.##.#.\n" +
		"..##..##.\n" +
		"#.#.##.#.\n" +
		"\n" +
		"#...##..#\n" +
		"#....#..#\n" +
		"..##..###\n" +
		"#####.##.\n" +
		"#####.##.\n" +
		"..##..###\n" +
		"#....#..#\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "405" {
		t.Fatalf("got %q, want %q", got, "405")
	}
}

func TestAllRegisters2023Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 13, 2)")
	}

	sample := "" +
		"#.##..##.\n" +
		"..#.##.#.\n" +
		"##......#\n" +
		"##......#\n" +
		"..#.##.#.\n" +
		"..##..##.\n" +
		"#.#.##.#.\n" +
		"\n" +
		"#...##..#\n" +
		"#....#..#\n" +
		"..##..###\n" +
		"#####.##.\n" +
		"#####.##.\n" +
		"..##..###\n" +
		"#....#..#\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "400" {
		t.Fatalf("got %q, want %q", got, "400")
	}
}

func TestAllRegisters2023Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 14, 1)")
	}

	sample := "" +
		"O....#....\n" +
		"O.OO#....#\n" +
		".....##...\n" +
		"OO.#O....O\n" +
		".O.....O#.\n" +
		"O.#..O.#.#\n" +
		"..O..#O..O\n" +
		".......O..\n" +
		"#....###..\n" +
		"#OO..#....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "136" {
		t.Fatalf("got %q, want %q", got, "136")
	}
}

func TestAllRegisters2023Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 14, 2)")
	}

	sample := "" +
		"O....#....\n" +
		"O.OO#....#\n" +
		".....##...\n" +
		"OO.#O....O\n" +
		".O.....O#.\n" +
		"O.#..O.#.#\n" +
		"..O..#O..O\n" +
		".......O..\n" +
		"#....###..\n" +
		"#OO..#....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "64" {
		t.Fatalf("got %q, want %q", got, "64")
	}
}

func TestAllRegisters2023Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 15, 1)")
	}

	sample := "rn=1,cm-,qp=3,cm=2,qp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1320" {
		t.Fatalf("got %q, want %q", got, "1320")
	}
}

func TestAllRegisters2023Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 15, 2)")
	}

	sample := "rn=1,cm-,qp=3,cm=2,qp-,pc=4,ot=9,ab=5,pc-,pc=6,ot=7\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "145" {
		t.Fatalf("got %q, want %q", got, "145")
	}
}

func TestAllRegisters2023Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 16, 1)")
	}

	sample := "" +
		`.|...\....` + "\n" +
		`|.-.\.....` + "\n" +
		`.....|-...` + "\n" +
		`........|.` + "\n" +
		`..........` + "\n" +
		`.........\` + "\n" +
		`..../.\\..` + "\n" +
		`.-.-/..|..` + "\n" +
		`.|....-|.\` + "\n" +
		`..//.|....` + "\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "46" {
		t.Fatalf("got %q, want %q", got, "46")
	}
}

func TestAllRegisters2023Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 16, 2)")
	}

	sample := "" +
		`.|...\....` + "\n" +
		`|.-.\.....` + "\n" +
		`.....|-...` + "\n" +
		`........|.` + "\n" +
		`..........` + "\n" +
		`.........\` + "\n" +
		`..../.\\..` + "\n" +
		`.-.-/..|..` + "\n" +
		`.|....-|.\` + "\n" +
		`..//.|....` + "\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "51" {
		t.Fatalf("got %q, want %q", got, "51")
	}
}

func TestAllRegisters2023Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 17, 1)")
	}

	sample := "" +
		"2413432311323\n" +
		"3215453535623\n" +
		"3255245654254\n" +
		"3446585845452\n" +
		"4546657867536\n" +
		"1438598798454\n" +
		"4457876987766\n" +
		"3637877979653\n" +
		"4654967986887\n" +
		"4564679986453\n" +
		"1224686865563\n" +
		"2546548887735\n" +
		"4322674655533\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "102" {
		t.Fatalf("got %q, want %q", got, "102")
	}
}

func TestAllRegisters2023Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 17, 2)")
	}

	sample1 := "" +
		"2413432311323\n" +
		"3215453535623\n" +
		"3255245654254\n" +
		"3446585845452\n" +
		"4546657867536\n" +
		"1438598798454\n" +
		"4457876987766\n" +
		"3637877979653\n" +
		"4654967986887\n" +
		"4564679986453\n" +
		"1224686865563\n" +
		"2546548887735\n" +
		"4322674655533\n"

	got1, err := fn(context.Background(), sample1)
	if err != nil {
		t.Fatalf("unexpected error for sample 1: %v", err)
	}
	if got1 != "94" {
		t.Fatalf("sample 1: got %q, want %q", got1, "94")
	}

	sample2 := "" +
		"111111111111\n" +
		"999999999991\n" +
		"999999999991\n" +
		"999999999991\n" +
		"999999999991\n"

	got2, err := fn(context.Background(), sample2)
	if err != nil {
		t.Fatalf("unexpected error for sample 2: %v", err)
	}
	if got2 != "71" {
		t.Fatalf("sample 2: got %q, want %q", got2, "71")
	}
}

func TestAllRegisters2023Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 18, 1)")
	}

	sample := "" +
		"R 6 (#70c710)\n" +
		"D 5 (#0dc571)\n" +
		"L 2 (#5713f0)\n" +
		"D 2 (#d2c081)\n" +
		"R 2 (#59c680)\n" +
		"D 2 (#411b91)\n" +
		"L 5 (#8ceee2)\n" +
		"U 2 (#caa173)\n" +
		"L 1 (#1b58a2)\n" +
		"U 2 (#caa171)\n" +
		"R 2 (#7807d2)\n" +
		"U 3 (#a77fa3)\n" +
		"L 2 (#015232)\n" +
		"U 2 (#7a21e3)\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "62" {
		t.Fatalf("got %q, want %q", got, "62")
	}
}

func TestAllRegisters2023Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 18, 2)")
	}

	sample := "" +
		"R 6 (#70c710)\n" +
		"D 5 (#0dc571)\n" +
		"L 2 (#5713f0)\n" +
		"D 2 (#d2c081)\n" +
		"R 2 (#59c680)\n" +
		"D 2 (#411b91)\n" +
		"L 5 (#8ceee2)\n" +
		"U 2 (#caa173)\n" +
		"L 1 (#1b58a2)\n" +
		"U 2 (#caa171)\n" +
		"R 2 (#7807d2)\n" +
		"U 3 (#a77fa3)\n" +
		"L 2 (#015232)\n" +
		"U 2 (#7a21e3)\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "952408144115" {
		t.Fatalf("got %q, want %q", got, "952408144115")
	}
}

func TestAllRegisters2023Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 19, 1)")
	}

	sample := "" +
		"px{a<2006:qkq,m>2090:A,rfg}\n" +
		"pv{a>1716:R,A}\n" +
		"lnx{m>1548:A,A}\n" +
		"rfg{s<537:gd,x>2440:R,A}\n" +
		"qs{s>3448:A,lnx}\n" +
		"qkq{x<1416:A,crn}\n" +
		"crn{x>2662:A,R}\n" +
		"in{s<1351:px,qqz}\n" +
		"qqz{s>2770:qs,m<1801:hdj,R}\n" +
		"gd{a>3333:R,R}\n" +
		"hdj{m>838:A,pv}\n" +
		"\n" +
		"{x=787,m=2655,a=1222,s=2876}\n" +
		"{x=1679,m=44,a=2067,s=496}\n" +
		"{x=2036,m=264,a=79,s=2244}\n" +
		"{x=2461,m=1339,a=466,s=291}\n" +
		"{x=2127,m=1623,a=2188,s=1013}\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19114" {
		t.Fatalf("got %q, want %q", got, "19114")
	}
}

func TestAllRegisters2023Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 19, 2)")
	}

	sample := "" +
		"px{a<2006:qkq,m>2090:A,rfg}\n" +
		"pv{a>1716:R,A}\n" +
		"lnx{m>1548:A,A}\n" +
		"rfg{s<537:gd,x>2440:R,A}\n" +
		"qs{s>3448:A,lnx}\n" +
		"qkq{x<1416:A,crn}\n" +
		"crn{x>2662:A,R}\n" +
		"in{s<1351:px,qqz}\n" +
		"qqz{s>2770:qs,m<1801:hdj,R}\n" +
		"gd{a>3333:R,R}\n" +
		"hdj{m>838:A,pv}\n" +
		"\n" +
		"{x=787,m=2655,a=1222,s=2876}\n" +
		"{x=1679,m=44,a=2067,s=496}\n" +
		"{x=2036,m=264,a=79,s=2244}\n" +
		"{x=2461,m=1339,a=466,s=291}\n" +
		"{x=2127,m=1623,a=2188,s=1013}\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "167409079868000" {
		t.Fatalf("got %q, want %q", got, "167409079868000")
	}
}

func TestAllRegisters2023Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 20, 1)")
	}

	sample1 := "" +
		"broadcaster -> a, b, c\n" +
		"%a -> b\n" +
		"%b -> c\n" +
		"%c -> inv\n" +
		"&inv -> a\n"

	got1, err := fn(context.Background(), sample1)
	if err != nil {
		t.Fatalf("sample 1 unexpected error: %v", err)
	}
	if got1 != "32000000" {
		t.Fatalf("sample 1 got %q, want %q", got1, "32000000")
	}

	sample2 := "" +
		"broadcaster -> a\n" +
		"%a -> inv, con\n" +
		"&inv -> b\n" +
		"%b -> con\n" +
		"&con -> output\n"

	got2, err := fn(context.Background(), sample2)
	if err != nil {
		t.Fatalf("sample 2 unexpected error: %v", err)
	}
	if got2 != "11687500" {
		t.Fatalf("sample 2 got %q, want %q", got2, "11687500")
	}
}

func TestAllRegisters2023Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 20, 2)")
	}

	sample := "" +
		"broadcaster -> c0_b0, c1_b0\n" +
		"%c0_b0 -> c0_b1, c0_con\n" +
		"%c0_b1 -> c0_b2\n" +
		"%c0_b2 -> c0_b3\n" +
		"%c0_b3 -> c0_con\n" +
		"&c0_con -> c0_inv, c0_b0, c0_b1, c0_b2\n" +
		"&c0_inv -> final\n" +
		"%c1_b0 -> c1_b1, c1_con\n" +
		"%c1_b1 -> c1_b2, c1_con\n" +
		"%c1_b2 -> c1_b3, c1_con\n" +
		"%c1_b3 -> c1_con\n" +
		"&c1_con -> c1_inv, c1_b0\n" +
		"&c1_inv -> final\n" +
		"&final -> rx\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

func TestAllRegisters2023Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 21, 1)")
	}

	sample := "" +
		".....\n" +
		".....\n" +
		"..S..\n" +
		".....\n" +
		".....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2023Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 21, 2)")
	}

	sample := "" +
		".....\n" +
		".....\n" +
		"..S..\n" +
		".....\n" +
		".....\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "702322399865956" {
		t.Fatalf("got %q, want %q", got, "702322399865956")
	}
}

func TestAllRegisters2023Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 22, 1)")
	}

	sample := "" +
		"1,0,1~1,2,1\n" +
		"0,0,2~2,0,2\n" +
		"0,2,3~2,2,3\n" +
		"0,0,4~0,2,4\n" +
		"2,0,5~2,2,5\n" +
		"0,1,6~2,1,6\n" +
		"1,1,8~1,1,9\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2023Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 22, 2)")
	}

	sample := "" +
		"1,0,1~1,2,1\n" +
		"0,0,2~2,0,2\n" +
		"0,2,3~2,2,3\n" +
		"0,0,4~0,2,4\n" +
		"2,0,5~2,2,5\n" +
		"0,1,6~2,1,6\n" +
		"1,1,8~1,1,9\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2023Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 23, 1)")
	}

	sample := "" +
		"#.#####################\n" +
		"#.......#########...###\n" +
		"#######.#########.#.###\n" +
		"###.....#.>.>.###.#.###\n" +
		"###v#####.#v#.###.#.###\n" +
		"###.>...#.#.#.....#...#\n" +
		"###v###.#.#.#########.#\n" +
		"###...#.#.#.......#...#\n" +
		"#####.#.#.#######.#.###\n" +
		"#.....#.#.#.......#...#\n" +
		"#.#####.#.#.#########v#\n" +
		"#.#...#...#...###...>.#\n" +
		"#.#.#v#######v###.###v#\n" +
		"#...#.>.#...>.>.#.###.#\n" +
		"#####v#.#.###v#.#.###.#\n" +
		"#.....#...#...#.#.#...#\n" +
		"#.#########.###.#.#.###\n" +
		"#...###...#...#...#.###\n" +
		"###.###.#.###v#####v###\n" +
		"#...#...#.#.>.>.#.>.###\n" +
		"#.###.###.#.###.#.#v###\n" +
		"#.....###...###...#...#\n" +
		"#####################.#\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "94" {
		t.Fatalf("got %q, want %q", got, "94")
	}
}

func TestAllRegisters2023Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 23, 2)")
	}

	sample := "" +
		"#.#####################\n" +
		"#.......#########...###\n" +
		"#######.#########.#.###\n" +
		"###.....#.>.>.###.#.###\n" +
		"###v#####.#v#.###.#.###\n" +
		"###.>...#.#.#.....#...#\n" +
		"###v###.#.#.#########.#\n" +
		"###...#.#.#.......#...#\n" +
		"#####.#.#.#######.#.###\n" +
		"#.....#.#.#.......#...#\n" +
		"#.#####.#.#.#########v#\n" +
		"#.#...#...#...###...>.#\n" +
		"#.#.#v#######v###.###v#\n" +
		"#...#.>.#...>.>.#.###.#\n" +
		"#####v#.#.###v#.#.###.#\n" +
		"#.....#...#...#.#.#...#\n" +
		"#.#########.###.#.#.###\n" +
		"#...###...#...#...#.###\n" +
		"###.###.#.###v#####v###\n" +
		"#...#...#.#.>.>.#.>.###\n" +
		"#.###.###.#.###.#.#v###\n" +
		"#.....###...###...#...#\n" +
		"#####################.#\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "154" {
		t.Fatalf("got %q, want %q", got, "154")
	}
}

func TestAllRegisters2023Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 24, 1)")
	}

	sample := "" +
		"200000000000000, 250000000000000, 0 @ 1, 0, 0\n" +
		"250000000000000, 200000000000000, 0 @ 0, 1, 0\n" +
		"190000000000000, 250000000000000, 0 @ -1, 0, 0\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1" {
		t.Fatalf("got %q, want %q", got, "1")
	}
}

func TestAllRegisters2023Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 24, 2)")
	}

	sample := "" +
		"19, 13, 30 @ -2,  1, -2\n" +
		"18, 19, 22 @ -1, -1, -2\n" +
		"20, 25, 34 @ -2, -2, -4\n" +
		"12, 31, 28 @ -1, -2, -1\n" +
		"20, 19, 15 @  1, -5, -3\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "47" {
		t.Fatalf("got %q, want %q", got, "47")
	}
}

func TestAllRegisters2023Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2023, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2023, 25, 1)")
	}

	sample := "" +
		"jqt: rhn xhk nvd\n" +
		"rsh: frs pzl lsr\n" +
		"xhk: hfx\n" +
		"cmg: qnr nvd lhk bvb\n" +
		"rhn: xhk bvb hfx\n" +
		"bvb: xhk hfx\n" +
		"pzl: lsr hfx nvd\n" +
		"qnr: nvd\n" +
		"ntq: jqt hfx bvb xhk\n" +
		"nvd: lhk\n" +
		"lsr: lhk\n" +
		"rzs: qnr cmg lsr rsh\n" +
		"frs: qnr lhk lsr\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "54" {
		t.Fatalf("got %q, want %q", got, "54")
	}
}

func TestAllRegisters2024Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 1, 1)")
	}

	sample := "3   4\n4   3\n2   5\n1   3\n3   9\n3   3\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11" {
		t.Fatalf("got %q, want %q", got, "11")
	}
}

func TestAllRegisters2024Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 1, 2)")
	}

	sample := "3   4\n4   3\n2   5\n1   3\n3   9\n3   3\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "31" {
		t.Fatalf("got %q, want %q", got, "31")
	}
}

func TestAllRegisters2024Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 2, 1)")
	}

	sample := "7 6 4 2 1\n1 2 7 8 9\n9 7 6 2 1\n1 3 2 4 5\n8 6 4 4 1\n1 3 6 7 9\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2024Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 2, 2)")
	}

	sample := "7 6 4 2 1\n1 2 7 8 9\n9 7 6 2 1\n1 3 2 4 5\n8 6 4 4 1\n1 3 6 7 9\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2024Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 3, 1)")
	}

	sample := "xmul(2,4)%&mul[3,7]!@^do_not_mul(5,5)+mul(32,64]then(mul(11,8)mul(8,5))"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "161" {
		t.Fatalf("got %q, want %q", got, "161")
	}
}

func TestAllRegisters2024Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 3, 2)")
	}

	sample := "xmul(2,4)&mul[3,7]!^don't()_mul(5,5)+mul(32,64](mul(11,8)undo()?mul(8,5))"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "48" {
		t.Fatalf("got %q, want %q", got, "48")
	}
}

func TestAllRegisters2024Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 4, 1)")
	}

	sample := "MMMSXXMASM\nMSAMXMSMSA\nAMXSXMAAMM\nMSAMASMSMX\nXMASAMXAMM\nXXAMMXXAMA\nSMSMSASXSS\nSAXAMASAAA\nMAMMMXMMMM\nMXMXAXMASX"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "18" {
		t.Fatalf("got %q, want %q", got, "18")
	}
}

func TestAllRegisters2024Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 4, 2)")
	}

	sample := "MMMSXXMASM\nMSAMXMSMSA\nAMXSXMAAMM\nMSAMASMSMX\nXMASAMXAMM\nXXAMMXXAMA\nSMSMSASXSS\nSAXAMASAAA\nMAMMMXMMMM\nMXMXAXMASX"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9" {
		t.Fatalf("got %q, want %q", got, "9")
	}
}

func TestAllRegisters2024Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 5, 1)")
	}

	sample := "47|53\n97|13\n97|61\n97|47\n75|29\n61|13\n75|53\n29|13\n97|29\n53|29\n61|53\n97|53\n61|29\n47|13\n75|47\n97|75\n47|61\n75|61\n47|29\n75|13\n53|13\n\n75,47,61,53,29\n97,61,53,29,13\n75,29,13\n75,97,47,61,53\n61,13,29\n97,13,75,29,47\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "143" {
		t.Fatalf("got %q, want %q", got, "143")
	}
}

func TestAllRegisters2024Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 5, 2)")
	}

	sample := "47|53\n97|13\n97|61\n97|47\n75|29\n61|13\n75|53\n29|13\n97|29\n53|29\n61|53\n97|53\n61|29\n47|13\n75|47\n97|75\n47|61\n75|61\n47|29\n75|13\n53|13\n\n75,47,61,53,29\n97,61,53,29,13\n75,29,13\n75,97,47,61,53\n61,13,29\n97,13,75,29,47\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "123" {
		t.Fatalf("got %q, want %q", got, "123")
	}
}

func TestAllRegisters2024Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 6, 1)")
	}

	sample := "....#.....\n.........#\n..........\n..#.......\n.......#..\n..........\n.#..^.....\n........#.\n#.........\n......#..."
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "41" {
		t.Fatalf("got %q, want %q", got, "41")
	}
}

func TestAllRegisters2024Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 6, 2)")
	}

	sample := "....#.....\n.........#\n..........\n..#.......\n.......#..\n..........\n.#..^.....\n........#.\n#.........\n......#..."
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2024Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 7, 1)")
	}

	sample := "190: 10 19\n3267: 81 40 27\n83: 17 5\n156: 15 6\n7290: 6 8 6 15\n161011: 16 10 13\n192: 17 8 14\n21037: 9 7 18 13\n292: 11 6 16 20"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3749" {
		t.Fatalf("got %q, want %q", got, "3749")
	}
}

func TestAllRegisters2024Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 7, 2)")
	}

	sample := "190: 10 19\n3267: 81 40 27\n83: 17 5\n156: 15 6\n7290: 6 8 6 15\n161011: 16 10 13\n192: 17 8 14\n21037: 9 7 18 13\n292: 11 6 16 20"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11387" {
		t.Fatalf("got %q, want %q", got, "11387")
	}
}

func TestAllRegisters2024Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 8, 1)")
	}

	sample := "............\n........0...\n.....0......\n.......0....\n....0.......\n......A.....\n............\n............\n........A...\n.........A..\n............\n............"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}

func TestAllRegisters2024Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 8, 2)")
	}

	sample := "............\n........0...\n.....0......\n.......0....\n....0.......\n......A.....\n............\n............\n........A...\n.........A..\n............\n............"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "34" {
		t.Fatalf("got %q, want %q", got, "34")
	}
}

func TestAllRegisters2024Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 9, 1)")
	}

	sample := "2333133121414131402"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1928" {
		t.Fatalf("got %q, want %q", got, "1928")
	}
}

func TestAllRegisters2024Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 9, 2)")
	}

	sample := "2333133121414131402"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2858" {
		t.Fatalf("got %q, want %q", got, "2858")
	}
}

func TestAllRegisters2024Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 10, 1)")
	}

	sample := "89010123\n78121874\n87430965\n96549874\n45678903\n32019012\n01329801\n10456732\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "36" {
		t.Fatalf("got %q, want %q", got, "36")
	}
}

func TestAllRegisters2024Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 10, 2)")
	}

	sample := "89010123\n78121874\n87430965\n96549874\n45678903\n32019012\n01329801\n10456732\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "81" {
		t.Fatalf("got %q, want %q", got, "81")
	}
}

func TestAllRegisters2024Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 11, 1)")
	}

	sample := "125 17"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "55312" {
		t.Fatalf("got %q, want %q", got, "55312")
	}
}

func TestAllRegisters2024Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 11, 2)")
	}

	sample := "125 17"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "65601038650482" {
		t.Fatalf("got %q, want %q", got, "65601038650482")
	}
}

func TestAllRegisters2024Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 12, 1)")
	}

	sample := "RRRRIICCFF\nRRRRIICCCF\nVVRRRCCFFF\nVVRCCCJFFF\nVVVVCJJCFE\nVVIVCCJJEE\nVVIIICJJEE\nMIIIIIJJEE\nMIIISIJEEE\nMMMISSJEEE\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1930" {
		t.Fatalf("got %q, want %q", got, "1930")
	}
}

func TestAllRegisters2024Day12Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 12, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 12, 2)")
	}

	sample := "RRRRIICCFF\nRRRRIICCCF\nVVRRRCCFFF\nVVRCCCJFFF\nVVVVCJJCFE\nVVIVCCJJEE\nVVIIICJJEE\nMIIIIIJJEE\nMIIISIJEEE\nMMMISSJEEE\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1206" {
		t.Fatalf("got %q, want %q", got, "1206")
	}
}

func TestAllRegisters2024Day13Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 13, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 13, 1)")
	}

	sample := "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n\n" +
		"Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n\n" +
		"Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n\n" +
		"Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "480" {
		t.Fatalf("got %q, want %q", got, "480")
	}
}

func TestAllRegisters2024Day13Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 13, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 13, 2)")
	}

	sample := "Button A: X+94, Y+34\nButton B: X+22, Y+67\nPrize: X=8400, Y=5400\n\n" +
		"Button A: X+26, Y+66\nButton B: X+67, Y+21\nPrize: X=12748, Y=12176\n\n" +
		"Button A: X+17, Y+86\nButton B: X+84, Y+37\nPrize: X=7870, Y=6450\n\n" +
		"Button A: X+69, Y+23\nButton B: X+27, Y+71\nPrize: X=18641, Y=10279\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "875318608908" {
		t.Fatalf("got %q, want %q", got, "875318608908")
	}
}

func TestAllRegisters2024Day14Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 14, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 14, 1)")
	}

	sample := "p=0,4 v=3,-3\n" +
		"p=10,10 v=-1,-1\n" +
		"p=10,90 v=-1,1\n" +
		"p=90,90 v=1,1\n" +
		"p=90,90 v=1,1\n" +
		"p=50,10 v=0,1\n" +
		"p=10,51 v=1,0\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2024Day14Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 14, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 14, 2)")
	}

	const (
		width   = 101
		height  = 103
		targetT = 1234
	)

	mod := func(a, m int) int {
		r := a % m
		if r < 0 {
			r += m
		}
		return r
	}

	var b strings.Builder
	idx := 0
	for y := 41; y <= 61; y++ {
		for x := 40; x <= 60; x++ {
			if y == 41 || y == 61 || x == 40 || x == 60 || (y >= 44 && y <= 57 && x >= 50-(y-44)/2 && x <= 50+(y-44)/2) {
				vx := ((idx % 13) + 1) * 2
				if idx%2 == 1 {
					vx = -vx
				}
				vy := ((idx % 17) + 1) * 3
				if idx%3 == 0 {
					vy = -vy
				}
				px := mod(x-vx*targetT, width)
				py := mod(y-vy*targetT, height)
				fmt.Fprintf(&b, "p=%d,%d v=%d,%d\n", px, py, vx, vy)
				idx++
			}
		}
	}

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1234" {
		t.Fatalf("got %q, want %q", got, "1234")
	}
}

func TestAllRegisters2024Day15Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 15, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 15, 1)")
	}

	const sample = "" +
		"########\n" +
		"#..O.O.#\n" +
		"##@.O..#\n" +
		"#...O..#\n" +
		"#.#.O..#\n" +
		"#...O..#\n" +
		"#......#\n" +
		"########\n" +
		"\n" +
		"<^^>>>vv<v>>v<<\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2028" {
		t.Fatalf("got %q, want %q", got, "2028")
	}
}

func TestAllRegisters2024Day15Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 15, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 15, 2)")
	}

	const sample = "" +
		"##########\n" +
		"#..O..O.O#\n" +
		"#......O.#\n" +
		"#.OO..O.O#\n" +
		"#..O@..O.#\n" +
		"#O#..O...#\n" +
		"#O..O..O.#\n" +
		"#.OO.O.OO#\n" +
		"#....O...#\n" +
		"##########\n" +
		"\n" +
		"<vv>^<v^>v>^vv^v>v<>v^v<v<^vv<<<^><<><>>v<vvv<>^v^>^<<<><<v<<<v^vv^v>^\n" +
		"vvv<<^>^v^^><<>>><>^<<><^vv^^<>vvv<>><^^v>^>vv<>v<<<<v<^v>^<^^>>>^<v<v\n" +
		"><>vv>v^v^<>><>>>><^^>vv>v<^^^>>v^v^<^^>v^^>v^<^v>v<>>v^v^<v>v^^<^^vv<\n" +
		"<<v<^>>^^^^>>>v^<>vvv^><v<<<>^^^vv^<vvv>^>v<^^^^v<>^>vvvv><>>v^<<^^^^^\n" +
		"^><^><>>><>^^<<^^v>>><^<v>^<vv>>v>>>^v><>^v><<<<v>>v<v<v>vvv>^<><<>^><\n" +
		"^>><>^v<><^vvv<^^<><v<<<<<><^v<<<><<<^^<v<^^^><^>>^<v^><<<^>>^v<v^v<v^\n" +
		">^>>^v>vv>^<<^v<>><<><<v<<v><>v<^vv<<<>^^v^>^^>>><<^v>>v^v><^^>>^<>vv^\n" +
		"<><^^>^^^<><vvvvv^v<v<<>^v<v>v<<^><<><<><<<^^<<<^<<>><<><^^^>^^<>^>v<>\n" +
		"^^>vv<^v^v<vv>^<><v<^v>^^^>>>^^vvv^>vvv<>>>^<^>>>>>^<<^v>^vvv<>^<><<v>\n" +
		"v^^>>><<^^<>>^v^<v^vv<>v^<<>^<^v^v><^<<<><<^<v><v<>vv>>v><v^<vv<>v^<<^\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "9021" {
		t.Fatalf("got %q, want %q", got, "9021")
	}
}

func TestAllRegisters2024Day16Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 16, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 16, 1)")
	}

	const sample = "" +
		"###############\n" +
		"#.......#....E#\n" +
		"#.#.###.#.###.#\n" +
		"#.....#.#...#.#\n" +
		"#.###.#####.#.#\n" +
		"#.#.#.......#.#\n" +
		"#.#.#####.###.#\n" +
		"#...........#.#\n" +
		"###.#.#####.#.#\n" +
		"#...#.....#.#.#\n" +
		"#.#.#.###.#.#.#\n" +
		"#.....#...#.#.#\n" +
		"#.###.#.#.#.#.#\n" +
		"#S..#.....#...#\n" +
		"###############\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7036" {
		t.Fatalf("got %q, want %q", got, "7036")
	}
}

func TestAllRegisters2024Day16Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 16, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 16, 2)")
	}

	const sample = "" +
		"###############\n" +
		"#.......#....E#\n" +
		"#.#.###.#.###.#\n" +
		"#.....#.#...#.#\n" +
		"#.###.#####.#.#\n" +
		"#.#.#.......#.#\n" +
		"#.#.#####.###.#\n" +
		"#...........#.#\n" +
		"###.#.#####.#.#\n" +
		"#...#.....#.#.#\n" +
		"#.#.#.###.#.#.#\n" +
		"#.....#...#.#.#\n" +
		"#.###.#.#.#.#.#\n" +
		"#S..#.....#...#\n" +
		"###############\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "45" {
		t.Fatalf("got %q, want %q", got, "45")
	}
}

func TestAllRegisters2024Day17Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 17, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 17, 1)")
	}

	const sample = "" +
		"Register A: 729\n" +
		"Register B: 0\n" +
		"Register C: 0\n\n" +
		"Program: 0,1,5,4,3,0\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4,6,3,5,6,3,5,2,1,0" {
		t.Fatalf("got %q, want %q", got, "4,6,3,5,6,3,5,2,1,0")
	}
}

func TestAllRegisters2024Day17Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 17, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 17, 2)")
	}

	const sample = "" +
		"Register A: 2024\n" +
		"Register B: 0\n" +
		"Register C: 0\n\n" +
		"Program: 0,3,5,4,3,0\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "117440" {
		t.Fatalf("got %q, want %q", got, "117440")
	}
}

func TestAllRegisters2024Day18Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 18, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 18, 1)")
	}

	const sample = "5,4\n4,2\n4,5\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "140" {
		t.Fatalf("got %q, want %q", got, "140")
	}
}

func TestAllRegisters2024Day18Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 18, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 18, 2)")
	}

	const sample = "1,0\n0,1\n5,5\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0,1" {
		t.Fatalf("got %q, want %q", got, "0,1")
	}
}

func TestAllRegisters2024Day19Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 19, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 19, 1)")
	}

	const sample = "r, wr, b, g, bwu, rb, gb, br\n\nbrwrr\nbggr\ngbbr\nrrbgbr\nubwu\nbwurrg\nbrgr\nbbrgwb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2024Day19Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 19, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 19, 2)")
	}

	const sample = "r, wr, b, g, bwu, rb, gb, br\n\nbrwrr\nbggr\ngbbr\nrrbgbr\nubwu\nbwurrg\nbrgr\nbbrgwb\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestAllRegisters2024Day20Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 20, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 20, 1)")
	}

	const sample = "###############\n#...#...#.....#\n#.#.#.#.#.###.#\n#S#...#.#.#...#\n#######.#.#.###\n#######.#.#...#\n#######.#.###.#\n###..E#...#...#\n###.#######.###\n#...###...#...#\n#.#####.#.###.#\n#.#...#.#.#...#\n#.#.#.#.#.#.###\n#...#...#...###\n###############\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func TestAllRegisters2024Day20Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 20, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 20, 2)")
	}

	const sample = "###############\n#...#...#.....#\n#.#.#.#.#.###.#\n#S#...#.#.#...#\n#######.#.#.###\n#######.#.#...#\n#######.#.###.#\n###..E#...#...#\n###.#######.###\n#...###...#...#\n#.#####.#.###.#\n#.#...#.#.#...#\n#.#.#.#.#.#.###\n#...#...#...###\n###############\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "0" {
		t.Fatalf("got %q, want %q", got, "0")
	}
}

func TestAllRegisters2024Day21Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 21, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 21, 1)")
	}

	const sample = "029A\n980A\n179A\n456A\n379A\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "126384" {
		t.Fatalf("got %q, want %q", got, "126384")
	}
}

func TestAllRegisters2024Day21Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 21, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 21, 2)")
	}

	const sample = "029A\n980A\n179A\n456A\n379A\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "154115708116294" {
		t.Fatalf("got %q, want %q", got, "154115708116294")
	}
}

func TestAllRegisters2024Day22Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 22, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 22, 1)")
	}

	const sample = "1\n10\n100\n2024\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "37327623" {
		t.Fatalf("got %q, want %q", got, "37327623")
	}
}

func TestAllRegisters2024Day22Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 22, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 22, 2)")
	}

	const sample = "1\n2\n3\n2024\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "23" {
		t.Fatalf("got %q, want %q", got, "23")
	}
}

func TestAllRegisters2024Day23Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 23, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 23, 1)")
	}

	const sample = "kh-tc\nqp-kh\nde-cg\nka-co\nyn-aq\nqp-ub\ncg-tb\nvc-aq\ntb-ka\nwh-tc\nyn-cg\nkh-ub\nta-co\nde-co\ntc-td\ntb-wq\nwh-td\nta-ka\ntd-qp\naq-cg\nwq-ub\nub-vc\nde-ta\nwq-aq\nwq-vc\nwh-yn\nka-de\nkh-ta\nco-tc\nwh-qp\ntb-vc\ntd-yn\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2024Day23Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 23, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 23, 2)")
	}

	const sample = "kh-tc\nqp-kh\nde-cg\nka-co\nyn-aq\nqp-ub\ncg-tb\nvc-aq\ntb-ka\nwh-tc\nyn-cg\nkh-ub\nta-co\nde-co\ntc-td\ntb-wq\nwh-td\nta-ka\ntd-qp\naq-cg\nwq-ub\nub-vc\nde-ta\nwq-aq\nwq-vc\nwh-yn\nka-de\nkh-ta\nco-tc\nwh-qp\ntb-vc\ntd-yn\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "co,de,ka,ta" {
		t.Fatalf("got %q, want %q", got, "co,de,ka,ta")
	}
}

func TestAllRegisters2024Day24Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 24, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 24, 1)")
	}

	const sample = "x00: 1\nx01: 1\nx02: 1\ny00: 0\ny01: 1\ny02: 0\n\nx00 AND y00 -> z00\nx01 XOR y01 -> z01\nx02 OR y02 -> z02\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4" {
		t.Fatalf("got %q, want %q", got, "4")
	}
}

func TestAllRegisters2024Day24Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 24, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 24, 2)")
	}

	const sample = "x00: 0\nx01: 1\nx02: 0\nx03: 1\nx04: 0\nx05: 1\nx06: 0\nx07: 1\n" +
		"y00: 1\ny01: 0\ny02: 1\ny03: 0\ny04: 1\ny05: 0\ny06: 1\ny07: 0\n\n" +
		"x00 XOR y00 -> z00\n" +
		"x00 AND y00 -> c00\n" +
		"x01 XOR y01 -> g01\n" +
		"x01 AND y01 -> s01\n" +
		"s01 XOR c00 -> z01\n" +
		"s01 AND c00 -> r01\n" +
		"g01 OR r01 -> c01\n" +
		"x02 XOR y02 -> s02\n" +
		"x02 AND y02 -> g02\n" +
		"s02 XOR c01 -> z02\n" +
		"s02 AND c01 -> r02\n" +
		"g02 OR r02 -> c02\n" +
		"x03 XOR y03 -> s03\n" +
		"x03 AND y03 -> g03\n" +
		"s03 XOR c02 -> r03\n" +
		"s03 AND c02 -> z03\n" +
		"g03 OR r03 -> c03\n" +
		"x04 XOR y04 -> s04\n" +
		"x04 AND y04 -> g04\n" +
		"s04 XOR c03 -> z04\n" +
		"s04 AND c03 -> r04\n" +
		"g04 OR r04 -> c04\n" +
		"x05 XOR y05 -> s05\n" +
		"x05 AND y05 -> g05\n" +
		"s05 XOR c04 -> c05\n" +
		"s05 AND c04 -> r05\n" +
		"g05 OR r05 -> z05\n" +
		"x06 XOR y06 -> s06\n" +
		"x06 AND y06 -> g06\n" +
		"s06 XOR c05 -> z06\n" +
		"s06 AND c05 -> r06\n" +
		"g06 OR r06 -> c06\n" +
		"x07 XOR y07 -> z08\n" +
		"x07 AND y07 -> g07\n" +
		"s07 XOR c06 -> z07\n" +
		"s07 AND c06 -> r07\n" +
		"g07 OR r07 -> s07\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	const want = "c05,g01,r03,s01,s07,z03,z05,z08"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAllRegisters2024Day25Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2024, Day: 25, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2024, 25, 1)")
	}

	const sample = "#####\n.####\n.####\n.####\n.#.#.\n.#...\n.....\n\n" +
		"#####\n##.##\n.#.##\n...##\n...#.\n...#.\n.....\n\n" +
		".....\n#....\n#....\n#...#\n#.#.#\n#.###\n#####\n\n" +
		".....\n.....\n#.#..\n###..\n###.#\n###.#\n#####\n\n" +
		".....\n.....\n.....\n#....\n#.#..\n#.#.#\n#####\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2025Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 1, 1)")
	}

	const sample = "L68\nL30\nR48\nL5\nR60\nL55\nL1\nL99\nR14\nL82\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2025Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 1, 2)")
	}

	const sample = "L68\nL30\nR48\nL5\nR60\nL55\nL1\nL99\nR14\nL82\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2025Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 2, 1)")
	}

	const sample = "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,\n" +
		"1698522-1698528,446443-446449,38593856-38593862,565653-565659,\n" +
		"824824821-824824827,2121212118-2121212124\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1227775554" {
		t.Fatalf("got %q, want %q", got, "1227775554")
	}
}

func TestAllRegisters2025Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 2, 2)")
	}

	const sample = "11-22,95-115,998-1012,1188511880-1188511890,222220-222224,\n" +
		"1698522-1698528,446443-446449,38593856-38593862,565653-565659,\n" +
		"824824821-824824827,2121212118-2121212124\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4174379265" {
		t.Fatalf("got %q, want %q", got, "4174379265")
	}
}

func TestAllRegisters2025Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 3, 1)")
	}

	const sample = "987654321111111\n" +
		"811111111111119\n" +
		"234234234234278\n" +
		"818181911112111\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "357" {
		t.Fatalf("got %q, want %q", got, "357")
	}
}

func TestAllRegisters2025Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 3, 2)")
	}

	const sample = "987654321111111\n" +
		"811111111111119\n" +
		"234234234234278\n" +
		"818181911112111\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3121910778619" {
		t.Fatalf("got %q, want %q", got, "3121910778619")
	}
}

func TestAllRegisters2025Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 4, 1)")
	}

	const sample = "..@@.@@@@.\n" +
		"@@@.@.@.@@\n" +
		"@@@@@.@.@@\n" +
		"@.@@@@..@.\n" +
		"@@.@@@@.@@\n" +
		".@@@@@@@.@\n" +
		".@.@.@.@@@\n" +
		"@.@@@.@@@@\n" +
		".@@@@@@@@.\n" +
		"@.@.@@@.@.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "13" {
		t.Fatalf("got %q, want %q", got, "13")
	}
}

func TestAllRegisters2025Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 4, 2)")
	}

	const sample = "..@@.@@@@.\n" +
		"@@@.@.@.@@\n" +
		"@@@@@.@.@@\n" +
		"@.@@@@..@.\n" +
		"@@.@@@@.@@\n" +
		".@@@@@@@.@\n" +
		".@.@.@.@@@\n" +
		"@.@@@.@@@@\n" +
		".@@@@@@@@.\n" +
		"@.@.@@@.@.\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "43" {
		t.Fatalf("got %q, want %q", got, "43")
	}
}

func TestAllRegisters2025Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 5, 1)")
	}

	const sample = "3-5\n" +
		"10-14\n" +
		"16-20\n" +
		"12-18\n\n" +
		"1\n" +
		"5\n" +
		"8\n" +
		"11\n" +
		"17\n" +
		"32\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3" {
		t.Fatalf("got %q, want %q", got, "3")
	}
}

func TestAllRegisters2025Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 5, 2)")
	}

	const sample = "3-5\n" +
		"10-14\n" +
		"16-20\n" +
		"12-18\n\n" +
		"1\n" +
		"5\n" +
		"8\n" +
		"11\n" +
		"17\n" +
		"32\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "14" {
		t.Fatalf("got %q, want %q", got, "14")
	}
}

func TestAllRegisters2025Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 6, 1)")
	}

	const sample = "" +
		"123 328  51 64 \n" +
		" 45 64  387 23 \n" +
		"  6 98  215 314\n" +
		"*   +   *   +  \n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4277556" {
		t.Fatalf("got %q, want %q", got, "4277556")
	}
}

func TestAllRegisters2025Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 6, 2)")
	}

	const sample = "" +
		"123 328  51 64 \n" +
		" 45 64  387 23 \n" +
		"  6 98  215 314\n" +
		"*   +   *   +  \n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3263827" {
		t.Fatalf("got %q, want %q", got, "3263827")
	}
}

func TestAllRegisters2025Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 7, 1)")
	}

	const sample = "" +
		".......S.......\n" +
		"...............\n" +
		".......^.......\n" +
		"...............\n" +
		"......^.^......\n" +
		"...............\n" +
		".....^.^.^.....\n" +
		"...............\n" +
		"....^.^...^....\n" +
		"...............\n" +
		"...^.^...^.^...\n" +
		"...............\n" +
		"..^...^.....^..\n" +
		"...............\n" +
		".^.^.^.^.^...^.\n" +
		"...............\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "21" {
		t.Fatalf("got %q, want %q", got, "21")
	}
}

func TestAllRegisters2025Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 7, 2)")
	}

	const sample = "" +
		".......S.......\n" +
		"...............\n" +
		".......^.......\n" +
		"...............\n" +
		"......^.^......\n" +
		"...............\n" +
		".....^.^.^.....\n" +
		"...............\n" +
		"....^.^...^....\n" +
		"...............\n" +
		"...^.^...^.^...\n" +
		"...............\n" +
		"..^...^.....^..\n" +
		"...............\n" +
		".^.^.^.^.^...^.\n" +
		"...............\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestAllRegisters2025Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 8, 1)")
	}

	var sb strings.Builder
	for x := 0; x < 46; x++ {
		fmt.Fprintf(&sb, "%d,0,0\n", x)
	}
	for x := 10000; x <= 10002; x++ {
		fmt.Fprintf(&sb, "%d,0,0\n", x)
	}
	fmt.Fprintf(&sb, "20000,0,0\n20001,0,0\n30000,0,0\n")

	got, err := fn(context.Background(), sb.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "276" {
		t.Fatalf("got %q, want %q", got, "276")
	}
}

func TestAllRegisters2025Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 8, 2)")
	}

	const sample = "162,817,812\n" +
		"57,618,57\n" +
		"906,360,560\n" +
		"592,479,940\n" +
		"352,342,300\n" +
		"466,668,158\n" +
		"542,29,236\n" +
		"431,825,988\n" +
		"739,650,466\n" +
		"52,470,668\n" +
		"216,146,977\n" +
		"819,987,18\n" +
		"117,168,530\n" +
		"805,96,715\n" +
		"346,949,466\n" +
		"970,615,88\n" +
		"941,993,340\n" +
		"862,61,35\n" +
		"984,92,344\n" +
		"425,690,689\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "25272" {
		t.Fatalf("got %q, want %q", got, "25272")
	}
}

func TestAllRegisters2025Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 9, 1)")
	}

	const sample = "7,1\n" +
		"11,1\n" +
		"11,7\n" +
		"9,7\n" +
		"9,5\n" +
		"2,5\n" +
		"2,3\n" +
		"7,3\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "50" {
		t.Fatalf("got %q, want %q", got, "50")
	}
}

func TestAllRegisters2025Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 9, 2)")
	}

	const sample = "7,1\n" +
		"11,1\n" +
		"11,7\n" +
		"9,7\n" +
		"9,5\n" +
		"2,5\n" +
		"2,3\n" +
		"7,3\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "24" {
		t.Fatalf("got %q, want %q", got, "24")
	}
}

func TestAllRegisters2025Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 10, 1)")
	}

	const sample = "[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}\n" +
		"[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\n" +
		"[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "7" {
		t.Fatalf("got %q, want %q", got, "7")
	}
}

func TestAllRegisters2025Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 10, 2)")
	}

	const sample = "[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}\n" +
		"[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}\n" +
		"[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "33" {
		t.Fatalf("got %q, want %q", got, "33")
	}
}

func TestAllRegisters2025Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 11, 1)")
	}

	const sample = "aaa: you hhh\n" +
		"you: bbb ccc\n" +
		"bbb: ddd eee\n" +
		"ccc: ddd eee fff\n" +
		"ddd: ggg\n" +
		"eee: out\n" +
		"fff: out\n" +
		"ggg: out\n" +
		"hhh: ccc fff iii\n" +
		"iii: out\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "5" {
		t.Fatalf("got %q, want %q", got, "5")
	}
}

func TestAllRegisters2025Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 11, 2)")
	}

	const sample = "svr: aaa bbb\n" +
		"aaa: fft\n" +
		"fft: ccc\n" +
		"bbb: tty\n" +
		"tty: ccc\n" +
		"ccc: ddd eee\n" +
		"ddd: hub\n" +
		"hub: fff\n" +
		"eee: dac\n" +
		"dac: fff\n" +
		"fff: ggg hhh\n" +
		"ggg: out\n" +
		"hhh: out\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2025Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2025, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2025, 12, 1)")
	}

	const sample = "0:\n" +
		"###\n" +
		"##.\n" +
		"##.\n\n" +
		"1:\n" +
		"###\n" +
		"##.\n" +
		".##\n\n" +
		"2:\n" +
		".##\n" +
		"###\n" +
		"##.\n\n" +
		"3:\n" +
		"##.\n" +
		"###\n" +
		"##.\n\n" +
		"4:\n" +
		"###\n" +
		"#..\n" +
		"###\n\n" +
		"5:\n" +
		"###\n" +
		".#.\n" +
		"###\n\n" +
		"4x4: 0 0 0 0 2 0\n" +
		"12x5: 1 0 1 0 2 2\n" +
		"12x5: 1 0 1 0 3 2\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2" {
		t.Fatalf("got %q, want %q", got, "2")
	}
}

func TestAllRegisters2026Day01Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 1, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 1, 1)")
	}

	const sample = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "186276" {
		t.Fatalf("got %q, want %q", got, "186276")
	}
}

func TestAllRegisters2026Day01Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 1, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 1, 2)")
	}

	const sample = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "193050" {
		t.Fatalf("got %q, want %q", got, "193050")
	}
}

func TestAllRegisters2026Day02Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 2, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 2, 1)")
	}

	got, err := fn(context.Background(), "obbvb\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestAllRegisters2026Day02Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 2, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 2, 2)")
	}

	got, err := fn(context.Background(), "rybryb\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "32" {
		t.Fatalf("got %q, want %q", got, "32")
	}
}

func TestAllRegisters2026Day03Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 3, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 3, 1)")
	}

	got, err := fn(context.Background(), "#####\n#####\n#####\n#####\n#####\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "30" {
		t.Fatalf("got %q, want %q", got, "30")
	}
}

func TestAllRegisters2026Day03Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 3, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 3, 2)")
	}

	got, err := fn(context.Background(), "#######\n#######\n#######\n#######\n#######\n#######\n#######\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "196" {
		t.Fatalf("got %q, want %q", got, "196")
	}
}

func TestAllRegisters2026Day04Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 4, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 4, 1)")
	}

	got, err := fn(context.Background(), "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestAllRegisters2026Day04Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 4, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 4, 2)")
	}

	sample := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "16" {
		t.Fatalf("got %q, want %q", got, "16")
	}
}

func TestAllRegisters2026Day05Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 5, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 5, 1)")
	}

	got, err := fn(context.Background(), "[9] [*9] [/2] [1->9] [oct] [bksp]\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "4268" {
		t.Fatalf("got %q, want %q", got, "4268")
	}
}

func TestAllRegisters2026Day05Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 5, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 5, 2)")
	}

	got, err := fn(context.Background(), "[9] [*9] [/2] [1->9] [oct] [bksp]\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "35332647" {
		t.Fatalf("got %q, want %q", got, "35332647")
	}
}

func TestAllRegisters2026Day06Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 6, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 6, 1)")
	}

	sample := "7-8\n6-9,8\n1-4,6\n5-7,6,2\n9-2,4\n3-1\n8-3\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "6" {
		t.Fatalf("got %q, want %q", got, "6")
	}
}

func TestAllRegisters2026Day06Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 6, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 6, 2)")
	}

	const n = 31
	names := make([][]string, n)
	for r := 0; r < n; r++ {
		names[r] = make([]string, n)
		for c := 0; c < n; c++ {
			names[r][c] = fmt.Sprintf("L%d_%d", r, c)
		}
	}
	names[18][0] = "1"
	names[0][29] = "2"
	names[27][5] = "3"
	names[5][7] = "2026"

	var b strings.Builder
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			var nbrs []string
			if r+1 < n {
				nbrs = append(nbrs, names[r+1][c])
			}
			if c+1 < n {
				nbrs = append(nbrs, names[r][c+1])
			}
			if len(nbrs) > 0 {
				fmt.Fprintf(&b, "%s-%s\n", names[r][c], strings.Join(nbrs, ","))
			}
		}
	}

	got, err := fn(context.Background(), b.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "34,37" {
		t.Fatalf("got %q, want %q", got, "34,37")
	}
}

func TestAllRegisters2026Day07Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 7, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 7, 1)")
	}

	sample := "A is at 10606,13707\n" +
		"B is +17,-161 from A\n" +
		"C is -91,+60 from D\n" +
		"E is at 10379,13888\n" +
		"G is +0,-0 from H\n" +
		"SHOVEL is between F and C\n" +
		"F is at 9960,13817\n" +
		"D is between E and B\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10185,13797" {
		t.Fatalf("got %q, want %q", got, "10185,13797")
	}
}

func TestAllRegisters2026Day07Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 7, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 7, 2)")
	}

	sample := "A is at 10,20\n" +
		"B is +2,+2 from A\n" +
		"C is +4,+4 from A\n" +
		"D is -2,-2 from A\n" +
		"E is -4,-4 from A\n" +
		"F is +2,-2 from A\n" +
		"G is +4,-4 from A\n" +
		"H is -2,+2 from A\n" +
		"J is -4,+4 from A\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10,20" {
		t.Fatalf("got %q, want %q", got, "10,20")
	}
}

func TestAllRegisters2026Day08Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 8, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 8, 1)")
	}

	sample := "Seed: abcde\nPassword start: 60\nPassword length: 8\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "dceacbed" {
		t.Fatalf("got %q, want %q", got, "dceacbed")
	}
}

func TestAllRegisters2026Day08Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 8, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 8, 2)")
	}

	sample := "Seed: abcde\nPassword start: 60\nPassword length: 8\n"
	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "edebcaac" {
		t.Fatalf("got %q, want %q", got, "edebcaac")
	}
}

func TestAllRegisters2026Day09Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 9, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 9, 1)")
	}

	sample := "...#..\n" +
		"......\n" +
		"F...F.\n" +
		"L..7..\n" +
		"......\n" +
		"...#..\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "290521" {
		t.Fatalf("got %q, want %q", got, "290521")
	}
}

func TestAllRegisters2026Day09Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 9, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 9, 2)")
	}

	sample := "...#..\n" +
		"......\n" +
		"F...F.\n" +
		"L..7..\n" +
		"......\n" +
		"...#..\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "662985" {
		t.Fatalf("got %q, want %q", got, "662985")
	}
}

func TestAllRegisters2026Day10Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 10, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 10, 1)")
	}

	sample := "###################\n" +
		"#@#...#@....#@....#\n" +
		"#.#.#.#.###.#.#####\n" +
		"#...#.#.#.#.#.#...#\n" +
		"#.#####.#.#.#.#.#.#\n" +
		"#....S#...#S#...#S#\n" +
		"###################\n\n" +
		"#########################\n" +
		"#@..#.#@....#@..#.#@....#\n" +
		"#.###.#.#####.#.#.#####.#\n" +
		"#.....#.#...#.#.#.#.#...#\n" +
		"#####.#.#.###.###.#.#.###\n" +
		"#....S#....S#....S#....S#\n" +
		"#########################\n\n" +
		"#########################\n" +
		"#@..#...#@....#.#@......#\n" +
		"#.#.#.#.#.#####.#.#.#####\n" +
		"#.#...#.#.#.....#.#.....#\n" +
		"#.#######.#.###.#.#####.#\n" +
		"#...#...#.#...#.#.#...#.#\n" +
		"#.#.#.###.###.#.#.###.#.#\n" +
		"#.#....S#.....#S#...#..S#\n" +
		"#########################\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "48384" {
		t.Fatalf("got %q, want %q", got, "48384")
	}
}

func TestAllRegisters2026Day10Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 10, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 10, 2)")
	}

	sample := "###################\n" +
		"#@#...#@....#@....#\n" +
		"#.#.#.#.###.#.#####\n" +
		"#...#.#.#.#.#.#...#\n" +
		"#.#####.#.#.#.#.#.#\n" +
		"#....S#...#S#...#S#\n" +
		"###################\n\n" +
		"#########################\n" +
		"#@..#.#@....#@..#.#@....#\n" +
		"#.###.#.#####.#.#.#####.#\n" +
		"#.....#.#...#.#.#.#.#...#\n" +
		"#####.#.#.###.###.#.#.###\n" +
		"#....S#....S#....S#....S#\n" +
		"#########################\n\n" +
		"#########################\n" +
		"#@..#...#@....#.#@......#\n" +
		"#.#.#.#.#.#####.#.#.#####\n" +
		"#.#...#.#.#.....#.#.....#\n" +
		"#.#######.#.###.#.#####.#\n" +
		"#...#...#.#...#.#.#...#.#\n" +
		"#.#.#.###.###.#.#.###.#.#\n" +
		"#.#....S#.....#S#...#..S#\n" +
		"#########################\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "11424" {
		t.Fatalf("got %q, want %q", got, "11424")
	}
}

func TestAllRegisters2026Day11Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 11, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 11, 1)")
	}

	sample := "acc = acc + 48 if acc < 460\n" +
		"acc = 1538 - acc\n" +
		"acc = 2109 - acc if acc > 1055\n" +
		"acc = acc + 513\n" +
		"acc = acc + -8 if acc > 1554\n" +
		"acc = 3937 - acc\n" +
		"acc = 4773 - acc if acc > 2385\n" +
		"acc = acc + 1 if acc > 2380\n" +
		"acc = 4765 - acc if acc < 2382\n" +
		"acc = acc + -1 if acc < 2384\n" +
		"acc = 4769 - acc if acc < 2385\n" +
		"acc = acc + -359\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "3545" {
		t.Fatalf("got %q, want %q", got, "3545")
	}
}

func TestAllRegisters2026Day11Part2(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 11, Part: 2})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 11, 2)")
	}

	sample := "acc = acc + 48 if acc < 460\n" +
		"acc = 1538 - acc\n" +
		"acc = 2109 - acc if acc > 1055\n" +
		"acc = acc + 513\n" +
		"acc = acc + -8 if acc > 1554\n" +
		"acc = 3937 - acc\n" +
		"acc = 4773 - acc if acc > 2385\n" +
		"acc = acc + 1 if acc > 2380\n" +
		"acc = 4765 - acc if acc < 2382\n" +
		"acc = acc + -1 if acc < 2384\n" +
		"acc = 4769 - acc if acc < 2385\n" +
		"acc = acc + -359\n"

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "40" {
		t.Fatalf("got %q, want %q", got, "40")
	}
}

func TestAllRegisters2026Day12Part1(t *testing.T) {
	fn, ok := registry.Default().Lookup(registry.Key{Year: 2026, Day: 12, Part: 1})
	if !ok || fn == nil {
		t.Fatalf("expected importing solver/puzzles to register (2026, 12, 1)")
	}

	sample := `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

	got, err := fn(context.Background(), sample)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "19472200" {
		t.Fatalf("got %q, want %q", got, "19472200")
	}
}

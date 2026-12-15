package y2024

import (
	"context"
	"fmt"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2024, 19, 1, solveDay19Part1)
	registry.Register(2024, 19, 2, solveDay19Part2)
}

type day19Input struct {
	patterns []string
	designs  []string
}

type day19TrieNode struct {
	next     [5]int
	terminal bool
}

type day19Trie struct {
	nodes []day19TrieNode
}

func day19StripeIndex(b byte) (int, bool) {
	switch b {
	case 'w':
		return 0, true
	case 'u':
		return 1, true
	case 'b':
		return 2, true
	case 'r':
		return 3, true
	case 'g':
		return 4, true
	default:
		return -1, false
	}
}

func validateDay19Stripes(s string) error {
	for i := 0; i < len(s); i++ {
		if _, ok := day19StripeIndex(s[i]); !ok {
			return fmt.Errorf("invalid stripe %q at index %d", s[i], i)
		}
	}
	return nil
}

// parseDay19Input parses comma-separated towel patterns, a blank line separator,
// and newline-separated desired designs.
func parseDay19Input(ctx context.Context, input string) (day19Input, error) {
	if err := ctx.Err(); err != nil {
		return day19Input{}, err
	}

	normalized := strings.ReplaceAll(input, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	lines := strings.Split(normalized, "\n")

	patternsIdx := -1
	var patternsLine string
	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day19Input{}, err
			}
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed != "" {
			patternsIdx = i
			patternsLine = trimmed
			break
		}
	}
	if patternsIdx == -1 {
		return day19Input{}, fmt.Errorf("y2024 day19: empty input")
	}

	rawPatterns := strings.Split(patternsLine, ",")
	patterns := make([]string, 0, len(rawPatterns))
	seen := make(map[string]struct{}, len(rawPatterns))
	for i, raw := range rawPatterns {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day19Input{}, err
			}
		}
		p := strings.TrimSpace(raw)
		if p == "" {
			return day19Input{}, fmt.Errorf("y2024 day19: empty pattern at index %d", i)
		}
		if err := validateDay19Stripes(p); err != nil {
			return day19Input{}, fmt.Errorf("y2024 day19: pattern %q: %w", p, err)
		}
		if _, exists := seen[p]; !exists {
			seen[p] = struct{}{}
			patterns = append(patterns, p)
		}
	}

	nextIdx := patternsIdx + 1
	if nextIdx >= len(lines) || strings.TrimSpace(lines[nextIdx]) != "" {
		return day19Input{}, fmt.Errorf("y2024 day19: expected blank line after patterns")
	}

	designs := make([]string, 0, len(lines)-nextIdx)
	for i := nextIdx + 1; i < len(lines); i++ {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return day19Input{}, err
			}
		}
		d := strings.TrimSpace(lines[i])
		if d == "" {
			continue
		}
		if err := validateDay19Stripes(d); err != nil {
			return day19Input{}, fmt.Errorf("y2024 day19: line %d design %q: %w", i+1, d, err)
		}
		designs = append(designs, d)
	}

	if len(designs) == 0 {
		return day19Input{}, fmt.Errorf("y2024 day19: missing designs section")
	}

	return day19Input{
		patterns: patterns,
		designs:  designs,
	}, nil
}

// buildDay19Trie constructs a compact 5-way trie of valid towel patterns.
func buildDay19Trie(patterns []string) day19Trie {
	trie := day19Trie{
		nodes: make([]day19TrieNode, 1),
	}
	for _, p := range patterns {
		node := 0
		for i := 0; i < len(p); i++ {
			idx, ok := day19StripeIndex(p[i])
			if !ok {
				break
			}
			next := trie.nodes[node].next[idx]
			if next == 0 {
				next = len(trie.nodes)
				trie.nodes = append(trie.nodes, day19TrieNode{})
				trie.nodes[node].next[idx] = next
			}
			node = next
		}
		trie.nodes[node].terminal = true
	}
	return trie
}

// day19CanMakeDesign determines via bottom-up DP and trie prefix matching
// whether design can be formed by concatenating available patterns.
func day19CanMakeDesign(trie day19Trie, design string) bool {
	if len(design) == 0 {
		return false
	}

	possible := make([]bool, len(design)+1)
	possible[0] = true

	for i := 0; i < len(design); i++ {
		if !possible[i] {
			continue
		}
		node := 0
		for j := i; j < len(design); j++ {
			idx, ok := day19StripeIndex(design[j])
			if !ok {
				return false
			}
			next := trie.nodes[node].next[idx]
			if next == 0 {
				break
			}
			node = next
			if trie.nodes[node].terminal {
				if j+1 == len(design) {
					return true
				}
				possible[j+1] = true
			}
		}
	}

	return possible[len(design)]
}

func solveDay19Part1(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	trie := buildDay19Trie(parsed.patterns)
	count := 0
	for i, design := range parsed.designs {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if day19CanMakeDesign(trie, design) {
			count++
		}
	}

	return strconv.Itoa(count), nil
}

// day19CountDesignWays counts the number of ways design can be formed by
// concatenating available patterns using bottom-up DP and trie prefix matching.
// It returns (0, false) if any intermediate or final count overflows uint64.
func day19CountDesignWays(trie day19Trie, design string) (uint64, bool) {
	if len(design) == 0 {
		return 0, true
	}

	ways := make([]uint64, len(design)+1)
	ways[0] = 1

	for i := 0; i < len(design); i++ {
		if ways[i] == 0 {
			continue
		}
		node := 0
		for j := i; j < len(design); j++ {
			idx, ok := day19StripeIndex(design[j])
			if !ok {
				return 0, true
			}
			next := trie.nodes[node].next[idx]
			if next == 0 {
				break
			}
			node = next
			if trie.nodes[node].terminal {
				sum, carry := bits.Add64(ways[j+1], ways[i], 0)
				if carry != 0 {
					return 0, false
				}
				ways[j+1] = sum
			}
		}
	}

	return ways[len(design)], true
}

// day19CountDesignWaysBig counts the number of ways design can be formed using
// arbitrary-precision arithmetic as an overflow fallback.
func day19CountDesignWaysBig(trie day19Trie, design string) *big.Int {
	if len(design) == 0 {
		return big.NewInt(0)
	}

	ways := make([]*big.Int, len(design)+1)
	ways[0] = big.NewInt(1)

	for i := 0; i < len(design); i++ {
		if ways[i] == nil {
			continue
		}
		node := 0
		for j := i; j < len(design); j++ {
			idx, ok := day19StripeIndex(design[j])
			if !ok {
				return big.NewInt(0)
			}
			next := trie.nodes[node].next[idx]
			if next == 0 {
				break
			}
			node = next
			if trie.nodes[node].terminal {
				if ways[j+1] == nil {
					ways[j+1] = new(big.Int)
				}
				ways[j+1].Add(ways[j+1], ways[i])
			}
		}
	}

	if ways[len(design)] == nil {
		return big.NewInt(0)
	}
	return ways[len(design)]
}

func solveDay19Part2(ctx context.Context, input string) (string, error) {
	parsed, err := parseDay19Input(ctx, input)
	if err != nil {
		return "", err
	}

	trie := buildDay19Trie(parsed.patterns)
	var total uint64
	var totalBig *big.Int

	for i, design := range parsed.designs {
		if i&255 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		ways, ok := day19CountDesignWays(trie, design)
		if !ok {
			if totalBig == nil {
				totalBig = new(big.Int).SetUint64(total)
			}
			totalBig.Add(totalBig, day19CountDesignWaysBig(trie, design))
			continue
		}
		if totalBig != nil {
			totalBig.Add(totalBig, new(big.Int).SetUint64(ways))
		} else {
			sum, carry := bits.Add64(total, ways, 0)
			if carry != 0 {
				totalBig = new(big.Int).SetUint64(total)
				totalBig.Add(totalBig, new(big.Int).SetUint64(ways))
			} else {
				total = sum
			}
		}
	}

	if totalBig != nil {
		return totalBig.String(), nil
	}
	return strconv.FormatUint(total, 10), nil
}

package y2020

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2020, 18, 1, solveDay18Part1)
}

type day18TokenKind uint8

const (
	day18TokNumber day18TokenKind = iota
	day18TokPlus
	day18TokMul
	day18TokLParen
	day18TokRParen
)

type day18Token struct {
	kind day18TokenKind
	val  int64
}

func tokenizeDay18(line string) ([]day18Token, error) {
	tokens := make([]day18Token, 0, len(line))
	for i := 0; i < len(line); {
		ch := line[i]
		switch ch {
		case ' ', '\t', '\r':
			i++
		case '+':
			tokens = append(tokens, day18Token{kind: day18TokPlus})
			i++
		case '*':
			tokens = append(tokens, day18Token{kind: day18TokMul})
			i++
		case '(':
			tokens = append(tokens, day18Token{kind: day18TokLParen})
			i++
		case ')':
			tokens = append(tokens, day18Token{kind: day18TokRParen})
			i++
		default:
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("y2020 day18: unexpected character %q at col %d", ch, i+1)
			}
			start := i
			for i < len(line) && line[i] >= '0' && line[i] <= '9' {
				i++
			}
			n, err := strconv.ParseInt(line[start:i], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("y2020 day18: invalid integer %q: %w", line[start:i], err)
			}
			tokens = append(tokens, day18Token{kind: day18TokNumber, val: n})
		}
	}
	return tokens, nil
}

type day18Parser struct {
	tokens []day18Token
	pos    int
}

func (p *day18Parser) peek() (day18Token, bool) {
	if p.pos >= len(p.tokens) {
		return day18Token{}, false
	}
	return p.tokens[p.pos], true
}

func (p *day18Parser) parseExpr() (int64, error) {
	val, err := p.parseAtom()
	if err != nil {
		return 0, err
	}

	for {
		tok, ok := p.peek()
		if !ok || (tok.kind != day18TokPlus && tok.kind != day18TokMul) {
			break
		}
		p.pos++
		rhs, err := p.parseAtom()
		if err != nil {
			return 0, err
		}
		if tok.kind == day18TokPlus {
			val += rhs
		} else {
			val *= rhs
		}
	}

	return val, nil
}

func (p *day18Parser) parseAtom() (int64, error) {
	tok, ok := p.peek()
	if !ok {
		return 0, fmt.Errorf("y2020 day18: unexpected end of expression")
	}

	switch tok.kind {
	case day18TokNumber:
		p.pos++
		return tok.val, nil
	case day18TokLParen:
		p.pos++
		val, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		closeTok, ok := p.peek()
		if !ok || closeTok.kind != day18TokRParen {
			return 0, fmt.Errorf("y2020 day18: expected closing ')'")
		}
		p.pos++
		return val, nil
	default:
		return 0, fmt.Errorf("y2020 day18: unexpected token at index %d", p.pos)
	}
}

// evalDay18Part1Line evaluates a single arithmetic expression using equal
// left-to-right precedence for '+' and '*' with parentheses overriding order.
func evalDay18Part1Line(line string) (int64, error) {
	tokens, err := tokenizeDay18(line)
	if err != nil {
		return 0, err
	}
	if len(tokens) == 0 {
		return 0, fmt.Errorf("y2020 day18: empty expression")
	}

	p := day18Parser{tokens: tokens}
	val, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.pos != len(tokens) {
		return 0, fmt.Errorf("y2020 day18: unexpected trailing token at index %d", p.pos)
	}
	return val, nil
}

func solveDay18Part1(ctx context.Context, input string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	lines := strings.Split(input, "\n")
	var sum int64
	count := 0

	for i, raw := range lines {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}

		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}

		val, err := evalDay18Part1Line(line)
		if err != nil {
			return "", fmt.Errorf("line %d: %w", i+1, err)
		}
		sum += val
		count++
	}

	if count == 0 {
		return "", fmt.Errorf("y2020 day18: empty input")
	}

	return strconv.FormatInt(sum, 10), nil
}

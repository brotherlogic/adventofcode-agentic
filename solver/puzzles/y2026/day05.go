package y2026

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(2026, 5, 1, solveDay05Part1)
	registry.Register(2026, 5, 2, solveDay05Part2)
}

const day05MaxScreenVal = 9999

type day05BtnKind uint8

const (
	day05BtnAppend day05BtnKind = iota
	day05BtnMul
	day05BtnDiv
	day05BtnReplace
	day05BtnOct
	day05BtnBksp
)

type day05Button struct {
	kind     day05BtnKind
	aStr     string
	bStr     string
	aBytes   []byte
	bBytes   []byte
	aVal     uint64
	aBig     *big.Int
	aFitsU64 bool
	pow10    uint64
}

func isASCIIWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

func isAllASCIIDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func day05ParseU64(b []byte) (uint64, bool) {
	if len(b) == 0 {
		return 0, false
	}
	var val uint64
	for i := 0; i < len(b); i++ {
		ch := b[i]
		if ch < '0' || ch > '9' {
			return 0, false
		}
		d := uint64(ch - '0')
		if val > (math.MaxUint64-d)/10 {
			return 0, false
		}
		val = val*10 + d
	}
	return val, true
}

func day05CanonicalBytes(b []byte) []byte {
	i := 0
	for i < len(b) && b[i] == '0' {
		i++
	}
	if i == len(b) {
		return nil
	}
	return b[i:]
}

func parseDay05ButtonToken(raw string) (day05Button, error) {
	tok := strings.TrimSpace(raw)
	if tok == "" {
		return day05Button{}, fmt.Errorf("y2026 day05: empty button")
	}

	switch {
	case tok == "oct":
		return day05Button{kind: day05BtnOct}, nil
	case tok == "bksp":
		return day05Button{kind: day05BtnBksp}, nil
	case strings.HasPrefix(tok, "*"):
		arg := tok[1:]
		if !isAllASCIIDigits(arg) {
			return day05Button{}, fmt.Errorf("y2026 day05: invalid multiply button %q", tok)
		}
		return makeNumericButton(day05BtnMul, arg, "")
	case strings.HasPrefix(tok, "/"):
		arg := tok[1:]
		if !isAllASCIIDigits(arg) {
			return day05Button{}, fmt.Errorf("y2026 day05: invalid divide button %q", tok)
		}
		btn, err := makeNumericButton(day05BtnDiv, arg, "")
		if err != nil {
			return day05Button{}, err
		}
		if btn.aBig.Sign() == 0 {
			return day05Button{}, fmt.Errorf("y2026 day05: division by zero in button %q", tok)
		}
		return btn, nil
	case strings.Contains(tok, "->"):
		idx := strings.Index(tok, "->")
		a := tok[:idx]
		b := tok[idx+2:]
		if strings.Contains(b, "->") || !isAllASCIIDigits(a) || !isAllASCIIDigits(b) {
			return day05Button{}, fmt.Errorf("y2026 day05: invalid replace button %q", tok)
		}
		return day05Button{
			kind:   day05BtnReplace,
			aStr:   a,
			bStr:   b,
			aBytes: []byte(a),
			bBytes: []byte(b),
		}, nil
	default:
		if !isAllASCIIDigits(tok) {
			return day05Button{}, fmt.Errorf("y2026 day05: unknown button %q", tok)
		}
		return makeNumericButton(day05BtnAppend, tok, "")
	}
}

func makeNumericButton(kind day05BtnKind, aStr, bStr string) (day05Button, error) {
	aBig, ok := new(big.Int).SetString(aStr, 10)
	if !ok {
		return day05Button{}, fmt.Errorf("y2026 day05: invalid number %q", aStr)
	}
	aVal, aFitsU64 := day05ParseU64([]byte(aStr))

	var pow10 uint64
	if kind == day05BtnAppend && len(aStr) <= 19 {
		pow10 = 1
		for i := 0; i < len(aStr); i++ {
			pow10 *= 10
		}
	}

	return day05Button{
		kind:     kind,
		aStr:     aStr,
		bStr:     bStr,
		aVal:     aVal,
		aBig:     aBig,
		aFitsU64: aFitsU64,
		pow10:    pow10,
	}, nil
}

func parseDay05Buttons(ctx context.Context, input string) ([]day05Button, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	type btnKey struct {
		kind day05BtnKind
		aStr string
		bStr string
	}

	seen := make(map[btnKey]struct{})
	var buttons []day05Button

	i := 0
	n := len(input)
	for i < n {
		if i&1023 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}

		for i < n && isASCIIWhitespace(input[i]) {
			i++
		}
		if i >= n {
			break
		}

		if input[i] != '[' {
			return nil, fmt.Errorf("y2026 day05: expected '[' at byte %d, got %q", i, input[i])
		}
		i++
		start := i
		for i < n && input[i] != ']' {
			if input[i] == '[' {
				return nil, fmt.Errorf("y2026 day05: nested '[' at byte %d", i)
			}
			i++
		}
		if i >= n {
			return nil, fmt.Errorf("y2026 day05: unclosed '[' starting at byte %d", start-1)
		}

		btn, err := parseDay05ButtonToken(input[start:i])
		if err != nil {
			return nil, err
		}
		i++ // consume ']'

		key := btnKey{kind: btn.kind, aStr: btn.aStr, bStr: btn.bStr}
		if _, dup := seen[key]; !dup {
			seen[key] = struct{}{}
			buttons = append(buttons, btn)
		}
	}

	if len(buttons) == 0 {
		return nil, fmt.Errorf("y2026 day05: empty input")
	}
	return buttons, nil
}

func applyDay05ButtonU64(v uint64, btn day05Button, scratch *[24]byte) (uint64, string, bool) {
	switch btn.kind {
	case day05BtnAppend:
		if v == 0 {
			if btn.aFitsU64 {
				return btn.aVal, "", true
			}
			return 0, btn.aBig.String(), false
		}
		if btn.aFitsU64 && btn.pow10 > 0 {
			hi, lo := bits.Mul64(v, btn.pow10)
			if hi == 0 {
				sum, carry := bits.Add64(lo, btn.aVal, 0)
				if carry == 0 {
					return sum, "", true
				}
			}
		}
		dec := strconv.AppendUint(scratch[:0], v, 10)
		combined := string(dec) + btn.aStr
		if u, ok := day05ParseU64([]byte(combined)); ok {
			return u, "", true
		}
		return 0, combined, false

	case day05BtnMul:
		if v == 0 || (btn.aFitsU64 && btn.aVal == 0) {
			return 0, "", true
		}
		if btn.aFitsU64 {
			hi, lo := bits.Mul64(v, btn.aVal)
			if hi == 0 {
				return lo, "", true
			}
		}
		prod := new(big.Int).Mul(new(big.Int).SetUint64(v), btn.aBig)
		return 0, prod.String(), false

	case day05BtnDiv:
		if btn.aFitsU64 {
			return v / btn.aVal, "", true
		}
		return 0, "", true

	case day05BtnReplace:
		dec := strconv.AppendUint(scratch[:0], v, 10)
		if !bytes.Contains(dec, btn.aBytes) {
			return v, "", true
		}
		replaced := bytes.ReplaceAll(dec, btn.aBytes, btn.bBytes)
		trimmed := day05CanonicalBytes(replaced)
		if len(trimmed) == 0 {
			return 0, "", true
		}
		if u, ok := day05ParseU64(trimmed); ok {
			return u, "", true
		}
		return 0, string(trimmed), false

	case day05BtnOct:
		if v == 0 {
			return 0, "", true
		}
		oct := strconv.AppendUint(scratch[:0], v, 8)
		if u, ok := day05ParseU64(oct); ok {
			return u, "", true
		}
		return 0, string(oct), false

	case day05BtnBksp:
		return v / 10, "", true

	default:
		return v, "", true
	}
}

func applyDay05ButtonBig(s string, btn day05Button) (uint64, string, bool) {
	switch btn.kind {
	case day05BtnAppend:
		return 0, s + btn.aStr, false

	case day05BtnMul:
		if btn.aFitsU64 && btn.aVal == 0 {
			return 0, "", true
		}
		n, _ := new(big.Int).SetString(s, 10)
		prod := new(big.Int).Mul(n, btn.aBig)
		return 0, prod.String(), false

	case day05BtnDiv:
		n, _ := new(big.Int).SetString(s, 10)
		q := new(big.Int).Quo(n, btn.aBig)
		if q.IsUint64() {
			return q.Uint64(), "", true
		}
		return 0, q.String(), false

	case day05BtnReplace:
		sb := []byte(s)
		if !bytes.Contains(sb, btn.aBytes) {
			return 0, s, false
		}
		replaced := bytes.ReplaceAll(sb, btn.aBytes, btn.bBytes)
		trimmed := day05CanonicalBytes(replaced)
		if len(trimmed) == 0 {
			return 0, "", true
		}
		if u, ok := day05ParseU64(trimmed); ok {
			return u, "", true
		}
		return 0, string(trimmed), false

	case day05BtnOct:
		n, _ := new(big.Int).SetString(s, 10)
		octStr := n.Text(8)
		if u, ok := day05ParseU64([]byte(octStr)); ok {
			return u, "", true
		}
		return 0, octStr, false

	case day05BtnBksp:
		if len(s) <= 1 {
			return 0, "", true
		}
		rem := s[:len(s)-1]
		if u, ok := day05ParseU64([]byte(rem)); ok {
			return u, "", true
		}
		return 0, rem, false

	default:
		return 0, s, false
	}
}

func solveDay05Reachable(ctx context.Context, buttons []day05Button, maxPresses int) (map[uint64]struct{}, map[string]struct{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	visitedU64 := map[uint64]struct{}{0: {}}
	frontierU64 := []uint64{0}
	visitedBig := make(map[string]struct{})
	var frontierBig []string

	var scratch [24]byte
	ops := 0

	for step := 0; step < maxPresses; step++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}

		isLast := step == maxPresses-1
		var nextU64 []uint64
		var nextBig []string

		for _, v := range frontierU64 {
			for idx := range buttons {
				if ops&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return nil, nil, err
					}
				}
				ops++

				nu, ns, isU64 := applyDay05ButtonU64(v, buttons[idx], &scratch)
				if isU64 {
					if _, seen := visitedU64[nu]; !seen {
						visitedU64[nu] = struct{}{}
						if !isLast {
							nextU64 = append(nextU64, nu)
						}
					}
				} else {
					if _, seen := visitedBig[ns]; !seen {
						visitedBig[ns] = struct{}{}
						if !isLast {
							nextBig = append(nextBig, ns)
						}
					}
				}
			}
		}

		for _, s := range frontierBig {
			for idx := range buttons {
				if ops&1023 == 0 {
					if err := ctx.Err(); err != nil {
						return nil, nil, err
					}
				}
				ops++

				nu, ns, isU64 := applyDay05ButtonBig(s, buttons[idx])
				if isU64 {
					if _, seen := visitedU64[nu]; !seen {
						visitedU64[nu] = struct{}{}
						if !isLast {
							nextU64 = append(nextU64, nu)
						}
					}
				} else {
					if _, seen := visitedBig[ns]; !seen {
						visitedBig[ns] = struct{}{}
						if !isLast {
							nextBig = append(nextBig, ns)
						}
					}
				}
			}
		}

		frontierU64 = nextU64
		frontierBig = nextBig
		if len(frontierU64) == 0 && len(frontierBig) == 0 {
			break
		}
	}

	return visitedU64, visitedBig, nil
}

func solveDay05Part1(ctx context.Context, input string) (string, error) {
	buttons, err := parseDay05Buttons(ctx, input)
	if err != nil {
		return "", err
	}

	visitedU64, visitedBig, err := solveDay05Reachable(ctx, buttons, 3)
	if err != nil {
		return "", err
	}

	total := new(big.Int)
	addend := new(big.Int)
	for v := range visitedU64 {
		addend.SetUint64(v)
		total.Add(total, addend)
	}
	for s := range visitedBig {
		addend.SetString(s, 10)
		total.Add(total, addend)
	}

	return total.String(), nil
}

func solveDay05ReachableFourDigit(ctx context.Context, buttons []day05Button) ([]uint64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var visited [day05MaxScreenVal + 1]bool
	visited[0] = true
	queue := make([]uint64, 1, 256)
	queue[0] = 0

	var scratch [24]byte
	ops := 0

	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for idx := range buttons {
			if ops&1023 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			ops++

			nu, _, isU64 := applyDay05ButtonU64(v, buttons[idx], &scratch)
			if !isU64 || nu > day05MaxScreenVal {
				continue
			}
			if !visited[nu] {
				visited[nu] = true
				queue = append(queue, nu)
			}
		}
	}

	return queue, nil
}

func solveDay05Part2(ctx context.Context, input string) (string, error) {
	buttons, err := parseDay05Buttons(ctx, input)
	if err != nil {
		return "", err
	}

	reachable, err := solveDay05ReachableFourDigit(ctx, buttons)
	if err != nil {
		return "", err
	}

	var total uint64
	for _, v := range reachable {
		total += v
	}

	return strconv.FormatUint(total, 10), nil
}

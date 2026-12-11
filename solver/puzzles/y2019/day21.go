package y2019

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

const (
	day21MaxASCII         = 127
	day21MaxASCIILogBytes = 4096
)

const day21Part1PrimaryScript = "" +
	"NOT A J\n" +
	"NOT B T\n" +
	"OR T J\n" +
	"NOT C T\n" +
	"OR T J\n" +
	"AND D J\n" +
	"WALK\n"

var day21Part1CandidateScripts = []string{
	// (!A || !B || !C) && D
	day21Part1PrimaryScript,
	// (!A || !C) && D
	"NOT A J\nNOT C T\nOR T J\nAND D J\nWALK\n",
	// (!A || !B) && D
	"NOT A J\nNOT B T\nOR T J\nAND D J\nWALK\n",
	// (!A || (!B && !C)) && D
	"NOT B T\nNOT C J\nAND T J\nNOT A T\nOR T J\nAND D J\nWALK\n",
	// !A && D
	"NOT A J\nAND D J\nWALK\n",
	// (!A || (!B && C)) && D
	"NOT B T\nAND C T\nNOT A J\nOR T J\nAND D J\nWALK\n",
	// (!A || (B && !C)) && D
	"NOT C T\nAND B T\nNOT A J\nOR T J\nAND D J\nWALK\n",
	// (!A || (B != C)) && D
	"NOT B T\nAND C T\nNOT C J\nAND B J\nOR T J\nNOT A T\nOR T J\nAND D J\nWALK\n",
}

func init() {
	registry.Register(2019, 21, 1, solveDay21Part1)
}

func runDay21Springscript(ctx context.Context, program []int64, script string) (int64, bool, string, error) {
	if err := ctx.Err(); err != nil {
		return 0, false, "", err
	}
	if len(program) == 0 {
		return 0, false, "", fmt.Errorf("y2019 day21: empty program")
	}

	inputIdx := 0
	readInput := func() (int64, error) {
		if inputIdx >= len(script) {
			return 0, fmt.Errorf("y2019 day21: unexpected input request after springscript")
		}
		ch := int64(script[inputIdx])
		inputIdx++
		return ch, nil
	}

	var damage int64
	hasDamage := false
	var asciiBuf strings.Builder

	writeOutput := func(val int64) error {
		if val < 0 {
			return fmt.Errorf("y2019 day21: unexpected negative output %d", val)
		}
		if val > day21MaxASCII {
			damage = val
			hasDamage = true
			return nil
		}
		if asciiBuf.Len() < day21MaxASCIILogBytes {
			asciiBuf.WriteByte(byte(val))
		}
		return nil
	}

	if err := runDay11Intcode(ctx, program, readInput, writeOutput); err != nil {
		return 0, false, asciiBuf.String(), fmt.Errorf("y2019 day21: %w", err)
	}

	return damage, hasDamage, asciiBuf.String(), nil
}

func solveDay21Part1(ctx context.Context, input string) (string, error) {
	program, err := parseDay05Program(ctx, input)
	if err != nil {
		return "", fmt.Errorf("y2019 day21: %w", err)
	}

	var firstASCII string
	for i, script := range day21Part1CandidateScripts {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		damage, ok, asciiOut, err := runDay21Springscript(ctx, program, script)
		if err != nil {
			return "", err
		}
		if ok {
			return strconv.FormatInt(damage, 10), nil
		}
		if i == 0 {
			firstASCII = asciiOut
		}
	}

	return "", fmt.Errorf("y2019 day21: springdroid failed to cross hull (output: %q)", strings.TrimSpace(firstASCII))
}

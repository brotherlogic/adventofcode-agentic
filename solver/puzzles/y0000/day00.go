// Package y0000 implements Year 0 smoke-test puzzles for the Super Solver.
package y0000

import (
	"context"

	"github.com/brotherlogic/adventofcode-agentic/solver/registry"
)

func init() {
	registry.Register(0, 0, 1, solveDay00Part1)
}

func solveDay00Part1(_ context.Context, _ string) (string, error) {
	return "123", nil
}

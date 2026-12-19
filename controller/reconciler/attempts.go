package reconciler

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const (
	// FailureClassTimeout indicates the Super Solver exceeded its per-solve timeout.
	FailureClassTimeout = "timeout"
	// FailureClassRuntimeError indicates a solver runtime error, panic, or empty answer.
	FailureClassRuntimeError = "runtime_error"
	// FailureClassDuplicateAnswer indicates a build produced a previously rejected answer.
	FailureClassDuplicateAnswer = "duplicate_answer"
	// FailureClassWrongTooHigh indicates Advent of Code reported the submitted answer is too high.
	FailureClassWrongTooHigh = "wrong_answer_too_high"
	// FailureClassWrongTooLow indicates Advent of Code reported the submitted answer is too low.
	FailureClassWrongTooLow = "wrong_answer_too_low"
	// FailureClassWrong indicates Advent of Code rejected the answer without a directional hint.
	FailureClassWrong = "wrong_answer"

	// FailureLabelPrefix is the GitHub label prefix applied alongside DefaultStuckLabel when parking.
	FailureLabelPrefix = "failure:"
	// DefaultStuckLabel is the default GitHub label applied when a puzzle exhausts its retry budget.
	DefaultStuckLabel = "stuck"
)

// normalizeParkReason maps granular failure classes into the 4 low-cardinality
// categories used for GitHub failure:* labels and Prometheus metrics.
func normalizeParkReason(failureClass string) string {
	switch strings.ToLower(strings.TrimSpace(failureClass)) {
	case FailureClassTimeout:
		return FailureClassTimeout
	case FailureClassRuntimeError, "", "empty_answer":
		return FailureClassRuntimeError
	case FailureClassDuplicateAnswer:
		return FailureClassDuplicateAnswer
	case FailureClassWrongTooHigh, FailureClassWrongTooLow, FailureClassWrong:
		return FailureClassWrong
	default:
		return FailureClassRuntimeError
	}
}

func failureLabel(failureClass string) string {
	return FailureLabelPrefix + normalizeParkReason(failureClass)
}

func failureClassForOutcome(outcome aoc.SubmitOutcome) string {
	switch outcome {
	case aoc.OutcomeTooHigh:
		return FailureClassWrongTooHigh
	case aoc.OutcomeTooLow:
		return FailureClassWrongTooLow
	default:
		return FailureClassWrong
	}
}

// countWrongAnswerSubmissions counts AoC wrong-answer submission records across
// all attempt cycles (wrong_answer, wrong_answer_too_high, wrong_answer_too_low).
// Duplicate skips, runtime errors, and timeouts are excluded. Nil-safe.
func countWrongAnswerSubmissions(attempts *pb.StoredPuzzleAttempts) int32 {
	if attempts == nil {
		return 0
	}
	var count int32
	for _, rec := range attempts.GetAttempts() {
		if rec == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(rec.GetFailureClass())) {
		case FailureClassWrong, FailureClassWrongTooHigh, FailureClassWrongTooLow:
			count++
		}
	}
	return count
}

// updateBounds tightens inferred lower/upper integer bounds from TOO_LOW and
// TOO_HIGH outcomes without mutating the caller's NumericBounds value.
func updateBounds(bounds *pb.NumericBounds, outcome aoc.SubmitOutcome, answer string) *pb.NumericBounds {
	if outcome != aoc.OutcomeTooLow && outcome != aoc.OutcomeTooHigh {
		return bounds
	}
	v, err := strconv.ParseInt(strings.TrimSpace(answer), 10, 64)
	if err != nil {
		return bounds
	}

	var next *pb.NumericBounds
	if bounds != nil {
		next = &pb.NumericBounds{
			HasLower: bounds.GetHasLower(),
			Lower:    bounds.GetLower(),
			HasUpper: bounds.GetHasUpper(),
			Upper:    bounds.GetUpper(),
		}
	} else {
		next = &pb.NumericBounds{}
	}

	switch outcome {
	case aoc.OutcomeTooLow:
		if !next.HasLower || v > next.Lower {
			next.Lower = v
			next.HasLower = true
		}
	case aoc.OutcomeTooHigh:
		if !next.HasUpper || v < next.Upper {
			next.Upper = v
			next.HasUpper = true
		}
	}
	return next
}

// formatBoundsSummary returns a human-readable summary of inferred bounds,
// returning "" when no bounds have been observed and safely describing
// contradictory bounds without panicking.
func formatBoundsSummary(bounds *pb.NumericBounds) string {
	if bounds == nil || (!bounds.GetHasLower() && !bounds.GetHasUpper()) {
		return ""
	}
	hasLower := bounds.GetHasLower()
	hasUpper := bounds.GetHasUpper()
	lower := bounds.GetLower()
	upper := bounds.GetUpper()

	if hasLower && hasUpper {
		if lower >= upper {
			return fmt.Sprintf("conflicting bounds observed (answer > %d and answer < %d)", lower, upper)
		}
		return fmt.Sprintf("%d < answer < %d", lower, upper)
	}
	if hasLower {
		return fmt.Sprintf("answer > %d", lower)
	}
	return fmt.Sprintf("answer < %d", upper)
}

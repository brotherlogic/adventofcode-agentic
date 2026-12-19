package reconciler

import (
	"strings"
	"testing"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func TestFailureConstants(t *testing.T) {
	if FailureClassTimeout != "timeout" {
		t.Fatalf("FailureClassTimeout = %q, want %q", FailureClassTimeout, "timeout")
	}
	if FailureClassRuntimeError != "runtime_error" {
		t.Fatalf("FailureClassRuntimeError = %q, want %q", FailureClassRuntimeError, "runtime_error")
	}
	if FailureClassDuplicateAnswer != "duplicate_answer" {
		t.Fatalf("FailureClassDuplicateAnswer = %q, want %q", FailureClassDuplicateAnswer, "duplicate_answer")
	}
	if FailureClassWrongTooHigh != "wrong_answer_too_high" {
		t.Fatalf("FailureClassWrongTooHigh = %q, want %q", FailureClassWrongTooHigh, "wrong_answer_too_high")
	}
	if FailureClassWrongTooLow != "wrong_answer_too_low" {
		t.Fatalf("FailureClassWrongTooLow = %q, want %q", FailureClassWrongTooLow, "wrong_answer_too_low")
	}
	if FailureClassWrong != "wrong_answer" {
		t.Fatalf("FailureClassWrong = %q, want %q", FailureClassWrong, "wrong_answer")
	}
	if FailureLabelPrefix != "failure:" {
		t.Fatalf("FailureLabelPrefix = %q, want %q", FailureLabelPrefix, "failure:")
	}
	if DefaultStuckLabel != "stuck" {
		t.Fatalf("DefaultStuckLabel = %q, want %q", DefaultStuckLabel, "stuck")
	}
}

func TestNormalizeParkReasonAndLabel(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		want      string
		wantLabel string
	}{
		{name: "timeout", in: FailureClassTimeout, want: "timeout", wantLabel: "failure:timeout"},
		{name: "timeout_whitespace_case", in: "  TIMEOUT \n", want: "timeout", wantLabel: "failure:timeout"},
		{name: "runtime_error", in: FailureClassRuntimeError, want: "runtime_error", wantLabel: "failure:runtime_error"},
		{name: "empty_answer", in: "empty_answer", want: "runtime_error", wantLabel: "failure:runtime_error"},
		{name: "empty_string", in: "", want: "runtime_error", wantLabel: "failure:runtime_error"},
		{name: "whitespace_only", in: "  \t\n ", want: "runtime_error", wantLabel: "failure:runtime_error"},
		{name: "unknown_fallback", in: "unexpected_class", want: "runtime_error", wantLabel: "failure:runtime_error"},
		{name: "duplicate_answer", in: FailureClassDuplicateAnswer, want: "duplicate_answer", wantLabel: "failure:duplicate_answer"},
		{name: "wrong_too_high", in: FailureClassWrongTooHigh, want: "wrong_answer", wantLabel: "failure:wrong_answer"},
		{name: "wrong_too_low", in: FailureClassWrongTooLow, want: "wrong_answer", wantLabel: "failure:wrong_answer"},
		{name: "wrong", in: FailureClassWrong, want: "wrong_answer", wantLabel: "failure:wrong_answer"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeParkReason(tc.in)
			if got != tc.want {
				t.Fatalf("normalizeParkReason(%q) = %q, want %q", tc.in, got, tc.want)
			}
			gotLabel := failureLabel(tc.in)
			if gotLabel != tc.wantLabel {
				t.Fatalf("failureLabel(%q) = %q, want %q", tc.in, gotLabel, tc.wantLabel)
			}
		})
	}
}

func TestFailureClassForOutcome(t *testing.T) {
	tests := []struct {
		outcome aoc.SubmitOutcome
		want    string
	}{
		{outcome: aoc.OutcomeTooHigh, want: FailureClassWrongTooHigh},
		{outcome: aoc.OutcomeTooLow, want: FailureClassWrongTooLow},
		{outcome: aoc.OutcomeWrong, want: FailureClassWrong},
	}

	for _, tc := range tests {
		if got := failureClassForOutcome(tc.outcome); got != tc.want {
			t.Fatalf("failureClassForOutcome(%q) = %q, want %q", tc.outcome, got, tc.want)
		}
	}
}

func TestUpdateBounds(t *testing.T) {
	t.Run("nil_bounds_too_low", func(t *testing.T) {
		got := updateBounds(nil, aoc.OutcomeTooLow, "100")
		if got == nil || !got.GetHasLower() || got.GetLower() != 100 || got.GetHasUpper() {
			t.Fatalf("got %+v, want HasLower=true Lower=100 HasUpper=false", got)
		}
	})

	t.Run("nil_bounds_too_high", func(t *testing.T) {
		got := updateBounds(nil, aoc.OutcomeTooHigh, "500")
		if got == nil || !got.GetHasUpper() || got.GetUpper() != 500 || got.GetHasLower() {
			t.Fatalf("got %+v, want HasUpper=true Upper=500 HasLower=false", got)
		}
	})

	t.Run("tighten_and_ignore_looser_without_mutating_input", func(t *testing.T) {
		orig := &pb.NumericBounds{HasLower: true, Lower: 100, HasUpper: true, Upper: 500}
		// Tighter lower
		b1 := updateBounds(orig, aoc.OutcomeTooLow, "200")
		if orig.GetLower() != 100 {
			t.Fatalf("input bounds mutated: Lower=%d, want 100", orig.GetLower())
		}
		if b1.GetLower() != 200 || b1.GetUpper() != 500 {
			t.Fatalf("b1 = %+v, want [200, 500]", b1)
		}
		// Looser lower ignored
		b2 := updateBounds(b1, aoc.OutcomeTooLow, "150")
		if b2.GetLower() != 200 || b2.GetUpper() != 500 {
			t.Fatalf("b2 = %+v, want [200, 500]", b2)
		}
		// Tighter upper
		b3 := updateBounds(b2, aoc.OutcomeTooHigh, "350")
		if b3.GetLower() != 200 || b3.GetUpper() != 350 {
			t.Fatalf("b3 = %+v, want [200, 350]", b3)
		}
		// Looser upper ignored
		b4 := updateBounds(b3, aoc.OutcomeTooHigh, "400")
		if b4.GetLower() != 200 || b4.GetUpper() != 350 {
			t.Fatalf("b4 = %+v, want [200, 350]", b4)
		}
	})

	t.Run("negative_and_whitespace_padded", func(t *testing.T) {
		b := updateBounds(nil, aoc.OutcomeTooLow, "  -50 \n")
		b = updateBounds(b, aoc.OutcomeTooHigh, "\t-10 ")
		if !b.GetHasLower() || b.GetLower() != -50 || !b.GetHasUpper() || b.GetUpper() != -10 {
			t.Fatalf("got %+v, want Lower=-50 Upper=-10", b)
		}
	})

	t.Run("non_numeric_answers_leave_bounds_untouched", func(t *testing.T) {
		if got := updateBounds(nil, aoc.OutcomeTooLow, "ABCD"); got != nil {
			t.Fatalf("got %+v, want nil", got)
		}
		orig := &pb.NumericBounds{HasLower: true, Lower: 10}
		for _, ans := range []string{"", "   ", "EFGH", "12.34", "99999999999999999999999999999"} {
			got := updateBounds(orig, aoc.OutcomeTooHigh, ans)
			if got.GetHasLower() != true || got.GetLower() != 10 || got.GetHasUpper() {
				t.Fatalf("answer %q altered bounds to %+v", ans, got)
			}
		}
	})

	t.Run("non_bound_outcomes_leave_bounds_untouched", func(t *testing.T) {
		orig := &pb.NumericBounds{HasLower: true, Lower: 10}
		for _, outcome := range []aoc.SubmitOutcome{aoc.OutcomeWrong, aoc.OutcomeCorrect} {
			got := updateBounds(orig, outcome, "20")
			if got.GetHasLower() != true || got.GetLower() != 10 || got.GetHasUpper() {
				t.Fatalf("outcome %q altered bounds to %+v", outcome, got)
			}
		}
	})

	t.Run("conflicting_bounds_stored_and_formatted_safely", func(t *testing.T) {
		b := updateBounds(nil, aoc.OutcomeTooLow, "200")
		b = updateBounds(b, aoc.OutcomeTooHigh, "150")
		if !b.GetHasLower() || !b.GetHasUpper() || b.GetLower() != 200 || b.GetUpper() != 150 {
			t.Fatalf("got %+v, want Lower=200 Upper=150", b)
		}
		summary := formatBoundsSummary(b)
		if !strings.Contains(summary, "200") || !strings.Contains(summary, "150") || !strings.Contains(strings.ToLower(summary), "conflict") {
			t.Fatalf("formatBoundsSummary(%+v) = %q, want conflicting bounds note mentioning 200 and 150", b, summary)
		}

		equal := &pb.NumericBounds{HasLower: true, Lower: 42, HasUpper: true, Upper: 42}
		equalSummary := formatBoundsSummary(equal)
		if !strings.Contains(equalSummary, "42") || !strings.Contains(strings.ToLower(equalSummary), "conflict") {
			t.Fatalf("formatBoundsSummary(%+v) = %q, want conflicting bounds note mentioning 42", equal, equalSummary)
		}
	})
}

func TestFormatBoundsSummary(t *testing.T) {
	tests := []struct {
		name   string
		bounds *pb.NumericBounds
		want   string
	}{
		{name: "nil", bounds: nil, want: ""},
		{name: "empty", bounds: &pb.NumericBounds{}, want: ""},
		{name: "lower_only", bounds: &pb.NumericBounds{HasLower: true, Lower: 10}, want: "answer > 10"},
		{name: "upper_only", bounds: &pb.NumericBounds{HasUpper: true, Upper: 50}, want: "answer < 50"},
		{name: "both_valid", bounds: &pb.NumericBounds{HasLower: true, Lower: -5, HasUpper: true, Upper: 25}, want: "-5 < answer < 25"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatBoundsSummary(tc.bounds)
			if got != tc.want {
				t.Fatalf("formatBoundsSummary(%+v) = %q, want %q", tc.bounds, got, tc.want)
			}
		})
	}
}

func TestCountWrongAnswerSubmissions(t *testing.T) {
	tests := []struct {
		name     string
		attempts *pb.StoredPuzzleAttempts
		want     int32
	}{
		{name: "nil", attempts: nil, want: 0},
		{name: "empty", attempts: &pb.StoredPuzzleAttempts{}, want: 0},
		{
			name: "nil_record_skipped",
			attempts: &pb.StoredPuzzleAttempts{
				Attempts: []*pb.PuzzleAttemptRecord{
					nil,
					{AttemptNumber: 1, Cycle: 1, FailureClass: FailureClassWrong},
					nil,
				},
			},
			want: 1,
		},
		{
			name: "counts_wrong_classes_across_cycles_and_case_whitespace",
			attempts: &pb.StoredPuzzleAttempts{
				Attempts: []*pb.PuzzleAttemptRecord{
					{AttemptNumber: 1, Cycle: 1, FailureClass: FailureClassWrong},
					{AttemptNumber: 2, Cycle: 1, FailureClass: "  WRONG_ANSWER_TOO_HIGH "},
					{AttemptNumber: 3, Cycle: 2, FailureClass: FailureClassWrongTooLow},
					{AttemptNumber: 4, Cycle: 3, FailureClass: FailureClassWrongTooHigh},
					{AttemptNumber: 5, Cycle: 3, FailureClass: "\twrong_answer\n"},
				},
			},
			want: 5,
		},
		{
			name: "excludes_duplicate_runtime_timeout_empty_unknown",
			attempts: &pb.StoredPuzzleAttempts{
				Attempts: []*pb.PuzzleAttemptRecord{
					{AttemptNumber: 1, Cycle: 1, FailureClass: FailureClassDuplicateAnswer},
					{AttemptNumber: 2, Cycle: 1, FailureClass: FailureClassRuntimeError},
					{AttemptNumber: 3, Cycle: 1, FailureClass: FailureClassTimeout},
					{AttemptNumber: 4, Cycle: 1, FailureClass: ""},
					{AttemptNumber: 5, Cycle: 1, FailureClass: "unknown_class"},
					{AttemptNumber: 6, Cycle: 2, FailureClass: FailureClassWrongTooLow},
					{AttemptNumber: 7, Cycle: 2, FailureClass: FailureClassDuplicateAnswer},
				},
			},
			want: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := countWrongAnswerSubmissions(tc.attempts); got != tc.want {
				t.Fatalf("countWrongAnswerSubmissions() = %d, want %d", got, tc.want)
			}
		})
	}
}

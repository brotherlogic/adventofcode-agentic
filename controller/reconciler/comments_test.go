package reconciler

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

func TestSanitizeErrorAndAnswerText(t *testing.T) {
	puzzleInput := []byte("short\nsecret-line-alpha\nsecond-secret-line\nxy\n")
	fakeSession := "session=" + strings.Repeat("a", 64)
	fakeHex := strings.Repeat("0123456789abcdef", 4) // 64 hex chars

	t.Run("redacts_secrets_and_input_in_error_and_answer", func(t *testing.T) {
		raw := "\x1b[31mpanic\x1b[0m: full=" + strings.TrimSpace(string(puzzleInput)) +
			" line=secret-line-alpha " + fakeSession +
			" Authorization: Bearer tok_live_12345 Cookie: foo=bar token=abc secret=xyz hex=" + fakeHex + "\n\tshort"

		errOut := sanitizeErrorText(raw, puzzleInput)
		ansOut := sanitizeAnswerText(raw, puzzleInput)

		for label, out := range map[string]string{"error": errOut, "answer": ansOut} {
			for _, forbidden := range []string{
				"secret-line-alpha",
				"second-secret-line",
				fakeSession,
				"tok_live_12345",
				"foo=bar",
				"token=abc",
				"secret=xyz",
				fakeHex,
				"\x1b",
				"\n",
				"\t",
			} {
				if strings.Contains(out, forbidden) {
					t.Fatalf("%s sanitized output leaked %q: %q", label, forbidden, out)
				}
			}
			if !strings.Contains(out, "[redacted-input]") {
				t.Fatalf("%s output missing [redacted-input]: %q", label, out)
			}
			if !strings.Contains(out, "[redacted]") {
				t.Fatalf("%s output missing [redacted]: %q", label, out)
			}
		}
	})

	t.Run("short_input_lines_under_6_chars_not_over_redacted", func(t *testing.T) {
		input := []byte("12\n345\nsecretline\n")
		out := sanitizeAnswerText("42 and secretline", input)
		if !strings.Contains(out, "42") {
			t.Fatalf("expected short non-matching answer to remain, got %q", out)
		}
		if strings.Contains(out, "secretline") || !strings.Contains(out, "[redacted-input]") {
			t.Fatalf("expected long input line to be redacted, got %q", out)
		}
	})

	t.Run("rune_capping_preserves_valid_utf8", func(t *testing.T) {
		longErr := strings.Repeat("é", maxSanitizedErrorRunes+25)
		errOut := sanitizeErrorText(longErr, nil)
		if !utf8.ValidString(errOut) {
			t.Fatalf("errOut is invalid UTF-8: %q", errOut)
		}
		if !strings.HasSuffix(errOut, "...") {
			t.Fatalf("errOut = %q, want ... suffix", errOut)
		}
		if utf8.RuneCountInString(errOut) != maxSanitizedErrorRunes+3 {
			t.Fatalf("errOut rune count = %d, want %d", utf8.RuneCountInString(errOut), maxSanitizedErrorRunes+3)
		}

		longAns := strings.Repeat("λ", maxSanitizedAnswerRunes+20)
		ansOut := sanitizeAnswerText(longAns, nil)
		if !utf8.ValidString(ansOut) {
			t.Fatalf("ansOut is invalid UTF-8: %q", ansOut)
		}
		if !strings.HasSuffix(ansOut, "...") {
			t.Fatalf("ansOut = %q, want ... suffix", ansOut)
		}
		if utf8.RuneCountInString(ansOut) != maxSanitizedAnswerRunes+3 {
			t.Fatalf("ansOut rune count = %d, want %d", utf8.RuneCountInString(ansOut), maxSanitizedAnswerRunes+3)
		}
	})

	t.Run("whitespace_only_returns_empty", func(t *testing.T) {
		if got := sanitizeAnswerText(" \n\t ", nil); got != "" {
			t.Fatalf("got %q, want empty string", got)
		}
	})
}

func TestFormatFailureDiagnosticComment(t *testing.T) {
	puzzleInput := []byte("alpha-puzzle-line\nbeta-puzzle-line\n")
	fakeSession := "session=" + strings.Repeat("b", 64)

	t.Run("wrong_answer_with_cooldown_bounds_and_attempt_table", func(t *testing.T) {
		got := formatFailureDiagnosticComment(failureDiagnosticParams{
			Year:               2015,
			Day:                3,
			Part:               1,
			FailureClass:       FailureClassWrongTooLow,
			BuildVersion:       "v1.2.3\n",
			DurationMs:         42,
			Cooldown:           65 * time.Second,
			WrongAnswerRetries: 2,
			MaxWrongRetries:    5,
			RuntimeRetries:     1,
			MaxRuntimeRetries:  3,
			Cycle:              1,
			Answer:             "1234",
			PuzzleInput:        puzzleInput,
			Bounds:             &pb.NumericBounds{HasLower: true, Lower: 1234, HasUpper: true, Upper: 5000},
			Attempts: []*pb.PuzzleAttemptRecord{
				{
					AttemptNumber:   1,
					Cycle:           1,
					BuildVersion:    "v1.2.2",
					FailureClass:    FailureClassRuntimeError,
					DurationMs:      15,
					SanitizedDetail: "nil pointer",
				},
				{
					AttemptNumber:   2,
					Cycle:           1,
					BuildVersion:    "v1.2.3",
					FailureClass:    FailureClassWrongTooLow,
					SanitizedAnswer: "1234 | alpha-puzzle-line",
					AocHint:         "too_low",
					DurationMs:      42,
				},
			},
			SolverLabel: DefaultSolverLabel,
		})

		for _, want := range []string{
			"2015 Day 3 Part 1",
			FailureClassWrongTooLow,
			"v1.2.3",
			"42ms",
			"1m5s",
			"2/5",
			"1/3",
			"Cycle: `1`",
			"1234 < answer < 5000",
			"| 1 | 1 | v1.2.2 | runtime_error |",
			"| 2 | 1 | v1.2.3 | wrong_answer_too_low |",
			"too_low",
			DefaultSolverLabel,
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("comment missing %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, "alpha-puzzle-line") {
			t.Fatalf("comment leaked puzzle input line:\n%s", got)
		}
	})

	t.Run("duplicate_answer_with_prior_hint_and_no_cooldown", func(t *testing.T) {
		got := formatFailureDiagnosticComment(failureDiagnosticParams{
			Year:               2015,
			Day:                3,
			Part:               2,
			FailureClass:       FailureClassDuplicateAnswer,
			BuildVersion:       "v1.2.4",
			DurationMs:         19,
			Cooldown:           0,
			WrongAnswerRetries: 3,
			MaxWrongRetries:    5,
			RuntimeRetries:     0,
			MaxRuntimeRetries:  3,
			Cycle:              1,
			Answer:             "999",
			PriorHint:          "too_high",
			ErrorDetail:        "detail with " + fakeSession + " and beta-puzzle-line",
			PuzzleInput:        puzzleInput,
			SolverLabel:        DefaultSolverLabel,
		})

		for _, want := range []string{
			FailureClassDuplicateAnswer,
			"already rejected",
			"too_high",
			"999",
			"[redacted]",
			"[redacted-input]",
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("duplicate comment missing %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, "Cooldown") {
			t.Fatalf("duplicate comment should omit cooldown when 0:\n%s", got)
		}
		if strings.Contains(got, fakeSession) || strings.Contains(got, "beta-puzzle-line") {
			t.Fatalf("duplicate comment leaked secret or input:\n%s", got)
		}
	})
}

func TestFormatStuckSummaryComment(t *testing.T) {
	puzzleInput := []byte("secret-input-row\n")
	fakeAuth := "Authorization: Bearer super_secret_token_value"

	got := formatStuckSummaryComment(stuckSummaryParams{
		Year:               2016,
		Day:                7,
		Part:               2,
		FailureClass:       FailureClassWrongTooHigh,
		ParkReason:         "wrong_answer",
		BuildVersion:       "v2.0.5",
		DurationMs:         88,
		WrongAnswerRetries: 5,
		MaxWrongRetries:    5,
		RuntimeRetries:     1,
		MaxRuntimeRetries:  3,
		Cycle:              2,
		Answer:             "8888",
		ErrorDetail:        "failed near secret-input-row with " + fakeAuth,
		PuzzleInput:        puzzleInput,
		Bounds:             &pb.NumericBounds{HasLower: true, Lower: 100, HasUpper: true, Upper: 50}, // conflicting
		Attempts: []*pb.PuzzleAttemptRecord{
			{
				AttemptNumber:   1,
				Cycle:           2,
				BuildVersion:    "v2.0.5",
				FailureClass:    FailureClassWrongTooHigh,
				SanitizedAnswer: "8888",
				AocHint:         "too_high",
				DurationMs:      88,
			},
		},
		StuckLabel: DefaultStuckLabel,
	})

	for _, want := range []string{
		"2016 Day 7 Part 2",
		"stuck",
		"failure:wrong_answer",
		"5/5",
		"1/3",
		"conflicting",
		"100",
		"50",
		"| 1 | 2 | v2.0.5 | wrong_answer_too_high |",
		"aocctl unstick --year 2016 --day 7 --part 2",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("stuck summary missing %q:\n%s", want, got)
		}
	}
	for _, forbidden := range []string{"secret-input-row", "super_secret_token_value"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("stuck summary leaked %q:\n%s", forbidden, got)
		}
	}
}

func TestFormatNewCycleComment(t *testing.T) {
	t.Run("with_bounds", func(t *testing.T) {
		got := formatNewCycleComment(newCycleParams{
			Year:                2015,
			Day:                 9,
			Part:                1,
			Cycle:               2,
			MaxWrongRetries:     5,
			MaxRuntimeRetries:   3,
			RejectedAnswerCount: 4,
			Bounds:              &pb.NumericBounds{HasLower: true, Lower: 120},
			SolverLabel:         DefaultSolverLabel,
		})

		for _, want := range []string{
			"2015 Day 9 Part 1",
			"cycle `2`",
			"0/5",
			"0/3",
			"`4`",
			"answer > 120",
			DefaultSolverLabel,
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("new cycle comment missing %q:\n%s", want, got)
			}
		}
	})

	t.Run("without_bounds", func(t *testing.T) {
		got := formatNewCycleComment(newCycleParams{
			Year:                2015,
			Day:                 9,
			Part:                2,
			Cycle:               3,
			MaxWrongRetries:     5,
			MaxRuntimeRetries:   3,
			RejectedAnswerCount: 0,
			SolverLabel:         DefaultSolverLabel,
		})
		if strings.Contains(got, "Inferred numeric bounds") {
			t.Fatalf("unexpected numeric bounds line when bounds are nil:\n%s", got)
		}
	})
}

func TestFormatIssueBody(t *testing.T) {
	if DefaultSolverLabel != "seraphine-adventofcode-agentic-solve" {
		t.Fatalf("DefaultSolverLabel = %q, want %q", DefaultSolverLabel, "seraphine-adventofcode-agentic-solve")
	}

	t.Run("default_when_empty", func(t *testing.T) {
		got := formatIssueBody(2015, 1, 2, "")
		for _, want := range []string{
			"2015 Day 1 Part 2",
			"aocctl spec --year 2015 --day 1 --part 2",
			"Refs #<N>",
			"`seraphine-adventofcode-agentic-solve`",
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("issue body missing %q:\n%s", want, got)
			}
		}
		if strings.Contains(got, "`seraphine-solver`") {
			t.Fatalf("issue body unexpectedly contained legacy label:\n%s", got)
		}
	})

	t.Run("default_when_whitespace", func(t *testing.T) {
		got := formatIssueBody(2015, 1, 2, "  \t\n ")
		if !strings.Contains(got, "`seraphine-adventofcode-agentic-solve`") {
			t.Fatalf("issue body missing default label fallback:\n%s", got)
		}
	})

	t.Run("custom_label_trimmed", func(t *testing.T) {
		got := formatIssueBody(2015, 1, 2, "  custom-solver-label  ")
		if !strings.Contains(got, "`custom-solver-label`") {
			t.Fatalf("issue body missing trimmed custom label:\n%s", got)
		}
		if strings.Contains(got, DefaultSolverLabel) || strings.Contains(got, "seraphine-solver") {
			t.Fatalf("issue body should use custom label instead of default/legacy:\n%s", got)
		}
	})
}

func TestFormatOrphanCloseComments(t *testing.T) {
	t.Run("solved_orphan", func(t *testing.T) {
		got := formatSolvedOrphanCloseComment(2019, 12, 2)
		for _, want := range []string{"2019 Day 12 Part 2", OrphanReasonSolved} {
			if !strings.Contains(got, want) {
				t.Fatalf("solved orphan comment missing %q:\n%s", want, got)
			}
		}
		lower := strings.ToLower(got)
		for _, forbidden := range []string{"session=", "cookie", "authorization", "token", "puzzle input", "--- day"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("solved orphan comment leaked forbidden token %q:\n%s", forbidden, got)
			}
		}
	})

	t.Run("duplicate_orphan", func(t *testing.T) {
		got := formatDuplicateOrphanCloseComment(2020, 3, 1, 456)
		for _, want := range []string{"2020 Day 3 Part 1", OrphanReasonDuplicate, "#456"} {
			if !strings.Contains(got, want) {
				t.Fatalf("duplicate orphan comment missing %q:\n%s", want, got)
			}
		}
		lower := strings.ToLower(got)
		for _, forbidden := range []string{"session=", "cookie", "authorization", "token", "puzzle input", "--- day"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("duplicate orphan comment leaked forbidden token %q:\n%s", forbidden, got)
			}
		}
	})
}

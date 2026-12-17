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

func TestFormatCleanSlateIssueBody(t *testing.T) {
	t.Run("cycle_header_budgets_labels_and_workflow", func(t *testing.T) {
		gotDefault := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
		})
		for _, want := range []string{
			"2026 Day 7 Part 2",
			"Clean-Slate Retry Cycle 2",
			"`0/8`",
			"`0/5`",
			"aocctl spec --year 2026 --day 7 --part 2",
			"Refs #<N>",
			"do **not** use",
			"Closes #<N>",
			"`" + DefaultSolverLabel + "`",
			"strictly metadata-only",
		} {
			if !strings.Contains(gotDefault, want) {
				t.Fatalf("default clean-slate body missing %q:\n%s", want, gotDefault)
			}
		}

		gotWhitespace := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              1,
			Cycle:             3,
			MaxWrongRetries:   10,
			MaxRuntimeRetries: 6,
			SolverLabel:       "  \t\n ",
		})
		for _, want := range []string{
			"Clean-Slate Retry Cycle 3",
			"`0/10`",
			"`0/6`",
			"`" + DefaultSolverLabel + "`",
		} {
			if !strings.Contains(gotWhitespace, want) {
				t.Fatalf("whitespace label clean-slate body missing %q:\n%s", want, gotWhitespace)
			}
		}

		gotCustom := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              1,
			Cycle:             1, // should clamp to 2
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			SolverLabel:       "  custom-clean-label  ",
		})
		for _, want := range []string{
			"Clean-Slate Retry Cycle 2",
			"`custom-clean-label`",
		} {
			if !strings.Contains(gotCustom, want) {
				t.Fatalf("custom/clamped clean-slate body missing %q:\n%s", want, gotCustom)
			}
		}
		if strings.Contains(gotCustom, DefaultSolverLabel) {
			t.Fatalf("custom clean-slate body should not contain DefaultSolverLabel:\n%s", gotCustom)
		}
	})

	t.Run("part1_vs_part2_instructions", func(t *testing.T) {
		p1 := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2025,
			Day:               4,
			Part:              1,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
		})
		if !strings.Contains(p1, "Rewrite Part 1 from scratch") {
			t.Fatalf("Part 1 body missing clean-slate rewrite instruction:\n%s", p1)
		}
		if strings.Contains(p1, "keep Part 1 intact and passing") {
			t.Fatalf("Part 1 body unexpectedly contained Part 2 preservation instruction:\n%s", p1)
		}

		p2 := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2025,
			Day:               4,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
		})
		for _, want := range []string{
			"Rewrite Part 2 from scratch",
			"keep Part 1 intact and passing",
		} {
			if !strings.Contains(p2, want) {
				t.Fatalf("Part 2 body missing %q:\n%s", want, p2)
			}
		}
	})

	t.Run("deterministic_sorting_of_rejected_answers", func(t *testing.T) {
		rejected := map[string]string{
			"100":   "too_high",
			"20":    "too_low",
			"-5":    "too_low",
			"3":     "wrong",
			"beta":  "wrong",
			"alpha": "",
			"15a":   "wrong",
		}
		expectedLines := []string{
			"- `-5` (`too_low`)",
			"- `3` (`wrong`)",
			"- `20` (`too_low`)",
			"- `100` (`too_high`)",
			"- `15a` (`wrong`)",
			"- `alpha`",
			"- `beta` (`wrong`)",
		}

		var baseline string
		for i := 0; i < 20; i++ {
			got := formatCleanSlateIssueBody(cleanSlateIssueParams{
				Year:              2026,
				Day:               7,
				Part:              2,
				Cycle:             2,
				MaxWrongRetries:   8,
				MaxRuntimeRetries: 5,
				RejectedAnswers:   rejected,
			})
			if i == 0 {
				baseline = got
			} else if got != baseline {
				t.Fatalf("non-deterministic output on iteration %d:\nwant:\n%s\ngot:\n%s", i, baseline, got)
			}

			lastIdx := -1
			for _, line := range expectedLines {
				idx := strings.Index(got, line)
				if idx < 0 {
					t.Fatalf("missing expected rejected answer line %q:\n%s", line, got)
				}
				if idx <= lastIdx {
					t.Fatalf("line %q appeared out of order (idx=%d <= lastIdx=%d):\n%s", line, idx, lastIdx, got)
				}
				lastIdx = idx
			}
			if strings.Contains(got, "`alpha` ()") {
				t.Fatalf("empty hint should not render empty parentheses:\n%s", got)
			}
		}
	})

	t.Run("privacy_redaction", func(t *testing.T) {
		puzzleInput := []byte("short\nsecret-puzzle-line-1\nsecret-puzzle-line-2\n")
		fakeSession := "session=" + strings.Repeat("c", 64)
		fakeHex := strings.Repeat("0123456789abcdef", 4)
		fakeAuth := "Authorization: Bearer tok_secret_999"

		got := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			PuzzleInput:       puzzleInput,
			RejectedAnswers: map[string]string{
				"ans1 secret-puzzle-line-1": "wrong",
				"ans2 " + fakeSession:       "wrong",
				"ans3 " + fakeAuth:          "too_high",
				"ans4 " + fakeHex:           "too_low",
			},
		})

		for _, forbidden := range []string{
			"secret-puzzle-line-1",
			"secret-puzzle-line-2",
			fakeSession,
			"tok_secret_999",
			fakeHex,
		} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("clean-slate issue body leaked %q:\n%s", forbidden, got)
			}
		}
		for _, marker := range []string{"[redacted-input]", "[redacted]"} {
			if !strings.Contains(got, marker) {
				t.Fatalf("clean-slate issue body missing %q:\n%s", marker, got)
			}
		}
	})

	t.Run("bounds_present_conflicting_and_nil", func(t *testing.T) {
		present := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			Bounds:            &pb.NumericBounds{HasLower: true, Lower: 1234, HasUpper: true, Upper: 5000},
		})
		for _, want := range []string{"Known Objective Constraints", "Inferred Numeric Bounds", "1234 < answer < 5000"} {
			if !strings.Contains(present, want) {
				t.Fatalf("present bounds body missing %q:\n%s", want, present)
			}
		}

		conflicting := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			Bounds:            &pb.NumericBounds{HasLower: true, Lower: 500, HasUpper: true, Upper: 100},
		})
		if !strings.Contains(conflicting, "conflicting") {
			t.Fatalf("conflicting bounds body missing conflicting description:\n%s", conflicting)
		}

		nilBounds := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			RejectedAnswers:   map[string]string{"42": "wrong"},
		})
		if strings.Contains(nilBounds, "Inferred Numeric Bounds") {
			t.Fatalf("nil bounds should omit Inferred Numeric Bounds line:\n%s", nilBounds)
		}
	})

	t.Run("empty_rejected_answers_and_nil_bounds", func(t *testing.T) {
		got := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2026,
			Day:               7,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
		})
		for _, forbidden := range []string{
			"Known Objective Constraints",
			"Previously Rejected Answers",
			"Inferred Numeric Bounds",
		} {
			if strings.Contains(got, forbidden) {
				t.Fatalf("empty constraints body should omit %q:\n%s", forbidden, got)
			}
		}
	})

	t.Run("clean_slate_protocol", func(t *testing.T) {
		p1 := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2025,
			Day:               4,
			Part:              1,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
		})
		for _, want := range []string{
			"### Clean-Slate Protocol (Follow In Order)",
			"1. **Read the spec cold first:**",
			"2. **Do not anchor on or reuse the failed Part 1 code:**",
			"3. **Identify what not to repeat without reading code:**",
			"4. **Delete the old Part 1 implementation before coding:**",
			"5. **Challenge assumptions & document the shift:**",
			"`aocctl spec --year 2025 --day 4 --part 1`",
			"`solver/puzzles/y2025/day04.go`",
			"`git log -n 10 --oneline -- solver/puzzles/y2025/day04*.go`",
			"Remove the existing Part 1 code and tests completely before implementing a fresh solver from a blank slate.",
		} {
			if !strings.Contains(p1, want) {
				t.Fatalf("Part 1 clean-slate protocol missing %q:\n%s", want, p1)
			}
		}
		for _, forbidden := range []string{
			"keep Part 1 intact and passing",
			"day04_part2.go",
			"aocctl spec --year 2025 --day 4 --part 2",
		} {
			if strings.Contains(p1, forbidden) {
				t.Fatalf("Part 1 clean-slate protocol unexpectedly contained %q:\n%s", forbidden, p1)
			}
		}

		p2 := formatCleanSlateIssueBody(cleanSlateIssueParams{
			Year:              2025,
			Day:               4,
			Part:              2,
			Cycle:             2,
			MaxWrongRetries:   8,
			MaxRuntimeRetries: 5,
			Bounds:            &pb.NumericBounds{HasLower: true, Lower: 100},
		})
		for _, want := range []string{
			"### Clean-Slate Protocol (Follow In Order)",
			"1. **Read the spec cold first:**",
			"2. **Do not anchor on or reuse the failed Part 2 code:**",
			"3. **Identify what not to repeat without reading code:**",
			"4. **Delete the old Part 2 implementation before coding:**",
			"5. **Challenge assumptions & document the shift:**",
			"`aocctl spec --year 2025 --day 4 --part 1`",
			"`aocctl spec --year 2025 --day 4 --part 2`",
			"`solver/puzzles/y2025/day04.go`",
			"`git log -n 10 --oneline -- solver/puzzles/y2025/day04*.go`",
			"`day04_part2.go`",
			"`day04_part2_test.go`",
			"`day04.go`",
			"keep Part 1 intact and passing",
		} {
			if !strings.Contains(p2, want) {
				t.Fatalf("Part 2 clean-slate protocol missing %q:\n%s", want, p2)
			}
		}
		protoIdx := strings.Index(p2, "### Clean-Slate Protocol (Follow In Order)")
		constraintsIdx := strings.Index(p2, "### Known Objective Constraints")
		if protoIdx < 0 || constraintsIdx < 0 || protoIdx >= constraintsIdx {
			t.Fatalf("expected Clean-Slate Protocol before Known Objective Constraints (protoIdx=%d, constraintsIdx=%d):\n%s", protoIdx, constraintsIdx, p2)
		}

		lower := strings.ToLower(p2)
		for _, forbidden := range []string{"session=", "cookie:", "authorization", "--- day", "--- part two ---", "your puzzle answer was"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("clean-slate protocol leaked forbidden token %q:\n%s", forbidden, p2)
			}
		}
	})
}

func TestFormatCycleTransitionComment(t *testing.T) {
	for _, tc := range []struct {
		name      string
		nextCycle int32
		wantCycle string
	}{
		{name: "cycle_2", nextCycle: 2, wantCycle: "Cycle `2`"},
		{name: "cycle_3", nextCycle: 3, wantCycle: "Cycle `3`"},
		{name: "clamped_below_2", nextCycle: 1, wantCycle: "Cycle `2`"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := formatCycleTransitionComment(2026, 7, 2, tc.nextCycle)
			for _, want := range []string{"2026 Day 7 Part 2", tc.wantCycle, "clean-slate"} {
				if !strings.Contains(got, want) {
					t.Fatalf("transition comment missing %q:\n%s", want, got)
				}
			}
			lower := strings.ToLower(got)
			for _, forbidden := range []string{"session=", "cookie", "authorization", "token", "puzzle input", "--- day"} {
				if strings.Contains(lower, forbidden) {
					t.Fatalf("transition comment leaked forbidden token %q:\n%s", forbidden, got)
				}
			}
		})
	}
}

func TestFormatCrossLinkComment(t *testing.T) {
	got := formatCrossLinkComment(2026, 7, 2, 2, 1400)
	for _, want := range []string{"2026 Day 7 Part 2", "Cycle `2`", "#1400", "Clean-slate"} {
		if !strings.Contains(got, want) {
			t.Fatalf("cross-link comment missing %q:\n%s", want, got)
		}
	}
	clamped := formatCrossLinkComment(2026, 7, 2, 1, 1401)
	if !strings.Contains(clamped, "Cycle `2`") || !strings.Contains(clamped, "#1401") {
		t.Fatalf("clamped cross-link comment unexpected:\n%s", clamped)
	}
	lower := strings.ToLower(got)
	for _, forbidden := range []string{"session=", "cookie", "authorization", "token", "puzzle input", "--- day"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("cross-link comment leaked forbidden token %q:\n%s", forbidden, got)
		}
	}
}

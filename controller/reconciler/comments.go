package reconciler

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

const (
	maxSanitizedErrorRunes  = 300
	maxSanitizedAnswerRunes = 120
)

var (
	ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	sessionPattern    = regexp.MustCompile(`(?i)session=[0-9a-zA-Z._-]+`)
	authHeaderPattern = regexp.MustCompile(`(?i)(cookie|authorization|token|secret)\s*[:=]\s*(?:(?:bearer|basic)\s+)?\S+`)
	longHexPattern    = regexp.MustCompile(`[0-9a-fA-F]{64,}`)
)

type cleanSlateIssueParams struct {
	Year              int32
	Day               int32
	Part              int32
	Cycle             int32
	MaxWrongRetries   int32
	MaxRuntimeRetries int32
	RejectedAnswers   map[string]string
	Bounds            *pb.NumericBounds
	PuzzleInput       []byte
	SolverLabel       string
}

func formatCleanSlateIssueBody(p cleanSlateIssueParams) string {
	label := strings.TrimSpace(p.SolverLabel)
	if label == "" {
		label = DefaultSolverLabel
	}
	cycle := max(p.Cycle, 2)
	maxWrong := max(p.MaxWrongRetries, 0)
	maxRuntime := max(p.MaxRuntimeRetries, 0)

	var b strings.Builder
	fmt.Fprintf(&b, "Solve Advent of Code **%d Day %d Part %d** — **Clean-Slate Retry Cycle %d**.\n\n", p.Year, p.Day, p.Part, cycle)
	fmt.Fprintf(&b, "- **Fresh Retry Budgets:** wrong answers `0/%d`, runtime/timeout `0/%d`.\n", maxWrong, maxRuntime)
	if p.Part == 2 {
		fmt.Fprintf(&b, "- **Puzzle Spec:** `aocctl spec --year %d --day %d --part 1` and `aocctl spec --year %d --day %d --part %d` — re-read the full puzzle specification (both Part 1 and Part 2) from scratch and question any prior interpretations.\n", p.Year, p.Day, p.Year, p.Day, p.Part)
		fmt.Fprintf(&b, "- **Clean-Slate Requirement:** Rewrite Part %d from scratch rather than incrementally patching the existing implementation on `main` — **keep Part 1 intact and passing**.\n", p.Part)
	} else {
		fmt.Fprintf(&b, "- **Puzzle Spec:** `aocctl spec --year %d --day %d --part %d` — re-read the full puzzle specification from scratch and question any prior interpretations.\n", p.Year, p.Day, p.Part)
		fmt.Fprintf(&b, "- **Clean-Slate Requirement:** Rewrite Part %d from scratch rather than incrementally patching the existing implementation on `main`.\n", p.Part)
	}
	fmt.Fprintf(&b, "- **Workflow:** Implement the clean-slate solver for (%d, %d, %d), open a PR referencing this issue with `Refs #<N>` (do **not** use `Closes #<N>`), merge the PR, and remove the `%s` label once ready so the Controller can verify and close this issue upon AoC acceptance.\n", p.Year, p.Day, p.Part, label)
	b.WriteString("- **Privacy Notice:** This issue is strictly metadata-only; never paste puzzle prose, real puzzle input, or session cookies into issues or comments.")

	solverFile := fmt.Sprintf("solver/puzzles/y%04d/day%02d.go", p.Year, p.Day)
	solverGlob := fmt.Sprintf("solver/puzzles/y%04d/day%02d*.go", p.Year, p.Day)
	b.WriteString("\n\n### Clean-Slate Protocol (Follow In Order)")
	if p.Part == 2 {
		fmt.Fprintf(&b, "\n1. **Read the spec cold first:** Run `aocctl spec --year %d --day %d --part 1` and `aocctl spec --year %d --day %d --part %d` and derive the exact problem model, invariants, and edge cases from first principles **before** inspecting `%s`.", p.Year, p.Day, p.Year, p.Day, p.Part, solverFile)
	} else {
		fmt.Fprintf(&b, "\n1. **Read the spec cold first:** Run `aocctl spec --year %d --day %d --part %d` and derive the exact problem model, invariants, and edge cases from first principles **before** inspecting `%s`.", p.Year, p.Day, p.Part, solverFile)
	}
	fmt.Fprintf(&b, "\n2. **Do not anchor on or reuse the failed Part %d code:** Treat the existing Part %d implementation and its tests on `main` as dead code; do **not** read it for inspiration, copy its helpers/heuristics, wrap it, or layer a new pass/fallback on top of it.", p.Part, p.Part)
	fmt.Fprintf(&b, "\n3. **Identify what not to repeat without reading code:** Check only the prior cycle's PR/commit titles (`git log -n 10 --oneline -- %s`) to see what family of approach already failed, then deliberately choose a fundamentally different interpretation or algorithm.", solverGlob)
	if p.Part == 2 {
		part2File := fmt.Sprintf("day%02d_part2.go", p.Day)
		part2TestFile := fmt.Sprintf("day%02d_part2_test.go", p.Day)
		baseFile := fmt.Sprintf("day%02d.go", p.Day)
		fmt.Fprintf(&b, "\n4. **Delete the old Part 2 implementation before coding:** Remove the existing Part 2 code and Part 2 tests completely (leaving Part 1 intact and passing, or place the fresh Part 2 solver in a separate `%s` / `%s` file after removing the old Part 2 registration and code from `%s`).", part2File, part2TestFile, baseFile)
	} else {
		fmt.Fprintf(&b, "\n4. **Delete the old Part %d implementation before coding:** Remove the existing Part %d code and tests completely before implementing a fresh solver from a blank slate.", p.Part, p.Part)
	}
	fmt.Fprintf(&b, "\n5. **Challenge assumptions & document the shift:** Before finalizing, explicitly test edge cases (boundary conditions, tie-breaking, parsing, scaling/exactness vs. heuristics) and state in the PR description (metadata-only, no puzzle prose) what fundamentally changed from the prior approach and confirm the old Part %d code was removed.", p.Part)

	boundsSummary := formatBoundsSummary(p.Bounds)
	rejectedLines := formatRejectedAnswerLines(p.RejectedAnswers, p.PuzzleInput)
	if boundsSummary != "" || len(rejectedLines) > 0 {
		b.WriteString("\n\n### Known Objective Constraints")
		if boundsSummary != "" {
			fmt.Fprintf(&b, "\n- **Inferred Numeric Bounds:** `%s`", boundsSummary)
		}
		if len(rejectedLines) > 0 {
			b.WriteString("\n\n#### Previously Rejected Answers")
			for _, line := range rejectedLines {
				b.WriteByte('\n')
				b.WriteString(line)
			}
		}
	}
	return b.String()
}

func compareRejectedAnswerKeys(a, b string) int {
	ia, errA := strconv.ParseInt(strings.TrimSpace(a), 10, 64)
	ib, errB := strconv.ParseInt(strings.TrimSpace(b), 10, 64)
	switch {
	case errA == nil && errB == nil:
		if ia < ib {
			return -1
		}
		if ia > ib {
			return 1
		}
		return strings.Compare(a, b)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

func formatRejectedAnswerLines(rejected map[string]string, puzzleInput []byte) []string {
	if len(rejected) == 0 {
		return nil
	}
	keys := make([]string, 0, len(rejected))
	for k := range rejected {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, compareRejectedAnswerKeys)

	lines := make([]string, 0, len(keys))
	for _, ans := range keys {
		sanitizedAns := sanitizeAnswerText(ans, puzzleInput)
		if sanitizedAns == "" {
			continue
		}
		hint := stripControlAndCollapse(rejected[ans])
		if hint != "" {
			lines = append(lines, fmt.Sprintf("- `%s` (`%s`)", sanitizedAns, hint))
		} else {
			lines = append(lines, fmt.Sprintf("- `%s`", sanitizedAns))
		}
	}
	return lines
}

func formatCycleTransitionComment(year, day, part, nextCycle int32) string {
	return fmt.Sprintf(
		"Advancing **%d Day %d Part %d** to clean-slate retry Cycle `%d`; closing this prior cycle issue before opening a fresh issue.",
		year, day, part, max(nextCycle, 2),
	)
}

func formatCrossLinkComment(year, day, part, cycle int32, newIssueID int64) string {
	return fmt.Sprintf(
		"Clean-slate retry Cycle `%d` for **%d Day %d Part %d** is now tracked in #%d.",
		max(cycle, 2), year, day, part, newIssueID,
	)
}

func formatIssueBody(year, day, part int32, solverLabel string) string {
	label := strings.TrimSpace(solverLabel)
	if label == "" {
		label = DefaultSolverLabel
	}
	return fmt.Sprintf(`Solve Advent of Code **%d Day %d Part %d**.

- **Puzzle Spec:** `+"`aocctl spec --year %d --day %d --part %d`"+`
- **Workflow:** Implement the solver for (%d, %d, %d), open a PR referencing this issue with `+"`Refs #<N>`"+` (do **not** use `+"`Closes #<N>`"+`), merge the PR, and remove the `+"`%s`"+` label once ready so the Controller can verify and close this issue upon AoC acceptance.
- **Privacy Notice:** This issue is strictly metadata-only; never paste puzzle prose, real puzzle input, or session cookies into issues or comments.`,
		year, day, part, year, day, part, year, day, part, label)
}

func formatVerifiedComment(year, day, part int32, buildVersion string, durationMs int64) string {
	return fmt.Sprintf(
		"Verified **%d Day %d Part %d** on Advent of Code (`CORRECT`).\n- Build version: `%s`\n- Solve duration: `%dms`",
		year, day, part, sanitizeVersion(buildVersion), max(durationMs, 0),
	)
}

func formatAlreadySolvedComment(year, day, part int32, buildVersion string) string {
	if strings.TrimSpace(buildVersion) == "" {
		return fmt.Sprintf("Puzzle **%d Day %d Part %d** is already solved on Advent of Code (`ALREADY_SOLVED`); star calendar resynced and closing issue.", year, day, part)
	}
	return fmt.Sprintf("Puzzle **%d Day %d Part %d** is already solved on Advent of Code (`ALREADY_SOLVED`, build `%s`); star calendar resynced and closing issue.", year, day, part, sanitizeVersion(buildVersion))
}

func formatSolvedOrphanCloseComment(year, day, part int32) string {
	return fmt.Sprintf(
		"Closing orphaned issue for **%d Day %d Part %d** (`%s`): puzzle is already solved in the controller star calendar.",
		year, day, part, OrphanReasonSolved,
	)
}

func formatDuplicateOrphanCloseComment(year, day, part int32, canonicalIssueID int64) string {
	return fmt.Sprintf(
		"Closing duplicate issue for **%d Day %d Part %d** (`%s`): tracked by canonical issue #%d.",
		year, day, part, OrphanReasonDuplicate, canonicalIssueID,
	)
}

func formatIncorrectComment(year, day, part int32, outcome aoc.SubmitOutcome, buildVersion string, durationMs int64, cooldown time.Duration) string {
	return fmt.Sprintf(
		"Submission for **%d Day %d Part %d** did not pass (`%s`).\n- Build version: `%s`\n- Solve duration: `%dms`\n- Cooldown applied: `%s`\n\nLeaving issue open for manual follow-up.",
		year, day, part, strings.ToUpper(string(outcome)), sanitizeVersion(buildVersion), max(durationMs, 0), cooldown.Round(time.Second),
	)
}

func formatSolverErrorComment(year, day, part int32, buildVersion string, durationMs int64, reason, rawErr string, puzzleInput []byte) string {
	sanitized := sanitizeErrorText(rawErr, puzzleInput)
	if sanitized == "" {
		return fmt.Sprintf(
			"Solver verification for **%d Day %d Part %d** failed (`%s`) without submitting to Advent of Code.\n- Build version: `%s`\n- Duration: `%dms`\n\nLeaving issue open for manual follow-up.",
			year, day, part, reason, sanitizeVersion(buildVersion), max(durationMs, 0),
		)
	}
	return fmt.Sprintf(
		"Solver verification for **%d Day %d Part %d** failed (`%s`) without submitting to Advent of Code.\n- Build version: `%s`\n- Duration: `%dms`\n- Detail: `%s`\n\nLeaving issue open for manual follow-up.",
		year, day, part, reason, sanitizeVersion(buildVersion), max(durationMs, 0), sanitized,
	)
}

func sanitizeVersion(v string) string {
	cleaned := stripControlAndCollapse(v)
	if cleaned == "" {
		return "unknown"
	}
	return cleaned
}

func sanitizeErrorText(raw string, puzzleInput []byte) string {
	return sanitizeText(raw, puzzleInput, maxSanitizedErrorRunes)
}

func sanitizeAnswerText(answer string, puzzleInput []byte) string {
	return sanitizeText(answer, puzzleInput, maxSanitizedAnswerRunes)
}

func sanitizeText(raw string, puzzleInput []byte, maxRunes int) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	out := ansiEscapePattern.ReplaceAllString(raw, " ")
	out = redactPuzzleInput(out, puzzleInput)
	out = sessionPattern.ReplaceAllString(out, "[redacted]")
	out = authHeaderPattern.ReplaceAllString(out, "[redacted]")
	out = longHexPattern.ReplaceAllString(out, "[redacted]")
	out = stripControlAndCollapse(out)

	if maxRunes > 0 {
		runes := []rune(out)
		if len(runes) > maxRunes {
			out = string(runes[:maxRunes]) + "..."
		}
	}
	return out
}

type failureDiagnosticParams struct {
	Year               int32
	Day                int32
	Part               int32
	FailureClass       string
	BuildVersion       string
	DurationMs         int64
	Cooldown           time.Duration
	WrongAnswerRetries int32
	MaxWrongRetries    int32
	RuntimeRetries     int32
	MaxRuntimeRetries  int32
	Cycle              int32
	Answer             string
	PriorHint          string
	ErrorDetail        string
	PuzzleInput        []byte
	Bounds             *pb.NumericBounds
	Attempts           []*pb.PuzzleAttemptRecord
	SolverLabel        string
}

type stuckSummaryParams struct {
	Year               int32
	Day                int32
	Part               int32
	FailureClass       string
	ParkReason         string
	BuildVersion       string
	DurationMs         int64
	WrongAnswerRetries int32
	MaxWrongRetries    int32
	RuntimeRetries     int32
	MaxRuntimeRetries  int32
	Cycle              int32
	Answer             string
	PriorHint          string
	ErrorDetail        string
	PuzzleInput        []byte
	Bounds             *pb.NumericBounds
	Attempts           []*pb.PuzzleAttemptRecord
	StuckLabel         string
}

func formatFailureDiagnosticComment(p failureDiagnosticParams) string {
	solverLabel := strings.TrimSpace(p.SolverLabel)
	if solverLabel == "" {
		solverLabel = DefaultSolverLabel
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Validation for **%d Day %d Part %d** failed (`%s`).\n", p.Year, p.Day, p.Part, p.FailureClass)
	fmt.Fprintf(&b, "- Failure class: `%s`\n", p.FailureClass)
	fmt.Fprintf(&b, "- Build version: `%s`\n", sanitizeVersion(p.BuildVersion))
	fmt.Fprintf(&b, "- Solve duration: `%dms`\n", max(p.DurationMs, 0))
	if p.Cooldown > 0 {
		fmt.Fprintf(&b, "- Cooldown applied: `%s`\n", p.Cooldown.Round(time.Second))
	}
	fmt.Fprintf(&b, "- Retry budget: wrong answers `%d/%d`, runtime/timeout `%d/%d` (Cycle: `%d`)\n",
		p.WrongAnswerRetries, p.MaxWrongRetries, p.RuntimeRetries, p.MaxRuntimeRetries, max(p.Cycle, 1))

	if p.FailureClass == FailureClassDuplicateAnswer {
		sanitizedAns := sanitizeAnswerText(p.Answer, p.PuzzleInput)
		hint := stripControlAndCollapse(p.PriorHint)
		if hint != "" {
			fmt.Fprintf(&b, "- Duplicate answer: `%s` was already rejected by Advent of Code (prior hint: `%s`; AoC submission skipped).\n", sanitizedAns, hint)
		} else {
			fmt.Fprintf(&b, "- Duplicate answer: `%s` was already rejected by Advent of Code (AoC submission skipped).\n", sanitizedAns)
		}
	} else if sanitizedAns := sanitizeAnswerText(p.Answer, p.PuzzleInput); sanitizedAns != "" {
		fmt.Fprintf(&b, "- Candidate answer: `%s`\n", sanitizedAns)
	}

	if detail := sanitizeErrorText(p.ErrorDetail, p.PuzzleInput); detail != "" {
		fmt.Fprintf(&b, "- Detail: `%s`\n", detail)
	}
	if boundsSummary := formatBoundsSummary(p.Bounds); boundsSummary != "" {
		fmt.Fprintf(&b, "- Inferred numeric bounds: `%s`\n", boundsSummary)
	}

	if table := formatAttemptTable(p.Attempts, p.PuzzleInput); table != "" {
		b.WriteString("\n### Attempt History\n")
		b.WriteString(table)
	}

	fmt.Fprintf(&b, "\nRe-applying `%s` for the next retry.", solverLabel)
	return b.String()
}

func formatStuckSummaryComment(p stuckSummaryParams) string {
	stuckLabel := strings.TrimSpace(p.StuckLabel)
	if stuckLabel == "" {
		stuckLabel = DefaultStuckLabel
	}
	parkReason := normalizeParkReason(p.ParkReason)
	if strings.TrimSpace(p.ParkReason) == "" {
		parkReason = normalizeParkReason(p.FailureClass)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Puzzle **%d Day %d Part %d** exhausted its retry budget and is now parked (`%s`, `%s%s`).\n",
		p.Year, p.Day, p.Part, stuckLabel, FailureLabelPrefix, parkReason)
	fmt.Fprintf(&b, "- Exhausted budget: wrong answers `%d/%d`, runtime/timeout `%d/%d` (Cycle: `%d`)\n",
		p.WrongAnswerRetries, p.MaxWrongRetries, p.RuntimeRetries, p.MaxRuntimeRetries, max(p.Cycle, 1))
	fmt.Fprintf(&b, "- Park reason: `%s` (latest failure: `%s`)\n", parkReason, p.FailureClass)
	fmt.Fprintf(&b, "- Applied labels: `%s`, `%s%s`\n", stuckLabel, FailureLabelPrefix, parkReason)
	fmt.Fprintf(&b, "- Latest build version: `%s` (`%dms`)\n", sanitizeVersion(p.BuildVersion), max(p.DurationMs, 0))

	if sanitizedAns := sanitizeAnswerText(p.Answer, p.PuzzleInput); sanitizedAns != "" {
		if p.FailureClass == FailureClassDuplicateAnswer && strings.TrimSpace(p.PriorHint) != "" {
			fmt.Fprintf(&b, "- Latest candidate answer: `%s` (duplicate of prior `%s`)\n", sanitizedAns, stripControlAndCollapse(p.PriorHint))
		} else {
			fmt.Fprintf(&b, "- Latest candidate answer: `%s`\n", sanitizedAns)
		}
	}
	if detail := sanitizeErrorText(p.ErrorDetail, p.PuzzleInput); detail != "" {
		fmt.Fprintf(&b, "- Latest detail: `%s`\n", detail)
	}
	if boundsSummary := formatBoundsSummary(p.Bounds); boundsSummary != "" {
		fmt.Fprintf(&b, "- Inferred numeric bounds: `%s`\n", boundsSummary)
	}

	if table := formatAttemptTable(p.Attempts, p.PuzzleInput); table != "" {
		b.WriteString("\n### Attempt History\n")
		b.WriteString(table)
	}

	fmt.Fprintf(&b, "\n### Operator Recovery\nRun `aocctl unstick --year %d --day %d --part %d` to clear parked state and re-queue this puzzle for a new cycle.",
		p.Year, p.Day, p.Part)
	return b.String()
}

func formatAttemptTable(attempts []*pb.PuzzleAttemptRecord, puzzleInput []byte) string {
	if len(attempts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("| # | Cycle | Build Version | Failure Class | Answer / Hint | Duration |\n")
	b.WriteString("| --- | --- | --- | --- | --- | --- |\n")
	for _, att := range attempts {
		if att == nil {
			continue
		}
		ans := sanitizeAnswerText(att.GetSanitizedAnswer(), puzzleInput)
		hint := stripControlAndCollapse(att.GetAocHint())
		detail := sanitizeErrorText(att.GetSanitizedDetail(), puzzleInput)

		ansHint := "-"
		switch {
		case ans != "" && hint != "":
			ansHint = fmt.Sprintf("%s (%s)", ans, hint)
		case ans != "":
			ansHint = ans
		case hint != "":
			ansHint = hint
		case detail != "":
			ansHint = detail
		}

		fmt.Fprintf(&b, "| %d | %d | %s | %s | %s | %dms |\n",
			att.GetAttemptNumber(),
			att.GetCycle(),
			escapeTableCell(sanitizeVersion(att.GetBuildVersion())),
			escapeTableCell(stripControlAndCollapse(att.GetFailureClass())),
			escapeTableCell(ansHint),
			max(att.GetDurationMs(), 0),
		)
	}
	return b.String()
}

func escapeTableCell(s string) string {
	if s == "" {
		return "-"
	}
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "`", `'`)
	return s
}

func redactPuzzleInput(text string, puzzleInput []byte) string {
	if len(puzzleInput) == 0 {
		return text
	}
	trimmedFull := strings.TrimSpace(string(puzzleInput))
	if len(trimmedFull) >= 4 {
		text = strings.ReplaceAll(text, trimmedFull, "[redacted-input]")
	}
	for _, line := range bytes.Split(puzzleInput, []byte("\n")) {
		s := strings.TrimSpace(string(line))
		if len(s) >= 6 {
			text = strings.ReplaceAll(text, s, "[redacted-input]")
		}
	}
	return text
}

func stripControlAndCollapse(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range s {
		if r == 0x7f || (r < 0x20 && !unicode.IsSpace(r)) {
			continue
		}
		if unicode.IsSpace(r) {
			if !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}
		b.WriteRune(r)
		lastSpace = false
	}
	return strings.TrimSpace(b.String())
}

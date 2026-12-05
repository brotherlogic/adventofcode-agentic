package reconciler

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/controller/aoc"
)

const maxSanitizedErrorRunes = 300

var (
	ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	sessionPattern    = regexp.MustCompile(`(?i)session=[0-9a-zA-Z._-]+`)
	authHeaderPattern = regexp.MustCompile(`(?i)(cookie|authorization|token|secret)\s*[:=]\s*(?:(?:bearer|basic)\s+)?\S+`)
	longHexPattern    = regexp.MustCompile(`[0-9a-fA-F]{64,}`)
)

func formatIssueBody(year, day, part int32) string {
	return fmt.Sprintf(`Solve Advent of Code **%d Day %d Part %d**.

- **Puzzle Spec:** `+"`aocctl spec --year %d --day %d --part %d`"+`
- **Workflow:** Implement the solver for (%d, %d, %d), open a PR referencing this issue with `+"`Refs #<N>`"+` (do **not** use `+"`Closes #<N>`"+`), merge the PR, and remove the `+"`seraphine-solver`"+` label once ready so the Controller can verify and close this issue upon AoC acceptance.
- **Privacy Notice:** This issue is strictly metadata-only; never paste puzzle prose, real puzzle input, or session cookies into issues or comments.`,
		year, day, part, year, day, part, year, day, part)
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
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	out := ansiEscapePattern.ReplaceAllString(raw, " ")
	out = redactPuzzleInput(out, puzzleInput)
	out = sessionPattern.ReplaceAllString(out, "[redacted]")
	out = authHeaderPattern.ReplaceAllString(out, "[redacted]")
	out = longHexPattern.ReplaceAllString(out, "[redacted]")
	out = stripControlAndCollapse(out)

	runes := []rune(out)
	if len(runes) > maxSanitizedErrorRunes {
		out = string(runes[:maxSanitizedErrorRunes]) + "..."
	}
	return out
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

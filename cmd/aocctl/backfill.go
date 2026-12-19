package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// Failure classes written by the controller in failure-diagnostic comments.
// Only the wrong-answer classes represent a real AoC submission rejection and
// therefore count as an attempt; the rest are deliberately ignored.
const (
	failureClassWrong        = "wrong_answer"
	failureClassWrongTooHigh = "wrong_answer_too_high"
	failureClassWrongTooLow  = "wrong_answer_too_low"
	failureClassDuplicate    = "duplicate_answer"
	failureClassRuntime      = "runtime_error"
	failureClassTimeout      = "timeout"
)

// GHRunner runs the operator's `gh` CLI with args and returns its stdout.
// The controller never receives a GitHub token, so the scan runs locally with
// the operator's own `gh` credentials.
type GHRunner func(ctx context.Context, args ...string) ([]byte, error)

// defaultGH shells out to the `gh` binary on PATH.
func defaultGH(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, msg)
		}
		return nil, fmt.Errorf("gh %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

// diagnosticHeaderRE matches the first line of a controller failure-diagnostic
// comment (see controller/reconciler.formatFailureDiagnosticComment).
var (
	diagnosticPrefixRE = regexp.MustCompile(`^Validation for \*\*\d+ Day \d+ Part \d+\*\* failed`)
	diagnosticHeaderRE = regexp.MustCompile("^Validation for \\*\\*(\\d+) Day (\\d+) Part (\\d+)\\*\\* failed \\(`([a-z_]+)`\\)\\.")
)

// countWrongAnswerComments counts the failure-diagnostic comments in bodies that
// record a rejected AoC answer (wrong_answer, wrong_answer_too_high,
// wrong_answer_too_low) for the given puzzle. duplicate_answer, runtime_error
// and timeout diagnostics and all non-diagnostic comments are ignored. A comment
// that looks like a diagnostic but cannot be parsed (or belongs to another
// puzzle, or has an unknown failure class) returns an error so the caller never
// sends a guessed count.
func countWrongAnswerComments(bodies []string, year, day, part int32) (int, error) {
	count := 0
	for i, body := range bodies {
		trimmed := strings.TrimSpace(body)
		if !diagnosticPrefixRE.MatchString(trimmed) {
			continue
		}
		firstLine, _, _ := strings.Cut(trimmed, "\n")
		m := diagnosticHeaderRE.FindStringSubmatch(trimmed)
		if m == nil {
			return 0, fmt.Errorf("comment %d: unparseable failure diagnostic %q", i+1, truncate(firstLine, 120))
		}
		cy, _ := strconv.Atoi(m[1])
		cd, _ := strconv.Atoi(m[2])
		cp, _ := strconv.Atoi(m[3])
		if int32(cy) != year || int32(cd) != day || int32(cp) != part {
			return 0, fmt.Errorf("comment %d: diagnostic is for %d Day %d Part %d, not %d Day %d Part %d",
				i+1, cy, cd, cp, year, day, part)
		}
		switch class := m[4]; class {
		case failureClassWrong, failureClassWrongTooHigh, failureClassWrongTooLow:
			count++
		case failureClassDuplicate, failureClassRuntime, failureClassTimeout:
			// Not an AoC wrong-answer submission; excluded from attempts.
		default:
			return 0, fmt.Errorf("comment %d: unknown failure class %q", i+1, class)
		}
	}
	return count, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

type puzzleID struct{ year, day, part int32 }

func (p puzzleID) String() string {
	return fmt.Sprintf("%d Day %d Part %d", p.year, p.day, p.part)
}

func (p puzzleID) key() *pb.PuzzleKey {
	return &pb.PuzzleKey{Year: p.year, Day: p.day, Part: p.part}
}

type puzzleError struct {
	puzzle puzzleID
	err    error
}

type scanResult struct {
	entries  []*pb.AttemptsEntry
	excluded []puzzleError
}

// scanClosedPuzzleIssues lists closed "Solve YYYY Day D Part P" issues via gh and
// derives attempts = wrong-answer diagnostics across ALL closed issues for the
// puzzle + 1. Puzzles with any gh or parse failure are excluded and reported.
func scanClosedPuzzleIssues(ctx context.Context, gh GHRunner, repo string) (*scanResult, error) {
	listArgs := []string{"issue", "list", "--state", "closed", "--limit", "100000", "--json", "number,title"}
	if repo != "" {
		listArgs = append(listArgs, "--repo", repo)
	}
	out, err := gh(ctx, listArgs...)
	if err != nil {
		return nil, fmt.Errorf("listing closed issues: %w", err)
	}
	var rows []struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		return nil, fmt.Errorf("parsing closed issue list: %w", err)
	}

	byPuzzle := map[puzzleID][]int{}
	for _, row := range rows {
		key, ok := puzzle.ParseIssueTitle(strings.TrimSpace(row.Title))
		if !ok {
			continue
		}
		id := puzzleID{key.GetYear(), key.GetDay(), key.GetPart()}
		byPuzzle[id] = append(byPuzzle[id], row.Number)
	}

	ids := make([]puzzleID, 0, len(byPuzzle))
	for id := range byPuzzle {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		a, b := ids[i], ids[j]
		if a.year != b.year {
			return a.year < b.year
		}
		if a.day != b.day {
			return a.day < b.day
		}
		return a.part < b.part
	})

	res := &scanResult{}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		numbers := byPuzzle[id]
		sort.Ints(numbers)

		total, err := countPuzzleAttempts(ctx, gh, repo, id, numbers)
		if err != nil {
			res.excluded = append(res.excluded, puzzleError{puzzle: id, err: err})
			continue
		}
		res.entries = append(res.entries, &pb.AttemptsEntry{
			Puzzle:   id.key(),
			Attempts: int32(total + 1),
		})
	}
	return res, nil
}

func countPuzzleAttempts(ctx context.Context, gh GHRunner, repo string, id puzzleID, issues []int) (int, error) {
	total := 0
	for _, n := range issues {
		args := []string{"issue", "view", strconv.Itoa(n), "--json", "comments"}
		if repo != "" {
			args = append(args, "--repo", repo)
		}
		out, err := gh(ctx, args...)
		if err != nil {
			return 0, fmt.Errorf("issue #%d: %w", n, err)
		}
		var view struct {
			Comments []struct {
				Body string `json:"body"`
			} `json:"comments"`
		}
		if err := json.Unmarshal(out, &view); err != nil {
			return 0, fmt.Errorf("issue #%d: parsing gh output: %w", n, err)
		}
		bodies := make([]string, 0, len(view.Comments))
		for _, c := range view.Comments {
			bodies = append(bodies, c.Body)
		}
		c, err := countWrongAnswerComments(bodies, id.year, id.day, id.part)
		if err != nil {
			return 0, fmt.Errorf("issue #%d: %w", n, err)
		}
		total += c
	}
	return total, nil
}

func (a App) runBackfillAttempts(ctx context.Context, addr string, timeout time.Duration, args []string) int {
	fs := flag.NewFlagSet("aocctl backfill-attempts", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	registerCommonFlags(fs, &addr, &timeout)

	var dryRun, overwrite bool
	var repo string
	fs.BoolVar(&dryRun, "dry-run", false, "Compute and report results without writing any attempts")
	fs.BoolVar(&overwrite, "overwrite", false, "Replace attempts already recorded for a puzzle")
	fs.StringVar(&repo, "repo", "", "GitHub repository (OWNER/REPO) to scan; defaults to the gh current repository")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(a.Stderr, "error: unexpected arguments for backfill-attempts: %v\n", fs.Args())
		return 2
	}

	scan, err := scanClosedPuzzleIssues(ctx, a.GH, strings.TrimSpace(repo))
	if err != nil {
		_, _ = fmt.Fprintf(a.Stderr, "error: backfill-attempts: %v\n", err)
		return 1
	}

	exit := 0
	if len(scan.excluded) > 0 {
		exit = 1
		_, _ = fmt.Fprintf(a.Stderr, "Excluded %d puzzle(s) from the batch (no partial counts sent):\n", len(scan.excluded))
		for _, pe := range scan.excluded {
			_, _ = fmt.Fprintf(a.Stderr, "  %s: %v\n", pe.puzzle, pe.err)
		}
	}

	if len(scan.entries) == 0 {
		if len(scan.excluded) == 0 {
			_, _ = fmt.Fprintln(a.Stdout, "No closed 'Solve YYYY Day D Part P' issues found; nothing to backfill.")
		} else {
			_, _ = fmt.Fprintln(a.Stdout, "No puzzles could be counted; nothing sent.")
		}
		return exit
	}

	var resp *pb.BackfillAttemptsResponse
	if code := a.callController(ctx, "backfill-attempts", addr, timeout, func(callCtx context.Context, client pb.ControllerServiceClient) error {
		var callErr error
		resp, callErr = client.BackfillAttempts(callCtx, &pb.BackfillAttemptsRequest{
			Entries:   scan.entries,
			Overwrite: overwrite,
			DryRun:    dryRun,
		})
		return callErr
	}); code != 0 {
		return code
	}

	if dryRun {
		_, _ = fmt.Fprintln(a.Stdout, "Dry run: no changes were written.")
	}
	discrepancies := a.printBackfillTable(resp)
	_, _ = fmt.Fprintf(a.Stdout, "Updated: %d  Unchanged: %d  Skipped: %d  Invalid: %d\n",
		resp.GetUpdated(), resp.GetUnchanged(), resp.GetSkipped(), resp.GetInvalid())
	if discrepancies > 0 {
		plural := "y"
		if discrepancies != 1 {
			plural = "ies"
		}
		_, _ = fmt.Fprintf(a.Stdout, "%d discrepanc%s vs. stored value (flagged DISCREPANCY)\n", discrepancies, plural)
	}
	return exit
}

// printBackfillTable prints the per-puzzle result table and returns how many rows
// were flagged as discrepancies (a stored value that differs from the computed one).
func (a App) printBackfillTable(resp *pb.BackfillAttemptsResponse) int {
	tw := tabwriter.NewWriter(a.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "PUZZLE\tPREVIOUS\tNEW\tSTATUS\tREASON\tFLAG")
	discrepancies := 0
	for _, r := range resp.GetResults() {
		k := r.GetPuzzle()
		id := puzzleID{k.GetYear(), k.GetDay(), k.GetPart()}
		reason := strings.TrimSpace(r.GetReason())
		if reason == "" {
			reason = "-"
		}
		flag := "-"
		if r.GetPreviousAttempts() > 0 && r.GetNewAttempts() > 0 && r.GetPreviousAttempts() != r.GetNewAttempts() {
			flag = "DISCREPANCY"
			discrepancies++
		}
		_, _ = fmt.Fprintf(tw, "%s\t%d\t%d\t%s\t%s\t%s\n",
			id, r.GetPreviousAttempts(), r.GetNewAttempts(), formatBackfillStatus(r.GetStatus()), reason, flag)
	}
	_ = tw.Flush()
	return discrepancies
}

func formatBackfillStatus(s pb.BackfillStatus) string {
	return strings.ToLower(strings.TrimPrefix(s.String(), "BACKFILL_STATUS_"))
}

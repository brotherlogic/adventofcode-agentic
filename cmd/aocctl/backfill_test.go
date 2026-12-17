package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
)

// diagComment builds a controller failure-diagnostic comment in the exact shape
// produced by controller/reconciler.formatFailureDiagnosticComment.
func diagComment(year, day, part int, class string) string {
	return fmt.Sprintf("Validation for **%d Day %d Part %d** failed (`%s`).\n"+
		"- Failure class: `%s`\n- Build version: `v1.0.0`\n- Solve duration: `12ms`\n"+
		"- Retry budget: wrong answers `1/3`, runtime/timeout `0/2` (Cycle: `1`)\n"+
		"- Candidate answer: `42`\n\nRe-applying `solver-ready` for the next retry.",
		year, day, part, class, class)
}

// stuckComment is the park summary; it repeats failure classes but must never be counted.
func stuckComment(year, day, part int) string {
	return fmt.Sprintf("Puzzle **%d Day %d Part %d** exhausted its retry budget and is now parked (`stuck`, `failure:wrong_answer`).\n"+
		"- Park reason: `wrong_answer` (latest failure: `wrong_answer_too_high`)\n\n### Attempt History\n"+
		"| # | Cycle | Build Version | Failure Class | Answer / Hint | Duration |\n| --- | --- | --- | --- | --- | --- |\n"+
		"| 1 | 1 | v1 | wrong_answer | 1 | 1ms |\n", year, day, part)
}

type ghFixtureIssue struct {
	title    string
	comments []string
	viewErr  error
}

type fakeGH struct {
	mu      sync.Mutex
	issues  map[int]ghFixtureIssue
	listErr error
	rawView map[int]string // raw (possibly malformed) JSON override for issue view
	calls   [][]string
}

func (g *fakeGH) run(_ context.Context, args ...string) ([]byte, error) {
	g.mu.Lock()
	g.calls = append(g.calls, append([]string(nil), args...))
	g.mu.Unlock()

	if len(args) >= 2 && args[0] == "issue" && args[1] == "list" {
		if g.listErr != nil {
			return nil, g.listErr
		}
		type row struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
		}
		var rows []row
		for n, is := range g.issues {
			rows = append(rows, row{Number: n, Title: is.title})
		}
		return json.Marshal(rows)
	}
	if len(args) >= 3 && args[0] == "issue" && args[1] == "view" {
		n, err := strconv.Atoi(args[2])
		if err != nil {
			return nil, fmt.Errorf("bad issue number %q", args[2])
		}
		if raw, ok := g.rawView[n]; ok {
			return []byte(raw), nil
		}
		is, ok := g.issues[n]
		if !ok {
			return nil, fmt.Errorf("issue %d not found", n)
		}
		if is.viewErr != nil {
			return nil, is.viewErr
		}
		type comment struct {
			Body string `json:"body"`
		}
		out := struct {
			Comments []comment `json:"comments"`
		}{}
		for _, c := range is.comments {
			out.Comments = append(out.Comments, comment{Body: c})
		}
		return json.Marshal(out)
	}
	return nil, fmt.Errorf("unexpected gh args: %v", args)
}

type fakeBackfillClient struct {
	pb.ControllerServiceClient
	mu     sync.Mutex
	reqs   []*pb.BackfillAttemptsRequest
	respFn func(*pb.BackfillAttemptsRequest) (*pb.BackfillAttemptsResponse, error)
}

func (f *fakeBackfillClient) BackfillAttempts(_ context.Context, in *pb.BackfillAttemptsRequest, _ ...grpc.CallOption) (*pb.BackfillAttemptsResponse, error) {
	f.mu.Lock()
	f.reqs = append(f.reqs, in)
	f.mu.Unlock()
	if f.respFn != nil {
		return f.respFn(in)
	}
	return &pb.BackfillAttemptsResponse{}, nil
}

// echoResp reports every entry as UPDATED with previous=0.
func echoResp(in *pb.BackfillAttemptsRequest) (*pb.BackfillAttemptsResponse, error) {
	resp := &pb.BackfillAttemptsResponse{}
	for _, e := range in.GetEntries() {
		resp.Results = append(resp.Results, &pb.BackfillResult{
			Puzzle:      e.GetPuzzle(),
			Status:      pb.BackfillStatus_BACKFILL_STATUS_UPDATED,
			NewAttempts: e.GetAttempts(),
		})
		resp.Updated++
	}
	return resp, nil
}

func newBackfillApp(client *fakeBackfillClient, gh *fakeGH) (*App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := &App{
		Stdout: &stdout,
		Stderr: &stderr,
		Stdin:  strings.NewReader(""),
		Getenv: func(string) string { return "" },
		Dial: func(_ context.Context, _ string) (pb.ControllerServiceClient, func() error, error) {
			return client, func() error { return nil }, nil
		},
		GH: gh.run,
	}
	return app, &stdout, &stderr
}

func entryAttempts(req *pb.BackfillAttemptsRequest) map[string]int32 {
	m := map[string]int32{}
	for _, e := range req.GetEntries() {
		k := e.GetPuzzle()
		m[fmt.Sprintf("%d/%d/%d", k.GetYear(), k.GetDay(), k.GetPart())] = e.GetAttempts()
	}
	return m
}

func TestCountWrongAnswerComments(t *testing.T) {
	tests := []struct {
		name     string
		comments []string
		want     int
		wantErr  bool
	}{
		{name: "no comments", want: 0},
		{name: "wrong_answer", comments: []string{diagComment(2024, 3, 1, "wrong_answer")}, want: 1},
		{name: "too_high", comments: []string{diagComment(2024, 3, 1, "wrong_answer_too_high")}, want: 1},
		{name: "too_low", comments: []string{diagComment(2024, 3, 1, "wrong_answer_too_low")}, want: 1},
		{name: "duplicate ignored", comments: []string{diagComment(2024, 3, 1, "duplicate_answer")}, want: 0},
		{name: "runtime ignored", comments: []string{diagComment(2024, 3, 1, "runtime_error")}, want: 0},
		{name: "timeout ignored", comments: []string{diagComment(2024, 3, 1, "timeout")}, want: 0},
		{name: "stuck summary ignored", comments: []string{stuckComment(2024, 3, 1)}, want: 0},
		{name: "human comment ignored", comments: []string{"looks stuck, I will look at it tomorrow (wrong_answer)"}, want: 0},
		{
			name: "mixed",
			comments: []string{
				diagComment(2024, 3, 1, "wrong_answer"),
				diagComment(2024, 3, 1, "duplicate_answer"),
				diagComment(2024, 3, 1, "wrong_answer_too_low"),
				diagComment(2024, 3, 1, "runtime_error"),
				diagComment(2024, 3, 1, "wrong_answer_too_high"),
				stuckComment(2024, 3, 1),
			},
			want: 3,
		},
		{
			name:     "diagnostic with unknown class is an error",
			comments: []string{"Validation for **2024 Day 3 Part 1** failed (`???`).\n- Failure class: `???`\n"},
			wantErr:  true,
		},
		{
			name:     "diagnostic header without parseable class is an error",
			comments: []string{"Validation for **2024 Day 3 Part 1** failed.\n"},
			wantErr:  true,
		},
		{
			name:     "diagnostic for a different puzzle is an error",
			comments: []string{diagComment(2023, 9, 2, "wrong_answer")},
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := countWrongAnswerComments(tt.comments, 2024, 3, 1)
			if (err != nil) != tt.wantErr {
				t.Fatalf("countWrongAnswerComments() err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("countWrongAnswerComments() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBackfillAttempts_CountsAcrossClosedIssuesAndAddsOne(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{
		10: {title: "Solve 2024 Day 3 Part 1", comments: []string{
			diagComment(2024, 3, 1, "wrong_answer"),
			diagComment(2024, 3, 1, "wrong_answer_too_high"),
			diagComment(2024, 3, 1, "duplicate_answer"),
			diagComment(2024, 3, 1, "runtime_error"),
			diagComment(2024, 3, 1, "timeout"),
			stuckComment(2024, 3, 1),
		}},
		// A second closed issue for the same puzzle (e.g. a later cycle) is summed.
		11: {title: "Solve 2024 Day 3 Part 1", comments: []string{diagComment(2024, 3, 1, "wrong_answer_too_low")}},
		12: {title: "Solve 2015 Day 1 Part 1"},
		13: {title: "[Sub-Issue] unrelated"},
		14: {title: "Solve 2024 Day 3 Part 1 extra"},
	}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, stdout, stderr := newBackfillApp(client, gh)

	code := app.Run(context.Background(), []string{"backfill-attempts"})
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if len(client.reqs) != 1 {
		t.Fatalf("BackfillAttempts calls = %d, want 1", len(client.reqs))
	}
	got := entryAttempts(client.reqs[0])
	want := map[string]int32{"2024/3/1": 4, "2015/1/1": 1}
	if len(got) != len(want) {
		t.Fatalf("entries = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("entries[%s] = %d, want %d (all: %v)", k, got[k], v, got)
		}
	}
	// Entries are deterministic: sorted by puzzle.
	first := client.reqs[0].GetEntries()[0].GetPuzzle()
	if first.GetYear() != 2015 {
		t.Fatalf("first entry year = %d, want 2015 (sorted)", first.GetYear())
	}
	if !strings.Contains(stdout.String(), "2024 Day 3 Part 1") {
		t.Fatalf("stdout missing puzzle row:\n%s", stdout.String())
	}
}

func TestBackfillAttempts_ListsOnlyClosedIssues(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{1: {title: "Solve 2024 Day 1 Part 1"}}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, _, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	joined := strings.Join(gh.calls[0], " ")
	if !strings.Contains(joined, "issue list") || !strings.Contains(joined, "--state closed") {
		t.Fatalf("first gh call = %q, want an `issue list --state closed` call", joined)
	}
}

func TestBackfillAttempts_Flags(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantDryRun    bool
		wantOverwrite bool
	}{
		{name: "defaults", args: []string{"backfill-attempts"}},
		{name: "dry-run", args: []string{"backfill-attempts", "--dry-run"}, wantDryRun: true},
		{name: "overwrite", args: []string{"backfill-attempts", "--overwrite"}, wantOverwrite: true},
		{name: "both", args: []string{"backfill-attempts", "--dry-run", "--overwrite"}, wantDryRun: true, wantOverwrite: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := &fakeGH{issues: map[int]ghFixtureIssue{1: {title: "Solve 2024 Day 1 Part 1"}}}
			client := &fakeBackfillClient{respFn: echoResp}
			app, _, stderr := newBackfillApp(client, gh)
			if code := app.Run(context.Background(), tt.args); code != 0 {
				t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
			}
			if len(client.reqs) != 1 {
				t.Fatalf("BackfillAttempts calls = %d, want 1", len(client.reqs))
			}
			if got := client.reqs[0].GetDryRun(); got != tt.wantDryRun {
				t.Errorf("DryRun = %v, want %v", got, tt.wantDryRun)
			}
			if got := client.reqs[0].GetOverwrite(); got != tt.wantOverwrite {
				t.Errorf("Overwrite = %v, want %v", got, tt.wantOverwrite)
			}
		})
	}
}

func TestBackfillAttempts_PerPuzzleGHErrorExcludedAndReported(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{
		1: {title: "Solve 2024 Day 1 Part 1", comments: []string{diagComment(2024, 1, 1, "wrong_answer")}},
		// Puzzle 2024/2/1 has two closed issues; one fails to load, so the whole puzzle is excluded
		// (no partial count).
		2: {title: "Solve 2024 Day 2 Part 1", comments: []string{diagComment(2024, 2, 1, "wrong_answer")}},
		3: {title: "Solve 2024 Day 2 Part 1", viewErr: errors.New("HTTP 502: bad gateway")},
	}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, stdout, stderr := newBackfillApp(client, gh)

	code := app.Run(context.Background(), []string{"backfill-attempts"})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 when any puzzle is excluded; stderr = %q", code, stderr.String())
	}
	if len(client.reqs) != 1 {
		t.Fatalf("BackfillAttempts calls = %d, want 1", len(client.reqs))
	}
	got := entryAttempts(client.reqs[0])
	if len(got) != 1 || got["2024/1/1"] != 2 {
		t.Fatalf("entries = %v, want only 2024/1/1=2", got)
	}
	out := stdout.String() + stderr.String()
	if !strings.Contains(out, "2024 Day 2 Part 1") || !strings.Contains(out, "bad gateway") {
		t.Fatalf("output must report the excluded puzzle and the gh error:\n%s", out)
	}
}

func TestBackfillAttempts_UnparseableCommentExcludedAndReported(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{
		1: {title: "Solve 2024 Day 1 Part 1", comments: []string{diagComment(2024, 1, 1, "wrong_answer")}},
		2: {title: "Solve 2024 Day 2 Part 1", comments: []string{"Validation for **2024 Day 2 Part 1** failed (`weird_new_class`).\n- Failure class: `weird_new_class`\n"}},
	}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, stdout, stderr := newBackfillApp(client, gh)

	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr = %q", code, stderr.String())
	}
	got := entryAttempts(client.reqs[0])
	if len(got) != 1 || got["2024/1/1"] != 2 {
		t.Fatalf("entries = %v, want only 2024/1/1=2", got)
	}
	out := stdout.String() + stderr.String()
	if !strings.Contains(out, "2024 Day 2 Part 1") || !strings.Contains(out, "weird_new_class") {
		t.Fatalf("output must report the unparseable comment:\n%s", out)
	}
}

func TestBackfillAttempts_MalformedViewJSONExcluded(t *testing.T) {
	gh := &fakeGH{
		issues:  map[int]ghFixtureIssue{1: {title: "Solve 2024 Day 1 Part 1"}},
		rawView: map[int]string{1: "not json"},
	}
	client := &fakeBackfillClient{respFn: echoResp}
	app, _, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr = %q", code, stderr.String())
	}
	if len(client.reqs) != 0 {
		t.Fatalf("BackfillAttempts must not be called with an empty batch, got %d calls", len(client.reqs))
	}
}

func TestBackfillAttempts_ListErrorFailsWithoutRPC(t *testing.T) {
	gh := &fakeGH{listErr: errors.New("gh: not logged in")}
	client := &fakeBackfillClient{respFn: echoResp}
	app, _, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "not logged in") {
		t.Fatalf("stderr = %q, want gh error", stderr.String())
	}
	if len(client.reqs) != 0 {
		t.Fatalf("BackfillAttempts calls = %d, want 0", len(client.reqs))
	}
}

func TestBackfillAttempts_NoPuzzlesNoRPC(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{1: {title: "Something else"}}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, stdout, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if len(client.reqs) != 0 {
		t.Fatalf("BackfillAttempts calls = %d, want 0", len(client.reqs))
	}
	if !strings.Contains(stdout.String(), "No closed") {
		t.Fatalf("stdout = %q, want a 'No closed ...' message", stdout.String())
	}
}

func TestBackfillAttempts_RPCError(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{1: {title: "Solve 2024 Day 1 Part 1"}}}
	client := &fakeBackfillClient{respFn: func(*pb.BackfillAttemptsRequest) (*pb.BackfillAttemptsResponse, error) {
		return nil, errors.New("boom")
	}}
	app, _, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr = %q, want rpc error", stderr.String())
	}
}

func TestBackfillAttempts_UnexpectedArgs(t *testing.T) {
	gh := &fakeGH{}
	client := &fakeBackfillClient{respFn: echoResp}
	app, _, _ := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts", "extra"}); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if len(gh.calls) != 0 {
		t.Fatalf("gh must not be invoked on usage errors, got %v", gh.calls)
	}
}

func TestBackfillAttempts_TableAndDiscrepancyFlag(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{
		1: {title: "Solve 2024 Day 1 Part 1", comments: []string{diagComment(2024, 1, 1, "wrong_answer")}}, // computed 2, stored 2 -> OK
		2: {title: "Solve 2024 Day 2 Part 1", comments: []string{diagComment(2024, 2, 1, "wrong_answer")}}, // computed 2, stored 5 -> discrepancy
		3: {title: "Solve 2024 Day 3 Part 1"},                                                              // computed 1, stored 0 -> new, no discrepancy
	}}
	client := &fakeBackfillClient{respFn: func(in *pb.BackfillAttemptsRequest) (*pb.BackfillAttemptsResponse, error) {
		return &pb.BackfillAttemptsResponse{
			Results: []*pb.BackfillResult{
				{Puzzle: &pb.PuzzleKey{Year: 2024, Day: 1, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_UNCHANGED, PreviousAttempts: 2, NewAttempts: 2},
				{Puzzle: &pb.PuzzleKey{Year: 2024, Day: 2, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_SKIPPED_EXISTING, PreviousAttempts: 5, NewAttempts: 2, Reason: "existing value kept"},
				{Puzzle: &pb.PuzzleKey{Year: 2024, Day: 3, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_UPDATED, PreviousAttempts: 0, NewAttempts: 1},
			},
			Updated: 1, Unchanged: 1, Skipped: 1,
		}, nil
	}}
	app, stdout, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts"}); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	out := stdout.String()

	lines := strings.Split(out, "\n")
	find := func(prefix string) string {
		for _, l := range lines {
			if strings.HasPrefix(strings.TrimSpace(l), prefix) {
				return l
			}
		}
		t.Fatalf("no output line starting with %q in:\n%s", prefix, out)
		return ""
	}

	header := find("PUZZLE")
	for _, col := range []string{"PREVIOUS", "NEW", "STATUS", "REASON"} {
		if !strings.Contains(header, col) {
			t.Errorf("header %q missing column %s", header, col)
		}
	}
	ws := regexp.MustCompile(`\s+`)
	row1 := ws.ReplaceAllString(find("2024 Day 1 Part 1"), " ")
	if !strings.Contains(row1, "2 2 unchanged") || strings.Contains(row1, "DISCREPANCY") {
		t.Errorf("row 1 = %q, want previous=2 new=2 unchanged and no discrepancy", row1)
	}
	row2 := ws.ReplaceAllString(find("2024 Day 2 Part 1"), " ")
	if !strings.Contains(row2, "5 2 skipped_existing") || !strings.Contains(row2, "existing value kept") || !strings.Contains(row2, "DISCREPANCY") {
		t.Errorf("row 2 = %q, want previous=5 new=2 skipped_existing, reason and DISCREPANCY", row2)
	}
	row3 := ws.ReplaceAllString(find("2024 Day 3 Part 1"), " ")
	if !strings.Contains(row3, "0 1 updated") || strings.Contains(row3, "DISCREPANCY") {
		t.Errorf("row 3 = %q, want previous=0 new=1 updated and no discrepancy (unset previous is not a discrepancy)", row3)
	}
	if !strings.Contains(out, "Updated: 1") || !strings.Contains(out, "Unchanged: 1") || !strings.Contains(out, "Skipped: 1") {
		t.Errorf("summary counts missing:\n%s", out)
	}
	if !strings.Contains(out, "1 discrepanc") {
		t.Errorf("discrepancy total missing:\n%s", out)
	}
}

func TestBackfillAttempts_DryRunBanner(t *testing.T) {
	gh := &fakeGH{issues: map[int]ghFixtureIssue{1: {title: "Solve 2024 Day 1 Part 1"}}}
	client := &fakeBackfillClient{respFn: echoResp}
	app, stdout, stderr := newBackfillApp(client, gh)
	if code := app.Run(context.Background(), []string{"backfill-attempts", "--dry-run"}); code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(strings.ToLower(stdout.String()), "dry run") {
		t.Fatalf("stdout should state this was a dry run:\n%s", stdout.String())
	}
}

func TestRootUsageMentionsBackfillAttempts(t *testing.T) {
	var buf bytes.Buffer
	printRootUsage(&buf)
	if !strings.Contains(buf.String(), "backfill-attempts") {
		t.Fatalf("root usage missing backfill-attempts:\n%s", buf.String())
	}
}

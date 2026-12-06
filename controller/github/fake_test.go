package github

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestFakeClientLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	var c GitHubClient = NewFakeClient()

	// Missing issue returns ErrIssueNotFound.
	if _, err := c.GetIssue(ctx, 999); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("GetIssue(999) err = %v, want ErrIssueNotFound", err)
	}

	num1, err := c.CreateIssue(ctx, CreateIssueRequest{
		Title:  "Solve 2015 Day 1 Part 1",
		Body:   "Metadata only",
		Labels: []string{"seraphine-adventofcode-agentic-solve", "seraphine-adventofcode-agentic-solve"},
	})
	if err != nil {
		t.Fatalf("CreateIssue 1 failed: %v", err)
	}
	num2, err := c.CreateIssue(ctx, CreateIssueRequest{
		Title:  "Solve 2015 Day 1 Part 2",
		Body:   "Part 2",
		Labels: []string{"seraphine-adventofcode-agentic-solve"},
	})
	if err != nil {
		t.Fatalf("CreateIssue 2 failed: %v", err)
	}
	if num1 != 1 || num2 != 2 {
		t.Fatalf("issue numbers = (%d, %d), want (1, 2)", num1, num2)
	}

	if err := c.CommentOnIssue(ctx, num1, "Attempt #1: wrong answer"); err != nil {
		t.Fatalf("CommentOnIssue failed: %v", err)
	}
	if err := c.AddLabel(ctx, num1, "stuck"); err != nil {
		t.Fatalf("AddLabel failed: %v", err)
	}
	if err := c.AddLabel(ctx, num1, "stuck"); err != nil {
		t.Fatalf("duplicate AddLabel failed: %v", err)
	}
	if err := c.RemoveLabel(ctx, num1, "seraphine-adventofcode-agentic-solve"); err != nil {
		t.Fatalf("RemoveLabel failed: %v", err)
	}
	// Idempotent remove of absent label.
	if err := c.RemoveLabel(ctx, num1, "nonexistent"); err != nil {
		t.Fatalf("RemoveLabel(nonexistent) failed: %v", err)
	}

	iss, err := c.GetIssue(ctx, num1)
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if iss.State != IssueStateOpen {
		t.Fatalf("State = %q, want %q", iss.State, IssueStateOpen)
	}
	if !reflect.DeepEqual(iss.Labels, []string{"stuck"}) {
		t.Fatalf("Labels = %v, want [stuck]", iss.Labels)
	}
	if len(iss.Comments) != 1 || iss.Comments[0].Body != "Attempt #1: wrong answer" {
		t.Fatalf("Comments = %+v, want 1 comment", iss.Comments)
	}

	// Mutating returned struct must not mutate internal state.
	iss.Labels[0] = "mutated"
	iss2, err := c.GetIssue(ctx, num1)
	if err != nil {
		t.Fatalf("GetIssue after mutation failed: %v", err)
	}
	if !reflect.DeepEqual(iss2.Labels, []string{"stuck"}) {
		t.Fatalf("internal labels mutated to %v", iss2.Labels)
	}

	// Close issue 1 and check ListOpenIssues.
	if err := c.CloseIssue(ctx, num1); err != nil {
		t.Fatalf("CloseIssue failed: %v", err)
	}
	closed, err := c.GetIssue(ctx, num1)
	if err != nil {
		t.Fatalf("GetIssue closed failed: %v", err)
	}
	if closed.State != IssueStateClosed {
		t.Fatalf("closed State = %q, want %q", closed.State, IssueStateClosed)
	}

	open, err := c.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues failed: %v", err)
	}
	if len(open) != 1 || open[0].Number != num2 {
		t.Fatalf("ListOpenIssues = %+v, want only issue #%d", open, num2)
	}
}

func TestFakeClientErrorsAndContext(t *testing.T) {
	t.Parallel()
	c := NewFakeClient()

	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := c.CreateIssue(ctxCanceled, CreateIssueRequest{Title: "x"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("CreateIssue canceled = %v, want context.Canceled", err)
	}
	if err := c.CommentOnIssue(ctxCanceled, 1, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("CommentOnIssue canceled = %v, want context.Canceled", err)
	}
	if err := c.AddLabel(ctxCanceled, 1, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddLabel canceled = %v, want context.Canceled", err)
	}
	if err := c.RemoveLabel(ctxCanceled, 1, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("RemoveLabel canceled = %v, want context.Canceled", err)
	}
	if err := c.AddAssignee(ctxCanceled, 1, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddAssignee canceled = %v, want context.Canceled", err)
	}
	if err := c.CloseIssue(ctxCanceled, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("CloseIssue canceled = %v, want context.Canceled", err)
	}
	if _, err := c.ListOpenIssues(ctxCanceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("ListOpenIssues canceled = %v, want context.Canceled", err)
	}

	ctx := context.Background()
	if err := c.CommentOnIssue(ctx, 42, "hi"); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("CommentOnIssue(42) = %v, want ErrIssueNotFound", err)
	}
	if err := c.AddLabel(ctx, 42, "l"); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("AddLabel(42) = %v, want ErrIssueNotFound", err)
	}
	if err := c.RemoveLabel(ctx, 42, "l"); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("RemoveLabel(42) = %v, want ErrIssueNotFound", err)
	}
	if err := c.AddAssignee(ctx, 42, "u"); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("AddAssignee(42) = %v, want ErrIssueNotFound", err)
	}
	if err := c.CloseIssue(ctx, 42); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("CloseIssue(42) = %v, want ErrIssueNotFound", err)
	}
}

func TestFakeClientConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := NewFakeClient()

	n, err := c.CreateIssue(ctx, CreateIssueRequest{Title: "Shared"})
	if err != nil {
		t.Fatalf("CreateIssue failed: %v", err)
	}

	var wg sync.WaitGroup
	for g := 0; g < 12; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				_ = c.CommentOnIssue(ctx, n, fmt.Sprintf("comment-%d-%d", id, i))
				_ = c.AddLabel(ctx, n, fmt.Sprintf("lbl-%d", i%3))
				_ = c.AddAssignee(ctx, n, fmt.Sprintf("user-%d", i%2))
				_, _ = c.GetIssue(ctx, n)
				_, _ = c.ListOpenIssues(ctx)
			}
		}(g)
	}
	wg.Wait()
}

func TestFakeClientAssignees(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c := NewFakeClient()

	inputAssignees := []string{"brotherlogic-automation", "octocat", "brotherlogic-automation"}
	id, err := c.CreateIssue(ctx, CreateIssueRequest{
		Title:     "Solve 2015 Day 1 Part 1",
		Body:      "Metadata only",
		Labels:    []string{"seraphine-adventofcode-agentic-solve"},
		Assignees: inputAssignees,
	})
	if err != nil {
		t.Fatalf("CreateIssue failed: %v", err)
	}

	// Mutating the caller's slice after CreateIssue must not affect stored state.
	inputAssignees[0] = "caller-mutated"

	want := []string{"brotherlogic-automation", "octocat"}
	iss, err := c.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if !reflect.DeepEqual(iss.Assignees, want) {
		t.Fatalf("GetIssue Assignees = %v, want %v", iss.Assignees, want)
	}

	// Mutating the slice returned by GetIssue must not affect internal state.
	iss.Assignees[0] = "mutated-from-get"
	iss2, err := c.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue after mutation failed: %v", err)
	}
	if !reflect.DeepEqual(iss2.Assignees, want) {
		t.Fatalf("GetIssue after mutation Assignees = %v, want %v", iss2.Assignees, want)
	}

	open, err := c.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues failed: %v", err)
	}
	if len(open) != 1 || !reflect.DeepEqual(open[0].Assignees, want) {
		t.Fatalf("ListOpenIssues Assignees = %+v, want %v", open, want)
	}

	// Mutating the slice returned by ListOpenIssues must not affect internal state.
	open[0].Assignees[0] = "mutated-from-list"
	open2, err := c.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues after mutation failed: %v", err)
	}
	if len(open2) != 1 || !reflect.DeepEqual(open2[0].Assignees, want) {
		t.Fatalf("ListOpenIssues after mutation Assignees = %+v, want %v", open2, want)
	}

	// AddAssignee appends new assignees, deduplicates existing ones, and ignores empty strings.
	if err := c.AddAssignee(ctx, id, "octocat"); err != nil {
		t.Fatalf("duplicate AddAssignee failed: %v", err)
	}
	if err := c.AddAssignee(ctx, id, ""); err != nil {
		t.Fatalf("empty AddAssignee failed: %v", err)
	}
	if err := c.AddAssignee(ctx, id, "new-user"); err != nil {
		t.Fatalf("new AddAssignee failed: %v", err)
	}
	iss3, err := c.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue after AddAssignee failed: %v", err)
	}
	wantAfterAdd := []string{"brotherlogic-automation", "octocat", "new-user"}
	if !reflect.DeepEqual(iss3.Assignees, wantAfterAdd) {
		t.Fatalf("Assignees after AddAssignee = %v, want %v", iss3.Assignees, wantAfterAdd)
	}
}

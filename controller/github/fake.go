package github

import (
	"context"
	"slices"
	"sort"
	"sync"
	"time"
)

// FakeClient is a thread-safe in-memory GitHubClient fake for unit tests.
type FakeClient struct {
	mu            sync.RWMutex
	nextIssueNum  int64
	nextCommentID int64
	issues        map[int64]*Issue
}

// NewFakeClient creates an empty in-memory GitHubClient fake.
func NewFakeClient() *FakeClient {
	return &FakeClient{
		issues: make(map[int64]*Issue),
	}
}

func cloneIssue(iss *Issue) *Issue {
	if iss == nil {
		return nil
	}
	cp := *iss
	cp.Labels = append([]string(nil), iss.Labels...)
	cp.Assignees = append([]string(nil), iss.Assignees...)
	cp.Comments = append([]Comment(nil), iss.Comments...)
	return &cp
}

func dedupStrings(in []string) []string {
	var out []string
	for _, s := range in {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// CreateIssue creates a new open issue with deduplicated labels and assignees and returns its number.
func (f *FakeClient) CreateIssue(ctx context.Context, req CreateIssueRequest) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	f.nextIssueNum++
	num := f.nextIssueNum
	f.issues[num] = &Issue{
		Number:       num,
		Title:        req.Title,
		Body:         req.Body,
		State:        IssueStateOpen,
		Labels:       dedupStrings(req.Labels),
		Assignees:    dedupStrings(req.Assignees),
		OpenedAtUnix: time.Now().Unix(),
	}
	return num, nil
}

// GetIssue returns a deep copy of the requested issue or ErrIssueNotFound.
func (f *FakeClient) GetIssue(ctx context.Context, issueNumber int64) (*Issue, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return nil, ErrIssueNotFound
	}
	return cloneIssue(iss), nil
}

// CommentOnIssue appends a comment to an existing issue.
func (f *FakeClient) CommentOnIssue(ctx context.Context, issueNumber int64, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return ErrIssueNotFound
	}
	f.nextCommentID++
	iss.Comments = append(iss.Comments, Comment{
		ID:            f.nextCommentID,
		Body:          body,
		CreatedAtUnix: time.Now().Unix(),
	})
	return nil
}

// AddLabel adds label to the issue if not already present.
func (f *FakeClient) AddLabel(ctx context.Context, issueNumber int64, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return ErrIssueNotFound
	}
	if !slices.Contains(iss.Labels, label) {
		iss.Labels = append(iss.Labels, label)
	}
	return nil
}

// RemoveLabel removes label from the issue if present.
func (f *FakeClient) RemoveLabel(ctx context.Context, issueNumber int64, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return ErrIssueNotFound
	}
	iss.Labels = slices.DeleteFunc(iss.Labels, func(l string) bool {
		return l == label
	})
	return nil
}

// AddAssignee assigns assignee to the issue if non-empty and not already present.
func (f *FakeClient) AddAssignee(ctx context.Context, issueNumber int64, assignee string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return ErrIssueNotFound
	}
	if assignee != "" && !slices.Contains(iss.Assignees, assignee) {
		iss.Assignees = append(iss.Assignees, assignee)
	}
	return nil
}

// CloseIssue marks the issue as closed.
func (f *FakeClient) CloseIssue(ctx context.Context, issueNumber int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	iss, ok := f.issues[issueNumber]
	if !ok {
		return ErrIssueNotFound
	}
	iss.State = IssueStateClosed
	return nil
}

// ListOpenIssues returns deep copies of all open issues sorted by issue number.
func (f *FakeClient) ListOpenIssues(ctx context.Context) ([]*Issue, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()

	var out []*Issue
	for _, iss := range f.issues {
		if iss.State == IssueStateOpen {
			out = append(out, cloneIssue(iss))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Number < out[j].Number
	})
	return out, nil
}

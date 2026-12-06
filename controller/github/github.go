// Package github defines the GitHub issue orchestration boundary for the controller.
package github

import (
	"context"
	"errors"
)

// ErrIssueNotFound is returned when a requested GitHub issue does not exist.
var ErrIssueNotFound = errors.New("github: issue not found")

// IssueState represents the open/closed state of a GitHub issue.
type IssueState string

const (
	IssueStateOpen   IssueState = "open"
	IssueStateClosed IssueState = "closed"
)

// Comment represents a comment posted on a GitHub issue.
type Comment struct {
	ID            int64
	Body          string
	CreatedAtUnix int64
}

// Issue is the minimal controller representation of a GitHub issue.
type Issue struct {
	Number       int64
	Title        string
	Body         string
	State        IssueState
	Labels       []string
	Assignees    []string
	Comments     []Comment
	OpenedAtUnix int64
}

// CreateIssueRequest holds metadata needed to open a new issue.
type CreateIssueRequest struct {
	Title     string
	Body      string
	Labels    []string
	Assignees []string
}

// GitHubClient is the narrow GitHub boundary used by the controller.
type GitHubClient interface {
	CreateIssue(ctx context.Context, req CreateIssueRequest) (int64, error)
	GetIssue(ctx context.Context, issueNumber int64) (*Issue, error)
	CommentOnIssue(ctx context.Context, issueNumber int64, body string) error
	AddLabel(ctx context.Context, issueNumber int64, label string) error
	RemoveLabel(ctx context.Context, issueNumber int64, label string) error
	AddAssignee(ctx context.Context, issueNumber int64, assignee string) error
	CloseIssue(ctx context.Context, issueNumber int64) error
	ListOpenIssues(ctx context.Context) ([]*Issue, error)
}

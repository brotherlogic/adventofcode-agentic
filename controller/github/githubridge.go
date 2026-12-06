package github

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	ghbclient "github.com/brotherlogic/githubridge/client"
	ghbpb "github.com/brotherlogic/githubridge/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DefaultGithubridgeAddr is the in-cluster gRPC address used by brotherlogic/githubridge.
const DefaultGithubridgeAddr = "githubridge.githubridge:8082"

// GithubridgeAdapter adapts brotherlogic/githubridge's GithubridgeClient to GitHubClient.
// When created via NewLazyGithubridge, no network dial occurs until the first RPC.
type GithubridgeAdapter struct {
	mu     sync.Mutex
	client ghbclient.GithubridgeClient
	dialFn func() (ghbclient.GithubridgeClient, error)
	owner  string
	repo   string
	caller string
}

// NewGithubridge wraps an already-constructed GithubridgeClient without dialing.
func NewGithubridge(client ghbclient.GithubridgeClient, owner, repo, caller string) *GithubridgeAdapter {
	return &GithubridgeAdapter{
		client: client,
		owner:  owner,
		repo:   repo,
		caller: caller,
	}
}

// NewLazyGithubridge returns an adapter that dials only on the first GitHubClient call.
// If dialFn is nil, ghbclient.GetClientInternal is used.
func NewLazyGithubridge(dialFn func() (ghbclient.GithubridgeClient, error), owner, repo, caller string) *GithubridgeAdapter {
	if dialFn == nil {
		dialFn = ghbclient.GetClientInternal
	}
	return &GithubridgeAdapter{
		dialFn: dialFn,
		owner:  owner,
		repo:   repo,
		caller: caller,
	}
}

// DialGithubridge explicitly dials githubridge (githubridge.githubridge:8082).
func DialGithubridge(owner, repo, caller string) (*GithubridgeAdapter, error) {
	client, err := ghbclient.GetClientInternal()
	if err != nil {
		return nil, fmt.Errorf("dial githubridge (%s): %w", DefaultGithubridgeAddr, err)
	}
	return NewGithubridge(client, owner, repo, caller), nil
}

func (a *GithubridgeAdapter) getClient() (ghbclient.GithubridgeClient, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.client != nil {
		return a.client, nil
	}
	if a.dialFn == nil {
		return nil, fmt.Errorf("githubridge client is not configured")
	}
	c, err := a.dialFn()
	if err != nil {
		return nil, err
	}
	a.client = c
	return a.client, nil
}

func mapIssueState(s ghbpb.IssueState) IssueState {
	if s == ghbpb.IssueState_ISSUE_STATE_CLOSED {
		return IssueStateClosed
	}
	return IssueStateOpen
}

func cleanUniqueStrings(in []string) []string {
	var out []string
	for _, s := range in {
		trimmed := strings.TrimSpace(s)
		if trimmed != "" && !slices.Contains(out, trimmed) {
			out = append(out, trimmed)
		}
	}
	return out
}

// CreateIssue creates an issue in GitHub via githubridge with any initial
// assignees and applies any initial labels.
//
// If githubridge deduplicates against an already-open issue with the same
// title (AlreadyExistingIssue=true), requested assignees are applied via
// AddAssignee before labels are applied.
//
// Partial failure semantics: if c.CreateIssue succeeds and a subsequent
// c.AddAssignee or c.AddLabel call fails transiently, CreateIssue returns
// (id, err) with the non-zero issue ID so the reconciler can persist/adopt id
// and retry without creating duplicate issues.
func (a *GithubridgeAdapter) CreateIssue(ctx context.Context, req CreateIssueRequest) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	c, err := a.getClient()
	if err != nil {
		return 0, err
	}
	assignees := cleanUniqueStrings(req.Assignees)
	resp, err := c.CreateIssue(ctx, &ghbpb.CreateIssueRequest{
		User:      a.owner,
		Repo:      a.repo,
		Title:     req.Title,
		Body:      req.Body,
		Assignees: assignees,
	})
	if err != nil {
		return 0, err
	}
	id := resp.GetIssueId()
	if resp.GetAlreadyExistingIssue() {
		for _, assignee := range assignees {
			if _, err := c.AddAssignee(ctx, &ghbpb.AddAssigneeRequest{
				User:     a.owner,
				Repo:     a.repo,
				Id:       int32(id),
				Assignee: assignee,
			}); err != nil {
				return id, err
			}
		}
	}
	for _, label := range req.Labels {
		if _, err := c.AddLabel(ctx, &ghbpb.AddLabelRequest{
			User:  a.owner,
			Repo:  a.repo,
			Id:    int32(id),
			Label: label,
		}); err != nil {
			return id, err
		}
	}
	return id, nil
}

// GetIssue retrieves issue metadata from githubridge.
func (a *GithubridgeAdapter) GetIssue(ctx context.Context, issueNumber int64) (*Issue, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := a.getClient()
	if err != nil {
		return nil, err
	}
	resp, err := c.GetIssue(ctx, &ghbpb.GetIssueRequest{
		User:   a.owner,
		Repo:   a.repo,
		Id:     int32(issueNumber),
		Caller: a.caller,
	})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("%w: %v", ErrIssueNotFound, err)
		}
		return nil, err
	}
	return &Issue{
		Number:    issueNumber,
		Title:     resp.GetTitle(),
		State:     mapIssueState(resp.GetState()),
		Labels:    append([]string(nil), resp.GetLabels()...),
		Assignees: append([]string(nil), resp.GetAssignees()...),
	}, nil
}

// CommentOnIssue posts a comment on issueNumber via githubridge.
func (a *GithubridgeAdapter) CommentOnIssue(ctx context.Context, issueNumber int64, body string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := a.getClient()
	if err != nil {
		return err
	}
	_, err = c.CommentOnIssue(ctx, &ghbpb.CommentOnIssueRequest{
		User:    a.owner,
		Repo:    a.repo,
		Id:      int32(issueNumber),
		Comment: body,
	})
	return err
}

// AddLabel adds label to issueNumber via githubridge.
func (a *GithubridgeAdapter) AddLabel(ctx context.Context, issueNumber int64, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := a.getClient()
	if err != nil {
		return err
	}
	_, err = c.AddLabel(ctx, &ghbpb.AddLabelRequest{
		User:  a.owner,
		Repo:  a.repo,
		Id:    int32(issueNumber),
		Label: label,
	})
	return err
}

// RemoveLabel deletes label from issueNumber via githubridge.
func (a *GithubridgeAdapter) RemoveLabel(ctx context.Context, issueNumber int64, label string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := a.getClient()
	if err != nil {
		return err
	}
	_, err = c.DeleteLabel(ctx, &ghbpb.DeleteLabelRequest{
		User:  a.owner,
		Repo:  a.repo,
		Id:    int32(issueNumber),
		Label: label,
	})
	return err
}

// AddAssignee assigns assignee to issueNumber via githubridge.
func (a *GithubridgeAdapter) AddAssignee(ctx context.Context, issueNumber int64, assignee string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	trimmed := strings.TrimSpace(assignee)
	if trimmed == "" {
		return nil
	}
	c, err := a.getClient()
	if err != nil {
		return err
	}
	_, err = c.AddAssignee(ctx, &ghbpb.AddAssigneeRequest{
		User:     a.owner,
		Repo:     a.repo,
		Id:       int32(issueNumber),
		Assignee: trimmed,
	})
	return err
}

// CloseIssue closes issueNumber via githubridge.
func (a *GithubridgeAdapter) CloseIssue(ctx context.Context, issueNumber int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c, err := a.getClient()
	if err != nil {
		return err
	}
	_, err = c.CloseIssue(ctx, &ghbpb.CloseIssueRequest{
		User: a.owner,
		Repo: a.repo,
		Id:   issueNumber,
	})
	return err
}

// ListOpenIssues lists open issues matching this adapter's owner/repo, sorted by number.
func (a *GithubridgeAdapter) ListOpenIssues(ctx context.Context) ([]*Issue, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := a.getClient()
	if err != nil {
		return nil, err
	}
	resp, err := c.GetIssues(ctx, &ghbpb.GetIssuesRequest{})
	if err != nil {
		return nil, err
	}
	var out []*Issue
	for _, iss := range resp.GetIssues() {
		if iss.GetState() != ghbpb.IssueState_ISSUE_STATE_OPEN {
			continue
		}
		if a.repo != "" && iss.GetRepo() != a.repo {
			continue
		}
		if a.owner != "" && iss.GetUser() != "" && iss.GetUser() != a.owner {
			continue
		}
		out = append(out, &Issue{
			Number:       iss.GetId(),
			Title:        iss.GetTitle(),
			State:        IssueStateOpen,
			Labels:       append([]string(nil), iss.GetLabels()...),
			Assignees:    append([]string(nil), iss.GetAssignees()...),
			OpenedAtUnix: iss.GetOpenedDate(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Number < out[j].Number
	})
	return out, nil
}

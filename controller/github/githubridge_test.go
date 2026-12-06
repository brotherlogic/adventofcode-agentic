package github

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"

	ghbclient "github.com/brotherlogic/githubridge/client"
	ghbpb "github.com/brotherlogic/githubridge/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockGithubridgeClient struct {
	ghbclient.GithubridgeClient
	nextID         int64
	issues         map[int64]*ghbpb.GithubIssue
	comments       map[int64][]string
	addLabelErr    error
	addAssigneeErr error
}

func newMockGithubridgeClient() *mockGithubridgeClient {
	return &mockGithubridgeClient{
		issues:   make(map[int64]*ghbpb.GithubIssue),
		comments: make(map[int64][]string),
	}
}

func (m *mockGithubridgeClient) CreateIssue(_ context.Context, req *ghbpb.CreateIssueRequest) (*ghbpb.CreateIssueResponse, error) {
	for _, existing := range m.issues {
		if existing.GetTitle() == req.GetTitle() && existing.GetState() == ghbpb.IssueState_ISSUE_STATE_OPEN {
			return &ghbpb.CreateIssueResponse{
				IssueId:              existing.GetId(),
				AlreadyExistingIssue: true,
			}, nil
		}
	}
	m.nextID++
	id := m.nextID
	m.issues[id] = &ghbpb.GithubIssue{
		Id:        id,
		User:      req.GetUser(),
		Repo:      req.GetRepo(),
		Title:     req.GetTitle(),
		State:     ghbpb.IssueState_ISSUE_STATE_OPEN,
		Assignees: append([]string(nil), req.GetAssignees()...),
	}
	return &ghbpb.CreateIssueResponse{IssueId: id}, nil
}

func (m *mockGithubridgeClient) GetIssue(_ context.Context, req *ghbpb.GetIssueRequest) (*ghbpb.GetIssueResponse, error) {
	iss, ok := m.issues[int64(req.GetId())]
	if !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	labels := append([]string(nil), iss.Labels...)
	assignees := append([]string(nil), iss.Assignees...)
	return &ghbpb.GetIssueResponse{
		State:     iss.State,
		Comments:  int32(len(m.comments[iss.Id])),
		Labels:    labels,
		Title:     iss.Title,
		Assignees: assignees,
	}, nil
}

func (m *mockGithubridgeClient) CommentOnIssue(_ context.Context, req *ghbpb.CommentOnIssueRequest) (*ghbpb.CommentOnIssueResponse, error) {
	id := int64(req.GetId())
	if _, ok := m.issues[id]; !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	m.comments[id] = append(m.comments[id], req.GetComment())
	return &ghbpb.CommentOnIssueResponse{}, nil
}

func (m *mockGithubridgeClient) AddLabel(_ context.Context, req *ghbpb.AddLabelRequest) (*ghbpb.AddLabelResponse, error) {
	if m.addLabelErr != nil {
		return nil, m.addLabelErr
	}
	id := int64(req.GetId())
	iss, ok := m.issues[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	iss.Labels = append(iss.Labels, req.GetLabel())
	return &ghbpb.AddLabelResponse{}, nil
}

func (m *mockGithubridgeClient) DeleteLabel(_ context.Context, req *ghbpb.DeleteLabelRequest) (*ghbpb.DeleteLabelResponse, error) {
	id := int64(req.GetId())
	iss, ok := m.issues[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	filtered := iss.Labels[:0]
	for _, l := range iss.Labels {
		if l != req.GetLabel() {
			filtered = append(filtered, l)
		}
	}
	iss.Labels = filtered
	return &ghbpb.DeleteLabelResponse{}, nil
}

func (m *mockGithubridgeClient) AddAssignee(_ context.Context, req *ghbpb.AddAssigneeRequest) (*ghbpb.AddAssigneeResponse, error) {
	if m.addAssigneeErr != nil {
		return nil, m.addAssigneeErr
	}
	id := int64(req.GetId())
	iss, ok := m.issues[id]
	if !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	if a := req.GetAssignee(); a != "" && !slices.Contains(iss.Assignees, a) {
		iss.Assignees = append(iss.Assignees, a)
	}
	return &ghbpb.AddAssigneeResponse{}, nil
}

func (m *mockGithubridgeClient) CloseIssue(_ context.Context, req *ghbpb.CloseIssueRequest) (*ghbpb.CloseIssueResponse, error) {
	iss, ok := m.issues[req.GetId()]
	if !ok {
		return nil, status.Error(codes.NotFound, "issue not found")
	}
	iss.State = ghbpb.IssueState_ISSUE_STATE_CLOSED
	return &ghbpb.CloseIssueResponse{}, nil
}

func (m *mockGithubridgeClient) GetIssues(_ context.Context, _ *ghbpb.GetIssuesRequest) (*ghbpb.GetIssuesResponse, error) {
	var out []*ghbpb.GithubIssue
	for _, iss := range m.issues {
		out = append(out, iss)
	}
	// Include an issue from a different repo and a closed issue to test filtering.
	out = append(out, &ghbpb.GithubIssue{
		Id:    99,
		User:  "brotherlogic",
		Repo:  "other-repo",
		Title: "Unrelated",
		State: ghbpb.IssueState_ISSUE_STATE_OPEN,
	})
	return &ghbpb.GetIssuesResponse{Issues: out}, nil
}

func TestGithubridgeLazyDialAndMethods(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var dialCount atomic.Int32
	mock := newMockGithubridgeClient()

	adapter := NewLazyGithubridge(func() (ghbclient.GithubridgeClient, error) {
		dialCount.Add(1)
		return mock, nil
	}, "brotherlogic", "adventofcode-agentic", "aoc-controller")

	// Construction must never dial githubridge.
	if got := dialCount.Load(); got != 0 {
		t.Fatalf("dialCount after NewLazyGithubridge = %d, want 0", got)
	}

	if _, err := adapter.GetIssue(ctx, 404); !errors.Is(err, ErrIssueNotFound) {
		t.Fatalf("GetIssue(404) = %v, want ErrIssueNotFound", err)
	}
	if got := dialCount.Load(); got != 1 {
		t.Fatalf("dialCount after first RPC = %d, want 1", got)
	}

	id, err := adapter.CreateIssue(ctx, CreateIssueRequest{
		Title:  "Solve 2015 Day 1 Part 1",
		Body:   "Spec",
		Labels: []string{"seraphine-adventofcode-agentic-solve"},
	})
	if err != nil {
		t.Fatalf("CreateIssue failed: %v", err)
	}
	if err := adapter.CommentOnIssue(ctx, id, "diagnostic"); err != nil {
		t.Fatalf("CommentOnIssue failed: %v", err)
	}
	if err := adapter.AddLabel(ctx, id, "retry"); err != nil {
		t.Fatalf("AddLabel failed: %v", err)
	}
	if err := adapter.AddAssignee(ctx, id, "brotherlogic-automation"); err != nil {
		t.Fatalf("AddAssignee failed: %v", err)
	}
	if err := adapter.RemoveLabel(ctx, id, "seraphine-adventofcode-agentic-solve"); err != nil {
		t.Fatalf("RemoveLabel failed: %v", err)
	}

	iss, err := adapter.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if iss.Title != "Solve 2015 Day 1 Part 1" || iss.State != IssueStateOpen {
		t.Fatalf("unexpected GetIssue result: %+v", iss)
	}
	if !reflect.DeepEqual(iss.Labels, []string{"retry"}) {
		t.Fatalf("Labels = %v, want [retry]", iss.Labels)
	}
	if !reflect.DeepEqual(iss.Assignees, []string{"brotherlogic-automation"}) {
		t.Fatalf("Assignees = %v, want [brotherlogic-automation]", iss.Assignees)
	}

	open, err := adapter.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues failed: %v", err)
	}
	if len(open) != 1 || open[0].Number != id || !reflect.DeepEqual(open[0].Assignees, []string{"brotherlogic-automation"}) {
		t.Fatalf("ListOpenIssues = %+v, want single issue #%d assigned to brotherlogic-automation", open, id)
	}

	if err := adapter.CloseIssue(ctx, id); err != nil {
		t.Fatalf("CloseIssue failed: %v", err)
	}
	openAfter, err := adapter.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues after close failed: %v", err)
	}
	if len(openAfter) != 0 {
		t.Fatalf("ListOpenIssues after close = %+v, want empty", openAfter)
	}

	if got := dialCount.Load(); got != 1 {
		t.Fatalf("dialCount after all RPCs = %d, want 1", got)
	}
}

func TestGithubridgeCreateIssueAssignees(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	adapter := NewGithubridge(newMockGithubridgeClient(), "brotherlogic", "adventofcode-agentic", "aoc-controller")
	id, err := adapter.CreateIssue(ctx, CreateIssueRequest{
		Title:     "Solve 2015 Day 1 Part 1",
		Body:      "Metadata only",
		Labels:    []string{"seraphine-adventofcode-agentic-solve"},
		Assignees: []string{" brotherlogic-automation ", "", "brotherlogic-automation", "octocat"},
	})
	if err != nil {
		t.Fatalf("CreateIssue with Assignees failed: %v", err)
	}
	if id == 0 {
		t.Fatalf("CreateIssue returned id = 0, want non-zero")
	}

	wantAssignees := []string{"brotherlogic-automation", "octocat"}
	iss, err := adapter.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if iss.Title != "Solve 2015 Day 1 Part 1" || iss.State != IssueStateOpen {
		t.Fatalf("GetIssue = %+v, want open issue with expected title", iss)
	}
	if !reflect.DeepEqual(iss.Labels, []string{"seraphine-adventofcode-agentic-solve"}) {
		t.Fatalf("Labels = %v, want [seraphine-adventofcode-agentic-solve]", iss.Labels)
	}
	if !reflect.DeepEqual(iss.Assignees, wantAssignees) {
		t.Fatalf("GetIssue Assignees = %v, want %v", iss.Assignees, wantAssignees)
	}

	open, err := adapter.ListOpenIssues(ctx)
	if err != nil {
		t.Fatalf("ListOpenIssues failed: %v", err)
	}
	if len(open) != 1 || !reflect.DeepEqual(open[0].Assignees, wantAssignees) {
		t.Fatalf("ListOpenIssues = %+v, want assignees %v", open, wantAssignees)
	}
}

func TestGithubridgeCreateIssueDedupBackfillsAssignees(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	mock := newMockGithubridgeClient()
	mock.issues[7] = &ghbpb.GithubIssue{
		Id:    7,
		User:  "brotherlogic",
		Repo:  "adventofcode-agentic",
		Title: "Solve 2015 Day 2 Part 1",
		State: ghbpb.IssueState_ISSUE_STATE_OPEN,
	}
	adapter := NewGithubridge(mock, "brotherlogic", "adventofcode-agentic", "aoc-controller")

	// Simulate transient AddAssignee failure when CreateIssue deduplicates against #7.
	mock.addAssigneeErr = status.Error(codes.Unavailable, "transient assignee failure")
	id, err := adapter.CreateIssue(ctx, CreateIssueRequest{
		Title:     "Solve 2015 Day 2 Part 1",
		Body:      "Metadata only",
		Labels:    []string{"seraphine-adventofcode-agentic-solve"},
		Assignees: []string{"brotherlogic-automation"},
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("CreateIssue status code = %v, want Unavailable", status.Code(err))
	}
	if id != 7 {
		t.Fatalf("CreateIssue id = %d, want 7", id)
	}

	// Retry once AddAssignee recovers.
	mock.addAssigneeErr = nil
	id2, err := adapter.CreateIssue(ctx, CreateIssueRequest{
		Title:     "Solve 2015 Day 2 Part 1",
		Body:      "Metadata only",
		Labels:    []string{"seraphine-adventofcode-agentic-solve"},
		Assignees: []string{"brotherlogic-automation"},
	})
	if err != nil {
		t.Fatalf("CreateIssue retry failed: %v", err)
	}
	if id2 != 7 {
		t.Fatalf("CreateIssue retry id = %d, want 7", id2)
	}
	iss, err := adapter.GetIssue(ctx, 7)
	if err != nil {
		t.Fatalf("GetIssue failed: %v", err)
	}
	if !reflect.DeepEqual(iss.Assignees, []string{"brotherlogic-automation"}) {
		t.Fatalf("Assignees = %v, want [brotherlogic-automation]", iss.Assignees)
	}
	if !reflect.DeepEqual(iss.Labels, []string{"seraphine-adventofcode-agentic-solve"}) {
		t.Fatalf("Labels = %v, want [seraphine-adventofcode-agentic-solve]", iss.Labels)
	}
}

func TestGithubridgeAddAssigneeErrorsAndContext(t *testing.T) {
	t.Parallel()
	mock := newMockGithubridgeClient()
	mock.addAssigneeErr = status.Error(codes.Unavailable, "rpc error")
	adapter := NewGithubridge(mock, "brotherlogic", "adventofcode-agentic", "aoc-controller")

	ctxCanceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := adapter.AddAssignee(ctxCanceled, 1, "brotherlogic-automation"); !errors.Is(err, context.Canceled) {
		t.Fatalf("AddAssignee canceled = %v, want context.Canceled", err)
	}

	if err := adapter.AddAssignee(context.Background(), 1, "brotherlogic-automation"); status.Code(err) != codes.Unavailable {
		t.Fatalf("AddAssignee error status = %v, want Unavailable", status.Code(err))
	}
}

func TestGithubridgeCreateIssuePartialAddLabelFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	mock := newMockGithubridgeClient()
	mock.addLabelErr = status.Error(codes.Unavailable, "transient label failure")
	adapter := NewGithubridge(mock, "brotherlogic", "adventofcode-agentic", "aoc-controller")

	id, err := adapter.CreateIssue(ctx, CreateIssueRequest{
		Title:     "Solve 2015 Day 1 Part 1",
		Body:      "Metadata only",
		Labels:    []string{"seraphine-adventofcode-agentic-solve"},
		Assignees: []string{"brotherlogic-automation"},
	})
	if err == nil {
		t.Fatalf("CreateIssue err = nil, want non-nil error")
	}
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("CreateIssue status code = %v, want Unavailable", status.Code(err))
	}
	if id == 0 {
		t.Fatalf("CreateIssue returned id = 0 on partial AddLabel failure, want non-zero")
	}

	// Verify the issue exists and retrying AddLabel succeeds without creating a duplicate.
	mock.addLabelErr = nil
	iss, err := adapter.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue after partial failure failed: %v", err)
	}
	if iss.Title != "Solve 2015 Day 1 Part 1" {
		t.Fatalf("Title = %q, want %q", iss.Title, "Solve 2015 Day 1 Part 1")
	}
	if len(iss.Labels) != 0 {
		t.Fatalf("Labels = %v, want empty before retry", iss.Labels)
	}
	if err := adapter.AddLabel(ctx, id, "seraphine-adventofcode-agentic-solve"); err != nil {
		t.Fatalf("retry AddLabel failed: %v", err)
	}
	iss, err = adapter.GetIssue(ctx, id)
	if err != nil {
		t.Fatalf("GetIssue after retry AddLabel failed: %v", err)
	}
	if !reflect.DeepEqual(iss.Labels, []string{"seraphine-adventofcode-agentic-solve"}) {
		t.Fatalf("Labels after retry = %v, want [seraphine-adventofcode-agentic-solve]", iss.Labels)
	}
}

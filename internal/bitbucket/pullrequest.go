package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// CreatePullRequestInput holds the fields needed to open a pull request.
type CreatePullRequestInput struct {
	Title             string
	Description       string
	SourceBranch      string
	DestinationBranch string
	CloseSourceBranch bool
	Draft             bool
	// Reviewers are account UUIDs.
	Reviewers []string
}

func (c *Client) prPath(owner, slug string) string {
	return c.RepoPath(owner, slug) + "/pullrequests"
}

func (c *Client) prItemPath(owner, slug string, id int) string {
	return fmt.Sprintf("%s/%d", c.prPath(owner, slug), id)
}

// ListPullRequests lists pull requests. Callers pass state and q filters.
func (c *Client) ListPullRequests(ctx context.Context, owner, slug string, q url.Values, limit int) ([]PullRequest, error) {
	if !c.IsCloud() {
		return c.dcListPullRequests(ctx, owner, slug, q, limit)
	}
	return GetAll[PullRequest](ctx, c, c.prPath(owner, slug), q, limit)
}

// GetPullRequest fetches one pull request.
func (c *Client) GetPullRequest(ctx context.Context, owner, slug string, id int) (*PullRequest, error) {
	if !c.IsCloud() {
		return c.dcGetPullRequest(ctx, owner, slug, id)
	}
	var pr PullRequest
	if err := c.Get(ctx, c.prItemPath(owner, slug, id), nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// FindOpenPullRequestForBranch returns the first open pull request whose
// source branch matches branch.
func (c *Client) FindOpenPullRequestForBranch(ctx context.Context, owner, slug, branch string) (*PullRequest, error) {
	q := url.Values{}
	q.Set("state", "OPEN")
	q.Set("q", fmt.Sprintf(`source.branch.name="%s"`, strings.ReplaceAll(branch, `"`, `\"`)))
	prs, err := c.ListPullRequests(ctx, owner, slug, q, 1)
	if err != nil {
		return nil, err
	}
	if len(prs) == 0 {
		return nil, fmt.Errorf("no open pull request found for branch %q", branch)
	}
	return &prs[0], nil
}

// FindOpenPullRequestBetween returns the open pull request from source into
// destination, or nil when there is none.
//
// Bitbucket Cloud does not reject a second POST for a source/destination pair
// that already has an open pull request: it silently updates the existing one
// (title, description, reviewers). Callers that intend to create must check
// first, or they overwrite someone's pull request.
func (c *Client) FindOpenPullRequestBetween(ctx context.Context, owner, slug, source, destination string) (*PullRequest, error) {
	q := url.Values{}
	q.Set("state", "OPEN")
	q.Set("q", fmt.Sprintf(`source.branch.name="%s" AND destination.branch.name="%s"`,
		strings.ReplaceAll(source, `"`, `\"`), strings.ReplaceAll(destination, `"`, `\"`)))
	prs, err := c.ListPullRequests(ctx, owner, slug, q, 1)
	if err != nil {
		return nil, err
	}
	if len(prs) == 0 {
		return nil, nil
	}
	return &prs[0], nil
}

// UpdatePullRequestInput holds the fields changed by UpdatePullRequest. Nil
// pointers leave a field untouched; pointer values (including empty strings
// and slices) are sent explicitly so callers can clear them.
type UpdatePullRequestInput struct {
	Title             *string
	Description       *string
	DestinationBranch *string
	CloseSourceBranch *bool
	Draft             *bool
	Reviewers         *[]string
}

// UpdatePullRequest edits an existing pull request.
func (c *Client) UpdatePullRequest(ctx context.Context, owner, slug string, id int, in UpdatePullRequestInput) (*PullRequest, error) {
	if !c.IsCloud() {
		return c.dcUpdatePullRequest(ctx, owner, slug, id, in)
	}
	body := map[string]any{}
	if in.Title != nil {
		body["title"] = *in.Title
	}
	if in.Description != nil {
		body["description"] = *in.Description
	}
	if in.DestinationBranch != nil {
		body["destination"] = map[string]any{
			"branch": map[string]string{"name": *in.DestinationBranch},
		}
	}
	if in.CloseSourceBranch != nil {
		body["close_source_branch"] = *in.CloseSourceBranch
	}
	if in.Draft != nil {
		body["draft"] = *in.Draft
	}
	if in.Reviewers != nil {
		reviewers := make([]map[string]string, 0, len(*in.Reviewers))
		for _, uuid := range *in.Reviewers {
			reviewers = append(reviewers, map[string]string{"uuid": uuid})
		}
		body["reviewers"] = reviewers
	}
	if len(body) == 0 {
		return c.GetPullRequest(ctx, owner, slug, id)
	}
	var pr PullRequest
	if err := c.Send(ctx, "PUT", c.prItemPath(owner, slug, id), body, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// CreatePullRequest opens a pull request.
func (c *Client) CreatePullRequest(ctx context.Context, owner, slug string, in CreatePullRequestInput) (*PullRequest, error) {
	if !c.IsCloud() {
		return c.dcCreatePullRequest(ctx, owner, slug, in)
	}
	body := map[string]any{
		"title": in.Title,
		"source": map[string]any{
			"branch": map[string]string{"name": in.SourceBranch},
		},
		"destination": map[string]any{
			"branch": map[string]string{"name": in.DestinationBranch},
		},
	}
	if in.Description != "" {
		body["description"] = in.Description
	}
	if in.CloseSourceBranch {
		body["close_source_branch"] = true
	}
	if in.Draft {
		body["draft"] = true
	}
	if len(in.Reviewers) > 0 {
		reviewers := make([]map[string]string, 0, len(in.Reviewers))
		for _, uuid := range in.Reviewers {
			reviewers = append(reviewers, map[string]string{"uuid": uuid})
		}
		body["reviewers"] = reviewers
	}
	var pr PullRequest
	if err := c.Send(ctx, "POST", c.prPath(owner, slug), body, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// MergePullRequest merges a pull request.
func (c *Client) MergePullRequest(ctx context.Context, owner, slug string, id int, strategy, message string, closeSourceBranch bool) (*PullRequest, error) {
	if !c.IsCloud() {
		return c.dcMergePullRequest(ctx, owner, slug, id, strategy, message, closeSourceBranch)
	}
	body := map[string]any{}
	if strategy != "" {
		body["merge_strategy"] = strategy
	}
	if message != "" {
		body["message"] = message
	}
	if closeSourceBranch {
		body["close_source_branch"] = true
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	resp, data, err := c.Do(ctx, "POST", c.prItemPath(owner, slug, id)+"/merge", payload, "application/json", nil)
	if err != nil {
		return nil, err
	}
	if resp != nil && resp.StatusCode == http.StatusAccepted {
		// The destination branch uses a merge queue: the pull request is
		// queued rather than merged immediately.
		return &PullRequest{ID: id, State: "OPEN", Queued: true}, nil
	}
	var pr PullRequest
	if err := decodeJSON(data, &pr); err != nil {
		return nil, err
	}
	if pr.ID == 0 {
		pr.ID = id
	}
	return &pr, nil
}

// DeclinePullRequest declines a pull request. The decline endpoint does not
// accept a reason, so callers that want one should post a comment.
func (c *Client) DeclinePullRequest(ctx context.Context, owner, slug string, id int) (*PullRequest, error) {
	if !c.IsCloud() {
		return c.dcDeclinePullRequest(ctx, owner, slug, id)
	}
	var pr PullRequest
	if err := c.Send(ctx, "POST", c.prItemPath(owner, slug, id)+"/decline", nil, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// SetPullRequestState reopens a pull request.
func (c *Client) SetPullRequestState(ctx context.Context, owner, slug string, id int, state string) (*PullRequest, error) {
	if !c.IsCloud() {
		if strings.EqualFold(state, "OPEN") {
			return c.dcReopenPullRequest(ctx, owner, slug, id)
		}
		return nil, unsupported("pull request state change")
	}
	var pr PullRequest
	body := map[string]string{"state": state}
	if err := c.Send(ctx, "PUT", c.prItemPath(owner, slug, id), body, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// SetReviewAction approves, unapproves, requests changes on, or clears a
// change request for a pull request.
func (c *Client) SetReviewAction(ctx context.Context, owner, slug string, id int, action string, enabled bool) error {
	if !c.IsCloud() {
		return c.dcSetReviewAction(ctx, owner, slug, id, action, enabled)
	}
	method := "POST"
	if !enabled {
		method = "DELETE"
	}
	return c.Send(ctx, method, c.prItemPath(owner, slug, id)+"/"+action, nil, nil)
}

// ListComments lists pull request comments.
func (c *Client) ListComments(ctx context.Context, owner, slug string, id int, limit int) ([]Comment, error) {
	if !c.IsCloud() {
		return c.dcListComments(ctx, owner, slug, id, limit)
	}
	return GetAll[Comment](ctx, c, c.prItemPath(owner, slug, id)+"/comments", nil, limit)
}

// AddComment posts a raw comment on a pull request.
func (c *Client) AddComment(ctx context.Context, owner, slug string, id int, body string) (*Comment, error) {
	return c.AddCommentReply(ctx, owner, slug, id, 0, body)
}

// AddCommentReply posts a comment on a pull request, optionally answering the
// comment with parentID.
func (c *Client) AddCommentReply(ctx context.Context, owner, slug string, id, parentID int, body string) (*Comment, error) {
	if !c.IsCloud() {
		return c.dcAddCommentReply(ctx, owner, slug, id, parentID, body)
	}
	payload := map[string]any{"content": map[string]string{"raw": body}}
	if parentID > 0 {
		payload["parent"] = map[string]any{"id": parentID}
	}
	var comment Comment
	path := c.prItemPath(owner, slug, id) + "/comments"
	if err := c.Send(ctx, "POST", path, payload, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

// GetPullRequestDiff returns the unified diff for a pull request.
func (c *Client) GetPullRequestDiff(ctx context.Context, owner, slug string, id int) ([]byte, error) {
	if !c.IsCloud() {
		var buf bytes.Buffer
		if err := c.dcPRDiffTo(ctx, &buf, owner, slug, id); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	return c.GetRaw(ctx, c.prItemPath(owner, slug, id)+"/diff", nil, "text/plain")
}

// StreamPullRequestDiff streams the unified diff for a pull request to w.
func (c *Client) StreamPullRequestDiff(ctx context.Context, w io.Writer, owner, slug string, id int) error {
	if !c.IsCloud() {
		return c.dcPRDiffTo(ctx, w, owner, slug, id)
	}
	return c.GetRawTo(ctx, c.prItemPath(owner, slug, id)+"/diff", nil, "text/plain", w)
}

// ListPullRequestStatuses lists build statuses for the pull request head.
func (c *Client) ListPullRequestStatuses(ctx context.Context, owner, slug string, id int, limit int) ([]Status, error) {
	if !c.IsCloud() {
		return nil, unsupported("pull request checks")
	}
	return GetAll[Status](ctx, c, c.prItemPath(owner, slug, id)+"/statuses", nil, limit)
}

// ListPullRequestCommits lists commits in a pull request.
func (c *Client) ListPullRequestCommits(ctx context.Context, owner, slug string, id int, limit int) ([]Commit, error) {
	if !c.IsCloud() {
		return c.dcListPRCommits(ctx, owner, slug, id, limit)
	}
	return GetAll[Commit](ctx, c, c.prItemPath(owner, slug, id)+"/commits", nil, limit)
}

// ResolveUserUUID resolves a username, nickname, or UUID to an account UUID.
func (c *Client) ResolveUserUUID(ctx context.Context, user string) (string, error) {
	if strings.HasPrefix(user, "{") && strings.HasSuffix(user, "}") {
		return user, nil
	}
	if user == "@me" || user == "me" {
		me, err := c.GetCurrentUser(ctx)
		if err != nil {
			return "", err
		}
		return me.UUID, nil
	}
	if !c.IsCloud() {
		if user == "@me" || user == "me" {
			return "", fmt.Errorf("@me cannot be resolved on Data Center hosts; pass a username")
		}
		return user, nil
	}
	var account Account
	if err := c.Get(ctx, "/users/"+url.PathEscape(user), nil, &account); err != nil {
		return "", err
	}
	if account.UUID == "" {
		return "", fmt.Errorf("user %q has no UUID", user)
	}
	return account.UUID, nil
}

// UpdatePullRequestComment edits a pull request comment.
func (c *Client) UpdatePullRequestComment(ctx context.Context, owner, slug string, prID, commentID int, body string) (*Comment, error) {
	if !c.IsCloud() {
		return nil, unsupported("pull request comment edit")
	}
	payload := map[string]any{"content": map[string]string{"raw": body}}
	var comment Comment
	path := fmt.Sprintf("%s/comments/%d", c.prItemPath(owner, slug, prID), commentID)
	if err := c.Send(ctx, "PUT", path, payload, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

// DeletePullRequestComment removes a pull request comment.
func (c *Client) DeletePullRequestComment(ctx context.Context, owner, slug string, prID, commentID int) error {
	if !c.IsCloud() {
		return unsupported("pull request comment delete")
	}
	path := fmt.Sprintf("%s/comments/%d", c.prItemPath(owner, slug, prID), commentID)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// SetPullRequestCommentResolved resolves or reopens a comment thread.
func (c *Client) SetPullRequestCommentResolved(ctx context.Context, owner, slug string, prID, commentID int, resolved bool) error {
	if !c.IsCloud() {
		return unsupported("pull request comment resolve")
	}
	method := "POST"
	if !resolved {
		method = "DELETE"
	}
	path := fmt.Sprintf("%s/comments/%d/resolve", c.prItemPath(owner, slug, prID), commentID)
	return c.Send(ctx, method, path, nil, nil)
}

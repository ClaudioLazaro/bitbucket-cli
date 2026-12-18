package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type dcUser struct {
	Name         string `json:"name"`
	EmailAddress string `json:"emailAddress"`
	ID           int64  `json:"id"`
	DisplayName  string `json:"displayName"`
	Active       bool   `json:"active"`
	Slug         string `json:"slug"`
	Type         string `json:"type"`
}

func (u *dcUser) account() *Account {
	if u == nil {
		return nil
	}
	return &Account{
		Type:        u.Type,
		Username:    u.Name,
		Nickname:    u.Slug,
		DisplayName: u.DisplayName,
		Name:        u.DisplayName,
		Slug:        u.Slug,
	}
}

type dcRef struct {
	Branch
	Repository *Repository `json:"repository"`
}

type dcParticipant struct {
	User     *dcUser `json:"user"`
	Role     string  `json:"role"`
	Approved bool    `json:"approved"`
	Status   string  `json:"status"`
}

type dcPullRequest struct {
	ID           int             `json:"id"`
	Version      int             `json:"version"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	State        string          `json:"state"`
	Open         bool            `json:"open"`
	Closed       bool            `json:"closed"`
	Draft        bool            `json:"draft"`
	CreatedDate  int64           `json:"createdDate"`
	UpdatedDate  int64           `json:"updatedDate"`
	FromRef      *dcRef          `json:"fromRef"`
	ToRef        *dcRef          `json:"toRef"`
	Author       *dcUser         `json:"author"`
	Reviewers    []dcParticipant `json:"reviewers"`
	Participants []dcParticipant `json:"participants"`
}

type dcCommit struct {
	ID              string  `json:"id"`
	DisplayID       string  `json:"displayId"`
	Message         string  `json:"message"`
	Author          *dcUser `json:"author"`
	AuthorTimestamp int64   `json:"authorTimestamp"`
}

func (raw *dcCommit) commit() Commit {
	if raw == nil {
		return Commit{}
	}
	return Commit{
		Type:    "commit",
		Hash:    raw.ID,
		Message: raw.Message,
		Author:  raw.Author.account(),
		Date:    dcTime(raw.AuthorTimestamp),
	}
}

type dcActivityComment struct {
	ID          int                 `json:"id"`
	Version     int                 `json:"version"`
	Text        string              `json:"text"`
	Author      *dcUser             `json:"author"`
	CreatedDate int64               `json:"createdDate"`
	UpdatedDate int64               `json:"updatedDate"`
	Parent      *dcActivityComment  `json:"parent"`
	Comments    []dcActivityComment `json:"comments"`
}

type dcActivity struct {
	ID          int                `json:"id"`
	Action      string             `json:"action"`
	CreatedDate int64              `json:"createdDate"`
	User        *dcUser            `json:"user"`
	Comment     *dcActivityComment `json:"comment"`
}

func dcTime(millis int64) time.Time {
	if millis <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(millis).UTC()
}

func (c *Client) dcPRPath(owner, slug string) string {
	return c.RepoPath(owner, slug) + "/pull-requests"
}

func (c *Client) dcPRItemPath(owner, slug string, id int) string {
	return fmt.Sprintf("%s/%d", c.dcPRPath(owner, slug), id)
}

func (c *Client) dcWebBase() string {
	return strings.TrimSuffix(strings.TrimRight(c.BaseURL.String(), "/"), "/rest/api/1.0")
}

func (c *Client) dcPullRequestWebURL(owner, slug string, id int) string {
	return fmt.Sprintf("%s/projects/%s/repos/%s/pull-requests/%d/overview",
		c.dcWebBase(), url.PathEscape(owner), url.PathEscape(slug), id)
}

func (c *Client) dcToPullRequest(raw *dcPullRequest, owner, slug string) *PullRequest {
	if raw == nil {
		return nil
	}
	state := strings.ToUpper(raw.State)
	if state == "" {
		state = "OPEN"
	}
	pr := &PullRequest{
		Type:        "pullrequest",
		ID:          raw.ID,
		Title:       raw.Title,
		Description: TextContent{Raw: raw.Description},
		Summary:     TextContent{Raw: raw.Description},
		State:       state,
		Draft:       raw.Draft,
		CreatedOn:   dcTime(raw.CreatedDate),
		UpdatedOn:   dcTime(raw.UpdatedDate),
		Author:      raw.Author.account(),
	}
	if raw.FromRef != nil {
		branch := raw.FromRef.Branch
		if branch.Name == "" {
			branch.Name = branch.Label()
		}
		pr.Source = &BranchRef{Branch: &branch, Repository: raw.FromRef.Repository}
	}
	if raw.ToRef != nil {
		branch := raw.ToRef.Branch
		if branch.Name == "" {
			branch.Name = branch.Label()
		}
		pr.Destination = &BranchRef{Branch: &branch, Repository: raw.ToRef.Repository}
	}
	for _, reviewer := range raw.Reviewers {
		if account := reviewer.User.account(); account != nil {
			pr.Reviewers = append(pr.Reviewers, account)
		}
	}
	for _, participant := range raw.Participants {
		account := participant.User.account()
		if account == nil {
			continue
		}
		state := participant.Status
		if state == "" && participant.Approved {
			state = "approved"
		}
		pr.Participants = append(pr.Participants, &Participant{
			Type:     "participant",
			User:     account,
			Role:     participant.Role,
			Approved: participant.Approved,
			State:    state,
		})
	}
	pr.Links.HTML.Href = c.dcPullRequestWebURL(owner, slug, raw.ID)
	return pr
}

var dcClausePattern = regexp.MustCompile(`([A-Za-z0-9_.]+)\s*(=|~)\s*"((?:[^"\\]|\\.)*)"`)

type dcPRFilters struct {
	state       string
	source      string
	destination string
	titleOps    []dcStringFilter
	author      string
	reviewer    string
}

type dcStringFilter struct {
	value    string
	contains bool
}

func parseDCFilters(q url.Values) dcPRFilters {
	filters := dcPRFilters{}
	if state := strings.TrimSpace(q.Get("state")); state != "" {
		filters.state = strings.ToUpper(state)
	}
	for _, match := range dcClausePattern.FindAllStringSubmatch(q.Get("q"), -1) {
		field, op, value := match[1], match[2], strings.ReplaceAll(match[3], `\"`, `"`)
		switch field {
		case "source.branch.name":
			filters.source = value
		case "destination.branch.name":
			filters.destination = value
		case "title":
			filters.titleOps = append(filters.titleOps, dcStringFilter{value: value, contains: op == "~"})
		case "author.uuid":
			filters.author = value
		case "reviewers.uuid":
			filters.reviewer = value
		}
	}
	return filters
}

func dcUserMatches(user *dcUser, query string) bool {
	if user == nil || query == "" {
		return false
	}
	query = strings.ToLower(strings.TrimPrefix(query, "@"))
	for _, candidate := range []string{user.Name, user.Slug, user.DisplayName, user.EmailAddress} {
		if strings.ToLower(candidate) == query {
			return true
		}
	}
	return false
}

func (c *Client) dcListPullRequests(ctx context.Context, owner, slug string, q url.Values, limit int) ([]PullRequest, error) {
	filters := parseDCFilters(q)
	query := url.Values{}
	query.Set("direction", "INCOMING")
	if filters.state != "" {
		query.Set("state", filters.state)
	}
	setStart := func(start int) {
		if start > 0 {
			query.Set("start", strconv.Itoa(start))
		} else {
			query.Del("start")
		}
		query.Set("limit", "100")
	}
	results := make([]PullRequest, 0)
	start := 0
	for pageNo := 0; pageNo < maxPages; pageNo++ {
		setStart(start)
		var page Page[dcPullRequest]
		if err := c.Get(ctx, c.dcPRPath(owner, slug), query, &page); err != nil {
			return nil, err
		}
		for i := range page.Values {
			raw := &page.Values[i]
			if !dcMatchesFilters(raw, filters) {
				continue
			}
			results = append(results, *c.dcToPullRequest(raw, owner, slug))
			if limit > 0 && len(results) >= limit {
				return results[:limit], nil
			}
		}
		if page.IsLastPage || page.NextPageStart == nil {
			break
		}
		start = *page.NextPageStart
	}
	return results, nil
}

func dcMatchesFilters(raw *dcPullRequest, filters dcPRFilters) bool {
	pr := &PullRequest{}
	if raw.FromRef != nil {
		branch := raw.FromRef.Branch
		if branch.Name == "" {
			branch.Name = branch.Label()
		}
		pr.Source = &BranchRef{Branch: &branch}
	}
	if raw.ToRef != nil {
		branch := raw.ToRef.Branch
		if branch.Name == "" {
			branch.Name = branch.Label()
		}
		pr.Destination = &BranchRef{Branch: &branch}
	}
	if filters.source != "" && pr.SourceBranch() != filters.source {
		return false
	}
	if filters.destination != "" && pr.DestinationBranch() != filters.destination {
		return false
	}
	for _, titleFilter := range filters.titleOps {
		if titleFilter.contains {
			if !strings.Contains(strings.ToLower(raw.Title), strings.ToLower(titleFilter.value)) {
				return false
			}
		} else if !strings.EqualFold(raw.Title, titleFilter.value) {
			return false
		}
	}
	if filters.author != "" && !dcUserMatches(raw.Author, filters.author) {
		return false
	}
	if filters.reviewer != "" {
		matched := false
		for _, reviewer := range raw.Reviewers {
			if dcUserMatches(reviewer.User, filters.reviewer) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func (c *Client) dcGetPullRequest(ctx context.Context, owner, slug string, id int) (*PullRequest, error) {
	var raw dcPullRequest
	if err := c.Get(ctx, c.dcPRItemPath(owner, slug, id), nil, &raw); err != nil {
		return nil, err
	}
	pr := c.dcToPullRequest(&raw, owner, slug)
	if pr.ID == 0 {
		pr.ID = id
	}
	return pr, nil
}

func (c *Client) dcRawPullRequest(ctx context.Context, owner, slug string, id int) (*dcPullRequest, error) {
	var raw dcPullRequest
	if err := c.Get(ctx, c.dcPRItemPath(owner, slug, id), nil, &raw); err != nil {
		return nil, err
	}
	return &raw, nil
}

func dcRefPayload(owner, slug, branch string) map[string]any {
	return map[string]any{
		"id":         "refs/heads/" + branch,
		"repository": map[string]any{"slug": slug, "project": map[string]string{"key": owner}},
	}
}

func (c *Client) dcCreatePullRequest(ctx context.Context, owner, slug string, in CreatePullRequestInput) (*PullRequest, error) {
	body := map[string]any{
		"title":       in.Title,
		"description": in.Description,
		"fromRef":     dcRefPayload(owner, slug, in.SourceBranch),
		"toRef":       dcRefPayload(owner, slug, in.DestinationBranch),
	}
	if in.Draft {
		body["draft"] = true
	}
	if len(in.Reviewers) > 0 {
		reviewers := make([]map[string]any, 0, len(in.Reviewers))
		for _, reviewer := range in.Reviewers {
			reviewers = append(reviewers, map[string]any{"user": map[string]string{"name": reviewer}})
		}
		body["reviewers"] = reviewers
	}
	var raw dcPullRequest
	if err := c.Send(ctx, "POST", c.dcPRPath(owner, slug), body, &raw); err != nil {
		return nil, err
	}
	return c.dcToPullRequest(&raw, owner, slug), nil
}

func (c *Client) dcUpdatePullRequest(ctx context.Context, owner, slug string, id int, in UpdatePullRequestInput) (*PullRequest, error) {
	raw, err := c.dcRawPullRequest(ctx, owner, slug, id)
	if err != nil {
		return nil, err
	}
	if in.CloseSourceBranch != nil && *in.CloseSourceBranch {
		return nil, fmt.Errorf("closing the source branch is not supported by the Data Center API")
	}
	body := map[string]any{"version": raw.Version}
	if in.Title != nil {
		body["title"] = *in.Title
	}
	if in.Description != nil {
		body["description"] = *in.Description
	}
	if in.DestinationBranch != nil {
		body["toRef"] = dcRefPayload(owner, slug, *in.DestinationBranch)
	}
	if in.Draft != nil {
		body["draft"] = *in.Draft
	}
	if in.Reviewers != nil {
		reviewers := make([]map[string]any, 0, len(*in.Reviewers))
		for _, reviewer := range *in.Reviewers {
			reviewers = append(reviewers, map[string]any{"user": map[string]string{"name": reviewer}})
		}
		body["reviewers"] = reviewers
	}
	var updated dcPullRequest
	if err := c.Send(ctx, "PUT", c.dcPRItemPath(owner, slug, id), body, &updated); err != nil {
		return nil, err
	}
	pr := c.dcToPullRequest(&updated, owner, slug)
	if pr.ID == 0 {
		pr.ID = id
	}
	return pr, nil
}

func dcMergeStrategy(strategy string) string {
	switch strategy {
	case "merge_commit":
		return "no-ff"
	case "squash":
		return "squash"
	case "fast_forward":
		return "ff-only"
	case "squash_fast_forward":
		return "squash-ff-only"
	default:
		return ""
	}
}

func (c *Client) dcMergePullRequest(ctx context.Context, owner, slug string, id int, strategy, message string, closeSourceBranch bool) (*PullRequest, error) {
	if closeSourceBranch {
		return nil, fmt.Errorf("closing the source branch on merge is not supported by the Data Center API")
	}
	raw, err := c.dcRawPullRequest(ctx, owner, slug, id)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if message != "" {
		body["message"] = message
	}
	if strategyID := dcMergeStrategy(strategy); strategyID != "" {
		body["strategyId"] = strategyID
	}
	path := fmt.Sprintf("%s/merge?version=%d", c.dcPRItemPath(owner, slug, id), raw.Version)
	var merged dcPullRequest
	if err := c.Send(ctx, "POST", path, body, &merged); err != nil {
		return nil, err
	}
	if merged.ID == 0 {
		return &PullRequest{ID: id, State: "MERGED"}, nil
	}
	return c.dcToPullRequest(&merged, owner, slug), nil
}

func (c *Client) dcDeclinePullRequest(ctx context.Context, owner, slug string, id int) (*PullRequest, error) {
	raw, err := c.dcRawPullRequest(ctx, owner, slug, id)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("%s/decline?version=%d", c.dcPRItemPath(owner, slug, id), raw.Version)
	var declined dcPullRequest
	if err := c.Send(ctx, "POST", path, nil, &declined); err != nil {
		return nil, err
	}
	if declined.ID == 0 {
		return &PullRequest{ID: id, State: "DECLINED"}, nil
	}
	return c.dcToPullRequest(&declined, owner, slug), nil
}

func (c *Client) dcReopenPullRequest(ctx context.Context, owner, slug string, id int) (*PullRequest, error) {
	raw, err := c.dcRawPullRequest(ctx, owner, slug, id)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("%s/reopen?version=%d", c.dcPRItemPath(owner, slug, id), raw.Version)
	var reopened dcPullRequest
	if err := c.Send(ctx, "POST", path, nil, &reopened); err != nil {
		return nil, err
	}
	if reopened.ID == 0 {
		return &PullRequest{ID: id, State: "OPEN"}, nil
	}
	return c.dcToPullRequest(&reopened, owner, slug), nil
}

func (c *Client) dcSetReviewAction(ctx context.Context, owner, slug string, id int, action string, enabled bool) error {
	if action != "approve" {
		return unsupported("pull request " + action)
	}
	raw, err := c.dcRawPullRequest(ctx, owner, slug, id)
	if err != nil {
		return err
	}
	method := http.MethodPost
	if !enabled {
		method = http.MethodDelete
	}
	path := fmt.Sprintf("%s/approve?version=%d", c.dcPRItemPath(owner, slug, id), raw.Version)
	return c.Send(ctx, method, path, nil, nil)
}

func dcFlattenComment(raw *dcActivityComment, out *[]Comment) {
	if raw == nil {
		return
	}
	comment := Comment{
		Type:      "pullrequest_comment",
		ID:        raw.ID,
		Content:   CommentContent{Raw: raw.Text},
		User:      raw.Author.account(),
		CreatedOn: dcTime(raw.CreatedDate),
		UpdatedOn: dcTime(raw.UpdatedDate),
	}
	if raw.Parent != nil {
		comment.Parent = &Comment{ID: raw.Parent.ID}
	}
	*out = append(*out, comment)
	for i := range raw.Comments {
		dcFlattenComment(&raw.Comments[i], out)
	}
}

func dcCommentToComment(raw *dcActivityComment) *Comment {
	if raw == nil {
		return nil
	}
	comment := &Comment{
		Type:      "pullrequest_comment",
		ID:        raw.ID,
		Content:   CommentContent{Raw: raw.Text},
		User:      raw.Author.account(),
		CreatedOn: dcTime(raw.CreatedDate),
		UpdatedOn: dcTime(raw.UpdatedDate),
	}
	if raw.Parent != nil {
		comment.Parent = &Comment{ID: raw.Parent.ID}
	}
	return comment
}

func (c *Client) dcListComments(ctx context.Context, owner, slug string, id, limit int) ([]Comment, error) {
	activities, err := GetAll[dcActivity](ctx, c, c.dcPRItemPath(owner, slug, id)+"/activities", nil, 0)
	if err != nil {
		return nil, err
	}
	var comments []Comment
	for i := range activities {
		if activities[i].Comment != nil {
			dcFlattenComment(activities[i].Comment, &comments)
		}
	}
	sort.SliceStable(comments, func(i, j int) bool { return comments[i].ID < comments[j].ID })
	if limit > 0 && len(comments) > limit {
		comments = comments[:limit]
	}
	return comments, nil
}

func (c *Client) dcAddCommentReply(ctx context.Context, owner, slug string, id, parentID int, body string) (*Comment, error) {
	payload := map[string]any{"text": body}
	if parentID > 0 {
		payload["parent"] = map[string]any{"id": parentID}
	}
	var raw dcActivityComment
	path := c.dcPRItemPath(owner, slug, id) + "/comments"
	if err := c.Send(ctx, "POST", path, payload, &raw); err != nil {
		return nil, err
	}
	comment := dcCommentToComment(&raw)
	if comment == nil {
		return &Comment{Content: CommentContent{Raw: body}}, nil
	}
	return comment, nil
}

func (c *Client) dcPRDiffTo(ctx context.Context, w interface{ Write([]byte) (int, error) }, owner, slug string, id int) error {
	return c.GetRawTo(ctx, c.dcPRItemPath(owner, slug, id)+"/diff", nil, "text/plain", w)
}

func (c *Client) dcListPRCommits(ctx context.Context, owner, slug string, id, limit int) ([]Commit, error) {
	raws, err := GetAll[dcCommit](ctx, c, c.dcPRItemPath(owner, slug, id)+"/commits", nil, limit)
	if err != nil {
		return nil, err
	}
	commits := make([]Commit, 0, len(raws))
	for i := range raws {
		commits = append(commits, raws[i].commit())
	}
	return commits, nil
}

// dcUpdatePRReviewers is kept for future use when DC exposes reviewer-specific
// endpoints; draft updates go through the PR update payload.
func dcJSON(data any) []byte {
	encoded, _ := json.Marshal(data)
	return encoded
}

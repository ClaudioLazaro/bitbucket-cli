package bitbucket

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BranchType is one branch type in a branching model.
type BranchType struct {
	Kind   string `json:"kind"`
	Prefix string `json:"prefix"`
}

// BranchingModelBranch identifies a development or production branch.
type BranchingModelBranch struct {
	Name          string  `json:"name"`
	UseMainbranch bool    `json:"use_mainbranch"`
	Branch        *Branch `json:"branch,omitempty"`
}

// BranchingModel is the repository or effective branching model.
type BranchingModel struct {
	BranchTypes []BranchType          `json:"branch_types"`
	Development *BranchingModelBranch `json:"development,omitempty"`
	Production  *BranchingModelBranch `json:"production,omitempty"`
	Extra       map[string]any        `json:"-"`
}

// Tag is a repository tag reference.
type Tag struct {
	Type    string    `json:"type"`
	Name    string    `json:"name"`
	Target  *Commit   `json:"target"`
	Message string    `json:"message,omitempty"`
	Date    time.Time `json:"date,omitempty"`
	Tagger  *Account  `json:"tagger,omitempty"`
	Links   Links     `json:"links"`
}

// SourceEntry is a file or directory returned by the source endpoint.
type SourceEntry struct {
	Type       string  `json:"type"`
	Path       string  `json:"path"`
	Size       int64   `json:"size,omitempty"`
	Attributes string  `json:"attributes,omitempty"`
	Commit     *Commit `json:"commit,omitempty"`
	Links      Links   `json:"links"`
}

// DeploymentEnvironment is a deployment environment.
type DeploymentEnvironment struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// DeploymentStateCompletedStatus is the outcome of a completed deployment.
type DeploymentStateCompletedStatus struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

// DeploymentState is the progress state of a deployment.
type DeploymentState struct {
	Name           string                          `json:"name"`
	URL            string                          `json:"url,omitempty"`
	TriggerURL     string                          `json:"trigger_url,omitempty"`
	Deployer       *Account                        `json:"deployer,omitempty"`
	Status         *DeploymentStateCompletedStatus `json:"status,omitempty"`
	StartDate      *time.Time                      `json:"start_date,omitempty"`
	CompletionDate *time.Time                      `json:"completion_date,omitempty"`
}

// DeploymentRelease is the release associated with a deployment.
type DeploymentRelease struct {
	UUID      string    `json:"uuid"`
	Name      string    `json:"name"`
	URL       string    `json:"url,omitempty"`
	Commit    *Commit   `json:"commit,omitempty"`
	CreatedOn time.Time `json:"created_on"`
}

// Deployment is a Bitbucket deployment.
type Deployment struct {
	UUID        string                 `json:"uuid"`
	State       *DeploymentState       `json:"state,omitempty"`
	Environment *DeploymentEnvironment `json:"environment,omitempty"`
	Release     *DeploymentRelease     `json:"release,omitempty"`
}

// StartDateOrZero returns the deployment start date or the zero time.
func (d *Deployment) StartDateOrZero() time.Time {
	if d == nil || d.State == nil || d.State.StartDate == nil {
		return time.Time{}
	}
	return *d.State.StartDate
}

// DeploymentStatus returns a compact deployment status.
func (d *Deployment) Status() string {
	if d == nil || d.State == nil {
		return ""
	}
	if d.State.Status != nil && d.State.Status.Name != "" {
		return d.State.Status.Name
	}
	return d.State.Name
}

// DeploymentVariable is a deployment environment variable.
type DeploymentVariable struct {
	UUID    string `json:"uuid"`
	Key     string `json:"key"`
	Value   string `json:"value"`
	Secured bool   `json:"secured"`
}

// ReportData is a key-value element displayed with a commit report.
type ReportData struct {
	Type  string `json:"type,omitempty"`
	Title string `json:"title,omitempty"`
	Value any    `json:"value,omitempty"`
}

// Report is a Bitbucket commit report.
type Report struct {
	UUID       string       `json:"uuid"`
	Title      string       `json:"title"`
	Details    string       `json:"details,omitempty"`
	ExternalID string       `json:"external_id,omitempty"`
	Reporter   string       `json:"reporter,omitempty"`
	Link       string       `json:"link,omitempty"`
	LogoURL    string       `json:"logo_url,omitempty"`
	ReportType string       `json:"report_type,omitempty"`
	Result     string       `json:"result,omitempty"`
	Data       []ReportData `json:"data,omitempty"`
	CreatedOn  time.Time    `json:"created_on,omitempty"`
	UpdatedOn  time.Time    `json:"updated_on,omitempty"`
}

// ReportInput holds fields for creating or updating a commit report.
type ReportInput struct {
	Title      string
	Details    string
	ExternalID string
	Reporter   string
	Link       string
	LogoURL    string
	ReportType string
	Result     string
	Data       []ReportData
}

// ReportAnnotation is an annotation attached to a report.
type ReportAnnotation struct {
	UUID           string    `json:"uuid"`
	ExternalID     string    `json:"external_id,omitempty"`
	AnnotationType string    `json:"annotation_type,omitempty"`
	Path           string    `json:"path,omitempty"`
	Line           int       `json:"line,omitempty"`
	Summary        string    `json:"summary,omitempty"`
	Details        string    `json:"details,omitempty"`
	Result         string    `json:"result,omitempty"`
	Severity       string    `json:"severity,omitempty"`
	Link           string    `json:"link,omitempty"`
	CreatedOn      time.Time `json:"created_on,omitempty"`
	UpdatedOn      time.Time `json:"updated_on,omitempty"`
}

// DefaultReviewer is an effective default reviewer entry.
type DefaultReviewer struct {
	Type         string   `json:"type"`
	ReviewerType string   `json:"reviewer_type"`
	User         *Account `json:"user"`
}

// RepositoryUserPermission is an explicit user permission on a repository.
type RepositoryUserPermission struct {
	Type       string      `json:"type"`
	Permission string      `json:"permission"`
	User       *Account    `json:"user"`
	Repository *Repository `json:"repository,omitempty"`
	Links      Links       `json:"links"`
}

// RepositoryGroupPermission is an explicit group permission on a repository.
type RepositoryGroupPermission struct {
	Type       string      `json:"type"`
	Permission string      `json:"permission"`
	Group      *Group      `json:"group"`
	Repository *Repository `json:"repository,omitempty"`
	Links      Links       `json:"links"`
}

// MergeQueue describes a merge queue configured for a destination branch.
type MergeQueue struct {
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
	State string `json:"state"`
}

// MergeQueueReference points to a merge queue.
type MergeQueueReference struct {
	Type string `json:"type"`
	UUID string `json:"uuid"`
}

// MergeQueuePullRequest is one pull request in a merge queue.
type MergeQueuePullRequest struct {
	Type           string               `json:"type"`
	Status         string               `json:"status"`
	Rank           int                  `json:"rank"`
	QueuedOn       time.Time            `json:"queued_on"`
	LastActivityOn time.Time            `json:"last_activity_on"`
	MergeQueue     *MergeQueueReference `json:"merge_queue,omitempty"`
	Pipeline       *Pipeline            `json:"pipeline,omitempty"`
	PullRequest    *PullRequest         `json:"pullrequest,omitempty"`
}

// PipelineSchedule is a Pipelines schedule.
type PipelineSchedule struct {
	UUID        string          `json:"uuid"`
	Enabled     bool            `json:"enabled"`
	Target      *PipelineTarget `json:"target,omitempty"`
	CronPattern string          `json:"cron_pattern"`
	CreatedOn   time.Time       `json:"created_on"`
	UpdatedOn   time.Time       `json:"updated_on"`
}

func escapeRepoPath(path string) string {
	trimmed := strings.TrimPrefix(strings.TrimSpace(path), "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func (c *Client) sourcePath(owner, slug, ref, path string) string {
	base := c.RepoPath(owner, slug) + "/src/" + url.PathEscape(ref)
	if escaped := escapeRepoPath(path); escaped != "" {
		return base + "/" + escaped
	}
	return base + "/"
}

type dcBrowsePath struct {
	ToString string `json:"toString"`
	Name     string `json:"name"`
}

type dcBrowseEntry struct {
	Path dcBrowsePath `json:"path"`
	Type string       `json:"type"`
	Size int64        `json:"size"`
}

type dcBrowsePage struct {
	Children struct {
		Values        []dcBrowseEntry `json:"values"`
		IsLastPage    bool            `json:"isLastPage"`
		NextPageStart *int            `json:"nextPageStart"`
	} `json:"children"`
}

func (c *Client) dcBrowsePath(owner, slug, path string) string {
	base := c.RepoPath(owner, slug) + "/browse"
	if escaped := escapeRepoPath(path); escaped != "" {
		return base + "/" + escaped
	}
	return base
}

// ListSource lists a directory (or the repository root) at ref.
func (c *Client) ListSource(ctx context.Context, owner, slug, ref, path string, limit int) ([]SourceEntry, error) {
	if strings.TrimSpace(ref) == "" {
		return nil, fmt.Errorf("revision is required")
	}
	if !c.IsCloud() {
		var entries []SourceEntry
		start := 0
		for pageNo := 0; pageNo < maxPages; pageNo++ {
			q := url.Values{"at": []string{ref}, "limit": []string{"100"}}
			if start > 0 {
				q.Set("start", strconv.Itoa(start))
			}
			var page dcBrowsePage
			if err := c.Get(ctx, c.dcBrowsePath(owner, slug, path), q, &page); err != nil {
				return nil, err
			}
			for _, raw := range page.Children.Values {
				entryPath := raw.Path.ToString
				if entryPath == "" {
					entryPath = raw.Path.Name
				}
				kind := "commit_file"
				if strings.EqualFold(raw.Type, "DIRECTORY") {
					kind = "commit_directory"
				}
				entries = append(entries, SourceEntry{Type: kind, Path: entryPath, Size: raw.Size})
				if limit > 0 && len(entries) >= limit {
					return entries[:limit], nil
				}
			}
			if page.Children.IsLastPage || page.Children.NextPageStart == nil {
				break
			}
			start = *page.Children.NextPageStart
		}
		return entries, nil
	}
	return GetAll[SourceEntry](ctx, c, c.sourcePath(owner, slug, ref, path), nil, limit)
}

// StreamSourceFile streams the raw contents of a file at ref to w.
func (c *Client) StreamSourceFile(ctx context.Context, w interface{ Write([]byte) (int, error) }, owner, slug, ref, path string) error {
	if strings.TrimSpace(ref) == "" || strings.TrimSpace(path) == "" {
		return fmt.Errorf("revision and path are required")
	}
	if !c.IsCloud() {
		rawPath := c.RepoPath(owner, slug) + "/raw/" + escapeRepoPath(path)
		return c.GetRawTo(ctx, rawPath, url.Values{"at": []string{ref}}, "*/*", w)
	}
	return c.GetRawTo(ctx, c.sourcePath(owner, slug, ref, path), nil, "*/*", w)
}

func (c *Client) sourceComparePath(owner, slug, spec string, patch bool) string {
	kind := "diff"
	if patch {
		kind = "patch"
	}
	return c.RepoPath(owner, slug) + "/" + kind + "/" + url.PathEscape(spec)
}

// StreamSourceDiff streams the diff (or patch) for a revision spec to w.
func (c *Client) StreamSourceDiff(ctx context.Context, w interface{ Write([]byte) (int, error) }, owner, slug, spec string, patch bool) error {
	if strings.TrimSpace(spec) == "" {
		return fmt.Errorf("revision spec is required (for example main..feature)")
	}
	if !c.IsCloud() {
		since, until, ok := strings.Cut(spec, "..")
		if !ok || strings.TrimSpace(since) == "" || strings.TrimSpace(until) == "" {
			return fmt.Errorf("Data Center source diff requires SPEC as OLD..NEW, for example main..feature: %q", spec)
		}
		kind := "diff"
		if patch {
			kind = "patch"
		}
		q := url.Values{"since": []string{since}, "until": []string{until}}
		return c.GetRawTo(ctx, c.RepoPath(owner, slug)+"/"+kind, q, "text/plain", w)
	}
	return c.GetRawTo(ctx, c.sourceComparePath(owner, slug, spec, patch), nil, "text/plain", w)
}

// ListTags lists repository tags.
func (c *Client) ListTags(ctx context.Context, owner, slug string, limit int) ([]Tag, error) {
	if !c.IsCloud() {
		return nil, unsupported("tag list")
	}
	return GetAll[Tag](ctx, c, c.RepoPath(owner, slug)+"/refs/tags", nil, limit)
}

// GetTag fetches one tag by name.
func (c *Client) GetTag(ctx context.Context, owner, slug, name string) (*Tag, error) {
	if !c.IsCloud() {
		return nil, unsupported("tag view")
	}
	var tag Tag
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/refs/tags/"+url.PathEscape(name), nil, &tag); err != nil {
		return nil, err
	}
	return &tag, nil
}

// CreateTag creates a tag pointing at targetHash.
func (c *Client) CreateTag(ctx context.Context, owner, slug, name, targetHash, message string) (*Tag, error) {
	if !c.IsCloud() {
		return nil, unsupported("tag create")
	}
	if strings.TrimSpace(name) == "" || strings.TrimSpace(targetHash) == "" {
		return nil, fmt.Errorf("tag name and target hash are required")
	}
	body := map[string]any{
		"name":   name,
		"target": map[string]string{"hash": targetHash},
	}
	if message != "" {
		body["message"] = message
	}
	var tag Tag
	if err := c.Send(ctx, "POST", c.RepoPath(owner, slug)+"/refs/tags", body, &tag); err != nil {
		return nil, err
	}
	return &tag, nil
}

// DeleteTag deletes a tag by name.
func (c *Client) DeleteTag(ctx context.Context, owner, slug, name string) error {
	if !c.IsCloud() {
		return unsupported("tag delete")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/refs/tags/"+url.PathEscape(name), nil, nil)
}

// ListCommits lists commits reachable from ref (or the default branch).
func (c *Client) ListCommits(ctx context.Context, owner, slug, ref string, limit int) ([]Commit, error) {
	if !c.IsCloud() {
		q := url.Values{}
		if strings.TrimSpace(ref) != "" {
			q.Set("until", ref)
		}
		raws, err := GetAll[dcCommit](ctx, c, c.RepoPath(owner, slug)+"/commits", q, limit)
		if err != nil {
			return nil, err
		}
		commits := make([]Commit, 0, len(raws))
		for i := range raws {
			commits = append(commits, raws[i].commit())
		}
		return commits, nil
	}
	path := c.RepoPath(owner, slug) + "/commits"
	if strings.TrimSpace(ref) != "" {
		path += "/" + url.PathEscape(ref)
	}
	return GetAll[Commit](ctx, c, path, nil, limit)
}

// GetCommit fetches one commit by hash or revision.
func (c *Client) GetCommit(ctx context.Context, owner, slug, revision string) (*Commit, error) {
	if !c.IsCloud() {
		var raw dcCommit
		if err := c.Get(ctx, c.RepoPath(owner, slug)+"/commits/"+url.PathEscape(revision), nil, &raw); err != nil {
			return nil, err
		}
		commit := raw.commit()
		return &commit, nil
	}
	var commit Commit
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/commit/"+url.PathEscape(revision), nil, &commit); err != nil {
		return nil, err
	}
	return &commit, nil
}

// ListCommitComments lists comments on a commit.
func (c *Client) ListCommitComments(ctx context.Context, owner, slug, commit string, limit int) ([]Comment, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit comments")
	}
	return GetAll[Comment](ctx, c, c.RepoPath(owner, slug)+"/commit/"+url.PathEscape(commit)+"/comments", nil, limit)
}

// AddCommitComment posts a comment on a commit.
func (c *Client) AddCommitComment(ctx context.Context, owner, slug, commit, body string) (*Comment, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit comments")
	}
	payload := map[string]any{"content": map[string]string{"raw": body}}
	var comment Comment
	if err := c.Send(ctx, "POST", c.RepoPath(owner, slug)+"/commit/"+url.PathEscape(commit)+"/comments", payload, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

// UpdateCommitComment edits a commit comment.
func (c *Client) UpdateCommitComment(ctx context.Context, owner, slug, commit string, id int, body string) (*Comment, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit comments")
	}
	payload := map[string]any{"content": map[string]string{"raw": body}}
	var comment Comment
	path := fmt.Sprintf("%s/commit/%s/comments/%d", c.RepoPath(owner, slug), url.PathEscape(commit), id)
	if err := c.Send(ctx, "PUT", path, payload, &comment); err != nil {
		return nil, err
	}
	return &comment, nil
}

// DeleteCommitComment deletes a commit comment.
func (c *Client) DeleteCommitComment(ctx context.Context, owner, slug, commit string, id int) error {
	if !c.IsCloud() {
		return unsupported("commit comments")
	}
	path := fmt.Sprintf("%s/commit/%s/comments/%d", c.RepoPath(owner, slug), url.PathEscape(commit), id)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// ListReports lists commit reports.
func (c *Client) ListReports(ctx context.Context, owner, slug, commit string, limit int) ([]Report, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit reports")
	}
	return GetAll[Report](ctx, c, c.RepoPath(owner, slug)+"/commit/"+url.PathEscape(commit)+"/reports", nil, limit)
}

// GetReport fetches a report by external id or uuid.
func (c *Client) GetReport(ctx context.Context, owner, slug, commit, reportID string) (*Report, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit reports")
	}
	var report Report
	path := c.RepoPath(owner, slug) + "/commit/" + url.PathEscape(commit) + "/reports/" + url.PathEscape(reportID)
	if err := c.Get(ctx, path, nil, &report); err != nil {
		return nil, err
	}
	return &report, nil
}

// SetReport creates or updates a commit report.
func (c *Client) SetReport(ctx context.Context, owner, slug, commit, reportID string, in ReportInput) (*Report, error) {
	if !c.IsCloud() {
		return nil, unsupported("commit reports")
	}
	body := map[string]any{}
	if in.Title != "" {
		body["title"] = in.Title
	}
	if in.ReportType != "" {
		body["report_type"] = in.ReportType
	}
	if in.Result != "" {
		body["result"] = in.Result
	}
	if in.Details != "" {
		body["details"] = in.Details
	}
	if in.ExternalID != "" {
		body["external_id"] = in.ExternalID
	}
	if in.Reporter != "" {
		body["reporter"] = in.Reporter
	}
	if in.Link != "" {
		body["link"] = in.Link
	}
	if in.LogoURL != "" {
		body["logo_url"] = in.LogoURL
	}
	if len(in.Data) > 0 {
		body["data"] = in.Data
	}
	var report Report
	path := c.RepoPath(owner, slug) + "/commit/" + url.PathEscape(commit) + "/reports/" + url.PathEscape(reportID)
	if err := c.Send(ctx, "PUT", path, body, &report); err != nil {
		return nil, err
	}
	return &report, nil
}

// DeleteReport deletes a commit report.
func (c *Client) DeleteReport(ctx context.Context, owner, slug, commit, reportID string) error {
	if !c.IsCloud() {
		return unsupported("commit reports")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/commit/"+url.PathEscape(commit)+"/reports/"+url.PathEscape(reportID), nil, nil)
}

// ListAnnotations lists annotations for a report.
func (c *Client) ListAnnotations(ctx context.Context, owner, slug, commit, reportID string, limit int) ([]ReportAnnotation, error) {
	if !c.IsCloud() {
		return nil, unsupported("report annotations")
	}
	path := c.RepoPath(owner, slug) + "/commit/" + url.PathEscape(commit) + "/reports/" + url.PathEscape(reportID) + "/annotations"
	return GetAll[ReportAnnotation](ctx, c, path, nil, limit)
}

// SetAnnotation creates or updates an annotation.
func (c *Client) SetAnnotation(ctx context.Context, owner, slug, commit, reportID, annotationID string, in ReportAnnotation) (*ReportAnnotation, error) {
	if !c.IsCloud() {
		return nil, unsupported("report annotations")
	}
	body := map[string]any{}
	if in.ExternalID != "" {
		body["external_id"] = in.ExternalID
	}
	if in.AnnotationType != "" {
		body["annotation_type"] = in.AnnotationType
	}
	if in.Path != "" {
		body["path"] = in.Path
	}
	if in.Line > 0 {
		body["line"] = in.Line
	}
	if in.Summary != "" {
		body["summary"] = in.Summary
	}
	if in.Details != "" {
		body["details"] = in.Details
	}
	if in.Result != "" {
		body["result"] = in.Result
	}
	if in.Severity != "" {
		body["severity"] = in.Severity
	}
	if in.Link != "" {
		body["link"] = in.Link
	}
	var annotation ReportAnnotation
	path := c.RepoPath(owner, slug) + "/commit/" + url.PathEscape(commit) + "/reports/" + url.PathEscape(reportID) + "/annotations/" + url.PathEscape(annotationID)
	if err := c.Send(ctx, "PUT", path, body, &annotation); err != nil {
		return nil, err
	}
	return &annotation, nil
}

// DeleteAnnotation deletes an annotation.
func (c *Client) DeleteAnnotation(ctx context.Context, owner, slug, commit, reportID, annotationID string) error {
	if !c.IsCloud() {
		return unsupported("report annotations")
	}
	path := c.RepoPath(owner, slug) + "/commit/" + url.PathEscape(commit) + "/reports/" + url.PathEscape(reportID) + "/annotations/" + url.PathEscape(annotationID)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// ListDeployments lists deployments.
func (c *Client) ListDeployments(ctx context.Context, owner, slug string, limit int) ([]Deployment, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployments")
	}
	return GetAll[Deployment](ctx, c, c.RepoPath(owner, slug)+"/deployments", nil, limit)
}

// GetDeployment fetches one deployment.
func (c *Client) GetDeployment(ctx context.Context, owner, slug, uuid string) (*Deployment, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployments")
	}
	var deployment Deployment
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/deployments/"+url.PathEscape(uuid), nil, &deployment); err != nil {
		return nil, err
	}
	return &deployment, nil
}

// ListEnvironments lists deployment environments.
func (c *Client) ListEnvironments(ctx context.Context, owner, slug string, limit int) ([]DeploymentEnvironment, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployment environments")
	}
	return GetAll[DeploymentEnvironment](ctx, c, c.RepoPath(owner, slug)+"/environments", nil, limit)
}

// GetEnvironment fetches one deployment environment.
func (c *Client) GetEnvironment(ctx context.Context, owner, slug, uuid string) (*DeploymentEnvironment, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployment environments")
	}
	var env DeploymentEnvironment
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/environments/"+url.PathEscape(uuid), nil, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

// CreateEnvironment creates a deployment environment.
func (c *Client) CreateEnvironment(ctx context.Context, owner, slug, name string) (*DeploymentEnvironment, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployment environments")
	}
	var env DeploymentEnvironment
	body := map[string]any{"name": name}
	if err := c.Send(ctx, "POST", c.RepoPath(owner, slug)+"/environments", body, &env); err != nil {
		return nil, err
	}
	return &env, nil
}

// DeleteEnvironment deletes a deployment environment.
func (c *Client) DeleteEnvironment(ctx context.Context, owner, slug, uuid string) error {
	if !c.IsCloud() {
		return unsupported("deployment environments")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/environments/"+url.PathEscape(uuid), nil, nil)
}

func (c *Client) environmentVariablesPath(owner, slug, envUUID string) string {
	return c.RepoPath(owner, slug) + "/deployments_config/environments/" + url.PathEscape(envUUID) + "/variables"
}

// ListEnvironmentVariables lists variables for a deployment environment.
func (c *Client) ListEnvironmentVariables(ctx context.Context, owner, slug, envUUID string) ([]DeploymentVariable, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployment variables")
	}
	return GetAll[DeploymentVariable](ctx, c, c.environmentVariablesPath(owner, slug, envUUID), nil, 0)
}

// SetEnvironmentVariable creates or updates a deployment environment variable.
func (c *Client) SetEnvironmentVariable(ctx context.Context, owner, slug, envUUID, key, value string, secured bool) (*DeploymentVariable, error) {
	if !c.IsCloud() {
		return nil, unsupported("deployment variables")
	}
	existing, err := c.ListEnvironmentVariables(ctx, owner, slug, envUUID)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"key": key, "value": value, "secured": secured}
	for _, variable := range existing {
		if variable.Key != key {
			continue
		}
		var updated DeploymentVariable
		path := c.environmentVariablesPath(owner, slug, envUUID) + "/" + url.PathEscape(variable.UUID)
		if err := c.Send(ctx, "PUT", path, body, &updated); err != nil {
			return nil, err
		}
		return &updated, nil
	}
	var created DeploymentVariable
	if err := c.Send(ctx, "POST", c.environmentVariablesPath(owner, slug, envUUID), body, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// DeleteEnvironmentVariable removes a deployment environment variable.
func (c *Client) DeleteEnvironmentVariable(ctx context.Context, owner, slug, envUUID, variableUUID string) error {
	if !c.IsCloud() {
		return unsupported("deployment variables")
	}
	return c.Send(ctx, "DELETE", c.environmentVariablesPath(owner, slug, envUUID)+"/"+url.PathEscape(variableUUID), nil, nil)
}

// GetBranchingModel returns the repository branching model.
func (c *Client) GetBranchingModel(ctx context.Context, owner, slug string, effective bool) (*BranchingModel, error) {
	if !c.IsCloud() {
		return nil, unsupported("branching model")
	}
	path := c.RepoPath(owner, slug) + "/branching-model"
	if effective {
		path = c.RepoPath(owner, slug) + "/effective-branching-model"
	}
	var model BranchingModel
	if err := c.Get(ctx, path, nil, &model); err != nil {
		return nil, err
	}
	return &model, nil
}

// GetBranchingModelSettings returns the repository branching model settings.
func (c *Client) GetBranchingModelSettings(ctx context.Context, owner, slug string) (map[string]any, error) {
	if !c.IsCloud() {
		return nil, unsupported("branching model")
	}
	var settings map[string]any
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/branching-model/settings", nil, &settings); err != nil {
		return nil, err
	}
	return settings, nil
}

// ListDefaultReviewers lists repository default reviewers.
func (c *Client) ListDefaultReviewers(ctx context.Context, owner, slug string, limit int) ([]Account, error) {
	if !c.IsCloud() {
		return nil, unsupported("default reviewers")
	}
	return GetAll[Account](ctx, c, c.RepoPath(owner, slug)+"/default-reviewers", nil, limit)
}

// ListEffectiveDefaultReviewers lists effective default reviewers with types.
func (c *Client) ListEffectiveDefaultReviewers(ctx context.Context, owner, slug string, limit int) ([]DefaultReviewer, error) {
	if !c.IsCloud() {
		return nil, unsupported("default reviewers")
	}
	return GetAll[DefaultReviewer](ctx, c, c.RepoPath(owner, slug)+"/effective-default-reviewers", nil, limit)
}

// AddDefaultReviewer adds a user to the default reviewers.
func (c *Client) AddDefaultReviewer(ctx context.Context, owner, slug, username string) (*Account, error) {
	if !c.IsCloud() {
		return nil, unsupported("default reviewers")
	}
	var account Account
	path := c.RepoPath(owner, slug) + "/default-reviewers/" + url.PathEscape(username)
	if err := c.Send(ctx, "PUT", path, nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// RemoveDefaultReviewer removes a user from the default reviewers.
func (c *Client) RemoveDefaultReviewer(ctx context.Context, owner, slug, username string) error {
	if !c.IsCloud() {
		return unsupported("default reviewers")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/default-reviewers/"+url.PathEscape(username), nil, nil)
}

// ListUserPermissions lists explicit repository user permissions.
func (c *Client) ListUserPermissions(ctx context.Context, owner, slug string, limit int) ([]RepositoryUserPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository permissions")
	}
	return GetAll[RepositoryUserPermission](ctx, c, c.RepoPath(owner, slug)+"/permissions-config/users", nil, limit)
}

// GetUserPermission returns a user's explicit repository permission.
func (c *Client) GetUserPermission(ctx context.Context, owner, slug, userID string) (*RepositoryUserPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository permissions")
	}
	var permission RepositoryUserPermission
	path := c.RepoPath(owner, slug) + "/permissions-config/users/" + url.PathEscape(userID)
	if err := c.Get(ctx, path, nil, &permission); err != nil {
		return nil, err
	}
	return &permission, nil
}

// SetUserPermission sets an explicit user permission.
func (c *Client) SetUserPermission(ctx context.Context, owner, slug, userID, permission string) (*RepositoryUserPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository permissions")
	}
	var result RepositoryUserPermission
	path := c.RepoPath(owner, slug) + "/permissions-config/users/" + url.PathEscape(userID)
	if err := c.Send(ctx, "PUT", path, map[string]string{"permission": permission}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteUserPermission removes an explicit user permission.
func (c *Client) DeleteUserPermission(ctx context.Context, owner, slug, userID string) error {
	if !c.IsCloud() {
		return unsupported("repository permissions")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/permissions-config/users/"+url.PathEscape(userID), nil, nil)
}

// ListGroupPermissions lists explicit repository group permissions.
func (c *Client) ListGroupPermissions(ctx context.Context, owner, slug string, limit int) ([]RepositoryGroupPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository permissions")
	}
	return GetAll[RepositoryGroupPermission](ctx, c, c.RepoPath(owner, slug)+"/permissions-config/groups", nil, limit)
}

// SetGroupPermission sets an explicit group permission.
func (c *Client) SetGroupPermission(ctx context.Context, owner, slug, groupSlug, permission string) (*RepositoryGroupPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository permissions")
	}
	var result RepositoryGroupPermission
	path := c.RepoPath(owner, slug) + "/permissions-config/groups/" + url.PathEscape(groupSlug)
	if err := c.Send(ctx, "PUT", path, map[string]string{"permission": permission}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteGroupPermission removes an explicit group permission.
func (c *Client) DeleteGroupPermission(ctx context.Context, owner, slug, groupSlug string) error {
	if !c.IsCloud() {
		return unsupported("repository permissions")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/permissions-config/groups/"+url.PathEscape(groupSlug), nil, nil)
}

// ListMergeQueues lists merge queues, optionally filtered by target branch.
func (c *Client) ListMergeQueues(ctx context.Context, owner, slug, branch string, limit int) ([]MergeQueue, error) {
	if !c.IsCloud() {
		return nil, unsupported("merge queues")
	}
	q := url.Values{}
	if strings.TrimSpace(branch) != "" {
		q.Set("target_branch", branch)
	}
	return GetAll[MergeQueue](ctx, c, c.RepoPath(owner, slug)+"/merge-queues", q, limit)
}

// GetMergeQueue fetches one merge queue.
func (c *Client) GetMergeQueue(ctx context.Context, owner, slug, uuid string) (*MergeQueue, error) {
	if !c.IsCloud() {
		return nil, unsupported("merge queues")
	}
	var queue MergeQueue
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/merge-queues/"+url.PathEscape(uuid), nil, &queue); err != nil {
		return nil, err
	}
	return &queue, nil
}

// ListMergeQueuePullRequests lists pull requests in a merge queue.
func (c *Client) ListMergeQueuePullRequests(ctx context.Context, owner, slug, queueUUID string, limit int) ([]MergeQueuePullRequest, error) {
	if !c.IsCloud() {
		return nil, unsupported("merge queues")
	}
	path := c.RepoPath(owner, slug) + "/merge-queues/" + url.PathEscape(queueUUID) + "/queue"
	return GetAll[MergeQueuePullRequest](ctx, c, path, nil, limit)
}

// RemoveMergeQueuePullRequest removes a pull request from a merge queue.
func (c *Client) RemoveMergeQueuePullRequest(ctx context.Context, owner, slug, queueUUID string, prID int) error {
	if !c.IsCloud() {
		return unsupported("merge queues")
	}
	path := fmt.Sprintf("%s/merge-queues/%s/queue/%d", c.RepoPath(owner, slug), url.PathEscape(queueUUID), prID)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// ListSchedules lists pipeline schedules.
func (c *Client) ListSchedules(ctx context.Context, owner, slug string, limit int) ([]PipelineSchedule, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline schedules")
	}
	return GetAll[PipelineSchedule](ctx, c, c.RepoPath(owner, slug)+"/pipelines_config/schedules", nil, limit)
}

// CreateSchedule creates a pipeline schedule for a branch pattern.
func (c *Client) CreateSchedule(ctx context.Context, owner, slug, branch, pattern, cron string, enabled bool) (*PipelineSchedule, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline schedules")
	}
	if strings.TrimSpace(branch) == "" || strings.TrimSpace(cron) == "" {
		return nil, fmt.Errorf("branch and cron pattern are required")
	}
	if strings.TrimSpace(pattern) == "" {
		pattern = branch
	}
	body := map[string]any{
		"target": map[string]any{
			"ref_type": "branch",
			"ref_name": branch,
			"selector": map[string]string{"type": "branches", "pattern": pattern},
		},
		"cron_pattern": cron,
		"enabled":      enabled,
	}
	var schedule PipelineSchedule
	if err := c.Send(ctx, "POST", c.RepoPath(owner, slug)+"/pipelines_config/schedules", body, &schedule); err != nil {
		return nil, err
	}
	return &schedule, nil
}

// SetScheduleEnabled enables or disables a pipeline schedule.
func (c *Client) SetScheduleEnabled(ctx context.Context, owner, slug, uuid string, enabled bool) (*PipelineSchedule, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline schedules")
	}
	var schedule PipelineSchedule
	path := c.RepoPath(owner, slug) + "/pipelines_config/schedules/" + url.PathEscape(uuid)
	if err := c.Send(ctx, "PUT", path, map[string]any{"enabled": enabled}, &schedule); err != nil {
		return nil, err
	}
	return &schedule, nil
}

// DeleteSchedule deletes a pipeline schedule.
func (c *Client) DeleteSchedule(ctx context.Context, owner, slug, uuid string) error {
	if !c.IsCloud() {
		return unsupported("pipeline schedules")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/pipelines_config/schedules/"+url.PathEscape(uuid), nil, nil)
}

func (c *Client) workspaceVariablesPath(workspace string) string {
	return "/workspaces/" + url.PathEscape(workspace) + "/pipelines-config/variables"
}

// ListWorkspaceVariables lists workspace-level pipeline variables.
func (c *Client) ListWorkspaceVariables(ctx context.Context, workspace string) ([]Variable, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace variables")
	}
	return GetAll[Variable](ctx, c, c.workspaceVariablesPath(workspace), nil, 0)
}

// SetWorkspaceVariable creates or updates a workspace pipeline variable.
func (c *Client) SetWorkspaceVariable(ctx context.Context, workspace, key, value string, secured bool) (*Variable, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace variables")
	}
	existing, err := c.ListWorkspaceVariables(ctx, workspace)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"key": key, "value": value, "secured": secured}
	for _, variable := range existing {
		if variable.Key != key {
			continue
		}
		var updated Variable
		path := c.workspaceVariablesPath(workspace) + "/" + url.PathEscape(variable.UUID)
		if err := c.Send(ctx, "PUT", path, body, &updated); err != nil {
			return nil, err
		}
		return &updated, nil
	}
	var created Variable
	if err := c.Send(ctx, "POST", c.workspaceVariablesPath(workspace), body, &created); err != nil {
		return nil, err
	}
	return &created, nil
}

// DeleteWorkspaceVariable deletes a workspace pipeline variable by uuid.
func (c *Client) DeleteWorkspaceVariable(ctx context.Context, workspace, uuid string) error {
	if !c.IsCloud() {
		return unsupported("workspace variables")
	}
	return c.Send(ctx, "DELETE", c.workspaceVariablesPath(workspace)+"/"+url.PathEscape(uuid), nil, nil)
}

// sortedKeys is a small helper for deterministic map iteration in tests and
// payloads.
func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

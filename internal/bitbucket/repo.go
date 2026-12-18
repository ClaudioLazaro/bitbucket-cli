package bitbucket

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// RepoRef identifies a repository on a Bitbucket host.
type RepoRef struct {
	Host  string
	Owner string
	Slug  string
}

// String returns owner/slug.
func (r RepoRef) String() string { return r.Owner + "/" + r.Slug }

// IsZero reports whether the reference is unset.
func (r RepoRef) IsZero() bool { return r.Owner == "" || r.Slug == "" }

// CreateRepositoryInput is the editable set of repository fields.
type CreateRepositoryInput struct {
	SCM         string
	IsPrivate   bool
	Description string
	ProjectKey  string
}

// GetRepository fetches one repository.
func (c *Client) GetRepository(ctx context.Context, owner, slug string) (*Repository, error) {
	var repo Repository
	if err := c.Get(ctx, c.RepoPath(owner, slug), nil, &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

// ListRepositories lists repositories in a workspace or Data Center project.
// An empty workspace lists everything the credential can see on Data Center.
func (c *Client) ListRepositories(ctx context.Context, workspace string, q url.Values, limit int) ([]Repository, error) {
	var path string
	if c.IsCloud() {
		if workspace == "" {
			return nil, fmt.Errorf("workspace is required")
		}
		path = "/repositories/" + url.PathEscape(workspace)
	} else if workspace != "" {
		path = "/projects/" + url.PathEscape(workspace) + "/repos"
	} else {
		path = "/repos"
	}
	return GetAll[Repository](ctx, c, path, q, limit)
}

// CreateRepository creates a repository. On Cloud, workspace and slug are part
// of the URL. On Data Center, slug becomes the repository name in the project.
func (c *Client) CreateRepository(ctx context.Context, workspace, slug string, in CreateRepositoryInput) (*Repository, error) {
	scm := in.SCM
	if scm == "" {
		scm = "git"
	}
	if c.IsCloud() {
		body := map[string]any{
			"scm":        scm,
			"is_private": in.IsPrivate,
		}
		if in.Description != "" {
			body["description"] = in.Description
		}
		if in.ProjectKey != "" {
			body["project"] = map[string]string{"key": in.ProjectKey}
		}
		var repo Repository
		path := fmt.Sprintf("/repositories/%s/%s", url.PathEscape(workspace), url.PathEscape(slug))
		if err := c.Send(ctx, "POST", path, body, &repo); err != nil {
			return nil, err
		}
		return &repo, nil
	}

	body := map[string]any{
		"name":     slug,
		"scmId":    scm,
		"forkable": true,
		"public":   !in.IsPrivate,
	}
	if in.Description != "" {
		body["description"] = in.Description
	}
	var repo Repository
	path := fmt.Sprintf("/projects/%s/repos", url.PathEscape(workspace))
	if err := c.Send(ctx, "POST", path, body, &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

// UpdateRepository updates repository fields.
func (c *Client) UpdateRepository(ctx context.Context, owner, slug string, body map[string]any) (*Repository, error) {
	var repo Repository
	if err := c.Send(ctx, "PUT", c.RepoPath(owner, slug), body, &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

// DeleteRepository deletes a repository.
func (c *Client) DeleteRepository(ctx context.Context, owner, slug string) error {
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug), nil, nil)
}

// ForkRepository forks a Cloud repository.
func (c *Client) ForkRepository(ctx context.Context, owner, slug, workspace, name string) (*Repository, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository fork")
	}
	body := map[string]any{}
	if name != "" {
		body["name"] = name
	}
	if workspace != "" {
		body["workspace"] = map[string]string{"slug": workspace}
	}
	var repo Repository
	if err := c.Send(ctx, "POST", c.RepoPath(owner, slug)+"/forks", body, &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

// ListBranches lists branches in a repository.
func (c *Client) ListBranches(ctx context.Context, owner, slug string, limit int) ([]Branch, error) {
	path := c.RepoPath(owner, slug) + "/refs/branches"
	if !c.IsCloud() {
		path = c.RepoPath(owner, slug) + "/branches"
	}
	return GetAll[Branch](ctx, c, path, nil, limit)
}

// ListProjects lists projects in a workspace (Cloud) or accessible projects
// (Data Center).
func (c *Client) ListProjects(ctx context.Context, workspace string, limit int) ([]Project, error) {
	var path string
	if c.IsCloud() {
		if workspace == "" {
			return nil, fmt.Errorf("workspace is required")
		}
		path = "/workspaces/" + url.PathEscape(workspace) + "/projects"
	} else {
		path = "/projects"
	}
	return GetAll[Project](ctx, c, path, nil, limit)
}

// GetCurrentUser returns the authenticated identity.
func (c *Client) GetCurrentUser(ctx context.Context) (*Account, error) {
	if !c.IsCloud() {
		return nil, unsupported("current user lookup")
	}
	var user Account
	if err := c.Get(ctx, "/user", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// RepositoryFromInput parses "owner/slug" or "host/owner/slug".
func RepositoryFromInput(input, defaultHost string) (owner, slug, host string, err error) {
	input = strings.Trim(strings.TrimSpace(input), "/")
	if input == "" {
		return "", "", "", fmt.Errorf("empty repository")
	}
	parts := strings.Split(input, "/")
	switch len(parts) {
	case 2:
		return parts[0], parts[1], defaultHost, nil
	case 3:
		return parts[1], parts[2], strings.ToLower(parts[0]), nil
	default:
		return "", "", "", fmt.Errorf("invalid repository %q: expected OWNER/REPO", input)
	}
}

// GetBranch fetches one branch by name.
func (c *Client) GetBranch(ctx context.Context, owner, slug, name string) (*Branch, error) {
	if !c.IsCloud() {
		query := url.Values{"filterText": []string{name}, "details": []string{"true"}, "limit": []string{"100"}}
		var page Page[Branch]
		if err := c.Get(ctx, c.RepoPath(owner, slug)+"/branches", query, &page); err != nil {
			return nil, err
		}
		for i := range page.Values {
			branch := &page.Values[i]
			if strings.EqualFold(branch.Label(), name) || strings.EqualFold(branch.ID, "refs/heads/"+name) {
				if branch.Name == "" {
					branch.Name = branch.Label()
				}
				return branch, nil
			}
		}
		return nil, fmt.Errorf("branch %q not found", name)
	}
	var branch Branch
	path := c.RepoPath(owner, slug) + "/refs/branches/" + url.PathEscape(name)
	if err := c.Get(ctx, path, nil, &branch); err != nil {
		return nil, err
	}
	return &branch, nil
}

func (c *Client) dcBranchUtilsPath(owner, slug string) string {
	return c.dcWebBase() + "/rest/branch-utils/1.0" + c.RepoPath(owner, slug) + "/branches"
}

// CreateBranch creates a branch pointing at target (a commit hash or ref).
func (c *Client) CreateBranch(ctx context.Context, owner, slug, name, target string) (*Branch, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("branch name is required")
	}
	if strings.TrimSpace(target) == "" {
		return nil, fmt.Errorf("branch target commit is required")
	}
	if !c.IsCloud() {
		body := map[string]any{"name": name, "startPoint": target}
		var branch Branch
		if err := c.Send(ctx, "POST", c.dcBranchUtilsPath(owner, slug), body, &branch); err != nil {
			return nil, err
		}
		if branch.Name == "" {
			branch.Name = branch.Label()
		}
		return &branch, nil
	}
	body := map[string]any{
		"name":   name,
		"target": map[string]string{"hash": target},
	}
	var branch Branch
	path := c.RepoPath(owner, slug) + "/refs/branches"
	if err := c.Send(ctx, "POST", path, body, &branch); err != nil {
		return nil, err
	}
	return &branch, nil
}

// DeleteBranch deletes a branch by name.
func (c *Client) DeleteBranch(ctx context.Context, owner, slug, name string) error {
	if !c.IsCloud() {
		body := map[string]any{"name": name, "dryRun": false}
		return c.Send(ctx, "DELETE", c.dcBranchUtilsPath(owner, slug), body, nil)
	}
	path := c.RepoPath(owner, slug) + "/refs/branches/" + url.PathEscape(name)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// DefaultBranch returns the repository's default branch name.
func (c *Client) DefaultBranch(ctx context.Context, owner, slug string) (string, error) {
	if c.IsCloud() {
		repository, err := c.GetRepository(ctx, owner, slug)
		if err != nil {
			return "", err
		}
		if repository.MainBranch != nil {
			if name := repository.MainBranch.Label(); name != "" {
				return name, nil
			}
		}
		return "", fmt.Errorf("repository %s/%s has no default branch", owner, slug)
	}
	var branch Branch
	if err := c.Get(ctx, c.RepoPath(owner, slug)+"/branches/default", nil, &branch); err != nil {
		return "", err
	}
	name := branch.Label()
	if name == "" {
		name = branch.DisplayID
	}
	if name == "" {
		return "", fmt.Errorf("default branch response has no name")
	}
	return name, nil
}

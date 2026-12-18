package bitbucket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// PipelineCache is metadata for a Pipelines cache.
type PipelineCache struct {
	UUID          string    `json:"uuid"`
	PipelineUUID  string    `json:"pipeline_uuid"`
	StepUUID      string    `json:"step_uuid"`
	Name          string    `json:"name"`
	KeyHash       string    `json:"key_hash"`
	Path          string    `json:"path"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedOn     time.Time `json:"created_on"`
}

// PipelineRunnerVersion is the runner agent version.
type PipelineRunnerVersion struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

// PipelineRunnerState is the current runner state.
type PipelineRunnerState struct {
	Status    string                 `json:"status"`
	Version   *PipelineRunnerVersion `json:"version,omitempty"`
	UpdatedOn time.Time              `json:"updated_on,omitempty"`
	Cordoned  bool                   `json:"cordoned,omitempty"`
}

// PipelineRunnerOAuthClient is the OAuth client for a runner.
type PipelineRunnerOAuthClient struct {
	ID            string `json:"id,omitempty"`
	Secret        string `json:"secret,omitempty"`
	TokenEndpoint string `json:"token_endpoint,omitempty"`
	Audience      string `json:"audience,omitempty"`
}

// PipelineRunner is a self-hosted Pipelines runner.
type PipelineRunner struct {
	UUID        string                     `json:"uuid"`
	Name        string                     `json:"name"`
	Labels      []string                   `json:"labels,omitempty"`
	State       *PipelineRunnerState       `json:"state,omitempty"`
	CreatedOn   time.Time                  `json:"created_on,omitempty"`
	UpdatedOn   time.Time                  `json:"updated_on,omitempty"`
	OAuthClient *PipelineRunnerOAuthClient `json:"oauth_client,omitempty"`
}

// PipelineSSHKeyPair is the Pipelines SSH key pair.
type PipelineSSHKeyPair struct {
	PrivateKey string `json:"private_key,omitempty"`
	PublicKey  string `json:"public_key,omitempty"`
}

// PipelineSSHPublicKey is a known host public key.
type PipelineSSHPublicKey struct {
	KeyType           string `json:"key_type,omitempty"`
	Key               string `json:"key,omitempty"`
	MD5Fingerprint    string `json:"md5_fingerprint,omitempty"`
	SHA256Fingerprint string `json:"sha256_fingerprint,omitempty"`
}

// PipelineKnownHost is a Pipelines known host.
type PipelineKnownHost struct {
	UUID      string                `json:"uuid"`
	Hostname  string                `json:"hostname"`
	PublicKey *PipelineSSHPublicKey `json:"public_key,omitempty"`
}

// ProjectUserPermission is an explicit project user permission.
type ProjectUserPermission struct {
	Type       string   `json:"type"`
	Permission string   `json:"permission"`
	User       *Account `json:"user"`
	Project    *Project `json:"project,omitempty"`
	Links      Links    `json:"links"`
}

// ProjectGroupPermission is an explicit project group permission.
type ProjectGroupPermission struct {
	Type       string   `json:"type"`
	Permission string   `json:"permission"`
	Group      *Group   `json:"group"`
	Project    *Project `json:"project,omitempty"`
	Links      Links    `json:"links"`
}

// CreateProjectInput holds fields for creating a project.
type CreateProjectInput struct {
	Key         string
	Name        string
	Description string
	IsPrivate   bool
}

// ListCaches lists Pipelines caches for a repository.
func (c *Client) ListCaches(ctx context.Context, owner, slug string, limit int) ([]PipelineCache, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline caches")
	}
	return GetAll[PipelineCache](ctx, c, c.RepoPath(owner, slug)+"/pipelines-config/caches", nil, limit)
}

// DeleteCacheByName deletes caches matching name.
func (c *Client) DeleteCacheByName(ctx context.Context, owner, slug, name string) error {
	if !c.IsCloud() {
		return unsupported("pipeline caches")
	}
	path := c.RepoPath(owner, slug) + "/pipelines-config/caches?name=" + url.QueryEscape(name)
	return c.Send(ctx, "DELETE", path, nil, nil)
}

// DeleteCache deletes a cache by UUID.
func (c *Client) DeleteCache(ctx context.Context, owner, slug, uuid string) error {
	if !c.IsCloud() {
		return unsupported("pipeline caches")
	}
	return c.Send(ctx, "DELETE", c.RepoPath(owner, slug)+"/pipelines-config/caches/"+url.PathEscape(uuid), nil, nil)
}

func (c *Client) runnerPath(owner, slug string, workspaceScope bool) string {
	if workspaceScope {
		return "/workspaces/" + url.PathEscape(owner) + "/pipelines-config/runners"
	}
	return c.RepoPath(owner, slug) + "/pipelines-config/runners"
}

// ListRunners lists runners for a repository or workspace.
func (c *Client) ListRunners(ctx context.Context, owner, slug string, workspaceScope bool, limit int) ([]PipelineRunner, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline runners")
	}
	return GetAll[PipelineRunner](ctx, c, c.runnerPath(owner, slug, workspaceScope), nil, limit)
}

// GetRunner fetches one runner.
func (c *Client) GetRunner(ctx context.Context, owner, slug, uuid string, workspaceScope bool) (*PipelineRunner, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline runners")
	}
	var runner PipelineRunner
	if err := c.Get(ctx, c.runnerPath(owner, slug, workspaceScope)+"/"+url.PathEscape(uuid), nil, &runner); err != nil {
		return nil, err
	}
	return &runner, nil
}

// CreateRunner creates a runner and returns its registration/oauth data.
func (c *Client) CreateRunner(ctx context.Context, owner, slug, name, uuid string, labels []string, workspaceScope bool) (*PipelineRunner, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline runners")
	}
	body := map[string]any{"name": name}
	if len(labels) > 0 {
		body["labels"] = labels
	}
	if strings.TrimSpace(uuid) != "" {
		body["uuid"] = uuid
	}
	var runner PipelineRunner
	if err := c.Send(ctx, "POST", c.runnerPath(owner, slug, workspaceScope), body, &runner); err != nil {
		return nil, err
	}
	return &runner, nil
}

// UpdateRunner updates a runner's name or labels.
func (c *Client) UpdateRunner(ctx context.Context, owner, slug, uuid, name string, labels []string, workspaceScope bool) (*PipelineRunner, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline runners")
	}
	body := map[string]any{}
	if name != "" {
		body["name"] = name
	}
	if labels != nil {
		body["labels"] = labels
	}
	if len(body) == 0 {
		return c.GetRunner(ctx, owner, slug, uuid, workspaceScope)
	}
	var runner PipelineRunner
	path := c.runnerPath(owner, slug, workspaceScope) + "/" + url.PathEscape(uuid)
	if err := c.Send(ctx, "PUT", path, body, &runner); err != nil {
		return nil, err
	}
	return &runner, nil
}

// DeleteRunner deletes a runner.
func (c *Client) DeleteRunner(ctx context.Context, owner, slug, uuid string, workspaceScope bool) error {
	if !c.IsCloud() {
		return unsupported("pipeline runners")
	}
	return c.Send(ctx, "DELETE", c.runnerPath(owner, slug, workspaceScope)+"/"+url.PathEscape(uuid), nil, nil)
}

func (c *Client) sshKeyPairPath(owner, slug string) string {
	return c.RepoPath(owner, slug) + "/pipelines_config/ssh/key_pair"
}

func (c *Client) knownHostsPath(owner, slug string) string {
	return c.RepoPath(owner, slug) + "/pipelines_config/ssh/known_hosts"
}

// GetSSHKeyPair fetches the Pipelines SSH key pair (public key only).
func (c *Client) GetSSHKeyPair(ctx context.Context, owner, slug string) (*PipelineSSHKeyPair, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline ssh keys")
	}
	var pair PipelineSSHKeyPair
	if err := c.Get(ctx, c.sshKeyPairPath(owner, slug), nil, &pair); err != nil {
		return nil, err
	}
	return &pair, nil
}

// SetSSHKeyPair sets the Pipelines SSH key pair.
func (c *Client) SetSSHKeyPair(ctx context.Context, owner, slug, privateKey, publicKey string) (*PipelineSSHKeyPair, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline ssh keys")
	}
	body := map[string]string{}
	if privateKey != "" {
		body["private_key"] = privateKey
	}
	if publicKey != "" {
		body["public_key"] = publicKey
	}
	var pair PipelineSSHKeyPair
	if err := c.Send(ctx, "PUT", c.sshKeyPairPath(owner, slug), body, &pair); err != nil {
		return nil, err
	}
	return &pair, nil
}

// DeleteSSHKeyPair deletes the Pipelines SSH key pair.
func (c *Client) DeleteSSHKeyPair(ctx context.Context, owner, slug string) error {
	if !c.IsCloud() {
		return unsupported("pipeline ssh keys")
	}
	return c.Send(ctx, "DELETE", c.sshKeyPairPath(owner, slug), nil, nil)
}

// ListKnownHosts lists Pipelines known hosts.
func (c *Client) ListKnownHosts(ctx context.Context, owner, slug string, limit int) ([]PipelineKnownHost, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline known hosts")
	}
	return GetAll[PipelineKnownHost](ctx, c, c.knownHostsPath(owner, slug), nil, limit)
}

// GetKnownHost fetches one known host.
func (c *Client) GetKnownHost(ctx context.Context, owner, slug, uuid string) (*PipelineKnownHost, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline known hosts")
	}
	var host PipelineKnownHost
	if err := c.Get(ctx, c.knownHostsPath(owner, slug)+"/"+url.PathEscape(uuid), nil, &host); err != nil {
		return nil, err
	}
	return &host, nil
}

// CreateKnownHost adds a known host.
func (c *Client) CreateKnownHost(ctx context.Context, owner, slug, hostname, keyType, key string) (*PipelineKnownHost, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline known hosts")
	}
	body := map[string]any{
		"hostname":   hostname,
		"public_key": map[string]string{"key_type": keyType, "key": key},
	}
	var host PipelineKnownHost
	if err := c.Send(ctx, "POST", c.knownHostsPath(owner, slug), body, &host); err != nil {
		return nil, err
	}
	return &host, nil
}

// UpdateKnownHost updates a known host.
func (c *Client) UpdateKnownHost(ctx context.Context, owner, slug, uuid, hostname, keyType, key string) (*PipelineKnownHost, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline known hosts")
	}
	body := map[string]any{}
	if hostname != "" {
		body["hostname"] = hostname
	}
	if keyType != "" || key != "" {
		publicKey := map[string]string{}
		if keyType != "" {
			publicKey["key_type"] = keyType
		}
		if key != "" {
			publicKey["key"] = key
		}
		body["public_key"] = publicKey
	}
	var host PipelineKnownHost
	if err := c.Send(ctx, "PUT", c.knownHostsPath(owner, slug)+"/"+url.PathEscape(uuid), body, &host); err != nil {
		return nil, err
	}
	return &host, nil
}

// DeleteKnownHost removes a known host.
func (c *Client) DeleteKnownHost(ctx context.Context, owner, slug, uuid string) error {
	if !c.IsCloud() {
		return unsupported("pipeline known hosts")
	}
	return c.Send(ctx, "DELETE", c.knownHostsPath(owner, slug)+"/"+url.PathEscape(uuid), nil, nil)
}

func (c *Client) testReportPath(owner, slug, pipelineUUID, stepUUID string) (string, error) {
	pipelineUUID, err := normalizePipelineUUID(pipelineUUID)
	if err != nil {
		return "", err
	}
	return c.pipelinesPath(owner, slug) + "/" + url.PathEscape(pipelineUUID) + "/steps/" + url.PathEscape(stepUUID) + "/test_reports", nil
}

// GetStepTestReportSummary returns the raw JSON test report summary of a step.
func (c *Client) GetStepTestReportSummary(ctx context.Context, owner, slug, pipelineUUID, stepUUID string) (json.RawMessage, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline test reports")
	}
	path, err := c.testReportPath(owner, slug, pipelineUUID, stepUUID)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := c.Get(ctx, path, nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// ListStepTestCases returns the raw JSON list of test cases of a step.
func (c *Client) ListStepTestCases(ctx context.Context, owner, slug, pipelineUUID, stepUUID string) (json.RawMessage, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline test reports")
	}
	path, err := c.testReportPath(owner, slug, pipelineUUID, stepUUID)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := c.Get(ctx, path+"/test_cases", nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// GetTestCaseReasons returns the raw JSON reasons of a test case.
func (c *Client) GetTestCaseReasons(ctx context.Context, owner, slug, pipelineUUID, stepUUID, testCaseUUID string) (json.RawMessage, error) {
	if !c.IsCloud() {
		return nil, unsupported("pipeline test reports")
	}
	path, err := c.testReportPath(owner, slug, pipelineUUID, stepUUID)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := c.Get(ctx, path+"/test_cases/"+url.PathEscape(testCaseUUID)+"/test_case_reasons", nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *Client) workspaceOIDCPath(workspace, suffix string) string {
	return "/workspaces/" + url.PathEscape(workspace) + "/pipelines-config/identity/oidc/" + suffix
}

// GetWorkspaceOIDCConfig returns the workspace OIDC discovery document.
func (c *Client) GetWorkspaceOIDCConfig(ctx context.Context, workspace string) (json.RawMessage, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace OIDC")
	}
	var raw json.RawMessage
	if err := c.Get(ctx, c.workspaceOIDCPath(workspace, ".well-known/openid-configuration"), nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// GetWorkspaceOIDCKeys returns the workspace OIDC JWKS document.
func (c *Client) GetWorkspaceOIDCKeys(ctx context.Context, workspace string) (json.RawMessage, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace OIDC")
	}
	var raw json.RawMessage
	if err := c.Get(ctx, c.workspaceOIDCPath(workspace, "keys.json"), nil, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *Client) projectPath(workspace, key string) string {
	base := "/workspaces/" + url.PathEscape(workspace) + "/projects"
	if key == "" {
		return base
	}
	return base + "/" + url.PathEscape(key)
}

// CreateProject creates a Cloud project.
func (c *Client) CreateProject(ctx context.Context, workspace string, in CreateProjectInput) (*Project, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace projects")
	}
	if strings.TrimSpace(in.Key) == "" || strings.TrimSpace(in.Name) == "" {
		return nil, fmt.Errorf("project key and name are required")
	}
	body := map[string]any{
		"key":        in.Key,
		"name":       in.Name,
		"is_private": in.IsPrivate,
	}
	if in.Description != "" {
		body["description"] = in.Description
	}
	var project Project
	if err := c.Send(ctx, "POST", c.projectPath(workspace, ""), body, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

// GetProject fetches one Cloud project.
func (c *Client) GetProject(ctx context.Context, workspace, key string) (*Project, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace projects")
	}
	var project Project
	if err := c.Get(ctx, c.projectPath(workspace, key), nil, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

// UpdateProject updates a Cloud project.
func (c *Client) UpdateProject(ctx context.Context, workspace, key string, body map[string]any) (*Project, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace projects")
	}
	var project Project
	if err := c.Send(ctx, "PUT", c.projectPath(workspace, key), body, &project); err != nil {
		return nil, err
	}
	return &project, nil
}

// DeleteProject deletes a Cloud project.
func (c *Client) DeleteProject(ctx context.Context, workspace, key string) error {
	if !c.IsCloud() {
		return unsupported("workspace projects")
	}
	return c.Send(ctx, "DELETE", c.projectPath(workspace, key), nil, nil)
}

func (c *Client) projectPermissionsPath(workspace, key, kind string) string {
	return c.projectPath(workspace, key) + "/permissions-config/" + kind
}

// ListProjectUserPermissions lists explicit project user permissions.
func (c *Client) ListProjectUserPermissions(ctx context.Context, workspace, key string, limit int) ([]ProjectUserPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("project permissions")
	}
	return GetAll[ProjectUserPermission](ctx, c, c.projectPermissionsPath(workspace, key, "users"), nil, limit)
}

// SetProjectUserPermission sets an explicit project user permission.
func (c *Client) SetProjectUserPermission(ctx context.Context, workspace, key, userID, permission string) (*ProjectUserPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("project permissions")
	}
	var result ProjectUserPermission
	path := c.projectPermissionsPath(workspace, key, "users") + "/" + url.PathEscape(userID)
	if err := c.Send(ctx, "PUT", path, map[string]string{"permission": permission}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteProjectUserPermission removes an explicit project user permission.
func (c *Client) DeleteProjectUserPermission(ctx context.Context, workspace, key, userID string) error {
	if !c.IsCloud() {
		return unsupported("project permissions")
	}
	return c.Send(ctx, "DELETE", c.projectPermissionsPath(workspace, key, "users")+"/"+url.PathEscape(userID), nil, nil)
}

// ListProjectGroupPermissions lists explicit project group permissions.
func (c *Client) ListProjectGroupPermissions(ctx context.Context, workspace, key string, limit int) ([]ProjectGroupPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("project permissions")
	}
	return GetAll[ProjectGroupPermission](ctx, c, c.projectPermissionsPath(workspace, key, "groups"), nil, limit)
}

// SetProjectGroupPermission sets an explicit project group permission.
func (c *Client) SetProjectGroupPermission(ctx context.Context, workspace, key, groupSlug, permission string) (*ProjectGroupPermission, error) {
	if !c.IsCloud() {
		return nil, unsupported("project permissions")
	}
	var result ProjectGroupPermission
	path := c.projectPermissionsPath(workspace, key, "groups") + "/" + url.PathEscape(groupSlug)
	if err := c.Send(ctx, "PUT", path, map[string]string{"permission": permission}, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteProjectGroupPermission removes an explicit project group permission.
func (c *Client) DeleteProjectGroupPermission(ctx context.Context, workspace, key, groupSlug string) error {
	if !c.IsCloud() {
		return unsupported("project permissions")
	}
	return c.Send(ctx, "DELETE", c.projectPermissionsPath(workspace, key, "groups")+"/"+url.PathEscape(groupSlug), nil, nil)
}

// ListWatchers lists users watching a repository.
func (c *Client) ListWatchers(ctx context.Context, owner, slug string, limit int) ([]Account, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository watchers")
	}
	return GetAll[Account](ctx, c, c.RepoPath(owner, slug)+"/watchers", nil, limit)
}

// ListForks lists forks of a repository.
func (c *Client) ListForks(ctx context.Context, owner, slug string, q url.Values, limit int) ([]Repository, error) {
	if !c.IsCloud() {
		return nil, unsupported("repository forks")
	}
	return GetAll[Repository](ctx, c, c.RepoPath(owner, slug)+"/forks", q, limit)
}

package test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPipelineOperationsExtras(t *testing.T) {
	const pipelineUUID = "{11111111-1111-1111-1111-111111111111}"
	const stepUUID = "{22222222-2222-2222-2222-222222222222}"
	const runnerUUID = "{runner-1}"
	const hostUUID = "{host-1}"
	var runnerBody, hostBody map[string]any
	var deletedCacheByUUID, deletedCacheByName, deletedRunner, deletedKeyPair, deletedHost bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/caches":
			writeJSON(w, `{"values":[{"uuid":"{cache-1}","name":"node","key_hash":"abc123","path":"node_modules","file_size_bytes":1024,"created_on":"2026-01-01T00:00:00Z"}]}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/caches/{cache-1}":
			deletedCacheByUUID = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/caches":
			if r.URL.Query().Get("name") != "node" {
				t.Errorf("cache name query = %q", r.URL.Query().Get("name"))
			}
			deletedCacheByName = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/runners":
			writeJSON(w, `{"values":[{"uuid":"`+runnerUUID+`","name":"linux-runner","labels":["linux"],"state":{"status":"ONLINE"},"updated_on":"2026-01-01T00:00:00Z"}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/runners":
			runnerBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+runnerUUID+`","name":"linux-runner","labels":["linux"],"oauth_client":{"id":"cid","secret":"csecret","token_endpoint":"https://api.bitbucket.org/oauth"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/runners/"+runnerUUID:
			writeJSON(w, `{"uuid":"`+runnerUUID+`","name":"linux-runner","state":{"status":"ONLINE"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/runners/"+runnerUUID:
			runnerBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+runnerUUID+`","name":"renamed"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines-config/runners/"+runnerUUID:
			deletedRunner = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/key_pair":
			writeJSON(w, `{"public_key":"ssh-rsa AAAA"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/key_pair":
			runnerBody = readJSONBody(t, r)
			writeJSON(w, `{"public_key":"ssh-rsa BBBB"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/key_pair":
			deletedKeyPair = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/known_hosts":
			writeJSON(w, `{"values":[{"uuid":"`+hostUUID+`","hostname":"github.com","public_key":{"key_type":"ssh-rsa","key":"AAAA","sha256_fingerprint":"SHA256:xyz"}}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/known_hosts":
			hostBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+hostUUID+`","hostname":"github.com"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/known_hosts/"+hostUUID:
			writeJSON(w, `{"uuid":"`+hostUUID+`","hostname":"github.com","public_key":{"key_type":"ssh-rsa","key":"AAAA","sha256_fingerprint":"SHA256:xyz"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/known_hosts/"+hostUUID:
			hostBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+hostUUID+`","hostname":"gitlab.com"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/ssh/known_hosts/"+hostUUID:
			deletedHost = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines/"+pipelineUUID+"/steps":
			writeJSON(w, `{"values":[{"uuid":"`+stepUUID+`","name":"Build","state":{"name":"COMPLETED","result":{"name":"SUCCESSFUL"}}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines/"+pipelineUUID+"/steps/"+stepUUID+"/test_reports":
			writeJSON(w, `{"success":2,"failed":1,"skipped":0}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines/"+pipelineUUID+"/steps/"+stepUUID+"/test_reports/test_cases":
			writeJSON(w, `[{"uuid":"case-1","name":"test_one","status":"FAILED"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines/"+pipelineUUID+"/steps/"+stepUUID+"/test_reports/test_cases/case-1/test_case_reasons":
			writeJSON(w, `[{"reason":"assertion failed"}]`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pipeline", "cache", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(out, "node") || !strings.Contains(out, "1024") {
		t.Fatalf("cache list = %q err=%v", out, err)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "cache", "delete", "{cache-1}", "-R", "acme/widgets", "--yes"); err != nil || !deletedCacheByUUID {
		t.Fatalf("cache delete uuid err=%v deleted=%v", err, deletedCacheByUUID)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "cache", "delete", "node", "-R", "acme/widgets", "--yes"); err != nil || !deletedCacheByName {
		t.Fatalf("cache delete name err=%v deleted=%v", err, deletedCacheByName)
	}

	runners, _, err := runCommand(t, server, nil, "pipeline", "runner", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(runners, "linux-runner") || !strings.Contains(runners, "ONLINE") {
		t.Fatalf("runner list = %q err=%v", runners, err)
	}
	createOut, _, err := runCommand(t, server, nil, "pipeline", "runner", "create", "-R", "acme/widgets", "--name", "linux-runner", "--label", "linux")
	if err != nil || !strings.Contains(createOut, "OAuth client secret: csecret") {
		t.Fatalf("runner create = %q err=%v", createOut, err)
	}
	if runnerBody["name"] != "linux-runner" {
		t.Fatalf("runner create body = %+v", runnerBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "runner", "update", runnerUUID, "-R", "acme/widgets", "--name", "renamed"); err != nil || runnerBody["name"] != "renamed" {
		t.Fatalf("runner update err=%v body=%+v", err, runnerBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "runner", "delete", runnerUUID, "-R", "acme/widgets", "--yes"); err != nil || !deletedRunner {
		t.Fatalf("runner delete err=%v deleted=%v", err, deletedRunner)
	}

	keyOut, _, err := runCommand(t, server, nil, "pipeline", "ssh-key", "get", "-R", "acme/widgets")
	if err != nil || !strings.Contains(keyOut, "ssh-rsa AAAA") {
		t.Fatalf("ssh-key get = %q err=%v", keyOut, err)
	}
	keyDir := t.TempDir()
	priv := filepath.Join(keyDir, "id")
	pub := filepath.Join(keyDir, "id.pub")
	if err := os.WriteFile(priv, []byte("PRIVATE"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pub, []byte("ssh-rsa BBBB"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "ssh-key", "set", "-R", "acme/widgets", "--private-key-file", priv, "--public-key-file", pub); err != nil {
		t.Fatalf("ssh-key set: %v", err)
	}
	if runnerBody["private_key"] != "PRIVATE" || runnerBody["public_key"] != "ssh-rsa BBBB" {
		t.Fatalf("ssh-key set body = %+v", runnerBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "ssh-key", "delete", "-R", "acme/widgets", "--yes"); err != nil || !deletedKeyPair {
		t.Fatalf("ssh-key delete err=%v deleted=%v", err, deletedKeyPair)
	}

	hosts, _, err := runCommand(t, server, nil, "pipeline", "known-host", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(hosts, "github.com") || !strings.Contains(hosts, "SHA256:xyz") {
		t.Fatalf("known-host list = %q err=%v", hosts, err)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "known-host", "add", "-R", "acme/widgets", "--hostname", "github.com", "--key-type", "ssh-rsa", "--key", "AAAA"); err != nil {
		t.Fatalf("known-host add: %v", err)
	}
	publicKey, _ := hostBody["public_key"].(map[string]any)
	if hostBody["hostname"] != "github.com" || publicKey["key"] != "AAAA" {
		t.Fatalf("known-host add body = %+v", hostBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "known-host", "update", hostUUID, "-R", "acme/widgets", "--hostname", "gitlab.com"); err != nil || hostBody["hostname"] != "gitlab.com" {
		t.Fatalf("known-host update err=%v body=%+v", err, hostBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "known-host", "delete", hostUUID, "-R", "acme/widgets", "--yes"); err != nil || !deletedHost {
		t.Fatalf("known-host delete err=%v deleted=%v", err, deletedHost)
	}

	report, _, err := runCommand(t, server, nil, "pipeline", "test-report", pipelineUUID, "-R", "acme/widgets", "--step", "1")
	if err != nil || !strings.Contains(report, `"failed": 1`) {
		t.Fatalf("test-report summary = %q err=%v", report, err)
	}
	cases, _, err := runCommand(t, server, nil, "pipeline", "test-report", pipelineUUID, "-R", "acme/widgets", "--step", "1", "--cases")
	if err != nil || !strings.Contains(cases, "test_one") {
		t.Fatalf("test-report cases = %q err=%v", cases, err)
	}
	reasons, _, err := runCommand(t, server, nil, "pipeline", "test-report", pipelineUUID, "-R", "acme/widgets", "--step", "1", "--case", "case-1")
	if err != nil || !strings.Contains(reasons, "assertion failed") {
		t.Fatalf("test-report reasons = %q err=%v", reasons, err)
	}
}

func TestWorkspaceProjectCRUDPermissionsOIDCAndRunners(t *testing.T) {
	var projectBody, permissionBody, runnerBody map[string]any
	var deletedProject, deletedPermission, deletedGroupPermission, deletedRunner bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ":
			writeJSON(w, `{"key":"PROJ","name":"Project","description":"Desc","is_private":true,"uuid":"{p-1}","links":{"html":{"href":"https://bitbucket.org/acme/projects/PROJ"}}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/workspaces/acme/projects":
			projectBody = readJSONBody(t, r)
			writeJSON(w, `{"key":"NEW","name":"New Project","is_private":true}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ":
			projectBody = readJSONBody(t, r)
			writeJSON(w, `{"key":"PROJ","name":"Renamed","is_private":false}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ":
			deletedProject = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/users":
			writeJSON(w, `{"values":[{"type":"project_user_permission","permission":"write","user":{"display_name":"Alice","uuid":"{u-1}"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/groups":
			writeJSON(w, `{"values":[{"type":"project_group_permission","permission":"read","group":{"slug":"devs"}}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/users/{u-1}":
			permissionBody = readJSONBody(t, r)
			writeJSON(w, `{"type":"project_user_permission","permission":"admin","user":{"uuid":"{u-1}"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/groups/devs":
			permissionBody = readJSONBody(t, r)
			writeJSON(w, `{"type":"project_group_permission","permission":"create-repo","group":{"slug":"devs"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/users/{u-1}":
			deletedPermission = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/workspaces/acme/projects/PROJ/permissions-config/groups/devs":
			deletedGroupPermission = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/identity/oidc/.well-known/openid-configuration":
			writeJSON(w, `{"issuer":"https://api.bitbucket.org/2.0/workspaces/acme/pipelines-config/identity/oidc","jwks_uri":"https://api.bitbucket.org/keys"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/identity/oidc/keys.json":
			writeJSON(w, `{"keys":[{"kid":"k1"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/runners":
			writeJSON(w, `{"values":[{"uuid":"{wr-1}","name":"workspace-runner","labels":["self.hosted"]}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/runners":
			runnerBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{wr-2}","name":"workspace-runner","oauth_client":{"id":"cid","secret":"sec"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/runners/{wr-1}":
			runnerBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{wr-1}","name":"renamed"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/runners/{wr-1}":
			deletedRunner = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := envMap{"BK_WORKSPACE": "acme"}
	view, _, err := runCommand(t, server, env, "workspace", "project", "view", "PROJ")
	if err != nil || !strings.Contains(view, "Project") || !strings.Contains(view, "Desc") {
		t.Fatalf("project view = %q err=%v", view, err)
	}
	createOut, _, err := runCommand(t, server, env, "workspace", "project", "create", "NEW", "--name", "New Project", "--description", "D")
	if err != nil || !strings.Contains(createOut, "Created project NEW") {
		t.Fatalf("project create = %q err=%v", createOut, err)
	}
	if projectBody["key"] != "NEW" || projectBody["name"] != "New Project" || projectBody["is_private"] != true {
		t.Fatalf("project create body = %+v", projectBody)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "edit", "PROJ", "--name", "Renamed", "--public"); err != nil {
		t.Fatalf("project edit: %v", err)
	}
	if projectBody["name"] != "Renamed" || projectBody["is_private"] != false {
		t.Fatalf("project edit body = %+v", projectBody)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "delete", "PROJ", "--yes"); err != nil || !deletedProject {
		t.Fatalf("project delete err=%v deleted=%v", err, deletedProject)
	}

	perms, _, err := runCommand(t, server, env, "workspace", "project", "permission", "list", "PROJ")
	if err != nil || !strings.Contains(perms, "write") {
		t.Fatalf("project permission list = %q err=%v", perms, err)
	}
	groupPerms, _, err := runCommand(t, server, env, "workspace", "project", "permission", "list", "PROJ", "--group")
	if err != nil || !strings.Contains(groupPerms, "devs") {
		t.Fatalf("project group permission list = %q err=%v", groupPerms, err)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "permission", "set", "PROJ", "{u-1}", "--permission", "admin"); err != nil || permissionBody["permission"] != "admin" {
		t.Fatalf("project permission set err=%v body=%+v", err, permissionBody)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "permission", "set", "PROJ", "devs", "--permission", "create-repo", "--group"); err != nil {
		t.Fatalf("project group permission set: %v", err)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "permission", "remove", "PROJ", "{u-1}", "--yes"); err != nil || !deletedPermission {
		t.Fatalf("project permission remove err=%v deleted=%v", err, deletedPermission)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "project", "permission", "remove", "PROJ", "devs", "--group", "--yes"); err != nil || !deletedGroupPermission {
		t.Fatalf("project group permission remove err=%v deleted=%v", err, deletedGroupPermission)
	}

	oidc, _, err := runCommand(t, server, env, "workspace", "oidc")
	if err != nil || !strings.Contains(oidc, "jwks_uri") {
		t.Fatalf("oidc = %q err=%v", oidc, err)
	}
	oidcKeys, _, err := runCommand(t, server, env, "workspace", "oidc", "--keys")
	if err != nil || !strings.Contains(oidcKeys, "k1") {
		t.Fatalf("oidc keys = %q err=%v", oidcKeys, err)
	}

	wr, _, err := runCommand(t, server, env, "workspace", "runner", "list")
	if err != nil || !strings.Contains(wr, "workspace-runner") {
		t.Fatalf("workspace runner list = %q err=%v", wr, err)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "runner", "create", "--name", "workspace-runner", "--label", "self.hosted"); err != nil || runnerBody["name"] != "workspace-runner" {
		t.Fatalf("workspace runner create err=%v body=%+v", err, runnerBody)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "runner", "update", "{wr-1}", "--name", "renamed"); err != nil || runnerBody["name"] != "renamed" {
		t.Fatalf("workspace runner update err=%v body=%+v", err, runnerBody)
	}
	if _, _, err := runCommand(t, server, env, "workspace", "runner", "delete", "{wr-1}", "--yes"); err != nil || !deletedRunner {
		t.Fatalf("workspace runner delete err=%v deleted=%v", err, deletedRunner)
	}
}

func TestRepoWatchersForksAndPRCommentEdits(t *testing.T) {
	var commentBody map[string]any
	var deletedComment, resolvedComment, unresolvedComment bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/watchers":
			writeJSON(w, `{"values":[{"display_name":"Alice","uuid":"{u-1}","nickname":"alice"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/forks":
			if r.URL.Query().Get("role") != "owner" || r.URL.Query().Get("sort") != "-updated_on" {
				t.Errorf("fork query = %v", r.URL.Query())
			}
			writeJSON(w, `{"values":[{"full_name":"bob/widgets","slug":"widgets","is_private":false,"description":"forked"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"title":"PR","state":"OPEN"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/comments/5":
			commentBody = readJSONBody(t, r)
			writeJSON(w, `{"id":5,"content":{"raw":"edited"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/comments/5":
			deletedComment = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/comments/5/resolve":
			resolvedComment = true
			writeJSON(w, `{"id":5}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/comments/5/resolve":
			unresolvedComment = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	watchers, _, err := runCommand(t, server, nil, "repo", "watchers", "-R", "acme/widgets")
	if err != nil || !strings.Contains(watchers, "Alice") || !strings.Contains(watchers, "alice") {
		t.Fatalf("watchers = %q err=%v", watchers, err)
	}
	forks, _, err := runCommand(t, server, nil, "repo", "forks", "-R", "acme/widgets", "--role", "owner", "--sort", "-updated_on")
	if err != nil || !strings.Contains(forks, "bob/widgets") || !strings.Contains(forks, "public") {
		t.Fatalf("forks = %q err=%v", forks, err)
	}
	if _, _, err := runCommand(t, server, nil, "pr", "comment", "edit", "7", "5", "-R", "acme/widgets", "--body", "edited"); err != nil {
		t.Fatalf("comment edit: %v", err)
	}
	content, _ := commentBody["content"].(map[string]any)
	if content["raw"] != "edited" {
		t.Fatalf("comment edit body = %+v", commentBody)
	}
	if _, _, err := runCommand(t, server, nil, "pr", "comment", "resolve", "7", "5", "-R", "acme/widgets"); err != nil || !resolvedComment {
		t.Fatalf("comment resolve err=%v resolved=%v", err, resolvedComment)
	}
	if _, _, err := runCommand(t, server, nil, "pr", "comment", "unresolve", "7", "5", "-R", "acme/widgets"); err != nil || !unresolvedComment {
		t.Fatalf("comment unresolve err=%v unresolved=%v", err, unresolvedComment)
	}
	if _, _, err := runCommand(t, server, nil, "pr", "comment", "delete", "7", "5", "-R", "acme/widgets", "--yes"); err != nil || !deletedComment {
		t.Fatalf("comment delete err=%v deleted=%v", err, deletedComment)
	}
}

func TestDataCenterBranchesCommitsAndSource(t *testing.T) {
	var branchBody map[string]any
	var deletedBranch bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/branches":
			if r.URL.Query().Get("filterText") != "main" {
				t.Errorf("filterText = %q", r.URL.Query().Get("filterText"))
			}
			writeJSON(w, `{"values":[{"id":"refs/heads/main","displayId":"main","latestCommit":"abc123456789"}],"isLastPage":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/branch-utils/1.0/projects/PROJ/repos/app/branches":
			branchBody = readJSONBody(t, r)
			writeJSON(w, `{"id":"refs/heads/feature","displayId":"feature","latestCommit":"abc123456789"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/rest/branch-utils/1.0/projects/PROJ/repos/app/branches":
			branchBody = readJSONBody(t, r)
			deletedBranch = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/commits":
			if r.URL.Query().Get("until") != "main" {
				t.Errorf("until = %q", r.URL.Query().Get("until"))
			}
			writeJSON(w, `{"values":[{"id":"abcdef1234567890","displayId":"abcdef1","message":"Add widgets","author":{"name":"alice","displayName":"Alice"},"authorTimestamp":1700000000000}],"isLastPage":true}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/commits/abcdef1":
			writeJSON(w, `{"id":"abcdef1234567890","displayId":"abcdef1","message":"Add widgets","author":{"name":"alice","displayName":"Alice"},"authorTimestamp":1700000000000}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/browse":
			if r.URL.Query().Get("at") != "main" {
				t.Errorf("browse at = %q", r.URL.Query().Get("at"))
			}
			writeJSON(w, `{"children":{"values":[{"path":{"toString":"README.md","name":"README.md"},"type":"FILE","size":11},{"path":{"toString":"src","name":"src"},"type":"DIRECTORY"}],"isLastPage":true}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/raw/README.md":
			if r.URL.Query().Get("at") != "main" {
				t.Errorf("raw at = %q", r.URL.Query().Get("at"))
			}
			_, _ = io.WriteString(w, "hello dc")
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/diff":
			if r.URL.Query().Get("since") != "main" || r.URL.Query().Get("until") != "feature" {
				t.Errorf("diff query = %v", r.URL.Query())
			}
			_, _ = io.WriteString(w, "diff --git a/a b/a\n")
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := dcEnv(server.URL, nil)
	createOut, _, err := runCommand(t, server, env, "branch", "create", "feature", "-R", "PROJ/app", "--from", "main")
	if err != nil || !strings.Contains(createOut, "Created branch feature") {
		t.Fatalf("dc branch create = %q err=%v", createOut, err)
	}
	if branchBody["name"] != "feature" || branchBody["startPoint"] != "abc123456789" {
		t.Fatalf("branch create body = %+v", branchBody)
	}
	if _, _, err := runCommand(t, server, env, "branch", "delete", "feature", "-R", "PROJ/app", "--yes"); err != nil || !deletedBranch || branchBody["name"] != "feature" {
		t.Fatalf("dc branch delete err=%v deleted=%v body=%+v", err, deletedBranch, branchBody)
	}
	commitsOut, _, err := runCommand(t, server, env, "commit", "list", "main", "-R", "PROJ/app")
	if err != nil || !strings.Contains(commitsOut, "abcdef12") || !strings.Contains(commitsOut, "Add widgets") {
		t.Fatalf("dc commit list = %q err=%v", commitsOut, err)
	}
	viewOut, _, err := runCommand(t, server, env, "commit", "view", "abcdef1", "-R", "PROJ/app")
	if err != nil || !strings.Contains(viewOut, "Add widgets") {
		t.Fatalf("dc commit view = %q err=%v", viewOut, err)
	}
	srcList, _, err := runCommand(t, server, env, "source", "list", "main", "-R", "PROJ/app")
	if err != nil || !strings.Contains(srcList, "README.md") || !strings.Contains(srcList, "dir") {
		t.Fatalf("dc source list = %q err=%v", srcList, err)
	}
	srcCat, _, err := runCommand(t, server, env, "source", "cat", "main", "README.md", "-R", "PROJ/app")
	if err != nil || srcCat != "hello dc" {
		t.Fatalf("dc source cat = %q err=%v", srcCat, err)
	}
	srcDiff, _, err := runCommand(t, server, env, "source", "diff", "main..feature", "-R", "PROJ/app")
	if err != nil || !strings.Contains(srcDiff, "diff --git") {
		t.Fatalf("dc source diff = %q err=%v", srcDiff, err)
	}
}

var _ = json.Valid

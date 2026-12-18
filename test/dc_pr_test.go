package test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func dcEnv(serverURL string, overrides envMap) envMap {
	env := envMap{
		"BK_HOST":        "https://dc.example.com",
		"BK_API_URL":     serverURL + "/rest/api/1.0",
		"BK_TOKEN":       "pat",
		"BK_USERNAME":    "",
		"BK_AUTH_METHOD": "bearer",
	}
	for key, value := range overrides {
		env[key] = value
	}
	return env
}

const dcPR7 = `{
	"id": 7,
	"version": 3,
	"title": "Add widgets",
	"description": "Adds widgets",
	"state": "OPEN",
	"open": true,
	"createdDate": 1700000000000,
	"updatedDate": 1700003600000,
	"author": {"name": "alice", "displayName": "Alice", "emailAddress": "alice@example.com", "slug": "alice"},
	"fromRef": {"id": "refs/heads/feature/x", "displayId": "feature/x", "latestCommit": "abc123", "repository": {"slug": "app", "project": {"key": "PROJ"}}},
	"toRef": {"id": "refs/heads/main", "displayId": "main", "latestCommit": "def456", "repository": {"slug": "app", "project": {"key": "PROJ"}}},
	"reviewers": [{"user": {"name": "bob", "displayName": "Bob"}, "role": "REVIEWER", "approved": true, "status": "APPROVED"}],
	"participants": [{"user": {"name": "bob", "displayName": "Bob"}, "role": "REVIEWER", "approved": true, "status": "APPROVED"}]
}`

func TestDataCenterPRListFiltersAndView(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rest/api/1.0/projects/PROJ/repos/app/pull-requests":
			if r.URL.Query().Get("direction") != "INCOMING" || r.URL.Query().Get("state") != "OPEN" {
				t.Errorf("query = %v", r.URL.Query())
			}
			writeJSON(w, `{"values":[`+dcPR7+`,
				{"id":8,"version":1,"title":"Other","state":"OPEN","author":{"name":"bob","displayName":"Bob"},"fromRef":{"displayId":"other","id":"refs/heads/other"},"toRef":{"displayId":"main","id":"refs/heads/main"}}
			],"isLastPage":true}`)
		case "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7":
			writeJSON(w, dcPR7)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := dcEnv(server.URL, nil)
	out, _, err := runCommand(t, server, env, "pr", "list", "-R", "PROJ/app", "--author", "alice")
	if err != nil {
		t.Fatalf("dc pr list: %v", err)
	}
	if !strings.Contains(out, "Add widgets") || strings.Contains(out, "Other") {
		t.Fatalf("output = %q", out)
	}
	view, _, err := runCommand(t, server, env, "pr", "view", "7", "-R", "PROJ/app", "--json")
	if err != nil {
		t.Fatalf("dc pr view: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(view), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, view)
	}
	if decoded["title"] != "Add widgets" || decoded["state"] != "OPEN" {
		t.Fatalf("decoded = %+v", decoded)
	}
	source, _ := decoded["source"].(map[string]any)
	branch, _ := source["branch"].(map[string]any)
	if branch["name"] != "feature/x" {
		t.Fatalf("source branch = %+v", source)
	}
	links, _ := decoded["links"].(map[string]any)
	html, _ := links["html"].(map[string]any)
	if !strings.HasPrefix(html["href"].(string), "http") || !strings.Contains(html["href"].(string), "/projects/PROJ/repos/app/pull-requests/7/overview") {
		t.Fatalf("html link = %+v", html)
	}
}

func TestDataCenterPRCreateAndMerge(t *testing.T) {
	var created, merged map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app":
			writeJSON(w, `{"slug":"app","name":"app","scmId":"git","public":true,"project":{"key":"PROJ"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/branches/default":
			writeJSON(w, `{"id":"refs/heads/main","displayId":"main","name":"main"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests":
			writeJSON(w, `{"values":[],"isLastPage":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &created)
			writeJSON(w, `{"id":9,"version":1,"title":"New PR","state":"OPEN","fromRef":{"displayId":"feature/x","id":"refs/heads/feature/x"},"toRef":{"displayId":"main","id":"refs/heads/main"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/9":
			writeJSON(w, `{"id":9,"version":4,"title":"New PR","state":"OPEN","fromRef":{"displayId":"feature/x","id":"refs/heads/feature/x"},"toRef":{"displayId":"main","id":"refs/heads/main"}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/9/merge":
			if r.URL.Query().Get("version") != "4" {
				t.Errorf("merge version = %q", r.URL.Query().Get("version"))
			}
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &merged)
			writeJSON(w, `{"id":9,"version":5,"title":"New PR","state":"MERGED"}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := dcEnv(server.URL, nil)
	out, _, err := runCommand(t, server, env, "pr", "create", "-R", "PROJ/app", "--head", "feature/x", "--title", "New PR", "--body", "Body", "--reviewer", "alice")
	if err != nil {
		t.Fatalf("dc pr create: %v", err)
	}
	if !strings.Contains(out, "Created pull request #9") {
		t.Fatalf("output = %q", out)
	}
	fromRef, _ := created["fromRef"].(map[string]any)
	toRef, _ := created["toRef"].(map[string]any)
	if fromRef["id"] != "refs/heads/feature/x" || toRef["id"] != "refs/heads/main" {
		t.Fatalf("create body = %+v", created)
	}
	reviewers, _ := created["reviewers"].([]any)
	if len(reviewers) != 1 {
		t.Fatalf("reviewers = %+v", created["reviewers"])
	}
	reviewer, _ := reviewers[0].(map[string]any)
	user, _ := reviewer["user"].(map[string]any)
	if user["name"] != "alice" {
		t.Fatalf("reviewer = %+v", reviewer)
	}
	out, _, err = runCommand(t, server, env, "pr", "merge", "9", "-R", "PROJ/app", "--strategy", "squash", "--message", "ship it")
	if err != nil {
		t.Fatalf("dc pr merge: %v", err)
	}
	if !strings.Contains(out, "Merged pull request #9") {
		t.Fatalf("output = %q", out)
	}
	if merged["strategyId"] != "squash" || merged["message"] != "ship it" {
		t.Fatalf("merge body = %+v", merged)
	}
}

func TestDataCenterPRCommentsDiffCommitsAndStates(t *testing.T) {
	var posted map[string]any
	var declineVersion, reopenVersion, approveVersion string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7":
			writeJSON(w, dcPR7)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/activities":
			writeJSON(w, `{"values":[
				{"id":1,"action":"COMMENTED","comment":{"id":4,"text":"first comment","author":{"name":"alice","displayName":"Alice"},"createdDate":1700000000000}},
				{"id":2,"action":"COMMENTED","comment":{"id":5,"text":"reply comment","author":{"name":"bob","displayName":"Bob"},"createdDate":1700000100000,"parent":{"id":4}}}
			],"isLastPage":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/comments":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &posted)
			writeJSON(w, `{"id":6,"text":"new reply","author":{"name":"alice","displayName":"Alice"},"createdDate":1700000200000}`)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/diff":
			_, _ = io.WriteString(w, "diff --git a/a.go b/a.go\n")
		case r.Method == http.MethodGet && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/commits":
			writeJSON(w, `{"values":[{"id":"abcdef1234567890","displayId":"abcdef1","message":"Add widgets","author":{"name":"alice","displayName":"Alice"},"authorTimestamp":1700000000000}],"isLastPage":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/decline":
			declineVersion = r.URL.Query().Get("version")
			writeJSON(w, `{"id":7,"version":4,"state":"DECLINED"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/reopen":
			reopenVersion = r.URL.Query().Get("version")
			writeJSON(w, `{"id":7,"version":5,"state":"OPEN"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/api/1.0/projects/PROJ/repos/app/pull-requests/7/approve":
			approveVersion = r.URL.Query().Get("version")
			writeJSON(w, `{"approved":true}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := dcEnv(server.URL, nil)
	out, _, err := runCommand(t, server, env, "pr", "comments", "7", "-R", "PROJ/app")
	if err != nil {
		t.Fatalf("dc pr comments: %v", err)
	}
	if !strings.Contains(out, "first comment") || !strings.Contains(out, "reply comment") {
		t.Fatalf("comments output = %q", out)
	}
	if _, _, err := runCommand(t, server, env, "pr", "comment", "7", "-R", "PROJ/app", "--body", "new reply", "--reply-to", "4"); err != nil {
		t.Fatalf("dc pr comment: %v", err)
	}
	if posted["text"] != "new reply" {
		t.Fatalf("posted = %+v", posted)
	}
	parent, _ := posted["parent"].(map[string]any)
	if parent["id"] != float64(4) {
		t.Fatalf("parent = %+v", posted)
	}
	diffOut, _, err := runCommand(t, server, env, "pr", "diff", "7", "-R", "PROJ/app")
	if err != nil || !strings.Contains(diffOut, "diff --git") {
		t.Fatalf("diff output = %q err=%v", diffOut, err)
	}
	commitsOut, _, err := runCommand(t, server, env, "pr", "commits", "7", "-R", "PROJ/app")
	if err != nil || !strings.Contains(commitsOut, "abcdef12") || !strings.Contains(commitsOut, "Add widgets") {
		t.Fatalf("commits output = %q err=%v", commitsOut, err)
	}
	if _, _, err := runCommand(t, server, env, "pr", "decline", "7", "-R", "PROJ/app"); err != nil {
		t.Fatalf("dc decline: %v", err)
	}
	if declineVersion != "3" {
		t.Fatalf("decline version = %q", declineVersion)
	}
	if _, _, err := runCommand(t, server, env, "pr", "reopen", "7", "-R", "PROJ/app"); err != nil {
		t.Fatalf("dc reopen: %v", err)
	}
	if reopenVersion != "3" {
		t.Fatalf("reopen version = %q", reopenVersion)
	}
	if _, _, err := runCommand(t, server, env, "pr", "approve", "7", "-R", "PROJ/app"); err != nil {
		t.Fatalf("dc approve: %v", err)
	}
	if approveVersion != "3" {
		t.Fatalf("approve version = %q", approveVersion)
	}
}

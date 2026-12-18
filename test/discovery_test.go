package test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
)

func TestPRCreateUpdateRequiresOpenPR(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets":
			writeJSON(w, `{"slug":"widgets","mainbranch":{"name":"main"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests":
			writeJSON(w, `{"values":[]}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	_, _, err := runCommand(t, server, nil, "pr", "create", "-R", "acme/widgets", "--head", "feature", "--title", "New", "--update")
	if err == nil || !strings.Contains(err.Error(), "no open pull request found") {
		t.Fatalf("err = %v, want no-open-pr error", err)
	}
}

func TestPREditClearsDescription(t *testing.T) {
	var updated map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"title":"Old","description":"Old body","state":"OPEN","links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/7"}}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			data, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(data, &updated); err != nil {
				t.Errorf("decode body: %v", err)
			}
			writeJSON(w, `{"id":7,"title":"Old","description":"","state":"OPEN","links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/7"}}}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pr", "edit", "7", "-R", "acme/widgets", "--body", "")
	if err != nil {
		t.Fatalf("pr edit: %v", err)
	}
	if value, ok := updated["description"]; !ok || value != "" {
		t.Fatalf("description not sent to clear: %+v", updated)
	}
	if _, ok := updated["title"]; ok {
		t.Fatalf("title should not be sent when unchanged: %+v", updated)
	}
	if !strings.Contains(out, "Updated pull request #7") {
		t.Fatalf("output = %q", out)
	}
}

func TestPRReady(t *testing.T) {
	var updated map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"title":"Draft","state":"OPEN","draft":true}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &updated)
			writeJSON(w, `{"id":7,"title":"Draft","state":"OPEN","draft":false}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pr", "ready", "7", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("pr ready: %v", err)
	}
	if updated["draft"] != false {
		t.Fatalf("draft = %#v, want false", updated["draft"])
	}
	if !strings.Contains(out, "ready for review") {
		t.Fatalf("output = %q", out)
	}
}

func TestPRStatus(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "feature")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	commit := exec.Command("git", "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "init")
	commit.Dir = dir
	if out, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}
	t.Chdir(dir)

	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch ctx := r.URL.Path; ctx {
		case "/2.0/user":
			writeJSON(w, `{"uuid":"{me-1}","display_name":"Me"}`)
		case "/2.0/repositories/acme/widgets/pullrequests":
			q := r.URL.Query().Get("q")
			switch {
			case strings.Contains(q, "source.branch.name"):
				writeJSON(w, `{"values":[{"id":1,"title":"Current","state":"OPEN","source":{"branch":{"name":"feature"}}}]}`)
			case strings.Contains(q, "author.uuid"):
				writeJSON(w, `{"values":[{"id":2,"title":"Mine","state":"OPEN","source":{"branch":{"name":"mine"}}}]}`)
			case strings.Contains(q, "reviewers.uuid"):
				writeJSON(w, `{"values":[{"id":3,"title":"Review","state":"OPEN","source":{"branch":{"name":"review"}}}]}`)
			default:
				t.Errorf("unexpected q = %q", q)
				writeJSON(w, `{"values":[]}`)
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})

	out, _, err := runCommand(t, server, nil, "pr", "status", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("pr status: %v", err)
	}
	for _, want := range []string{"Current branch", "Created by you", "Review requested", "Current", "Mine", "Review"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}

	jsonOut, _, err := runCommand(t, server, nil, "pr", "status", "-R", "acme/widgets", "--json")
	if err != nil {
		t.Fatalf("pr status --json: %v", err)
	}
	var decoded struct {
		CurrentBranch   *map[string]any  `json:"currentBranch"`
		CreatedByYou    []map[string]any `json:"createdByYou"`
		ReviewRequested []map[string]any `json:"reviewRequested"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, jsonOut)
	}
	if decoded.CurrentBranch == nil || len(decoded.CreatedByYou) != 1 || len(decoded.ReviewRequested) != 1 {
		t.Fatalf("decoded = %+v", decoded)
	}
}

func TestPRDiffNameOnly(t *testing.T) {
	diff := "diff --git a/src/a.go b/src/a.go\n--- a/src/a.go\n+++ b/src/a.go\n@@ -1 +1 @@\n-a\n+b\n" +
		"diff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n"
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"state":"OPEN"}`)
		case "/2.0/repositories/acme/widgets/pullrequests/7/diff":
			if got := r.Header.Get("Accept"); got != "text/plain" {
				t.Errorf("Accept = %q", got)
			}
			_, _ = io.WriteString(w, diff)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pr", "diff", "7", "-R", "acme/widgets", "--name-only")
	if err != nil {
		t.Fatalf("pr diff --name-only: %v", err)
	}
	if out != "src/a.go\nREADME.md\n" {
		t.Fatalf("output = %q", out)
	}
}

func TestPRChecksPendingAndWatch(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"state":"OPEN"}`)
		case "/2.0/repositories/acme/widgets/pullrequests/7/statuses":
			writeJSON(w, `{"values":[{"key":"CI","name":"build","state":"INPROGRESS"}]}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	_, _, err := runCommand(t, server, nil, "pr", "checks", "7", "-R", "acme/widgets")
	var exitErr *cmdutil.ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 8 {
		t.Fatalf("err = %v, want exit code 8", err)
	}

	var statusCalls int32
	watchServer := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"state":"OPEN"}`)
		case "/2.0/repositories/acme/widgets/pullrequests/7/statuses":
			switch atomic.AddInt32(&statusCalls, 1) {
			case 1:
				writeJSON(w, `{"values":[]}`)
			case 2:
				writeJSON(w, `{"values":[{"key":"CI","name":"build","state":"INPROGRESS"}]}`)
			default:
				writeJSON(w, `{"values":[{"key":"CI","name":"build","state":"SUCCESSFUL"}]}`)
			}
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, watchServer, nil, "pr", "checks", "7", "-R", "acme/widgets", "--watch", "--interval", "1ms")
	if err != nil {
		t.Fatalf("pr checks --watch: %v", err)
	}
	if !strings.Contains(out, "SUCCESSFUL") || atomic.LoadInt32(&statusCalls) != 3 {
		t.Fatalf("output = %q calls = %d", out, statusCalls)
	}
}

func TestPRCommentReply(t *testing.T) {
	var posted map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"state":"OPEN"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/comments":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &posted)
			writeJSON(w, `{"id":5,"content":{"raw":"reply"},"links":{"html":{"href":"https://bitbucket.org/acme/widgets/pull-requests/7#comment-5"}}}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pr", "comment", "7", "-R", "acme/widgets", "--body", "reply", "--reply-to", "4")
	if err != nil {
		t.Fatalf("pr comment: %v", err)
	}
	parent, _ := posted["parent"].(map[string]any)
	if parent == nil || parent["id"] != float64(4) {
		t.Fatalf("parent = %+v", posted)
	}
	content, _ := posted["content"].(map[string]any)
	if content["raw"] != "reply" {
		t.Fatalf("content = %+v", posted)
	}
	if !strings.Contains(out, "Commented on pull request #7") {
		t.Fatalf("output = %q", out)
	}
}

func TestAPIJQNestedQueryAndCustomAuth(t *testing.T) {
	var lastAuth string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		lastAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/2.0/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if nested := r.URL.Query().Get("filter.name"); nested != "widget" {
			t.Errorf("filter.name = %q, want widget", nested)
		}
		writeJSON(w, `{"items":[{"name":"widget"},{"name":"gadget"}]}`)
	})
	out, _, err := runCommand(t, server, nil, "api", "/search", "-f", "filter.name=widget")
	if err != nil {
		t.Fatalf("api: %v", err)
	}
	if !strings.Contains(out, `"name": "widget"`) {
		t.Fatalf("output = %q", out)
	}
	jqOut, _, err := runCommand(t, server, nil, "api", "/search", "-f", "filter.name=widget", "--jq", ".items[].name")
	if err != nil {
		t.Fatalf("api --jq: %v", err)
	}
	if jqOut != "widget\ngadget\n" {
		t.Fatalf("jq output = %q", jqOut)
	}
	if _, _, err := runCommand(t, server, nil, "api", "/search", "-H", "Authorization: Bearer custom", "-f", "filter.name=widget"); err != nil {
		t.Fatalf("api custom header: %v", err)
	}
	if lastAuth != "Bearer custom" {
		t.Fatalf("Authorization = %q", lastAuth)
	}
}

func TestAPIIncludeOnErrorAndPaginateJQ(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/missing":
			w.Header().Set("X-Test-Header", "yes")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"message":"missing"}}`)
		case "/2.0/pages":
			if r.URL.Query().Get("page") == "2" {
				_, _ = io.WriteString(w, `{"values":[{"id":2}]}`)
				return
			}
			_, _ = io.WriteString(w, `{"values":[{"id":1}],"next":"`+serverBaseURL(r)+`/2.0/pages?page=2"}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "api", "/missing", "--include")
	if err == nil {
		t.Fatal("expected an API error")
	}
	if !strings.Contains(out, "HTTP 404") || !strings.Contains(out, "X-Test-Header: yes") {
		t.Fatalf("output = %q", out)
	}
	paged, _, err := runCommand(t, server, nil, "api", "/pages", "--paginate", "--jq", ".[].id")
	if err != nil {
		t.Fatalf("api --paginate --jq: %v", err)
	}
	if paged != "1\n2\n" {
		t.Fatalf("paged = %q", paged)
	}
}

func serverBaseURL(r *http.Request) string {
	return "http://" + r.Host
}

func TestBrowseWithoutCredentials(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		notFound(w)
	})
	out, _, err := runCommand(t, server, envMap{
		"BK_TOKEN":       "",
		"BK_USERNAME":    "",
		"BK_AUTH_METHOD": "",
	}, "browse", "-R", "acme/widgets", "--pr", "7", "--no-open")
	if err != nil {
		t.Fatalf("browse without credentials: %v", err)
	}
	if strings.TrimSpace(out) != "https://bitbucket.org/acme/widgets/pull-requests/7" {
		t.Fatalf("output = %q", out)
	}
}

func TestBrowseDataCenterURLs(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		notFound(w)
	})
	env := envMap{
		"BK_HOST":        "https://dc.example.com",
		"BK_API_URL":     server.URL + "/rest/api/1.0",
		"BK_TOKEN":       "pat",
		"BK_USERNAME":    "",
		"BK_AUTH_METHOD": "bearer",
	}
	out, _, err := runCommand(t, server, env, "browse", "-R", "PROJ/app", "--branch", "feature/x", "dir/a b.txt", "--no-open")
	if err != nil {
		t.Fatalf("browse source: %v", err)
	}
	want := server.URL + "/projects/PROJ/repos/app/browse/feature/x/dir/a%20b.txt"
	if strings.TrimSpace(out) != want {
		t.Fatalf("output = %q, want %q", strings.TrimSpace(out), want)
	}
	prOut, _, err := runCommand(t, server, env, "browse", "-R", "PROJ/app", "--pr", "3", "--no-open")
	if err != nil {
		t.Fatalf("browse PR: %v", err)
	}
	if want := server.URL + "/projects/PROJ/repos/app/pull-requests/3/overview"; strings.TrimSpace(prOut) != want {
		t.Fatalf("pr output = %q, want %q", strings.TrimSpace(prOut), want)
	}
	if _, _, err := runCommand(t, server, env, "browse", "-R", "PROJ/app", "--pipeline", "1", "--no-open"); err == nil {
		t.Fatal("expected pipeline browse to be unsupported on Data Center")
	}
}

func TestPipelineWatch(t *testing.T) {
	const uuid = "{11111111-1111-1111-1111-111111111111}"
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/acme/widgets/pipelines/"+uuid {
			t.Errorf("path = %q", r.URL.Path)
			notFound(w)
			return
		}
		writeJSON(w, `{"uuid":"`+uuid+`","build_number":12,"state":{"name":"COMPLETED","result":{"name":"SUCCESSFUL"}},"links":{"html":{"href":"https://bitbucket.org/acme/widgets/addon/pipelines/home#!/results/12"}}}`)
	})
	out, _, err := runCommand(t, server, nil, "pipeline", "watch", uuid, "-R", "acme/widgets", "--interval", "1ms")
	if err != nil {
		t.Fatalf("pipeline watch: %v", err)
	}
	if !strings.Contains(out, "Pipeline #12 finished: SUCCESSFUL") {
		t.Fatalf("output = %q", out)
	}

	failed := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"uuid":"`+uuid+`","build_number":12,"state":{"name":"COMPLETED","result":{"name":"FAILED"}}}`)
	})
	_, _, err = runCommand(t, failed, nil, "pipeline", "watch", uuid, "-R", "acme/widgets", "--interval", "1ms")
	var exitErr *cmdutil.ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 1 {
		t.Fatalf("err = %v, want exit code 1", err)
	}
}

func TestPipelineLogsFollow(t *testing.T) {
	const uuid = "{11111111-1111-1111-1111-111111111111}"
	const stepUUID = "{22222222-2222-2222-2222-222222222222}"
	var pipelineCalls, logCalls int32
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme/widgets/pipelines/" + uuid:
			if atomic.AddInt32(&pipelineCalls, 1) == 1 {
				writeJSON(w, `{"uuid":"`+uuid+`","build_number":12,"state":{"name":"IN_PROGRESS"}}`)
				return
			}
			writeJSON(w, `{"uuid":"`+uuid+`","build_number":12,"state":{"name":"COMPLETED","result":{"name":"SUCCESSFUL"}}}`)
		case "/2.0/repositories/acme/widgets/pipelines/" + uuid + "/steps":
			writeJSON(w, `{"values":[{"uuid":"`+stepUUID+`","name":"Build","state":{"name":"IN_PROGRESS"}}]}`)
		case "/2.0/repositories/acme/widgets/pipelines/" + uuid + "/steps/" + stepUUID + "/log":
			if atomic.AddInt32(&logCalls, 1) == 1 {
				_, _ = io.WriteString(w, "part1")
				return
			}
			_, _ = io.WriteString(w, "part1part2")
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pipeline", "logs", uuid, "-R", "acme/widgets", "--follow", "--interval", "1ms")
	if err != nil {
		t.Fatalf("pipeline logs --follow: %v", err)
	}
	if out != "part1part2" {
		t.Fatalf("output = %q", out)
	}
	if atomic.LoadInt32(&logCalls) < 2 {
		t.Fatalf("log calls = %d, want at least 2", logCalls)
	}
}

func TestDownloadGet(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/repositories/acme/widgets/downloads/tool.bin" {
			t.Errorf("path = %q", r.URL.Path)
			notFound(w)
			return
		}
		_, _ = io.WriteString(w, "binary-data")
	})
	outFile := filepath.Join(t.TempDir(), "tool.bin")
	out, _, err := runCommand(t, server, nil, "download", "get", "tool.bin", "-R", "acme/widgets", "-o", outFile)
	if err != nil {
		t.Fatalf("download get -o: %v", err)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(data) != "binary-data" {
		t.Fatalf("file content = %q", data)
	}
	if !strings.Contains(out, "Downloaded tool.bin") {
		t.Fatalf("output = %q", out)
	}
	stdout, _, err := runCommand(t, server, nil, "download", "get", "tool.bin", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("download get stdout: %v", err)
	}
	if stdout != "binary-data" {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestWebhookEdit(t *testing.T) {
	const hookUUID = "{hook-1}"
	var updated map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/2.0/repositories/acme/widgets/hooks/"+hookUUID {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
			return
		}
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &updated)
		writeJSON(w, `{"uuid":"`+hookUUID+`","description":"new","active":false,"url":"https://ci.example.com"}`)
	})
	out, _, err := runCommand(t, server, nil, "webhook", "edit", hookUUID, "-R", "acme/widgets", "--description", "new", "--active=false")
	if err != nil {
		t.Fatalf("webhook edit: %v", err)
	}
	if updated["description"] != "new" || updated["active"] != false {
		t.Fatalf("body = %+v", updated)
	}
	if _, ok := updated["url"]; ok {
		t.Fatalf("untouched fields should not be sent: %+v", updated)
	}
	if !strings.Contains(out, "Updated webhook") {
		t.Fatalf("output = %q", out)
	}
}

func TestBranchCreateAndDelete(t *testing.T) {
	var created map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets":
			writeJSON(w, `{"slug":"widgets","mainbranch":{"name":"main"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/refs/branches/main":
			writeJSON(w, `{"name":"main","target":{"hash":"abc123456789"}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/refs/branches":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &created)
			writeJSON(w, `{"name":"feature","target":{"hash":"abc123456789"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/refs/branches/feature":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "branch", "create", "feature", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("branch create: %v", err)
	}
	target, _ := created["target"].(map[string]any)
	if created["name"] != "feature" || target["hash"] != "abc123456789" {
		t.Fatalf("body = %+v", created)
	}
	if !strings.Contains(out, "Created branch feature at abc12345") {
		t.Fatalf("output = %q", out)
	}
	out, _, err = runCommand(t, server, nil, "branch", "delete", "feature", "-R", "acme/widgets", "--yes")
	if err != nil {
		t.Fatalf("branch delete: %v", err)
	}
	if !strings.Contains(out, "Deleted branch feature") {
		t.Fatalf("output = %q", out)
	}
}

func TestCommitStatusCommands(t *testing.T) {
	var created map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/statuses":
			writeJSON(w, `{"values":[{"key":"CI","state":"SUCCESSFUL","name":"build"}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/statuses/build":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &created)
			writeJSON(w, `{"key":"CI","state":"SUCCESSFUL"}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "commit", "status", "list", "abc", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("commit status list: %v", err)
	}
	if !strings.Contains(out, "SUCCESSFUL") {
		t.Fatalf("output = %q", out)
	}
	out, _, err = runCommand(t, server, nil, "commit", "status", "create", "abc", "-R", "acme/widgets", "--key", "CI", "--state", "successful", "--url", "https://ci.example.com")
	if err != nil {
		t.Fatalf("commit status create: %v", err)
	}
	if created["state"] != "SUCCESSFUL" || created["key"] != "CI" {
		t.Fatalf("body = %+v", created)
	}
	if !strings.Contains(out, "Reported status CI") {
		t.Fatalf("output = %q", out)
	}
}

func TestWorkspaceProjectList(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/workspaces/acme/projects" {
			t.Errorf("path = %q", r.URL.Path)
			notFound(w)
			return
		}
		writeJSON(w, `{"values":[{"key":"PROJ","name":"Project","is_private":true}]}`)
	})
	out, _, err := runCommand(t, server, envMap{"BK_WORKSPACE": "acme"}, "workspace", "project", "list")
	if err != nil {
		t.Fatalf("workspace project list: %v", err)
	}
	if !strings.Contains(out, "PROJ") || !strings.Contains(out, "Project") {
		t.Fatalf("output = %q", out)
	}
}

func TestConfigEditorAndGitProtocol(t *testing.T) {
	dir := t.TempDir()
	env := envMap{"BK_CONFIG_DIR": dir}
	if _, _, err := runCommand(t, newServer(t, func(w http.ResponseWriter, r *http.Request) { notFound(w) }), env, "config", "set", "active_host", "bitbucket.org"); err != nil {
		t.Fatalf("set active_host: %v", err)
	}
	if _, _, err := runCommand(t, newServer(t, func(w http.ResponseWriter, r *http.Request) { notFound(w) }), env, "config", "set", "git_protocol", "ssh"); err != nil {
		t.Fatalf("set git_protocol: %v", err)
	}
	if _, _, err := runCommand(t, newServer(t, func(w http.ResponseWriter, r *http.Request) { notFound(w) }), env, "config", "set", "editor", "code --wait"); err != nil {
		t.Fatalf("set editor: %v", err)
	}
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) { notFound(w) })
	out, _, err := runCommand(t, server, env, "config", "get", "git_protocol")
	if err != nil || strings.TrimSpace(out) != "ssh" {
		t.Fatalf("get git_protocol = %q, err = %v", out, err)
	}
	out, _, err = runCommand(t, server, env, "config", "get", "editor")
	if err != nil || strings.TrimSpace(out) != "code --wait" {
		t.Fatalf("get editor = %q, err = %v", out, err)
	}
}

func TestAuthStatusSkipVerify(t *testing.T) {
	var calls int32
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		notFound(w)
	})
	out, _, err := runCommand(t, server, nil, "auth", "status", "--skip-verify")
	if err != nil {
		t.Fatalf("auth status --skip-verify: %v", err)
	}
	if !strings.Contains(out, "logged in") {
		t.Fatalf("output = %q", out)
	}
	if atomic.LoadInt32(&calls) != 0 {
		t.Fatalf("network calls = %d, want 0", calls)
	}
}

func TestAuthStatusExplicitHostUsesEnvironment(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/user" {
			t.Errorf("path = %q", r.URL.Path)
			notFound(w)
			return
		}
		writeJSON(w, `{"display_name":"Me","uuid":"{u-1}"}`)
	})
	out, _, err := runCommand(t, server, envMap{
		"BK_HOST": "https://dc.example.com",
	}, "--hostname", "bitbucket.org", "auth", "status", "--json")
	if err != nil {
		t.Fatalf("auth status explicit host: %v", err)
	}
	if !strings.Contains(out, `"status": "ok (Me)"`) || !strings.Contains(out, `"host": "bitbucket.org"`) {
		t.Fatalf("output = %q", out)
	}
}

func TestAuthLoginSwitchAndGitCredential(t *testing.T) {
	dir := t.TempDir()
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		notFound(w)
	})
	env := envMap{
		"BK_CONFIG_DIR":       dir,
		"BK_FORCE_FILE_STORE": "1",
	}
	out, _, err := runCommandWithInput(t, server, env, "tok1\n", "auth", "login", "--hostname", "bitbucket.org", "--username", "me@example.com", "--with-token", "--no-verify")
	if err != nil {
		t.Fatalf("login cloud: %v", err)
	}
	if !strings.Contains(out, "Logged in to bitbucket.org as me@example.com") {
		t.Fatalf("output = %q", out)
	}
	out, _, err = runCommandWithInput(t, server, env, "pat\n", "auth", "login", "--hostname", "https://dc.example.com", "--auth-method", "bearer", "--with-token", "--no-verify")
	if err != nil {
		t.Fatalf("login dc: %v", err)
	}
	if !strings.Contains(out, "Logged in to dc.example.com as access token") {
		t.Fatalf("output = %q", out)
	}
	switchOut, _, err := runCommandWithInput(t, server, env, "", "auth", "switch", "bitbucket.org")
	if err != nil {
		t.Fatalf("auth switch: %v", err)
	}
	if !strings.Contains(switchOut, "Active host is now bitbucket.org") {
		t.Fatalf("output = %q", switchOut)
	}
	out, _, err = runCommandWithInput(t, server, env, "", "config", "get", "active_host")
	if err != nil || strings.TrimSpace(out) != "bitbucket.org" {
		t.Fatalf("active_host = %q, err = %v", out, err)
	}
	credOut, _, err := runCommandWithInput(t, server, env, "protocol=https\nhost=bitbucket.org\n\n", "auth", "git-credential", "get")
	if err != nil {
		t.Fatalf("git-credential: %v", err)
	}
	if credOut != "username=me@example.com\npassword=tok1\n" {
		t.Fatalf("credential output = %q", credOut)
	}
	// BK_TOKEN belongs to the active host; asking for another host returns its
	// stored token instead of the active host's env token.
	otherEnv := envMap{
		"BK_CONFIG_DIR":       dir,
		"BK_FORCE_FILE_STORE": "1",
		"BK_TOKEN":            "envtoken-for-active",
	}
	otherToken, _, err := runCommandWithInput(t, server, otherEnv, "", "auth", "token", "--hostname", "dc.example.com")
	if err != nil {
		t.Fatalf("auth token other host: %v", err)
	}
	if strings.TrimSpace(otherToken) != "pat" {
		t.Fatalf("token for other host = %q, want stored pat", otherToken)
	}
}

func TestAuthSetupGit(t *testing.T) {
	configDir := t.TempDir()
	home := t.TempDir()
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		notFound(w)
	})
	env := envMap{
		"BK_CONFIG_DIR":       configDir,
		"BK_FORCE_FILE_STORE": "1",
		"HOME":                home,
		"XDG_CONFIG_HOME":     filepath.Join(home, ".config"),
	}
	if _, _, err := runCommandWithInput(t, server, env, "tok\n", "auth", "login", "--hostname", "bitbucket.org", "--username", "me@example.com", "--with-token", "--no-verify"); err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, _, err := runCommandWithInput(t, server, env, "", "auth", "setup-git", "--hostname", "bitbucket.org"); err != nil {
		t.Fatalf("setup-git: %v", err)
	}
	cmd := exec.Command("git", "config", "--global", "--get", "credential.https://bitbucket.org.helper")
	cmd.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+filepath.Join(home, ".config"))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git config get: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "auth git-credential") {
		t.Fatalf("helper = %q", output)
	}
}

func TestRepoCreateUsesDefaultWorkspace(t *testing.T) {
	var created map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/2.0/repositories/acme/widgets" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
			return
		}
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &created)
		writeJSON(w, `{"slug":"widgets","full_name":"acme/widgets","is_private":true}`)
	})
	out, _, err := runCommand(t, server, envMap{"BK_WORKSPACE": "acme"}, "repo", "create", "widgets", "--description", "Widgets")
	if err != nil {
		t.Fatalf("repo create: %v", err)
	}
	if created["description"] != "Widgets" {
		t.Fatalf("body = %+v", created)
	}
	if !strings.Contains(out, "Created repository acme/widgets") {
		t.Fatalf("output = %q", out)
	}
}

func TestDataCenterRepoEditPayload(t *testing.T) {
	var updated map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/rest/api/1.0/projects/PROJ/repos/app" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
			return
		}
		data, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(data, &updated)
		writeJSON(w, `{"slug":"app","project":{"key":"PROJ"},"public":false,"scmId":"git"}`)
	})
	env := envMap{
		"BK_HOST":        "https://dc.example.com",
		"BK_API_URL":     server.URL + "/rest/api/1.0",
		"BK_TOKEN":       "pat",
		"BK_USERNAME":    "",
		"BK_AUTH_METHOD": "bearer",
	}
	out, _, err := runCommand(t, server, env, "repo", "edit", "-R", "PROJ/app", "--description", "desc", "--private")
	if err != nil {
		t.Fatalf("dc repo edit: %v", err)
	}
	if updated["description"] != "desc" || updated["public"] != false {
		t.Fatalf("body = %+v", updated)
	}
	if _, ok := updated["is_private"]; ok {
		t.Fatalf("cloud field sent to Data Center: %+v", updated)
	}
	if !strings.Contains(out, "Updated repository PROJ/app") {
		t.Fatalf("output = %q", out)
	}
}

func TestPRCreateEditor(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "editor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'Editor Title\\n\\nEditor Body\\n' > \"$1\"\n"), 0o755); err != nil {
		t.Fatalf("write editor: %v", err)
	}
	var created map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets":
			writeJSON(w, `{"slug":"widgets","mainbranch":{"name":"main"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests":
			writeJSON(w, `{"values":[]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests":
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &created)
			writeJSON(w, `{"id":9,"title":"Editor Title","state":"OPEN"}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, envMap{"EDITOR": script}, "pr", "create", "-R", "acme/widgets", "--head", "feature", "--editor")
	if err != nil {
		t.Fatalf("pr create --editor: %v", err)
	}
	if created["title"] != "Editor Title" || created["description"] != "Editor Body" {
		t.Fatalf("body = %+v", created)
	}
	if !strings.Contains(out, "Created pull request #9") {
		t.Fatalf("output = %q", out)
	}
}

func TestPipelineVariableDeleteByKey(t *testing.T) {
	const varUUID = "{var-1}"
	var deletedPath string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/variables":
			writeJSON(w, `{"values":[{"uuid":"`+varUUID+`","key":"FOO","value":"bar"}]}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/variables/"+varUUID:
			deletedPath = r.URL.Path
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "pipeline", "variable", "delete", "FOO", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("pipeline variable delete by key: %v", err)
	}
	if deletedPath == "" || !strings.Contains(out, "Deleted pipeline variable FOO") {
		t.Fatalf("deletedPath = %q, output = %q", deletedPath, out)
	}
}

func TestSnippetWorkspaceInferredFromRemote(t *testing.T) {
	dir := t.TempDir()
	gitCmd := exec.Command("git", "init", "-q")
	gitCmd.Dir = dir
	if out, err := gitCmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	remoteCmd := exec.Command("git", "remote", "add", "origin", "git@bitbucket.org:acme/widgets.git")
	remoteCmd.Dir = dir
	if out, err := remoteCmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote: %v\n%s", err, out)
	}
	t.Chdir(dir)

	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2.0/snippets/acme" {
			t.Errorf("path = %q", r.URL.Path)
			notFound(w)
			return
		}
		writeJSON(w, `{"values":[{"id":1,"title":"Hello"}]}`)
	})
	out, _, err := runCommand(t, server, nil, "snippet", "list")
	if err != nil {
		t.Fatalf("snippet list: %v", err)
	}
	if !strings.Contains(out, "Hello") {
		t.Fatalf("output = %q", out)
	}
}

func TestUpgradeCheck(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/releases/latest" {
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
			return
		}
		writeJSON(w, `{"tag_name":"v9.9.9","assets":[{"name":"checksums.txt","browser_download_url":"https://example.com/checksums.txt"}]}`)
	})
	out, _, err := runCommand(t, server, envMap{"BK_UPGRADE_API_URL": server.URL + "/releases/latest"}, "upgrade", "--check")
	if err != nil {
		t.Fatalf("upgrade --check: %v", err)
	}
	if !strings.Contains(out, "Latest version:  9.9.9") || !strings.Contains(out, "A new release is available: v9.9.9") {
		t.Fatalf("output = %q", out)
	}
}

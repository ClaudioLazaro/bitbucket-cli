package test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func readJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	data, _ := io.ReadAll(r.Body)
	var decoded map[string]any
	if len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Errorf("decode body: %v (%s)", err, data)
		}
	}
	return decoded
}

func TestSourceCommands(t *testing.T) {
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme/widgets/src/main/":
			writeJSON(w, `{"values":[{"type":"commit_file","path":"README.md","size":11},{"type":"commit_directory","path":"src"}]}`)
		case "/2.0/repositories/acme/widgets/src/main/README.md":
			if accept := r.Header.Get("Accept"); accept != "*/*" {
				t.Errorf("raw Accept = %q", accept)
			}
			_, _ = io.WriteString(w, "hello world")
		case "/2.0/repositories/acme/widgets/diff/main..feature":
			_, _ = io.WriteString(w, "diff --git a/a b/a\n")
		case "/2.0/repositories/acme/widgets/patch/main..feature":
			_, _ = io.WriteString(w, "From 0000\n")
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "source", "list", "main", "-R", "acme/widgets")
	if err != nil {
		t.Fatalf("source list: %v", err)
	}
	if !strings.Contains(out, "README.md") || !strings.Contains(out, "dir") {
		t.Fatalf("output = %q", out)
	}
	raw, _, err := runCommand(t, server, nil, "source", "cat", "main", "README.md", "-R", "acme/widgets")
	if err != nil || raw != "hello world" {
		t.Fatalf("source cat = %q err=%v", raw, err)
	}
	diff, _, err := runCommand(t, server, nil, "source", "diff", "main..feature", "-R", "acme/widgets")
	if err != nil || !strings.Contains(diff, "diff --git") {
		t.Fatalf("source diff = %q err=%v", diff, err)
	}
	patch, _, err := runCommand(t, server, nil, "source", "patch", "main..feature", "-R", "acme/widgets")
	if err != nil || !strings.Contains(patch, "From 0000") {
		t.Fatalf("source patch = %q err=%v", patch, err)
	}
}

func TestTagCommands(t *testing.T) {
	var created map[string]any
	var deleted bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/refs/tags":
			writeJSON(w, `{"values":[{"type":"tag","name":"v1.0.0","target":{"hash":"abc123456789"},"message":"release 1"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/refs/tags/v1.0.0":
			writeJSON(w, `{"type":"tag","name":"v1.0.0","target":{"hash":"abc123456789"},"message":"release 1","links":{"html":{"href":"https://bitbucket.org/acme/widgets/src/v1.0.0"}}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/refs/tags":
			created = readJSONBody(t, r)
			writeJSON(w, `{"type":"tag","name":"v1.1.0","target":{"hash":"abc123456789"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/refs/tags/v1.0.0":
			deleted = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "tag", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(out, "v1.0.0") || !strings.Contains(out, "abc12345") {
		t.Fatalf("tag list = %q err=%v", out, err)
	}
	view, _, err := runCommand(t, server, nil, "tag", "view", "v1.0.0", "-R", "acme/widgets")
	if err != nil || !strings.Contains(view, "release 1") || !strings.Contains(view, "abc123456789") {
		t.Fatalf("tag view = %q err=%v", view, err)
	}
	createOut, _, err := runCommand(t, server, nil, "tag", "create", "v1.1.0", "--target", "abc123456789", "--message", "msg", "-R", "acme/widgets")
	if err != nil || !strings.Contains(createOut, "Created tag v1.1.0") {
		t.Fatalf("tag create = %q err=%v", createOut, err)
	}
	target, _ := created["target"].(map[string]any)
	if created["name"] != "v1.1.0" || target["hash"] != "abc123456789" || created["message"] != "msg" {
		t.Fatalf("create body = %+v", created)
	}
	if _, _, err := runCommand(t, server, nil, "tag", "delete", "v1.0.0", "-R", "acme/widgets", "--yes"); err != nil || !deleted {
		t.Fatalf("tag delete err=%v deleted=%v", err, deleted)
	}
}

func TestCommitExtras(t *testing.T) {
	var commentBody, reportBody, annotationBody map[string]any
	var deletedReport, deletedAnnotation, deletedComment bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commits/main":
			writeJSON(w, `{"values":[{"hash":"abcdef1234567890","message":"Add widgets","author":{"display_name":"Alice"},"date":"2026-01-01T00:00:00Z"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abcdef1":
			writeJSON(w, `{"hash":"abcdef1234567890","message":"Add widgets\n\nDetails","author":{"display_name":"Alice"},"date":"2026-01-01T00:00:00Z"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/comments":
			writeJSON(w, `{"values":[{"id":4,"content":{"raw":"hello"},"user":{"display_name":"Alice"},"created_on":"2026-01-01T00:00:00Z"}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/comments":
			commentBody = readJSONBody(t, r)
			writeJSON(w, `{"id":5,"content":{"raw":"new"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/comments/5":
			commentBody = readJSONBody(t, r)
			writeJSON(w, `{"id":5,"content":{"raw":"edited"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/comments/5":
			deletedComment = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports":
			writeJSON(w, `{"values":[{"uuid":"{r1}","title":"CI","report_type":"TEST","result":"PASSED","external_id":"ci","reporter":"bk"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci":
			writeJSON(w, `{"uuid":"{r1}","title":"CI","report_type":"TEST","result":"PASSED","external_id":"ci"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci":
			reportBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{r1}","title":"CI","report_type":"TEST","result":"FAILED","external_id":"ci"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci":
			deletedReport = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci/annotations":
			writeJSON(w, `{"values":[{"uuid":"{a1}","external_id":"lint-1","annotation_type":"CODE_SMELL","path":"src/a.go","line":10,"summary":"bad","severity":"LOW","result":"FAILED"}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci/annotations/lint-1":
			annotationBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{a1}","external_id":"lint-1","annotation_type":"CODE_SMELL","summary":"bad","severity":"LOW","result":"FAILED"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/commit/abc/reports/ci/annotations/lint-1":
			deletedAnnotation = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "commit", "list", "main", "-R", "acme/widgets")
	if err != nil || !strings.Contains(out, "abcdef12") || !strings.Contains(out, "Add widgets") {
		t.Fatalf("commit list = %q err=%v", out, err)
	}
	view, _, err := runCommand(t, server, nil, "commit", "view", "abcdef1", "-R", "acme/widgets")
	if err != nil || !strings.Contains(view, "Details") {
		t.Fatalf("commit view = %q err=%v", view, err)
	}
	comments, _, err := runCommand(t, server, nil, "commit", "comment", "list", "abc", "-R", "acme/widgets")
	if err != nil || !strings.Contains(comments, "hello") {
		t.Fatalf("comment list = %q err=%v", comments, err)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "comment", "add", "abc", "-R", "acme/widgets", "--body", "new"); err != nil {
		t.Fatalf("comment add: %v", err)
	}
	content, _ := commentBody["content"].(map[string]any)
	if content["raw"] != "new" {
		t.Fatalf("comment body = %+v", commentBody)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "comment", "edit", "abc", "5", "-R", "acme/widgets", "--body", "edited"); err != nil {
		t.Fatalf("comment edit: %v", err)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "comment", "delete", "abc", "5", "-R", "acme/widgets", "--yes"); err != nil || !deletedComment {
		t.Fatalf("comment delete err=%v deleted=%v", err, deletedComment)
	}

	reports, _, err := runCommand(t, server, nil, "commit", "report", "list", "abc", "-R", "acme/widgets")
	if err != nil || !strings.Contains(reports, "PASSED") || !strings.Contains(reports, "ci") {
		t.Fatalf("report list = %q err=%v", reports, err)
	}
	reportView, _, err := runCommand(t, server, nil, "commit", "report", "view", "abc", "ci", "-R", "acme/widgets")
	if err != nil || !strings.Contains(reportView, "CI") {
		t.Fatalf("report view = %q err=%v", reportView, err)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "report", "set", "abc", "ci", "-R", "acme/widgets", "--title", "CI", "--report-type", "test", "--result", "failed", "--data", "coverage=80"); err != nil {
		t.Fatalf("report set: %v", err)
	}
	if reportBody["result"] != "FAILED" || reportBody["title"] != "CI" {
		t.Fatalf("report body = %+v", reportBody)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "report", "delete", "abc", "ci", "-R", "acme/widgets", "--yes"); err != nil || !deletedReport {
		t.Fatalf("report delete err=%v deleted=%v", err, deletedReport)
	}

	annotations, _, err := runCommand(t, server, nil, "commit", "annotation", "list", "abc", "ci", "-R", "acme/widgets")
	if err != nil || !strings.Contains(annotations, "CODE_SMELL") || !strings.Contains(annotations, "src/a.go") {
		t.Fatalf("annotation list = %q err=%v", annotations, err)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "annotation", "set", "abc", "ci", "lint-1", "-R", "acme/widgets", "--annotation-type", "code_smell", "--path", "src/a.go", "--line", "10", "--summary", "bad", "--severity", "low", "--result", "failed"); err != nil {
		t.Fatalf("annotation set: %v", err)
	}
	if annotationBody["annotation_type"] != "CODE_SMELL" || annotationBody["severity"] != "LOW" || annotationBody["line"] != float64(10) {
		t.Fatalf("annotation body = %+v", annotationBody)
	}
	if _, _, err := runCommand(t, server, nil, "commit", "annotation", "delete", "abc", "ci", "lint-1", "-R", "acme/widgets", "--yes"); err != nil || !deletedAnnotation {
		t.Fatalf("annotation delete err=%v deleted=%v", err, deletedAnnotation)
	}
}

func TestDeploymentCommands(t *testing.T) {
	const deploymentUUID = "{dep-1}"
	const envUUID = "{env-1}"
	const varUUID = "{var-1}"
	var envBody, varBody map[string]any
	var deletedEnv, deletedVar bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/deployments":
			writeJSON(w, `{"values":[{"uuid":"`+deploymentUUID+`","state":{"name":"COMPLETED","status":{"name":"SUCCESSFUL"},"start_date":"2026-01-01T00:00:00Z"},"environment":{"uuid":"`+envUUID+`","name":"staging"},"release":{"uuid":"{rel-1}","name":"v1.0","created_on":"2026-01-01T00:00:00Z"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/deployments/"+deploymentUUID:
			writeJSON(w, `{"uuid":"`+deploymentUUID+`","state":{"name":"COMPLETED","status":{"name":"SUCCESSFUL"},"url":"https://example.com/deploy"},"environment":{"uuid":"`+envUUID+`","name":"staging"},"release":{"uuid":"{rel-1}","name":"v1.0"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/environments":
			writeJSON(w, `{"values":[{"uuid":"`+envUUID+`","name":"staging"}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/environments":
			envBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{env-2}","name":"production"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/environments/"+envUUID:
			deletedEnv = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/deployments_config/environments/"+envUUID+"/variables":
			writeJSON(w, `{"values":[{"uuid":"`+varUUID+`","key":"API_URL","value":"https://api","secured":false}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/deployments_config/environments/"+envUUID+"/variables/"+varUUID:
			varBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+varUUID+`","key":"API_URL","value":"https://api2","secured":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/deployments_config/environments/"+envUUID+"/variables":
			varBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{var-2}","key":"NEW","value":"x","secured":false}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/deployments_config/environments/"+envUUID+"/variables/"+varUUID:
			deletedVar = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	out, _, err := runCommand(t, server, nil, "deployment", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(out, "staging") || !strings.Contains(out, "SUCCESSFUL") {
		t.Fatalf("deployment list = %q err=%v", out, err)
	}
	view, _, err := runCommand(t, server, nil, "deployment", "view", deploymentUUID, "-R", "acme/widgets")
	if err != nil || !strings.Contains(view, "https://example.com/deploy") {
		t.Fatalf("deployment view = %q err=%v", view, err)
	}
	envs, _, err := runCommand(t, server, nil, "deployment", "environment", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(envs, "staging") {
		t.Fatalf("environment list = %q err=%v", envs, err)
	}
	if _, _, err := runCommand(t, server, nil, "deployment", "environment", "create", "production", "-R", "acme/widgets"); err != nil || envBody["name"] != "production" {
		t.Fatalf("environment create err=%v body=%+v", err, envBody)
	}
	if _, _, err := runCommand(t, server, nil, "deployment", "environment", "delete", envUUID, "-R", "acme/widgets", "--yes"); err != nil || !deletedEnv {
		t.Fatalf("environment delete err=%v deleted=%v", err, deletedEnv)
	}
	varsOut, _, err := runCommand(t, server, nil, "deployment", "variable", "list", "-R", "acme/widgets", "--environment", envUUID)
	if err != nil || !strings.Contains(varsOut, "API_URL") {
		t.Fatalf("variable list = %q err=%v", varsOut, err)
	}
	if _, _, err := runCommand(t, server, nil, "deployment", "variable", "set", "API_URL", "https://api2", "-R", "acme/widgets", "--environment", envUUID, "--secured"); err != nil {
		t.Fatalf("variable set update: %v", err)
	}
	if varBody["value"] != "https://api2" || varBody["secured"] != true {
		t.Fatalf("variable update body = %+v", varBody)
	}
	if _, _, err := runCommand(t, server, nil, "deployment", "variable", "set", "NEW", "x", "-R", "acme/widgets", "--environment", envUUID); err != nil {
		t.Fatalf("variable set create: %v", err)
	}
	if _, _, err := runCommand(t, server, nil, "deployment", "variable", "delete", "API_URL", "-R", "acme/widgets", "--environment", envUUID, "--yes"); err != nil || !deletedVar {
		t.Fatalf("variable delete err=%v deleted=%v", err, deletedVar)
	}
}

func TestBranchModelReviewersAndPermissions(t *testing.T) {
	var permissionBody map[string]any
	var deletedReviewer, deletedPermission, deletedGroupPermission bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/branching-model":
			writeJSON(w, `{"branch_types":[{"kind":"feature","prefix":"feature/"},{"kind":"release","prefix":"release/"}],"development":{"name":"main","use_mainbranch":true},"production":{"name":"release/*"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/branching-model/settings":
			writeJSON(w, `{"branch_types":[{"kind":"feature","enabled":true,"prefix":"feature/"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/effective-branching-model":
			writeJSON(w, `{"branch_types":[{"kind":"feature","prefix":"feature/"}],"development":{"name":"develop","use_mainbranch":false}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/default-reviewers":
			writeJSON(w, `{"values":[{"display_name":"Alice","uuid":"{u-1}","nickname":"alice"}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/default-reviewers/alice":
			writeJSON(w, `{"display_name":"Alice","uuid":"{u-1}"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/default-reviewers/alice":
			deletedReviewer = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/users":
			writeJSON(w, `{"values":[{"type":"repository_user_permission","permission":"write","user":{"display_name":"Alice","uuid":"{u-1}"}}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/groups":
			writeJSON(w, `{"values":[{"type":"repository_group_permission","permission":"read","group":{"slug":"devs","name":"Developers"}}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/users/{u-1}":
			permissionBody = readJSONBody(t, r)
			writeJSON(w, `{"type":"repository_user_permission","permission":"admin","user":{"display_name":"Alice","uuid":"{u-1}"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/users/{u-1}":
			deletedPermission = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/groups/devs":
			permissionBody = readJSONBody(t, r)
			writeJSON(w, `{"type":"repository_group_permission","permission":"admin","group":{"slug":"devs"}}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/permissions-config/groups/devs":
			deletedGroupPermission = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	model, _, err := runCommand(t, server, nil, "branch", "model", "-R", "acme/widgets")
	if err != nil || !strings.Contains(model, "feature") || !strings.Contains(model, "main branch") {
		t.Fatalf("branch model = %q err=%v", model, err)
	}
	settings, _, err := runCommand(t, server, nil, "branch", "model", "--settings", "-R", "acme/widgets")
	if err != nil || !strings.Contains(settings, "feature") {
		t.Fatalf("branch model --settings = %q err=%v", settings, err)
	}
	effective, _, err := runCommand(t, server, nil, "branch", "model", "--effective", "-R", "acme/widgets")
	if err != nil || !strings.Contains(effective, "develop") {
		t.Fatalf("branch model --effective = %q err=%v", effective, err)
	}
	reviewers, _, err := runCommand(t, server, nil, "repo", "default-reviewer", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(reviewers, "Alice") {
		t.Fatalf("reviewer list = %q err=%v", reviewers, err)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "default-reviewer", "add", "alice", "-R", "acme/widgets"); err != nil {
		t.Fatalf("reviewer add: %v", err)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "default-reviewer", "remove", "alice", "-R", "acme/widgets", "--yes"); err != nil || !deletedReviewer {
		t.Fatalf("reviewer remove err=%v deleted=%v", err, deletedReviewer)
	}
	perms, _, err := runCommand(t, server, nil, "repo", "permission", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(perms, "write") {
		t.Fatalf("permission list = %q err=%v", perms, err)
	}
	groups, _, err := runCommand(t, server, nil, "repo", "permission", "list", "--group", "-R", "acme/widgets")
	if err != nil || !strings.Contains(groups, "devs") {
		t.Fatalf("group permission list = %q err=%v", groups, err)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "permission", "set", "{u-1}", "--permission", "admin", "-R", "acme/widgets"); err != nil || permissionBody["permission"] != "admin" {
		t.Fatalf("permission set err=%v body=%+v", err, permissionBody)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "permission", "set", "devs", "--permission", "admin", "--group", "-R", "acme/widgets"); err != nil {
		t.Fatalf("group permission set: %v", err)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "permission", "remove", "{u-1}", "-R", "acme/widgets", "--yes"); err != nil || !deletedPermission {
		t.Fatalf("permission remove err=%v deleted=%v", err, deletedPermission)
	}
	if _, _, err := runCommand(t, server, nil, "repo", "permission", "remove", "devs", "--group", "-R", "acme/widgets", "--yes"); err != nil || !deletedGroupPermission {
		t.Fatalf("group permission remove err=%v deleted=%v", err, deletedGroupPermission)
	}
}

func TestMergeQueueSchedulesAndWorkspaceVariables(t *testing.T) {
	const queueUUID = "{q-1}"
	const scheduleUUID = "{s-1}"
	const varUUID = "{v-1}"
	var scheduleBody, varBody map[string]any
	var removedQueueItem, deletedSchedule, deletedVar bool
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/merge-queues":
			if target := r.URL.Query().Get("target_branch"); target != "" && target != "main" {
				t.Errorf("target_branch = %q", target)
			}
			writeJSON(w, `{"values":[{"uuid":"`+queueUUID+`","name":"main queue","state":"ACTIVE"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/merge-queues/"+queueUUID+"/queue":
			writeJSON(w, `{"values":[{"type":"queued_pullrequest","status":"QUEUED","rank":1,"pullrequest":{"id":7,"title":"Add widgets","state":"OPEN","source":{"branch":{"name":"feature"}},"updated_on":"2026-01-01T00:00:00Z"}}]}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/merge-queues/"+queueUUID+"/queue/7":
			removedQueueItem = true
			w.WriteHeader(http.StatusAccepted)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7":
			writeJSON(w, `{"id":7,"title":"Add widgets","state":"OPEN"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pullrequests/7/merge":
			w.WriteHeader(http.StatusAccepted)
			w.Header().Set("Location", "https://api.bitbucket.org/2.0/task-status/123")
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/schedules":
			writeJSON(w, `{"values":[{"uuid":"`+scheduleUUID+`","enabled":true,"cron_pattern":"0 0 12 * * ? *","target":{"ref_type":"branch","ref_name":"main"},"updated_on":"2026-01-01T00:00:00Z"}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/schedules":
			scheduleBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{s-2}","enabled":true,"cron_pattern":"0 0 12 * * ? *","target":{"ref_type":"branch","ref_name":"main"}}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/schedules/"+scheduleUUID:
			scheduleBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+scheduleUUID+`","enabled":false}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/repositories/acme/widgets/pipelines_config/schedules/"+scheduleUUID:
			deletedSchedule = true
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/variables":
			writeJSON(w, `{"values":[{"uuid":"`+varUUID+`","key":"GLOBAL","value":"one","secured":false}]}`)
		case r.Method == http.MethodPut && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/variables/"+varUUID:
			varBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"`+varUUID+`","key":"GLOBAL","value":"two","secured":false}`)
		case r.Method == http.MethodPost && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/variables":
			varBody = readJSONBody(t, r)
			writeJSON(w, `{"uuid":"{v-2}","key":"NEW","value":"x","secured":false}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/2.0/workspaces/acme/pipelines-config/variables/"+varUUID:
			deletedVar = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	queues, _, err := runCommand(t, server, nil, "pr", "queue", "list", "--branch", "main", "-R", "acme/widgets")
	if err != nil || !strings.Contains(queues, "main queue") || !strings.Contains(queues, "ACTIVE") {
		t.Fatalf("queue list = %q err=%v", queues, err)
	}
	items, _, err := runCommand(t, server, nil, "pr", "queue", "items", queueUUID, "-R", "acme/widgets")
	if err != nil || !strings.Contains(items, "Add widgets") || !strings.Contains(items, "QUEUED") {
		t.Fatalf("queue items = %q err=%v", items, err)
	}
	if _, _, err := runCommand(t, server, nil, "pr", "queue", "remove", queueUUID, "7", "-R", "acme/widgets", "--yes"); err != nil || !removedQueueItem {
		t.Fatalf("queue remove err=%v removed=%v", err, removedQueueItem)
	}
	mergeOut, _, err := runCommand(t, server, nil, "pr", "merge", "7", "-R", "acme/widgets")
	if err != nil || !strings.Contains(mergeOut, "Queued pull request #7 for merge") {
		t.Fatalf("queued merge = %q err=%v", mergeOut, err)
	}

	schedules, _, err := runCommand(t, server, nil, "pipeline", "schedule", "list", "-R", "acme/widgets")
	if err != nil || !strings.Contains(schedules, "0 0 12 * * ? *") || !strings.Contains(schedules, "main") {
		t.Fatalf("schedule list = %q err=%v", schedules, err)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "schedule", "create", "-R", "acme/widgets", "--branch", "main", "--cron", "0 0 12 * * ? *"); err != nil {
		t.Fatalf("schedule create: %v", err)
	}
	target, _ := scheduleBody["target"].(map[string]any)
	if target["ref_name"] != "main" || scheduleBody["cron_pattern"] != "0 0 12 * * ? *" {
		t.Fatalf("schedule body = %+v", scheduleBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "schedule", "disable", scheduleUUID, "-R", "acme/widgets"); err != nil || scheduleBody["enabled"] != false {
		t.Fatalf("schedule disable err=%v body=%+v", err, scheduleBody)
	}
	if _, _, err := runCommand(t, server, nil, "pipeline", "schedule", "delete", scheduleUUID, "-R", "acme/widgets", "--yes"); err != nil || !deletedSchedule {
		t.Fatalf("schedule delete err=%v deleted=%v", err, deletedSchedule)
	}
	wsVars, _, err := runCommand(t, server, nil, "workspace", "variable", "list", "acme")
	if err != nil || !strings.Contains(wsVars, "GLOBAL") {
		t.Fatalf("workspace variable list = %q err=%v", wsVars, err)
	}
	if _, _, err := runCommand(t, server, nil, "workspace", "variable", "set", "GLOBAL", "two", "--workspace", "acme"); err != nil || varBody["value"] != "two" {
		t.Fatalf("workspace variable set err=%v body=%+v", err, varBody)
	}
	if _, _, err := runCommand(t, server, nil, "workspace", "variable", "delete", "GLOBAL", "--workspace", "acme", "--yes"); err != nil || !deletedVar {
		t.Fatalf("workspace variable delete err=%v deleted=%v", err, deletedVar)
	}
}

func TestDataCenterCommitStatuses(t *testing.T) {
	var created map[string]any
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/rest/build-status/1.0/commits/abc":
			writeJSON(w, `{"values":[{"key":"CI","name":"build","state":"SUCCESSFUL","url":"https://ci.example.com","dateAdded":1700000000000}],"isLastPage":true}`)
		case r.Method == http.MethodPost && r.URL.Path == "/rest/build-status/1.0/commits/abc":
			created = readJSONBody(t, r)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			notFound(w)
		}
	})
	env := dcEnv(server.URL, nil)
	out, _, err := runCommand(t, server, env, "commit", "status", "list", "abc", "-R", "PROJ/app")
	if err != nil || !strings.Contains(out, "SUCCESSFUL") {
		t.Fatalf("dc status list = %q err=%v", out, err)
	}
	createOut, _, err := runCommand(t, server, env, "commit", "status", "create", "abc", "-R", "PROJ/app", "--key", "CI", "--state", "successful", "--url", "https://ci.example.com")
	if err != nil || !strings.Contains(createOut, "Reported status CI") {
		t.Fatalf("dc status create = %q err=%v", createOut, err)
	}
	if created["state"] != "SUCCESSFUL" || created["key"] != "CI" {
		t.Fatalf("created = %+v", created)
	}
}

package test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBinaryEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping binary build in -short mode")
	}

	bin := filepath.Join(t.TempDir(), "bk")
	build := exec.Command("go", "build", "-o", bin, "../cmd/bk")
	build.Stderr = os.Stderr
	if output, err := build.Output(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, output)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/2.0/repositories/acme":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"values":[{"slug":"widgets","full_name":"acme/widgets","is_private":true}]}`)
		case "/2.0/repositories/acme/widgets/pullrequests/9":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":9,"state":"OPEN","source":{"branch":{"name":"feature"}},"destination":{"branch":{"name":"main"}}}`)
		case "/2.0/repositories/acme/widgets/pullrequests/9/statuses":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"values":[{"key":"CI","name":"build","state":"FAILED"}]}`)
		case "/2.0/repositories/acme/widgets/pullrequests/10":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":10,"state":"OPEN","source":{"branch":{"name":"feature"}},"destination":{"branch":{"name":"main"}}}`)
		case "/2.0/repositories/acme/widgets/pullrequests/10/statuses":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"values":[{"key":"CI","name":"build","state":"INPROGRESS"}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"message":"not found"}}`)
		}
	}))
	defer server.Close()

	configDir := t.TempDir()
	run := func(args ...string) (string, string, int) {
		cmd := exec.Command(bin, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		cmd.Env = append(os.Environ(),
			"BK_CONFIG_DIR="+configDir,
			"BK_HOST=bitbucket.org",
			"BK_TOKEN=token",
			"BK_USERNAME=me@example.com",
			"BK_AUTH_METHOD=basic",
			"BK_API_URL="+server.URL+"/2.0",
		)
		err := cmd.Run()
		code := 0
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
			} else {
				t.Fatalf("run %v: %v", args, err)
			}
		}
		return stdout.String(), stderr.String(), code
	}

	stdout, stderr, code := run("version")
	if code != 0 || !strings.Contains(stdout, "bk version") {
		t.Fatalf("version: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = run("repo", "list", "acme")
	if code != 0 || !strings.Contains(stdout, "widgets") {
		t.Fatalf("repo list: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = run("pr", "checks", "9", "-R", "acme/widgets")
	if code != 1 {
		t.Fatalf("pr checks: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "FAILED") {
		t.Fatalf("pr checks output = %q", stdout)
	}

	stdout, stderr, code = run("pr", "checks", "10", "-R", "acme/widgets")
	if code != 8 {
		t.Fatalf("pr checks pending: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = run("repo", "list", "acme", "--json", "--jq", ".[].slug")
	if code != 0 || stdout != "widgets\n" {
		t.Fatalf("repo list --jq: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	extDir := filepath.Join(configDir, "extensions", "bk-hello")
	if err := os.MkdirAll(extDir, 0o755); err != nil {
		t.Fatalf("mkdir extension: %v", err)
	}
	extScript := "#!/bin/sh\nprintf 'hello %s' \"$*\"\n"
	if err := os.WriteFile(filepath.Join(extDir, "bk-hello"), []byte(extScript), 0o755); err != nil {
		t.Fatalf("write extension: %v", err)
	}
	stdout, stderr, code = run("hello", "world")
	if code != 0 || stdout != "hello world" {
		t.Fatalf("extension dispatch: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	failDir := filepath.Join(configDir, "extensions", "bk-fail")
	if err := os.MkdirAll(failDir, 0o755); err != nil {
		t.Fatalf("mkdir failing extension: %v", err)
	}
	if err := os.WriteFile(filepath.Join(failDir, "bk-fail"), []byte("#!/bin/sh\nexit 5\n"), 0o755); err != nil {
		t.Fatalf("write failing extension: %v", err)
	}
	_, _, code = run("fail")
	if code != 5 {
		t.Fatalf("failing extension exit code = %d, want 5", code)
	}

	mcpInput := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"repo_list","arguments":{"workspace":"acme"}}}`,
	}, "\n") + "\n"
	mcpCmd := exec.Command(bin, "mcp", "serve", "--read-only")
	mcpCmd.Stdin = strings.NewReader(mcpInput)
	var mcpOut, mcpErr bytes.Buffer
	mcpCmd.Stdout = &mcpOut
	mcpCmd.Stderr = &mcpErr
	mcpCmd.Env = append(os.Environ(),
		"BK_CONFIG_DIR="+configDir,
		"BK_HOST=bitbucket.org",
		"BK_TOKEN=token",
		"BK_USERNAME=me@example.com",
		"BK_AUTH_METHOD=basic",
		"BK_API_URL="+server.URL+"/2.0",
	)
	if err := mcpCmd.Run(); err != nil {
		t.Fatalf("mcp serve: %v\n%s", err, mcpErr.String())
	}
	if !strings.Contains(mcpOut.String(), `"protocolVersion":"2024-11-05"`) || !strings.Contains(mcpOut.String(), "widgets") {
		t.Fatalf("mcp output = %q", mcpOut.String())
	}

	stdout, stderr, code = run("--help")
	if code != 0 || !strings.Contains(stdout, "Available Commands") {
		t.Fatalf("help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

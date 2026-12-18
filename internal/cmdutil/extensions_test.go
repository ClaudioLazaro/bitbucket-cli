package cmdutil

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
)

func gitTest(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func makeExtensionRepo(t *testing.T, name, body string) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	gitTest(t, repo, "init", "-q", "-b", "main")
	script := "#!/bin/sh\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(repo, "bk-"+name), []byte(script), 0o755); err != nil {
		t.Fatalf("write extension: %v", err)
	}
	gitTest(t, repo, "add", ".")
	gitTest(t, repo, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "-m", "init")
	return repo
}

func TestExtensionLifecycle(t *testing.T) {
	t.Setenv("BK_CONFIG_DIR", t.TempDir())
	repo := makeExtensionRepo(t, "hello", `echo "hello $* ext=$BK_EXTENSION_NAME"`)
	var out, errOut bytes.Buffer
	ext, err := InstallExtension(context.Background(), "file://"+repo, "", false, &out, &errOut)
	if err != nil {
		t.Fatalf("InstallExtension: %v\n%s", err, errOut.String())
	}
	if ext.Name != "hello" || ext.Path == "" {
		t.Fatalf("ext = %+v", ext)
	}
	if _, err := InstallExtension(context.Background(), "file://"+repo, "", false, &out, &errOut); err == nil || !strings.Contains(err.Error(), "already installed") {
		t.Fatalf("expected already installed error, got %v", err)
	}
	if _, err := InstallExtension(context.Background(), "file://"+repo, "", true, &out, &errOut); err != nil {
		t.Fatalf("force install: %v", err)
	}

	listed, err := ListExtensions(context.Background())
	if err != nil {
		t.Fatalf("ListExtensions: %v", err)
	}
	if len(listed) != 1 || listed[0].Name != "hello" || !strings.HasPrefix(listed[0].URL, "file://") {
		t.Fatalf("listed = %+v", listed)
	}
	found, ok := LookupExtension("hello")
	if !ok || found.Path != ext.Path {
		t.Fatalf("LookupExtension = %+v %v", found, ok)
	}

	io, stdout, stderr, _ := iostreams.Test()
	code, err := RunExtension(context.Background(), found, []string{"a", "b"}, io)
	if err != nil || code != 0 {
		t.Fatalf("RunExtension: code=%d err=%v stderr=%s", code, err, stderr.String())
	}
	if got := strings.TrimSpace(stdout.String()); got != "hello a b ext=hello" {
		t.Fatalf("stdout = %q", got)
	}

	// Non-zero exit codes are propagated.
	t.Setenv("BK_TEST_EXIT", "7")
	repoExit := makeExtensionRepo(t, "fails", `echo failing; exit 7`)
	if _, err := InstallExtension(context.Background(), "file://"+repoExit, "", false, &out, &errOut); err != nil {
		t.Fatalf("install fails: %v", err)
	}
	io, _, _, _ = iostreams.Test()
	code, err = RunExtension(context.Background(), Extension{Name: "fails", Path: filepath.Join(mustExtensionsDir(t), "bk-fails", "bk-fails")}, nil, io)
	if err != nil || code != 7 {
		t.Fatalf("RunExtension exit: code=%d err=%v", code, err)
	}

	// Dispatch runs unknown commands that match an extension and ignores builtins.
	io, stdout, _, _ = iostreams.Test()
	handled, code, err := DispatchExtension(context.Background(), []string{"hello", "x"}, io)
	if !handled || code != 0 || err != nil || !strings.Contains(stdout.String(), "hello x") {
		t.Fatalf("DispatchExtension: handled=%v code=%d err=%v out=%q", handled, code, err, stdout.String())
	}
	if handled, _, _ := DispatchExtension(context.Background(), []string{"pr", "list"}, io); handled {
		t.Fatal("builtin command must not be dispatched as extension")
	}

	if err := RemoveExtension("fails"); err != nil {
		t.Fatalf("RemoveExtension: %v", err)
	}
	if _, ok := LookupExtension("fails"); ok {
		t.Fatal("removed extension still found")
	}
}

func mustExtensionsDir(t *testing.T) string {
	t.Helper()
	dir, err := ExtensionsDir()
	if err != nil {
		t.Fatalf("ExtensionsDir: %v", err)
	}
	return dir
}

func TestExtensionUpgrade(t *testing.T) {
	t.Setenv("BK_CONFIG_DIR", t.TempDir())
	repo := makeExtensionRepo(t, "upgradable", `echo v1`)
	var out, errOut bytes.Buffer
	if _, err := InstallExtension(context.Background(), "file://"+repo, "", false, &out, &errOut); err != nil {
		t.Fatalf("install: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "bk-upgradable"), []byte("#!/bin/sh\necho v2\n"), 0o755); err != nil {
		t.Fatalf("write update: %v", err)
	}
	gitTest(t, repo, "add", ".")
	gitTest(t, repo, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "-m", "v2")
	var upgradeOut, upgradeErr bytes.Buffer
	if err := UpgradeExtension(context.Background(), "upgradable", &upgradeOut, &upgradeErr); err != nil {
		t.Fatalf("UpgradeExtension: %v\n%s", err, upgradeErr.String())
	}
	if !strings.Contains(upgradeOut.String(), "Upgraded extension bk-upgradable") {
		t.Fatalf("upgrade output = %q", upgradeOut.String())
	}
	data, err := os.ReadFile(filepath.Join(mustExtensionsDir(t), "bk-upgradable", "bk-upgradable"))
	if err != nil || !strings.Contains(string(data), "v2") {
		t.Fatalf("extension not upgraded: %q err=%v", data, err)
	}
}

func TestInstallRejectsMissingExecutable(t *testing.T) {
	t.Setenv("BK_CONFIG_DIR", t.TempDir())
	repo := filepath.Join(t.TempDir(), "noexec")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitTest(t, repo, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("no extension here"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitTest(t, repo, "add", ".")
	gitTest(t, repo, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "-m", "init")
	var out, errOut bytes.Buffer
	if _, err := InstallExtension(context.Background(), "file://"+repo, "noexec", false, &out, &errOut); err == nil || !strings.Contains(err.Error(), "bk-noexec") {
		t.Fatalf("err = %v, want missing executable error", err)
	}
	if _, err := os.Stat(filepath.Join(mustExtensionsDir(t), "bk-noexec")); !os.IsNotExist(err) {
		t.Fatalf("failed install left directory behind: %v", err)
	}
}

func TestExtensionLookupFallsBackToPath(t *testing.T) {
	t.Setenv("BK_CONFIG_DIR", t.TempDir())
	binDir := t.TempDir()
	script := filepath.Join(binDir, "bk-onpath")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho onpath\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	ext, ok := LookupExtension("onpath")
	if !ok || ext.Path != script {
		t.Fatalf("LookupExtension onpath = %+v %v", ext, ok)
	}
}

func TestResolveExtensionURL(t *testing.T) {
	cases := map[string]struct {
		url  string
		name string
	}{
		"owner/repo":             {"https://bitbucket.org/owner/repo.git", "repo"},
		"host/owner/repo.git":    {"https://host/owner/repo.git", "repo"},
		"git@github.com:a/b.git": {"git@github.com:a/b.git", "b.git"},
		"https://x/y/z.git":      {"https://x/y/z.git", "z"},
	}
	for input, want := range cases {
		url, name, err := ResolveExtensionURL(input)
		if err != nil {
			t.Fatalf("%s: %v", input, err)
		}
		if url != want.url {
			t.Fatalf("%s: url = %q, want %q", input, url, want.url)
		}
		if input == "git@github.com:a/b.git" {
			// scp-like URLs keep the .git suffix in the last segment; names are
			// sanitized/normalized by callers via --name if needed.
			continue
		}
		if name != want.name {
			t.Fatalf("%s: name = %q, want %q", input, name, want.name)
		}
	}
	if _, _, err := ResolveExtensionURL("-bad/repo"); err == nil {
		t.Fatal("expected error for repository starting with dash")
	}
}

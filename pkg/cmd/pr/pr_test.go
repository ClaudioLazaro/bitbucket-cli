package pr

import "testing"

func TestParsePullRequestTemplate(t *testing.T) {
	title, body := parsePullRequestTemplate("Title\n\nBody line 1\nBody line 2\n")
	if title != "Title" || body != "Body line 1\nBody line 2" {
		t.Fatalf("title = %q body = %q", title, body)
	}
	title, body = parsePullRequestTemplate("\n\nBody only\n")
	if title != "" || body != "Body only" {
		t.Fatalf("empty title case: title = %q body = %q", title, body)
	}
	title, body = parsePullRequestTemplate("Only title")
	if title != "Only title" || body != "" {
		t.Fatalf("title only: title = %q body = %q", title, body)
	}
}

func TestDiffFileNames(t *testing.T) {
	diff := []byte("diff --git a/src/a.go b/src/a.go\n--- a/src/a.go\n+++ b/src/a.go\n" +
		"diff --git a/with space.txt b/with space.txt\n")
	names := diffFileNames(diff)
	if len(names) != 2 || names[0] != "src/a.go" || names[1] != "with space.txt" {
		t.Fatalf("names = %v", names)
	}
}

func TestSanitizeRemoteName(t *testing.T) {
	if got := sanitizeRemoteName("Acme Corp"); got != "acme-corp" {
		t.Fatalf("got = %q", got)
	}
	if got := sanitizeRemoteName("..."); got != "fork" {
		t.Fatalf("got = %q", got)
	}
}

package git

import (
	"context"
	"os"
	"testing"
)

func TestParseRemoteURLWithContextPathAndPorts(t *testing.T) {
	tests := []struct {
		raw   string
		host  string
		owner string
		slug  string
	}{
		{"https://dc.example.com/bitbucket/projects/PROJ/repos/widgets", "dc.example.com", "PROJ", "widgets"},
		{"https://dc.example.com/bitbucket/scm/PROJ/widgets.git", "dc.example.com", "PROJ", "widgets"},
		{"ssh://git@dc.example.com:7999/bitbucket/scm/PROJ/widgets.git", "dc.example.com:7999", "PROJ", "widgets"},
		{"ssh://git@dc.example.com:7999/bitbucket/projects/PROJ/repos/widgets.git", "dc.example.com:7999", "PROJ", "widgets"},
	}
	for _, test := range tests {
		host, owner, slug, ok := ParseRemoteURL(test.raw)
		if !ok {
			t.Fatalf("%s: not parsed", test.raw)
		}
		if host != test.host || owner != test.owner || slug != test.slug {
			t.Fatalf("%s: got (%q, %q, %q), want (%q, %q, %q)", test.raw, host, owner, slug, test.host, test.owner, test.slug)
		}
	}
}

func TestStripPortIPv6(t *testing.T) {
	tests := map[string]string{
		"dc.example.com:7999": "dc.example.com",
		"dc.example.com":      "dc.example.com",
		"2001:db8::1":         "2001:db8::1",
		"[2001:db8::1]":       "2001:db8::1",
		"[2001:db8::1]:7999":  "2001:db8::1",
	}
	for input, want := range tests {
		if got := stripPort(input); got != want {
			t.Fatalf("stripPort(%q) = %q, want %q", input, got, want)
		}
	}
	if hostMatches("2001:db8::1", "2001:db8::2") {
		t.Fatal("different IPv6 hosts must not match")
	}
	if !hostMatches("[2001:db8::1]:7999", "[2001:db8::1]") {
		t.Fatal("IPv6 host with SSH port must match bracketed address")
	}
}

func TestHostMatchesIgnoresPorts(t *testing.T) {
	if !hostMatches("dc.example.com:7999", "dc.example.com") {
		t.Fatal("SSH port 7999 must match the configured host without port")
	}
	if hostMatches("other.example.com:7999", "dc.example.com") {
		t.Fatal("different hosts must not match")
	}
}

func TestRepoFromRemotesDataCenterSSH(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "remote", "add", "origin", "ssh://git@dc.example.com:7999/PROJ/widgets.git")
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer os.Chdir(oldDir)

	ref, err := RepoFromRemotes(context.Background(), "dc.example.com")
	if err != nil {
		t.Fatalf("RepoFromRemotes: %v", err)
	}
	if ref.Owner != "PROJ" || ref.Slug != "widgets" {
		t.Fatalf("ref = %+v", ref)
	}
}

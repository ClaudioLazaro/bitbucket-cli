package auth

import (
	"os"
	"testing"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

func TestFileStoreRoundTripAndPermissions(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	store.ForceFile = true
	cred := Credential{Token: "tok", Username: "me@example.com", Method: config.AuthBasic}
	backend, err := store.Set("bitbucket.org", cred)
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if backend != "file" {
		t.Fatalf("backend = %q, want file", backend)
	}
	info, err := os.Stat(store.FilePath())
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %v", info.Mode().Perm())
	}
	got, source, err := store.Get("bitbucket.org")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if source != "file" || got.Token != "tok" || got.Username != "me@example.com" {
		t.Fatalf("got = %+v source = %q", got, source)
	}
	updated := Credential{Token: "tok2", Method: config.AuthBearer}
	if _, err := store.Set("bitbucket.org", updated); err != nil {
		t.Fatalf("Set update: %v", err)
	}
	got, _, _ = store.Get("bitbucket.org")
	if got.Token != "tok2" || got.Username != "" {
		t.Fatalf("updated = %+v", got)
	}
	if err := store.Delete("bitbucket.org"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, _, _ = store.Get("bitbucket.org")
	if got.Token != "" {
		t.Fatalf("credential not deleted: %+v", got)
	}
}

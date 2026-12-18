package test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/auth"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/cmdutil"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/iostreams"
	"github.com/ClaudioLazaro/bitbucket-cli/pkg/cmd/root"
)

func runOAuthCLI(t *testing.T, browser func(string) error, stdin string, args ...string) (string, string, error) {
	t.Helper()
	streams, out, errOut, in := iostreams.Test()
	_, _ = in.WriteString(stdin)
	f := cmdutil.NewFactory(streams)
	f.Browser = browser
	cmd := root.NewCmdRoot(f)
	cmd.SetOut(streams.Out)
	cmd.SetErr(streams.ErrOut)
	cmd.SetArgs(args)
	err := cmd.ExecuteContext(context.Background())
	return out.String(), errOut.String(), err
}

func TestOAuthLoginRefreshAndAutoRefresh(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	tokens := map[string][2]string{
		"code-1":    {"access-1", "refresh-1"},
		"refresh-1": {"access-2", "refresh-2"},
		"refresh-2": {"access-3", "refresh-3"},
	}
	var lastAuth string
	server := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/token":
			user, pass, ok := r.BasicAuth()
			if !ok || user != "cid" || pass != "sec" {
				t.Errorf("token basic auth = %q/%q/%v", user, pass, ok)
			}
			_ = r.ParseForm()
			var key string
			switch r.Form.Get("grant_type") {
			case "authorization_code":
				if r.Form.Get("code") != "code-1" {
					t.Errorf("code = %q", r.Form.Get("code"))
				}
				key = "code-1"
			case "refresh_token":
				key = r.Form.Get("refresh_token")
			default:
				t.Errorf("grant_type = %q", r.Form.Get("grant_type"))
			}
			mu.Lock()
			pair, ok := tokens[key]
			if ok && r.Form.Get("grant_type") == "refresh_token" {
				// Rotate the mapping so a refresh token can only be used once.
				tokens[key] = [2]string{"used", "used"}
			}
			mu.Unlock()
			if !ok || pair[0] == "used" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
				return
			}
			payload, _ := json.Marshal(map[string]any{
				"access_token":  pair[0],
				"refresh_token": pair[1],
				"expires_in":    3600,
				"scopes":        "repository pullrequest",
			})
			_, _ = w.Write(payload)
		case "/2.0/user":
			lastAuth = r.Header.Get("Authorization")
			if lastAuth != "Bearer access-1" && lastAuth != "Bearer access-3" {
				t.Errorf("user Authorization = %q", lastAuth)
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":{"message":"bad token"}}`)
				return
			}
			writeJSON(w, `{"display_name":"Me","uuid":"{u-1}"}`)
		case "/2.0/repositories/acme":
			lastAuth = r.Header.Get("Authorization")
			if lastAuth != "Bearer access-3" {
				t.Errorf("repo Authorization = %q, want refreshed access-3", lastAuth)
			}
			writeJSON(w, `{"values":[{"slug":"widgets","full_name":"acme/widgets"}]}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			notFound(w)
		}
	})
	t.Setenv("BK_CONFIG_DIR", dir)
	t.Setenv("BK_FORCE_FILE_STORE", "1")
	t.Setenv("BK_HOST", "bitbucket.org")
	t.Setenv("BK_API_URL", server.URL+"/2.0")
	t.Setenv("BK_OAUTH_AUTHORIZE_URL", server.URL+"/oauth/authorize")
	t.Setenv("BK_OAUTH_TOKEN_URL", server.URL+"/oauth/token")
	t.Setenv("BK_TOKEN", "")
	t.Setenv("BK_USERNAME", "")
	t.Setenv("BK_AUTH_METHOD", "")

	browser := func(authURL string) error {
		parsed, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		query := parsed.Query()
		if query.Get("client_id") != "cid" || query.Get("response_type") != "code" {
			t.Errorf("authorize query = %v", query)
		}
		redirect := query.Get("redirect_uri")
		resp, err := http.Get(redirect + "?code=code-1&state=" + url.QueryEscape(query.Get("state")))
		if err != nil {
			return err
		}
		resp.Body.Close()
		return nil
	}

	out, errOut, err := runOAuthCLI(t, browser, "", "auth", "login", "--web", "--client-id", "cid", "--client-secret", "sec")
	if err != nil {
		t.Fatalf("auth login --web: %v\n%s", err, errOut)
	}
	if !strings.Contains(out, "Logged in to bitbucket.org as OAuth") {
		t.Fatalf("output = %q", out)
	}
	if !strings.Contains(errOut, "Open this URL in your browser") {
		t.Fatalf("errOut = %q", errOut)
	}

	store := auth.NewStore(dir)
	store.ForceFile = true
	cred, _, err := store.Get("bitbucket.org")
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if cred.Token != "access-1" || cred.RefreshToken != "refresh-1" || cred.ExpiresAt == nil {
		t.Fatalf("stored cred = %+v", cred)
	}
	if cred.ClientID != "cid" || cred.ClientSecret != "sec" {
		t.Fatalf("consumer not stored: %+v", cred)
	}

	refreshOut, _, err := runOAuthCLI(t, nil, "", "auth", "refresh")
	if err != nil {
		t.Fatalf("auth refresh: %v", err)
	}
	if !strings.Contains(refreshOut, "Refreshed credential for bitbucket.org") {
		t.Fatalf("refresh output = %q", refreshOut)
	}
	cred, _, _ = store.Get("bitbucket.org")
	if cred.Token != "access-2" || cred.RefreshToken != "refresh-2" {
		t.Fatalf("credential after refresh = %+v", cred)
	}

	// Force the stored credential to be expired: the next command must refresh
	// it transparently before calling the API.
	expired := time.Now().Add(-time.Minute)
	cred.ExpiresAt = &expired
	cred.Token = "stale"
	if _, err := store.Set("bitbucket.org", cred); err != nil {
		t.Fatalf("store.Set: %v", err)
	}
	repoOut, errOut, err := runOAuthCLI(t, nil, "", "repo", "list", "acme")
	if err != nil {
		t.Fatalf("repo list with auto-refresh: %v\n%s", err, errOut)
	}
	if !strings.Contains(repoOut, "widgets") {
		t.Fatalf("repo output = %q", repoOut)
	}
	if lastAuth != "Bearer access-3" {
		t.Fatalf("last Authorization = %q", lastAuth)
	}
	cred, _, _ = store.Get("bitbucket.org")
	if cred.Token != "access-3" || cred.RefreshToken != "refresh-3" {
		t.Fatalf("credential after auto-refresh = %+v", cred)
	}
}

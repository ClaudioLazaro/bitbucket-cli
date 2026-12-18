package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

func TestExchangeCodeUsesBasicAuthAndForm(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "cid" || pass != "secret" {
			t.Errorf("basic auth = %q/%q/%v", user, pass, ok)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if got := r.Form.Get("grant_type"); got != "authorization_code" {
			t.Errorf("grant_type = %q", got)
		}
		if got := r.Form.Get("code"); got != "code-1" {
			t.Errorf("code = %q", got)
		}
		if got := r.Form.Get("redirect_uri"); got != "http://127.0.0.1:9999/callback" {
			t.Errorf("redirect_uri = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-1",
			"refresh_token": "refresh-1",
			"expires_in":    3600,
			"scopes":        "repository pullrequest",
			"token_type":    "bearer",
		})
	}))
	defer server.Close()

	token, err := ExchangeCode(context.Background(), server.Client(), OAuthConfig{
		TokenURL:     server.URL,
		ClientID:     "cid",
		ClientSecret: "secret",
	}, "code-1", "http://127.0.0.1:9999/callback")
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if token.AccessToken != "access-1" || token.RefreshToken != "refresh-1" || token.ExpiresIn != 3600 {
		t.Fatalf("token = %+v", token)
	}
	now := time.Now()
	cred := token.Credential("cid", "secret", now)
	if cred.Method != config.AuthBearer || cred.ExpiresAt == nil {
		t.Fatalf("cred = %+v", cred)
	}
	if len(cred.Scopes) != 2 || cred.Scopes[0] != "repository" {
		t.Fatalf("scopes = %v", cred.Scopes)
	}
	if NeedsRefresh(cred, now) {
		t.Fatal("fresh credential must not need refresh")
	}
	if !NeedsRefresh(cred, now.Add(59*time.Minute)) {
		t.Fatal("credential close to expiry must need refresh")
	}
	if Expired(cred, now.Add(2*time.Hour)) != true {
		t.Fatal("credential should be expired after 2h")
	}
}

func TestRefreshAndErrorEnvelope(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.Form.Get("refresh_token") {
		case "refresh-1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"access_token":"access-2","refresh_token":"refresh-2","expires_in":1800}`)
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"refresh token revoked"}`)
		}
	}))
	defer server.Close()

	token, err := Refresh(context.Background(), server.Client(), OAuthConfig{
		TokenURL:     server.URL,
		ClientID:     "cid",
		ClientSecret: "secret",
	}, "refresh-1")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if token.AccessToken != "access-2" || token.RefreshToken != "refresh-2" {
		t.Fatalf("token = %+v", token)
	}

	_, err = Refresh(context.Background(), server.Client(), OAuthConfig{
		TokenURL: server.URL,
		ClientID: "cid",
	}, "revoked")
	if err == nil || !strings.Contains(err.Error(), "refresh token revoked") {
		t.Fatalf("err = %v", err)
	}
}

func TestRefreshCredentialUsesStoredConsumerAndEnvEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "stored-cid" || pass != "stored-secret" {
			t.Errorf("basic auth = %q/%q/%v", user, pass, ok)
		}
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "r-old" {
			t.Errorf("form = %v", r.Form)
		}
		_, _ = io.WriteString(w, `{"access_token":"new-access","refresh_token":"r-new","expires_in":60,"scopes":"account"}`)
	}))
	defer server.Close()
	t.Setenv("BK_OAUTH_TOKEN_URL", server.URL)
	expired := time.Now().Add(-time.Hour)
	cred := Credential{
		Token:        "old-access",
		Method:       config.AuthBearer,
		RefreshToken: "r-old",
		ExpiresAt:    &expired,
		Scopes:       []string{"repository"},
		ClientID:     "stored-cid",
		ClientSecret: "stored-secret",
	}
	updated, err := RefreshCredential(context.Background(), server.Client(), cred)
	if err != nil {
		t.Fatalf("RefreshCredential: %v", err)
	}
	if updated.Token != "new-access" || updated.RefreshToken != "r-new" || updated.ClientSecret != "stored-secret" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.ExpiresAt == nil || len(updated.Scopes) != 1 || updated.Scopes[0] != "account" {
		t.Fatalf("updated expiry/scopes = %+v %v", updated.ExpiresAt, updated.Scopes)
	}
}

func TestAuthorizeRejectsStateMismatch(t *testing.T) {
	open := func(authURL string) error {
		parsed, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		redirect := parsed.Query().Get("redirect_uri")
		resp, err := http.Get(fmt.Sprintf("%s?code=abc&state=wrong", redirect))
		if err != nil {
			return err
		}
		resp.Body.Close()
		return nil
	}
	_, err := Authorize(context.Background(), OAuthConfig{ClientID: "cid", CallbackAddr: "127.0.0.1:0"}, open, nil)
	if err == nil || !strings.Contains(err.Error(), "state mismatch") {
		t.Fatalf("err = %v, want state mismatch", err)
	}
}

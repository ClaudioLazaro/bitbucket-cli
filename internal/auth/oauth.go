package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

const (
	// DefaultOAuthAuthorizeURL is the Bitbucket Cloud OAuth 2.0 authorization
	// endpoint.
	DefaultOAuthAuthorizeURL = "https://bitbucket.org/site/oauth2/authorize"
	// DefaultOAuthTokenURL is the Bitbucket Cloud OAuth 2.0 token endpoint.
	DefaultOAuthTokenURL = "https://bitbucket.org/site/oauth2/access_token"
	// DefaultOAuthScopes is the scope set requested when none is configured.
	DefaultOAuthScopes = "account repository repository:write pullrequest pullrequest:write pipeline pipeline:write webhook snippet snippet:write"
	// OAuthRefreshSkew refreshes access tokens slightly before they expire.
	OAuthRefreshSkew = 2 * time.Minute
)

// OAuthConfig describes the consumer and endpoints for an OAuth 2.0 flow.
type OAuthConfig struct {
	AuthorizeURL string
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
	CallbackAddr string
	CallbackPath string
}

// OAuthEnv returns the OAuth endpoints honoring BK_OAUTH_* overrides.
func OAuthEnv() (authorizeURL, tokenURL string) {
	authorizeURL = strings.TrimSpace(os.Getenv("BK_OAUTH_AUTHORIZE_URL"))
	if authorizeURL == "" {
		authorizeURL = DefaultOAuthAuthorizeURL
	}
	tokenURL = strings.TrimSpace(os.Getenv("BK_OAUTH_TOKEN_URL"))
	if tokenURL == "" {
		tokenURL = DefaultOAuthTokenURL
	}
	return authorizeURL, tokenURL
}

// OAuthConsumer returns the consumer key/secret from overrides, env, and the
// stored credential in that order.
func OAuthConsumer(cred Credential, clientID, clientSecret string) (string, string) {
	if clientID == "" {
		clientID = os.Getenv("BK_CLIENT_ID")
	}
	if clientID == "" {
		clientID = cred.ClientID
	}
	if clientSecret == "" {
		clientSecret = os.Getenv("BK_CLIENT_SECRET")
	}
	if clientSecret == "" {
		clientSecret = cred.ClientSecret
	}
	return clientID, clientSecret
}

// Token is the JSON response from the OAuth token endpoint.
type Token struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	Scopes       string `json:"scopes"`
	State        string `json:"state"`
}

// Credential converts a token response into a stored credential.
func (t Token) Credential(clientID, clientSecret string, now time.Time) Credential {
	cred := Credential{
		Token:        t.AccessToken,
		Method:       config.AuthBearer,
		RefreshToken: t.RefreshToken,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scopes:       strings.Fields(t.Scopes),
	}
	if t.ExpiresIn > 0 {
		expires := now.Add(time.Duration(t.ExpiresIn) * time.Second)
		cred.ExpiresAt = &expires
	}
	return cred
}

// NeedsRefresh reports whether cred is an OAuth credential close to expiry.
func NeedsRefresh(cred Credential, now time.Time) bool {
	if cred.Token == "" || cred.RefreshToken == "" || cred.ExpiresAt == nil {
		return false
	}
	return now.Add(OAuthRefreshSkew).After(*cred.ExpiresAt)
}

// Expired reports whether the access token is past its expiry.
func Expired(cred Credential, now time.Time) bool {
	return cred.ExpiresAt != nil && now.After(*cred.ExpiresAt)
}

type oauthCallback struct {
	code string
	err  error
}

func randomState() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// Authorize runs the OAuth 2.0 authorization code flow: it starts a loopback
// callback listener, opens the authorization URL, waits for the callback and
// exchanges the code for tokens.
func Authorize(ctx context.Context, cfg OAuthConfig, openBrowser func(string) error, logOut io.Writer) (Token, error) {
	cfg.ClientID = strings.TrimSpace(cfg.ClientID)
	if cfg.ClientID == "" {
		return Token{}, fmt.Errorf("OAuth client id is required: pass --client-id or set BK_CLIENT_ID")
	}
	authorizeURL := strings.TrimSpace(cfg.AuthorizeURL)
	if authorizeURL == "" {
		authorizeURL = DefaultOAuthAuthorizeURL
	}
	tokenURL := strings.TrimSpace(cfg.TokenURL)
	if tokenURL == "" {
		tokenURL = DefaultOAuthTokenURL
	}
	addr := cfg.CallbackAddr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	callbackPath := cfg.CallbackPath
	if callbackPath == "" {
		callbackPath = "/callback"
	}
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		scopes = strings.Fields(DefaultOAuthScopes)
	}

	state, err := randomState()
	if err != nil {
		return Token{}, fmt.Errorf("generate OAuth state: %w", err)
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return Token{}, fmt.Errorf("start OAuth callback listener on %s: %w", addr, err)
	}
	defer listener.Close()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		return Token{}, err
	}
	redirectURI := "http://" + net.JoinHostPort(host, port) + callbackPath

	authValues := url.Values{
		"response_type": []string{"code"},
		"client_id":     []string{cfg.ClientID},
		"redirect_uri":  []string{redirectURI},
		"state":         []string{state},
		"scope":         []string{strings.Join(scopes, " ")},
	}
	parsedAuthorize, err := url.Parse(authorizeURL)
	if err != nil {
		return Token{}, fmt.Errorf("invalid OAuth authorize URL: %w", err)
	}
	existing := parsedAuthorize.Query()
	for key, values := range authValues {
		existing.Set(key, values[0])
	}
	parsedAuthorize.RawQuery = existing.Encode()
	authURL := parsedAuthorize.String()

	resultCh := make(chan oauthCallback, 1)
	var once sync.Once
	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		callback := oauthCallback{}
		if errCode := query.Get("error"); errCode != "" {
			desc := query.Get("error_description")
			if desc != "" {
				callback.err = fmt.Errorf("OAuth authorization denied: %s (%s)", errCode, desc)
			} else {
				callback.err = fmt.Errorf("OAuth authorization denied: %s", errCode)
			}
		} else if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(state)) != 1 {
			callback.err = fmt.Errorf("OAuth state mismatch")
		} else if code := query.Get("code"); code == "" {
			callback.err = fmt.Errorf("OAuth callback has no code")
		} else {
			callback.code = code
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if callback.err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, "<html><body><h1>Authorization failed</h1><p>You can close this window.</p></body></html>")
		} else {
			_, _ = io.WriteString(w, "<html><body><h1>Authorization complete</h1><p>You can close this window and return to bk.</p></body></html>")
		}
		once.Do(func() { resultCh <- callback })
	})
	server := &http.Server{Handler: mux}
	go func() { _ = server.Serve(listener) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	if logOut != nil {
		fmt.Fprintf(logOut, "Open this URL in your browser to authorize bk:\n%s\n", authURL)
	}
	if openBrowser != nil {
		if err := openBrowser(authURL); err != nil && logOut != nil {
			fmt.Fprintf(logOut, "Could not open the browser automatically: %v\n", err)
		}
	}

	waitCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		waitCtx, cancel = context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
	}
	var callback oauthCallback
	select {
	case <-waitCtx.Done():
		return Token{}, fmt.Errorf("OAuth authorization timed out or was cancelled: %w", waitCtx.Err())
	case callback = <-resultCh:
	}
	if callback.err != nil {
		return Token{}, callback.err
	}
	return ExchangeCode(ctx, http.DefaultClient, OAuthConfig{
		TokenURL:     tokenURL,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
	}, callback.code, redirectURI)
}

// ExchangeCode exchanges an authorization code for tokens.
func ExchangeCode(ctx context.Context, client *http.Client, cfg OAuthConfig, code, redirectURI string) (Token, error) {
	if client == nil {
		client = http.DefaultClient
	}
	form := url.Values{
		"grant_type":   []string{"authorization_code"},
		"code":         []string{code},
		"redirect_uri": []string{redirectURI},
	}
	return requestToken(ctx, client, cfg, form)
}

// Refresh exchanges a refresh token for a new access token.
func Refresh(ctx context.Context, client *http.Client, cfg OAuthConfig, refreshToken string) (Token, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if strings.TrimSpace(refreshToken) == "" {
		return Token{}, fmt.Errorf("refresh token is missing")
	}
	form := url.Values{
		"grant_type":    []string{"refresh_token"},
		"refresh_token": []string{refreshToken},
	}
	return requestToken(ctx, client, cfg, form)
}

func requestToken(ctx context.Context, client *http.Client, cfg OAuthConfig, form url.Values) (Token, error) {
	tokenURL := strings.TrimSpace(cfg.TokenURL)
	if tokenURL == "" {
		tokenURL = DefaultOAuthTokenURL
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return Token{}, fmt.Errorf("OAuth client id is required")
	}
	if cfg.ClientSecret == "" {
		form.Set("client_id", cfg.ClientID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, err
	}
	if cfg.ClientSecret != "" {
		req.SetBasicAuth(cfg.ClientID, cfg.ClientSecret)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "bk")
	resp, err := client.Do(req)
	if err != nil {
		return Token{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Token{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var envelope struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		if json.Unmarshal(body, &envelope) == nil && (envelope.Error != "" || envelope.Description != "") {
			msg := firstNonEmpty(envelope.Description, envelope.Error)
			return Token{}, fmt.Errorf("OAuth token endpoint returned HTTP %d: %s", resp.StatusCode, msg)
		}
		return Token{}, fmt.Errorf("OAuth token endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var token Token
	if err := json.Unmarshal(body, &token); err != nil {
		return Token{}, fmt.Errorf("decode OAuth token response: %w", err)
	}
	if token.AccessToken == "" {
		return Token{}, fmt.Errorf("OAuth token response has no access_token")
	}
	return token, nil
}

// RefreshCredential refreshes an OAuth credential using its refresh token and
// returns the updated credential. Environment BK_CLIENT_ID/BK_CLIENT_SECRET
// and BK_OAUTH_TOKEN_URL override stored values.
func RefreshCredential(ctx context.Context, client *http.Client, cred Credential) (Credential, error) {
	if cred.RefreshToken == "" {
		return cred, fmt.Errorf("credential has no refresh token; run `bk auth login --web`")
	}
	clientID, clientSecret := OAuthConsumer(cred, "", "")
	if clientID == "" {
		return cred, fmt.Errorf("OAuth client id is missing; run `bk auth login --web --client-id ...` or set BK_CLIENT_ID")
	}
	_, tokenURL := OAuthEnv()
	token, err := Refresh(ctx, client, OAuthConfig{
		TokenURL:     tokenURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}, cred.RefreshToken)
	if err != nil {
		return cred, err
	}
	now := time.Now()
	updated := cred
	updated.Token = token.AccessToken
	updated.Method = config.AuthBearer
	if token.RefreshToken != "" {
		updated.RefreshToken = token.RefreshToken
	}
	if token.ExpiresIn > 0 {
		expires := now.Add(time.Duration(token.ExpiresIn) * time.Second)
		updated.ExpiresAt = &expires
	} else {
		updated.ExpiresAt = nil
	}
	if fields := strings.Fields(token.Scopes); len(fields) > 0 {
		updated.Scopes = fields
	}
	updated.ClientID = clientID
	updated.ClientSecret = clientSecret
	return updated, nil
}

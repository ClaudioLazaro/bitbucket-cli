// Package bitbucket implements a small, typed client for the Bitbucket Cloud
// REST 2.0 API with a pluggable path layer for Data Center.
package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/build"
	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

const (
	// maxJSONResponseBytes bounds decoded JSON bodies so a misbehaving server
	// cannot exhaust memory. Raw downloads and logs stream without this cap.
	maxJSONResponseBytes = 64 << 20
	// maxAttempts is the total number of tries for idempotent requests.
	maxAttempts = 3
	// maxRetryDelay caps how long a Retry-After header may pause the client.
	maxRetryDelay = 30 * time.Second
	// maxBufferedRawBytes bounds GetRaw, which buffers in memory; callers that
	// may receive large payloads should use GetRawTo instead.
	maxBufferedRawBytes = 256 << 20
)

// Client talks to one Bitbucket host.
type Client struct {
	BaseURL    *url.URL
	HTTP       *http.Client
	Token      string
	Username   string
	AuthMethod string
	Kind       string
	UserAgent  string
	// Timeout bounds non-streaming requests (JSON and uploads). Streaming
	// responses rely on the request context instead so large transfers are not
	// aborted mid-body.
	Timeout time.Duration

	// Debug enables request logging to DebugOut.
	Debug    bool
	DebugOut io.Writer
}

// NewClient builds a client from resolved settings.
func NewClient(settings config.Settings) (*Client, error) {
	base, err := url.Parse(settings.APIURL)
	if err != nil {
		return nil, fmt.Errorf("invalid API URL %q: %w", settings.APIURL, err)
	}
	if base.Scheme != "https" && base.Scheme != "http" {
		return nil, fmt.Errorf("invalid API URL %q: scheme must be http or https", settings.APIURL)
	}
	c := &Client{
		BaseURL:    base,
		HTTP:       &http.Client{},
		Token:      settings.Token,
		Username:   settings.Username,
		AuthMethod: settings.AuthMethod,
		Kind:       settings.Kind,
		UserAgent:  fmt.Sprintf("bk/%s (%s; %s)", build.Version, runtime.GOOS, runtime.GOARCH),
		Timeout:    timeoutFromEnv(),
	}
	c.Debug = os.Getenv("BK_HTTP_DEBUG") != ""
	c.DebugOut = os.Stderr
	return c, nil
}

func timeoutFromEnv() time.Duration {
	raw := strings.TrimSpace(os.Getenv("BK_HTTP_TIMEOUT"))
	if raw == "" {
		return 60 * time.Second
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	if seconds, err := strconv.ParseFloat(raw, 64); err == nil && seconds > 0 {
		return time.Duration(seconds * float64(time.Second))
	}
	return 60 * time.Second
}

// IsCloud reports whether the client targets Bitbucket Cloud.
func (c *Client) IsCloud() bool { return c.Kind == config.KindCloud }

// RepoPath returns the REST path for a repository.
func (c *Client) RepoPath(owner, slug string) string {
	if c.IsCloud() {
		return fmt.Sprintf("/repositories/%s/%s", url.PathEscape(owner), url.PathEscape(slug))
	}
	return fmt.Sprintf("/projects/%s/repos/%s", url.PathEscape(owner), url.PathEscape(slug))
}

func (c *Client) resolveURL(path string) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		u, err := url.Parse(path)
		if err != nil {
			return "", err
		}
		if !strings.EqualFold(u.Host, c.BaseURL.Host) {
			return "", fmt.Errorf("refusing to call a different host: %s", u.Host)
		}
		if !strings.EqualFold(u.Scheme, c.BaseURL.Scheme) {
			// An http base may follow an https link, but an https base must
			// never be downgraded to http.
			if !strings.EqualFold(c.BaseURL.Scheme, "http") || !strings.EqualFold(u.Scheme, "https") {
				return "", fmt.Errorf("refusing to change scheme from %s to %s", c.BaseURL.Scheme, u.Scheme)
			}
		}
		return u.String(), nil
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(c.BaseURL.String(), "/") + path, nil
}

func mergeQuery(rawURL string, q url.Values) (string, error) {
	if len(q) == 0 {
		return rawURL, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	values := u.Query()
	for key, list := range q {
		values.Del(key)
		for _, value := range list {
			values.Add(key, value)
		}
	}
	u.RawQuery = values.Encode()
	return u.String(), nil
}

func (c *Client) newRequest(ctx context.Context, method, rawURL string, body []byte, contentType string, headers http.Header) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, values := range headers {
		req.Header.Del(key)
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	// An explicit Authorization header (for example from `bk api -H`) wins
	// over the stored credential.
	if req.Header.Get("Authorization") != "" {
		return req, nil
	}
	switch strings.ToLower(c.AuthMethod) {
	case config.AuthBasic:
		if c.Username == "" || c.Token == "" {
			return nil, fmt.Errorf("basic auth requires a username and token")
		}
		req.SetBasicAuth(c.Username, c.Token)
	default:
		if c.Token != "" {
			req.Header.Set("Authorization", "Bearer "+c.Token)
		}
	}
	return req, nil
}

// Do sends a request with retries for throttling and transient server errors.
// Retries are limited to idempotent methods so a POST is never replayed.
func (c *Client) Do(ctx context.Context, method, path string, body []byte, contentType string, headers http.Header) (*http.Response, []byte, error) {
	rawURL, err := c.resolveURL(path)
	if err != nil {
		return nil, nil, err
	}
	return c.doURL(ctx, method, rawURL, body, contentType, headers)
}

func (c *Client) doURL(ctx context.Context, method, rawURL string, body []byte, contentType string, headers http.Header) (*http.Response, []byte, error) {
	attempts := 1
	if isIdempotent(method) {
		attempts = maxAttempts
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		attemptCtx := ctx
		var cancel context.CancelFunc
		if c.Timeout > 0 {
			attemptCtx, cancel = context.WithTimeout(ctx, c.Timeout)
		}
		req, err := c.newRequest(attemptCtx, method, rawURL, body, contentType, headers)
		if err != nil {
			if cancel != nil {
				cancel()
			}
			return nil, nil, err
		}
		if c.Debug && c.DebugOut != nil {
			if attempt > 0 {
				fmt.Fprintf(c.DebugOut, "> retry %d: %s %s\n", attempt, method, req.URL.Redacted())
			} else {
				fmt.Fprintf(c.DebugOut, "> %s %s\n", method, req.URL.Redacted())
			}
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			if cancel != nil {
				cancel()
			}
			lastErr = err
			if attempt+1 < attempts && ctx.Err() == nil {
				if sleepErr := sleepCtx(ctx, backoff(attempt)); sleepErr != nil {
					return nil, nil, sleepErr
				}
				continue
			}
			return nil, nil, err
		}
		data, readErr := readLimited(resp.Body, maxJSONResponseBytes)
		resp.Body.Close()
		if cancel != nil {
			cancel()
		}
		if c.Debug && c.DebugOut != nil {
			fmt.Fprintf(c.DebugOut, "< %d %s\n", resp.StatusCode, req.URL.Redacted())
		}
		if readErr != nil {
			return nil, nil, readErr
		}
		if isRetryableStatus(resp.StatusCode) && attempt+1 < attempts {
			if sleepErr := sleepCtx(ctx, retryDelay(resp, attempt)); sleepErr != nil {
				return nil, nil, sleepErr
			}
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return resp, data, NewHTTPError(resp, method, req.URL.String(), data)
		}
		return resp, data, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("request failed")
	}
	return nil, nil, lastErr
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response exceeds %s", humanBytes(limit))
	}
	return data, nil
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%d %ciB", n/div, "KMGTPE"[exp])
}

func isIdempotent(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete, http.MethodTrace:
		return true
	}
	return false
}

// Get fetches path with query q and decodes the JSON response into out.
func (c *Client) Get(ctx context.Context, path string, q url.Values, out any) error {
	rawURL, err := c.resolveURL(path)
	if err != nil {
		return err
	}
	rawURL, err = mergeQuery(rawURL, q)
	if err != nil {
		return err
	}
	_, data, err := c.doURL(ctx, http.MethodGet, rawURL, nil, "", nil)
	if err != nil {
		return err
	}
	return decodeJSON(data, out)
}

// Send issues a JSON request and decodes the response into out when non-nil.
func (c *Client) Send(ctx context.Context, method, path string, body any, out any) error {
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	_, respData, err := c.Do(ctx, method, path, data, "application/json", nil)
	if err != nil {
		return err
	}
	return decodeJSON(respData, out)
}

// GetRaw fetches path and returns the response body untouched. It follows
// redirects manually so a signed storage URL is fetched without Bitbucket
// credentials, and retries with a wildcard Accept when the host rejects the
// requested format with 406.
func (c *Client) GetRaw(ctx context.Context, path string, q url.Values, accept string) ([]byte, error) {
	buf := &limitedBuffer{limit: maxBufferedRawBytes}
	if err := c.GetRawTo(ctx, path, q, accept, buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type limitedBuffer struct {
	bytes.Buffer
	limit int64
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if int64(b.Len()+len(p)) > b.limit {
		return 0, fmt.Errorf("raw response exceeds %s; use the streaming API for large content", humanBytes(b.limit))
	}
	return b.Buffer.Write(p)
}

// GetRawTo streams the response of path into w without buffering it in memory
// and without an artificial size limit. Redirects to storage are followed
// without forwarding Bitbucket credentials.
func (c *Client) GetRawTo(ctx context.Context, path string, q url.Values, accept string, w io.Writer) error {
	rawURL, err := c.resolveURL(path)
	if err != nil {
		return err
	}
	rawURL, err = mergeQuery(rawURL, q)
	if err != nil {
		return err
	}
	headers := http.Header{}
	if accept != "" {
		headers.Set("Accept", accept)
	}

	resp, err := c.doRawStream(ctx, rawURL, headers)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotAcceptable && accept != "*/*" {
		resp.Body.Close()
		headers.Set("Accept", "*/*")
		resp, err = c.doRawStream(ctx, rawURL, headers)
		if err != nil {
			return err
		}
	}
	if isRedirectStatus(resp.StatusCode) {
		location := resp.Header.Get("Location")
		resp.Body.Close()
		if location == "" {
			return fmt.Errorf("HTTP %d without Location from %s", resp.StatusCode, rawURL)
		}
		base := resp.Request.URL
		if base == nil {
			base, _ = url.Parse(rawURL)
		}
		target, err := base.Parse(location)
		if err != nil {
			return fmt.Errorf("invalid redirect location %q: %w", location, err)
		}
		if target.Scheme != "http" && target.Scheme != "https" {
			return fmt.Errorf("unsupported redirect scheme %q", target.Scheme)
		}
		return c.downloadRawTo(ctx, target.String(), w)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := readLimited(resp.Body, 1<<20)
		return NewHTTPError(resp, http.MethodGet, rawURL, data)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

func (c *Client) doRawStream(ctx context.Context, rawURL string, headers http.Header) (*http.Response, error) {
	req, err := c.newRequest(ctx, http.MethodGet, rawURL, nil, "", headers)
	if err != nil {
		return nil, err
	}
	if c.Debug && c.DebugOut != nil {
		fmt.Fprintf(c.DebugOut, "> GET %s\n", req.URL.Redacted())
	}
	resp, err := c.client(false).Do(req)
	if err != nil {
		return nil, err
	}
	if c.Debug && c.DebugOut != nil {
		fmt.Fprintf(c.DebugOut, "< %d %s\n", resp.StatusCode, req.URL.Redacted())
	}
	return resp, nil
}

func (c *Client) downloadRawTo(ctx context.Context, rawURL string, w io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("User-Agent", c.UserAgent)
	if c.Debug && c.DebugOut != nil {
		fmt.Fprintf(c.DebugOut, "> GET %s (redirect, no auth)\n", req.URL.Redacted())
	}
	resp, err := c.client(true).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if c.Debug && c.DebugOut != nil {
		fmt.Fprintf(c.DebugOut, "< %d %s\n", resp.StatusCode, req.URL.Redacted())
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := readLimited(resp.Body, 1<<20)
		return NewHTTPError(resp, http.MethodGet, rawURL, data)
	}
	_, err = io.Copy(w, resp.Body)
	return err
}

func (c *Client) client(followRedirects bool) *http.Client {
	base := c.HTTP
	if base == nil {
		base = http.DefaultClient
	}
	if followRedirects {
		return base
	}
	client := *base
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return &client
}

func isRedirectStatus(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

// SendRaw issues a request with a caller-provided body and content type.
func (c *Client) SendRaw(ctx context.Context, method, path string, body []byte, contentType string, out any) error {
	_, data, err := c.Do(ctx, method, path, body, contentType, nil)
	if err != nil {
		return err
	}
	return decodeJSON(data, out)
}

func decodeJSON(data []byte, out any) error {
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func isRetryableStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func retryDelay(resp *http.Response, attempt int) time.Duration {
	if v := resp.Header.Get("Retry-After"); v != "" {
		if seconds, err := strconv.Atoi(v); err == nil && seconds >= 0 {
			delay := time.Duration(seconds) * time.Second
			if delay > maxRetryDelay {
				delay = maxRetryDelay
			}
			return delay
		}
		if when, err := http.ParseTime(v); err == nil {
			if d := time.Until(when); d > 0 {
				if d > maxRetryDelay {
					d = maxRetryDelay
				}
				return d
			}
			return 0
		}
	}
	return backoff(attempt)
}

func backoff(attempt int) time.Duration {
	base := time.Duration(1<<uint(attempt)) * 500 * time.Millisecond
	// Add up to 50% jitter to avoid synchronized retries.
	jitter := time.Duration(rand.Int64N(int64(base)/2 + 1))
	return base + jitter
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

package bitbucket

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ClaudioLazaro/bitbucket-cli/internal/config"
)

func TestGetAllLimitAcrossCloudPages(t *testing.T) {
	var requests int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		page := r.URL.Query().Get("page")
		if page == "" {
			page = "1"
		}
		start := 0
		switch page {
		case "2":
			start = 3
		case "3":
			start = 6
		case "4":
			start = 9
		}
		count := 3
		if page == "4" {
			count = 2
		}
		values := make([]map[string]int, 0, count)
		for i := 0; i < count; i++ {
			values = append(values, map[string]int{"id": start + i + 1})
		}
		payload := map[string]any{"values": values}
		if page != "4" {
			payload["next"] = fmt.Sprintf("%s/items?page=%s", server.URL, map[string]string{"1": "2", "2": "3", "3": "4"}[page])
		}
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	type item struct {
		ID int `json:"id"`
	}
	items, err := GetAll[item](context.Background(), client, "/items", nil, 10)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(items) != 10 {
		t.Fatalf("len = %d, want 10: %+v", len(items), items)
	}
	for i, it := range items {
		if it.ID != i+1 {
			t.Fatalf("items[%d] = %+v, want id %d", i, it, i+1)
		}
	}
	if got := atomic.LoadInt32(&requests); got != 4 {
		t.Fatalf("requests = %d, want 4", got)
	}
}

func TestGetAllServerPageCapWithLimit(t *testing.T) {
	var requests int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&requests, 1)
		_, _ = fmt.Fprintf(w, `{"values":[{"id":%d}],"next":"%s/items?page=%d"}`, n, server.URL, n+1)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	type item struct {
		ID int `json:"id"`
	}
	items, err := GetAll[item](context.Background(), client, "/items", nil, 5)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("len = %d, want 5", len(items))
	}
	if got := atomic.LoadInt32(&requests); got != 5 {
		t.Fatalf("requests = %d, want 5", got)
	}
}

func TestGetAllLimitAcrossDataCenterPages(t *testing.T) {
	var requests int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		start := r.URL.Query().Get("start")
		switch start {
		case "", "0":
			_, _ = w.Write([]byte(`{"values":[{"id":1},{"id":2}],"isLastPage":false,"nextPageStart":2}`))
		case "2":
			_, _ = w.Write([]byte(`{"values":[{"id":3},{"id":4}],"isLastPage":false,"nextPageStart":4}`))
		default:
			_, _ = w.Write([]byte(`{"values":[{"id":5},{"id":6}],"isLastPage":true}`))
		}
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	client.Kind = config.KindDataCenter
	type item struct {
		ID int `json:"id"`
	}
	items, err := GetAll[item](context.Background(), client, "/repos", nil, 5)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(items) != 5 || items[4].ID != 5 {
		t.Fatalf("items = %+v", items)
	}
	if got := atomic.LoadInt32(&requests); got != 3 {
		t.Fatalf("requests = %d, want 3", got)
	}
}

func TestPostIsNotRetriedOnRetryableStatus(t *testing.T) {
	var postCalls, getCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "0")
		if r.Method == http.MethodPost {
			atomic.AddInt32(&postCalls, 1)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		atomic.AddInt32(&getCalls, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	if _, _, err := client.Do(context.Background(), http.MethodPost, "/x", []byte(`{}`), "application/json", nil); err == nil {
		t.Fatal("expected POST error")
	}
	if got := atomic.LoadInt32(&postCalls); got != 1 {
		t.Fatalf("POST calls = %d, want 1 (must not retry non-idempotent requests)", got)
	}
	if _, _, err := client.Do(context.Background(), http.MethodGet, "/x", nil, "", nil); err == nil {
		t.Fatal("expected GET error")
	}
	if got := atomic.LoadInt32(&getCalls); got != 3 {
		t.Fatalf("GET calls = %d, want 3", got)
	}
}

func TestRetryWaitObservesContextCancellation(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := client.Get(ctx, "/x", nil, &map[string]any{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context deadline exceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("retry wait ignored context: elapsed %v", elapsed)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
}

func TestResolveURLSchemeRules(t *testing.T) {
	httpsClient := newTestClient(t, "https://api.example.com/2.0")
	if _, err := httpsClient.resolveURL("http://api.example.com/2.0/user"); err == nil || !strings.Contains(err.Error(), "refusing to change scheme") {
		t.Fatalf("err = %v, want downgrade rejection", err)
	}
	if _, err := httpsClient.resolveURL("https://api.example.com/2.0/user"); err != nil {
		t.Fatalf("same scheme must be accepted: %v", err)
	}
	httpClient := newTestClient(t, "http://api.example.com/2.0")
	if _, err := httpClient.resolveURL("https://api.example.com/2.0/user"); err != nil {
		t.Fatalf("http base may upgrade to https: %v", err)
	}
}

func TestCustomAuthorizationHeaderWins(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	headers := http.Header{"Authorization": []string{"Bearer custom"}}
	if _, _, err := client.Do(context.Background(), http.MethodGet, "/x", nil, "", headers); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if gotAuth != "Bearer custom" {
		t.Fatalf("Authorization = %q, want custom header preserved", gotAuth)
	}
}

func TestGetRawToStreamsResponse(t *testing.T) {
	body := strings.Repeat("log line\n", 20000)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	var buf bytes.Buffer
	if err := client.GetRawTo(context.Background(), "/log", nil, "text/plain", &buf); err != nil {
		t.Fatalf("GetRawTo: %v", err)
	}
	if buf.String() != body {
		t.Fatalf("streamed %d bytes, want %d", buf.Len(), len(body))
	}
}

func TestGetRawToParsesHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"missing"}}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	err := client.GetRawTo(context.Background(), "/log", nil, "text/plain", &bytes.Buffer{})
	if !IsNotFound(err) || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("err = %v", err)
	}
}

func TestFindPipelineByBuildNumberWalksPages(t *testing.T) {
	var server *httptest.Server
	var requests int32
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte(`{"values":[{"build_number":5,"uuid":"{5}"}]}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[{"build_number":9,"uuid":"{9}"}],"next":"%s/pipelines?page=2"}`, server.URL)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	pipeline, err := client.FindPipelineByBuildNumber(context.Background(), "acme", "widgets", 5)
	if err != nil {
		t.Fatalf("FindPipelineByBuildNumber: %v", err)
	}
	if pipeline.UUID != "{5}" || pipeline.BuildNumber != 5 {
		t.Fatalf("pipeline = %+v", pipeline)
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Fatalf("requests = %d, want 2", got)
	}
}

func TestRepositoryDataCenterShapes(t *testing.T) {
	var repo Repository
	payload := `{
		"slug":"app",
		"scmId":"git",
		"public":true,
		"project":{"key":"PROJ"},
		"links":{
			"clone":[
				{"name":"http","href":"https://dc.example.com/scm/PROJ/app.git"},
				{"name":"ssh","href":"ssh://git@dc.example.com:7999/PROJ/app.git"}
			]
		}
	}`
	if err := json.Unmarshal([]byte(payload), &repo); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if repo.SCM != "git" || repo.IsPrivate {
		t.Fatalf("repo = %+v", repo)
	}
	if got := repo.CloneURL("https"); got != "https://dc.example.com/scm/PROJ/app.git" {
		t.Fatalf("https clone = %q", got)
	}
	if got := repo.CloneURL("ssh"); got != "ssh://git@dc.example.com:7999/PROJ/app.git" {
		t.Fatalf("ssh clone = %q", got)
	}
	if repo.OwnerName() != "PROJ" {
		t.Fatalf("owner = %q", repo.OwnerName())
	}
}

func TestNormalizePipelineUUIDBalancedBraces(t *testing.T) {
	if _, err := normalizePipelineUUID("{abc"); err == nil {
		t.Fatal("expected error for unbalanced brace")
	}
	if _, err := normalizePipelineUUID("abc}"); err == nil {
		t.Fatal("expected error for unbalanced brace")
	}
	got, err := normalizePipelineUUID("11111111-1111-1111-1111-111111111111")
	if err != nil || got != "{11111111-1111-1111-1111-111111111111}" {
		t.Fatalf("normalized = %q, err = %v", got, err)
	}
}

func TestGetRawToRetriesWildcardAccept(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.Header.Get("Accept") != "*/*" {
			w.WriteHeader(http.StatusNotAcceptable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()
	client := newTestClient(t, server.URL)
	var buf bytes.Buffer
	if err := client.GetRawTo(context.Background(), "/log", url.Values{}, "text/plain", &buf); err != nil {
		t.Fatalf("GetRawTo: %v", err)
	}
	if buf.String() != "ok" || atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("buf = %q calls = %d", buf.String(), calls)
	}
}

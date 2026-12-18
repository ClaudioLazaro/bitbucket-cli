package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

type recordedCall struct {
	args []string
}

func testServer(readOnly bool, calls *[]recordedCall, code int, stdout, stderr string) *Server {
	return &Server{
		Name:     "bk",
		Version:  "test",
		ReadOnly: readOnly,
		Runner: func(ctx context.Context, args []string) (string, string, int, error) {
			*calls = append(*calls, recordedCall{args: append([]string(nil), args...)})
			return stdout, stderr, code, nil
		},
		Tools: DefaultTools(),
	}
}

type decodedResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func serveLines(t *testing.T, server *Server, lines ...string) []decodedResponse {
	t.Helper()
	var out bytes.Buffer
	input := strings.NewReader(strings.Join(lines, "\n") + "\n")
	if err := server.Serve(context.Background(), input, &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var responses []decodedResponse
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var resp decodedResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			t.Fatalf("invalid response line %q: %v", line, err)
		}
		responses = append(responses, resp)
	}
	return responses
}

func TestMCPInitializeAndToolsList(t *testing.T) {
	var calls []recordedCall
	server := testServer(false, &calls, 0, "", "")
	responses := serveLines(t, server,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`,
	)
	if len(responses) != 3 {
		t.Fatalf("responses = %d, want 3 (notification must not reply)", len(responses))
	}
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
		Capabilities struct {
			Tools any `json:"tools"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(responses[0].Result, &init); err != nil {
		t.Fatalf("decode initialize: %v", err)
	}
	if init.ProtocolVersion != "2024-11-05" || init.ServerInfo.Name != "bk" || init.Capabilities.Tools == nil {
		t.Fatalf("initialize = %+v", init)
	}
	var list struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(responses[1].Result, &list); err != nil {
		t.Fatalf("decode tools/list: %v", err)
	}
	names := map[string]bool{}
	for _, tool := range list.Tools {
		names[tool.Name] = true
		if tool.InputSchema["type"] != "object" {
			t.Fatalf("tool %s schema = %+v", tool.Name, tool.InputSchema)
		}
	}
	for _, want := range []string{"repo_list", "pr_list", "pr_view", "pr_create", "pipeline_logs", "api_get", "api_request"} {
		if !names[want] {
			t.Fatalf("tool %s missing from %v", want, names)
		}
	}
}

func TestMCPToolCallBuildsArgsAndReportsErrors(t *testing.T) {
	var calls []recordedCall
	server := testServer(false, &calls, 0, `{"id":7,"title":"PR"}`, "")
	responses := serveLines(t, server,
		`{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"pr_view","arguments":{"id":7,"repo":"acme/widgets","comments":true}}}`,
		`{"jsonrpc":"2.0","id":"b","method":"tools/call","params":{"name":"pr_create","arguments":{"repo":"acme/widgets","title":"T","body":"B","reviewers":["alice"],"draft":true}}}`,
		`{"jsonrpc":"2.0","id":"c","method":"tools/call","params":{"name":"api_get","arguments":{"path":"/user","fields":{"role":"owner"}}}}`,
	)
	if len(responses) != 3 {
		t.Fatalf("responses = %d", len(responses))
	}
	wantCalls := [][]string{
		{"pr", "view", "7", "--json", "--comments", "-R", "acme/widgets"},
		{"pr", "create", "--title", "T", "--json", "--body", "B", "--draft", "--reviewer", "alice", "-R", "acme/widgets"},
		{"api", "/user", "-f", "role=owner"},
	}
	if len(calls) != len(wantCalls) {
		t.Fatalf("calls = %+v", calls)
	}
	for i, want := range wantCalls {
		if !reflect.DeepEqual(calls[i].args, want) {
			t.Fatalf("call %d args = %v, want %v", i, calls[i].args, want)
		}
	}
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(responses[0].Result, &result); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if result.IsError || len(result.Content) != 1 || result.Content[0].Text != `{"id":7,"title":"PR"}` {
		t.Fatalf("result = %+v", result)
	}

	// Non-zero exit code is surfaced as isError with stderr included.
	var failCalls []recordedCall
	failServer := testServer(false, &failCalls, 1, "", "boom")
	failResponses := serveLines(t, failServer,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"repo_list","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"missing","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"pr_view","arguments":{}}}`,
	)
	if err := json.Unmarshal(failResponses[0].Result, &result); err != nil {
		t.Fatalf("decode fail result: %v", err)
	}
	if !result.IsError || !strings.Contains(result.Content[0].Text, "boom") {
		t.Fatalf("fail result = %+v", result)
	}
	if failResponses[1].Error == nil || failResponses[1].Error.Code != -32602 {
		t.Fatalf("unknown tool error = %+v", failResponses[1].Error)
	}
	if failResponses[2].Error == nil || !strings.Contains(failResponses[2].Error.Message, "id is required") {
		t.Fatalf("invalid args error = %+v", failResponses[2].Error)
	}
}

func TestMCPReadOnlyFiltersWriteTools(t *testing.T) {
	var calls []recordedCall
	server := testServer(true, &calls, 0, "ok", "")
	responses := serveLines(t, server,
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"pr_create","arguments":{"title":"T"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"repo_list","arguments":{}}}`,
	)
	var list struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(responses[0].Result, &list); err != nil {
		t.Fatalf("decode tools: %v", err)
	}
	for _, tool := range list.Tools {
		if tool.Name == "pr_create" || tool.Name == "api_request" {
			t.Fatalf("write tool %s exposed in read-only mode", tool.Name)
		}
	}
	if responses[1].Error == nil || !strings.Contains(responses[1].Error.Message, "read-only") {
		t.Fatalf("write call error = %+v", responses[1].Error)
	}
	if len(calls) != 1 || !reflect.DeepEqual(calls[0].args, []string{"repo", "list", "--json"}) {
		t.Fatalf("read call = %+v", calls)
	}
}

// Package mcp implements a small Model Context Protocol (MCP) stdio server
// exposing bk operations as tools.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Runner executes bk with the given arguments and returns the captured
// streams and exit code.
type Runner func(ctx context.Context, args []string) (stdout, stderr string, exitCode int, err error)

// Tool describes one MCP tool.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	ReadOnly    bool
	// Args converts MCP tool arguments into bk command arguments.
	Args func(arguments map[string]any) ([]string, error)
}

// Server serves MCP JSON-RPC 2.0 requests over a reader/writer pair.
type Server struct {
	Name     string
	Version  string
	Runner   Runner
	ReadOnly bool
	Tools    []Tool
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type publicTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Serve reads newline-delimited JSON-RPC messages from in and writes responses
// to out until in is closed or ctx is cancelled.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	if s.Name == "" {
		s.Name = "bk"
	}
	if s.Runner == nil {
		return fmt.Errorf("mcp server has no runner")
	}
	reader := bufio.NewReaderSize(in, 1<<20)
	encoder := json.NewEncoder(out)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		line, err := reader.ReadBytes('\n')
		trimmed := strings.TrimSpace(string(line))
		if trimmed != "" {
			response := s.handle(ctx, []byte(trimmed))
			if response != nil {
				if encodeErr := encoder.Encode(response); encodeErr != nil {
					return encodeErr
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func isNotification(req rpcRequest) bool {
	return len(req.ID) == 0 || string(req.ID) == "null"
}

func (s *Server) handle(ctx context.Context, data []byte) *rpcResponse {
	var req rpcRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return &rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error: " + err.Error()}}
	}
	if req.JSONRPC != "" && req.JSONRPC != "2.0" {
		if isNotification(req) {
			return nil
		}
		return &rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32600, Message: "invalid JSON-RPC version"}}
	}
	if isNotification(req) {
		// notifications/initialized and notifications/cancelled need no reply.
		return nil
	}
	response := &rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		protocol := params.ProtocolVersion
		if protocol == "" {
			protocol = "2024-11-05"
		}
		response.Result = map[string]any{
			"protocolVersion": protocol,
			"capabilities": map[string]any{
				"tools": map[string]any{"listChanged": false},
			},
			"serverInfo": map[string]any{"name": s.Name, "version": s.Version},
		}
	case "ping":
		response.Result = map[string]any{}
	case "tools/list":
		tools := make([]publicTool, 0, len(s.Tools))
		for _, tool := range s.availableTools() {
			tools = append(tools, publicTool{Name: tool.Name, Description: tool.Description, InputSchema: tool.InputSchema})
		}
		response.Result = map[string]any{"tools": tools}
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			response.Error = &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}
			break
		}
		tool, ok := s.findTool(params.Name)
		if !ok {
			response.Error = &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", params.Name)}
			break
		}
		if s.ReadOnly && !tool.ReadOnly {
			response.Error = &rpcError{Code: -32602, Message: fmt.Sprintf("tool %q is disabled in read-only mode", params.Name)}
			break
		}
		if params.Arguments == nil {
			params.Arguments = map[string]any{}
		}
		args, err := tool.Args(params.Arguments)
		if err != nil {
			response.Error = &rpcError{Code: -32602, Message: "invalid arguments: " + err.Error()}
			break
		}
		stdout, stderr, exitCode, err := s.Runner(ctx, args)
		if err != nil {
			response.Result = map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			}
			break
		}
		text := stdout
		if stderr != "" {
			if strings.TrimSpace(text) != "" {
				text = strings.TrimRight(text, "\n") + "\n" + stderr
			} else {
				text = stderr
			}
		}
		if strings.TrimSpace(text) == "" {
			text = fmt.Sprintf("command exited with status %d", exitCode)
		}
		response.Result = map[string]any{
			"content": []map[string]any{{"type": "text", "text": strings.TrimRight(text, "\n")}},
			"isError": exitCode != 0,
		}
	default:
		response.Error = &rpcError{Code: -32601, Message: fmt.Sprintf("method %q not found", req.Method)}
	}
	return response
}

func (s *Server) availableTools() []Tool {
	if !s.ReadOnly {
		return s.Tools
	}
	out := make([]Tool, 0, len(s.Tools))
	for _, tool := range s.Tools {
		if tool.ReadOnly {
			out = append(out, tool)
		}
	}
	return out
}

func (s *Server) findTool(name string) (Tool, bool) {
	for _, tool := range s.Tools {
		if tool.Name == name {
			return tool, true
		}
	}
	return Tool{}, false
}

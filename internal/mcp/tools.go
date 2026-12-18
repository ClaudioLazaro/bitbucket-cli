package mcp

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func objectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func intProp(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func boolProp(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func stringArrayProp(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

func scalarString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return fmt.Sprint(value)
	}
}

func argString(args map[string]any, key string) string {
	value, ok := args[key]
	if !ok || value == nil {
		return ""
	}
	return scalarString(value)
}

func argInt(args map[string]any, key string) (int, bool) {
	value, ok := args[key]
	if !ok || value == nil {
		return 0, false
	}
	switch typed := value.(type) {
	case float64:
		return int(typed), true
	case int:
		return typed, true
	case string:
		parsed, err := strconv.Atoi(typed)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func argBool(args map[string]any, key string) bool {
	switch typed := args[key].(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(typed, "true")
	}
	return false
}

func argStrings(args map[string]any, key string) []string {
	raw, ok := args[key]
	if !ok || raw == nil {
		return nil
	}
	switch typed := raw.(type) {
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if item != nil {
				out = append(out, scalarString(item))
			}
		}
		return out
	case []string:
		return typed
	case string:
		if typed == "" {
			return nil
		}
		parts := strings.Split(typed, ",")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out
	}
	return nil
}

func argMap(args map[string]any, key string) map[string]string {
	raw, ok := args[key].(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		out[k] = scalarString(v)
	}
	return out
}

func appendRepoArgs(argv []string, args map[string]any) []string {
	if repo := argString(args, "repo"); repo != "" {
		argv = append(argv, "-R", repo)
	}
	return argv
}

func appendLimit(argv []string, args map[string]any) []string {
	if limit, ok := argInt(args, "limit"); ok {
		argv = append(argv, "--limit", strconv.Itoa(limit))
	}
	return argv
}

func appendStringFlag(argv []string, args map[string]any, key, flag string) []string {
	if value := argString(args, key); value != "" {
		argv = append(argv, flag, value)
	}
	return argv
}

// DefaultTools returns the bk tools exposed over MCP.
func DefaultTools() []Tool {
	return []Tool{
		{
			Name:        "repo_list",
			Description: "List repositories in a Bitbucket workspace or project.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"workspace": stringProp("Workspace or project key (defaults to configuration)"),
				"limit":     intProp("Maximum number of repositories (0 for all)"),
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"repo", "list"}
				if workspace := argString(args, "workspace"); workspace != "" {
					argv = append(argv, workspace)
				}
				argv = appendLimit(argv, args)
				argv = append(argv, "--json")
				return argv, nil
			},
		},
		{
			Name:        "repo_view",
			Description: "Show details of a repository.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"repo": stringProp("Repository as OWNER/REPO"),
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"repo", "view"}
				argv = appendRepoArgs(argv, args)
				argv = append(argv, "--json")
				return argv, nil
			},
		},
		{
			Name:        "pr_list",
			Description: "List pull requests, optionally filtered by state, author, reviewer, branches, or title text.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"repo":     stringProp("Repository as OWNER/REPO"),
				"state":    stringProp("open, merged, declined, or all"),
				"author":   stringProp("Filter by author (@me or username)"),
				"reviewer": stringProp("Filter by reviewer (@me or username)"),
				"base":     stringProp("Destination branch"),
				"head":     stringProp("Source branch"),
				"search":   stringProp("Title text filter"),
				"limit":    intProp("Maximum number of pull requests (0 for all)"),
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"pr", "list", "--json"}
				argv = appendStringFlag(argv, args, "state", "--state")
				argv = appendStringFlag(argv, args, "author", "--author")
				argv = appendStringFlag(argv, args, "reviewer", "--reviewer")
				argv = appendStringFlag(argv, args, "base", "--base")
				argv = appendStringFlag(argv, args, "head", "--head")
				argv = appendStringFlag(argv, args, "search", "--search")
				argv = appendLimit(argv, args)
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pr_view",
			Description: "Show a pull request by ID.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"id":       stringProp("Pull request ID"),
				"repo":     stringProp("Repository as OWNER/REPO"),
				"comments": boolProp("Include comments"),
			}, "id"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				if id == "" {
					return nil, fmt.Errorf("id is required")
				}
				argv := []string{"pr", "view", id, "--json"}
				if argBool(args, "comments") {
					argv = append(argv, "--comments")
				}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pr_create",
			Description: "Create a pull request. This changes remote state.",
			ReadOnly:    false,
			InputSchema: objectSchema(map[string]any{
				"repo":      stringProp("Repository as OWNER/REPO"),
				"title":     stringProp("Pull request title"),
				"body":      stringProp("Pull request description"),
				"base":      stringProp("Destination branch"),
				"head":      stringProp("Source branch"),
				"draft":     boolProp("Create as draft"),
				"reviewers": stringArrayProp("Reviewer usernames"),
			}, "title"),
			Args: func(args map[string]any) ([]string, error) {
				title := argString(args, "title")
				if title == "" {
					return nil, fmt.Errorf("title is required")
				}
				argv := []string{"pr", "create", "--title", title, "--json"}
				if body := argString(args, "body"); body != "" {
					argv = append(argv, "--body", body)
				}
				argv = appendStringFlag(argv, args, "base", "--base")
				argv = appendStringFlag(argv, args, "head", "--head")
				if argBool(args, "draft") {
					argv = append(argv, "--draft")
				}
				for _, reviewer := range argStrings(args, "reviewers") {
					argv = append(argv, "--reviewer", reviewer)
				}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pr_comment",
			Description: "Add a comment to a pull request. This changes remote state.",
			ReadOnly:    false,
			InputSchema: objectSchema(map[string]any{
				"id":       stringProp("Pull request ID"),
				"repo":     stringProp("Repository as OWNER/REPO"),
				"body":     stringProp("Comment text"),
				"reply_to": intProp("Comment ID to reply to"),
			}, "id", "body"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				body := argString(args, "body")
				if id == "" || body == "" {
					return nil, fmt.Errorf("id and body are required")
				}
				argv := []string{"pr", "comment", id, "--body", body}
				if replyTo, ok := argInt(args, "reply_to"); ok && replyTo > 0 {
					argv = append(argv, "--reply-to", strconv.Itoa(replyTo))
				}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pr_merge",
			Description: "Merge a pull request. This changes remote state.",
			ReadOnly:    false,
			InputSchema: objectSchema(map[string]any{
				"id":                  stringProp("Pull request ID"),
				"repo":                stringProp("Repository as OWNER/REPO"),
				"strategy":            stringProp("merge_commit, squash, fast_forward, ..."),
				"message":             stringProp("Merge commit message"),
				"close_source_branch": boolProp("Close the source branch after merging"),
			}, "id"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				if id == "" {
					return nil, fmt.Errorf("id is required")
				}
				argv := []string{"pr", "merge", id}
				argv = appendStringFlag(argv, args, "strategy", "--strategy")
				argv = appendStringFlag(argv, args, "message", "--message")
				if argBool(args, "close_source_branch") {
					argv = append(argv, "--close-source-branch")
				}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pr_checks",
			Description: "Show build statuses for a pull request.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"id":   stringProp("Pull request ID"),
				"repo": stringProp("Repository as OWNER/REPO"),
			}, "id"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				if id == "" {
					return nil, fmt.Errorf("id is required")
				}
				argv := []string{"pr", "checks", id, "--json"}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pipeline_list",
			Description: "List pipeline runs for a repository.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"repo":   stringProp("Repository as OWNER/REPO"),
				"branch": stringProp("Branch filter"),
				"status": stringProp("Status filter"),
				"limit":  intProp("Maximum number of runs (0 for all)"),
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"pipeline", "list", "--json"}
				argv = appendStringFlag(argv, args, "branch", "--branch")
				argv = appendStringFlag(argv, args, "status", "--status")
				argv = appendLimit(argv, args)
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pipeline_view",
			Description: "Show a pipeline run and its steps.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"id":   stringProp("Pipeline UUID or build number"),
				"repo": stringProp("Repository as OWNER/REPO"),
			}, "id"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				if id == "" {
					return nil, fmt.Errorf("id is required")
				}
				argv := []string{"pipeline", "view", id, "--json"}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pipeline_run",
			Description: "Start a pipeline. This changes remote state.",
			ReadOnly:    false,
			InputSchema: objectSchema(map[string]any{
				"repo":   stringProp("Repository as OWNER/REPO"),
				"branch": stringProp("Branch to run (default current)"),
				"custom": stringProp("Custom pipeline pattern"),
				"vars":   map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Pipeline variables"},
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"pipeline", "run"}
				argv = appendStringFlag(argv, args, "branch", "--branch")
				argv = appendStringFlag(argv, args, "custom", "--custom")
				vars := argMap(args, "vars")
				keys := make([]string, 0, len(vars))
				for key := range vars {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					argv = append(argv, "--var", key+"="+vars[key])
				}
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "pipeline_logs",
			Description: "Print logs of a pipeline step.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"id":   stringProp("Pipeline UUID or build number"),
				"repo": stringProp("Repository as OWNER/REPO"),
				"step": stringProp("Step index (1-based), name, or UUID"),
			}, "id"),
			Args: func(args map[string]any) ([]string, error) {
				id := argString(args, "id")
				if id == "" {
					return nil, fmt.Errorf("id is required")
				}
				argv := []string{"pipeline", "logs", id}
				argv = appendStringFlag(argv, args, "step", "--step")
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "workspace_list",
			Description: "List Bitbucket workspaces the credential can access.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"limit": intProp("Maximum number of workspaces"),
			}),
			Args: func(args map[string]any) ([]string, error) {
				argv := []string{"workspace", "list", "--json"}
				argv = appendLimit(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "commit_status_list",
			Description: "List build statuses for a commit.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"commit": stringProp("Commit hash"),
				"repo":   stringProp("Repository as OWNER/REPO"),
				"limit":  intProp("Maximum number of statuses"),
			}, "commit"),
			Args: func(args map[string]any) ([]string, error) {
				commit := argString(args, "commit")
				if commit == "" {
					return nil, fmt.Errorf("commit is required")
				}
				argv := []string{"commit", "status", "list", commit, "--json"}
				argv = appendLimit(argv, args)
				argv = appendRepoArgs(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "search_code",
			Description: "Search code in a Cloud workspace.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"query":     stringProp("Search query"),
				"workspace": stringProp("Workspace slug"),
				"limit":     intProp("Maximum number of results"),
			}, "query"),
			Args: func(args map[string]any) ([]string, error) {
				query := argString(args, "query")
				if query == "" {
					return nil, fmt.Errorf("query is required")
				}
				argv := []string{"search", "code", query, "--json"}
				if workspace := argString(args, "workspace"); workspace != "" {
					argv = append(argv, "--workspace", workspace)
				}
				argv = appendLimit(argv, args)
				return argv, nil
			},
		},
		{
			Name:        "api_get",
			Description: "Make a read-only GET request to the Bitbucket REST API.",
			ReadOnly:    true,
			InputSchema: objectSchema(map[string]any{
				"path":   stringProp("API path relative to the REST base"),
				"fields": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Query parameters"},
			}, "path"),
			Args: func(args map[string]any) ([]string, error) {
				path := argString(args, "path")
				if path == "" {
					return nil, fmt.Errorf("path is required")
				}
				argv := []string{"api", path}
				argv = appendMapFlags(argv, args, "fields")
				return argv, nil
			},
		},
		{
			Name:        "api_request",
			Description: "Make a raw Bitbucket REST API request (any method). This may change remote state.",
			ReadOnly:    false,
			InputSchema: objectSchema(map[string]any{
				"method": stringProp("HTTP method (default GET)"),
				"path":   stringProp("API path relative to the REST base"),
				"fields": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Query (GET) or JSON body fields"},
			}, "path"),
			Args: func(args map[string]any) ([]string, error) {
				path := argString(args, "path")
				if path == "" {
					return nil, fmt.Errorf("path is required")
				}
				method := strings.ToUpper(argString(args, "method"))
				if method == "" {
					method = "GET"
				}
				argv := []string{"api", method, path}
				argv = appendMapFlags(argv, args, "fields")
				return argv, nil
			},
		},
	}
}

func appendMapFlags(argv []string, args map[string]any, key string) []string {
	values := argMap(args, key)
	keys := make([]string, 0, len(values))
	for name := range values {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		argv = append(argv, "-f", name+"="+values[name])
	}
	return argv
}

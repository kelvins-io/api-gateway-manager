package mcp

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// routeTool describes one REST endpoint mapped to an MCP tool.
type routeTool struct {
	Name        string
	Description string
	Method      string
	Path        string // may contain {id}, {gid}, {aid}, etc.
	PathParams  []string
	QueryParams []string
	HasBody     bool
	BodyHint    string // description for body JSON object
	Public      bool   // no auth required
}

func registerRouteTools(s *server.MCPServer, exec Executor, tools []routeTool) {
	for _, t := range tools {
		registerRouteTool(s, exec, t)
	}
}

func registerRouteTool(s *server.MCPServer, exec Executor, t routeTool) {
	opts := []mcp.ToolOption{
		mcp.WithDescription(t.Description),
	}
	for _, p := range t.PathParams {
		opts = append(opts, mcp.WithString(p, mcp.Required(), mcp.Description("Path parameter: "+p)))
	}
	for _, q := range t.QueryParams {
		opts = append(opts, mcp.WithString(q, mcp.Description("Query parameter: "+q)))
	}
	if t.HasBody {
		hint := t.BodyHint
		if hint == "" {
			hint = "JSON request body matching the REST API schema"
		}
		opts = append(opts, mcp.WithObject("body", mcp.Required(), mcp.Description(hint)))
	}
	if !t.Public {
		opts = append(opts, mcp.WithString("token", mcp.Description("Optional Bearer JWT override for this call")))
	}

	tool := mcp.NewTool(t.Name, opts...)
	rt := t
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return invokeRoute(ctx, exec, rt, req)
	})
}

func invokeRoute(ctx context.Context, exec Executor, t routeTool, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if override := strings.TrimSpace(req.GetString("token", "")); override != "" {
		ctx = WithToken(ctx, override)
	}

	path := t.Path
	for _, p := range t.PathParams {
		val, err := req.RequireString(p)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		path = strings.ReplaceAll(path, "{"+p+"}", url.PathEscape(val))
	}

	query := url.Values{}
	for _, q := range t.QueryParams {
		if v := strings.TrimSpace(req.GetString(q, "")); v != "" {
			query.Set(q, v)
		}
	}

	var body json.RawMessage
	if t.HasBody {
		args := req.GetArguments()
		raw, ok := args["body"]
		if !ok || raw == nil {
			return mcp.NewToolResultError("body is required"), nil
		}
		encoded, err := json.Marshal(raw)
		if err != nil {
			return mcp.NewToolResultError("invalid body: " + err.Error()), nil
		}
		body = encoded
	}

	status, raw, err := exec.Do(ctx, t.Method, path, query, body)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	text := FormatHTTPResult(status, raw)
	if status >= 400 {
		return mcp.NewToolResultError(text), nil
	}
	return mcp.NewToolResultText(text), nil
}

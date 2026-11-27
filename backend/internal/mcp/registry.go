package mcp

import (
	"github.com/mark3labs/mcp-go/server"
)

const (
	ServerName    = "api-gateway-manager"
	ServerVersion = "1.0.0"
)

// NewServer creates an MCP server with all AGM REST tools registered.
func NewServer(exec Executor) *server.MCPServer {
	s := server.NewMCPServer(
		ServerName,
		ServerVersion,
		server.WithToolCapabilities(true),
	)
	Register(s, exec)
	return s
}

// Register adds every AGM tool onto an existing MCP server.
func Register(s *server.MCPServer, exec Executor) {
	registerRouteTools(s, exec, healthTools())
	registerRouteTools(s, exec, authTools())
	registerRouteTools(s, exec, spaceTools())
	registerRouteTools(s, exec, gatewayTools())
	registerRouteTools(s, exec, groupTools())
	registerRouteTools(s, exec, apiTools())
	registerRouteTools(s, exec, marketTools())
	registerRouteTools(s, exec, upstreamTools())
	registerRouteTools(s, exec, consumerTools())
	registerRouteTools(s, exec, pluginTools())
	registerRouteTools(s, exec, debugTools())
}

// ToolNames returns the registered tool names (for tests / docs).
func ToolNames() []string {
	var names []string
	for _, group := range [][]routeTool{
		healthTools(), authTools(), spaceTools(), gatewayTools(), groupTools(),
		apiTools(), marketTools(), upstreamTools(), consumerTools(), pluginTools(), debugTools(),
	} {
		for _, t := range group {
			names = append(names, t.Name)
		}
	}
	return names
}

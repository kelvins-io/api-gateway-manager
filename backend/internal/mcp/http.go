package mcp

import (
	"context"
	"net/http"

	"github.com/mark3labs/mcp-go/server"
)

// NewStreamableHTTPHandler builds a Streamable HTTP MCP handler.
// Bearer tokens on the MCP request are forwarded into tool execution context.
func NewStreamableHTTPHandler(exec Executor, opts ...server.StreamableHTTPOption) http.Handler {
	mcpServer := NewServer(exec)
	base := []server.StreamableHTTPOption{
		server.WithStateLess(true),
		server.WithDisableLocalhostProtection(true),
		server.WithHTTPContextFunc(func(ctx context.Context, r *http.Request) context.Context {
			if token := TokenFromAuthorizationHeader(r.Header.Get("Authorization")); token != "" {
				return WithToken(ctx, token)
			}
			return ctx
		}),
	}
	base = append(base, opts...)
	return server.NewStreamableHTTPServer(mcpServer, base...)
}

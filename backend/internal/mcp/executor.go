package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Executor performs an HTTP request against the AGM REST API.
type Executor interface {
	Do(ctx context.Context, method, path string, query url.Values, body json.RawMessage) (status int, raw json.RawMessage, err error)
}

// FormatHTTPResult turns a REST response into MCP tool text.
func FormatHTTPResult(status int, raw json.RawMessage) string {
	if len(raw) == 0 {
		return fmt.Sprintf(`{"http_status":%d,"body":null}`, status)
	}
	return fmt.Sprintf(`{"http_status":%d,"body":%s}`, status, string(raw))
}

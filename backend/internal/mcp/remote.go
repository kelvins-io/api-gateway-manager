package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RemoteExecutor calls a remote AGM REST base URL (used by stdio MCP).
type RemoteExecutor struct {
	BaseURL    string
	HTTPClient *http.Client
	FixedToken string // optional default token when context has none
}

func NewRemoteExecutor(baseURL, token string) *RemoteExecutor {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &RemoteExecutor{
		BaseURL:    baseURL,
		FixedToken: strings.TrimSpace(token),
		HTTPClient: &http.Client{Timeout: 120 * time.Second},
	}
}

func (e *RemoteExecutor) Do(ctx context.Context, method, path string, query url.Values, body json.RawMessage) (int, json.RawMessage, error) {
	if e == nil || e.BaseURL == "" {
		return 0, nil, fmt.Errorf("remote executor: base URL is empty")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := e.BaseURL + path
	if len(query) > 0 {
		u = u + "?" + query.Encode()
	}

	var bodyReader io.Reader
	if len(body) > 0 && string(body) != "null" {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	token := TokenFromContext(ctx)
	if token == "" {
		token = e.FixedToken
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := e.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	raw := json.RawMessage(bytes.TrimSpace(data))
	if len(raw) == 0 {
		raw = json.RawMessage("null")
	} else if !json.Valid(raw) {
		escaped, _ := json.Marshal(string(data))
		raw = json.RawMessage(escaped)
	}
	return resp.StatusCode, raw, nil
}

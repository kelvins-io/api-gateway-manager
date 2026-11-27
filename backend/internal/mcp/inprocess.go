package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

// InProcessExecutor invokes the Gin engine in-process (no network hop).
type InProcessExecutor struct {
	Handler http.Handler
}

func NewInProcessExecutor(h http.Handler) *InProcessExecutor {
	return &InProcessExecutor{Handler: h}
}

func (e *InProcessExecutor) Do(ctx context.Context, method, path string, query url.Values, body json.RawMessage) (int, json.RawMessage, error) {
	if e == nil || e.Handler == nil {
		return 0, nil, fmt.Errorf("in-process executor: handler is nil")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u := path
	if len(query) > 0 {
		u = path + "?" + query.Encode()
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
	if token := TokenFromContext(ctx); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	e.Handler.ServeHTTP(rec, req)
	raw := json.RawMessage(bytes.TrimSpace(rec.Body.Bytes()))
	if len(raw) == 0 {
		raw = json.RawMessage("null")
	} else if !json.Valid(raw) {
		escaped, _ := json.Marshal(rec.Body.String())
		raw = json.RawMessage(escaped)
	}
	return rec.Code, raw, nil
}

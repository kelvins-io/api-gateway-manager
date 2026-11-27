package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

func TestToolNamesUniqueAndComplete(t *testing.T) {
	names := ToolNames()
	if len(names) < 60 {
		t.Fatalf("expected at least 60 tools, got %d", len(names))
	}
	seen := map[string]struct{}{}
	for _, n := range names {
		if n == "" {
			t.Fatal("empty tool name")
		}
		if _, ok := seen[n]; ok {
			t.Fatalf("duplicate tool name: %s", n)
		}
		seen[n] = struct{}{}
	}
	required := []string{
		"health", "auth_login", "auth_me", "space_list", "space_create",
		"gateway_list", "gateway_probe", "group_list", "api_publish",
		"api_import_openapi", "market_list_apis", "upstream_list",
		"consumer_sync", "plugin_list", "debug_proxy", "debug_history_list",
	}
	for _, n := range required {
		if _, ok := seen[n]; !ok {
			t.Fatalf("missing required tool: %s", n)
		}
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	t.Logf("registered %d tools; first=%s last=%s", len(sorted), sorted[0], sorted[len(sorted)-1])
}

func TestInProcessHealth(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"status":"up"}}`))
	})
	exec := NewInProcessExecutor(mux)

	status, raw, err := exec.Do(context.Background(), http.MethodGet, "/health", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Fatalf("status=%d body=%s", status, raw)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
}

func TestInvokeRouteAuthHeader(t *testing.T) {
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"id":1}}`))
	})
	exec := NewInProcessExecutor(mux)
	ctx := WithToken(context.Background(), "test-jwt")

	status, _, err := exec.Do(ctx, http.MethodGet, "/api/v1/auth/me", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Fatalf("status=%d", status)
	}
	if gotAuth != "Bearer test-jwt" {
		t.Fatalf("Authorization=%q", gotAuth)
	}
}

func TestRemoteExecutorBuildsURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/spaces" {
			t.Fatalf("path=%s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer abc" {
			t.Fatalf("auth=%s", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()

	exec := NewRemoteExecutor(srv.URL, "abc")
	status, _, err := exec.Do(context.Background(), http.MethodGet, "/api/v1/spaces", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Fatalf("status=%d", status)
	}
}

package mcp

func debugTools() []routeTool {
	return []routeTool{
		{
			Name:        "debug_proxy",
			Description: "Server-side HTTP debug proxy to bypass browser CORS (POST /api/v1/debug/proxy).",
			Method:      "POST",
			Path:        "/api/v1/debug/proxy",
			HasBody:     true,
			BodyHint:    `{"method":"GET","url":"https://...","headers":{},"query":{},"body":"","body_type":"none"}`,
		},
		{
			Name:        "debug_history_list",
			Description: "List space debug histories (GET /api/v1/spaces/{id}/debug-histories).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/debug-histories",
			PathParams:  []string{"id"},
			QueryParams: []string{"page", "page_size"},
		},
		{
			Name:        "debug_history_create",
			Description: "Save a debug request snapshot to the space (POST /api/v1/spaces/{id}/debug-histories).",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/debug-histories",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    "CreateDebugHistoryInput JSON (name + request snapshot fields)",
		},
		{
			Name:        "debug_history_get",
			Description: "Get a debug history entry (GET /api/v1/spaces/{id}/debug-histories/{hid}).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/debug-histories/{hid}",
			PathParams:  []string{"id", "hid"},
		},
		{
			Name:        "debug_history_delete",
			Description: "Delete a debug history entry (DELETE /api/v1/spaces/{id}/debug-histories/{hid}).",
			Method:      "DELETE",
			Path:        "/api/v1/spaces/{id}/debug-histories/{hid}",
			PathParams:  []string{"id", "hid"},
		},
	}
}

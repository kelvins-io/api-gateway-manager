package mcp

func pluginTools() []routeTool {
	return []routeTool{
		{
			Name:        "plugin_list",
			Description: "List plugin templates in a space (GET /api/v1/spaces/{id}/plugins).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/plugins",
			PathParams:  []string{"id"},
			QueryParams: []string{"name", "page", "page_size"},
		},
		{
			Name:        "plugin_list_apis",
			Description: "List APIs linked to a plugin (GET /api/v1/spaces/{id}/plugins/{pid}/apis).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/plugins/{pid}/apis",
			PathParams:  []string{"id", "pid"},
		},
		{
			Name:        "plugin_create",
			Description: "Create a plugin template (POST /api/v1/spaces/{id}/plugins). space_admin only.",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/plugins",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    `{"name":"string","plugin_type":"key-auth","config":{},"enabled":true,"api_ids":[]}`,
		},
		{
			Name:        "plugin_update",
			Description: "Update a plugin template (PUT /api/v1/spaces/{id}/plugins/{pid}). plugin_type cannot change.",
			Method:      "PUT",
			Path:        "/api/v1/spaces/{id}/plugins/{pid}",
			PathParams:  []string{"id", "pid"},
			HasBody:     true,
			BodyHint:    `{"name":"string","plugin_type":"key-auth","config":{},"enabled":true,"api_ids":[]}`,
		},
		{
			Name:        "plugin_delete",
			Description: "Delete a plugin template (DELETE /api/v1/spaces/{id}/plugins/{pid}). Fails if still linked to APIs.",
			Method:      "DELETE",
			Path:        "/api/v1/spaces/{id}/plugins/{pid}",
			PathParams:  []string{"id", "pid"},
		},
	}
}

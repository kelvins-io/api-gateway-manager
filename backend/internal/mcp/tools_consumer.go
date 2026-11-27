package mcp

func consumerTools() []routeTool {
	return []routeTool{
		{
			Name:        "consumer_list",
			Description: "List consumers in a space (GET /api/v1/spaces/{id}/consumers).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/consumers",
			PathParams:  []string{"id"},
			QueryParams: []string{"name", "page", "page_size"},
		},
		{
			Name:        "consumer_create",
			Description: "Create a consumer (POST /api/v1/spaces/{id}/consumers). space_admin only.",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/consumers",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    `{"username":"string","custom_id":"","credentials":[],"api_ids":[]}`,
		},
		{
			Name:        "consumer_sync",
			Description: "Sync space consumers to Kong gateways (POST /api/v1/spaces/{id}/consumers/sync).",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/consumers/sync",
			PathParams:  []string{"id"},
		},
		{
			Name:        "consumer_update",
			Description: "Update a consumer (PUT /api/v1/spaces/{id}/consumers/{cid}).",
			Method:      "PUT",
			Path:        "/api/v1/spaces/{id}/consumers/{cid}",
			PathParams:  []string{"id", "cid"},
			HasBody:     true,
			BodyHint:    `{"username":"string","custom_id":"","credentials":[],"api_ids":[]}`,
		},
		{
			Name:        "consumer_delete",
			Description: "Delete a consumer (DELETE /api/v1/spaces/{id}/consumers/{cid}). Fails if still linked to APIs.",
			Method:      "DELETE",
			Path:        "/api/v1/spaces/{id}/consumers/{cid}",
			PathParams:  []string{"id", "cid"},
		},
	}
}

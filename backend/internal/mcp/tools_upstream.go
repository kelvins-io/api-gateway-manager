package mcp

func upstreamTools() []routeTool {
	return []routeTool{
		{
			Name:        "upstream_list",
			Description: "List upstreams in a space (GET /api/v1/spaces/{id}/upstreams).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/upstreams",
			PathParams:  []string{"id"},
			QueryParams: []string{"name", "page", "page_size"},
		},
		{
			Name:        "upstream_create",
			Description: "Create an upstream (POST /api/v1/spaces/{id}/upstreams). space_admin only.",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/upstreams",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    "Upstream JSON: name, algorithm, targets, healthchecks, etc.",
		},
		{
			Name:        "upstream_update",
			Description: "Update an upstream (PUT /api/v1/spaces/{id}/upstreams/{upid}).",
			Method:      "PUT",
			Path:        "/api/v1/spaces/{id}/upstreams/{upid}",
			PathParams:  []string{"id", "upid"},
			HasBody:     true,
			BodyHint:    "Upstream update JSON matching REST schema",
		},
		{
			Name:        "upstream_delete",
			Description: "Delete an upstream (DELETE /api/v1/spaces/{id}/upstreams/{upid}).",
			Method:      "DELETE",
			Path:        "/api/v1/spaces/{id}/upstreams/{upid}",
			PathParams:  []string{"id", "upid"},
		},
	}
}

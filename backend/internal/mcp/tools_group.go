package mcp

func groupTools() []routeTool {
	return []routeTool{
		{
			Name:        "group_list",
			Description: "List API groups in a space (GET /api/v1/spaces/{id}/groups).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/groups",
			PathParams:  []string{"id"},
		},
		{
			Name:        "group_create",
			Description: "Create an API group (POST /api/v1/spaces/{id}/groups). Requires gateway_id. space_admin only.",
			Method:      "POST",
			Path:        "/api/v1/spaces/{id}/groups",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    `{"name":"string","gateway_id":1,"description":"optional"}`,
		},
		{
			Name:        "group_get",
			Description: "Get group detail (GET /api/v1/groups/{gid}).",
			Method:      "GET",
			Path:        "/api/v1/groups/{gid}",
			PathParams:  []string{"gid"},
		},
		{
			Name:        "group_update",
			Description: "Update a group (PUT /api/v1/groups/{gid}). Gateway cannot be changed.",
			Method:      "PUT",
			Path:        "/api/v1/groups/{gid}",
			PathParams:  []string{"gid"},
			HasBody:     true,
			BodyHint:    `{"name":"string","description":"optional"}`,
		},
		{
			Name:        "group_delete",
			Description: "Delete a group (DELETE /api/v1/groups/{gid}). Fails if APIs still exist.",
			Method:      "DELETE",
			Path:        "/api/v1/groups/{gid}",
			PathParams:  []string{"gid"},
		},
	}
}

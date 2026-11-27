package mcp

func gatewayTools() []routeTool {
	return []routeTool{
		{
			Name:        "gateway_list",
			Description: "List all gateways (GET /api/v1/gateways). system_admin only.",
			Method:      "GET",
			Path:        "/api/v1/gateways",
		},
		{
			Name:        "gateway_get",
			Description: "Get gateway detail (GET /api/v1/gateways/{id}). system_admin only.",
			Method:      "GET",
			Path:        "/api/v1/gateways/{id}",
			PathParams:  []string{"id"},
		},
		{
			Name:        "gateway_create",
			Description: "Create a gateway (POST /api/v1/gateways). Probes Admin API. system_admin only.",
			Method:      "POST",
			Path:        "/api/v1/gateways",
			HasBody:     true,
			BodyHint:    `{"name":"string","admin_api":"http://host:8001","domain":"host:8000","network_zone":"optional","shared":true}`,
		},
		{
			Name:        "gateway_update",
			Description: "Update a gateway (PUT /api/v1/gateways/{id}). system_admin only.",
			Method:      "PUT",
			Path:        "/api/v1/gateways/{id}",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    `{"name":"string","admin_api":"http://host:8001","domain":"host:8000","network_zone":"optional","shared":true}`,
		},
		{
			Name:        "gateway_delete",
			Description: "Delete a gateway (DELETE /api/v1/gateways/{id}). system_admin only.",
			Method:      "DELETE",
			Path:        "/api/v1/gateways/{id}",
			PathParams:  []string{"id"},
		},
		{
			Name:        "gateway_probe",
			Description: "Probe whether a Kong Admin API is reachable (POST /api/v1/gateways/probe). system_admin only.",
			Method:      "POST",
			Path:        "/api/v1/gateways/probe",
			HasBody:     true,
			BodyHint:    `{"admin_api":"http://host:8001"}`,
		},
		{
			Name:        "gateway_list_unauthorized_spaces",
			Description: "List active spaces not yet authorized for a private gateway (GET /api/v1/gateways/{id}/unauthorized-spaces).",
			Method:      "GET",
			Path:        "/api/v1/gateways/{id}/unauthorized-spaces",
			PathParams:  []string{"id"},
		},
		{
			Name:        "gateway_authorize_spaces",
			Description: "Authorize spaces to use a private gateway (POST /api/v1/gateways/{id}/authorize-spaces).",
			Method:      "POST",
			Path:        "/api/v1/gateways/{id}/authorize-spaces",
			PathParams:  []string{"id"},
			HasBody:     true,
			BodyHint:    `{"space_ids":[1,2]}`,
		},
		{
			Name:        "gateway_options",
			Description: "List gateway options for binding groups (GET /api/v1/gateways-options). No admin_api exposed.",
			Method:      "GET",
			Path:        "/api/v1/gateways-options",
		},
		{
			Name:        "gateway_options_for_space",
			Description: "List gateway options available to a space (GET /api/v1/spaces/{id}/gateway-options).",
			Method:      "GET",
			Path:        "/api/v1/spaces/{id}/gateway-options",
			PathParams:  []string{"id"},
		},
	}
}

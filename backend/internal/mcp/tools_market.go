package mcp

func marketTools() []routeTool {
	return []routeTool{
		{
			Name:        "market_list_apis",
			Description: "List shared APIs in the market (GET /api/v1/market/apis).",
			Method:      "GET",
			Path:        "/api/v1/market/apis",
			QueryParams: []string{"name", "auth_type", "page", "page_size"},
		},
		{
			Name:        "market_list_linkable_consumers",
			Description: "List consumers in caller's admin spaces that can link to a market API (GET /api/v1/market/apis/{aid}/linkable-consumers).",
			Method:      "GET",
			Path:        "/api/v1/market/apis/{aid}/linkable-consumers",
			PathParams:  []string{"aid"},
		},
		{
			Name:        "market_link_consumers",
			Description: "Link space consumers to a market API (POST /api/v1/market/apis/{aid}/link-consumers).",
			Method:      "POST",
			Path:        "/api/v1/market/apis/{aid}/link-consumers",
			PathParams:  []string{"aid"},
			HasBody:     true,
			BodyHint:    `{"consumer_ids":[1,2]}`,
		},
	}
}

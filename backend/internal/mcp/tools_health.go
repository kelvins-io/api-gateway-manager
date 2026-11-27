package mcp

func healthTools() []routeTool {
	return []routeTool{
		{
			Name:        "health",
			Description: "Health check for API Gateway Manager backend (GET /health).",
			Method:      "GET",
			Path:        "/health",
			Public:      true,
		},
	}
}

package mcp

func authTools() []routeTool {
	return []routeTool{
		{
			Name:        "auth_register",
			Description: "Register a user (POST /api/v1/auth/register). First user becomes system_admin.",
			Method:      "POST",
			Path:        "/api/v1/auth/register",
			HasBody:     true,
			BodyHint:    `{"username":"string","password":"string"}`,
			Public:      true,
		},
		{
			Name:        "auth_login",
			Description: "Login and obtain JWT (POST /api/v1/auth/login). Use returned token as AGM_TOKEN or Authorization Bearer.",
			Method:      "POST",
			Path:        "/api/v1/auth/login",
			HasBody:     true,
			BodyHint:    `{"username":"string","password":"string"}`,
			Public:      true,
		},
		{
			Name:        "auth_me",
			Description: "Get current user profile (GET /api/v1/auth/me).",
			Method:      "GET",
			Path:        "/api/v1/auth/me",
		},
	}
}

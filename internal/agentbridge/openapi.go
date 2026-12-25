package agentbridge

import "strings"

func buildOpenAPISpec(version, baseURL string, eff ExposeConfig) map[string]any {
	paths := map[string]any{
		"/health": map[string]any{
			"get": map[string]any{
				"operationId": "health",
				"tags":        []string{"system"},
				"summary":     "Service health and effective module exposure",
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
				},
			},
		},
		"/.well-known/bailidesk": map[string]any{
			"get": map[string]any{
				"operationId": "wellKnown",
				"tags":        []string{"system"},
				"summary":     "BailiDesk Agent Bridge discovery manifest",
				"responses": map[string]any{
					"200": map[string]any{"description": "OK"},
				},
			},
		},
	}

	for _, tool := range AllTools() {
		params := make([]map[string]any, 0, len(tool.Params))
		for _, p := range tool.Params {
			in := "query"
			if strings.Contains(tool.RestPath, "{"+p.Name+"}") {
				in = "path"
			}
			schema := map[string]any{"type": p.Type}
			if len(p.Enum) > 0 {
				schema["enum"] = p.Enum
			}
			if p.Default != nil {
				schema["default"] = p.Default
			}
			params = append(params, map[string]any{
				"name":        p.Name,
				"in":          in,
				"required":    p.Required || in == "path",
				"description": p.Description,
				"schema":      schema,
			})
		}

		op := map[string]any{
			"operationId":     tool.Name,
			"tags":            []string{tool.Module},
			"summary":         tool.Description,
			"description":     tool.Description,
			"x-module":        tool.Module,
			"x-moduleEnabled": eff.ModuleEnabled(tool.Module),
			"x-mcpTool":       tool.Name,
			"security":        []map[string]any{{"bearerAuth": []string{}}, {}},
			"responses": map[string]any{
				"200": map[string]any{"description": "JSON response"},
				"400": map[string]any{"description": "Bad request"},
				"401": map[string]any{"description": "Bearer token required"},
				"403": map[string]any{"description": "Module disabled or forbidden Host/Origin"},
				"404": map[string]any{"description": "Not found"},
			},
		}
		if len(params) > 0 {
			op["parameters"] = params
		}
		paths[tool.RestPath] = map[string]any{"get": op}
	}

	servers := []map[string]any{}
	if baseURL != "" {
		servers = append(servers, map[string]any{"url": baseURL, "description": "Local loopback instance"})
	}

	return map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "BailiDesk Local Agent Bridge API",
			"version":     version,
			"description": "Strictly read-only loopback API exposing BailiDesk knowledge over REST and Streamable HTTP MCP (/mcp).",
		},
		"servers": servers,
		"paths":   paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "bd_<hex>",
				},
			},
		},
	}
}

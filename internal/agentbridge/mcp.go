package agentbridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	mcpProtocolLatest = "2025-03-26"
	mcpProtocolCompat = "2024-11-05"
)

type jsonRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type mcpResourceSpec struct {
	URI         string
	Name        string
	Module      string
	Description string
	MimeType    string
}

func allMCPResources() []mcpResourceSpec {
	return []mcpResourceSpec{
		{
			URI:         "bailidesk://overview",
			Name:        "BailiDesk Overview",
			Module:      "core",
			Description: "Cross-module summary of enabled BailiDesk domains.",
			MimeType:    "application/json",
		},
		{
			URI:         "bailidesk://notes/recent",
			Name:        "Recent Notes",
			Module:      "notes",
			Description: "Most recently updated BailiDesk notes (up to 20 summaries).",
			MimeType:    "application/json",
		},
		{
			URI:         "bailidesk://trends/daily",
			Name:        "Daily GitHub Trends",
			Module:      "trendshift",
			Description: "Latest default GitHub TrendShift board snapshot (up to 25 repos).",
			MimeType:    "application/json",
		},
		{
			URI:         "bailidesk://ainews/daily/latest",
			Name:        "Latest AI News Daily",
			Module:      "ainews",
			Description: "Latest AI News daily digest.",
			MimeType:    "application/json",
		},
		{
			URI:         "bailidesk://todos/active",
			Name:        "Active TODOs",
			Module:      "todo",
			Description: "Open unfinished TODO tasks and statistics.",
			MimeType:    "application/json",
		},
	}
}

func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Allow", "POST, DELETE")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use POST for MCP requests or DELETE to end a session")
		return
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
		return
	case http.MethodPost:
		// proceed
	default:
		w.Header().Set("Allow", "POST, DELETE")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Unsupported HTTP method")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeMCPResult(w, r, http.StatusRequestEntityTooLarge, jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &jsonRPCError{Code: -32600, Message: "Request body exceeds 1 MiB limit"},
			})
			return
		}
		writeMCPResult(w, r, http.StatusBadRequest, jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32700, Message: "Failed to read request body"},
		})
		return
	}

	var req jsonRPCRequest
	if err := json.Unmarshal(body, &req); err != nil || req.JSONRPC != "2.0" || req.Method == "" {
		writeMCPResult(w, r, http.StatusOK, jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &jsonRPCError{Code: -32700, Message: "Invalid JSON-RPC 2.0 request"},
		})
		return
	}

	// Notifications have no id (or explicitly omitted).
	if req.Method == "notifications/initialized" || strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	id := req.ID
	if len(id) == 0 {
		id = json.RawMessage("null")
	}

	resp := s.dispatchMCP(r.Context(), req.Method, req.Params)
	resp.JSONRPC = "2.0"
	resp.ID = id
	writeMCPResult(w, r, http.StatusOK, resp)
}

func writeMCPResult(w http.ResponseWriter, r *http.Request, status int, resp jsonRPCResponse) {
	accept := strings.ToLower(r.Header.Get("Accept"))
	// Streamable HTTP allows SSE response when client exclusively asks for text/event-stream.
	if strings.Contains(accept, "text/event-stream") && !strings.Contains(accept, "application/json") {
		payload, _ := json.Marshal(resp)
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", payload)
		if fl, ok := w.(http.Flusher); ok {
			fl.Flush()
		}
		return
	}
	writeJSON(w, status, resp)
}

func (s *Server) dispatchMCP(ctx context.Context, method string, params json.RawMessage) jsonRPCResponse {
	switch method {
	case "initialize":
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(params, &initParams)
		negotiated := mcpProtocolLatest
		if initParams.ProtocolVersion == mcpProtocolCompat {
			negotiated = mcpProtocolCompat
		}
		return jsonRPCResponse{
			Result: map[string]any{
				"protocolVersion": negotiated,
				"capabilities": map[string]any{
					"tools":     map[string]any{"listChanged": false},
					"resources": map[string]any{"subscribe": false, "listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "BailiDesk",
					"version": s.appVersion,
				},
				"instructions": "BailiDesk read-only local Agent Bridge. All tools are non-destructive and respect app module switches and invest privacy gating.",
			},
		}

	case "ping":
		return jsonRPCResponse{Result: map[string]any{}}

	case "tools/list":
		eff := s.facade.Effective()
		specs := AllTools()
		tools := make([]map[string]any, 0, len(specs))
		for _, sp := range specs {
			if !eff.ModuleEnabled(sp.Module) {
				continue
			}
			tools = append(tools, map[string]any{
				"name":        sp.Name,
				"description": sp.Description,
				"inputSchema": buildToolInputSchema(sp.Params),
				"annotations": map[string]any{
					"readOnlyHint":    true,
					"destructiveHint": false,
					"idempotentHint":  true,
				},
			})
		}
		return jsonRPCResponse{Result: map[string]any{"tools": tools}}

	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(params, &p); err != nil || strings.TrimSpace(p.Name) == "" {
			return jsonRPCResponse{Error: &jsonRPCError{Code: -32602, Message: "Invalid tools/call parameters"}}
		}
		if p.Arguments == nil {
			p.Arguments = map[string]any{}
		}
		data, err := s.callTool(ctx, p.Name, p.Arguments)
		if err != nil {
			var modErr *ModuleDisabledError
			var badErr *BadRequestError
			var nfErr *NotFoundError
			if errors.As(err, &modErr) || errors.As(err, &badErr) || errors.As(err, &nfErr) {
				return jsonRPCResponse{
					Result: map[string]any{
						"isError": true,
						"content": []map[string]any{{"type": "text", "text": err.Error()}},
					},
				}
			}
			if errors.Is(err, errUnknownTool) {
				return jsonRPCResponse{Error: &jsonRPCError{Code: -32602, Message: err.Error()}}
			}
			return jsonRPCResponse{
				Result: map[string]any{
					"isError": true,
					"content": []map[string]any{{"type": "text", "text": err.Error()}},
				},
			}
		}
		raw, _ := json.MarshalIndent(data, "", "  ")
		return jsonRPCResponse{
			Result: map[string]any{
				"content": []map[string]any{
					{"type": "text", "text": string(raw)},
				},
				"structuredContent": data,
			},
		}

	case "resources/list":
		eff := s.facade.Effective()
		res := make([]map[string]any, 0)
		for _, r := range allMCPResources() {
			if !eff.ModuleEnabled(r.Module) {
				continue
			}
			res = append(res, map[string]any{
				"uri":         r.URI,
				"name":        r.Name,
				"description": r.Description,
				"mimeType":    r.MimeType,
			})
		}
		return jsonRPCResponse{Result: map[string]any{"resources": res}}

	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(params, &p); err != nil || strings.TrimSpace(p.URI) == "" {
			return jsonRPCResponse{Error: &jsonRPCError{Code: -32602, Message: "Invalid resources/read parameters"}}
		}
		data, err := s.readResource(ctx, strings.TrimSpace(p.URI))
		if err != nil {
			code := -32002
			var modErr *ModuleDisabledError
			if errors.As(err, &modErr) {
				code = -32001
			}
			return jsonRPCResponse{Error: &jsonRPCError{Code: code, Message: err.Error()}}
		}
		raw, _ := json.MarshalIndent(data, "", "  ")
		return jsonRPCResponse{
			Result: map[string]any{
				"contents": []map[string]any{
					{
						"uri":      p.URI,
						"mimeType": "application/json",
						"text":     string(raw),
					},
				},
			},
		}

	default:
		return jsonRPCResponse{Error: &jsonRPCError{Code: -32601, Message: fmt.Sprintf("Method not found: %s", method)}}
	}
}

var errUnknownTool = errors.New("unknown tool")

func buildToolInputSchema(params []ParamDef) map[string]any {
	props := map[string]any{}
	required := make([]string, 0)
	for _, p := range params {
		entry := map[string]any{
			"type":        p.Type,
			"description": p.Description,
		}
		if len(p.Enum) > 0 {
			entry["enum"] = p.Enum
		}
		if p.Default != nil {
			entry["default"] = p.Default
		}
		props[p.Name] = entry
		if p.Required {
			required = append(required, p.Name)
		}
	}
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (any, error) {
	switch name {
	case "bailidesk_overview":
		return s.facade.Overview(ctx)

	case "bailidesk_search":
		return s.facade.Search(ctx, SearchParams{
			Query:   argString(args, "q"),
			Modules: splitCSV(argString(args, "modules")),
			Limit:   argInt(args, "limit", 10),
		})

	case "bailidesk_notes_list":
		return s.facade.ListNotes(ListNotesParams{
			Query:          argString(args, "q"),
			Tag:            argString(args, "tag"),
			IncludeDeleted: argBool(args, "includeDeleted"),
			Limit:          argInt(args, "limit", 20),
		})

	case "bailidesk_note_get":
		return s.facade.GetNote(int64(argInt(args, "id", 0)), argInt(args, "maxChars", 20000))

	case "bailidesk_notes_tags":
		return s.facade.ListNoteTags()

	case "bailidesk_trends_boards":
		return s.facade.TrendBoards()

	case "bailidesk_trends_list":
		return s.facade.TrendItems(TrendItemsParams{
			Source:   argString(args, "source"),
			Date:     argString(args, "date"),
			Keyword:  argString(args, "q"),
			Language: argString(args, "language"),
			Tag:      argString(args, "tag"),
			OnlyNew:  argBool(args, "onlyNew"),
			SortBy:   argString(args, "sortBy"),
			Order:    argString(args, "order"),
			Limit:    argInt(args, "limit", 25),
		})

	case "bailidesk_trends_repo":
		return s.facade.TrendRepo(argString(args, "repo"))

	case "bailidesk_favorites_list":
		return s.facade.ListFavorites(ListFavoritesParams{
			Query: argString(args, "q"),
			Limit: argInt(args, "limit", 50),
		})

	case "bailidesk_ainews_items":
		return s.facade.AINewsItems(ctx, AINewsItemsParams{
			Mode:         argString(args, "mode"),
			Category:     argString(args, "category"),
			Window:       argString(args, "window"),
			Query:        argString(args, "q"),
			Lang:         argString(args, "lang"),
			Limit:        argInt(args, "limit", 20),
			Cursor:       argString(args, "cursor"),
			ForceRefresh: argBool(args, "refresh"),
		})

	case "bailidesk_ainews_daily":
		return s.facade.AINewsDaily(ctx, argString(args, "date"), argString(args, "lang"), argBool(args, "refresh"))

	case "bailidesk_ainews_hot":
		return s.facade.AINewsHot(ctx, argString(args, "storyId"), argString(args, "lang"), argBool(args, "refresh"))

	case "bailidesk_ainews_resets":
		return s.facade.AINewsResets(ctx, argString(args, "provider"), argBool(args, "recentOnly"), argBool(args, "refresh"))

	case "bailidesk_todos_list":
		return s.facade.ListTodos(ListTodosParams{
			Status: argString(args, "status"),
			Query:  argString(args, "q"),
			Limit:  argInt(args, "limit", 50),
		})

	case "bailidesk_checkins_list":
		return s.facade.ListCheckins(argBool(args, "includeArchived"))

	case "bailidesk_countdowns_list":
		return s.facade.ListCountdowns(argString(args, "q"), argBool(args, "includeArchived"))

	case "bailidesk_invest_overview":
		return s.facade.InvestOverview()

	case "bailidesk_stock_research":
		return s.facade.StockResearch(argString(args, "code"), argInt(args, "limit", 20))

	default:
		return nil, fmt.Errorf("%w: %s", errUnknownTool, name)
	}
}

func (s *Server) readResource(ctx context.Context, uri string) (any, error) {
	switch uri {
	case "bailidesk://overview":
		return s.facade.Overview(ctx)
	case "bailidesk://notes/recent":
		return s.facade.ListNotes(ListNotesParams{Limit: 20})
	case "bailidesk://trends/daily":
		return s.facade.TrendItems(TrendItemsParams{Limit: 25})
	case "bailidesk://ainews/daily/latest":
		return s.facade.AINewsDaily(ctx, "latest", "zh", false)
	case "bailidesk://todos/active":
		return s.facade.ListTodos(ListTodosParams{Status: "todo", Limit: 50})
	default:
		return nil, fmt.Errorf("resource not found: %s", uri)
	}
}

func argString(args map[string]any, key string) string {
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func argInt(args map[string]any, key string, def int) int {
	v, ok := args[key]
	if !ok || v == nil {
		return def
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i)
		}
	case string:
		if i, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
			return i
		}
	}
	return def
}

func argBool(args map[string]any, key string) bool {
	v, ok := args[key]
	if !ok || v == nil {
		return false
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		lb := strings.ToLower(strings.TrimSpace(b))
		return lb == "true" || lb == "1" || lb == "yes"
	case float64:
		return b != 0
	}
	return false
}

func splitCSV(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

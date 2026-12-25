package agentbridge

// ParamDef describes one tool/endpoint parameter for MCP inputSchema and OpenAPI.
type ParamDef struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // string | integer | boolean
	Description string   `json:"description"`
	Required    bool     `json:"required,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Default     any      `json:"default,omitempty"`
}

// ToolSpec is the single source of truth shared across MCP tools/list,
// REST /api/v1/* routing, OpenAPI 3.1.0 generation, and Settings Status().Tools.
type ToolSpec struct {
	Name        string
	Module      string // core | notes | trendshift | ainews | todo | invest
	Description string
	RestPath    string
	Params      []ParamDef
}

// AllTools returns the complete catalog of 18 read-only BailiDesk tools.
func AllTools() []ToolSpec {
	return []ToolSpec{
		{
			Name:        "bailidesk_overview",
			Module:      "core",
			Description: "Get a cross-module overview of BailiDesk (enabled modules, counts, recent notes, latest AI daily, TODO stats, upcoming countdowns, and invest totals if enabled).",
			RestPath:    "/api/v1/overview",
		},
		{
			Name:        "bailidesk_search",
			Module:      "core",
			Description: "Search across enabled BailiDesk modules (notes, trendshift, favorites, ainews, todos, countdowns, invest). Returns up to 20 matches per kind.",
			RestPath:    "/api/v1/search",
			Params: []ParamDef{
				{Name: "q", Type: "string", Description: "Search keyword.", Required: true},
				{Name: "modules", Type: "string", Description: "Comma-separated module filter (notes,trendshift,favorites,ainews,todos,countdowns,invest)."},
				{Name: "limit", Type: "integer", Description: "Max matches per kind (1-20, default 10).", Default: 10},
			},
		},
		{
			Name:        "bailidesk_notes_list",
			Module:      "notes",
			Description: "List BailiDesk notes summaries ordered by updated time descending.",
			RestPath:    "/api/v1/notes",
			Params: []ParamDef{
				{Name: "q", Type: "string", Description: "Filter by keyword in title or body."},
				{Name: "tag", Type: "string", Description: "Filter by exact note tag."},
				{Name: "includeDeleted", Type: "boolean", Description: "Return soft-deleted trash notes instead of active notes.", Default: false},
				{Name: "limit", Type: "integer", Description: "Max notes to return (1-100, default 20).", Default: 20},
			},
		},
		{
			Name:        "bailidesk_note_get",
			Module:      "notes",
			Description: "Get full Markdown content of one note by ID, including truncation metadata and resolved absolute local asset paths for assets/* references.",
			RestPath:    "/api/v1/notes/{id}",
			Params: []ParamDef{
				{Name: "id", Type: "integer", Description: "Positive note ID.", Required: true},
				{Name: "maxChars", Type: "integer", Description: "Maximum body characters (runes) before truncation (default 20000).", Default: 20000},
			},
		},
		{
			Name:        "bailidesk_notes_tags",
			Module:      "notes",
			Description: "List all note tags with occurrence counts (distinct from GitHub repo tags).",
			RestPath:    "/api/v1/notes/tags",
		},
		{
			Name:        "bailidesk_trends_boards",
			Module:      "trendshift",
			Description: "List available GitHub TrendShift boards and snapshot freshness metadata.",
			RestPath:    "/api/v1/trends/boards",
		},
		{
			Name:        "bailidesk_trends_list",
			Module:      "trendshift",
			Description: "List trending GitHub repositories from a board snapshot with optional keyword, language, repo-tag, and new-entry filters.",
			RestPath:    "/api/v1/trends/items",
			Params: []ParamDef{
				{Name: "source", Type: "string", Description: "Board source ID (empty for default board)."},
				{Name: "date", Type: "string", Description: "Snapshot date YYYY-MM-DD (empty for latest)."},
				{Name: "q", Type: "string", Description: "Keyword matching repo name, description, or Chinese interpretation."},
				{Name: "language", Type: "string", Description: "Filter by programming language (case-insensitive)."},
				{Name: "tag", Type: "string", Description: "Filter by repo tag (substring, case-insensitive)."},
				{Name: "onlyNew", Type: "boolean", Description: "Only return newly listed repositories.", Default: false},
				{Name: "sortBy", Type: "string", Description: "Sort field: rank, repo, stars, stars_gained, score, language, times_listed."},
				{Name: "order", Type: "string", Description: "Sort direction: asc or desc.", Enum: []string{"asc", "desc"}},
				{Name: "limit", Type: "integer", Description: "Max items to return (1-100, default 25).", Default: 25},
			},
		},
		{
			Name:        "bailidesk_trends_repo",
			Module:      "trendshift",
			Description: "Get cross-board detail and Chinese interpretation for one GitHub repository (owner/name).",
			RestPath:    "/api/v1/trends/repo",
			Params: []ParamDef{
				{Name: "repo", Type: "string", Description: "Repository in owner/name format.", Required: true},
			},
		},
		{
			Name:        "bailidesk_favorites_list",
			Module:      "trendshift",
			Description: "List saved GitHub repository Favorites snapshots (distinct from A-share stock watchlist).",
			RestPath:    "/api/v1/favorites",
			Params: []ParamDef{
				{Name: "q", Type: "string", Description: "Keyword matching repo, description, note, language, or tags."},
				{Name: "limit", Type: "integer", Description: "Max favorites to return (1-200, default 50).", Default: 50},
			},
		},
		{
			Name:        "bailidesk_ainews_items",
			Module:      "ainews",
			Description: "List AI news items with mode, category, time window, and keyword filtering.",
			RestPath:    "/api/v1/ainews/items",
			Params: []ParamDef{
				{Name: "mode", Type: "string", Description: "Feed mode: selected or all.", Enum: []string{"selected", "all"}},
				{Name: "category", Type: "string", Description: "Category: ai-models, ai-products, industry, paper, tip, opinion."},
				{Name: "window", Type: "string", Description: "Time window: 24h or 7d.", Enum: []string{"24h", "7d"}},
				{Name: "q", Type: "string", Description: "Search keyword (2-200 chars)."},
				{Name: "lang", Type: "string", Description: "Language: zh or en.", Enum: []string{"zh", "en"}, Default: "zh"},
				{Name: "limit", Type: "integer", Description: "Max items (1-100, default 20).", Default: 20},
				{Name: "cursor", Type: "string", Description: "Pagination cursor from previous response."},
				{Name: "refresh", Type: "boolean", Description: "Force refresh upstream cache.", Default: false},
			},
		},
		{
			Name:        "bailidesk_ainews_daily",
			Module:      "ainews",
			Description: "Get an AI news daily report (date=latest or YYYY-MM-DD), or pass date=list to list recent daily reports.",
			RestPath:    "/api/v1/ainews/daily",
			Params: []ParamDef{
				{Name: "date", Type: "string", Description: "latest, YYYY-MM-DD, or list.", Default: "latest"},
				{Name: "lang", Type: "string", Description: "Language: zh or en.", Enum: []string{"zh", "en"}, Default: "zh"},
				{Name: "refresh", Type: "boolean", Description: "Force refresh upstream cache.", Default: false},
			},
		},
		{
			Name:        "bailidesk_ainews_hot",
			Module:      "ainews",
			Description: "Get trending AI news hot topics, or pass storyId to read a specific story detail.",
			RestPath:    "/api/v1/ainews/hot",
			Params: []ParamDef{
				{Name: "storyId", Type: "string", Description: "Optional public story ID to fetch story details."},
				{Name: "lang", Type: "string", Description: "Language: zh or en.", Enum: []string{"zh", "en"}, Default: "zh"},
				{Name: "refresh", Type: "boolean", Description: "Force refresh upstream cache.", Default: false},
			},
		},
		{
			Name:        "bailidesk_ainews_resets",
			Module:      "ainews",
			Description: "Get AI coding quota reset monitor events and outages (e.g., Codex/Claude/etc.).",
			RestPath:    "/api/v1/ainews/resets",
			Params: []ParamDef{
				{Name: "provider", Type: "string", Description: "Optional provider filter."},
				{Name: "recentOnly", Type: "boolean", Description: "Only return recent reset events.", Default: false},
				{Name: "refresh", Type: "boolean", Description: "Force refresh upstream cache.", Default: false},
			},
		},
		{
			Name:        "bailidesk_todos_list",
			Module:      "todo",
			Description: "List TODO tasks along with aggregated TODO statistics.",
			RestPath:    "/api/v1/todos",
			Params: []ParamDef{
				{Name: "status", Type: "string", Description: "Filter: all, todo, done, running, dropped, frozen, failed."},
				{Name: "q", Type: "string", Description: "Search keyword in title or note."},
				{Name: "limit", Type: "integer", Description: "Max tasks to return (1-200, default 50).", Default: 50},
			},
		},
		{
			Name:        "bailidesk_checkins_list",
			Module:      "todo",
			Description: "List independent check-in goals with streak progress and today's status.",
			RestPath:    "/api/v1/checkins",
			Params: []ParamDef{
				{Name: "includeArchived", Type: "boolean", Description: "Include archived check-in goals.", Default: false},
			},
		},
		{
			Name:        "bailidesk_countdowns_list",
			Module:      "todo",
			Description: "List countdowns, anniversaries, birthdays, and schedules (solar/lunar calculated).",
			RestPath:    "/api/v1/countdowns",
			Params: []ParamDef{
				{Name: "q", Type: "string", Description: "Search keyword in title, note, category, or date label."},
				{Name: "includeArchived", Type: "boolean", Description: "Include archived countdowns.", Default: false},
			},
		},
		{
			Name:        "bailidesk_invest_overview",
			Module:      "invest",
			Description: "Get investment holdings overview, totals, allocations, and latest holding analysis report summaries (sensitive; requires invest module + bridge expose enabled).",
			RestPath:    "/api/v1/invest/overview",
		},
		{
			Name:        "bailidesk_stock_research",
			Module:      "invest",
			Description: "Get A-share stock watchlist, AI stock research records with follow-ups, and policy digests (sensitive; requires invest module + bridge expose enabled).",
			RestPath:    "/api/v1/stock/research",
			Params: []ParamDef{
				{Name: "code", Type: "string", Description: "Optional stock code filter."},
				{Name: "limit", Type: "integer", Description: "Max AI analyses and policy digests (1-100, default 20).", Default: 20},
			},
		},
	}
}

// EnabledToolSummaries returns ToolSummary items visible under eff.
func EnabledToolSummaries(eff ExposeConfig) []ToolSummary {
	all := AllTools()
	out := make([]ToolSummary, 0, len(all))
	for _, t := range all {
		if eff.ModuleEnabled(t.Module) {
			out = append(out, ToolSummary{
				Name:        t.Name,
				Module:      t.Module,
				Description: t.Description,
				RestPath:    t.RestPath,
			})
		}
	}
	return out
}

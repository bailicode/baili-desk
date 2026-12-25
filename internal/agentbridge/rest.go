package agentbridge

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "GET only")
		return
	}
	st := s.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              st.Running,
		"app":             "BailiDesk",
		"version":         s.appVersion,
		"port":            st.BoundPort,
		"readOnly":        true,
		"authRequired":    st.Config.AuthEnabled,
		"effectiveExpose": st.EffectiveExpose,
		"toolCount":       len(st.Tools),
	})
}

func (s *Server) handleWellKnown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "GET only")
		return
	}
	st := s.Status()
	writeJSON(w, http.StatusOK, map[string]any{
		"schemaVersion":   RuntimeSchemaVersion,
		"app":             "BailiDesk",
		"version":         s.appVersion,
		"readOnly":        true,
		"authRequired":    st.Config.AuthEnabled,
		"baseUrl":         st.BaseURL,
		"mcpUrl":          st.MCPURL,
		"docsUrl":         st.DocsURL,
		"openApiUrl":      st.OpenAPIURL,
		"effectiveExpose": st.EffectiveExpose,
		"protocol": map[string]any{
			"mcp":        mcpProtocolLatest,
			"compatible": []string{mcpProtocolCompat},
		},
		"tools": st.Tools,
	})
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "GET only")
		return
	}
	st := s.Status()
	writeJSON(w, http.StatusOK, buildOpenAPISpec(s.appVersion, st.BaseURL, st.EffectiveExpose))
}

func (s *Server) handleDocs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "GET only")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(offlineDocsHTML))
}

func (s *Server) handleREST(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "BailiDesk Agent Bridge is strictly read-only (GET only)")
		return
	}

	q := r.URL.Query()
	ctx := r.Context()
	path := r.URL.Path

	var (
		data any
		err  error
	)

	switch {
	case path == "/api/v1/overview":
		data, err = s.facade.Overview(ctx)

	case path == "/api/v1/search":
		data, err = s.facade.Search(ctx, SearchParams{
			Query:   q.Get("q"),
			Modules: splitCSV(q.Get("modules")),
			Limit:   queryInt(q.Get("limit"), 10),
		})

	case path == "/api/v1/notes":
		data, err = s.facade.ListNotes(ListNotesParams{
			Query:          q.Get("q"),
			Tag:            q.Get("tag"),
			IncludeDeleted: queryBool(q.Get("includeDeleted")),
			Limit:          queryInt(q.Get("limit"), 20),
		})

	case path == "/api/v1/notes/tags":
		data, err = s.facade.ListNoteTags()

	case strings.HasPrefix(path, "/api/v1/notes/"):
		idStr := strings.TrimPrefix(path, "/api/v1/notes/")
		id, parseErr := strconv.ParseInt(idStr, 10, 64)
		if parseErr != nil || id <= 0 {
			writeJSONError(w, http.StatusBadRequest, "BAD_REQUEST", "Invalid note ID")
			return
		}
		data, err = s.facade.GetNote(id, queryInt(q.Get("maxChars"), 20000))

	case path == "/api/v1/trends/boards":
		data, err = s.facade.TrendBoards()

	case path == "/api/v1/trends/items":
		data, err = s.facade.TrendItems(TrendItemsParams{
			Source:   q.Get("source"),
			Date:     q.Get("date"),
			Keyword:  q.Get("q"),
			Language: q.Get("language"),
			Tag:      q.Get("tag"),
			OnlyNew:  queryBool(q.Get("onlyNew")),
			SortBy:   q.Get("sortBy"),
			Order:    q.Get("order"),
			Limit:    queryInt(q.Get("limit"), 25),
		})

	case path == "/api/v1/trends/repo":
		data, err = s.facade.TrendRepo(q.Get("repo"))

	case path == "/api/v1/favorites":
		data, err = s.facade.ListFavorites(ListFavoritesParams{
			Query: q.Get("q"),
			Limit: queryInt(q.Get("limit"), 50),
		})

	case path == "/api/v1/ainews/items":
		data, err = s.facade.AINewsItems(ctx, AINewsItemsParams{
			Mode:         q.Get("mode"),
			Category:     q.Get("category"),
			Window:       q.Get("window"),
			Query:        q.Get("q"),
			Lang:         q.Get("lang"),
			Limit:        queryInt(q.Get("limit"), 20),
			Cursor:       q.Get("cursor"),
			ForceRefresh: queryBool(q.Get("refresh")),
		})

	case path == "/api/v1/ainews/daily":
		data, err = s.facade.AINewsDaily(ctx, q.Get("date"), q.Get("lang"), queryBool(q.Get("refresh")))

	case path == "/api/v1/ainews/hot":
		data, err = s.facade.AINewsHot(ctx, q.Get("storyId"), q.Get("lang"), queryBool(q.Get("refresh")))

	case path == "/api/v1/ainews/resets":
		data, err = s.facade.AINewsResets(ctx, q.Get("provider"), queryBool(q.Get("recentOnly")), queryBool(q.Get("refresh")))

	case path == "/api/v1/todos":
		data, err = s.facade.ListTodos(ListTodosParams{
			Status: q.Get("status"),
			Query:  q.Get("q"),
			Limit:  queryInt(q.Get("limit"), 50),
		})

	case path == "/api/v1/checkins":
		data, err = s.facade.ListCheckins(queryBool(q.Get("includeArchived")))

	case path == "/api/v1/countdowns":
		data, err = s.facade.ListCountdowns(q.Get("q"), queryBool(q.Get("includeArchived")))

	case path == "/api/v1/invest/overview":
		data, err = s.facade.InvestOverview()

	case path == "/api/v1/stock/research":
		data, err = s.facade.StockResearch(q.Get("code"), queryInt(q.Get("limit"), 20))

	default:
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "Unknown API route: "+path)
		return
	}

	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func writeDomainError(w http.ResponseWriter, err error) {
	var modErr *ModuleDisabledError
	if errors.As(err, &modErr) {
		writeJSONError(w, http.StatusForbidden, "MODULE_DISABLED", modErr.Error())
		return
	}
	var badErr *BadRequestError
	if errors.As(err, &badErr) {
		writeJSONError(w, http.StatusBadRequest, "BAD_REQUEST", badErr.Message)
		return
	}
	var nfErr *NotFoundError
	if errors.As(err, &nfErr) {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", nfErr.Message)
		return
	}
	writeJSONError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
}

func queryInt(raw string, def int) int {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return v
}

func queryBool(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	return s == "true" || s == "1" || s == "yes"
}

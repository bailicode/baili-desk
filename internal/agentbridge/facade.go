package agentbridge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bailicode/baili-desk/internal/ainews"
	"github.com/bailicode/baili-desk/internal/checkin"
	"github.com/bailicode/baili-desk/internal/countdown"
	"github.com/bailicode/baili-desk/internal/favorites"
	"github.com/bailicode/baili-desk/internal/investledger"
	"github.com/bailicode/baili-desk/internal/note"
	"github.com/bailicode/baili-desk/internal/stockmarket"
	"github.com/bailicode/baili-desk/internal/todo"
	"github.com/bailicode/baili-desk/internal/trendshift"
)

// Typed domain errors mapped cleanly by REST and MCP handlers.
type ModuleDisabledError struct {
	Module string
}

func (e *ModuleDisabledError) Error() string {
	return fmt.Sprintf("MODULE_DISABLED: module %q is disabled by app or Agent Bridge settings", e.Module)
}

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

type BadRequestError struct {
	Message string
}

func (e *BadRequestError) Error() string {
	return e.Message
}

// Services holds optional references to BailiDesk's domain services.
// Any field may be nil (e.g., when a module is disabled per ADR-0009 or in unit tests).
// The facade intentionally holds NO *store.Store reference and never reads the secrets table.
type Services struct {
	Notes      *note.Service
	TrendShift *trendshift.Service
	Favorites  *favorites.Service
	AINews     *ainews.Service
	Todo       *todo.Service
	Checkin    *checkin.Service
	Countdown  *countdown.Service
	Invest     *investledger.Service
	Stock      *stockmarket.Service
}

// Facade enforces ADR-0009 + bridge exposure gating and exposes 18 strictly read-only queries.
type Facade struct {
	mu      sync.RWMutex
	svcs    Services
	appMods ExposeConfig
	expose  ExposeConfig
}

// NewFacade creates a read-only facade over existing domain services.
func NewFacade(svcs Services, appMods, expose ExposeConfig) *Facade {
	return &Facade{
		svcs:    svcs,
		appMods: appMods,
		expose:  expose,
	}
}

// SetPermissions atomically updates the effective exposure mask.
func (f *Facade) SetPermissions(appMods, expose ExposeConfig) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appMods = appMods
	f.expose = expose
}

// Effective returns appModules AND bridgeExpose.
func (f *Facade) Effective() ExposeConfig {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return EffectiveExpose(f.appMods, f.expose)
}

func (f *Facade) requireModule(mod string) error {
	if !f.Effective().ModuleEnabled(mod) {
		return &ModuleDisabledError{Module: mod}
	}
	return nil
}

func clampLimit(val, def, max int) int {
	if val <= 0 {
		return def
	}
	if val > max {
		return max
	}
	return val
}

var noteAssetRefRe = regexp.MustCompile(`assets/[0-9a-fA-F]+\.[a-zA-Z0-9]+`)

// ---------------------------------------------------------------------------
// 1. Overview
// ---------------------------------------------------------------------------

// OverviewResult summarizes what BailiDesk currently has across enabled modules.
type OverviewResult struct {
	Source          string         `json:"source"`
	GeneratedAt     string         `json:"generatedAt"`
	EffectiveExpose ExposeConfig   `json:"effectiveExpose"`
	Modules         map[string]any `json:"modules"`
}

func (f *Facade) Overview(ctx context.Context) (*OverviewResult, error) {
	eff := f.Effective()
	mods := map[string]any{}

	if eff.Notes && f.svcs.Notes != nil {
		notes, err := f.svcs.Notes.List(note.ListOptions{})
		if err == nil {
			recent := make([]note.Summary, 0, min(5, len(notes)))
			for i := 0; i < len(notes) && i < 5; i++ {
				recent = append(recent, notes[i])
			}
			mods["notes"] = map[string]any{
				"total":  len(notes),
				"recent": recent,
			}
		} else {
			mods["notes"] = map[string]any{"error": err.Error()}
		}
	} else {
		mods["notes"] = map[string]any{"enabled": eff.Notes, "available": f.svcs.Notes != nil}
	}

	if eff.TrendShift {
		info := map[string]any{"enabled": true}
		if f.svcs.TrendShift != nil {
			meta := f.svcs.TrendShift.Meta()
			info["latestDate"] = meta.LatestDate
			info["totalRepos"] = meta.TotalRepos
			info["boardCount"] = len(meta.Boards)
			info["isStale"] = meta.IsStale
			info["empty"] = meta.Empty
		}
		if f.svcs.Favorites != nil {
			if favs, err := f.svcs.Favorites.List(); err == nil {
				info["favoritesCount"] = len(favs)
			}
		}
		mods["trendshift"] = info
	} else {
		mods["trendshift"] = map[string]any{"enabled": false}
	}

	if eff.AINews && f.svcs.AINews != nil {
		info := map[string]any{"enabled": true}
		if dailies, err := f.svcs.AINews.ListDailies(ctx, 1, "zh", false); err == nil && dailies != nil && len(dailies.Items) > 0 {
			info["latestDaily"] = dailies.Items[0]
		}
		mods["ainews"] = info
	} else {
		mods["ainews"] = map[string]any{"enabled": eff.AINews, "available": f.svcs.AINews != nil}
	}

	if eff.Todo {
		info := map[string]any{"enabled": true}
		if f.svcs.Todo != nil {
			if stats, err := f.svcs.Todo.Stats(); err == nil {
				info["todoStats"] = map[string]any{
					"total":             stats.Total,
					"done":              stats.Done,
					"unfinished":        stats.Unfinished,
					"running":           stats.Running,
					"overdueUnfinished": stats.OverdueUnfinished,
					"currentStreak":     stats.CurrentStreak,
				}
			}
		}
		if f.svcs.Checkin != nil {
			if goals, err := f.svcs.Checkin.List(false); err == nil {
				checkedToday := 0
				for _, g := range goals {
					if g.CheckedToday {
						checkedToday++
					}
				}
				info["checkins"] = map[string]any{
					"activeGoals":  len(goals),
					"checkedToday": checkedToday,
				}
			}
		}
		if f.svcs.Countdown != nil {
			if list, err := f.svcs.Countdown.DashboardList(); err == nil {
				info["upcomingCountdowns"] = len(list)
			}
		}
		mods["todo"] = info
	} else {
		mods["todo"] = map[string]any{"enabled": false}
	}

	if eff.Invest {
		info := map[string]any{"enabled": true}
		if f.svcs.Invest != nil {
			if ov, err := f.svcs.Invest.Overview(); err == nil {
				info["holdingCount"] = len(ov.Holdings)
				info["totals"] = ov.Totals
			}
			if wl, err := f.svcs.Invest.StockWatchlist(); err == nil {
				info["watchlistCount"] = len(wl)
			}
		}
		mods["invest"] = info
	} else {
		mods["invest"] = map[string]any{"enabled": false}
	}

	return &OverviewResult{
		Source:          "local_api",
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		EffectiveExpose: eff,
		Modules:         mods,
	}, nil
}

// ---------------------------------------------------------------------------
// 2. Search
// ---------------------------------------------------------------------------

// SearchParams configures cross-module read-only search.
type SearchParams struct {
	Query   string
	Modules []string
	Limit   int
}

// SearchResult aggregates matches grouped by domain kind (max 20 per kind).
type SearchResult struct {
	Source  string         `json:"source"`
	Query   string         `json:"query"`
	Limit   int            `json:"limitPerKind"`
	Results map[string]any `json:"results"`
}

func (f *Facade) Search(ctx context.Context, p SearchParams) (*SearchResult, error) {
	q := strings.TrimSpace(p.Query)
	if q == "" {
		return nil, &BadRequestError{Message: "query parameter q is required"}
	}
	limit := clampLimit(p.Limit, 10, 20)
	eff := f.Effective()

	want := map[string]bool{}
	if len(p.Modules) == 0 {
		want["notes"] = eff.Notes
		want["trendshift"] = eff.TrendShift
		want["favorites"] = eff.TrendShift
		want["ainews"] = eff.AINews
		want["todos"] = eff.Todo
		want["countdowns"] = eff.Todo
		want["invest"] = eff.Invest
	} else {
		for _, m := range p.Modules {
			m = strings.ToLower(strings.TrimSpace(m))
			switch m {
			case "notes", "note":
				want["notes"] = eff.Notes
			case "trendshift", "trends":
				want["trendshift"] = eff.TrendShift
			case "favorites", "favorite":
				want["favorites"] = eff.TrendShift
			case "ainews":
				want["ainews"] = eff.AINews
			case "todo", "todos":
				want["todos"] = eff.Todo
			case "countdown", "countdowns":
				want["countdowns"] = eff.Todo
			case "invest", "stock":
				want["invest"] = eff.Invest
			}
		}
	}

	ql := strings.ToLower(q)
	results := map[string]any{}

	if want["notes"] && f.svcs.Notes != nil {
		if items, err := f.svcs.Notes.List(note.ListOptions{Query: q}); err == nil {
			if len(items) > limit {
				items = items[:limit]
			}
			results["notes"] = items
		}
	}
	if want["trendshift"] && f.svcs.TrendShift != nil {
		meta := f.svcs.TrendShift.Meta()
		seen := map[string]bool{}
		matched := make([]trendshift.Item, 0, limit)
		for _, b := range meta.Boards {
			if len(matched) >= limit {
				break
			}
			res, err := f.svcs.TrendShift.List(trendshift.ListOptions{Source: b.Source, Keyword: q})
			if err != nil || res == nil {
				continue
			}
			for _, it := range res.Items {
				if seen[it.Repo] {
					continue
				}
				seen[it.Repo] = true
				matched = append(matched, it)
				if len(matched) >= limit {
					break
				}
			}
		}
		results["trendshift"] = matched
	}
	if want["favorites"] && f.svcs.Favorites != nil {
		if favs, err := f.svcs.Favorites.List(); err == nil {
			matched := make([]favorites.Favorite, 0, limit)
			for _, fav := range favs {
				if matchAnyLower(ql, fav.Repo, fav.Description, fav.DescriptionZh, fav.ProblemSolvedZh, fav.Note, fav.Language) ||
					matchAnySlice(ql, fav.Tags) {
					matched = append(matched, fav)
					if len(matched) >= limit {
						break
					}
				}
			}
			results["favorites"] = matched
		}
	}
	if want["ainews"] && f.svcs.AINews != nil {
		if len([]rune(q)) >= 2 {
			if res, err := f.svcs.AINews.ListItems(ctx, ainews.ListItemsOptions{
				Query: q,
				Limit: limit,
				Lang:  "zh",
			}); err == nil && res != nil {
				results["ainews"] = res.Items
			}
		}
	}
	if want["todos"] && f.svcs.Todo != nil {
		if tasks, err := f.svcs.Todo.List(todo.ListOptions{Search: q}); err == nil {
			if len(tasks) > limit {
				tasks = tasks[:limit]
			}
			results["todos"] = tasks
		}
	}
	if want["countdowns"] && f.svcs.Countdown != nil {
		if cds, err := f.svcs.Countdown.Search(q, limit); err == nil {
			results["countdowns"] = cds
		}
	}
	if want["invest"] && f.svcs.Invest != nil {
		if ov, err := f.svcs.Invest.Overview(); err == nil {
			matched := make([]investledger.Summary, 0, limit)
			for _, h := range ov.Holdings {
				if matchAnyLower(ql, h.Code, h.Name, h.Platform, h.AssetTypeLabel, h.Note) {
					matched = append(matched, h)
					if len(matched) >= limit {
						break
					}
				}
			}
			results["invest"] = matched
		}
	}

	return &SearchResult{
		Source:  "local_api",
		Query:   q,
		Limit:   limit,
		Results: results,
	}, nil
}

// ---------------------------------------------------------------------------
// 3-5. Notes
// ---------------------------------------------------------------------------

type ListNotesParams struct {
	Query          string
	Tag            string
	IncludeDeleted bool
	Limit          int
}

type NotesListResult struct {
	Source string         `json:"source"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Items  []note.Summary `json:"items"`
}

func (f *Facade) ListNotes(p ListNotesParams) (*NotesListResult, error) {
	if err := f.requireModule("notes"); err != nil {
		return nil, err
	}
	if f.svcs.Notes == nil {
		return &NotesListResult{Source: "local_api", Limit: clampLimit(p.Limit, 20, 100), Items: []note.Summary{}}, nil
	}
	limit := clampLimit(p.Limit, 20, 100)
	items, err := f.svcs.Notes.List(note.ListOptions{
		Query:          p.Query,
		Tag:            p.Tag,
		IncludeDeleted: p.IncludeDeleted,
	})
	if err != nil {
		return nil, err
	}
	total := len(items)
	if len(items) > limit {
		items = items[:limit]
	}
	return &NotesListResult{
		Source: "local_api",
		Total:  total,
		Limit:  limit,
		Items:  items,
	}, nil
}

type NoteAsset struct {
	Ref    string `json:"ref"`
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
}

type NoteDetailResult struct {
	Source     string      `json:"source"`
	ID         int64       `json:"id"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	Tags       []string    `json:"tags"`
	CreatedAt  int64       `json:"createdAt"`
	UpdatedAt  int64       `json:"updatedAt"`
	DeletedAt  int64       `json:"deletedAt"`
	TotalChars int         `json:"totalChars"`
	Truncated  bool        `json:"truncated"`
	Assets     []NoteAsset `json:"assets"`
}

func (f *Facade) GetNote(id int64, maxChars int) (*NoteDetailResult, error) {
	if err := f.requireModule("notes"); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, &BadRequestError{Message: "valid positive note id is required"}
	}
	if f.svcs.Notes == nil {
		return nil, &NotFoundError{Message: "notes service unavailable"}
	}
	n, err := f.svcs.Notes.Get(id)
	if err != nil {
		if errors.Is(err, note.ErrNotFound) {
			return nil, &NotFoundError{Message: err.Error()}
		}
		return nil, err
	}
	if maxChars <= 0 {
		maxChars = 20000
	}
	if maxChars > 200000 {
		maxChars = 200000
	}
	assets := resolveNoteAssets(n.Body, f.svcs.Notes.AssetsDir())
	totalChars := utf8.RuneCountInString(n.Body)
	body := n.Body
	truncated := false
	if totalChars > maxChars {
		runes := []rune(body)
		body = string(runes[:maxChars])
		truncated = true
	}
	return &NoteDetailResult{
		Source:     "local_api",
		ID:         n.ID,
		Title:      n.Title,
		Body:       body,
		Tags:       n.Tags,
		CreatedAt:  n.CreatedAt,
		UpdatedAt:  n.UpdatedAt,
		DeletedAt:  n.DeletedAt,
		TotalChars: totalChars,
		Truncated:  truncated,
		Assets:     assets,
	}, nil
}

func resolveNoteAssets(body, assetsDir string) []NoteAsset {
	if assetsDir == "" || body == "" {
		return []NoteAsset{}
	}
	cleanBase, err := filepath.Abs(assetsDir)
	if err != nil {
		return []NoteAsset{}
	}
	matches := noteAssetRefRe.FindAllString(body, -1)
	seen := map[string]bool{}
	out := make([]NoteAsset, 0, len(matches))
	for _, ref := range matches {
		if seen[ref] {
			continue
		}
		seen[ref] = true
		name := strings.TrimPrefix(ref, note.AssetRefPrefix)
		full := filepath.Join(cleanBase, name)
		absFull, err := filepath.Abs(full)
		if err != nil || !strings.HasPrefix(absFull, cleanBase+string(filepath.Separator)) {
			continue
		}
		_, statErr := os.Stat(absFull)
		out = append(out, NoteAsset{
			Ref:    ref,
			Path:   absFull,
			Exists: statErr == nil,
		})
	}
	return out
}

type NoteTagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type NoteTagsResult struct {
	Source string         `json:"source"`
	Tags   []NoteTagCount `json:"tags"`
}

func (f *Facade) ListNoteTags() (*NoteTagsResult, error) {
	if err := f.requireModule("notes"); err != nil {
		return nil, err
	}
	if f.svcs.Notes == nil {
		return &NoteTagsResult{Source: "local_api", Tags: []NoteTagCount{}}, nil
	}
	items, err := f.svcs.Notes.List(note.ListOptions{})
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, it := range items {
		for _, t := range it.Tags {
			t = strings.TrimSpace(t)
			if t != "" {
				counts[t]++
			}
		}
	}
	out := make([]NoteTagCount, 0, len(counts))
	for t, c := range counts {
		out = append(out, NoteTagCount{Tag: t, Count: c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Tag < out[j].Tag
	})
	return &NoteTagsResult{Source: "local_api", Tags: out}, nil
}

// ---------------------------------------------------------------------------
// 6-9. TrendShift & Favorites
// ---------------------------------------------------------------------------

func (f *Facade) TrendBoards() (map[string]any, error) {
	if err := f.requireModule("trendshift"); err != nil {
		return nil, err
	}
	if f.svcs.TrendShift == nil {
		return map[string]any{
			"source": "local_api",
			"boards": []trendshift.BoardBrief{},
			"empty":  true,
		}, nil
	}
	meta := f.svcs.TrendShift.Meta()
	return map[string]any{
		"source":       "local_api",
		"latestDate":   meta.LatestDate,
		"oldestDate":   meta.OldestDate,
		"snapshotDays": meta.SnapshotDays,
		"isStale":      meta.IsStale,
		"totalRepos":   meta.TotalRepos,
		"empty":        meta.Empty,
		"boards":       meta.Boards,
	}, nil
}

type TrendItemsParams struct {
	Source   string
	Date     string
	Keyword  string
	Language string
	Tag      string
	OnlyNew  bool
	SortBy   string
	Order    string
	Limit    int
}

func (f *Facade) TrendItems(p TrendItemsParams) (map[string]any, error) {
	if err := f.requireModule("trendshift"); err != nil {
		return nil, err
	}
	limit := clampLimit(p.Limit, 25, 100)
	if f.svcs.TrendShift == nil {
		return map[string]any{
			"source": "local_api",
			"total":  0,
			"limit":  limit,
			"items":  []trendshift.Item{},
		}, nil
	}
	res, err := f.svcs.TrendShift.List(trendshift.ListOptions{
		Source:  p.Source,
		Date:    p.Date,
		Keyword: p.Keyword,
		SortBy:  p.SortBy,
		Order:   p.Order,
		OnlyNew: p.OnlyNew,
	})
	if err != nil {
		return nil, err
	}
	langFilter := strings.ToLower(strings.TrimSpace(p.Language))
	tagFilter := strings.ToLower(strings.TrimSpace(p.Tag))
	filtered := make([]trendshift.Item, 0, len(res.Items))
	for _, it := range res.Items {
		if langFilter != "" && strings.ToLower(it.Language) != langFilter {
			continue
		}
		if tagFilter != "" && !matchAnySlice(tagFilter, it.Tags) {
			continue
		}
		filtered = append(filtered, it)
	}
	total := len(filtered)
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return map[string]any{
		"source":       "local_api",
		"board":        res.Source,
		"label":        res.Label,
		"date":         res.Date,
		"latestDate":   res.LatestDate,
		"isHistorical": res.IsHistorical,
		"newCount":     res.NewCount,
		"total":        total,
		"limit":        limit,
		"items":        filtered,
	}, nil
}

func (f *Facade) TrendRepo(repo string) (map[string]any, error) {
	if err := f.requireModule("trendshift"); err != nil {
		return nil, err
	}
	repo = strings.TrimSpace(repo)
	if repo == "" || !strings.Contains(repo, "/") {
		return nil, &BadRequestError{Message: "repo must be in owner/name format"}
	}
	if f.svcs.TrendShift == nil {
		return nil, &NotFoundError{Message: "trendshift service unavailable"}
	}
	det, err := f.svcs.TrendShift.Detail(repo)
	if err != nil {
		return nil, &NotFoundError{Message: err.Error()}
	}
	return map[string]any{
		"source": "local_api",
		"repo":   det,
	}, nil
}

type ListFavoritesParams struct {
	Query string
	Limit int
}

func (f *Facade) ListFavorites(p ListFavoritesParams) (map[string]any, error) {
	if err := f.requireModule("trendshift"); err != nil {
		return nil, err
	}
	limit := clampLimit(p.Limit, 50, 200)
	if f.svcs.Favorites == nil {
		return map[string]any{
			"source": "local_api",
			"total":  0,
			"limit":  limit,
			"items":  []favorites.Favorite{},
		}, nil
	}
	favs, err := f.svcs.Favorites.List()
	if err != nil {
		return nil, err
	}
	ql := strings.ToLower(strings.TrimSpace(p.Query))
	filtered := make([]favorites.Favorite, 0, len(favs))
	for _, fav := range favs {
		if ql != "" && !matchAnyLower(ql, fav.Repo, fav.Description, fav.DescriptionZh, fav.ProblemSolvedZh, fav.Note, fav.Language) &&
			!matchAnySlice(ql, fav.Tags) {
			continue
		}
		filtered = append(filtered, fav)
	}
	total := len(filtered)
	if len(filtered) > limit {
		filtered = filtered[:limit]
	}
	return map[string]any{
		"source": "local_api",
		"total":  total,
		"limit":  limit,
		"items":  filtered,
	}, nil
}

// ---------------------------------------------------------------------------
// 10-13. AI News
// ---------------------------------------------------------------------------

type AINewsItemsParams struct {
	Mode         string
	Category     string
	Window       string
	By           string
	Query        string
	Limit        int
	Cursor       string
	Lang         string
	ForceRefresh bool
}

func (f *Facade) AINewsItems(ctx context.Context, p AINewsItemsParams) (map[string]any, error) {
	if err := f.requireModule("ainews"); err != nil {
		return nil, err
	}
	if f.svcs.AINews == nil {
		return map[string]any{"source": "local_api", "items": []ainews.Item{}, "available": false}, nil
	}
	limit := clampLimit(p.Limit, 20, 100)
	lang := p.Lang
	if lang == "" {
		lang = "zh"
	}
	res, err := f.svcs.AINews.ListItems(ctx, ainews.ListItemsOptions{
		Mode:         p.Mode,
		Category:     p.Category,
		Window:       p.Window,
		By:           p.By,
		Query:        p.Query,
		Limit:        limit,
		Cursor:       p.Cursor,
		Lang:         lang,
		ForceRefresh: p.ForceRefresh,
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"source": "local_api",
		"data":   res,
	}, nil
}

func (f *Facade) AINewsDaily(ctx context.Context, date, lang string, forceRefresh bool) (map[string]any, error) {
	if err := f.requireModule("ainews"); err != nil {
		return nil, err
	}
	if f.svcs.AINews == nil {
		return map[string]any{"source": "local_api", "available": false}, nil
	}
	if lang == "" {
		lang = "zh"
	}
	date = strings.TrimSpace(date)
	if strings.EqualFold(date, "list") {
		res, err := f.svcs.AINews.ListDailies(ctx, 14, lang, forceRefresh)
		if err != nil {
			return nil, err
		}
		return map[string]any{"source": "local_api", "mode": "list", "data": res}, nil
	}
	if date == "" {
		date = "latest"
	}
	res, err := f.svcs.AINews.GetDaily(ctx, date, lang, forceRefresh)
	if err != nil {
		return nil, err
	}
	return map[string]any{"source": "local_api", "mode": "daily", "data": res}, nil
}

func (f *Facade) AINewsHot(ctx context.Context, storyID, lang string, forceRefresh bool) (map[string]any, error) {
	if err := f.requireModule("ainews"); err != nil {
		return nil, err
	}
	if f.svcs.AINews == nil {
		return map[string]any{"source": "local_api", "available": false}, nil
	}
	if lang == "" {
		lang = "zh"
	}
	storyID = strings.TrimSpace(storyID)
	if storyID != "" {
		res, err := f.svcs.AINews.GetStory(ctx, storyID, lang, forceRefresh)
		if err != nil {
			return nil, err
		}
		return map[string]any{"source": "local_api", "mode": "story", "data": res}, nil
	}
	res, err := f.svcs.AINews.HotTopics(ctx, lang, forceRefresh)
	if err != nil {
		return nil, err
	}
	return map[string]any{"source": "local_api", "mode": "hot", "data": res}, nil
}

func (f *Facade) AINewsResets(ctx context.Context, provider string, recentOnly, forceRefresh bool) (map[string]any, error) {
	if err := f.requireModule("ainews"); err != nil {
		return nil, err
	}
	if f.svcs.AINews == nil {
		return map[string]any{"source": "local_api", "available": false}, nil
	}
	res, err := f.svcs.AINews.GetResets(ctx, provider, recentOnly, forceRefresh)
	if err != nil {
		return nil, err
	}
	return map[string]any{"source": "local_api", "data": res}, nil
}

// ---------------------------------------------------------------------------
// 14-16. TODO, Checkins, Countdowns
// ---------------------------------------------------------------------------

type ListTodosParams struct {
	Status string
	Query  string
	Limit  int
}

func (f *Facade) ListTodos(p ListTodosParams) (map[string]any, error) {
	if err := f.requireModule("todo"); err != nil {
		return nil, err
	}
	limit := clampLimit(p.Limit, 50, 200)
	if f.svcs.Todo == nil {
		return map[string]any{
			"source": "local_api",
			"total":  0,
			"limit":  limit,
			"items":  []todo.Task{},
		}, nil
	}
	opt := todo.ListOptions{Search: strings.TrimSpace(p.Query)}
	status := strings.ToLower(strings.TrimSpace(p.Status))
	switch status {
	case "todo", "unfinished", "open", "active":
		opt.UndoneOnly = true
	case "done", "completed":
		opt.DoneOnly = true
	case "running":
		opt.RunningOnly = true
	}
	tasks, err := f.svcs.Todo.List(opt)
	if err != nil {
		return nil, err
	}
	if status == "dropped" || status == "frozen" || status == "failed" {
		filtered := make([]todo.Task, 0, len(tasks))
		for _, t := range tasks {
			if strings.ToLower(t.Status) == status {
				filtered = append(filtered, t)
			}
		}
		tasks = filtered
	}
	total := len(tasks)
	if len(tasks) > limit {
		tasks = tasks[:limit]
	}
	stats, _ := f.svcs.Todo.Stats()
	return map[string]any{
		"source": "local_api",
		"total":  total,
		"limit":  limit,
		"items":  tasks,
		"stats":  stats,
	}, nil
}

func (f *Facade) ListCheckins(includeArchived bool) (map[string]any, error) {
	if err := f.requireModule("todo"); err != nil {
		return nil, err
	}
	if f.svcs.Checkin == nil {
		return map[string]any{
			"source": "local_api",
			"total":  0,
			"items":  []checkin.GoalDetail{},
		}, nil
	}
	items, err := f.svcs.Checkin.List(includeArchived)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"source": "local_api",
		"total":  len(items),
		"items":  items,
	}, nil
}

func (f *Facade) ListCountdowns(query string, includeArchived bool) (map[string]any, error) {
	if err := f.requireModule("todo"); err != nil {
		return nil, err
	}
	if f.svcs.Countdown == nil {
		return map[string]any{
			"source": "local_api",
			"total":  0,
			"items":  []countdown.Detail{},
		}, nil
	}
	items, err := f.svcs.Countdown.List(includeArchived)
	if err != nil {
		return nil, err
	}
	ql := strings.ToLower(strings.TrimSpace(query))
	if ql != "" {
		filtered := make([]countdown.Detail, 0, len(items))
		for _, it := range items {
			if matchAnyLower(ql, it.Title, it.Note, string(it.Category), it.NextSolarDate, it.NextLunarLabel) {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	return map[string]any{
		"source": "local_api",
		"total":  len(items),
		"items":  items,
	}, nil
}

// ---------------------------------------------------------------------------
// 17-18. Invest & Stock Research (sensitive, default OFF)
// ---------------------------------------------------------------------------

type HoldingReportSummary struct {
	ID        int64  `json:"id"`
	HoldingID int64  `json:"holdingId"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"`
	CreatedAt int64  `json:"createdAt"`
}

func (f *Facade) InvestOverview() (map[string]any, error) {
	if err := f.requireModule("invest"); err != nil {
		return nil, err
	}
	if f.svcs.Invest == nil {
		return map[string]any{
			"source":    "local_api",
			"available": false,
			"holdings":  []investledger.Summary{},
			"reports":   []HoldingReportSummary{},
		}, nil
	}
	ov, err := f.svcs.Invest.Overview()
	if err != nil {
		return nil, err
	}
	reports := make([]HoldingReportSummary, 0)
	for _, h := range ov.Holdings {
		reps, err := f.svcs.Invest.Reports(h.ID)
		if err != nil {
			continue
		}
		for i, rep := range reps {
			if i >= 2 {
				break
			}
			reports = append(reports, HoldingReportSummary{
				ID:        rep.ID,
				HoldingID: rep.HoldingID,
				Kind:      rep.Kind,
				Title:     rep.Title,
				Excerpt:   truncateRunes(rep.Content, 300),
				CreatedAt: rep.CreatedAt,
			})
		}
	}
	return map[string]any{
		"source":     "local_api",
		"overview":   ov,
		"reports":    reports,
		"reportNote": "Holding analysis reports (distinct from stock AI research records).",
	}, nil
}

func (f *Facade) StockResearch(code string, limit int) (map[string]any, error) {
	if err := f.requireModule("invest"); err != nil {
		return nil, err
	}
	limit = clampLimit(limit, 20, 100)
	code = strings.TrimSpace(code)

	var watchlist []string
	if f.svcs.Invest != nil {
		if wl, err := f.svcs.Invest.StockWatchlist(); err == nil {
			watchlist = wl
		}
	}
	if watchlist == nil {
		watchlist = []string{}
	}

	analyses := make([]stockmarket.StockAIAnalysisDetail, 0)
	digests := make([]stockmarket.PolicyDigest, 0)
	if f.svcs.Stock != nil {
		list, err := f.svcs.Stock.ListAIAnalyses(code, limit)
		if err == nil {
			for _, a := range list {
				if det, err := f.svcs.Stock.GetAIAnalysis(a.ID); err == nil {
					analyses = append(analyses, det)
				} else {
					analyses = append(analyses, stockmarket.StockAIAnalysisDetail{
						Analysis:  a,
						Followups: []stockmarket.StockAIFollowup{},
					})
				}
			}
		}
		if ds, err := f.svcs.Stock.ListPolicyDigests(limit); err == nil && ds != nil {
			digests = ds
		}
	}

	return map[string]any{
		"source":        "local_api",
		"code":          code,
		"watchlist":     watchlist,
		"aiAnalyses":    analyses,
		"policyDigests": digests,
		"glossaryNote":  "Watchlist is A-share stock codes (distinct from GitHub Favorites); AI analyses are stock research records (distinct from holding reports).",
	}, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func matchAnyLower(ql string, fields ...string) bool {
	for _, s := range fields {
		if s != "" && strings.Contains(strings.ToLower(s), ql) {
			return true
		}
	}
	return false
}

func matchAnySlice(ql string, items []string) bool {
	for _, s := range items {
		if s != "" && strings.Contains(strings.ToLower(s), ql) {
			return true
		}
	}
	return false
}

func truncateRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max]) + "…"
}

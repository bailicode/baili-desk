package agentbridge

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bailicode/baili-desk/internal/checkin"
	"github.com/bailicode/baili-desk/internal/countdown"
	"github.com/bailicode/baili-desk/internal/favorites"
	"github.com/bailicode/baili-desk/internal/investledger"
	"github.com/bailicode/baili-desk/internal/note"
	"github.com/bailicode/baili-desk/internal/stockmarket"
	"github.com/bailicode/baili-desk/internal/todo"
)

// minimal 1x1 PNG header bytes valid for note.SaveAsset
var testPNG = []byte{
	0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n',
	0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R',
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
	0xde, 0x00, 0x00, 0x00, 0x00, 'I', 'E', 'N', 'D',
	0xae, 0x42, 0x60, 0x82,
}

func setupTestFacade(t *testing.T) (*Facade, Services) {
	t.Helper()
	st := openTestStore(t)
	assetsDir := filepath.Join(t.TempDir(), "assets")

	noteSvc, err := note.NewWithDB(st.DB(), assetsDir)
	if err != nil {
		t.Fatalf("note.NewWithDB: %v", err)
	}
	favSvc, err := favorites.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("favorites.NewWithDB: %v", err)
	}
	todoSvc, err := todo.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("todo.NewWithDB: %v", err)
	}
	checkinSvc, err := checkin.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("checkin.NewWithDB: %v", err)
	}
	cdSvc, err := countdown.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("countdown.NewWithDB: %v", err)
	}
	investSvc, err := investledger.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("investledger.NewWithDB: %v", err)
	}
	stockSvc, err := stockmarket.NewWithDB(st.DB())
	if err != nil {
		t.Fatalf("stockmarket.NewWithDB: %v", err)
	}

	svcs := Services{
		Notes:     noteSvc,
		Favorites: favSvc,
		Todo:      todoSvc,
		Checkin:   checkinSvc,
		Countdown: cdSvc,
		Invest:    investSvc,
		Stock:     stockSvc,
	}
	allOn := ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: true}
	return NewFacade(svcs, allOn, DefaultConfig().Expose), svcs
}

func TestFacadeNotesPaginationTruncationAndAssets(t *testing.T) {
	fac, svcs := setupTestFacade(t)

	// Save one asset image.
	assetRef, err := svcs.Notes.SaveAsset(base64.StdEncoding.EncodeToString(testPNG), "png")
	if err != nil {
		t.Fatalf("SaveAsset: %v", err)
	}

	n1, err := svcs.Notes.Create("Alpha Note")
	if err != nil {
		t.Fatalf("Create n1: %v", err)
	}
	longBody := strings.Repeat("中", 120) + "\n![](" + assetRef + ")\n![](assets/deadbeefdeadbeefdeadbeefdeadbeef.png)"
	if err := svcs.Notes.Update(n1.ID, "Alpha Note", longBody, `["go","mcp"]`); err != nil {
		t.Fatalf("Update n1: %v", err)
	}

	for i := 0; i < 4; i++ {
		nx, err := svcs.Notes.Create("Extra")
		if err != nil {
			t.Fatalf("Create extra: %v", err)
		}
		_ = svcs.Notes.Update(nx.ID, "Extra", "body", `["go"]`)
	}

	listRes, err := fac.ListNotes(ListNotesParams{Limit: 2})
	if err != nil {
		t.Fatalf("ListNotes: %v", err)
	}
	if listRes.Total != 5 || len(listRes.Items) != 2 {
		t.Fatalf("expected total=5 len=2, got total=%d len=%d", listRes.Total, len(listRes.Items))
	}

	det, err := fac.GetNote(n1.ID, 50)
	if err != nil {
		t.Fatalf("GetNote: %v", err)
	}
	if !det.Truncated || len([]rune(det.Body)) != 50 {
		t.Fatalf("expected truncated body of 50 runes, got truncated=%v len=%d", det.Truncated, len([]rune(det.Body)))
	}
	if len(det.Assets) != 2 {
		t.Fatalf("expected 2 asset refs, got %d: %+v", len(det.Assets), det.Assets)
	}
	if !det.Assets[0].Exists || !filepath.IsAbs(det.Assets[0].Path) {
		t.Fatalf("expected first asset to exist with abs path, got %+v", det.Assets[0])
	}
	if det.Assets[1].Exists {
		t.Fatalf("expected missing asset Exists=false, got %+v", det.Assets[1])
	}
	if _, err := os.Stat(det.Assets[0].Path); err != nil {
		t.Fatalf("resolved asset path missing on disk: %v", err)
	}

	tags, err := fac.ListNoteTags()
	if err != nil {
		t.Fatalf("ListNoteTags: %v", err)
	}
	if len(tags.Tags) != 2 || tags.Tags[0].Tag != "go" || tags.Tags[0].Count != 5 {
		t.Fatalf("unexpected tags: %+v", tags.Tags)
	}
}

func TestFacadeGatingADR0009AndInvestDefaultOff(t *testing.T) {
	fac, _ := setupTestFacade(t)

	// Invest is OFF by default in bridge config.
	if _, err := fac.InvestOverview(); err == nil {
		t.Fatalf("expected InvestOverview blocked by default")
	} else {
		var modErr *ModuleDisabledError
		if !errors.As(err, &modErr) {
			t.Fatalf("expected ModuleDisabledError, got %T: %v", err, err)
		}
	}
	if _, err := fac.StockResearch("", 10); err == nil {
		t.Fatalf("expected StockResearch blocked by default")
	}

	// Enable bridge invest, keep app invest OFF -> still blocked (ADR-0009 AND gating).
	fac.SetPermissions(
		ExposeConfig{Notes: false, TrendShift: true, AINews: true, Todo: true, Invest: false},
		ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: true},
	)
	if _, err := fac.InvestOverview(); err == nil {
		t.Fatalf("expected InvestOverview blocked when app module disabled")
	}
	if _, err := fac.ListNotes(ListNotesParams{}); err == nil {
		t.Fatalf("expected ListNotes blocked when app module disabled")
	}

	// Enable both app invest and bridge invest -> allowed!
	fac.SetPermissions(
		ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: true},
		ExposeConfig{Notes: true, TrendShift: true, AINews: true, Todo: true, Invest: true},
	)
	if _, err := fac.InvestOverview(); err != nil {
		t.Fatalf("expected InvestOverview allowed when both enabled: %v", err)
	}
	if _, err := fac.StockResearch("", 10); err != nil {
		t.Fatalf("expected StockResearch allowed when both enabled: %v", err)
	}
}

func TestFacadeDomainsAndNilSafety(t *testing.T) {
	fac, svcs := setupTestFacade(t)
	ctx := context.Background()

	_ = svcs.Favorites.Add(favorites.Input{Repo: "bailicode/baili-desk", Language: "Go", Description: "Personal workbench"})
	if _, err := svcs.Todo.Add("Ship agent bridge", 0); err != nil {
		t.Fatalf("todo.Add: %v", err)
	}
	if _, err := svcs.Checkin.Add("Read 30m", 7); err != nil {
		t.Fatalf("checkin.Add: %v", err)
	}
	if _, err := svcs.Countdown.Add(countdown.Input{
		Title:        "Launch Day",
		Category:     countdown.CategorySchedule,
		CalendarType: countdown.CalendarSolar,
		AllDay:       true,
		TargetYear:   2027,
		TargetMonth:  1,
		TargetDay:    15,
	}); err != nil {
		t.Fatalf("countdown.Add: %v", err)
	}

	ov, err := fac.Overview(ctx)
	if err != nil {
		t.Fatalf("Overview: %v", err)
	}
	if ov.Source != "local_api" {
		t.Fatalf("unexpected source: %s", ov.Source)
	}

	sr, err := fac.Search(ctx, SearchParams{Query: "baili", Limit: 99})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if sr.Limit != 20 {
		t.Fatalf("expected search limit clamped to 20, got %d", sr.Limit)
	}

	todos, err := fac.ListTodos(ListTodosParams{})
	if err != nil || todos["total"].(int) != 1 {
		t.Fatalf("ListTodos unexpected: %+v err=%v", todos, err)
	}
	chk, err := fac.ListCheckins(false)
	if err != nil || chk["total"].(int) != 1 {
		t.Fatalf("ListCheckins unexpected: %+v err=%v", chk, err)
	}
	cds, err := fac.ListCountdowns("Launch", false)
	if err != nil || cds["total"].(int) != 1 {
		t.Fatalf("ListCountdowns unexpected: %+v err=%v", cds, err)
	}

	// Nil-safe facade must never panic even when all services are nil.
	empty := NewFacade(Services{}, ExposeConfig{true, true, true, true, true}, ExposeConfig{true, true, true, true, true})
	if _, err := empty.Overview(ctx); err != nil {
		t.Fatalf("nil overview: %v", err)
	}
	if _, err := empty.ListNotes(ListNotesParams{}); err != nil {
		t.Fatalf("nil notes: %v", err)
	}
	if _, err := empty.TrendBoards(); err != nil {
		t.Fatalf("nil trend boards: %v", err)
	}
	if _, err := empty.AINewsDaily(ctx, "latest", "zh", false); err != nil {
		t.Fatalf("nil ainews: %v", err)
	}
	if _, err := empty.InvestOverview(); err != nil {
		t.Fatalf("nil invest: %v", err)
	}
}

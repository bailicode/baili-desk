package favorites

import (
	"path/filepath"
	"testing"
)

func TestFillInterpretationsBatchAndSearch(t *testing.T) {
	svc, err := New(filepath.Join(t.TempDir(), "fav.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()

	if err := svc.Add(Input{Repo: "owner/alpha", Language: "Go"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Add(Input{Repo: "owner/beta", Language: "Rust", DescriptionZh: "已有解读"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.FillInterpretationsBatch([]InterpretationFill{
		{Repo: "owner/alpha", DescriptionZh: "阿尔法", ProblemSolvedZh: "解决问题"},
		{Repo: "owner/beta", DescriptionZh: "不应覆盖", ProblemSolvedZh: "补充问题"},
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := svc.Search("阿尔法", 5)
	if err != nil || len(hits) != 1 || hits[0].Repo != "owner/alpha" || hits[0].ProblemSolvedZh != "解决问题" {
		t.Fatalf("unexpected search hits: %+v err=%v", hits, err)
	}
	beta, err := svc.Search("beta", 5)
	if err != nil || len(beta) != 1 || beta[0].DescriptionZh != "已有解读" || beta[0].ProblemSolvedZh != "补充问题" {
		t.Fatalf("FillInterpretationsBatch must only fill empty columns: %+v err=%v", beta, err)
	}
}

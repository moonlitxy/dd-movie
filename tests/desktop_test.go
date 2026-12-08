//go:build darwin || windows || linux

package tests

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/view"
)

func newTester(t *testing.T) (*app.App, *ui.Tester) {
	t.Helper()
	a := app.NewForTest()
	return a, ui.NewTester(func() { view.DesktopPage(a) }, 1280, 800)
}

func TestDesktopNavigation(t *testing.T) {
	a, tt := newTester(t)
	if err := tt.Click("排行"); err != nil {
		t.Fatal(err)
	}
	if got := a.Nav.Peek(); got != app.NavRank {
		t.Fatalf("nav = %q, want %q", got, app.NavRank)
	}
	if got := a.Route.Peek(); got != app.PageRank {
		t.Fatalf("route = %q, want %q", got, app.PageRank)
	}
	if !tt.HasText("开放电影") {
		t.Fatalf("rank page missing, texts = %q", tt.Texts())
	}
	if err := tt.Click("片单"); err != nil {
		t.Fatal(err)
	}
	if got := a.Nav.Peek(); got != app.NavLibrary {
		t.Fatalf("nav = %q, want %q", got, app.NavLibrary)
	}
	if got := a.Route.Peek(); got != app.PageLibrary {
		t.Fatalf("route = %q, want %q", got, app.PageLibrary)
	}
}

func TestDesktopSearchAndSelect(t *testing.T) {
	a, tt := newTester(t)
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Sintel")
	if got := a.Search.Peek(); got != "Sintel" {
		t.Fatalf("search = %q, want Sintel", got)
	}
	if err := tt.Click("打开搜索"); err != nil {
		t.Fatal(err)
	}
	if got := a.Route.Peek(); got != app.PageSearch {
		t.Fatalf("route = %q, want %q", got, app.PageSearch)
	}
	if !tt.HasText("检索") {
		t.Fatalf("search page missing, texts = %q", tt.Texts())
	}
	if !tt.HasText("Sintel") {
		t.Fatalf("filtered result missing, texts = %q", tt.Texts())
	}
	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	if got := a.Selected.Peek(); got != "sintel" {
		t.Fatalf("selected = %q, want sintel", got)
	}
	if !tt.HasText("详情：Sintel") {
		t.Fatalf("notice missing, texts = %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside a binding: %v", u)
	}
}

func TestSearchResults(t *testing.T) {
	a := app.NewForTest()
	a.Search.Set("钢之泪")
	results := a.SearchResults()
	if len(results) != 1 || results[0].Title != "Tears of Steel" {
		t.Fatalf("results = %+v", results)
	}
	a.Search.Set("不存在")
	if results := a.SearchResults(); len(results) != 0 {
		t.Fatalf("results = %+v, want empty", results)
	}
}

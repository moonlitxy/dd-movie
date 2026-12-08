package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/app"
)

func TestSelectingLocalSourcePullsCatalog(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "Film A"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Film A", "a.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Loose.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := app.NewForTest()
	defer a.Close()
	a.NewSourceKind.Set("本地")
	a.NewSourceName.Set("本地片库")
	a.NewSourceURL.Set(root)
	a.AddSource()
	a.SetSource("local")

	if got := a.CatalogSource.ID(); got != "local" {
		t.Fatalf("catalog source = %q, want local", got)
	}
	if got := len(a.Catalog); got != 2 {
		t.Fatalf("catalog = %d, want 2", got)
	}
	if got := a.Source.Peek(); got != "local" {
		t.Fatalf("source = %q, want local", got)
	}
	if got := a.CatalogTitle(); got != "本地影片" {
		t.Fatalf("title = %q, want 本地影片", got)
	}
	if got := a.CatalogHint(); got != "2 部 · 本地目录" {
		t.Fatalf("hint = %q", got)
	}
	if !strings.Contains(a.Notice.Peek(), "已拉取 2 部影片") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
	if got := a.Selected.Peek(); got != a.Catalog[0].ID {
		t.Fatalf("selected = %q, want %q", got, a.Catalog[0].ID)
	}
}

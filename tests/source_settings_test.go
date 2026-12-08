//go:build darwin || windows || linux

package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/settings"
)

func TestMemorySourceStore(t *testing.T) {
	ctx := context.Background()
	store := settings.NewMemorySourceStore()
	cfg := settings.SourceConfig{ID: "webdav", Kind: "webdav", Name: "家庭云", URL: "http://dav.local", Username: "u", SecretRef: "secret"}
	if err := store.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "家庭云" {
		t.Fatalf("list = %+v err = %v", list, err)
	}
	if err := store.Delete(ctx, cfg.ID); err != nil {
		t.Fatal(err)
	}
	list, _ = store.List(ctx)
	if len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestSQLiteSourceStore(t *testing.T) {
	ctx := context.Background()
	store, err := settings.OpenSQLiteSourceStore(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	cfg := settings.SourceConfig{ID: "emby", Kind: "emby", Name: "Emby 客厅", URL: "http://emby.local", Username: "u", SecretRef: "secret"}
	if err := store.Save(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx)
	if err != nil || len(list) != 1 || list[0].URL != cfg.URL {
		t.Fatalf("list = %+v err = %v", list, err)
	}
}

func TestAppAddDeleteSource(t *testing.T) {
	a := app.NewForTest()
	a.NewSourceKind.Set("WebDAV")
	a.NewSourceName.Set("家庭云")
	a.NewSourceURL.Set("http://dav.local")
	a.NewSourceUsername.Set("user")
	a.NewSourceSecret.Set("pass")
	a.AddSource()
	if len(a.Configured) != 1 {
		t.Fatalf("configured = %+v", a.Configured)
	}
	if got, _ := a.Secrets.Get("dayday-source-webdav"); string(got) != "pass" {
		t.Fatalf("secret = %q", got)
	}
	cfg := a.Configured[0]
	a.BeginEditSource(cfg)
	a.NewSourceName.Set("家庭云 2")
	a.NewSourceSecret.Set("")
	a.AddSource()
	if len(a.Configured) != 1 || a.Configured[0].Name != "家庭云 2" {
		t.Fatalf("edited config = %+v", a.Configured)
	}
	if got, _ := a.Secrets.Get("dayday-source-webdav"); string(got) != "pass" {
		t.Fatalf("secret after edit = %q", got)
	}
	found := false
	for _, src := range a.Sources {
		if src.ID == "webdav" {
			found = true
		}
	}
	if !found {
		t.Fatalf("webdav source missing: %+v", a.Sources)
	}
	a.DeleteSource("webdav")
	if len(a.Configured) != 0 {
		t.Fatalf("configured after delete = %+v", a.Configured)
	}
}

func TestRefreshSourceHealthPersists(t *testing.T) {
	a := app.NewForTest()
	a.NewSourceKind.Set("本地")
	a.NewSourceURL.Set(t.TempDir())
	a.AddSource()
	a.RefreshSourceHealth()
	if len(a.Configured) != 1 {
		t.Fatalf("configured = %+v", a.Configured)
	}
	cfg := a.Configured[0]
	if cfg.Status != "在线" {
		t.Fatalf("status = %q", cfg.Status)
	}
	if cfg.CheckedAt.IsZero() {
		t.Fatal("checked time not persisted")
	}
	list, err := a.SourceDB.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Status != "在线" {
		t.Fatalf("persisted = %+v", list)
	}
}

func TestOfflineSourceFallback(t *testing.T) {
	a := app.NewForTest()
	a.SetSource("local")
	if got := a.Source.Peek(); got != "public" {
		t.Fatalf("source = %q, want public", got)
	}
	if !strings.Contains(a.Notice.Peek(), "片源不可用") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
}

package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func TestLocalAdapter(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "night")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"E02.mkv", "E01.mp4", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	adapter := source.NewLocal(root)
	list, err := adapter.Episodes(context.Background(), "night")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Title != "E01" || list[1].Title != "E02" {
		t.Fatalf("episodes = %+v", list)
	}
	plan, err := adapter.Resolve(context.Background(), "local", "night", list[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(plan.FilePath) != "E02.mkv" {
		t.Fatalf("file = %q", plan.FilePath)
	}
	if _, err := adapter.Episodes(context.Background(), "../../etc"); err == nil {
		t.Fatal("path traversal must fail")
	}
}

func TestLocalCatalogIncludesFoldersAndLooseFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Movie A")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "part1.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	loose := filepath.Join(root, "Loose.mp4")
	if err := os.WriteFile(loose, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := source.NewLocal(root)
	list, err := adapter.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("catalog = %+v", list)
	}
	if list[0].Title != "Loose" || list[1].Title != "Movie A" {
		t.Fatalf("titles = %q, %q", list[0].Title, list[1].Title)
	}
	if list[0].Source != "local" || !list[0].Fast {
		t.Fatalf("loose media = %+v", list[0])
	}
	eps, err := adapter.Episodes(context.Background(), "file:Loose.mp4")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 1 || eps[0].Title != "正片" {
		t.Fatalf("episodes = %+v", eps)
	}
	plan, err := adapter.Resolve(context.Background(), "local", "file:Loose.mp4", eps[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if plan.FilePath != loose {
		t.Fatalf("file = %q, want %q", plan.FilePath, loose)
	}
}

//go:build darwin || windows || linux

package tests

import (
	"context"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/progress"
)

func TestSQLiteProgressStore(t *testing.T) {
	ctx := context.Background()
	store, err := progress.OpenSQLite(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	want := domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e08",
		Position:  1452,
		Duration:  2798,
		UpdatedAt: time.Unix(1_800_000_000, 0),
	}
	if err := store.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Get(ctx, "night")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("progress not found")
	}
	if got.EpisodeID != want.EpisodeID || got.Position != want.Position || got.Duration != want.Duration {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	want.Position = 2000
	if err := store.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, _, err = store.Get(ctx, "night")
	if err != nil {
		t.Fatal(err)
	}
	if got.Position != 2000 {
		t.Fatalf("upsert position = %v, want 2000", got.Position)
	}
}

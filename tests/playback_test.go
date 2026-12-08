package tests

import (
	"context"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/playback"
	"github.com/moonlitxy/dd-movie/internal/progress"
	"github.com/moonlitxy/dd-movie/internal/source"
)

func newPlayback() (*playback.Service, *source.MockAdapter) {
	adapter := source.NewMockAdapter()
	return playback.New(adapter, progress.NewMemory()), adapter
}

func TestMockEpisodes(t *testing.T) {
	adapter := source.NewMockAdapter()
	list, err := adapter.Episodes(context.Background(), "night")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 24 {
		t.Fatalf("episodes = %d, want 24", len(list))
	}
	if list[7].Title != "霓虹不熄" {
		t.Fatalf("episode 8 title = %q", list[7].Title)
	}
}

func TestSourceSwitchAndResolve(t *testing.T) {
	svc, _ := newPlayback()
	ctx := context.Background()

	plan, err := svc.Resolve(ctx, "night", "night-e08")
	if err != nil {
		t.Fatal(err)
	}
	if plan.SourceID != "emby" || plan.Protocol != "mock" {
		t.Fatalf("plan = %+v", plan)
	}

	if err := svc.SetSource(ctx, "jellyfin"); err != nil {
		t.Fatal(err)
	}
	plan, err = svc.Resolve(ctx, "night", "night-e08")
	if err != nil {
		t.Fatal(err)
	}
	if plan.SourceID != "jellyfin" {
		t.Fatalf("source = %q, want jellyfin", plan.SourceID)
	}

	if err := svc.SetSource(ctx, "local"); err == nil {
		t.Fatal("offline source should fail")
	}
}

func TestProgressResume(t *testing.T) {
	svc, _ := newPlayback()
	ctx := context.Background()
	want := domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e08",
		Position:  1452,
		Duration:  2798,
		UpdatedAt: time.Now(),
	}
	if err := svc.SaveProgress(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, ok, err := svc.Resume(ctx, "night")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got.Position != want.Position || got.EpisodeID != want.EpisodeID {
		t.Fatalf("resume = %+v, ok=%v", got, ok)
	}
}

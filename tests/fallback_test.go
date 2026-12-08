package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/domain"
)

type failingEmby struct{}

func (failingEmby) ID() string                      { return "emby" }
func (failingEmby) Name() string                    { return "Broken Emby" }
func (failingEmby) Probe(ctx context.Context) error { return nil }
func (failingEmby) Sources(ctx context.Context) ([]domain.Source, error) {
	return []domain.Source{{ID: "emby", Name: "Broken Emby", Kind: "emby", Status: "在线"}}, nil
}
func (failingEmby) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	return []domain.Episode{{ID: "broken-e1", MediaID: mediaID, Number: 1, Title: "broken", Duration: 60}}, nil
}
func (failingEmby) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	return domain.StreamPlan{}, errors.New("emby playback failed")
}

func TestPlaybackFallsBackToOnlineSource(t *testing.T) {
	a := app.NewForTest()
	if err := a.Registry.Add(context.Background(), failingEmby{}); err != nil {
		t.Fatal(err)
	}
	a.RefreshSourceHealth()
	a.SetSource("emby")
	a.PlayEpisode(1)
	if got := a.Source.Peek(); got == "emby" {
		t.Fatalf("source = %q, expected fallback", got)
	}
	if !strings.Contains(a.Notice.Peek(), "已自动切换片源") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
}

package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/syncer"
)

func TestPullSyncRemoteNewer(t *testing.T) {
	remote := domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e03",
		Position:  120,
		Duration:  2798,
		Device:    "phone",
		UpdatedAt: time.Now().Add(time.Hour),
	}
	body, _ := json.Marshal(remote)
	client := syncer.New("http://sync.local", "desktop-1")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(string(body))),
		}, nil
	})}
	a := app.NewForTest()
	a.Sync = client
	a.PullSync()
	if got := a.Player.Episode.Peek(); got != 3 {
		t.Fatalf("episode = %d, want 3", got)
	}
	if got := a.Player.Position.Peek(); got != 120 {
		t.Fatalf("position = %v, want 120", got)
	}
	if !strings.Contains(a.Notice.Peek(), "已同步远程进度") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
}

func TestPullSyncLocalNewer(t *testing.T) {
	remote := domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e03",
		Position:  120,
		Duration:  2798,
		UpdatedAt: time.Now().Add(-time.Hour),
	}
	body, _ := json.Marshal(remote)
	client := syncer.New("http://sync.local", "desktop-1")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(string(body))),
		}, nil
	})}
	a := app.NewForTest()
	a.Sync = client
	if err := a.Playback.SaveProgress(context.Background(), domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e03",
		Position:  200,
		Duration:  2798,
		UpdatedAt: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	a.PullSync()
	if !strings.Contains(a.Notice.Peek(), "本地进度较新") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
}

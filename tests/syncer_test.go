package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/syncer"
)

func TestSyncPushAndPull(t *testing.T) {
	var pushed domain.WatchProgress
	client := syncer.New("http://sync.local", "desktop-1")
	client.Token = "secret"
	client.HTTP = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodPost {
				_ = json.NewDecoder(r.Body).Decode(&pushed)
				if r.Header.Get("X-Device-ID") != "desktop-1" {
					t.Errorf("device header = %q", r.Header.Get("X-Device-ID"))
				}
				if r.Header.Get("X-Sync-Token") != "secret" {
					t.Errorf("sync token = %q", r.Header.Get("X-Sync-Token"))
				}
				if r.Header.Get("X-User-ID") != "default" {
					t.Errorf("user header = %q", r.Header.Get("X-User-ID"))
				}
				return &http.Response{StatusCode: http.StatusNoContent, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{
					"mediaId":"night","episodeId":"night-e08","position":1452,"duration":2798,"device":"phone","updatedAt":"2026-12-08T00:00:00Z"
				}`)),
			}, nil
		}),
	}
	progress := domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e08",
		Position:  1452,
		Duration:  2798,
		Device:    "desktop-1",
		UpdatedAt: time.Now(),
	}
	if err := client.Push(context.Background(), progress); err != nil {
		t.Fatal(err)
	}
	if pushed.MediaID != "night" || pushed.Device != "desktop-1" {
		t.Fatalf("pushed = %+v", pushed)
	}
	got, ok, err := client.Pull(context.Background(), "night")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got.EpisodeID != "night-e08" || got.Device != "phone" {
		t.Fatalf("pulled = %+v ok=%v", got, ok)
	}
}

func TestSyncPullNotFound(t *testing.T) {
	client := syncer.New("http://sync.local", "desktop-1")
	client.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNotFound, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	_, ok, err := client.Pull(context.Background(), "missing")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

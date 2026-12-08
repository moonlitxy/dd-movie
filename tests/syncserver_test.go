package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/syncserver"
)

func TestSyncServer(t *testing.T) {
	store, err := syncserver.Open("")
	if err != nil {
		t.Fatal(err)
	}
	handler := syncserver.Handler(store, "secret")

	body, _ := json.Marshal(domain.WatchProgress{
		MediaID:   "night",
		EpisodeID: "night-e08",
		Position:  1452,
		Duration:  2798,
		Device:    "phone",
		UpdatedAt: time.Unix(1_800_000_000, 0),
	})
	req := httptest.NewRequest(http.MethodPost, "/sync/progress", strings.NewReader(string(body)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/sync/progress", strings.NewReader(string(body)))
	req.Header.Set("X-Sync-Token", "secret")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("push status = %d body=%q", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/sync/progress?mediaId=night", nil)
	req.Header.Set("X-Sync-Token", "secret")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("pull status = %d", rec.Code)
	}
	var got domain.WatchProgress
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.EpisodeID != "night-e08" || got.Device != "phone" {
		t.Fatalf("got = %+v", got)
	}
}

func TestSyncServerUsersIsolated(t *testing.T) {
	store, err := syncserver.Open("")
	if err != nil {
		t.Fatal(err)
	}
	handler := syncserver.Handler(store, "")
	post := func(user, episode string) {
		body, _ := json.Marshal(domain.WatchProgress{
			MediaID:   "night",
			EpisodeID: episode,
			Position:  100,
			Duration:  200,
			UpdatedAt: time.Unix(1_800_000_000, 0),
		})
		req := httptest.NewRequest(http.MethodPost, "/sync/progress", strings.NewReader(string(body)))
		req.Header.Set("X-User-ID", user)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s push status = %d", user, rec.Code)
		}
	}
	get := func(user string) domain.WatchProgress {
		req := httptest.NewRequest(http.MethodGet, "/sync/progress?mediaId=night", nil)
		req.Header.Set("X-User-ID", user)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s get status = %d", user, rec.Code)
		}
		var p domain.WatchProgress
		if err := json.NewDecoder(rec.Body).Decode(&p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	post("alice", "night-e01")
	post("bob", "night-e02")
	if got := get("alice"); got.EpisodeID != "night-e01" {
		t.Fatalf("alice = %+v", got)
	}
	if got := get("bob"); got.EpisodeID != "night-e02" {
		t.Fatalf("bob = %+v", got)
	}
}

//go:build darwin || windows || linux

package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/syncserver"
)

func TestSyncServerSQLiteUsers(t *testing.T) {
	ctx := context.Background()
	store, err := syncserver.OpenSQLite(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := syncserver.HandlerWithAuth(store, map[string]string{
		"token-a": "alice",
		"token-b": "bob",
	})
	post := func(token, episode string) {
		body, _ := json.Marshal(domain.WatchProgress{
			MediaID:   "night",
			EpisodeID: episode,
			Position:  100,
			Duration:  200,
			UpdatedAt: time.Unix(1_800_000_000, 0),
		})
		req := httptest.NewRequest(http.MethodPost, "/sync/progress", strings.NewReader(string(body)))
		req.Header.Set("X-Sync-Token", token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("%s status = %d", token, rec.Code)
		}
	}
	post("token-a", "night-e01")
	post("token-b", "night-e02")
	if got, ok := store.Get(ctx, "alice", "night"); !ok || got.EpisodeID != "night-e01" {
		t.Fatalf("alice = %+v ok=%v", got, ok)
	}
	if got, ok := store.Get(ctx, "bob", "night"); !ok || got.EpisodeID != "night-e02" {
		t.Fatalf("bob = %+v ok=%v", got, ok)
	}

	req := httptest.NewRequest(http.MethodGet, "/sync/progress?mediaId=night", nil)
	req.Header.Set("X-Sync-Token", "bad-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad token status = %d", rec.Code)
	}
}

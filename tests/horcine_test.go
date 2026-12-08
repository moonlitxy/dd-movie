package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func TestHorsCineCatalogAndPlayback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/video-channels/chaine_horscine/videos"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 3,
				"data": []map[string]any{
					{
						"uuid": "film-1", "name": "Free Film", "duration": 3600,
						"isLocal": true, "description": "A free film.",
						"thumbnailPath": "/thumbs/film.jpg",
						"thumbnails": []map[string]any{
							{"width": 280, "height": 157, "fileUrl": "/thumbs/film-280.jpg"},
						},
					},
					{"uuid": "trailer-1", "name": "Free Film - Bande annonce", "duration": 120, "isLocal": true},
					{"uuid": "short-1", "name": "Tiny clip", "duration": 30, "isLocal": true},
				},
			})
		case strings.HasSuffix(r.URL.Path, "/api/v1/videos/film-1"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"uuid": "film-1", "name": "Free Film",
				"streamingPlaylists": []map[string]any{
					{
						"playlistUrl": "/hls/master.m3u8",
						"files": []map[string]any{
							{"playlistUrl": "/hls/360.m3u8", "resolution": map[string]any{"id": 360, "label": "360p"}},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := source.NewHorsCineAt(server.URL, "chaine_horscine")
	films, err := adapter.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(films) != 1 {
		t.Fatalf("films = %+v", films)
	}
	film := films[0]
	if film.ID != "horcine:film-1" || film.Source != "horcine" || !film.Fast {
		t.Fatalf("film = %+v", film)
	}
	if film.PosterURL != server.URL+"/thumbs/film-280.jpg" {
		t.Fatalf("poster = %q", film.PosterURL)
	}
	eps, err := adapter.Episodes(context.Background(), film.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 1 || eps[0].Duration != 3600 || eps[0].Title != "正片" {
		t.Fatalf("episodes = %+v", eps)
	}
	plan, err := adapter.Resolve(context.Background(), "horcine", film.ID, eps[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "hls" || plan.URL != server.URL+"/hls/360.m3u8" {
		t.Fatalf("plan = %+v", plan)
	}
}

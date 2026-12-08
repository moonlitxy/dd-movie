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

func newPeerTubeServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/video-channels/blender_open_movies/videos"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total": 5,
				"data": []map[string]any{
					{
						"uuid":          "sintel-uuid",
						"name":          "Sintel - Third Open Movie by Blender Foundation",
						"description":   "A lone hunter searches for her dragon.\n\nhttps://example.org/join",
						"duration":      888,
						"thumbnailPath": "/thumbnails/sintel.jpg",
						"views":         9000,
						"thumbnails": []map[string]any{
							{"width": 280, "height": 157, "fileUrl": "/thumbnails/sintel-280.jpg"},
							{"width": 1280, "height": 720, "fileUrl": "/thumbnails/sintel-1280.jpg"},
						},
					},
					{
						"uuid":     "making-uuid",
						"name":     "Making Of Sintel - Blender Open Movie",
						"duration": 3506,
						"views":    100,
					},
					{
						"uuid":     "bbb-4k-uuid",
						"name":     "Big Buck Bunny 60fps 4K - Official Blender Foundation Short Film",
						"duration": 634,
						"views":    8000,
					},
					{
						"uuid":     "bbb-uuid",
						"name":     "Big Buck Bunny",
						"duration": 596,
						"views":    7000,
					},
					{
						"uuid":     "hero-uuid",
						"name":     "HERO – Blender Grease Pencil Showcase",
						"duration": 237,
						"views":    12000,
					},
				},
			})
		case strings.HasSuffix(r.URL.Path, "/api/v1/videos/sintel-uuid"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"uuid": "sintel-uuid",
				"name": "Sintel - Third Open Movie by Blender Foundation",
				"files": []map[string]any{
					{"fileUrl": "/videos/sintel-480.mp4", "resolution": map[string]any{"id": 480, "label": "480p"}},
					{"fileUrl": "/videos/sintel-1080.mp4", "resolution": map[string]any{"id": 1080, "label": "1080p"}},
					{"fileUrl": "/videos/sintel-2160.mp4", "resolution": map[string]any{"id": 2160, "label": "2160p"}},
				},
			})
		case strings.HasSuffix(r.URL.Path, "/api/v1/videos/bbb-uuid"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"uuid": "bbb-uuid",
				"name": "Big Buck Bunny",
				"streamingPlaylists": []map[string]any{
					{"playlistUrl": "/hls/bbb.m3u8", "resolution": map[string]any{"id": 720, "label": "720p"}},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPeerTubeCatalogFiltersAndDeduplicates(t *testing.T) {
	server := newPeerTubeServer(t)
	defer server.Close()
	adapter := source.NewPeerTube(server.URL, "blender_open_movies")
	films, err := adapter.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(films) != 10 {
		t.Fatalf("films = %d, want 10: %+v", len(films), films)
	}
	if films[0].Title != "Sintel" || films[1].Title != "Big Buck Bunny" {
		t.Fatalf("titles = %q, %q", films[0].Title, films[1].Title)
	}
	if films[0].PosterURL != server.URL+"/thumbnails/sintel-280.jpg" {
		t.Fatalf("poster = %q", films[0].PosterURL)
	}
	if strings.Contains(films[0].Overview, "example.org") {
		t.Fatalf("overview kept URL: %q", films[0].Overview)
	}
}

func TestPeerTubeResolvesHighestFullHDStream(t *testing.T) {
	server := newPeerTubeServer(t)
	defer server.Close()
	adapter := source.NewPeerTube(server.URL, "blender_open_movies")
	films, err := adapter.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := adapter.Resolve(context.Background(), "peertube", films[0].ID, films[0].ID+":full")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "mp4" || plan.URL != server.URL+"/videos/sintel-1080.mp4" {
		t.Fatalf("plan = %+v", plan)
	}
	plan, err = adapter.Resolve(context.Background(), "peertube", films[1].ID, films[1].ID+":full")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "hls" || plan.URL != server.URL+"/hls/bbb.m3u8" {
		t.Fatalf("fallback plan = %+v", plan)
	}
}

func TestPeerTubeEpisodesUseDiscoveredDuration(t *testing.T) {
	server := newPeerTubeServer(t)
	defer server.Close()
	adapter := source.NewPeerTube(server.URL, "blender_open_movies")
	films, err := adapter.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	list, err := adapter.Episodes(context.Background(), films[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "正片" || list[0].Duration != 888 {
		t.Fatalf("episodes = %+v", list)
	}
}

func TestPeerTubePrefersFastMirror(t *testing.T) {
	adapter := source.NewPeerTube("https://unused.invalid", "unused")
	plan, err := adapter.Resolve(context.Background(), "peertube",
		"peertube:0eb052d0-fd51-43e6-aa33-ecdbf77a5d40",
		"peertube:0eb052d0-fd51-43e6-aa33-ecdbf77a5d40:full")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "hls" || !strings.Contains(plan.URL, "cloudfront.net") {
		t.Fatalf("plan = %+v", plan)
	}
}

func TestClassicFilmsAreIncludedAndPlayable(t *testing.T) {
	server := newPeerTubeServer(t)
	defer server.Close()
	adapter := source.NewPeerTube(server.URL, "blender_open_movies")
	films, err := adapter.Refresh(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, film := range films {
		if film.ID == "peertube:classic:nosferatu" {
			found = true
			if film.Badge != "公版经典" || !film.Fast {
				t.Fatalf("classic film = %+v", film)
			}
			break
		}
	}
	if !found {
		t.Fatal("classic film missing")
	}
	list, err := adapter.Episodes(context.Background(), "peertube:classic:nosferatu")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Duration != 3636 {
		t.Fatalf("classic episodes = %+v", list)
	}
	plan, err := adapter.Resolve(context.Background(), "peertube", "peertube:classic:nosferatu", "peertube:classic:nosferatu:full")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Protocol != "hls" || !strings.Contains(plan.URL, "domainepublic.net") {
		t.Fatalf("classic plan = %+v", plan)
	}
}

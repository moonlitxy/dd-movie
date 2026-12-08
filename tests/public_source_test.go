package tests

import (
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

func TestPublicFilmsUseRemotePosters(t *testing.T) {
	films := source.PublicFilms()
	if len(films) != 4 {
		t.Fatalf("films = %d, want 4", len(films))
	}
	for _, film := range films {
		if !strings.HasPrefix(film.Media.PosterURL, "https://") {
			t.Fatalf("%s poster = %q, want an https URL", film.Media.Title, film.Media.PosterURL)
		}
		if len(film.Streams) == 0 || film.Streams[0].URL == "" {
			t.Fatalf("%s has no stream", film.Media.Title)
		}
	}
}

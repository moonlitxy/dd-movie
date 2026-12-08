package tests

import (
	"testing"

	"github.com/moonlitxy/dd-movie/internal/media"
)

func TestDemoMediaEmbedded(t *testing.T) {
	if len(media.DemoMP4) < 1000 {
		t.Fatalf("demo media is too small: %d bytes", len(media.DemoMP4))
	}
	if string(media.DemoMP4[4:8]) != "ftyp" {
		t.Fatalf("demo media is not an MP4: %q", media.DemoMP4[:8])
	}
}

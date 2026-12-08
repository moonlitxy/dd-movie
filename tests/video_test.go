package tests

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	myvideo "github.com/egoist/mygo/ui/video"
	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/media"
	"github.com/moonlitxy/dd-movie/internal/progress"
	"github.com/moonlitxy/dd-movie/internal/view"
)

func TestDemoVideoOpens(t *testing.T) {
	if os.Getenv("DAYDAY_VIDEO_TEST") == "" {
		t.Skip("set DAYDAY_VIDEO_TEST=1 to open the system video decoder")
	}
	player, err := myvideo.OpenData(media.DemoMP4)
	if err != nil || player == nil {
		t.Fatal("system video decoder did not open")
	}
	player.Close()
}

func TestProductionAppBootstrap(t *testing.T) {
	if os.Getenv("DAYDAY_VIDEO_TEST") == "" {
		t.Skip("set DAYDAY_VIDEO_TEST=1 to open native video and SQLite")
	}
	a := app.New()
	defer a.Close()
	if _, ok := a.Store.(*progress.SQLite); !ok {
		t.Fatalf("store = %T, want *progress.SQLite", a.Store)
	}
	if len(a.Catalog) < 4 {
		t.Fatalf("catalog = %d, want at least 4", len(a.Catalog))
	}
}

func TestRenderVideoPlayerScreenshot(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write a video preview")
	}
	a := app.New()
	if a.Video == nil {
		t.Skip("system video decoder unavailable")
	}
	tt := ui.NewTester(func() { view.DesktopPage(a) }, 1280, 800)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("正片"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "player-video.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

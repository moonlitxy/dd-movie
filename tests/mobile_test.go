package tests

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/view"
)

func newMobileTester() (*app.App, *ui.Tester) {
	a := app.NewForTest()
	return a, ui.NewTester(func() { view.MobileHome(a, nil, nil) }, 390, 844)
}

func TestMobileHomeSelect(t *testing.T) {
	a, tt := newMobileTester()
	if err := tt.Click("播放正片"); err != nil {
		t.Fatal(err)
	}
	if got := a.Selected.Peek(); got != "sintel" {
		t.Fatalf("selected = %q, want sintel", got)
	}
}

func TestMobileDetailAndEpisode(t *testing.T) {
	a := app.NewForTest()
	tt := ui.NewTester(func() { view.MobileDetail(a, nil) }, 390, 844)
	if err := tt.Click("正片"); err != nil {
		t.Fatal(err)
	}
	if got := a.Player.Episode.Peek(); got != 1 {
		t.Fatalf("episode = %d, want 1", got)
	}
	if got := a.Route.Peek(); got != app.PagePlayer {
		t.Fatalf("route = %q, want player", got)
	}
}

func TestMobileHomeDetailCallback(t *testing.T) {
	a := app.NewForTest()
	var opened string
	tt := ui.NewTester(func() {
		view.MobileHome(a, func(id string) { opened = id }, nil)
	}, 390, 844)
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if opened != "sintel" {
		t.Fatalf("opened = %q, want sintel", opened)
	}
}

func TestMobileSearch(t *testing.T) {
	a := app.NewForTest()
	tt := ui.NewTester(func() { view.MobileSearch(a) }, 390, 844)
	if err := tt.Focus("搜索片名"); err != nil {
		t.Fatal(err)
	}
	tt.Type("钢之泪")
	if !tt.HasText("Tears of Steel") {
		t.Fatalf("mobile search result missing, texts = %q", tt.Texts())
	}
}

func TestRenderMobileScreenshot(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write a mobile preview")
	}
	_, tt := newMobileTester()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "mobile.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestRenderMobileDetailPlayerScreenshots(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write mobile detail and player previews")
	}
	a := app.NewForTest()
	detail := ui.NewTester(func() { view.MobileDetail(a, nil) }, 390, 844)
	writePNG(t, filepath.Join(dir, "mobile-detail.png"), detail)
	a.PlayEpisode(1)
	player := ui.NewTester(func() { view.MobilePlayer(a) }, 390, 844)
	writePNG(t, filepath.Join(dir, "mobile-player.png"), player)
}

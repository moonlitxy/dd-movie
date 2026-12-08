//go:build darwin || windows || linux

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

func TestRenderDesktopScreenshot(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write a desktop preview")
	}
	_, tt := newTester(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "desktop.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestRenderDesktopMinScreenshot(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write a minimum-size desktop preview")
	}
	a := app.NewForTest()
	tt := ui.NewTester(func() { view.DesktopPage(a) }, 1024, 700)
	writePNG(t, filepath.Join(dir, "desktop-min.png"), tt)
}

func TestRenderDetailAndPlayerScreenshots(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write detail and player previews")
	}
	_, tt := newTester(t)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(dir, "detail.png"), tt)
	if err := tt.Click("正片"); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(dir, "player.png"), tt)
}

func TestRenderSourcePageScreenshot(t *testing.T) {
	dir := os.Getenv("DAYDAY_SCREENSHOT_DIR")
	if dir == "" {
		t.Skip("set DAYDAY_SCREENSHOT_DIR to write a source page preview")
	}
	_, tt := newTester(t)
	if err := tt.Click("我的"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("片源管理"); err != nil {
		t.Fatal(err)
	}
	writePNG(t, filepath.Join(dir, "sources.png"), tt)
}

func writePNG(t *testing.T, path string, tt *ui.Tester) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

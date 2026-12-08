//go:build darwin || windows || linux

package tests

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
)

func TestDetailSourceEpisodeAndPlayer(t *testing.T) {
	a, tt := newTester(t)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Blender 开放电影"); err != nil {
		t.Fatal(err)
	}
	if got := a.Source.Peek(); got != "public" {
		t.Fatalf("source = %q, want public", got)
	}
	if err := tt.Click("正片"); err != nil {
		t.Fatal(err)
	}
	if got := a.Player.Episode.Peek(); got != 1 {
		t.Fatalf("episode = %d, want 1", got)
	}
	if got := a.Route.Peek(); got != app.PagePlayer {
		t.Fatalf("route = %q, want player", got)
	}
	if !tt.HasText("正片 · 14:48") {
		t.Fatalf("player episode missing, texts = %q", tt.Texts())
	}
	if err := tt.Focus("播放暂停"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if a.Player.Playing.Peek() {
		t.Fatal("playing should be paused after toggle")
	}
	a.NextEpisode()
	if got := a.Player.Episode.Peek(); got != 1 {
		t.Fatalf("next episode = %d, want 1", got)
	}
	if err := tt.Focus("保存进度"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if !strings.Contains(a.Notice.Peek(), "已保存进度") {
		t.Fatalf("notice = %q", a.Notice.Peek())
	}
}

func TestSourceHealthPage(t *testing.T) {
	a, tt := newTester(t)
	if err := tt.Click("我的"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("片源管理"); err != nil {
		t.Fatal(err)
	}
	if got := a.Route.Peek(); got != app.PageSources {
		t.Fatalf("route = %q, want sources", got)
	}
	if !tt.HasText("当前片源：Blender 开放电影") {
		t.Fatalf("source page missing, texts = %q", tt.Texts())
	}
	if err := tt.Focus("刷新状态"); err != nil {
		t.Fatal(err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if got := a.Notice.Peek(); !strings.HasPrefix(got, "片源状态已刷新") {
		t.Fatalf("notice = %q", got)
	}
}

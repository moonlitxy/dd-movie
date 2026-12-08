package components

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/theme"
)

func SectionTitle(title, hint string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(title).Style(theme.Section)
		if hint != "" {
			ui.Text(hint).Style(theme.Small)
		}
	})
}

func SectionTitleLink(title, hint, action string, onClick func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(title).Style(theme.Section)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			if hint != "" {
				ui.Text(hint).Style(theme.Small)
			}
			if action != "" {
				ActionButton(action, onClick, false)
			}
		})
	})
}

func Notice(text *ui.Signal[string]) {
	ui.Text(text).Style(s.Of(theme.Small, s.Padding(10, 14), s.Radius(12), s.Background(s.Hex("#151A33"))))
}

func ActionButton(label string, onClick func(), accent bool) {
	text := theme.Text1
	bg := theme.Surface2
	if accent {
		text = theme.Bg
		bg = theme.Neon
	}
	button := ui.ButtonBase().Label(label).OnClick(onClick).Style(
		s.Padding(10, 18),
		s.Radius(14),
		s.Background(bg),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if !accent {
		button.Style(s.BorderWidth(1), s.BorderColor(theme.Edge))
	}
	button.Children(func() {
		ui.Text(label).Style(s.Of(theme.Body, s.TextColor(text), s.FontWeight(s.Bold)))
	})
}

func NavButton(label string, active func() bool, onClick func()) {
	ui.ButtonBase().Label(label).OnClick(onClick).Style(s.Dynamic(func() s.Attr {
		if active() {
			return theme.NavActive
		}
		return theme.NavIdle
	})).Children(func() {
		ui.Text(label).Style(s.Dynamic(func() s.Attr {
			if active() {
				return s.Of(theme.Body, s.TextColor(theme.Neon), s.FontWeight(s.Bold))
			}
			return s.Of(theme.Body, s.TextColor(theme.Text2))
		}))
	})
}

func SourcePill(src domain.Source, active func() bool, onClick func()) {
	ui.ButtonBase().Label(src.Name).OnClick(onClick).Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(s.Width(s.Auto), s.Padding(6, 12), s.Radius(999), s.Background(theme.Neon), s.Align(s.Center), s.Justify(s.Center))
		}
		return s.Of(s.Width(s.Auto), s.Padding(6, 12), s.Radius(999), s.Background(theme.Surface2), s.BorderWidth(1), s.BorderColor(theme.Edge), s.Align(s.Center), s.Justify(s.Center))
	})).Children(func() {
		ui.Text(src.Name).Style(s.Dynamic(func() s.Attr {
			if active() {
				return s.Of(theme.Small, s.TextColor(theme.Bg), s.FontWeight(s.Bold))
			}
			return s.Of(theme.Small, s.TextColor(theme.Text2))
		}))
	})
}

func EpisodeButton(ep domain.Episode, active func() bool, onClick func()) {
	label := fmt.Sprintf("第 %02d 集", ep.Number)
	if ep.Title == "正片" {
		label = "正片"
	}
	ui.ButtonBase().Label(label).OnClick(onClick).Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(s.Padding(8, 14), s.Radius(10), s.Background(theme.Neon), s.Align(s.Center), s.Justify(s.Center))
		}
		return s.Of(s.Padding(8, 14), s.Radius(10), s.Background(theme.Surface2), s.BorderWidth(1), s.BorderColor(theme.Edge), s.Align(s.Center), s.Justify(s.Center))
	})).Children(func() {
		ui.Text(label).Style(s.Dynamic(func() s.Attr {
			if active() {
				return s.Of(theme.Small, s.TextColor(theme.Bg), s.FontWeight(s.Bold))
			}
			return s.Of(theme.Small, s.TextColor(theme.Text1))
		}))
	})
}

func TogglePlayButton(playing *ui.Signal[bool], onClick func()) {
	ui.ButtonBase().Label("播放暂停").OnClick(onClick).Style(
		s.Padding(10, 18),
		s.Radius(14),
		s.Background(theme.Neon),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		ui.Text(func() string {
			if playing.Get() {
				return "暂停"
			}
			return "播放"
		}).Style(s.Of(theme.Body, s.TextColor(theme.Bg), s.FontWeight(s.Bold)))
	})
}

func Cover(m domain.Media, w, h int) {
	ui.Box().Style(
		s.Width(w), s.Height(h), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Surface2),
	).Role(ui.RoleImage).Label(m.Title).Children(func() {
		if m.PosterURL != "" {
			netimage.Image(m.PosterURL, netimage.Options{
				MaxSide:     max(w, h) * 3,
				Placeholder: theme.Surface2,
				Fit:         ui.Cover,
			}).Style(s.Width(w), s.Height(h))
			return
		}
		ui.Column().Style(s.Width(w), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
			ui.Text(m.Badge).Style(theme.Small)
			ui.Text(shortLabel(m.Title, 16)).Style(theme.Body)
		})
	})
}

func PosterCard(m domain.Media, onSelect func(string)) {
	PosterCardWidth(m, 240, onSelect)
}

func PosterCardWidth(m domain.Media, width int, onSelect func(string)) {
	if width <= 0 {
		width = 240
	}
	limit := 24
	if width < 200 {
		limit = 14
	}
	ui.Column().Style(s.Width(width), s.Gap(8)).Children(func() {
		Cover(m, width, width*9/16)
		ui.Text(m.Title).Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
		ui.Text(m.Subtitle).Style(theme.Small)
		ActionButton("查看 "+shortLabel(m.Title, limit), func() {
			onSelect(m.ID)
		}, false)
	})
}

func ContinueCard(item domain.ContinueItem, onSelect func(string)) {
	ui.Column().Style(s.Width(240), s.Gap(8)).Children(func() {
		Cover(item.Media, 240, 135)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(item.Media.Title).Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
			ui.Text(item.Remain).Style(theme.Small)
		})
		ui.Text(item.Episode).Style(theme.Small)
		ui.Box().Style(s.Width(240), s.Height(4), s.Radius(2), s.Background(theme.Edge)).Children(func() {
			ui.Box().Style(s.Width(int(item.Progress*240)), s.Height(4), s.Radius(2), s.Background(theme.Neon))
		})
		ActionButton("继续 "+item.Media.Title, func() {
			onSelect(item.Media.ID)
		}, false)
	})
}

func RankCard(rank int, item domain.RankItem, onSelect func(string)) {
	RankCardWidth(rank, item, 220, onSelect)
}

func RankCardWidth(rank int, item domain.RankItem, width int, onSelect func(string)) {
	if width <= 0 {
		width = 220
	}
	inner := width - 32
	if inner < 80 {
		inner = 80
	}
	labelLimit := 24
	if width < 300 {
		labelLimit = 15
	}
	ui.Column().Style(s.Width(width), s.Gap(8), s.Padding(16), s.Radius(18), s.Background(theme.Surface2), s.BorderWidth(1), s.BorderColor(theme.Edge)).Children(func() {
		Cover(item.Media, inner, inner*9/16)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(fmt.Sprintf("%02d", rank)).Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Neon)))
			ui.Text(item.Media.Score).Style(theme.Score)
		})
		ui.Text(item.Media.Title).Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
		ui.Text(item.Media.Subtitle).Style(theme.Small)
		ActionButton("播放 "+shortLabel(item.Media.Title, labelLimit), func() {
			onSelect(item.Media.ID)
		}, true)
	})
}

func shortLabel(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}

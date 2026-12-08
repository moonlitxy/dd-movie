package view

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/components"
	"github.com/moonlitxy/dd-movie/internal/theme"
)

func MobileHome(a *app.App, openDetail func(string), openSearch func()) {
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			_ = a.CatalogEpoch.Get()
			mobileHomeBody(a, openDetail, openSearch)
		})
	})
}

func mobileHomeBody(a *app.App, openDetail func(string), openSearch func()) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(16), s.Background(theme.Bg)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("DayDay").Style(s.Of(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
				ui.Text("今晚看什么").Style(theme.Small)
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				components.ActionButton("刷新", a.RefreshCatalog, false)
				components.ActionButton("搜索", func() {
					if openSearch != nil {
						openSearch()
						return
					}
					a.OpenSearch()
				}, false)
			})
		})
		mobileHero(a, openDetail)
		components.Notice(a.Notice)
		if len(a.Continue) > 0 {
			components.SectionTitle("继续观看", "全部")
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Gap(12), s.Height(250)).Children(func() {
				for _, item := range a.Continue {
					item := item
					components.ContinueCard(item, func(id string) {
						if openDetail != nil {
							openDetail(id)
							return
						}
						a.OpenDetail(id)
					})
				}
			})
		}
		openFilms := a.OpenFilms()
		components.SectionTitle(a.CatalogTitle(), a.CatalogHint())
		ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
			for _, m := range openFilms {
				m := m
				components.PosterCardWidth(m, 170, func(id string) {
					if openDetail != nil {
						openDetail(id)
						return
					}
					a.OpenDetail(id)
				})
			}
		})
		if classics := a.ClassicFilms(); len(classics) > 0 {
			components.SectionTitle("公版经典", fmt.Sprintf("%d 部 · 默片与早期电影", len(classics)))
			ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
				for _, m := range classics {
					m := m
					components.PosterCardWidth(m, 170, func(id string) {
						if openDetail != nil {
							openDetail(id)
							return
						}
						a.OpenDetail(id)
					})
				}
			})
		}
	})
}

func MobileSearch(a *app.App) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(14), s.Background(theme.Bg)).Children(func() {
		ui.Text("搜索").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.TextInput(a.Search).Placeholder("片名或片源").Label("搜索片名").Style(s.Width(s.Fill))
		results := a.SearchResults()
		ui.Textf("找到 %d 个结果", len(results)).Style(theme.Small)
		if len(results) == 0 {
			ui.Text("没有找到匹配内容").Style(theme.Body)
			return
		}
		ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
			for _, m := range results {
				m := m
				components.PosterCardWidth(m, 170, a.OpenDetail)
			}
		})
	})
}

func MobileLibrary(a *app.App, openDetail func(string)) {
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Dynamic(func() {
			_ = a.CatalogEpoch.Get()
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(14), s.Background(theme.Bg)).Children(func() {
				ui.Text("片库").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
				ui.Text(fmt.Sprintf("已接入 %d 部影片", len(a.Catalog))).Style(theme.Small)
				if len(a.Continue) > 0 {
					components.SectionTitle("继续观看", "全部")
					ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Gap(12), s.Height(250)).Children(func() {
						for _, item := range a.Continue {
							item := item
							components.ContinueCard(item, func(id string) {
								if openDetail != nil {
									openDetail(id)
									return
								}
								a.OpenDetail(id)
							})
						}
					})
				}
				openFilms := a.OpenFilms()
				components.SectionTitle(a.CatalogTitle(), a.CatalogHint())
				ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
					for _, m := range openFilms {
						m := m
						components.PosterCardWidth(m, 170, func(id string) {
							if openDetail != nil {
								openDetail(id)
								return
							}
							a.OpenDetail(id)
						})
					}
				})
				if classics := a.ClassicFilms(); len(classics) > 0 {
					components.SectionTitle("公版经典", fmt.Sprintf("%d 部 · 默片与早期电影", len(classics)))
					ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
						for _, m := range classics {
							m := m
							components.PosterCardWidth(m, 170, func(id string) {
								if openDetail != nil {
									openDetail(id)
									return
								}
								a.OpenDetail(id)
							})
						}
					})
				}
			})
		})
	})
}

func mobileHero(a *app.App, openDetail func(string)) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(10), s.Radius(24), s.Background(theme.Surface), s.BorderWidth(1), s.BorderColor(theme.Edge)).Children(func() {
		components.Cover(a.Featured, 318, 179)
		ui.Text(a.Featured.Badge).Style(theme.Badge)
		ui.Text(a.Featured.Title).Style(s.Of(s.FontSize(32), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text(a.Featured.Subtitle).Style(theme.Small)
		ui.Text(a.Featured.Overview).Style(theme.Body)
		ui.Row().Style(s.Gap(10)).Children(func() {
			components.ActionButton("播放正片", func() {
				a.OpenPlayer(a.Featured.ID)
			}, true)
			components.ActionButton("详情", func() {
				if openDetail != nil {
					openDetail(a.Featured.ID)
					return
				}
				a.OpenDetail(a.Featured.ID)
			}, false)
		})
	})
}

func MobileRank(a *app.App, openPlayer func(string)) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Background(theme.Bg)).Children(func() {
		ui.Text("开放电影").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text("Blender 基金会 · 官方开放授权").Style(theme.Small)
		for i, item := range a.Ranking {
			rank := i + 1
			item := item
			components.RankCardWidth(rank, item, 358, openPlayer)
		}
	})
}

func MobileDetail(a *app.App, openPlayer func(string)) {
	m := a.CurrentMedia()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(14), s.Background(theme.Bg)).Children(func() {
		components.Cover(m, 358, 201)
		ui.Text(m.Title).Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text(m.Subtitle).Style(theme.Body)
		ui.Text(mediaSourceLine(m)).Style(theme.Score)
		ui.Text(m.Overview).Style(theme.Body)
		ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
			for _, src := range a.Sources {
				src := src
				components.SourcePill(src, func() bool { return a.Source.Get() == src.ID }, func() { a.SetSource(src.ID) })
			}
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			components.ActionButton(a.PlayLabel(), func() {
				if openPlayer != nil {
					openPlayer(m.ID)
				} else {
					a.OpenPlayer(m.ID)
				}
			}, true)
		})
		components.SectionTitle("选集", a.EpisodeHint())
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			for _, ep := range a.CurrentEpisodes() {
				ep := ep
				components.EpisodeButton(ep, func() bool { return a.Player.Episode.Get() == ep.Number }, func() {
					if openPlayer != nil {
						a.Player.Episode.Set(ep.Number)
						openPlayer(m.ID)
					} else {
						a.OpenEpisode(m.ID, ep.Number)
					}
				})
			}
		})
	})
}

func MobilePlayer(a *app.App) {
	m := a.CurrentMedia()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Background(theme.Bg)).Children(func() {
		ui.Text("正在播放 · " + m.Title).Style(s.Of(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Box().Style(s.Width(s.Fill), s.Height(220), s.Padding(8), s.Radius(18), s.Background(s.Hex("#05060F")), s.BorderWidth(1), s.BorderColor(theme.Edge)).Children(func() {
			ui.Dynamic(func() {
				_ = a.VideoEpoch.Get()
				if a.Video != nil {
					ui.Video(a.Video).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(12))
				} else {
					ui.Text("视频解码器不可用").Style(s.Of(theme.Small, s.TextAlign(s.Center)))
				}
			})
		})
		ui.Text(func() string { return a.EpisodeLabel() }).Style(theme.Body)
		ui.Box().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10), s.Radius(16), s.Background(theme.Surface)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("进度 %s · %s", fmtPercent(a.ProgressRatio()), app.FormatRuntime(int(a.CurrentDuration())))
			}).Style(theme.Small)
			ui.Box().Style(s.Width(s.Fill), s.Height(5), s.Radius(3), s.Background(theme.Edge)).Children(func() {
				ui.Box().Style(s.Width(func() s.Length {
					return s.Percent(float32(100 * a.ProgressRatio()))
				}), s.Height(5), s.Radius(3), s.Background(theme.Neon))
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				components.TogglePlayButton(a.Player.Playing, a.TogglePlay)
				if a.HasMultipleEpisodes() {
					components.ActionButton("下一集", a.NextEpisode, false)
				}
				components.ActionButton("保存进度", a.SavePlayerProgress, false)
			})
		})
		components.SectionTitle("选集", a.EpisodeHint())
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			for _, ep := range a.CurrentEpisodes() {
				ep := ep
				components.EpisodeButton(ep, func() bool { return a.Player.Episode.Get() == ep.Number }, func() { a.PlayEpisode(ep.Number) })
			}
		})
	})
}

func fmtPercent(ratio float64) string {
	return fmt.Sprintf("%.0f%%", ratio*100)
}

func MobileMine(a *app.App, openSources func()) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Background(theme.Bg)).Children(func() {
		ui.Text("总裁").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text("VIP · 2027-03 到期").Style(theme.Badge)
		components.Notice(a.Notice)
		components.SectionTitle("我的片源", "管理")
		components.ActionButton("片源管理", func() {
			if openSources != nil {
				openSources()
				return
			}
			a.OpenSources()
		}, false)
		components.ActionButton("刷新片库", a.RefreshCatalog, false)
		components.ActionButton("同步进度", a.PullSync, false)
		for _, src := range a.Sources {
			ui.Text(fmt.Sprintf("%s · %s", src.Name, src.Status)).Style(theme.Body)
		}
		components.SectionTitle("设置", "")
		ui.Text("播放 · 使用系统原生播放器").Style(theme.Body)
		ui.Text("片源凭据 · 仅保存在本机").Style(theme.Body)
	})
}

func MobileSources(a *app.App) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(10), s.Background(theme.Bg)).Children(func() {
		ui.Text("片源管理").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text(func() string { return "当前片源：" + a.SourceName(a.Source.Get()) }).Style(theme.Small)
		components.SectionTitle("添加片源", "凭据写入系统钥匙串")
		ui.Select(a.NewSourceKind, []string{"Emby", "Jellyfin", "WebDAV", "本地"}).Style(s.Width(s.Fill))
		ui.TextInput(a.NewSourceName).Placeholder("名称").Label("片源名称").Style(s.Width(s.Fill))
		ui.TextInput(a.NewSourceURL).Placeholder("地址或本地目录").Label("片源地址").Style(s.Width(s.Fill))
		ui.TextInput(a.NewSourceUsername).Placeholder("用户 ID / 用户名").Label("用户名").Style(s.Width(s.Fill))
		ui.TextInput(a.NewSourceSecret).Placeholder("Token / 密码").Label("Token密码").Style(s.Width(s.Fill))
		components.ActionButton("添加片源", a.AddSource, true)
		if len(a.Configured) > 0 {
			components.SectionTitle("已配置", "")
			for _, cfg := range a.Configured {
				cfg := cfg
				ui.Row().Style(s.Width(s.Fill), s.Padding(10), s.Radius(12), s.Background(theme.Surface2), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(cfg.Name).Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
						ui.Text(cfg.Kind + " · " + cfg.URL).Style(theme.Small)
						ui.Text(func() string {
							status := cfg.Status
							if status == "" {
								status = "未检测"
							}
							if cfg.LatencyMS > 0 {
								status += fmt.Sprintf(" · %dms", cfg.LatencyMS)
							}
							return status
						}).Style(theme.Small)
					})
					components.ActionButton("编辑", func() { a.BeginEditSource(cfg) }, false)
					components.ActionButton("删除", func() { a.DeleteSource(cfg.Kind) }, false)
				})
			}
		}
		for _, src := range a.Sources {
			src := src
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(4), s.Radius(14), s.Background(theme.Surface2), s.BorderWidth(1), s.BorderColor(theme.Edge)).Children(func() {
				ui.Text(src.Name).Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
				ui.Text(func() string {
					count := ""
					if src.LibraryCount > 0 {
						count = fmt.Sprintf(" · %d 部", src.LibraryCount)
					}
					if src.ID == a.Source.Get() {
						return src.Status + " · 当前使用" + count
					}
					return src.Status + count
				}).Style(theme.Small)
				components.ActionButton("切换并拉取", func() { a.SetSource(src.ID) }, src.ID == a.Source.Peek())
			})
		}
		components.ActionButton("刷新状态", a.RefreshSourceHealth, false)
	})
}

func MobilePlaceholder(title, body string) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(10), s.Background(theme.Bg)).Children(func() {
		ui.Text(title).Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		ui.Text(body).Style(theme.Body)
	})
}

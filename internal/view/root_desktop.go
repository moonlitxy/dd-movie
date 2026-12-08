//go:build darwin || windows || linux || (js && wasm)

package view

import (
	"context"
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
	"github.com/moonlitxy/dd-movie/internal/components"
	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/theme"
)

func Run(a *app.App) error {
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "DayDay",
			Width:     1280,
			Height:    800,
			MinWidth:  1024,
			MinHeight: 700,
			StateKey:  "main",
			Content:   ui.View(func() { DesktopPage(a) }),
		})
		if a.Sync != nil {
			go func() {
				remote, ok, err := a.Sync.Pull(context.Background(), a.Selected.Peek())
				if err != nil || !ok {
					return
				}
				win.Update(func() { a.ApplySync(remote) })
			}()
		}
	})
	return mygo.App.Run()
}

func DesktopPage(a *app.App) {
	ui.Row().Style(theme.Page).Children(func() {
		desktopSidebar(a)
		ui.Box().Style(theme.Content).Children(func() {
			desktopHeader(a)
			components.Notice(a.Notice)
			ui.Dynamic(func() {
				_ = a.CatalogEpoch.Get()
				desktopRoute(a)
			})
		})
	})
}

func desktopRoute(a *app.App) {
	switch a.Route.Get() {
	case app.PageDetail:
		desktopDetail(a)
	case app.PagePlayer:
		desktopPlayer(a)
	case app.PageRank:
		desktopRank(a)
	case app.PageSearch:
		desktopSearch(a)
	case app.PageLibrary:
		desktopLibrary(a)
	case app.PageMine:
		desktopMine(a)
	case app.PageSources:
		desktopSources(a)
	default:
		desktopHome(a)
	}
}

func desktopHome(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(20)).Children(func() {
		desktopHero(a)
		if len(a.Continue) > 0 {
			components.SectionTitle("继续观看", "全部记录")
			ui.Row().Style(s.Gap(16)).Children(func() {
				for _, item := range a.Continue {
					item := item
					components.ContinueCard(item, a.OpenDetail)
				}
			})
		}
		openFilms := a.OpenFilms()
		components.SectionTitleLink(a.CatalogTitle(), a.CatalogHint(), "查看全部", func() {
			a.SelectNav(app.NavSeries)
		})
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
			for _, m := range openFilms {
				m := m
				components.PosterCard(m, a.OpenDetail)
			}
		})
		if classics := a.ClassicFilms(); len(classics) > 0 {
			components.SectionTitleLink("公版经典", fmt.Sprintf("%d 部 · 1920s–1960s", len(classics)), "查看全部", func() {
				a.SelectNav(app.NavSeries)
			})
			ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
				for _, m := range classics {
					m := m
					components.PosterCard(m, a.OpenDetail)
				}
			})
		}
	})
}

func desktopSidebar(a *app.App) {
	ui.Column().Style(theme.SidebarS).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(10)).Children(func() {
			ui.Text("D").Style(s.Of(s.Width(30), s.Height(30), s.Radius(9), s.Background(theme.Neon), s.TextColor(theme.Bg), s.FontWeight(s.Bold), s.TextAlign(s.Center)))
			ui.Text("DayDay").Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
		})
		for _, item := range a.NavItems {
			item := item
			components.NavButton(item.Label, func() bool {
				return a.Nav.Get() == item.ID
			}, func() { a.SelectNav(item.ID) })
		}
		ui.Spacer()
		ui.Column().Style(s.Padding(12), s.Gap(4), s.Radius(14), s.Background(theme.Surface2)).Children(func() {
			ui.Text("总裁").Style(s.Of(theme.Body, s.TextColor(theme.Text1), s.FontWeight(s.Bold)))
			ui.Text("VIP · 跨端接力已开启").Style(theme.Small)
		})
	})
}

func desktopHeader(a *app.App) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			ui.Text("今晚看什么").Style(theme.Title)
			ui.Text("桌面端 · MyGo Native UI").Style(theme.Small)
		})
		ui.TextInput(a.Search).Placeholder("搜索片名").Label("搜索").Style(s.Width(260))
		components.ActionButton("打开搜索", a.OpenSearch, false)
		components.ActionButton("刷新片库", a.RefreshCatalog, false)
	})
}

func desktopHero(a *app.App) {
	ui.Row().Style(theme.Hero, s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(12)).Children(func() {
			ui.Text(a.Featured.Badge).Style(theme.Badge)
			ui.Text(a.Featured.Title).Style(s.Of(s.FontSize(48), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
			ui.Text(a.Featured.Subtitle).Style(theme.Body)
			ui.Text(a.Featured.Overview).Style(theme.Body)
			ui.Row().Style(s.Gap(10)).Children(func() {
				components.ActionButton("播放正片", func() { a.OpenPlayer(a.Featured.ID) }, true)
			})
		})
		ui.Column().Style(s.Width(320), s.Gap(8)).Children(func() {
			components.Cover(a.Featured, 320, 180)
			ui.Text(mediaSourceLabel(a.Featured)).Style(theme.Score)
			components.ActionButton("查看详情", func() { a.OpenDetail(a.Featured.ID) }, false)
		})
	})
}

func desktopDetail(a *app.App) {
	m := a.CurrentMedia()
	ui.ScrollView().Style(s.Grow(1), s.Gap(18)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			components.ActionButton("返回", a.GoBackFromDetail, false)
			ui.Text(m.Title).Style(theme.Title)
		})
		ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
			components.Cover(m, 320, 180)
			ui.Column().Style(s.Grow(1), s.Gap(12)).Children(func() {
				ui.Text(m.Title).Style(s.Of(s.FontSize(36), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
				ui.Text(m.Subtitle).Style(theme.Body)
				ui.Text(mediaSourceLine(m)).Style(theme.Score)
				ui.Text(m.Overview).Style(theme.Body)
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					for _, src := range a.Sources {
						src := src
						components.SourcePill(src, func() bool {
							return a.Source.Get() == src.ID
						}, func() { a.SetSource(src.ID) })
					}
				})
				ui.Row().Style(s.Gap(10)).Children(func() {
					components.ActionButton(a.PlayLabel(), func() {
						a.OpenPlayer(m.ID)
					}, true)
				})
			})
		})
		components.SectionTitle("选集", a.EpisodeHint())
		ui.Row().Style(s.Wrap(true), s.Gap(10)).Children(func() {
			for _, ep := range a.CurrentEpisodes() {
				ep := ep
				components.EpisodeButton(ep, func() bool {
					return a.Player.Episode.Get() == ep.Number
				}, func() {
					a.OpenEpisode(m.ID, ep.Number)
				})
			}
		})
	})
}

func desktopPlayer(a *app.App) {
	m := a.CurrentMedia()
	ui.ScrollView().Style(s.Grow(1), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			components.ActionButton("返回", func() { a.OpenDetail(a.Selected.Peek()) }, false)
			ui.Text("正在播放 · " + m.Title).Style(theme.Section)
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(300), s.Padding(16), s.Gap(12), s.Radius(24), s.Background(s.Hex("#05060F")), s.BorderWidth(1), s.BorderColor(theme.Edge)).Children(func() {
			ui.Dynamic(func() {
				_ = a.VideoEpoch.Get()
				if a.Video != nil {
					ui.Video(a.Video).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(16))
				} else {
					ui.Spacer()
					ui.Text("正在加载片源…").Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1), s.TextAlign(s.Center)))
					ui.Text("使用系统原生播放器加载公开片源").Style(s.Of(theme.Small, s.TextAlign(s.Center)))
					ui.Spacer()
				}
			})
		})
		ui.Text(func() string { return a.EpisodeLabel() }).Style(theme.Body)
		ui.Text(func() string {
			return "片源：" + a.SourceName(a.Source.Get())
		}).Style(theme.Small)
		ui.Box().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Radius(18), s.Background(theme.Surface)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("%.0f%% · %s", a.ProgressRatio()*100, app.FormatRuntime(int(a.CurrentDuration())))
			}).Style(theme.Body)
			ui.Box().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(theme.Edge)).Children(func() {
				ui.Box().Style(s.Width(func() s.Length {
					return s.Percent(float32(100 * a.ProgressRatio()))
				}), s.Height(6), s.Radius(3), s.Background(theme.Neon))
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				components.TogglePlayButton(a.Player.Playing, a.TogglePlay)
				if a.HasMultipleEpisodes() {
					components.ActionButton("下一集", a.NextEpisode, false)
				}
				components.ActionButton("保存进度", a.SavePlayerProgress, false)
			})
		})
		components.SectionTitle("选集", a.EpisodeHint())
		ui.Row().Style(s.Wrap(true), s.Gap(10)).Children(func() {
			for _, ep := range a.CurrentEpisodes() {
				ep := ep
				components.EpisodeButton(ep, func() bool {
					return a.Player.Episode.Get() == ep.Number
				}, func() { a.PlayEpisode(ep.Number) })
			}
		})
	})
}

func desktopRank(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(16)).Children(func() {
		components.SectionTitle("开放电影", "Blender 官方频道 · 在线更新")
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
			for i, item := range a.Ranking {
				rank := i + 1
				item := item
				components.RankCard(rank, item, a.OpenPlayer)
			}
		})
	})
}

func desktopSearch(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(16)).Children(func() {
		components.SectionTitle("检索", "电影、短片与片源")
		ui.Text("当前关键词").Style(theme.Small)
		ui.Text(a.Search).Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(theme.Text1)))
		results := a.SearchResults()
		ui.Textf("找到 %d 个结果", len(results)).Style(theme.Small)
		if len(results) == 0 {
			ui.Text("没有找到匹配内容").Style(theme.Body)
			return
		}
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
			for _, m := range results {
				m := m
				components.PosterCard(m, a.OpenDetail)
			}
		})
	})
}

func desktopLibrary(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(14)).Children(func() {
		components.SectionTitle("我的片库", "继续观看与全部影片")
		if len(a.Continue) == 0 {
			ui.Text("还没有观看记录，去首页选一部开放电影吧").Style(theme.Body)
		} else {
			for _, item := range a.Continue {
				item := item
				components.ContinueCard(item, a.OpenDetail)
			}
		}
		components.SectionTitle("全部影片", fmt.Sprintf("%d 部", len(a.Catalog)))
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(func() {
			for _, m := range a.Catalog {
				m := m
				components.PosterCard(m, a.OpenDetail)
			}
		})
	})
}

func desktopMine(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(14)).Children(func() {
		components.SectionTitle("我的", "VIP · 跨端接力已开启")
		components.Notice(a.Notice)
		components.SectionTitle("我的片源", "管理")
		components.ActionButton("片源管理", a.OpenSources, false)
		components.ActionButton("刷新片库", a.RefreshCatalog, false)
		components.ActionButton("同步进度", a.PullSync, false)
		for _, src := range a.Sources {
			ui.Text(fmt.Sprintf("%s · %s", src.Name, src.Status)).Style(s.Of(theme.Body, s.Padding(12), s.Radius(12), s.Background(theme.Surface2)))
		}
		components.SectionTitle("设置", "")
		for _, line := range []string{"播放与跳过 · 使用系统播放器", "片源凭据 · 仅保存在本机"} {
			ui.Text(line).Style(theme.Body)
		}
	})
}

func desktopSources(a *app.App) {
	ui.ScrollView().Style(s.Grow(1), s.Gap(12)).Children(func() {
		ui.Text("片源管理").Style(theme.Title)
		ui.Text(func() string {
			return "当前片源：" + a.SourceName(a.Source.Get())
		}).Style(theme.Body)
		components.SectionTitle("添加片源", "凭据写入系统钥匙串")
		ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.End)).Children(func() {
			ui.Select(a.NewSourceKind, []string{"Emby", "Jellyfin", "WebDAV", "本地"}).Style(s.Width(120))
			ui.TextInput(a.NewSourceName).Placeholder("名称").Label("片源名称").Style(s.Width(160))
			ui.TextInput(a.NewSourceURL).Placeholder("地址或本地目录").Label("片源地址").Style(s.Width(280))
			ui.TextInput(a.NewSourceUsername).Placeholder("用户 ID / 用户名").Label("用户名").Style(s.Width(140))
			ui.TextInput(a.NewSourceSecret).Placeholder("Token / 密码").Label("Token密码").Style(s.Width(180))
			components.ActionButton("添加片源", a.AddSource, true)
		})
		if len(a.Configured) > 0 {
			components.SectionTitle("已配置", "删除后回退到内置片源")
			for _, cfg := range a.Configured {
				cfg := cfg
				ui.Row().Style(s.Width(s.Fill), s.Padding(12), s.Radius(14), s.Background(theme.Surface2), s.Align(s.Center)).Children(func() {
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
		components.SectionTitle("当前片源", "刷新状态或设为当前")
		for _, src := range a.Sources {
			src := src
			ui.Row().Style(s.Width(s.Fill), s.Padding(14), s.Radius(16), s.Background(theme.Surface2), s.BorderWidth(1), s.BorderColor(theme.Edge), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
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
				})
				components.ActionButton("切换并拉取", func() { a.SetSource(src.ID) }, src.ID == a.Source.Peek())
			})
		}
		ui.Row().Style(s.Gap(10)).Children(func() {
			components.ActionButton("刷新状态", a.RefreshSourceHealth, false)
			components.ActionButton("返回我的", func() { a.SelectNav(app.NavMine) }, false)
		})
	})
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func sourceMode(m domain.Media) string {
	switch m.Source {
	case "local":
		return "本地文件"
	case "webdav":
		return "WebDAV"
	case "emby":
		return "Emby"
	case "jellyfin":
		return "Jellyfin"
	case "horcine":
		return "HorsCiné"
	}
	if m.Fast {
		return "快速镜像"
	}
	return "官方原片 · 可能较慢"
}

func mediaSourceLabel(m domain.Media) string {
	mode := sourceMode(m)
	label := "来源 " + mode
	if m.Score != "" && m.Score != mode {
		label += " · " + m.Score
	}
	if m.PosterURL != "" {
		label += " · 封面在线抓取"
	}
	return label
}

func mediaSourceLine(m domain.Media) string {
	mode := sourceMode(m)
	line := "片源 " + mode
	if m.Score != "" && m.Score != mode {
		line += " · " + m.Score
	}
	return line
}

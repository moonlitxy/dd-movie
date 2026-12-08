//go:build ios || android

package view

import (
	"context"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/moonlitxy/dd-movie/internal/app"
)

func Run(a *app.App) error {
	mygo.App.WhenReady(func() {
		var home, rank, mine *mygo.Window
		home = mygo.NewWindow(mygo.WindowOptions{
			Title:  "首页",
			Hidden: true,
			Content: ui.View(func() {
				MobileHome(a, func(id string) { pushDetail(home, a, id) }, func() { pushSearch(home, a) })
			}),
		})
		series := mygo.NewWindow(mygo.WindowOptions{
			Title:  "片库",
			Hidden: true,
			Content: ui.View(func() {
				MobileLibrary(a, func(id string) { pushDetail(series, a, id) })
			}),
		})
		rank = mygo.NewWindow(mygo.WindowOptions{
			Title:  "排行",
			Hidden: true,
			Content: ui.View(func() {
				MobileRank(a, func(id string) { pushPlayer(rank, a, id) })
			}),
		})
		library := mygo.NewWindow(mygo.WindowOptions{
			Title:   "片单",
			Hidden:  true,
			Content: ui.View(func() { MobilePlaceholder("片单", "收藏、追剧与跨端进度") }),
		})
		mine = mygo.NewWindow(mygo.WindowOptions{
			Title:  "我的",
			Hidden: true,
			Content: ui.View(func() {
				MobileMine(a, func() { pushSources(mine, a) })
			}),
		})

		if _, err := mygo.NewTabs(
			mygo.TabItem{Title: "首页", Symbol: "house", Window: home},
			mygo.TabItem{Title: "片库", Symbol: "film", Window: series},
			mygo.TabItem{Title: "排行", Symbol: "chart.bar", Window: rank},
			mygo.TabItem{Title: "片单", Symbol: "bookmark", Window: library},
			mygo.TabItem{Title: "我的", Symbol: "person", Window: mine},
		); err != nil {
			log.Fatal(err)
		}
		if a.Sync != nil {
			go func() {
				remote, ok, err := a.Sync.Pull(context.Background(), a.Selected.Peek())
				if err != nil || !ok {
					return
				}
				home.Update(func() { a.ApplySync(remote) })
			}()
		}
	})
	return mygo.App.Run()
}

func pushDetail(parent *mygo.Window, a *app.App, id string) {
	a.OpenDetail(id)
	var detail *mygo.Window
	detail = mygo.NewWindow(mygo.WindowOptions{
		Title:              "详情",
		Hidden:             true,
		HideTabsWhenPushed: true,
		Content: ui.View(func() {
			MobileDetail(a, func(id string) { pushPlayer(detail, a, id) })
		}),
	})
	parent.Push(detail)
}

func pushPlayer(parent *mygo.Window, a *app.App, id string) {
	a.OpenPlayer(id)
	parent.Push(mygo.NewWindow(mygo.WindowOptions{
		Title:              "播放",
		Hidden:             true,
		HideTabsWhenPushed: true,
		Content:            ui.View(func() { MobilePlayer(a) }),
	}))
}

func pushSources(parent *mygo.Window, a *app.App) {
	a.OpenSources()
	parent.Push(mygo.NewWindow(mygo.WindowOptions{
		Title:              "片源管理",
		Hidden:             true,
		HideTabsWhenPushed: true,
		Content:            ui.View(func() { MobileSources(a) }),
	}))
}

func pushSearch(parent *mygo.Window, a *app.App) {
	a.OpenSearch()
	parent.Push(mygo.NewWindow(mygo.WindowOptions{
		Title:              "搜索",
		Hidden:             true,
		HideTabsWhenPushed: true,
		Content:            ui.View(func() { MobileSearch(a) }),
	}))
}

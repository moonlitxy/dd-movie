# DayDay 双端影视 · Native UI 技术架构与设计方案

## 1. 结论

本项目采用 **MyGo 原生 UI + Go**：

- MyGo：桌面 / 移动应用框架。
- Go：全部业务逻辑、片源适配、播放控制、进度、搜索、设置和同步。
- UI：使用 MyGo `ui`、`style`、`ui/mobile` 在 Go 中直接构建。
- 不使用 React。
- 不使用 HTML / CSS / JavaScript。
- 不使用 Vite / Bun / Node 前端构建。
- 不使用 WebView。
- 不使用 MyGo typed IPC 生成客户端。

MyGo 官方仓库：
https://github.com/egoist/mygo

本轮只做：

- macOS / Windows / Linux 桌面端
- iOS / Android 手机 App 端

本轮不做：

- TV / PC 大屏端
- 浏览器公网站点
- React / Vue / Svelte
- Next.js / Vite / Bun 前端工程
- WebView 播放器

## 2. 为什么适合 Native UI

MyGo 原生 UI 的能力与本项目匹配：

- 视图是 Go 函数，元素由 MyGo 在 GPU 上绘制。
- 不启动 WebView，内存占用和启动速度更可控。
- 支持 Row / Column / Grid / Scroll 等布局。
- 支持按钮、文本、图片、列表、输入框、弹层、导航等组件。
- 支持信号、派生状态、条件渲染和列表渲染。
- 支持 SVG 图标、动画、屏幕阅读器。
- 支持 macOS / Windows / Linux / iOS / Android。
- 可用官方 Glass 插件实现玻璃拟态。
- 可用 `ui/netimage` 加载远程海报。
- 可用 MyGo SQLite 插件做本地数据库。

需要注意：

- 原生 UI 不是 CSS，设计稿需要通过 Go 样式和布局重建。
- 视频播放能力必须在 M0 做真实平台验证。
- HLS、字幕、音轨、画中画、后台播放不能直接假定与浏览器 `hls.js` 等价。
- 如果原生 Video 不支持 HLS，需要单独设计播放后端或混合窗口方案。

## 3. 总体架构

```text
┌──────────────────────────────────────────────────────────────┐
│                    MyGo Native UI（Go）                      │
│  Desktop Root                     Mobile Root                 │
│  Sidebar + Router                 Tabs + Stack                │
│  Home / Detail / Player           Home / Detail / Player      │
│  Rank / Search / Library          Rank / Search / Mine        │
└───────────────────────────┬──────────────────────────────────┘
                            │ 直接 Go 调用
┌───────────────────────────┴──────────────────────────────────┐
│                         Go Core                               │
│ Catalog · Search · Library · Playback · Progress · Settings   │
│ SourceManager · Sync · Download · Diagnostics                 │
└─────────────┬───────────────────────────────┬─────────────────┘
              │                               │
      Source Adapters                    Persistence
      Mock / Emby / Jellyfin             SQLite
      WebDAV / Local                    Files / Secrets
              │
      Native Video / Playback Backend
```

关键点：

- UI 与业务在同一个 Go 进程内，直接函数调用。
- 不需要 IPC，不需要 HTTP API，不需要生成 TypeScript 客户端。
- 片源凭据只存在 Go 内存 / SQLite / 系统密钥中。
- 前端不存在的“前端泄密面”被彻底移除。

## 4. 双端形态

### 4.1 桌面端

- 单窗口，默认 `1280 × 800`，可最大化。
- 左侧竖向玻璃导航。
- 右侧内容区。
- 顶部状态 / 搜索 / 用户入口。
- 页面：首页、详情、播放、排行榜、检索、片单、片源设置。
- 使用 `ui.Router` 或页面状态信号管理页面栈。
- 鼠标、键盘、触控板均可操作。

### 4.2 手机端

- iOS / Android，参考 `390 × 844`。
- 顶层使用 MyGo 原生 Tabs：
  - 首页
  - 剧集
  - 排行
  - 片单
  - 我的
- 详情页和播放页使用 `Window.Push` 压栈。
- 详情页 / 播放页可 `HideTabsWhenPushed: true` 隐藏 TabBar。
- 保留 iOS 左滑返回、Android 返回键。
- 列表底部适配系统安全区。
- 详情页选集与底部栏至少 16px 间距。

原生 Tabs 与设计稿的霓虹 TabBar 可能有视觉差异。优先级：

1. 系统返回手势和平台一致性
2. 视觉接近设计稿
3. 如果必须 1:1 复刻，改用 `ui/mobile.BottomBar` 自定义，但必须在 M0 验证返回手势

## 5. 目录结构

使用 MyGo 原生 UI 模板，根目录只有 Go 工程，没有前端目录：

```text
.
├── mygo.json                   应用配置
├── go.mod
├── go.sum
├── cmd/
│   └── dayday/
│       └── main.go             MyGo 应用入口
├── tests/                      所有测试集中在这里
│   ├── desktop_test.go
│   ├── mobile_test.go
│   └── render_test.go
├── internal/
│   ├── domain/                 领域模型
│   ├── app/                    用例服务
│   ├── source/                 片源适配器
│   ├── playback/               播放编排
│   ├── progress/               进度与续播
│   ├── library/                片单与追剧
│   ├── settings/               设置与密钥
│   ├── store/                  SQLite / 文件
│   ├── theme/                  颜色、字号、间距、样式
│   ├── components/             可复用原生 UI 组件
│   └── view/
│       ├── root_desktop.go     桌面入口（build tag）
│       ├── root_mobile.go      手机入口（build tag）
│       └── mobile_pages.go     手机页面（可在桌面测试中渲染）
├── resources/
│   └── icon.png
├── docs/
└── design/                     本地视觉参考，禁止提交
```

Build tags：

```go
//go:build darwin || windows || linux

//go:build ios || android
```

`cmd/dayday/main.go` 只做公共初始化，然后调用 `view.Run(app.New())`。

## 6. Native UI 设计系统

### 6.1 颜色

```go
const (
    Bg0       = "#0A0C22"
    Bg1       = "#0C0F2E"
    Bg2       = "#130B2E"
    Neon      = "#C6FF3D"
    Text1     = "#F4F5FA"
    Text2     = "#A9AFCB" // 视觉上约 66% 白
    Text3     = "#6F7594" // 视觉上约 42% 白
)
```

### 6.2 字阶

| 用途 | 字号 |
|---|---|
| Hero 标题 | 40–56 |
| 页面标题 | 28 |
| 区块标题 | 20 |
| 卡片标题 | 16 |
| 正文 | 14 |
| 辅助文字 | 12 |
| 角标 | 10–11 |

### 6.3 间距与圆角

- 8px 网格。
- 卡片内边距 16–24。
- 卡片圆角 16–28。
- 胶囊圆角 = 高度 / 2。
- 页面左右边距：桌面 32–48，手机 16–20。

### 6.4 玻璃

优先使用 MyGo 官方 Glass 插件：

- 桌面和手机统一玻璃质感。
- 卡片使用半透明表面 + 描边 + 高光。
- 不堆叠过多层玻璃，避免低端设备掉帧。
- 如果 Glass 插件在某个平台不可用，回退到纯色半透明表面。

### 6.5 组件

在 `internal/components` 中实现：

- `GlassPanel`
- `NeonButton`
- `GhostButton`
- `PosterCard`
- `Score`
- `MetaRow`
- `SourcePill`
- `EpisodeCard`
- `SectionHeader`
- `ProgressBar`
- `PlayerControls`
- `Sidebar`
- `MobileTabBar`（仅在不用原生 Tabs 时）

组件只接收数据和信号，不直接访问片源或数据库。

## 7. 状态模型

MyGo 原生 UI 使用信号：

- `ui.NewSignal`
- `ui.NewMemo`
- `ui.For`
- `ui.Show`
- `ui.Dynamic`

建议状态分层：

```go
type App struct {
    // 导航
    Route *ui.Signal[Route]

    // 数据
    Home    *ui.Signal[HomeFeed]
    Detail  *ui.Signal[MediaDetail]
    Search  *ui.Signal[SearchResult]
    Library *ui.Signal[[]LibraryItem]

    // 播放器
    Player *PlayerState

    // 服务
    Catalog  *app.CatalogService
    Sources  *app.SourceService
    Playback *app.PlaybackService
    Progress *app.ProgressService
}
```

规则：

- 视图只运行一次，状态变化通过信号驱动属性更新。
- 不要在视图函数里做阻塞 IO。
- 异步加载使用 `ui.NewAsync` 或 goroutine + `win.Update`。
- 错误通过信号表达，不在 UI 里 panic。

## 8. 页面设计

### 8.1 桌面端

页面：

1. 首页 `/web`
2. 详情 `/web/detail/{id}`
3. 播放 `/web/player/{id}`
4. 排行榜 `/web/rank`
5. 检索 `/web/search`
6. 片单 `/web/library`
7. 片源设置 `/web/sources`

布局：

- 左侧 104–120px 导航。
- 顶部搜索和状态。
- 主内容区 Hero + 信息卡 + 横向轨道。
- 详情页：左侧大图 / 右侧信息 + 片源胶囊 + 选集网格。
- 播放页：全窗口视频 + 浮动控制条 + 右侧选集抽屉。

### 8.2 手机端

页面：

1. 首页
2. 详情
3. 播放
4. 排行
5. 检索
6. 我的 / 片单
7. 片源设置

布局：

- 首页：Hero + 继续观看 + 热播。
- 详情：Hero + 信息卡 + 播放按钮 + 操作行 + 片源 + 选集。
- 播放：视频 + 控制条 + 选集列表。
- 我的：用户卡 + 接力 + 片源 + 设置。

硬性要求：

- 选集与 TabBar 至少 16px。
- 列表最后一项在 TabBar 上方结束。
- 不出现按钮溢出卡片。
- 不出现评分压相邻标题。

## 9. 播放方案

### 9.1 首选

使用 MyGo 原生 UI 的 Video 组件。

M0 必须验证：

- macOS / Windows / Linux
- iOS / Android
- MP4
- HLS（如果片源使用）
- 字幕
- 多音轨
- 全屏
- 进度回调
- 播放失败回调
- 后台播放 / 音频焦点

### 9.2 回退

如果原生 Video 不支持 HLS 或字幕：

1. 优先寻找 MyGo 官方插件或底层平台能力。
2. 仍不支持时，增加一个仅用于播放的 WebView 窗口，使用 `hls.js`。
3. 但不能把整个应用改回 WebView；只允许播放器作为混合窗口。
4. 该回退必须在方案评审后启用。

### 9.3 播放服务

```go
type PlaybackService interface {
    Plan(ctx context.Context, req PlaybackRequest) (StreamPlan, error)
    ReportProgress(ctx context.Context, p WatchProgress) error
    Resume(ctx context.Context, mediaID string) (WatchProgress, error)
    NextEpisode(ctx context.Context, mediaID, episodeID string) (*Episode, error)
}
```

`StreamPlan`：

```go
type StreamPlan struct {
    URL       string
    Protocol  string // mp4 | hls
    ExpiresAt time.Time
    Headers   map[string]string
    Subtitles []SubtitleTrack
    Audio     []AudioTrack
}
```

如果原生播放器需要本地 HTTP，使用 `127.0.0.1` 随机端口，带短期 token。

## 10. 片源适配

```go
type Adapter interface {
    ID() string
    Test(ctx context.Context) (SourceStatus, error)
    Libraries(ctx context.Context) ([]Library, error)
    Search(ctx context.Context, query string) ([]MediaItem, error)
    Detail(ctx context.Context, mediaID string) (MediaDetail, error)
    Episodes(ctx context.Context, mediaID string) ([]Episode, error)
    Resolve(ctx context.Context, mediaID, episodeID string) (ResolvedMedia, error)
}
```

实现顺序：

1. `PeerTubeAdapter`（自动发现 Blender 开放电影，已实现）
2. `PublicAdapter`（内置兜底片源，已实现）
3. `MockAdapter`
4. `LocalAdapter`
5. `EmbyAdapter`
6. `JellyfinAdapter`
7. `WebDAVAdapter`

规则：

- 凭据只存在 Go 侧。
- 超时、重试、错误分类必须统一。
- 本地路径必须 canonical 化。
- 不允许任意 URL 代理，防 SSRF。

## 11. 数据与持久化

SQLite 表：

- `media_sources`
- `media_cache`
- `episodes`
- `watch_progress`
- `library_items`
- `settings`
- `device_sessions`

文件：

- 海报缓存
- 字幕缓存
- 临时媒体分片

密钥：

- MyGo secrets / 系统钥匙串
- 不写入 SQLite 明文

## 12. 跨端同步

桌面与手机同步为可选增强：

- 本地优先，离线可用。
- 登录后同步进度和片单。
- 冲突按 `updatedAt` 最新写入优先。
- 记录 `deviceId`，支持“从手机继续”。

## 13. 安全

- 不在 UI 层保存密码、Token、Cookie。
- 日志不打印凭据和完整播放 URL。
- 本地媒体服务只监听 `127.0.0.1`。
- 本地媒体 URL 带短期 token。
- 自定义资源加载不执行第三方 HTML。
- 生产构建关闭调试能力。

## 14. 性能

- 原生 UI 不启动 WebView。
- 首屏只加载必要数据。
- 海报使用 `ui/netimage` 和缓存。
- 长列表使用原生虚拟列表。
- 选集网格按需构建。
- 播放进度上报节流 5–10 秒。
- 避免在视图构建期做阻塞 IO。
- 动画保持轻量，避免每帧重建视图。

## 15. 测试与验收

Go：

```bash
go test ./...
go vet ./...
```

MyGo：

```bash
go tool mygo dev
go tool mygo build
```

双端验收：

- 桌面 `1280 × 800`
- 手机 `390 × 844`
- 手机详情页选集不被 TabBar 遮挡
- 手机播放页控制条不遮挡选集
- 桌面详情页选集不为空
- 桌面检索评分不压标题
- 两端无布局裁切
- 播放失败可切换片源
- 断点续播可恢复

建议增加：

- `ui.NewTester` 做视图测试
- MyGo Automation 做端到端测试
- 真机验证 iOS / Android 视频播放

## 16. 里程碑

| 阶段 | 内容 | 产出 |
|---|---|---|
| M0 | MyGo native 脚手架、主题、组件、双端窗口骨架；验证 Video | 可运行双端空壳 |
| M1 | 桌面端六页 + 片源设置 | 桌面端完整浏览 |
| M2 | 手机端六页 + 原生 Tabs + 页面栈 | 手机 App 可运行 |
| M3 | Mock 片源、播放器、进度、续播 | 可播放演示内容 |
| M4 | Emby / Jellyfin / WebDAV / 本地适配 | 可接真实片源 |
| M5 | 同步、打包、签名、发布 | 双端交付 |

## 17. 风险

- MyGo 仍是 beta，需要锁定版本。
- 原生 Video 的 HLS / 字幕 / 音轨能力必须在 M0 验证。
- 原生 UI 的玻璃拟态与设计稿可能存在差异。
- 手机端原生 Tabs 不能 1:1 复刻网页 TabBar，需要接受平台化差异或改用自定义 BottomBar。
- 真实片源接入涉及鉴权、转码、带宽和版权，必须使用合法内容。

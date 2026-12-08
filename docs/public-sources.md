# 公开片源

DayDay 的片库来自 Blender 官方 PeerTube 频道 `blender_open_movies`，
启动时自动抓取标题、时长、简介和封面，不依赖账号、Token 或演示视频。
当前自动发现 16 部 Blender 开放电影，并内置 8 部公版经典长片，共 24 部。

## 自动抓取

- 片单：`https://video.blender.org/api/v1/video-channels/blender_open_movies/videos`
- 影片详情：`https://video.blender.org/api/v1/videos/{uuid}`
- 过滤规则：排除 Making Of、Teaser、Trailer、Showcase、访谈等幕后内容。
- 首页“刷新片库”会重新抓取；新片会自动进入片库。

## 播放镜像

Blender 主站的视频对象存储在部分网络下只有约 18KB/s。程序优先使用
`videos.domainepublic.net` 的 360p HLS 镜像（约 150–250KB/s），并按
标题与时长校验，避免匹配错片。以下影片还使用更高质量的可达源：

| 影片 | 高质量源 |
|---|---|
| Sintel | CloudFront HLS，1280×544 |
| Tears of Steel | Unified Streaming HLS，1680×750 |
| Big Buck Bunny | Mux HLS，1280×720 |
| Elephants Dream | Blender 官方 MOV，720×405 |

没有预置镜像的新片，会在首次播放时按标题和时长到快速镜像站自动搜索并缓存；
找不到镜像时回退到 Blender 官方原片。

## 公版经典

以下 8 部公版影片从 `videos.domainepublic.net` 自动加载封面与 HLS：

| 影片 | 年份 | 时长 |
|---|---|---|
| Nosferatu | 1922 | 61 分钟 |
| Sherlock Jr. | 1924 | 45 分钟 |
| Battleship Potemkin | 1925 | 64 分钟 |
| Steamboat Willie | 1928 | 8 分钟 |
| A Trip to the Moon | 1902 | 13 分钟 |
| The Kid | 1921 | 53 分钟 |
| The Little Shop of Horrors | 1960 | 72 分钟 |
| Night of the Living Dead | 1968 | 96 分钟 |

它们与 Blender 影片共用同一套自动封面、搜索、续播和播放流程。

## 用户自己的片源

除内置公开片库外，片源管理还支持：

- Emby
- Jellyfin
- WebDAV
- 本地目录

添加后可在详情页切换片源；凭据只写入本机钥匙串。

在“片源管理”点击“切换并拉取”后，程序会立即读取该片源的目录：

- 本地：扫描根目录的影片文件夹和散装视频文件。
- WebDAV：PROPFIND 读取一级目录和影片文件。
- Emby / Jellyfin：读取 `Items` 媒体库，电影自动生成“正片”，剧集按需加载选集。
- PeerTube：重新抓取 24 部开放影片。

首页会显示当前片源名称和实际影片数量；在线片库启动失败时保留内置片源，
并提示点击“刷新片库”重试。

## HorsCiné 免费在线

`videos.domainepublic.net` 上的 HorsCiné 自由电影频道公开约 304 部影片。
程序按热度取前 60 条并过滤预告、访谈、播客等，当前加载 55 部，
封面和 HLS 均来自同一快速镜像。

- 片源入口：“我的 → 片源管理 → HorsCiné 自由电影 → 切换并拉取”。
- 类型：公版经典、独立电影、纪录片和短片。
- 该频道为公开自由电影频道，未逐部做版权审计，建议仅本地测试使用。

## 封面

封面不打包进应用。片源数据里的 `PosterURL` 指向官方剧照或设定图，
界面用 `ui/netimage` 在运行时自动下载、淡入并缓存到磁盘；换片源或改
`PosterURL` 后，封面会随数据自动更新。

## 验证记录

2026-12-08 在本机网络下验证：

- 自动抓取 16 部影片，全部标记为快速镜像。
- 内置 8 部公版经典，片库共 24 部。
- 真实 MyGo 窗口播放 `SINGULARITY` 进入 `READY`，640×360。
- 真实 MyGo 窗口播放 `Nosferatu` 进入 `READY`，484×360，时长 1:00:36。
- HorsCiné 自动加载 55 部，真实播放 `LoL` 进入 `READY`，1280×720，57:10。
- 首页 24 张封面由 `netimage` 在启动后自动加载。
- `archive.org` 与 `upload.wikimedia.org` 在当前网络不可达，因此未采用。
- 实际播放使用 MyGo 原生播放器（macOS 为 AVFoundation）。

网络状态变化时，播放失败会显示在应用提示栏；片源地址集中在
`internal/source/public.go`，可直接替换或追加。

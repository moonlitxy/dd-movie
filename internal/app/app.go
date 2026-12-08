package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	myvideo "github.com/egoist/mygo/ui/video"
	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/playback"
	"github.com/moonlitxy/dd-movie/internal/progress"
	"github.com/moonlitxy/dd-movie/internal/settings"
	"github.com/moonlitxy/dd-movie/internal/source"
	"github.com/moonlitxy/dd-movie/internal/syncer"
)

const (
	NavHome    = "home"
	NavSeries  = "series"
	NavRank    = "rank"
	NavLibrary = "library"
	NavMine    = "mine"
)

const (
	PageHome    = "home"
	PageDetail  = "detail"
	PagePlayer  = "player"
	PageRank    = "rank"
	PageSearch  = "search"
	PageLibrary = "library"
	PageMine    = "mine"
	PageSources = "sources"
)

type NavItem struct {
	ID    string
	Label string
}

type PlayerState struct {
	Episode  *ui.Signal[int]
	Playing  *ui.Signal[bool]
	Position *ui.Signal[float64]
	Duration *ui.Signal[float64]
}

type App struct {
	Nav      *ui.Signal[string]
	Route    *ui.Signal[string]
	Search   *ui.Signal[string]
	Selected *ui.Signal[string]
	Notice   *ui.Signal[string]
	Source   *ui.Signal[string]

	NewSourceKind     *ui.Signal[string]
	NewSourceName     *ui.Signal[string]
	NewSourceURL      *ui.Signal[string]
	NewSourceUsername *ui.Signal[string]
	NewSourceSecret   *ui.Signal[string]
	Editing           *ui.Signal[string]

	NavItems      []NavItem
	Featured      domain.Media
	Continue      []domain.ContinueItem
	Ranking       []domain.RankItem
	Sources       []domain.Source
	Episodes      map[string][]domain.Episode
	Playback      *playback.Service
	Player        *PlayerState
	Video         *ui.VideoPlayer
	VideoEpoch    *ui.Signal[int]
	VideoOn       bool
	Store         progress.Store
	Registry      *source.Registry
	SourceDB      settings.SourceStore
	Secrets       settings.SecretStore
	Configured    []settings.SourceConfig
	Catalog       []domain.Media
	CatalogSource source.CatalogAdapter
	CatalogEpoch  *ui.Signal[int]
	Images        source.ImagePublisher
	PeerTube      *source.PeerTubeAdapter
	Sync          *syncer.Client
}

func New() *App { return newApp(true) }

func NewForTest() *App { return newApp(false) }

func newApp(withVideo bool) *App {
	ctx := context.Background()
	registry := source.NewRegistry()
	publicAdapter := source.NewPublicAdapter()
	_ = registry.Add(ctx, publicAdapter)
	var store progress.Store = progress.NewMemory()
	var sourceDB settings.SourceStore = settings.NewMemorySourceStore()
	var secrets settings.SecretStore = settings.NewMemorySecrets()
	storeNotice := ""
	if withVideo {
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			if sqliteStore, err := progress.OpenSQLite(ctx, filepath.Join(dir, "dayday.db")); err == nil {
				store = sqliteStore
				storeNotice = "SQLite 已启用"
			} else {
				storeNotice = "SQLite 不可用，使用内存存储"
			}
			if cfgStore, err := settings.OpenSQLiteSourceStore(ctx, filepath.Join(dir, "dayday.db")); err == nil {
				sourceDB = cfgStore
			}
			secrets = settings.NewMyGoSecrets()
		}
	}
	pb := playback.New(registry, store)
	var imagePublisher source.ImagePublisher
	if withVideo {
		if proxy, err := playback.NewProxy(); err == nil {
			pb.SetProxy(proxy)
			imagePublisher = proxy
		}
	}
	var catalogSource source.CatalogAdapter = publicAdapter
	films, err := publicAdapter.Catalog(ctx)
	if err != nil {
		films = nil
	}
	var peerTubeAdapter *source.PeerTubeAdapter
	if withVideo {
		peerCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
		peerTubeAdapter = source.NewPeerTube("https://video.blender.org", "blender_open_movies")
		if list, err := peerTubeAdapter.Catalog(peerCtx); err == nil && len(list) >= 6 {
			registry.Remove(ctx, "public")
			if err := registry.Add(ctx, peerTubeAdapter); err == nil {
				catalogSource = peerTubeAdapter
				films = list
			}
		}
		cancel()
		_ = registry.Add(ctx, source.NewHorsCine())
	}
	if len(films) == 0 {
		catalogSource = publicAdapter
		films, _ = publicAdapter.Catalog(ctx)
	}
	_ = pb.SetSource(ctx, catalogSource.ID())
	featured := domain.Media{}
	if len(films) > 0 {
		featured = films[0]
	}
	player := &PlayerState{
		Episode:  ui.NewSignal(1),
		Playing:  ui.NewSignal(false),
		Position: ui.NewSignal(0.0),
		Duration: ui.NewSignal(0.0),
	}
	var syncClient *syncer.Client
	if withVideo {
		if base := strings.TrimSpace(os.Getenv("DAYDAY_SYNC_URL")); base != "" {
			device := strings.TrimSpace(os.Getenv("DAYDAY_DEVICE_ID"))
			if device == "" {
				device = "desktop"
			}
			syncClient = syncer.New(base, device)
			syncClient.Token = strings.TrimSpace(os.Getenv("DAYDAY_SYNC_TOKEN"))
			if user := strings.TrimSpace(os.Getenv("DAYDAY_USER_ID")); user != "" {
				syncClient.UserID = user
			}
		}
	}
	a := &App{
		Nav:               ui.NewSignal(NavHome),
		Route:             ui.NewSignal(PageHome),
		Search:            ui.NewSignal(""),
		Selected:          ui.NewSignal(featured.ID),
		Notice:            ui.NewSignal("正在载入片库…"),
		Source:            ui.NewSignal(pb.CurrentSource()),
		NewSourceKind:     ui.NewSignal("Emby"),
		NewSourceName:     ui.NewSignal(""),
		NewSourceURL:      ui.NewSignal(""),
		NewSourceUsername: ui.NewSignal(""),
		NewSourceSecret:   ui.NewSignal(""),
		Editing:           ui.NewSignal(""),
		NavItems: []NavItem{
			{ID: NavHome, Label: "首页"},
			{ID: NavSeries, Label: "片库"},
			{ID: NavRank, Label: "排行"},
			{ID: NavLibrary, Label: "片单"},
			{ID: NavMine, Label: "我的"},
		},
		Playback:      pb,
		Player:        player,
		VideoEpoch:    ui.NewSignal(0),
		VideoOn:       withVideo,
		Store:         store,
		Registry:      registry,
		SourceDB:      sourceDB,
		Secrets:       secrets,
		Catalog:       films,
		CatalogSource: catalogSource,
		CatalogEpoch:  ui.NewSignal(0),
		Images:        imagePublisher,
		PeerTube:      peerTubeAdapter,
		Sync:          syncClient,
	}
	a.rebuildCatalog(ctx, films)
	a.loadConfiguredSources(ctx)
	if withVideo && catalogSource.ID() == "public" && peerTubeAdapter != nil {
		a.Notice.Set("在线片库加载失败，已使用内置片源 · 点击刷新片库重试")
	} else if storeNotice != "" {
		a.Notice.Set(fmt.Sprintf("已接入 %d 部影片 · %s", len(a.Catalog), storeNotice))
	} else {
		a.Notice.Set(fmt.Sprintf("已接入 %d 部影片", len(a.Catalog)))
	}
	return a
}

func (a *App) Close() {
	_ = a.Playback.Close()
	if closer, ok := a.SourceDB.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
	if a.Video != nil {
		a.Video.Close()
	}
	if closer, ok := a.Store.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
}

func (a *App) RefreshCatalog() {
	if a.CatalogSource == nil {
		a.Notice.Set("当前没有可刷新的片库")
		return
	}
	if a.CatalogSource.ID() == "public" && a.PeerTube != nil {
		loadCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		films, err := a.PeerTube.Refresh(loadCtx)
		cancel()
		if err == nil && len(films) >= 6 {
			a.Registry.Remove(context.Background(), "public")
			if addErr := a.Registry.Add(context.Background(), a.PeerTube); addErr == nil {
				_ = a.Playback.SetSource(context.Background(), "peertube")
				a.Source.Set("peertube")
				a.CatalogSource = a.PeerTube
				a.rebuildCatalog(context.Background(), films)
				a.Notice.Set(fmt.Sprintf("在线片库已恢复：%d 部影片", len(films)))
				return
			}
		}
		a.Notice.Set("在线片库仍不可用，继续使用内置片源")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	films, err := a.CatalogSource.Refresh(ctx)
	if err != nil {
		a.Notice.Set("片库刷新失败：" + err.Error())
		return
	}
	if len(films) == 0 {
		a.Notice.Set("片库没有可用影片")
		return
	}
	a.rebuildCatalog(ctx, films)
	a.Notice.Set(fmt.Sprintf("片库已刷新：%d 部影片", len(a.Catalog)))
}

func (a *App) rebuildCatalog(ctx context.Context, films []domain.Media) {
	if len(films) == 0 {
		return
	}
	a.Catalog = append([]domain.Media(nil), films...)
	a.Featured = a.Catalog[0]
	a.Ranking = make([]domain.RankItem, 0, len(a.Catalog))
	for _, item := range a.Catalog {
		a.Ranking = append(a.Ranking, domain.RankItem{Media: item, Heat: "Blender 官方"})
	}
	selected := a.Selected.Peek()
	found := false
	for _, item := range a.Catalog {
		if item.ID == selected {
			found = true
			break
		}
	}
	if !found {
		selected = a.Featured.ID
		a.Selected.Set(selected)
	}
	a.Episodes = make(map[string][]domain.Episode)
	a.ensureEpisodes(ctx, a.Featured.ID)
	if selected != a.Featured.ID {
		a.ensureEpisodes(ctx, selected)
	}
	a.Continue = a.loadContinue(ctx)
	a.Player.Episode.Set(1)
	duration := 0.0
	if list := a.Episodes[selected]; len(list) > 0 {
		duration = float64(list[0].Duration)
	}
	position := 0.0
	if saved, ok, err := a.Playback.Resume(ctx, selected); err == nil && ok {
		position = saved.Position
		if saved.Duration > 0 {
			duration = saved.Duration
		}
	}
	a.Player.Position.Set(position)
	a.Player.Duration.Set(duration)
	a.refreshSources()
	if a.CatalogEpoch != nil {
		a.CatalogEpoch.Set(a.CatalogEpoch.Peek() + 1)
	}
}

func (a *App) loadContinue(ctx context.Context) []domain.ContinueItem {
	var out []domain.ContinueItem
	for _, item := range a.Catalog {
		saved, ok, err := a.Playback.Resume(ctx, item.ID)
		if err != nil || !ok || saved.Position <= 0 {
			continue
		}
		total := saved.Duration
		if total <= 0 {
			if list := a.Episodes[item.ID]; len(list) > 0 {
				total = float64(list[0].Duration)
			}
		}
		if total <= 0 {
			continue
		}
		ratio := saved.Position / total
		if ratio < 0 {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		out = append(out, domain.ContinueItem{
			Media:    item,
			Episode:  "正片",
			Remain:   "剩 " + FormatRuntime(int(total-saved.Position)),
			Progress: ratio,
		})
	}
	return out
}

func (a *App) loadConfiguredSources(ctx context.Context) {
	list, err := a.SourceDB.List(ctx)
	if err != nil {
		return
	}
	a.Configured = list
	for _, cfg := range list {
		adapter, err := a.adapterForConfig(cfg)
		if err != nil {
			continue
		}
		_ = a.Registry.Add(ctx, adapter)
	}
	a.refreshSources()
}

func (a *App) adapterForConfig(cfg settings.SourceConfig) (source.Adapter, error) {
	var secret string
	if cfg.SecretRef != "" {
		if value, err := a.Secrets.Get(cfg.SecretRef); err == nil {
			secret = string(value)
		}
	}
	var adapter source.Adapter
	switch strings.ToLower(cfg.Kind) {
	case "emby":
		adapter = source.NewEmby(cfg.URL, secret, cfg.Username)
	case "jellyfin":
		adapter = source.NewJellyfin(cfg.URL, secret, cfg.Username)
	case "webdav":
		adapter = source.NewWebDAV(cfg.URL, cfg.Username, secret)
	case "local", "本地":
		adapter = source.NewLocal(cfg.URL)
	default:
		return nil, fmt.Errorf("unsupported source kind %q", cfg.Kind)
	}
	if remote, ok := adapter.(*source.RemoteAdapter); ok {
		remote.SetImagePublisher(a.Images)
	}
	return adapter, nil
}

func (a *App) AddSource() {
	ctx := context.Background()
	kind := normalizeKind(a.NewSourceKind.Peek())
	editing := normalizeKind(a.Editing.Peek())
	existing, hasExisting := a.configuredSource(kind)
	name := strings.TrimSpace(a.NewSourceName.Peek())
	if name == "" {
		name = defaultSourceName(kind)
	}
	rawURL := strings.TrimSpace(a.NewSourceURL.Peek())
	if rawURL == "" {
		a.Notice.Set("请填写片源地址")
		return
	}
	username := strings.TrimSpace(a.NewSourceUsername.Peek())
	secret := a.NewSourceSecret.Peek()
	secretRef := ""
	if hasExisting {
		secretRef = existing.SecretRef
	}
	secretOK := true
	if secret != "" {
		secretRef = "dayday-source-" + kind
		if err := a.Secrets.Set(secretRef, []byte(secret)); err != nil {
			secretOK = false
		}
	}
	cfg := settings.SourceConfig{
		ID:        kind,
		Kind:      kind,
		Name:      name,
		URL:       rawURL,
		Username:  username,
		SecretRef: secretRef,
	}
	adapter, err := a.adapterForConfig(cfg)
	if err != nil {
		a.Notice.Set("添加片源失败：" + err.Error())
		return
	}
	a.Registry.Remove(ctx, adapter.ID())
	if err := a.Registry.Add(ctx, adapter); err != nil {
		a.Notice.Set("添加片源失败：" + err.Error())
		return
	}
	if err := a.SourceDB.Save(ctx, cfg); err != nil {
		a.Notice.Set("保存片源失败：" + err.Error())
		return
	}
	replaced := false
	for i := range a.Configured {
		if a.Configured[i].ID == cfg.ID {
			a.Configured[i] = cfg
			replaced = true
			break
		}
	}
	if !replaced {
		a.Configured = append(a.Configured, cfg)
	}
	a.refreshSources()
	a.NewSourceName.Set("")
	a.NewSourceURL.Set("")
	a.NewSourceUsername.Set("")
	a.NewSourceSecret.Set("")
	a.Editing.Set("")
	if !secretOK {
		a.Notice.Set("片源已添加，但凭据未能写入系统钥匙串")
	} else if editing != "" {
		a.Notice.Set("片源已更新：" + name + " · 点击“切换并拉取”载入影片")
	} else {
		a.Notice.Set("片源已添加：" + name + " · 点击“切换并拉取”载入影片")
	}
}

func (a *App) BeginEditSource(cfg settings.SourceConfig) {
	a.Editing.Set(normalizeKind(cfg.Kind))
	a.NewSourceKind.Set(defaultSourceName(normalizeKind(cfg.Kind)))
	a.NewSourceName.Set(cfg.Name)
	a.NewSourceURL.Set(cfg.URL)
	a.NewSourceUsername.Set(cfg.Username)
	a.NewSourceSecret.Set("")
	a.Notice.Set("正在编辑：" + cfg.Name + " · 不填新凭据则保留原凭据")
}

func (a *App) configuredSource(kind string) (settings.SourceConfig, bool) {
	for _, cfg := range a.Configured {
		if normalizeKind(cfg.Kind) == kind {
			return cfg, true
		}
	}
	return settings.SourceConfig{}, false
}

func (a *App) DeleteSource(kind string) {
	ctx := context.Background()
	kind = normalizeKind(kind)
	_ = a.SourceDB.Delete(ctx, kind)
	a.Registry.Remove(ctx, kind)
	_ = a.Secrets.Delete("dayday-source-" + kind)
	kept := a.Configured[:0]
	for _, cfg := range a.Configured {
		if normalizeKind(cfg.Kind) != kind {
			kept = append(kept, cfg)
		}
	}
	a.Configured = kept
	if normalizeKind(a.Editing.Peek()) == kind {
		a.Editing.Set("")
	}
	a.refreshSources()
	a.Notice.Set("片源已删除：" + defaultSourceName(kind))
}

func normalizeKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "本地":
		return "local"
	default:
		return strings.ToLower(strings.TrimSpace(kind))
	}
}

func defaultSourceName(kind string) string {
	switch kind {
	case "emby":
		return "Emby"
	case "jellyfin":
		return "Jellyfin"
	case "webdav":
		return "WebDAV"
	case "local":
		return "本地"
	default:
		return kind
	}
}

func (a *App) SelectNav(id string) {
	a.Nav.Set(id)
	switch id {
	case NavHome:
		a.Route.Set(PageHome)
	case NavRank:
		a.Route.Set(PageRank)
	case NavLibrary, NavSeries:
		a.Route.Set(PageLibrary)
	case NavMine:
		a.Route.Set(PageMine)
	}
}

func (a *App) SelectMedia(id string) {
	a.Selected.Set(id)
	a.Notice.Set(fmt.Sprintf("已选择：%s", a.titleOf(id)))
}

func (a *App) OpenDetail(id string) {
	a.Selected.Set(id)
	a.ensureEpisodes(context.Background(), id)
	a.Route.Set(PageDetail)
	a.Notice.Set(fmt.Sprintf("详情：%s", a.titleOf(id)))
}

func (a *App) OpenPlayer(id string) {
	a.Selected.Set(id)
	a.ensureEpisodes(context.Background(), id)
	a.Route.Set(PagePlayer)
	ep := a.CurrentEpisode()
	if ep.ID == "" {
		a.Notice.Set("没有可播放的内容")
		return
	}
	a.PlayEpisode(ep.Number)
}

func (a *App) OpenEpisode(id string, number int) {
	a.Selected.Set(id)
	a.ensureEpisodes(context.Background(), id)
	a.Route.Set(PagePlayer)
	a.PlayEpisode(number)
}

func (a *App) SetSource(id string) {
	switched := ""
	target := a.sourceByID(id)
	if target == nil || target.Status != "在线" {
		fallback := a.firstOnlineSource(id)
		if fallback == nil {
			a.Notice.Set("没有在线片源可用")
			return
		}
		id = fallback.ID
		switched = "片源不可用，已切换到：" + fallback.Name
	}
	if err := a.Playback.SetSource(context.Background(), id); err != nil {
		a.Notice.Set("切换片源失败：" + err.Error())
		return
	}
	a.Source.Set(id)
	a.refreshSources()
	if adapter := a.Registry.AdapterForSource(id); adapter != nil {
		if catalogAdapter, ok := adapter.(source.CatalogAdapter); ok {
			loadCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			list, err := catalogAdapter.Catalog(loadCtx)
			cancel()
			if err != nil {
				a.Notice.Set("片源已切换，但拉取影片失败：" + err.Error())
				return
			}
			if len(list) > 0 {
				a.CatalogSource = catalogAdapter
				a.rebuildCatalog(context.Background(), list)
				prefix := ""
				if switched != "" {
					prefix = switched + " · "
				}
				a.Notice.Set(prefix + fmt.Sprintf("已拉取 %d 部影片", len(list)))
				return
			}
			a.Notice.Set("片源已切换，但该片源没有影片")
			return
		}
	}
	if switched != "" {
		a.Notice.Set(switched)
	} else {
		a.Notice.Set("已切换片源：" + a.SourceName(id))
	}
}

func (a *App) refreshSources() {
	if list, err := a.Playback.Sources(context.Background()); err == nil {
		for i := range list {
			for _, cfg := range a.Configured {
				if normalizeKind(cfg.Kind) == list[i].ID && cfg.Status != "" {
					list[i].Status = cfg.Status
					break
				}
			}
		}
		a.Sources = list
	}
}

func (a *App) sourceByID(id string) *domain.Source {
	for i := range a.Sources {
		if a.Sources[i].ID == id {
			return &a.Sources[i]
		}
	}
	return nil
}

func (a *App) firstOnlineSource(exclude string) *domain.Source {
	for i := range a.Sources {
		if a.Sources[i].ID != exclude && a.Sources[i].Status == "在线" {
			return &a.Sources[i]
		}
	}
	return nil
}

func (a *App) SourceName(id string) string {
	for _, src := range a.Sources {
		if src.ID == id {
			return src.Name
		}
	}
	return id
}

func (a *App) CurrentEpisodes() []domain.Episode {
	if list, ok := a.Episodes[a.Selected.Peek()]; ok {
		return list
	}
	return a.Episodes[a.Featured.ID]
}

func (a *App) ensureEpisodes(ctx context.Context, mediaID string) {
	if _, ok := a.Episodes[mediaID]; ok {
		return
	}
	if a.Episodes == nil {
		a.Episodes = make(map[string][]domain.Episode)
	}
	if list, err := a.Playback.Episodes(ctx, mediaID); err == nil {
		a.Episodes[mediaID] = list
	}
}

func (a *App) CurrentEpisode() domain.Episode {
	list := a.CurrentEpisodes()
	n := a.Player.Episode.Peek()
	for _, ep := range list {
		if ep.Number == n {
			return ep
		}
	}
	if len(list) > 0 {
		return list[0]
	}
	return domain.Episode{}
}

func (a *App) PlayEpisode(number int) {
	a.ensureEpisodes(context.Background(), a.Selected.Peek())
	list := a.CurrentEpisodes()
	for _, ep := range list {
		if ep.Number != number {
			continue
		}
		previousSource := a.Source.Peek()
		a.Player.Episode.Set(number)
		a.Player.Position.Set(0)
		a.Player.Duration.Set(float64(ep.Duration))
		plan, sourceName, err := a.resolvePlayback(context.Background(), a.Selected.Peek(), ep.ID)
		if err != nil {
			a.Player.Playing.Set(false)
			a.Notice.Set("播放失败：" + err.Error())
			return
		}
		if !a.openPlanVideo(plan) {
			a.Player.Playing.Set(false)
			return
		}
		a.Player.Playing.Set(true)
		notice := fmt.Sprintf("正在播放：%s（%s）", a.episodeNotice(ep), sourceName)
		if previousSource != a.Source.Peek() {
			notice += " · 已自动切换片源"
		}
		a.Notice.Set(notice)
		return
	}
	a.Notice.Set("没有这一集")
}

func (a *App) openPlanVideo(plan domain.StreamPlan) bool {
	if plan.Protocol == "mock" {
		return false
	}
	if !a.VideoOn {
		return true
	}
	var player *ui.VideoPlayer
	var err error
	if plan.FilePath != "" {
		player, err = myvideo.Open(plan.FilePath)
	} else if plan.URL != "" {
		player, err = myvideo.OpenURL(plan.URL)
	}
	if err != nil {
		a.Notice.Set("视频打开失败：" + err.Error())
		return false
	}
	if player == nil {
		return false
	}
	if a.Video != nil {
		a.Video.Close()
	}
	a.Video = player
	a.Video.Play()
	a.VideoEpoch.Set(a.VideoEpoch.Peek() + 1)
	return true
}

func (a *App) resolvePlayback(ctx context.Context, mediaID, episodeID string) (domain.StreamPlan, string, error) {
	current := a.Source.Peek()
	var candidates []domain.Source
	for _, src := range a.Sources {
		if src.ID == current {
			candidates = append(candidates, src)
		}
	}
	for _, src := range a.Sources {
		if src.ID != current && src.Status == "在线" {
			candidates = append(candidates, src)
		}
	}
	var lastErr error
	for _, src := range candidates {
		if err := a.Playback.SetSource(ctx, src.ID); err != nil {
			lastErr = err
			continue
		}
		plan, err := a.Playback.Resolve(ctx, mediaID, episodeID)
		if err != nil {
			lastErr = err
			continue
		}
		a.Source.Set(src.ID)
		return plan, src.Name, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("没有在线片源可用")
	}
	return domain.StreamPlan{}, "", lastErr
}

func (a *App) TogglePlay() {
	if a.Video != nil {
		if a.Video.Playing() {
			a.Video.Pause()
		} else {
			a.Video.Play()
		}
		a.Player.Playing.Set(a.Video.Playing())
		return
	}
	a.Player.Playing.Set(!a.Player.Playing.Peek())
}

func (a *App) NextEpisode() {
	if !a.HasMultipleEpisodes() {
		a.Notice.Set("当前影片只有正片")
		return
	}
	next := a.Player.Episode.Peek() + 1
	if next > len(a.CurrentEpisodes()) {
		next = 1
	}
	a.PlayEpisode(next)
}

func (a *App) SavePlayerProgress() {
	ep := a.CurrentEpisode()
	position := a.Player.Position.Peek()
	duration := a.Player.Duration.Peek()
	if a.Video != nil {
		position = a.Video.Position().Seconds()
		duration = a.Video.Duration().Seconds()
	}
	progress := domain.WatchProgress{
		MediaID:   a.Selected.Peek(),
		EpisodeID: ep.ID,
		Position:  position,
		Duration:  duration,
	}
	if a.Sync != nil {
		progress.Device = a.Sync.DeviceID
	}
	_ = a.Playback.SaveProgress(context.Background(), progress)
	if a.Sync != nil {
		go func() {
			_ = a.Sync.Push(context.Background(), progress)
		}()
	}
	a.Notice.Set(fmt.Sprintf("已保存进度：%s · %.0f%%", a.episodeNotice(ep), a.ProgressRatio()*100))
}

func (a *App) PullSync() {
	if a.Sync == nil {
		a.Notice.Set("未配置同步服务")
		return
	}
	ctx := context.Background()
	remote, ok, err := a.Sync.Pull(ctx, a.Selected.Peek())
	if err != nil {
		a.Notice.Set("同步失败：" + err.Error())
		return
	}
	if !ok {
		a.Notice.Set("同步服务没有远程进度")
		return
	}
	a.ApplySync(remote)
}

func (a *App) ApplySync(remote domain.WatchProgress) {
	ctx := context.Background()
	local, hasLocal, err := a.Playback.Resume(ctx, remote.MediaID)
	if err != nil {
		a.Notice.Set("读取本地进度失败：" + err.Error())
		return
	}
	if hasLocal && local.UpdatedAt.After(remote.UpdatedAt) {
		a.Notice.Set("本地进度较新，已保留本地")
		return
	}
	if err := a.Playback.SaveProgress(ctx, remote); err != nil {
		a.Notice.Set("保存同步进度失败：" + err.Error())
		return
	}
	if n := episodeNumber(remote.EpisodeID); n > 0 {
		a.Player.Episode.Set(n)
	}
	a.Player.Position.Set(remote.Position)
	a.Player.Duration.Set(remote.Duration)
	a.Notice.Set(fmt.Sprintf("已同步远程进度：%s · %.0f%%", a.episodeNotice(a.CurrentEpisode()), a.ProgressRatio()*100))
}

func episodeNumber(id string) int {
	if strings.HasSuffix(id, "-full") {
		return 1
	}
	if i := strings.LastIndex(id, "-e"); i >= 0 {
		var n int
		_, _ = fmt.Sscanf(id[i+2:], "%d", &n)
		return n
	}
	return 0
}

func (a *App) ProgressRatio() float64 {
	var ratio float64
	if a.Video != nil {
		d := a.Video.Duration().Seconds()
		if d > 0 {
			ratio = a.Video.Position().Seconds() / d
		}
	} else {
		d := a.Player.Duration.Peek()
		if d > 0 {
			ratio = a.Player.Position.Peek() / d
		}
	}
	if ratio < 0 || ratio != ratio {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

func (a *App) EpisodeLabel() string {
	return a.episodeNotice(a.CurrentEpisode())
}

func (a *App) CurrentDuration() float64 {
	if a.Video != nil {
		if d := a.Video.Duration().Seconds(); d > 0 {
			return d
		}
	}
	return a.Player.Duration.Peek()
}

func (a *App) OpenFilms() []domain.Media {
	var out []domain.Media
	for _, m := range a.Catalog {
		if m.Badge != "公版经典" {
			out = append(out, m)
		}
	}
	return out
}

func (a *App) ClassicFilms() []domain.Media {
	var out []domain.Media
	for _, m := range a.Catalog {
		if m.Badge == "公版经典" {
			out = append(out, m)
		}
	}
	return out
}

func (a *App) CatalogTitle() string {
	if a.CatalogSource == nil {
		return "开放电影"
	}
	switch a.CatalogSource.ID() {
	case "local":
		return "本地影片"
	case "webdav":
		return "WebDAV 影片"
	case "emby":
		return "Emby 媒体库"
	case "jellyfin":
		return "Jellyfin 媒体库"
	case "horcine":
		return "HorsCiné 自由电影"
	case "public":
		return "内置片源"
	default:
		return "Blender 开放电影"
	}
}

func (a *App) CatalogHint() string {
	count := len(a.OpenFilms())
	if a.CatalogSource == nil {
		return fmt.Sprintf("%d 部", count)
	}
	switch a.CatalogSource.ID() {
	case "local":
		return fmt.Sprintf("%d 部 · 本地目录", count)
	case "webdav":
		return fmt.Sprintf("%d 部 · WebDAV", count)
	case "emby", "jellyfin":
		return fmt.Sprintf("%d 部 · 媒体库", count)
	case "horcine":
		return fmt.Sprintf("%d 部 · 免费在线", count)
	case "public":
		return fmt.Sprintf("%d 部 · 内置", count)
	default:
		return fmt.Sprintf("%d 部 · 自动更新", count)
	}
}

func (a *App) SearchResults() []domain.Media {
	query := strings.TrimSpace(strings.ToLower(a.Search.Peek()))
	if query == "" {
		return append([]domain.Media(nil), a.Catalog...)
	}
	var out []domain.Media
	for _, m := range a.Catalog {
		if strings.Contains(strings.ToLower(m.Title), query) || strings.Contains(strings.ToLower(m.Subtitle), query) {
			out = append(out, m)
		}
	}
	return out
}

func (a *App) OpenSearch() {
	a.Route.Set(PageSearch)
}

func (a *App) OpenSources() {
	a.Route.Set(PageSources)
}

func (a *App) RefreshSourceHealth() {
	ctx := context.Background()
	results := a.Playback.ProbeAll(ctx)
	online := 0
	for _, result := range results {
		status := "在线"
		if result.Err != nil {
			status = "离线"
		} else {
			online++
		}
		for i := range a.Configured {
			if normalizeKind(a.Configured[i].Kind) != result.AdapterID {
				continue
			}
			a.Configured[i].Status = status
			a.Configured[i].LatencyMS = int(result.Latency.Milliseconds())
			a.Configured[i].CheckedAt = time.Now()
			_ = a.SourceDB.Save(ctx, a.Configured[i])
		}
	}
	a.Notice.Set(fmt.Sprintf("片源状态已刷新：%d/%d 在线", online, len(results)))
	a.refreshSources()
}

func (a *App) GoHome() {
	a.Nav.Set(NavHome)
	a.Route.Set(PageHome)
}

func (a *App) GoBackFromDetail() {
	a.Route.Set(PageHome)
}

func (a *App) CurrentMedia() domain.Media {
	id := a.Selected.Peek()
	for _, item := range a.Catalog {
		if item.ID == id {
			return item
		}
	}
	return a.Featured
}

func (a *App) titleOf(id string) string {
	for _, item := range a.Catalog {
		if item.ID == id {
			return item.Title
		}
	}
	return id
}

func (a *App) HasMultipleEpisodes() bool {
	return len(a.CurrentEpisodes()) > 1
}

func (a *App) EpisodeHint() string {
	n := len(a.CurrentEpisodes())
	if n <= 1 {
		return "正片 · 官方开放片源"
	}
	return fmt.Sprintf("共 %d 集", n)
}

func (a *App) PlayLabel() string {
	ep := a.CurrentEpisode()
	if ep.Title == "" || ep.Title == "正片" {
		return "播放正片"
	}
	return fmt.Sprintf("播放第 %02d 集", ep.Number)
}

func (a *App) episodeNotice(ep domain.Episode) string {
	if ep.Title == "" {
		return "正片"
	}
	if ep.Title == "正片" {
		if duration := int(a.CurrentDuration()); duration > 0 {
			return "正片 · " + FormatRuntime(duration)
		}
		return "正片"
	}
	return fmt.Sprintf("第 %02d 集 · %s", ep.Number, ep.Title)
}

func FormatRuntime(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

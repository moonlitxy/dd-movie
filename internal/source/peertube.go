package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

const peerTubeSourceID = "peertube"

var peerTubeBlocked = []string{
	"making of",
	"making-of",
	"behind the scenes",
	"teaser",
	"trailer",
	"showcase",
	"breakdown",
	"interview",
	"commentary",
	"tutorial",
	"conference",
	"bcon",
	"q&a",
	"reel",
	"live stream",
}

type fastMirror struct {
	URL      string
	Protocol string
	Poster   string
}

// peerTubeFastMirrors maps a Blender channel video UUID to a mirror that is
// fast from this network. Films without an entry play from PeerTube itself.
var peerTubeFastMirrors = map[string]fastMirror{
	"0eb052d0-fd51-43e6-aa33-ecdbf77a5d40": {
		URL:      "https://d2zihajmogu5jn.cloudfront.net/sintel/master.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/add7f910-ffa8-4f73-b7cb-7d7a14b65378.jpg",
	},
	"8533ea43-4271-4a57-9694-e9d0b35e1aa1": {
		URL:      "https://demo.unified-streaming.com/k8s/features/stable/video/tears-of-steel/tears-of-steel.ism/tears-of-steel-audio_eng=128002-video_eng=2200000.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/1ce0de68-033a-4c5e-9fbf-e802d732a765.jpg",
	},
	"6402b77c-b61f-4a06-96ca-c8420a2becf4": {
		URL:      "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/7b7600d5-6710-481d-8c10-7b75bd9e87fc.jpg",
	},
	"bf1f3fb5-b119-4f9f-9930-8e20e892b898": {
		URL:      "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/7b7600d5-6710-481d-8c10-7b75bd9e87fc.jpg",
	},
	"cccc3e60-0291-4ecc-aa56-39b2e2c7d0d5": {
		URL:      "https://download.blender.org/ED/elephantsdream-720-h264-st-aac.mov",
		Protocol: "mov",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/0dd9b7a2-46ca-460f-bf63-260f4e5c8995.jpg",
	},
	"bd0084a5-1d26-4816-ab5e-1bad9e2fb990": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/5933e918-104f-46f5-8c1b-950ba942c86c/777cf9c4-4bcf-4716-b1a1-561e1d1259fc-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/0bc92b3a-e485-4449-84d5-a8e463432310.jpg",
	},
	"1ba07bbb-1456-4293-99a6-833fa450eda0": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/edbd46b5-4432-4354-97ea-8485a3b6403d/cdaad793-e030-4580-8e2b-22c22fb283b6-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/f50df739-8e50-48d5-8ab6-e4a1dc8f4891.jpg",
	},
	"04da454b-9893-4184-98f3-248d00625efe": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/1b32ed21-2173-4713-8830-c085357d4f43/9a04fc6a-39b2-4c65-9d76-d2cf15d5e247-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/cb69475f-d915-4d8f-ac34-7c401d6bc57a.jpg",
	},
	"a69d68a5-a0e0-4a80-9d66-49f093c97aaf": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/3321ad7f-5254-41f3-82cd-d2c59bd0a124/b25c3c4e-7002-4055-8cce-eb46fe190de6-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/4a0530db-61c1-4936-a508-6c40414e9c19.jpg",
	},
	"ff8fe61b-026f-4f07-b66b-2a790d6f6ab1": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/1a0b200d-1264-4b90-af07-e182357ecab6/957feedb-66e4-4c20-9234-32e424b613bf-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/a56bd55f-ccba-4c80-966c-f82b212d28c6.jpg",
	},
	"3d95fb3d-c866-42c8-9db1-fe82f48ccb95": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/dd9f7e02-d2ee-4d1f-aa19-267647c55669/8be5e466-efb7-4caf-8d28-c341b7335cdc-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/ae405cb7-e3b6-46e4-9c59-9cfdb49422b5.jpg",
	},
	"fb70d459-48d2-4db5-adba-813c84f9200a": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/d2779962-9e70-497a-a66e-ea047ef8492e/b23015f9-bb30-409f-a9a2-dc9e07ee9861-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/9e4d26a4-588c-47df-9a57-79eb6b846006.jpg",
	},
	"f507dfdc-e73e-45a4-9778-d758cbe1ce96": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/11cc5d76-d842-4313-8ccf-4daaaf6f5d26/3fd1efa1-28aa-449c-b647-aa4d153eab85-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/199aeafe-60d0-43e3-bc77-225de312afa8.jpg",
	},
	"64222c8a-c4c7-4b3b-9850-7fb2078edcf6": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/28d59302-25db-42f8-b8bb-d9021f84dba4/438217f7-00ed-447e-ad34-89a1db2b5c03-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/688d63b9-4cb8-4793-ab58-c5e915afa39c.jpg",
	},
	"23f3ef79-15dc-44c5-aa45-cf92e78a4509": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/2733c166-221a-4289-b80c-eb102285ba4b/5723d014-6ff0-4dc7-8253-438cc5ec854e-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/f6c2298f-692c-4d69-96e1-133ac6ce7dc0.jpg",
	},
	"264ff760-803e-430e-8d81-15648e904183": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/e028b50c-9935-46e8-adb3-17a2512ef61c/50cb5084-c1c0-4a21-a13f-3816168fc9c8-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/f4ae7253-22fd-44b4-9b53-143be48cc879.jpg",
	},
	"7b2eff2a-35f2-4403-9d88-d0dd6e4b5ba1": {
		URL:      "https://videos.domainepublic.net/static/streaming-playlists/hls/4bf64db4-fd21-4df1-b2a3-d96210a31e07/e87bcc97-e25f-4eef-a4c2-3d146fc55596-360.m3u8",
		Protocol: "hls",
		Poster:   "https://videos.domainepublic.net/lazy-static/thumbnails/70cbe372-b91f-47bf-95b6-3bed26b0b77a.jpg",
	},
}

type peerTubeVideo struct {
	UUID          string `json:"uuid"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Duration      int    `json:"duration"`
	ThumbnailPath string `json:"thumbnailPath"`
	Views         int    `json:"views"`
	IsLocal       bool   `json:"isLocal"`
	Thumbnails    []struct {
		Width   int    `json:"width"`
		Height  int    `json:"height"`
		FileURL string `json:"fileUrl"`
	} `json:"thumbnails"`
	Channel struct {
		DisplayName string `json:"displayName"`
	} `json:"channel"`
}

type peerTubeList struct {
	Total int             `json:"total"`
	Data  []peerTubeVideo `json:"data"`
}

type peerTubeDetail struct {
	peerTubeVideo
	Files []struct {
		FileURL    string `json:"fileUrl"`
		Resolution struct {
			ID    int    `json:"id"`
			Label string `json:"label"`
		} `json:"resolution"`
	} `json:"files"`
	StreamingPlaylists []struct {
		PlaylistURL string `json:"playlistUrl"`
		Resolution  struct {
			ID    int    `json:"id"`
			Label string `json:"label"`
		} `json:"resolution"`
		Files []struct {
			PlaylistURL string `json:"playlistUrl"`
			Resolution  struct {
				ID    int    `json:"id"`
				Label string `json:"label"`
			} `json:"resolution"`
		} `json:"files"`
	} `json:"streamingPlaylists"`
}

// PeerTubeAdapter discovers films from a public PeerTube channel and fetches
// their thumbnails and stream URLs at runtime.
type PeerTubeAdapter struct {
	baseURL string
	channel string
	client  *http.Client

	mu        sync.RWMutex
	films     []domain.Media
	titles    map[string]string
	durations map[string]int
	details   map[string]*peerTubeDetail
	mirrors   map[string]fastMirror
}

func NewPeerTube(baseURL, channel string) *PeerTubeAdapter {
	a := &PeerTubeAdapter{
		baseURL:   strings.TrimRight(baseURL, "/"),
		channel:   channel,
		client:    &http.Client{Timeout: 10 * time.Second},
		titles:    make(map[string]string),
		durations: make(map[string]int),
		details:   make(map[string]*peerTubeDetail),
		mirrors:   make(map[string]fastMirror, len(peerTubeFastMirrors)),
	}
	for uuid, mirror := range peerTubeFastMirrors {
		a.mirrors[uuid] = mirror
	}
	return a
}

func (a *PeerTubeAdapter) ID() string   { return peerTubeSourceID }
func (a *PeerTubeAdapter) Name() string { return "Blender Open Movies" }

func (a *PeerTubeAdapter) Probe(ctx context.Context) error {
	films, err := a.Refresh(ctx)
	if err != nil {
		return err
	}
	if len(films) == 0 {
		return fmt.Errorf("peertube: no films")
	}
	return nil
}

func (a *PeerTubeAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	a.mu.RLock()
	count := len(a.films)
	a.mu.RUnlock()
	status := "在线"
	if count == 0 {
		status = "离线"
	}
	return []domain.Source{{
		ID:           peerTubeSourceID,
		Name:         a.Name(),
		Kind:         "peertube",
		Status:       status,
		LibraryCount: count,
	}}, nil
}

func (a *PeerTubeAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	a.mu.RLock()
	if len(a.films) > 0 {
		out := append([]domain.Media(nil), a.films...)
		a.mu.RUnlock()
		return out, nil
	}
	a.mu.RUnlock()
	return a.Refresh(ctx)
}

func (a *PeerTubeAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	endpoint := fmt.Sprintf("%s/api/v1/video-channels/%s/videos?count=100&sort=-publishedAt",
		a.baseURL, url.PathEscape(a.channel))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("peertube list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("peertube list: %s", resp.Status)
	}
	var payload peerTubeList
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("peertube list: %w", err)
	}
	films, durations, err := a.mapFilms(payload.Data)
	if err != nil {
		return nil, err
	}
	for _, film := range classicFilms {
		media := film.Media
		media.Source = peerTubeSourceID
		films = append(films, media)
		durations[media.ID] = film.Duration
	}
	titles := make(map[string]string, len(films))
	for _, film := range films {
		titles[film.ID] = film.Title
	}
	a.mu.Lock()
	a.films = films
	a.titles = titles
	a.durations = durations
	a.details = make(map[string]*peerTubeDetail)
	a.mu.Unlock()
	return append([]domain.Media(nil), films...), nil
}

func (a *PeerTubeAdapter) mapFilms(videos []peerTubeVideo) ([]domain.Media, map[string]int, error) {
	videos = append([]peerTubeVideo(nil), videos...)
	sort.SliceStable(videos, func(i, j int) bool {
		return len(videos[i].Name) < len(videos[j].Name)
	})
	seen := make(map[string]bool)
	films := make([]domain.Media, 0, len(videos))
	durations := make(map[string]int, len(videos))
	type ranked struct {
		media domain.Media
		views int
	}
	rankedFilms := make([]ranked, 0, len(videos))
	for _, video := range videos {
		if !isPeerTubeFilm(video.Name) {
			continue
		}
		title := cleanPeerTubeTitle(video.Name)
		key := strings.ToLower(strings.Join(strings.Fields(title), " "))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		id := peerTubeSourceID + ":" + video.UUID
		poster := peerTubeThumbnail(a.baseURL, video)
		a.mu.RLock()
		mirror, fast := a.mirrors[video.UUID]
		a.mu.RUnlock()
		if mirror.Poster != "" {
			poster = mirror.Poster
		}
		speed := "原片较慢"
		if fast {
			speed = "快速"
		}
		media := domain.Media{
			ID:        id,
			Title:     title,
			Subtitle:  fmt.Sprintf("Blender 官方 · %d 分钟 · %s", max(1, (video.Duration+30)/60), speed),
			Score:     "Blender 官方",
			Badge:     "Blender 开放电影",
			PosterURL: poster,
			Overview:  peerTubeSynopsis(video.Description),
			Fast:      fast,
			Source:    peerTubeSourceID,
		}
		rankedFilms = append(rankedFilms, ranked{media: media, views: video.Views})
		durations[id] = video.Duration
	}
	sort.SliceStable(rankedFilms, func(i, j int) bool {
		if rankedFilms[i].media.Fast != rankedFilms[j].media.Fast {
			return rankedFilms[i].media.Fast
		}
		return rankedFilms[i].views > rankedFilms[j].views
	})
	for _, item := range rankedFilms {
		films = append(films, item.media)
	}
	return films, durations, nil
}

func (a *PeerTubeAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	if film, ok := classicByID(mediaID); ok {
		return []domain.Episode{{
			ID:       mediaID + ":full",
			MediaID:  mediaID,
			Number:   1,
			Title:    "正片",
			Duration: film.Duration,
		}}, nil
	}
	films, err := a.Catalog(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, film := range films {
		if film.ID == mediaID {
			found = true
			break
		}
	}
	if !found {
		return nil, nil
	}
	a.mu.RLock()
	duration := a.durations[mediaID]
	a.mu.RUnlock()
	return []domain.Episode{{
		ID:       mediaID + ":full",
		MediaID:  mediaID,
		Number:   1,
		Title:    "正片",
		Duration: duration,
	}}, nil
}

func (a *PeerTubeAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != peerTubeSourceID {
		return domain.StreamPlan{}, fmt.Errorf("peertube: unknown source %s", sourceID)
	}
	if film, ok := classicByID(mediaID); ok {
		return domain.StreamPlan{
			MediaID:   mediaID,
			EpisodeID: episodeID,
			SourceID:  peerTubeSourceID,
			URL:       film.Stream,
			Protocol:  film.Protocol,
		}, nil
	}
	uuid := strings.TrimPrefix(mediaID, peerTubeSourceID+":")
	if uuid == mediaID || uuid == "" {
		return domain.StreamPlan{}, fmt.Errorf("peertube: unknown media %s", mediaID)
	}
	a.mu.RLock()
	mirror, ok := a.mirrors[uuid]
	a.mu.RUnlock()
	if ok && mirror.URL != "" {
		return domain.StreamPlan{
			MediaID:   mediaID,
			EpisodeID: episodeID,
			SourceID:  peerTubeSourceID,
			URL:       mirror.URL,
			Protocol:  mirror.Protocol,
		}, nil
	}
	if discovered, ok := a.discoverMirror(ctx, mediaID); ok {
		return domain.StreamPlan{
			MediaID:   mediaID,
			EpisodeID: episodeID,
			SourceID:  peerTubeSourceID,
			URL:       discovered.URL,
			Protocol:  discovered.Protocol,
		}, nil
	}
	detail, err := a.videoDetail(ctx, uuid)
	if err != nil {
		return domain.StreamPlan{}, err
	}
	streamURL, protocol, err := peerTubeStream(a.baseURL, detail)
	if err != nil {
		return domain.StreamPlan{}, err
	}
	return domain.StreamPlan{
		MediaID:   mediaID,
		EpisodeID: episodeID,
		SourceID:  peerTubeSourceID,
		URL:       streamURL,
		Protocol:  protocol,
	}, nil
}

func (a *PeerTubeAdapter) discoverMirror(ctx context.Context, mediaID string) (fastMirror, bool) {
	a.mu.RLock()
	title := a.titles[mediaID]
	duration := a.durations[mediaID]
	a.mu.RUnlock()
	if title == "" {
		return fastMirror{}, false
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	endpoint := "https://videos.domainepublic.net/api/v1/search/videos?search=" +
		url.QueryEscape(title) + "&count=10"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fastMirror{}, false
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return fastMirror{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fastMirror{}, false
	}
	var payload peerTubeList
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return fastMirror{}, false
	}
	normalized := strings.ToLower(title)
	var match *peerTubeVideo
	for i := range payload.Data {
		video := payload.Data[i]
		if !video.IsLocal {
			continue
		}
		if duration > 0 && absInt(video.Duration-duration) > 8 {
			continue
		}
		candidate := strings.ToLower(cleanPeerTubeTitle(video.Name))
		if candidate != normalized && !strings.Contains(candidate, normalized) {
			continue
		}
		match = &video
		break
	}
	if match == nil {
		return fastMirror{}, false
	}
	detail, err := a.videoDetail(ctx, match.UUID)
	if err != nil {
		return fastMirror{}, false
	}
	bestURL, bestRes := "", 0
	for _, playlist := range detail.StreamingPlaylists {
		for _, file := range playlist.Files {
			if file.PlaylistURL == "" {
				continue
			}
			res := file.Resolution.ID
			if res <= 0 {
				res = parseResolution(file.Resolution.Label)
			}
			if res < 360 {
				continue
			}
			if bestURL == "" || res < bestRes {
				bestURL, bestRes = file.PlaylistURL, res
			}
		}
	}
	if bestURL == "" {
		for _, playlist := range detail.StreamingPlaylists {
			if playlist.PlaylistURL != "" {
				bestURL = playlist.PlaylistURL
				break
			}
		}
	}
	if bestURL == "" {
		return fastMirror{}, false
	}
	poster := ""
	for _, thumb := range detail.Thumbnails {
		if thumb.Width == 280 {
			poster = absoluteURL("https://videos.domainepublic.net", thumb.FileURL)
			break
		}
	}
	mirror := fastMirror{URL: bestURL, Protocol: "hls", Poster: poster}
	a.mu.Lock()
	a.mirrors[strings.TrimPrefix(mediaID, peerTubeSourceID+":")] = mirror
	for i := range a.films {
		if a.films[i].ID != mediaID {
			continue
		}
		a.films[i].Fast = true
		a.films[i].Subtitle = strings.ReplaceAll(a.films[i].Subtitle, "原片较慢", "快速")
		if poster != "" {
			a.films[i].PosterURL = poster
		}
	}
	a.mu.Unlock()
	return mirror, true
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (a *PeerTubeAdapter) videoDetail(ctx context.Context, uuid string) (*peerTubeDetail, error) {
	a.mu.RLock()
	if detail, ok := a.details[uuid]; ok {
		a.mu.RUnlock()
		return detail, nil
	}
	a.mu.RUnlock()
	endpoint := fmt.Sprintf("%s/api/v1/videos/%s", a.baseURL, url.PathEscape(uuid))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("peertube video: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("peertube video: %s", resp.Status)
	}
	var detail peerTubeDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, fmt.Errorf("peertube video: %w", err)
	}
	a.mu.Lock()
	a.details[uuid] = &detail
	a.mu.Unlock()
	return &detail, nil
}

func isPeerTubeFilm(name string) bool {
	lower := strings.ToLower(name)
	for _, blocked := range peerTubeBlocked {
		if strings.Contains(lower, blocked) {
			return false
		}
	}
	return true
}

func cleanPeerTubeTitle(name string) string {
	title := name
	for _, sep := range []string{" - ", " – ", " — "} {
		if i := strings.Index(title, sep); i > 0 {
			title = title[:i]
		}
	}
	for strings.HasSuffix(strings.TrimSpace(title), ")") {
		i := strings.LastIndex(title, "(")
		if i <= 0 {
			break
		}
		title = title[:i]
	}
	title = strings.NewReplacer("60fps", "", "4K", "", "4k", "").Replace(title)
	title = strings.Join(strings.Fields(title), " ")
	return strings.TrimSpace(strings.Trim(title, "\"'“”"))
}

func peerTubeThumbnail(base string, video peerTubeVideo) string {
	best, bestWidth := "", 1<<30
	for _, thumb := range video.Thumbnails {
		if thumb.FileURL == "" {
			continue
		}
		if thumb.Width >= 200 && thumb.Width < bestWidth {
			best, bestWidth = thumb.FileURL, thumb.Width
		}
	}
	if best == "" && video.ThumbnailPath != "" {
		best = video.ThumbnailPath
	}
	return absoluteURL(base, best)
}

func peerTubeSynopsis(description string) string {
	lines := strings.Split(strings.ReplaceAll(description, "\r", " "), "\n")
	var parts []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(strings.ToLower(line), "http") {
			continue
		}
		if strings.Contains(strings.ToLower(line), "blender.org/join") {
			continue
		}
		parts = append(parts, line)
		if len([]rune(strings.Join(parts, " "))) >= 120 {
			break
		}
	}
	text := strings.Join(parts, " ")
	runes := []rune(text)
	if len(runes) > 160 {
		text = string(runes[:160]) + "…"
	}
	if text == "" {
		return "Blender 基金会官方开放电影。"
	}
	return text
}

func peerTubeStream(base string, detail *peerTubeDetail) (string, string, error) {
	bestURL, bestRes := "", -1
	for _, file := range detail.Files {
		if file.FileURL == "" {
			continue
		}
		res := file.Resolution.ID
		if res <= 0 {
			res = parseResolution(file.Resolution.Label)
		}
		if res > 1080 {
			continue
		}
		if res > bestRes {
			bestURL, bestRes = file.FileURL, res
		}
	}
	if bestURL == "" {
		for _, file := range detail.Files {
			if file.FileURL != "" {
				bestURL = file.FileURL
				break
			}
		}
	}
	if bestURL != "" {
		return absoluteURL(base, bestURL), "mp4", nil
	}
	bestURL, bestRes = "", -1
	for _, playlist := range detail.StreamingPlaylists {
		for _, file := range playlist.Files {
			if file.PlaylistURL == "" {
				continue
			}
			res := file.Resolution.ID
			if res <= 0 {
				res = parseResolution(file.Resolution.Label)
			}
			if res > 720 {
				continue
			}
			if res > bestRes {
				bestURL, bestRes = file.PlaylistURL, res
			}
		}
	}
	if bestURL != "" {
		return absoluteURL(base, bestURL), "hls", nil
	}
	bestURL, bestRes = "", -1
	for _, playlist := range detail.StreamingPlaylists {
		if playlist.PlaylistURL == "" {
			continue
		}
		res := playlist.Resolution.ID
		if res <= 0 {
			res = parseResolution(playlist.Resolution.Label)
		}
		if res > 1080 {
			continue
		}
		if res > bestRes {
			bestURL, bestRes = playlist.PlaylistURL, res
		}
	}
	if bestURL == "" {
		for _, playlist := range detail.StreamingPlaylists {
			if playlist.PlaylistURL != "" {
				bestURL = playlist.PlaylistURL
				break
			}
		}
	}
	if bestURL != "" {
		return absoluteURL(base, bestURL), "hls", nil
	}
	return "", "", fmt.Errorf("peertube: no stream for %s", detail.Name)
}

func parseResolution(label string) int {
	label = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(label)), "p")
	n, _ := strconv.Atoi(label)
	return n
}

func absoluteURL(base, raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() {
		return raw
	}
	b, err := url.Parse(base)
	if err != nil {
		return raw
	}
	return b.ResolveReference(u).String()
}

var _ CatalogAdapter = (*PeerTubeAdapter)(nil)

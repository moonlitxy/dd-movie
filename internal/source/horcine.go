package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

const (
	horCineSourceID = "horcine"
	horCineBaseURL  = "https://videos.domainepublic.net"
	horCineChannel  = "chaine_horscine"
	horCineLimit    = 60
)

var horCineBlocked = []string{
	"bande annonce",
	"teaser",
	"trailer",
	"making of",
	"making-of",
	"interview",
	"entretien",
	"table ronde",
	"podcast",
	"live stream",
	"en direct",
	"conférence",
	"conference",
}

// HorsCineAdapter loads the public free-film channel on the fast
// videos.domainepublic.net PeerTube instance.
type HorsCineAdapter struct {
	baseURL string
	channel string
	client  *http.Client

	mu        sync.RWMutex
	films     []domain.Media
	durations map[string]int
	details   map[string]*peerTubeDetail
	count     int
}

func NewHorsCine() *HorsCineAdapter {
	return NewHorsCineAt(horCineBaseURL, horCineChannel)
}

func NewHorsCineAt(baseURL, channel string) *HorsCineAdapter {
	return &HorsCineAdapter{
		baseURL:   strings.TrimRight(baseURL, "/"),
		channel:   channel,
		client:    &http.Client{Timeout: 10 * time.Second},
		durations: make(map[string]int),
		details:   make(map[string]*peerTubeDetail),
	}
}

func (a *HorsCineAdapter) ID() string   { return horCineSourceID }
func (a *HorsCineAdapter) Name() string { return "HorsCiné 自由电影" }

func (a *HorsCineAdapter) Probe(ctx context.Context) error {
	films, err := a.Refresh(ctx)
	if err != nil {
		return err
	}
	if len(films) == 0 {
		return fmt.Errorf("horcine: no films")
	}
	return nil
}

func (a *HorsCineAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	a.mu.RLock()
	count := a.count
	a.mu.RUnlock()
	return []domain.Source{{
		ID:           horCineSourceID,
		Name:         a.Name(),
		Kind:         "peertube",
		Status:       "在线",
		LibraryCount: count,
	}}, nil
}

func (a *HorsCineAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	a.mu.RLock()
	if len(a.films) > 0 {
		out := append([]domain.Media(nil), a.films...)
		a.mu.RUnlock()
		return out, nil
	}
	a.mu.RUnlock()
	return a.Refresh(ctx)
}

func (a *HorsCineAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	endpoint := fmt.Sprintf("%s/api/v1/video-channels/%s/videos?count=%d&sort=-views",
		a.baseURL, url.PathEscape(a.channel), horCineLimit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("horcine list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("horcine list: %s", resp.Status)
	}
	var payload peerTubeList
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("horcine list: %w", err)
	}
	films := make([]domain.Media, 0, len(payload.Data))
	durations := make(map[string]int, len(payload.Data))
	for _, video := range payload.Data {
		if !video.IsLocal || video.Duration < 60 || isHorCineBlocked(video.Name) {
			continue
		}
		id := horCineSourceID + ":" + video.UUID
		title := cleanPeerTubeTitle(video.Name)
		if title == "" {
			continue
		}
		durations[id] = video.Duration
		films = append(films, domain.Media{
			ID:        id,
			Title:     title,
			Subtitle:  fmt.Sprintf("HorsCiné · %d 分钟 · 免费在线", max(1, (video.Duration+30)/60)),
			Score:     "免费",
			Badge:     "HorsCiné",
			PosterURL: peerTubeThumbnail(a.baseURL, video),
			Overview:  peerTubeSynopsis(video.Description),
			Fast:      true,
			Source:    horCineSourceID,
		})
	}
	a.mu.Lock()
	a.films = films
	a.durations = durations
	a.details = make(map[string]*peerTubeDetail)
	a.count = len(films)
	a.mu.Unlock()
	return append([]domain.Media(nil), films...), nil
}

func (a *HorsCineAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	a.mu.RLock()
	duration, ok := a.durations[mediaID]
	a.mu.RUnlock()
	if !ok {
		if _, err := a.Catalog(ctx); err != nil {
			return nil, err
		}
		a.mu.RLock()
		duration = a.durations[mediaID]
		a.mu.RUnlock()
	}
	return []domain.Episode{{
		ID:       mediaID + ":full",
		MediaID:  mediaID,
		Number:   1,
		Title:    "正片",
		Duration: duration,
	}}, nil
}

func (a *HorsCineAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != horCineSourceID {
		return domain.StreamPlan{}, fmt.Errorf("horcine: unknown source %s", sourceID)
	}
	uuid := strings.TrimPrefix(mediaID, horCineSourceID+":")
	if uuid == mediaID || uuid == "" {
		return domain.StreamPlan{}, fmt.Errorf("horcine: unknown media %s", mediaID)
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
		SourceID:  horCineSourceID,
		URL:       streamURL,
		Protocol:  protocol,
	}, nil
}

func (a *HorsCineAdapter) videoDetail(ctx context.Context, uuid string) (*peerTubeDetail, error) {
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
		return nil, fmt.Errorf("horcine video: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("horcine video: %s", resp.Status)
	}
	var detail peerTubeDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, fmt.Errorf("horcine video: %w", err)
	}
	a.mu.Lock()
	a.details[uuid] = &detail
	a.mu.Unlock()
	return &detail, nil
}

func isHorCineBlocked(name string) bool {
	lower := strings.ToLower(name)
	for _, blocked := range horCineBlocked {
		if strings.Contains(lower, blocked) {
			return true
		}
	}
	return false
}

var _ CatalogAdapter = (*HorsCineAdapter)(nil)

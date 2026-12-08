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

type RemoteAdapter struct {
	id      string
	name    string
	kind    string
	baseURL string
	apiKey  string
	userID  string
	client  *http.Client
	images  ImagePublisher

	mu        sync.RWMutex
	types     map[string]string
	durations map[string]int
	count     int
}

func NewEmby(baseURL, apiKey, userID string) *RemoteAdapter {
	return newRemote("emby", "Emby", "emby", baseURL, apiKey, userID)
}

func NewJellyfin(baseURL, apiKey, userID string) *RemoteAdapter {
	return newRemote("jellyfin", "Jellyfin", "jellyfin", baseURL, apiKey, userID)
}

func newRemote(id, name, kind, baseURL, apiKey, userID string) *RemoteAdapter {
	return &RemoteAdapter{
		id:        id,
		name:      name,
		kind:      kind,
		baseURL:   strings.TrimRight(baseURL, "/"),
		apiKey:    apiKey,
		userID:    userID,
		client:    &http.Client{Timeout: 8 * time.Second},
		types:     make(map[string]string),
		durations: make(map[string]int),
	}
}

func (a *RemoteAdapter) ID() string   { return a.id }
func (a *RemoteAdapter) Name() string { return a.name }

func (a *RemoteAdapter) Probe(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"/System/Info/Public", nil)
	if err != nil {
		return err
	}
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s probe: %s", a.name, resp.Status)
	}
	return nil
}

func (a *RemoteAdapter) SetHTTPClient(client *http.Client) {
	if client != nil {
		a.client = client
	}
}

func (a *RemoteAdapter) SetImagePublisher(images ImagePublisher) {
	a.images = images
}

func (a *RemoteAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	a.mu.RLock()
	count := a.count
	a.mu.RUnlock()
	return []domain.Source{{
		ID:           a.id,
		Name:         a.name,
		Kind:         a.kind,
		Status:       "在线",
		LibraryCount: count,
	}}, nil
}

func (a *RemoteAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	endpoint := fmt.Sprintf("%s/Items?Recursive=true&IncludeItemTypes=Movie,Series"+
		"&Fields=ProductionYear,RunTimeTicks,Overview,ImageTags,Type&SortBy=SortName&Limit=300",
		a.baseURL)
	if a.userID != "" {
		endpoint = fmt.Sprintf("%s/Users/%s/Items?Recursive=true&IncludeItemTypes=Movie,Series"+
			"&Fields=ProductionYear,RunTimeTicks,Overview,ImageTags,Type&SortBy=SortName&Limit=300",
			a.baseURL, url.PathEscape(a.userID))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s catalog: %w", a.name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s catalog: %s", a.name, resp.Status)
	}
	var payload struct {
		Items []struct {
			ID             string            `json:"Id"`
			Name           string            `json:"Name"`
			Type           string            `json:"Type"`
			ProductionYear int               `json:"ProductionYear"`
			RunTimeTicks   int64             `json:"RunTimeTicks"`
			Overview       string            `json:"Overview"`
			ImageTags      map[string]string `json:"ImageTags"`
		} `json:"Items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("%s catalog: %w", a.name, err)
	}
	out := make([]domain.Media, 0, len(payload.Items))
	types := make(map[string]string, len(payload.Items))
	durations := make(map[string]int, len(payload.Items))
	for _, item := range payload.Items {
		if item.ID == "" || item.Name == "" {
			continue
		}
		mediaID := a.id + ":" + item.ID
		duration := int(item.RunTimeTicks / 10_000_000)
		types[mediaID] = item.Type
		durations[mediaID] = duration
		kind := "影片"
		if item.Type == "Series" {
			kind = "剧集"
		}
		subtitle := fmt.Sprintf("%s %s", a.name, kind)
		if item.ProductionYear > 0 {
			subtitle += fmt.Sprintf(" · %d", item.ProductionYear)
		}
		if duration > 0 {
			subtitle += fmt.Sprintf(" · %d 分钟", max(1, duration/60))
		}
		poster := ""
		if tag := item.ImageTags["Primary"]; tag != "" && a.images != nil {
			raw := fmt.Sprintf("%s/Items/%s/Images/Primary?maxWidth=640&tag=%s",
				a.baseURL, url.PathEscape(item.ID), url.QueryEscape(tag))
			if local, err := a.images.PublishImage(ctx, raw, map[string]string{
				"X-Emby-Token": a.apiKey,
			}); err == nil {
				poster = local
			}
		}
		out = append(out, domain.Media{
			ID:        mediaID,
			Title:     item.Name,
			Subtitle:  subtitle,
			Score:     a.name,
			Badge:     a.name + " 媒体库",
			PosterURL: poster,
			Overview:  remoteSynopsis(item.Overview),
			Fast:      true,
			Source:    a.id,
		})
	}
	a.mu.Lock()
	a.types = types
	a.durations = durations
	a.count = len(out)
	a.mu.Unlock()
	return out, nil
}

func (a *RemoteAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	return a.Catalog(ctx)
}

func (a *RemoteAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	a.mu.RLock()
	mediaType := a.types[mediaID]
	duration := a.durations[mediaID]
	a.mu.RUnlock()
	rawID := mediaID
	if strings.HasPrefix(mediaID, a.id+":") {
		rawID = strings.TrimPrefix(mediaID, a.id+":")
	}
	if mediaType == "Movie" || (mediaType == "" && duration > 0) {
		return []domain.Episode{{
			ID:       rawID,
			MediaID:  mediaID,
			Number:   1,
			Title:    "正片",
			Duration: duration,
		}}, nil
	}
	u := fmt.Sprintf("%s/Shows/%s/Episodes?UserId=%s", a.baseURL, url.PathEscape(rawID), url.QueryEscape(a.userID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s episodes: %s", a.name, resp.Status)
	}
	var payload struct {
		Items []struct {
			ID           string `json:"Id"`
			Name         string `json:"Name"`
			IndexNumber  int    `json:"IndexNumber"`
			RunTimeTicks int64  `json:"RunTimeTicks"`
		} `json:"Items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make([]domain.Episode, 0, len(payload.Items))
	for i, item := range payload.Items {
		number := item.IndexNumber
		if number <= 0 {
			number = i + 1
		}
		out = append(out, domain.Episode{
			ID:       item.ID,
			MediaID:  mediaID,
			Number:   number,
			Title:    item.Name,
			Duration: int(item.RunTimeTicks / 10_000_000),
		})
	}
	return out, nil
}

func (a *RemoteAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != a.id {
		return domain.StreamPlan{}, fmt.Errorf("%s: unknown source %s", a.name, sourceID)
	}
	q := url.Values{}
	q.Set("static", "true")
	return domain.StreamPlan{
		MediaID:   mediaID,
		EpisodeID: episodeID,
		SourceID:  a.id,
		URL:       fmt.Sprintf("%s/Videos/%s/stream?%s", a.baseURL, url.PathEscape(episodeID), q.Encode()),
		Protocol:  "http",
		Headers:   map[string]string{"X-Emby-Token": a.apiKey},
	}, nil
}

func (a *RemoteAdapter) authorize(req *http.Request) {
	req.Header.Set("X-Emby-Token", a.apiKey)
	req.Header.Set("Accept", "application/json")
}

func remoteSynopsis(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) > 180 {
		return string(runes[:180]) + "…"
	}
	return text
}

var _ Adapter = (*RemoteAdapter)(nil)
var _ CatalogAdapter = (*RemoteAdapter)(nil)

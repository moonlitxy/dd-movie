package source

import (
	"context"
	"fmt"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type Adapter interface {
	ID() string
	Name() string
	Probe(ctx context.Context) error
	Sources(ctx context.Context) ([]domain.Source, error)
	Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error)
	Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error)
}

// CatalogAdapter is an adapter whose library can be listed and refreshed.
type CatalogAdapter interface {
	Adapter
	Catalog(ctx context.Context) ([]domain.Media, error)
	Refresh(ctx context.Context) ([]domain.Media, error)
}

// ImagePublisher serves a remote image through a local URL, adding headers
// such as an Emby token without exposing it to the UI.
type ImagePublisher interface {
	PublishImage(ctx context.Context, rawURL string, headers map[string]string) (string, error)
}

type MockAdapter struct {
	sources  []domain.Source
	episodes map[string][]domain.Episode
}

func NewMockAdapter() *MockAdapter {
	return &MockAdapter{
		sources: []domain.Source{
			{ID: "emby", Name: "Emby 4K", Kind: "emby", Status: "在线", LatencyMS: 12, LibraryCount: 2841},
			{ID: "jellyfin", Name: "Jellyfin", Kind: "jellyfin", Status: "在线", LatencyMS: 24, LibraryCount: 1096},
			{ID: "webdav", Name: "WebDAV", Kind: "webdav", Status: "在线", LatencyMS: 86, LibraryCount: 412},
			{ID: "local", Name: "本地", Kind: "local", Status: "已断开", LatencyMS: 0, LibraryCount: 630},
		},
		episodes: make(map[string][]domain.Episode),
	}
}

func (m *MockAdapter) ID() string   { return "mock" }
func (m *MockAdapter) Name() string { return "Mock 片源" }

func (m *MockAdapter) Probe(ctx context.Context) error { return nil }

func (m *MockAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	out := make([]domain.Source, len(m.sources))
	copy(out, m.sources)
	return out, nil
}

func (m *MockAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	if list, ok := m.episodes[mediaID]; ok {
		return append([]domain.Episode(nil), list...), nil
	}
	list := make([]domain.Episode, 24)
	for i := range list {
		n := i + 1
		list[i] = domain.Episode{
			ID:       fmt.Sprintf("%s-e%02d", mediaID, n),
			MediaID:  mediaID,
			Number:   n,
			Title:    episodeTitle(n),
			Duration: 42*60 + n*37,
		}
	}
	m.episodes[mediaID] = list
	return append([]domain.Episode(nil), list...), nil
}

func (m *MockAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	for _, src := range m.sources {
		if src.ID == sourceID {
			if src.Status != "在线" {
				return domain.StreamPlan{}, fmt.Errorf("source %s is offline", sourceID)
			}
			return domain.StreamPlan{
				MediaID:   mediaID,
				EpisodeID: episodeID,
				SourceID:  sourceID,
				URL:       fmt.Sprintf("mock://%s/%s/%s", sourceID, mediaID, episodeID),
				Protocol:  "mock",
			}, nil
		}
	}
	return domain.StreamPlan{}, fmt.Errorf("unknown source %s", sourceID)
}

func episodeTitle(n int) string {
	titles := []string{
		"夜班公交", "十年前的来信", "旧城地图", "雨夜的信号", "雾中的人", "灯塔熄灭",
		"空白录音", "霓虹不熄", "第二条街", "对面楼的人", "黎明之前", "无人接听",
	}
	return titles[(n-1)%len(titles)]
}

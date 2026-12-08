package source

import (
	"context"
	"fmt"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

// PublicStream is one playable file of an open film.
type PublicStream struct {
	URL      string
	Protocol string
}

// PublicFilm is a freely licensed film that can be streamed from its
// publisher without an account or a token.
type PublicFilm struct {
	Media    domain.Media
	Duration int
	Streams  []PublicStream
}

var publicFilms = []PublicFilm{
	{
		Media: domain.Media{
			ID:        "sintel",
			Title:     "Sintel",
			Subtitle:  "辛特尔 · 2010 · 动画 · 14 分钟 · 快速",
			Score:     "CC-BY 3.0",
			Badge:     "Blender 开放电影",
			PosterURL: "https://durian.blender.org/wp-content/uploads/2009/10/sintel-wallpaper-dragon.jpg",
			Overview:  "少女辛特尔在荒原上救下一只幼龙，命运却把她推向一场漫长的追寻。",
			Fast:      true,
			Source:    "public",
		},
		Duration: 888,
		Streams: []PublicStream{{
			URL:      "https://d2zihajmogu5jn.cloudfront.net/sintel/master.m3u8",
			Protocol: "hls",
		}},
	},
	{
		Media: domain.Media{
			ID:        "tears-of-steel",
			Title:     "Tears of Steel",
			Subtitle:  "钢之泪 · 2012 · 科幻 · 12 分钟 · 快速",
			Score:     "CC-BY 3.0",
			Badge:     "Blender 开放电影",
			PosterURL: "https://mango.blender.org/wp-content/uploads/2013/05/01_thom_celia_bridge.jpg",
			Overview:  "未来的阿姆斯特丹，一群科学家试图阻止失控机器人摧毁城市。",
			Fast:      true,
			Source:    "public",
		},
		Duration: 734,
		Streams: []PublicStream{
			{
				URL:      "https://demo.unified-streaming.com/k8s/features/stable/video/tears-of-steel/tears-of-steel.ism/tears-of-steel-audio_eng=128002-video_eng=2200000.m3u8",
				Protocol: "hls",
			},
			{
				URL:      "https://download.blender.org/demo/movies/ToS/tears_of_steel_720p.mov",
				Protocol: "mov",
			},
		},
	},
	{
		Media: domain.Media{
			ID:        "big-buck-bunny",
			Title:     "Big Buck Bunny",
			Subtitle:  "大雄兔 · 2008 · 动画 · 10 分钟 · 快速",
			Score:     "CC-BY 3.0",
			Badge:     "Blender 开放电影",
			PosterURL: "https://peach.blender.org/wp-content/uploads/title_anouncement.jpg",
			Overview:  "温和的大兔子被三只小动物捉弄后，决定用自己的方式回敬它们。",
			Fast:      true,
			Source:    "public",
		},
		Duration: 634,
		Streams: []PublicStream{{
			URL:      "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8",
			Protocol: "hls",
		}},
	},
	{
		Media: domain.Media{
			ID:        "elephants-dream",
			Title:     "Elephants Dream",
			Subtitle:  "大象之梦 · 2006 · 动画 · 11 分钟 · 快速",
			Score:     "CC-BY 2.5",
			Badge:     "Blender 开放电影",
			PosterURL: "https://orange.blender.org/wp-content/themes/orange/images/common/ed_header.jpg",
			Overview:  "两个人在一座不断变化的机械世界里行走，真相在对话与幻象之间浮现。",
			Fast:      true,
			Source:    "public",
		},
		Duration: 658,
		Streams: []PublicStream{{
			URL:      "https://download.blender.org/ED/elephantsdream-720-h264-st-aac.mov",
			Protocol: "mov",
		}},
	},
}

// PublicFilms returns the bundled open-film catalog.
func PublicFilms() []PublicFilm {
	out := make([]PublicFilm, len(publicFilms))
	copy(out, publicFilms)
	return out
}

type PublicAdapter struct {
}

func NewPublicAdapter() *PublicAdapter {
	return &PublicAdapter{}
}

func (a *PublicAdapter) ID() string   { return "public" }
func (a *PublicAdapter) Name() string { return "Blender 开放电影" }

func (a *PublicAdapter) Probe(ctx context.Context) error { return nil }

func (a *PublicAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	return []domain.Source{{
		ID:           "public",
		Name:         a.Name(),
		Kind:         "open",
		Status:       "在线",
		LibraryCount: len(publicFilms),
	}}, nil
}

func (a *PublicAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	out := make([]domain.Media, 0, len(publicFilms))
	for _, film := range publicFilms {
		out = append(out, film.Media)
	}
	return out, nil
}

func (a *PublicAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	return a.Catalog(ctx)
}

func (a *PublicAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	for _, film := range publicFilms {
		if film.Media.ID != mediaID {
			continue
		}
		return []domain.Episode{{
			ID:       film.Media.ID + "-full",
			MediaID:  film.Media.ID,
			Number:   1,
			Title:    "正片",
			Duration: film.Duration,
		}}, nil
	}
	return nil, nil
}

func (a *PublicAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != "public" {
		return domain.StreamPlan{}, fmt.Errorf("public: unknown source %s", sourceID)
	}
	for _, film := range publicFilms {
		if film.Media.ID != mediaID || len(film.Streams) == 0 {
			continue
		}
		stream := film.Streams[0]
		return domain.StreamPlan{
			MediaID:   mediaID,
			EpisodeID: episodeID,
			SourceID:  "public",
			URL:       stream.URL,
			Protocol:  stream.Protocol,
		}, nil
	}
	return domain.StreamPlan{}, fmt.Errorf("public: unknown media %s", mediaID)
}

var _ Adapter = (*PublicAdapter)(nil)
var _ CatalogAdapter = (*PublicAdapter)(nil)

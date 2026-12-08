package source

import (
	"context"
	"fmt"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type DemoAdapter struct{}

type demoSource struct {
	id       string
	name     string
	url      string
	protocol string
}

var demoSources = []demoSource{
	{
		id:       "demo-apple",
		name:     "Apple 演示 HLS",
		url:      "https://devstreaming-cdn.apple.com/videos/streaming/examples/img_bipbop_adv_example_fmp4/master.m3u8",
		protocol: "hls",
	},
	{
		id:       "demo-mux",
		name:     "Mux 演示 HLS",
		url:      "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8",
		protocol: "hls",
	},
	{
		id:       "demo-mp4",
		name:     "Big Buck Bunny MP4",
		url:      "https://test-videos.co.uk/vids/bigbuckbunny/mp4/h264/720/Big_Buck_Bunny_720_10s_1MB.mp4",
		protocol: "mp4",
	},
}

func NewDemoAdapter() *DemoAdapter { return &DemoAdapter{} }

func (a *DemoAdapter) ID() string   { return "demo" }
func (a *DemoAdapter) Name() string { return "公开演示片源" }

func (a *DemoAdapter) Probe(ctx context.Context) error { return nil }

func (a *DemoAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	out := make([]domain.Source, 0, len(demoSources))
	for _, src := range demoSources {
		out = append(out, domain.Source{
			ID:           src.id,
			Name:         src.name,
			Kind:         "demo",
			Status:       "在线",
			LatencyMS:    0,
			LibraryCount: 3,
		})
	}
	return out, nil
}

func (a *DemoAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	return []domain.Episode{
		{ID: "demo-e01", MediaID: mediaID, Number: 1, Title: "公开演示 01", Duration: 60},
		{ID: "demo-e02", MediaID: mediaID, Number: 2, Title: "公开演示 02", Duration: 60},
		{ID: "demo-e03", MediaID: mediaID, Number: 3, Title: "公开演示 03", Duration: 60},
	}, nil
}

func (a *DemoAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	for _, src := range demoSources {
		if src.id == sourceID {
			return domain.StreamPlan{
				MediaID:   mediaID,
				EpisodeID: episodeID,
				SourceID:  sourceID,
				URL:       src.url,
				Protocol:  src.protocol,
			}, nil
		}
	}
	return domain.StreamPlan{}, fmt.Errorf("demo: unknown source %s", sourceID)
}

var _ Adapter = (*DemoAdapter)(nil)

package playback

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/progress"
	"github.com/moonlitxy/dd-movie/internal/source"
)

type Service struct {
	adapter  source.Adapter
	progress progress.Store

	mu       sync.RWMutex
	sourceID string
	proxy    *Proxy
}

func New(adapter source.Adapter, store progress.Store) *Service {
	return &Service{adapter: adapter, progress: store, sourceID: "emby"}
}

func (s *Service) Sources(ctx context.Context) ([]domain.Source, error) {
	list, err := s.adapter.Sources(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	active := s.sourceID
	s.mu.RUnlock()
	for i := range list {
		list[i].Active = list[i].ID == active
	}
	return list, nil
}

func (s *Service) Probe(ctx context.Context) error {
	return s.adapter.Probe(ctx)
}

func (s *Service) ProbeAll(ctx context.Context) []source.ProbeResult {
	if registry, ok := s.adapter.(*source.Registry); ok {
		return registry.ProbeAll(ctx)
	}
	start := time.Now()
	err := s.adapter.Probe(ctx)
	return []source.ProbeResult{{
		AdapterID: s.adapter.ID(),
		Name:      s.adapter.Name(),
		Latency:   time.Since(start),
		Err:       err,
	}}
}

func (s *Service) SetSource(ctx context.Context, id string) error {
	list, err := s.adapter.Sources(ctx)
	if err != nil {
		return err
	}
	for _, src := range list {
		if src.ID == id {
			if src.Status != "在线" {
				return fmt.Errorf("source %s is offline", id)
			}
			s.mu.Lock()
			s.sourceID = id
			s.mu.Unlock()
			return nil
		}
	}
	return fmt.Errorf("unknown source %s", id)
}

func (s *Service) CurrentSource() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sourceID
}

func (s *Service) SetProxy(proxy *Proxy) {
	s.mu.Lock()
	s.proxy = proxy
	s.mu.Unlock()
}

func (s *Service) Close() error {
	s.mu.Lock()
	proxy := s.proxy
	s.proxy = nil
	s.mu.Unlock()
	if proxy != nil {
		return proxy.Close()
	}
	return nil
}

func (s *Service) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	return s.adapter.Episodes(ctx, mediaID)
}

func (s *Service) Resolve(ctx context.Context, mediaID, episodeID string) (domain.StreamPlan, error) {
	plan, err := s.adapter.Resolve(ctx, s.CurrentSource(), mediaID, episodeID)
	if err != nil {
		return domain.StreamPlan{}, err
	}
	s.mu.RLock()
	proxy := s.proxy
	s.mu.RUnlock()
	if proxy != nil && plan.URL != "" && len(plan.Headers) > 0 && plan.Protocol != "mock" {
		url, err := proxy.Publish(plan)
		if err != nil {
			return domain.StreamPlan{}, err
		}
		plan.URL = url
	}
	return plan, nil
}

func (s *Service) SaveProgress(ctx context.Context, p domain.WatchProgress) error {
	return s.progress.Save(ctx, p)
}

func (s *Service) Resume(ctx context.Context, mediaID string) (domain.WatchProgress, bool, error) {
	return s.progress.Get(ctx, mediaID)
}

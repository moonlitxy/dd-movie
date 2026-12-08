package source

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type Registry struct {
	mu       sync.RWMutex
	adapters []Adapter
	bySource map[string]Adapter
	order    []string
}

func NewRegistry() *Registry {
	return &Registry{bySource: make(map[string]Adapter)}
}

func (r *Registry) Add(ctx context.Context, adapter Adapter) error {
	sources, err := adapter.Sources(ctx)
	if err != nil {
		return err
	}
	if len(sources) == 0 {
		return fmt.Errorf("%s has no sources", adapter.Name())
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters = append(r.adapters, adapter)
	for _, src := range sources {
		if _, exists := r.bySource[src.ID]; !exists {
			r.order = append(r.order, src.ID)
		}
		r.bySource[src.ID] = adapter
	}
	return nil
}

func (r *Registry) Remove(ctx context.Context, adapterID string) {
	r.mu.Lock()
	kept := r.adapters[:0]
	for _, adapter := range r.adapters {
		if adapter.ID() != adapterID {
			kept = append(kept, adapter)
		}
	}
	r.adapters = kept
	r.bySource = make(map[string]Adapter)
	r.order = nil
	adapters := append([]Adapter(nil), r.adapters...)
	r.mu.Unlock()
	for _, adapter := range adapters {
		_ = r.Add(ctx, adapter)
	}
}

func (r *Registry) ID() string   { return "registry" }
func (r *Registry) Name() string { return "片源注册表" }

func (r *Registry) Probe(ctx context.Context) error {
	var errs []error
	for _, result := range r.ProbeAll(ctx) {
		if result.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", result.Name, result.Err))
		}
	}
	return errors.Join(errs...)
}

type ProbeResult struct {
	AdapterID string
	Name      string
	Latency   time.Duration
	Err       error
}

func (r *Registry) ProbeAll(ctx context.Context) []ProbeResult {
	r.mu.RLock()
	adapters := append([]Adapter(nil), r.adapters...)
	r.mu.RUnlock()
	out := make([]ProbeResult, 0, len(adapters))
	for _, adapter := range adapters {
		start := time.Now()
		err := adapter.Probe(ctx)
		out = append(out, ProbeResult{
			AdapterID: adapter.ID(),
			Name:      adapter.Name(),
			Latency:   time.Since(start),
			Err:       err,
		})
	}
	return out
}

func (r *Registry) Sources(ctx context.Context) ([]domain.Source, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Source, 0, len(r.order))
	for _, id := range r.order {
		adapter := r.bySource[id]
		list, err := adapter.Sources(ctx)
		if err != nil {
			continue
		}
		for _, src := range list {
			if src.ID == id {
				out = append(out, src)
				break
			}
		}
	}
	return out, nil
}

func (r *Registry) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	r.mu.RLock()
	adapters := append([]Adapter(nil), r.adapters...)
	r.mu.RUnlock()
	var lastErr error
	for _, adapter := range adapters {
		list, err := adapter.Episodes(ctx, mediaID)
		if err != nil {
			lastErr = err
			continue
		}
		if len(list) > 0 {
			return list, nil
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, nil
}

func (r *Registry) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	r.mu.RLock()
	adapter := r.bySource[sourceID]
	r.mu.RUnlock()
	if adapter == nil {
		return domain.StreamPlan{}, fmt.Errorf("registry: unknown source %s", sourceID)
	}
	return adapter.Resolve(ctx, sourceID, mediaID, episodeID)
}

func (r *Registry) AdapterForSource(sourceID string) Adapter {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.bySource[sourceID]
}

var _ Adapter = (*Registry)(nil)

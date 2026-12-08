package progress

import (
	"context"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type Store interface {
	Save(ctx context.Context, p domain.WatchProgress) error
	Get(ctx context.Context, mediaID string) (domain.WatchProgress, bool, error)
}

type Memory struct {
	mu    sync.RWMutex
	items map[string]domain.WatchProgress
}

func NewMemory() *Memory {
	return &Memory{items: make(map[string]domain.WatchProgress)}
}

func (m *Memory) Save(ctx context.Context, p domain.WatchProgress) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = time.Now()
	}
	m.items[p.MediaID] = p
	return nil
}

func (m *Memory) Get(ctx context.Context, mediaID string) (domain.WatchProgress, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.items[mediaID]
	return p, ok, nil
}

package settings

import (
	"context"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/sqlite"
)

type SourceConfig struct {
	ID        string
	Kind      string
	Name      string
	URL       string
	Username  string
	SecretRef string
	Status    string
	LatencyMS int
	CheckedAt time.Time
}

type SourceStore interface {
	List(ctx context.Context) ([]SourceConfig, error)
	Save(ctx context.Context, cfg SourceConfig) error
	Delete(ctx context.Context, id string) error
}

type SecretStore interface {
	Set(key string, value []byte) error
	Get(key string) ([]byte, error)
	Delete(key string) error
}

type MyGoSecrets struct{}

func NewMyGoSecrets() MyGoSecrets { return MyGoSecrets{} }

func (MyGoSecrets) Set(key string, value []byte) error { return mygo.Secrets.Set(key, value) }
func (MyGoSecrets) Get(key string) ([]byte, error)     { return mygo.Secrets.Get(key) }
func (MyGoSecrets) Delete(key string) error            { return mygo.Secrets.Delete(key) }

type MemorySecrets struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func NewMemorySecrets() *MemorySecrets {
	return &MemorySecrets{data: make(map[string][]byte)}
}

func (m *MemorySecrets) Set(key string, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = append([]byte(nil), value...)
	return nil
}

func (m *MemorySecrets) Get(key string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]byte(nil), m.data[key]...), nil
}

func (m *MemorySecrets) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

type MemorySourceStore struct {
	mu   sync.RWMutex
	byID map[string]SourceConfig
}

func NewMemorySourceStore() *MemorySourceStore {
	return &MemorySourceStore{byID: make(map[string]SourceConfig)}
}

func (m *MemorySourceStore) List(ctx context.Context) ([]SourceConfig, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]SourceConfig, 0, len(m.byID))
	for _, cfg := range m.byID {
		out = append(out, cfg)
	}
	return out, nil
}

func (m *MemorySourceStore) Save(ctx context.Context, cfg SourceConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byID[cfg.ID] = cfg
	return nil
}

func (m *MemorySourceStore) Delete(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byID, id)
	return nil
}

type SQLiteSourceStore struct {
	db *sqlite.DB
}

func OpenSQLiteSourceStore(ctx context.Context, path string) (*SQLiteSourceStore, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, err
	}
	if _, err := db.Execute(ctx, `
		CREATE TABLE IF NOT EXISTS source_configs (
			id         TEXT PRIMARY KEY,
			kind       TEXT NOT NULL,
			name       TEXT NOT NULL,
			url        TEXT NOT NULL,
			username   TEXT NOT NULL,
			secret_ref TEXT NOT NULL,
			last_status TEXT NOT NULL DEFAULT '',
			latency_ms  INTEGER NOT NULL DEFAULT 0,
			checked_at  INTEGER NOT NULL DEFAULT 0
		)
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	for _, stmt := range []string{
		`ALTER TABLE source_configs ADD COLUMN last_status TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE source_configs ADD COLUMN latency_ms INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE source_configs ADD COLUMN checked_at INTEGER NOT NULL DEFAULT 0`,
	} {
		_, _ = db.Execute(ctx, stmt)
	}
	return &SQLiteSourceStore{db: db}, nil
}

func (s *SQLiteSourceStore) List(ctx context.Context) ([]SourceConfig, error) {
	rows, err := s.db.Query(ctx, `SELECT id, kind, name, url, username, secret_ref, last_status, latency_ms, checked_at FROM source_configs ORDER BY name`)
	if err != nil {
		return nil, err
	}
	out := make([]SourceConfig, 0, len(rows.Values))
	for _, row := range rows.Values {
		out = append(out, SourceConfig{
			ID:        text(row[0]),
			Kind:      text(row[1]),
			Name:      text(row[2]),
			URL:       text(row[3]),
			Username:  text(row[4]),
			SecretRef: text(row[5]),
			Status:    text(row[6]),
			LatencyMS: int(number(row[7])),
			CheckedAt: time.Unix(number(row[8]), 0),
		})
	}
	return out, nil
}

func (s *SQLiteSourceStore) Save(ctx context.Context, cfg SourceConfig) error {
	_, err := s.db.Execute(ctx, `
		INSERT INTO source_configs (id, kind, name, url, username, secret_ref, last_status, latency_ms, checked_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			kind = excluded.kind,
			name = excluded.name,
			url = excluded.url,
			username = excluded.username,
			secret_ref = excluded.secret_ref,
			last_status = excluded.last_status,
			latency_ms = excluded.latency_ms,
			checked_at = excluded.checked_at
	`, cfg.ID, cfg.Kind, cfg.Name, cfg.URL, cfg.Username, cfg.SecretRef, cfg.Status, cfg.LatencyMS, cfg.CheckedAt.Unix())
	return err
}

func (s *SQLiteSourceStore) Delete(ctx context.Context, id string) error {
	_, err := s.db.Execute(ctx, `DELETE FROM source_configs WHERE id = ?`, id)
	return err
}

func (s *SQLiteSourceStore) Close() error { return s.db.Close() }

func text(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func number(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case float64:
		return int64(n)
	default:
		return 0
	}
}

var (
	_ SourceStore = (*MemorySourceStore)(nil)
	_ SourceStore = (*SQLiteSourceStore)(nil)
	_ SecretStore = MyGoSecrets{}
	_ SecretStore = (*MemorySecrets)(nil)
)

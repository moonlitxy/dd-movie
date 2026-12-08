package progress

import (
	"context"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/moonlitxy/dd-movie/internal/domain"
)

type SQLite struct {
	db *sqlite.DB
}

func OpenSQLite(ctx context.Context, path string) (*SQLite, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, err
	}
	if _, err := db.Execute(ctx, `
		CREATE TABLE IF NOT EXISTS watch_progress (
			media_id   TEXT PRIMARY KEY,
			episode_id TEXT NOT NULL,
			position   REAL NOT NULL,
			duration   REAL NOT NULL,
			updated_at INTEGER NOT NULL
		)
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Save(ctx context.Context, p domain.WatchProgress) error {
	if p.UpdatedAt.IsZero() {
		p.UpdatedAt = time.Now()
	}
	_, err := s.db.Execute(ctx, `
		INSERT INTO watch_progress (media_id, episode_id, position, duration, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(media_id) DO UPDATE SET
			episode_id = excluded.episode_id,
			position = excluded.position,
			duration = excluded.duration,
			updated_at = excluded.updated_at
	`, p.MediaID, p.EpisodeID, p.Position, p.Duration, p.UpdatedAt.Unix())
	return err
}

func (s *SQLite) Get(ctx context.Context, mediaID string) (domain.WatchProgress, bool, error) {
	rows, err := s.db.Query(ctx, `
		SELECT episode_id, position, duration, updated_at
		FROM watch_progress
		WHERE media_id = ?
	`, mediaID)
	if err != nil {
		return domain.WatchProgress{}, false, err
	}
	if len(rows.Values) == 0 {
		return domain.WatchProgress{}, false, nil
	}
	row := rows.Values[0]
	p := domain.WatchProgress{
		MediaID:   mediaID,
		EpisodeID: asString(row[0]),
		Position:  asFloat(row[1]),
		Duration:  asFloat(row[2]),
		UpdatedAt: time.Unix(asInt(row[3]), 0),
	}
	return p, true, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	default:
		return 0
	}
}

func asInt(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case float64:
		return int64(n)
	default:
		return 0
	}
}

var _ Store = (*SQLite)(nil)

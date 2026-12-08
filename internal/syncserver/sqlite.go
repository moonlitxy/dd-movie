package syncserver

import (
	"context"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/moonlitxy/dd-movie/internal/domain"
)

type SQLiteStore struct {
	db *sqlite.DB
}

func OpenSQLite(ctx context.Context, path string) (*SQLiteStore, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, err
	}
	if _, err := db.Execute(ctx, `
		CREATE TABLE IF NOT EXISTS sync_progress (
			user_id    TEXT NOT NULL,
			media_id   TEXT NOT NULL,
			episode_id TEXT NOT NULL,
			position   REAL NOT NULL,
			duration   REAL NOT NULL,
			device     TEXT NOT NULL,
			updated_at INTEGER NOT NULL,
			PRIMARY KEY (user_id, media_id)
		)
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Save(ctx context.Context, user string, p domain.WatchProgress) error {
	if user == "" {
		user = "default"
	}
	_, err := s.db.Execute(ctx, `
		INSERT INTO sync_progress (user_id, media_id, episode_id, position, duration, device, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, media_id) DO UPDATE SET
			episode_id = excluded.episode_id,
			position = excluded.position,
			duration = excluded.duration,
			device = excluded.device,
			updated_at = excluded.updated_at
	`, user, p.MediaID, p.EpisodeID, p.Position, p.Duration, p.Device, p.UpdatedAt.Unix())
	return err
}

func (s *SQLiteStore) Get(ctx context.Context, user, mediaID string) (domain.WatchProgress, bool) {
	if user == "" {
		user = "default"
	}
	rows, err := s.db.Query(ctx, `
		SELECT episode_id, position, duration, device, updated_at
		FROM sync_progress
		WHERE user_id = ? AND media_id = ?
	`, user, mediaID)
	if err != nil || len(rows.Values) == 0 {
		return domain.WatchProgress{}, false
	}
	row := rows.Values[0]
	return domain.WatchProgress{
		MediaID:   mediaID,
		EpisodeID: str(row[0]),
		Position:  num(row[1]),
		Duration:  num(row[2]),
		Device:    str(row[3]),
		UpdatedAt: time.Unix(int64(num(row[4])), 0),
	}, true
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func num(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	default:
		return 0
	}
}

var _ ProgressStore = (*SQLiteStore)(nil)

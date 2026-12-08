package syncserver

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type Store struct {
	mu    sync.RWMutex
	path  string
	items map[string]domain.WatchProgress
}

type ProgressStore interface {
	Save(ctx context.Context, user string, p domain.WatchProgress) error
	Get(ctx context.Context, user, mediaID string) (domain.WatchProgress, bool)
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, items: make(map[string]domain.WatchProgress)}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s.items); err != nil {
		return nil, err
	}
	for key, value := range s.items {
		if !strings.Contains(key, "\x00") {
			delete(s.items, key)
			s.items["default\x00"+key] = value
		}
	}
	return s, nil
}

func (s *Store) Save(ctx context.Context, user string, p domain.WatchProgress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[userKey(user, p.MediaID)] = p
	if s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Get(ctx context.Context, user, mediaID string) (domain.WatchProgress, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.items[userKey(user, mediaID)]
	return p, ok
}

func userKey(user, mediaID string) string {
	if user == "" {
		user = "default"
	}
	return user + "\x00" + mediaID
}

func Handler(store ProgressStore, token string) http.Handler {
	return handler(store, func(r *http.Request) (string, bool) {
		if token != "" && r.Header.Get("X-Sync-Token") != token {
			return "", false
		}
		return requestUser(r), true
	})
}

func HandlerWithAuth(store ProgressStore, users map[string]string) http.Handler {
	return handler(store, func(r *http.Request) (string, bool) {
		if len(users) == 0 {
			return requestUser(r), true
		}
		user, ok := users[r.Header.Get("X-Sync-Token")]
		if !ok || user == "" {
			return "", false
		}
		return user, true
	})
}

type userFunc func(*http.Request) (string, bool)

func handler(store ProgressStore, auth userFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sync/progress" {
			http.NotFound(w, r)
			return
		}
		user, ok := auth(r)
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case http.MethodPost:
			var p domain.WatchProgress
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			if p.MediaID == "" || p.EpisodeID == "" {
				http.Error(w, "mediaId and episodeId are required", http.StatusBadRequest)
				return
			}
			if err := store.Save(r.Context(), user, p); err != nil {
				http.Error(w, "store failed", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case http.MethodGet:
			mediaID := r.URL.Query().Get("mediaId")
			if mediaID == "" {
				http.Error(w, "mediaId is required", http.StatusBadRequest)
				return
			}
			p, ok := store.Get(r.Context(), user, mediaID)
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(p)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

func requestUser(r *http.Request) string {
	if user := strings.TrimSpace(r.Header.Get("X-User-ID")); user != "" {
		return user
	}
	return "default"
}

var _ ProgressStore = (*Store)(nil)

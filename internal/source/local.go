package source

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type LocalAdapter struct {
	root string

	mu       sync.Mutex
	episodes map[string]domain.Episode
	paths    map[string]string
}

func NewLocal(root string) *LocalAdapter {
	return &LocalAdapter{
		root:     root,
		episodes: make(map[string]domain.Episode),
		paths:    make(map[string]string),
	}
}

func (a *LocalAdapter) ID() string   { return "local" }
func (a *LocalAdapter) Name() string { return "本地" }

func (a *LocalAdapter) Probe(ctx context.Context) error {
	info, err := os.Stat(a.root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("local: %s is not a directory", a.root)
	}
	return nil
}

func (a *LocalAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	status := "在线"
	if info, err := os.Stat(a.root); err != nil || !info.IsDir() {
		status = "已断开"
	}
	count := 0
	if list, err := a.Catalog(ctx); err == nil {
		count = len(list)
	}
	return []domain.Source{{
		ID:           "local",
		Name:         "本地",
		Kind:         "local",
		Status:       status,
		LibraryCount: count,
	}}, nil
}

func (a *LocalAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	entries, err := os.ReadDir(a.root)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Media, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if entry.IsDir() {
			count := countVideoFiles(filepath.Join(a.root, name))
			if count == 0 {
				continue
			}
			out = append(out, domain.Media{
				ID:       name,
				Title:    name,
				Subtitle: fmt.Sprintf("本地目录 · %d 个视频", count),
				Badge:    "本地",
				Source:   "local",
				Fast:     true,
			})
			continue
		}
		if isVideoName(name) {
			out = append(out, domain.Media{
				ID:       "file:" + name,
				Title:    strings.TrimSuffix(name, filepath.Ext(name)),
				Subtitle: "本地影片",
				Badge:    "本地",
				Source:   "local",
				Fast:     true,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out, nil
}

func (a *LocalAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	return a.Catalog(ctx)
}

func (a *LocalAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	if strings.HasPrefix(mediaID, "file:") {
		name := strings.TrimPrefix(mediaID, "file:")
		file, err := safeJoin(a.root, name)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(file)
		if err != nil || info.IsDir() {
			return nil, fmt.Errorf("local: %s is not a video file", name)
		}
		id := "local:" + mediaID + ":01"
		ep := domain.Episode{
			ID:      id,
			MediaID: mediaID,
			Number:  1,
			Title:   "正片",
		}
		a.mu.Lock()
		a.episodes[id] = ep
		a.paths[id] = file
		a.mu.Unlock()
		return []domain.Episode{ep}, nil
	}
	dir, err := safeJoin(a.root, mediaID)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".mp4", ".mov", ".m4v", ".mkv", ".webm":
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	out := make([]domain.Episode, 0, len(files))
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, name := range files {
		number := i + 1
		id := fmt.Sprintf("local:%s:%02d", mediaID, number)
		ep := domain.Episode{
			ID:      id,
			MediaID: mediaID,
			Number:  number,
			Title:   strings.TrimSuffix(name, filepath.Ext(name)),
		}
		out = append(out, ep)
		a.episodes[id] = ep
		a.paths[id] = filepath.Join(dir, name)
	}
	return out, nil
}

func (a *LocalAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != "local" {
		return domain.StreamPlan{}, fmt.Errorf("local: unknown source %s", sourceID)
	}
	a.mu.Lock()
	path := a.paths[episodeID]
	a.mu.Unlock()
	if path == "" {
		if _, err := a.Episodes(ctx, mediaID); err != nil {
			return domain.StreamPlan{}, err
		}
		a.mu.Lock()
		path = a.paths[episodeID]
		a.mu.Unlock()
	}
	if path == "" {
		return domain.StreamPlan{}, fmt.Errorf("local: episode %s not found", episodeID)
	}
	return domain.StreamPlan{
		MediaID:   mediaID,
		EpisodeID: episodeID,
		SourceID:  "local",
		Protocol:  "file",
		FilePath:  path,
	}, nil
}

func safeJoin(root, name string) (string, error) {
	cleanRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if filepath.IsAbs(name) {
		return "", fmt.Errorf("absolute media id")
	}
	joined := filepath.Join(cleanRoot, filepath.Clean(name))
	rel, err := filepath.Rel(cleanRoot, joined)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("media id escapes root")
	}
	return joined, nil
}

func isVideoName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov", ".m4v", ".mkv", ".webm":
		return true
	}
	return false
}

func countVideoFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() && isVideoName(entry.Name()) {
			count++
		}
	}
	return count
}

var _ Adapter = (*LocalAdapter)(nil)
var _ CatalogAdapter = (*LocalAdapter)(nil)

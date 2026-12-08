package source

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type WebDAVAdapter struct {
	baseURL  string
	username string
	password string
	client   *http.Client

	mu       sync.Mutex
	episodes map[string]domain.Episode
	paths    map[string]string
	count    int
}

func NewWebDAV(baseURL, username, password string) *WebDAVAdapter {
	return &WebDAVAdapter{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		client:   &http.Client{Timeout: 10 * time.Second},
		episodes: make(map[string]domain.Episode),
		paths:    make(map[string]string),
	}
}

func (a *WebDAVAdapter) ID() string   { return "webdav" }
func (a *WebDAVAdapter) Name() string { return "WebDAV" }

func (a *WebDAVAdapter) Probe(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", a.baseURL+"/", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Depth", "0")
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("webdav probe: %s", resp.Status)
	}
	return nil
}

func (a *WebDAVAdapter) SetHTTPClient(client *http.Client) {
	if client != nil {
		a.client = client
	}
}

func (a *WebDAVAdapter) Sources(ctx context.Context) ([]domain.Source, error) {
	a.mu.Lock()
	count := a.count
	a.mu.Unlock()
	return []domain.Source{{ID: "webdav", Name: "WebDAV", Kind: "webdav", Status: "在线", LibraryCount: count}}, nil
}

func (a *WebDAVAdapter) Catalog(ctx context.Context) ([]domain.Media, error) {
	hrefs, err := a.listHrefs(ctx, "")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Media, 0, len(hrefs))
	for _, href := range hrefs {
		rel := strings.TrimPrefix(href, "/")
		if rel == "" || rel == "." {
			continue
		}
		if strings.HasSuffix(href, "/") {
			name := path.Base(strings.TrimSuffix(rel, "/"))
			if name == "." || name == "/" || name == "" {
				continue
			}
			out = append(out, domain.Media{
				ID:       strings.TrimSuffix(rel, "/"),
				Title:    name,
				Subtitle: "WebDAV 目录",
				Badge:    "WebDAV",
				Source:   "webdav",
				Fast:     true,
			})
			continue
		}
		if !isVideoName(href) {
			continue
		}
		name := path.Base(rel)
		out = append(out, domain.Media{
			ID:       "file:" + rel,
			Title:    strings.TrimSuffix(name, path.Ext(name)),
			Subtitle: "WebDAV 影片",
			Badge:    "WebDAV",
			Source:   "webdav",
			Fast:     true,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	a.mu.Lock()
	a.count = len(out)
	a.mu.Unlock()
	return out, nil
}

func (a *WebDAVAdapter) Refresh(ctx context.Context) ([]domain.Media, error) {
	return a.Catalog(ctx)
}

func (a *WebDAVAdapter) Episodes(ctx context.Context, mediaID string) ([]domain.Episode, error) {
	if strings.HasPrefix(mediaID, "file:") {
		name := strings.TrimPrefix(mediaID, "file:")
		clean, err := webDAVPath(name)
		if err != nil {
			return nil, err
		}
		id := "webdav:" + mediaID + ":01"
		ep := domain.Episode{
			ID:      id,
			MediaID: mediaID,
			Number:  1,
			Title:   "正片",
		}
		a.mu.Lock()
		a.episodes[id] = ep
		a.paths[id] = clean
		a.mu.Unlock()
		return []domain.Episode{ep}, nil
	}
	dir, err := webDAVPath(mediaID)
	if err != nil {
		return nil, err
	}
	hrefs, err := a.listHrefs(ctx, dir)
	if err != nil {
		return nil, err
	}
	var videos []string
	for _, href := range hrefs {
		if strings.HasSuffix(href, "/") {
			continue
		}
		if isVideoName(href) {
			videos = append(videos, href)
		}
	}
	sort.Strings(videos)
	out := make([]domain.Episode, 0, len(videos))
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, href := range videos {
		name := path.Base(href)
		number := i + 1
		id := fmt.Sprintf("webdav:%s:%02d", mediaID, number)
		ep := domain.Episode{
			ID:      id,
			MediaID: mediaID,
			Number:  number,
			Title:   strings.TrimSuffix(name, path.Ext(name)),
		}
		out = append(out, ep)
		a.episodes[id] = ep
		a.paths[id] = strings.TrimPrefix(href, "/")
	}
	return out, nil
}

func (a *WebDAVAdapter) listHrefs(ctx context.Context, dir string) ([]string, error) {
	raw := a.baseURL + "/"
	if dir != "" {
		raw = a.baseURL + "/" + escapePath(dir) + "/"
	}
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", raw, strings.NewReader(propfindBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Depth", "1")
	req.Header.Set("Content-Type", "application/xml")
	a.authorize(req)
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("webdav list: %s", resp.Status)
	}
	var multi struct {
		Responses []struct {
			Href string `xml:"href"`
		} `xml:"response"`
	}
	if err := xml.NewDecoder(resp.Body).Decode(&multi); err != nil {
		return nil, err
	}
	hrefs := make([]string, 0, len(multi.Responses))
	for _, item := range multi.Responses {
		hrefs = append(hrefs, a.relativeHref(item.Href))
	}
	return hrefs, nil
}

func (a *WebDAVAdapter) relativeHref(href string) string {
	u, err := url.Parse(a.baseURL)
	if err != nil {
		return href
	}
	base := strings.TrimSuffix(u.Path, "/")
	if base == "" {
		return href
	}
	if href == base {
		return "/"
	}
	if strings.HasPrefix(href, base+"/") {
		return strings.TrimPrefix(href, base)
	}
	return href
}

func (a *WebDAVAdapter) Resolve(ctx context.Context, sourceID, mediaID, episodeID string) (domain.StreamPlan, error) {
	if sourceID != "webdav" {
		return domain.StreamPlan{}, fmt.Errorf("webdav: unknown source %s", sourceID)
	}
	a.mu.Lock()
	href := a.paths[episodeID]
	a.mu.Unlock()
	if href == "" {
		if _, err := a.Episodes(ctx, mediaID); err != nil {
			return domain.StreamPlan{}, err
		}
		a.mu.Lock()
		href = a.paths[episodeID]
		a.mu.Unlock()
	}
	if href == "" {
		return domain.StreamPlan{}, fmt.Errorf("webdav: episode %s not found", episodeID)
	}
	plan := domain.StreamPlan{
		MediaID:   mediaID,
		EpisodeID: episodeID,
		SourceID:  "webdav",
		URL:       a.baseURL + "/" + escapePath(href),
		Protocol:  "http",
	}
	if a.username != "" {
		plan.Headers = map[string]string{"Authorization": basicAuth(a.username, a.password)}
	}
	return plan, nil
}

func (a *WebDAVAdapter) authorize(req *http.Request) {
	if a.username != "" {
		req.Header.Set("Authorization", basicAuth(a.username, a.password))
	}
}

func webDAVPath(mediaID string) (string, error) {
	if mediaID == "" || strings.HasPrefix(mediaID, "/") {
		return "", fmt.Errorf("webdav: invalid media id")
	}
	clean := path.Clean(mediaID)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("webdav: invalid media id")
	}
	return clean, nil
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func basicAuth(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

const propfindBody = `<?xml version="1.0"?>
<d:propfind xmlns:d="DAV:">
  <d:prop><d:displayname/><d:getcontentlength/></d:prop>
</d:propfind>`

var _ Adapter = (*WebDAVAdapter)(nil)
var _ CatalogAdapter = (*WebDAVAdapter)(nil)

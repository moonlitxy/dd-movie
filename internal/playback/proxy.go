package playback

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

func (p *Proxy) PublishImage(_ context.Context, rawURL string, headers map[string]string) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("image has no URL")
	}
	token := imageToken(rawURL, headers)
	p.mu.Lock()
	p.entries[token] = proxyEntry{
		plan:      domain.StreamPlan{URL: rawURL, Headers: headers, Protocol: "image"},
		expiresAt: time.Now().Add(2 * time.Hour),
	}
	p.mu.Unlock()
	path := "/media/" + token
	if p.ln == nil {
		return path, nil
	}
	return "http://" + p.ln.Addr().String() + path, nil
}

func imageToken(rawURL string, headers map[string]string) string {
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	hash := sha256.New()
	_, _ = hash.Write([]byte(rawURL))
	for _, key := range keys {
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write([]byte(key))
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write([]byte(headers[key]))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

type Proxy struct {
	ln     net.Listener
	srv    *http.Server
	client *http.Client

	mu      sync.RWMutex
	entries map[string]proxyEntry
}

type proxyEntry struct {
	plan      domain.StreamPlan
	expiresAt time.Time
}

func NewProxy() (*Proxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p := NewProxyHandler()
	p.ln = ln
	p.srv = &http.Server{Handler: p.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = p.srv.Serve(ln) }()
	return p, nil
}

func NewProxyHandler() *Proxy {
	return &Proxy{
		client:  &http.Client{Transport: http.DefaultTransport},
		entries: make(map[string]proxyEntry),
	}
}

func (p *Proxy) Close() error {
	if p.srv != nil {
		_ = p.srv.Close()
	}
	if p.ln == nil {
		return nil
	}
	return p.ln.Close()
}

func (p *Proxy) SetHTTPClient(client *http.Client) {
	if client != nil {
		p.client = client
	}
}

func (p *Proxy) Publish(plan domain.StreamPlan) (string, error) {
	path, err := p.PublishPath(plan)
	if err != nil {
		return "", err
	}
	if p.ln == nil {
		return path, nil
	}
	return "http://" + p.ln.Addr().String() + path, nil
}

func (p *Proxy) PublishPath(plan domain.StreamPlan) (string, error) {
	if plan.URL == "" && plan.FilePath == "" {
		return "", fmt.Errorf("stream plan has no source")
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw[:])
	p.mu.Lock()
	p.entries[token] = proxyEntry{plan: plan, expiresAt: time.Now().Add(2 * time.Hour)}
	p.mu.Unlock()
	return "/media/" + token, nil
}

func (p *Proxy) Handler() http.Handler {
	return http.HandlerFunc(p.serveHTTP)
}

func (p *Proxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token := strings.TrimPrefix(r.URL.Path, "/media/")
	if token == "" || token == r.URL.Path {
		http.NotFound(w, r)
		return
	}
	p.mu.RLock()
	entry, ok := p.entries[token]
	p.mu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		http.NotFound(w, r)
		return
	}
	if entry.plan.FilePath != "" {
		p.serveFile(w, r, entry.plan.FilePath)
		return
	}
	p.serveRemote(w, r, entry.plan)
}

func (p *Proxy) serveFile(w http.ResponseWriter, r *http.Request, path string) {
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if ct := mime.TypeByExtension(filepath.Ext(path)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

func (p *Proxy) serveRemote(w http.ResponseWriter, r *http.Request, plan domain.StreamPlan) {
	req, err := http.NewRequestWithContext(r.Context(), r.Method, plan.URL, nil)
	if err != nil {
		http.Error(w, "bad upstream URL", http.StatusBadGateway)
		return
	}
	for k, v := range plan.Headers {
		req.Header.Set(k, v)
	}
	for _, key := range []string{"Range", "If-Range", "Accept"} {
		if value := r.Header.Get(key); value != "" {
			req.Header.Set(key, value)
		}
	}
	resp, err := p.client.Do(req)
	if err != nil {
		http.Error(w, "upstream unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if isHLSPlaylist(plan.URL, resp.Header.Get("Content-Type")) {
		p.servePlaylist(w, r, resp, plan)
		return
	}
	for _, key := range []string{
		"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges",
		"Cache-Control", "ETag", "Last-Modified",
	} {
		if value := resp.Header.Get(key); value != "" {
			w.Header().Set(key, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}

func isHLSPlaylist(rawURL, contentType string) bool {
	if strings.Contains(strings.ToLower(contentType), "mpegurl") {
		return true
	}
	u, err := url.Parse(rawURL)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".m3u8")
}

func (p *Proxy) servePlaylist(w http.ResponseWriter, r *http.Request, resp *http.Response, plan domain.StreamPlan) {
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		http.Error(w, "upstream playlist unavailable", http.StatusBadGateway)
		return
	}
	base, err := url.Parse(plan.URL)
	if err != nil {
		http.Error(w, "bad playlist URL", http.StatusBadGateway)
		return
	}
	var out strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(string(body)))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			out.WriteByte('\n')
			continue
		}
		if strings.HasPrefix(line, "#") {
			out.WriteString(p.rewriteTagURI(line, base, plan.Headers))
			out.WriteByte('\n')
			continue
		}
		ref, err := url.Parse(line)
		if err != nil {
			out.WriteString(line)
			out.WriteByte('\n')
			continue
		}
		child := plan
		child.URL = base.ResolveReference(ref).String()
		tokenPath, err := p.PublishPath(child)
		if err != nil {
			out.WriteString(line)
			out.WriteByte('\n')
			continue
		}
		out.WriteString(tokenPath)
		out.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		http.Error(w, "bad playlist", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = io.WriteString(w, out.String())
	}
}

func (p *Proxy) rewriteTagURI(line string, base *url.URL, headers map[string]string) string {
	const marker = `URI="`
	start := strings.Index(line, marker)
	if start < 0 {
		return line
	}
	valueStart := start + len(marker)
	end := strings.Index(line[valueStart:], `"`)
	if end < 0 {
		return line
	}
	raw := line[valueStart : valueStart+end]
	ref, err := url.Parse(raw)
	if err != nil {
		return line
	}
	plan := domain.StreamPlan{URL: base.ResolveReference(ref).String(), Headers: headers}
	tokenPath, err := p.PublishPath(plan)
	if err != nil {
		return line
	}
	return line[:valueStart] + tokenPath + line[valueStart+end:]
}

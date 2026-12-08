package tests

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/domain"
	"github.com/moonlitxy/dd-movie/internal/playback"
)

func TestProxyImageAddsHeaders(t *testing.T) {
	var gotToken string
	proxy := playback.NewProxyHandler()
	proxy.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotToken = r.Header.Get("X-Emby-Token")
		return &http.Response{
			StatusCode: http.StatusOK,
			Header: http.Header{
				"Content-Type":   []string{"image/jpeg"},
				"Content-Length": []string{"3"},
			},
			Body: io.NopCloser(strings.NewReader("IMG")),
		}, nil
	})})
	url, err := proxy.PublishImage(context.Background(),
		"http://emby.local/Items/1/Images/Primary",
		map[string]string{"X-Emby-Token": "secret"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	proxy.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "IMG" {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if gotToken != "secret" {
		t.Fatalf("token = %q", gotToken)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("content-type = %q", got)
	}
}

func TestProxyLocalRange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := os.WriteFile(path, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	proxy := playback.NewProxyHandler()
	url, err := proxy.Publish(domain.StreamPlan{FilePath: path})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Range", "bytes=2-5")
	rec := httptest.NewRecorder()
	proxy.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent {
		t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != "2345" {
		t.Fatalf("body = %q", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Range"); got != "bytes 2-5/10" {
		t.Fatalf("content-range = %q", got)
	}
}

func TestProxyRemoteHeadersAndRange(t *testing.T) {
	var gotRange, gotToken string
	proxy := playback.NewProxyHandler()
	proxy.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotRange = r.Header.Get("Range")
		gotToken = r.Header.Get("X-Emby-Token")
		return &http.Response{
			StatusCode: http.StatusPartialContent,
			Header: http.Header{
				"Content-Range":  []string{"bytes 0-3/10"},
				"Accept-Ranges":  []string{"bytes"},
				"Content-Type":   []string{"video/mp4"},
				"Content-Length": []string{"4"},
			},
			Body: io.NopCloser(strings.NewReader("0123")),
		}, nil
	})})
	url, err := proxy.Publish(domain.StreamPlan{
		URL:     "http://emby.local/Videos/e1/stream",
		Headers: map[string]string{"X-Emby-Token": "secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Range", "bytes=0-3")
	rec := httptest.NewRecorder()
	proxy.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "0123" {
		t.Fatalf("status=%d body=%q", rec.Code, rec.Body.String())
	}
	if gotRange != "bytes=0-3" || gotToken != "secret" {
		t.Fatalf("range=%q token=%q", gotRange, gotToken)
	}
}

func TestProxyHLSPlaylistRewrite(t *testing.T) {
	var childHost, childToken string
	proxy := playback.NewProxyHandler()
	proxy.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/playlist.m3u8":
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/vnd.apple.mpegurl"}},
				Body: io.NopCloser(strings.NewReader(`#EXTM3U
#EXT-X-KEY:METHOD=AES-128,URI="key.bin"
#EXTINF:6,
segment1.ts
#EXTINF:6,
segment2.ts
`)),
			}, nil
		case "/segment1.ts":
			childHost = r.URL.String()
			childToken = r.Header.Get("X-Emby-Token")
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("SEG"))}, nil
		default:
			return &http.Response{StatusCode: http.StatusNotFound, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
		}
	})})
	url, err := proxy.Publish(domain.StreamPlan{
		URL:     "http://origin/playlist.m3u8",
		Headers: map[string]string{"X-Emby-Token": "secret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	proxy.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "segment1.ts") || !strings.Contains(body, "/media/") {
		t.Fatalf("playlist not rewritten:\n%s", body)
	}
	if !strings.Contains(body, `URI="/media/`) {
		t.Fatalf("key URI not rewritten:\n%s", body)
	}

	var child string
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "/media/") {
			child = line
			break
		}
	}
	if child == "" {
		t.Fatal("no child token")
	}
	childRec := httptest.NewRecorder()
	proxy.Handler().ServeHTTP(childRec, httptest.NewRequest(http.MethodGet, child, nil))
	if childRec.Code != http.StatusOK || childRec.Body.String() != "SEG" {
		t.Fatalf("child status=%d body=%q", childRec.Code, childRec.Body.String())
	}
	if childHost != "http://origin/segment1.ts" || childToken != "secret" {
		t.Fatalf("child host=%q token=%q", childHost, childToken)
	}
}

package tests

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/moonlitxy/dd-movie/internal/source"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEmbyAdapterEpisodesAndResolve(t *testing.T) {
	var gotToken string
	adapter := source.NewEmby("http://emby.local", "secret-token", "user-1")
	adapter.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotToken = r.Header.Get("X-Emby-Token")
		if !strings.HasSuffix(r.URL.Path, "/Shows/night/Episodes") {
			return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(""))}, nil
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{"Items":[
				{"Id":"emby-e1","Name":"夜班公交","IndexNumber":1,"RunTimeTicks":27980000000},
				{"Id":"emby-e2","Name":"十年前的来信","IndexNumber":2,"RunTimeTicks":26980000000}
			]}`)),
		}, nil
	})})

	list, err := adapter.Episodes(context.Background(), "night")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[1].Title != "十年前的来信" {
		t.Fatalf("episodes = %+v", list)
	}
	if list[0].Duration != 2798 {
		t.Fatalf("duration = %d, want 2798", list[0].Duration)
	}
	if gotToken != "secret-token" {
		t.Fatalf("token = %q", gotToken)
	}

	plan, err := adapter.Resolve(context.Background(), "emby", "night", "emby-e1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.URL, "/Videos/emby-e1/stream") {
		t.Fatalf("url = %q", plan.URL)
	}
	if strings.Contains(plan.URL, "secret-token") {
		t.Fatal("token must not be in stream URL")
	}
	if plan.Headers["X-Emby-Token"] != "secret-token" {
		t.Fatalf("headers = %+v", plan.Headers)
	}
}

func TestJellyfinAdapterIdentity(t *testing.T) {
	adapter := source.NewJellyfin("http://nas.local:8096", "key", "user")
	if adapter.ID() != "jellyfin" || adapter.Name() != "Jellyfin" {
		t.Fatalf("adapter = %s/%s", adapter.ID(), adapter.Name())
	}
	sources, err := adapter.Sources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 1 || sources[0].Kind != "jellyfin" {
		t.Fatalf("sources = %+v", sources)
	}
}

func TestWebDAVAdapter(t *testing.T) {
	var method, depth, auth string
	adapter := source.NewWebDAV("http://dav.local", "user", "pass")
	adapter.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		method, depth, auth = r.Method, r.Header.Get("Depth"), r.Header.Get("Authorization")
		return &http.Response{
			StatusCode: http.StatusMultiStatus,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`<?xml version="1.0"?>
<d:multistatus xmlns:d="DAV:">
  <d:response><d:href>/media/night/E01.mp4</d:href></d:response>
  <d:response><d:href>/media/night/E02.mkv</d:href></d:response>
  <d:response><d:href>/media/night/</d:href></d:response>
</d:multistatus>`)),
		}, nil
	})})
	list, err := adapter.Episodes(context.Background(), "night")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[1].Title != "E02" {
		t.Fatalf("episodes = %+v", list)
	}
	if method != "PROPFIND" || depth != "1" || auth != "Basic dXNlcjpwYXNz" {
		t.Fatalf("method=%q depth=%q auth=%q", method, depth, auth)
	}
	plan, err := adapter.Resolve(context.Background(), "webdav", "night", list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if plan.URL != "http://dav.local/media/night/E01.mp4" {
		t.Fatalf("url = %q", plan.URL)
	}
	if plan.Headers["Authorization"] != "Basic dXNlcjpwYXNz" {
		t.Fatalf("headers = %+v", plan.Headers)
	}
}

func TestWebDAVCatalogAndFileMedia(t *testing.T) {
	adapter := source.NewWebDAV("http://dav.local", "user", "pass")
	adapter.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusMultiStatus,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`<?xml version="1.0"?>
<d:multistatus xmlns:d="DAV:">
  <d:response><d:href>/</d:href></d:response>
  <d:response><d:href>/Movie A/</d:href></d:response>
  <d:response><d:href>/Loose.mkv</d:href></d:response>
</d:multistatus>`)),
		}, nil
	})})
	list, err := adapter.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("catalog = %+v", list)
	}
	if list[0].Title != "Loose" || list[1].Title != "Movie A" {
		t.Fatalf("titles = %q, %q", list[0].Title, list[1].Title)
	}
	if list[0].Source != "webdav" || !list[0].Fast {
		t.Fatalf("loose media = %+v", list[0])
	}
	eps, err := adapter.Episodes(context.Background(), "file:Loose.mkv")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 1 {
		t.Fatalf("episodes = %+v", eps)
	}
	plan, err := adapter.Resolve(context.Background(), "webdav", "file:Loose.mkv", eps[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if plan.URL != "http://dav.local/Loose.mkv" {
		t.Fatalf("url = %q", plan.URL)
	}
}

type fakeImagePublisher struct {
	gotURL     string
	gotHeaders map[string]string
}

func (f *fakeImagePublisher) PublishImage(ctx context.Context, rawURL string, headers map[string]string) (string, error) {
	f.gotURL = rawURL
	f.gotHeaders = headers
	return "http://local/image", nil
}

func TestEmbyCatalogAndMovieEpisodes(t *testing.T) {
	publisher := &fakeImagePublisher{}
	var gotToken string
	adapter := source.NewEmby("http://emby.local", "secret-token", "user-1")
	adapter.SetImagePublisher(publisher)
	adapter.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotToken = r.Header.Get("X-Emby-Token")
		if strings.HasSuffix(r.URL.Path, "/Users/user-1/Items") {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{"Items":[
					{"Id":"m1","Name":"Movie One","Type":"Movie","ProductionYear":2020,"RunTimeTicks":72000000000,"Overview":"A movie.","ImageTags":{"Primary":"tag1"}},
					{"Id":"s1","Name":"Series One","Type":"Series"}
				]}`)),
			}, nil
		}
		return &http.Response{StatusCode: http.StatusNotFound, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
	})})
	list, err := adapter.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("catalog = %+v", list)
	}
	if list[0].ID != "emby:m1" || list[0].Source != "emby" || !list[0].Fast {
		t.Fatalf("movie = %+v", list[0])
	}
	if list[0].PosterURL != "http://local/image" {
		t.Fatalf("poster = %q", list[0].PosterURL)
	}
	if !strings.Contains(publisher.gotURL, "/Items/m1/Images/Primary") {
		t.Fatalf("image URL = %q", publisher.gotURL)
	}
	if publisher.gotHeaders["X-Emby-Token"] != "secret-token" || gotToken != "secret-token" {
		t.Fatalf("token = %q / %q", publisher.gotHeaders["X-Emby-Token"], gotToken)
	}
	eps, err := adapter.Episodes(context.Background(), "emby:m1")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 1 || eps[0].Title != "正片" || eps[0].Duration != 7200 {
		t.Fatalf("episodes = %+v", eps)
	}
}

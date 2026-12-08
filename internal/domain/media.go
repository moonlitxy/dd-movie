package domain

import "time"

type Media struct {
	ID        string
	Title     string
	Subtitle  string
	Score     string
	Badge     string
	PosterURL string
	Overview  string
	Fast      bool
	Source    string
}

type ContinueItem struct {
	Media    Media
	Episode  string
	Remain   string
	Progress float64
}

type RankItem struct {
	Media Media
	Heat  string
}

type Source struct {
	ID           string
	Name         string
	Kind         string
	Status       string
	LatencyMS    int
	LibraryCount int
	Active       bool
}

type Episode struct {
	ID       string
	MediaID  string
	Number   int
	Title    string
	Duration int
}

type StreamPlan struct {
	MediaID   string
	EpisodeID string
	SourceID  string
	URL       string
	Protocol  string
	Headers   map[string]string
	FilePath  string
}

type WatchProgress struct {
	MediaID   string
	EpisodeID string
	Position  float64
	Duration  float64
	Device    string
	UpdatedAt time.Time
}

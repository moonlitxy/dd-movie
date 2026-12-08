package syncer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/moonlitxy/dd-movie/internal/domain"
)

type Client struct {
	BaseURL  string
	DeviceID string
	Token    string
	UserID   string
	HTTP     *http.Client
}

func New(baseURL, deviceID string) *Client {
	return &Client{
		BaseURL:  baseURL,
		DeviceID: deviceID,
		UserID:   "default",
		HTTP:     &http.Client{Timeout: 8 * time.Second},
	}
}

func (c *Client) Push(ctx context.Context, progress domain.WatchProgress) error {
	body, err := json.Marshal(progress)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/sync/progress", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Device-ID", c.DeviceID)
	req.Header.Set("X-User-ID", c.UserID)
	if c.Token != "" {
		req.Header.Set("X-Sync-Token", c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("sync push: %s", resp.Status)
	}
	return nil
}

func (c *Client) Pull(ctx context.Context, mediaID string) (domain.WatchProgress, bool, error) {
	u := c.BaseURL + "/sync/progress?mediaId=" + url.QueryEscape(mediaID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return domain.WatchProgress{}, false, err
	}
	req.Header.Set("X-Device-ID", c.DeviceID)
	req.Header.Set("X-User-ID", c.UserID)
	if c.Token != "" {
		req.Header.Set("X-Sync-Token", c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return domain.WatchProgress{}, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return domain.WatchProgress{}, false, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.WatchProgress{}, false, fmt.Errorf("sync pull: %s", resp.Status)
	}
	var progress domain.WatchProgress
	if err := json.NewDecoder(resp.Body).Decode(&progress); err != nil {
		return domain.WatchProgress{}, false, err
	}
	return progress, true, nil
}

package system

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
)

type GotifyClient struct {
	client *http.Client
}

func NewGotifyClient() *GotifyClient {
	return &GotifyClient{client: &http.Client{Timeout: 5 * time.Second}}
}

func (c *GotifyClient) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasGotify() {
		return appErrors.New(appErrors.NotifyGotifyNotConfigured)
	}
	base := strings.TrimRight(strings.TrimSpace(settings.GotifyURL), "/")
	token := url.QueryEscape(strings.TrimSpace(settings.GotifyToken))
	payload, _ := json.Marshal(map[string]any{
		"title": title, "message": message, "priority": settings.GotifyPriority,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/message?token="+token,
		bytes.NewReader(payload))
	if err != nil {
		return appErrors.New(appErrors.NotifySendFailed)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		slog.Error("Gotify 通知发送失败", "title", title, "error", err.Error())
		return appErrors.New(appErrors.NotifySendFailed)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		slog.Error("Gotify 通知发送失败", "title", title, "status", resp.StatusCode, "body", string(snippet))
		return appErrors.New(appErrors.NotifySendFailed)
	}
	slog.Info("Gotify 通知已发送", "title", title)
	return nil
}

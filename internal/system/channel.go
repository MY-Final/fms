package system

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
)

const (
	ChannelEmail    = "EMAIL"
	ChannelGotify   = "GOTIFY"
	ChannelWeCom    = "WECOM"
	ChannelTelegram = "TELEGRAM"
	ChannelBark     = "BARK"
	ChannelNtfy     = "NTFY"
	ChannelWebhook  = "WEBHOOK"
)

var allChannels = []string{
	ChannelEmail,
	ChannelGotify,
	ChannelWeCom,
	ChannelTelegram,
	ChannelBark,
	ChannelNtfy,
	ChannelWebhook,
}

// ChannelSender 通知渠道发送器统一接口。
type ChannelSender interface {
	Send(ctx context.Context, settings Settings, title, message string) error
}

type channelEventKey struct{}

// withNotifyEvent 将事件名注入 context，供 Webhook payload 读取。
func withNotifyEvent(ctx context.Context, event string) context.Context {
	return context.WithValue(ctx, channelEventKey{}, event)
}

func notifyEventFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(channelEventKey{}).(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return "NOTIFICATION"
}

func newChannelHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Second}
}

func doChannelRequest(ctx context.Context, client *http.Client, channel, method, targetURL string,
	headers map[string]string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, targetURL, bytes.NewReader(body))
	if err != nil {
		slog.Warn("构造通知请求失败", "channel", channel)
		return nil, appErrors.New(appErrors.NotifySendFailed)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		slog.Warn("通知发送请求失败", "channel", channel, "error", err.Error())
		return nil, appErrors.New(appErrors.NotifySendFailed)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Warn("通知发送返回非 2xx", "channel", channel, "status", resp.StatusCode)
		return respBody, appErrors.New(appErrors.NotifySendFailed)
	}
	slog.Info("通知渠道发送成功", "channel", channel, "status", resp.StatusCode)
	return respBody, nil
}

// WeComSender 企业微信群机器人发送器。
type WeComSender struct {
	client *http.Client
}

func NewWeComSender() *WeComSender {
	return &WeComSender{client: newChannelHTTPClient()}
}

func (s *WeComSender) BuildPayload(title, message string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": "**" + title + "**\n" + message,
		},
	})
}

func (s *WeComSender) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasWeCom() {
		return appErrors.New(appErrors.NotifyChannelNotConfigured)
	}
	payload, err := s.BuildPayload(title, message)
	if err != nil {
		return err
	}
	respBody, err := doChannelRequest(ctx, s.client, ChannelWeCom, http.MethodPost,
		strings.TrimSpace(settings.WecomWebhook),
		map[string]string{"Content-Type": "application/json"}, payload)
	if err != nil {
		return err
	}
	var res struct {
		ErrCode int `json:"errcode"`
	}
	if err := json.Unmarshal(respBody, &res); err == nil && res.ErrCode != 0 {
		slog.Warn("企业微信通知返回业务错误", "channel", ChannelWeCom, "errcode", res.ErrCode)
		return appErrors.New(appErrors.NotifySendFailed)
	}
	return nil
}

// TelegramSender Telegram Bot 发送器。
type TelegramSender struct {
	client  *http.Client
	baseURL string
}

func NewTelegramSender() *TelegramSender {
	return &TelegramSender{client: newChannelHTTPClient(), baseURL: "https://api.telegram.org"}
}

func (s *TelegramSender) BuildPayload(chatID, title, message string) ([]byte, error) {
	text := "<b>" + html.EscapeString(title) + "</b>\n" + html.EscapeString(message)
	return json.Marshal(map[string]any{
		"chat_id":    strings.TrimSpace(chatID),
		"text":       text,
		"parse_mode": "HTML",
	})
}

func (s *TelegramSender) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasTelegram() {
		return appErrors.New(appErrors.NotifyChannelNotConfigured)
	}
	payload, err := s.BuildPayload(settings.TelegramChatID, title, message)
	if err != nil {
		return err
	}
	base := strings.TrimRight(s.baseURL, "/")
	endpoint := base + "/bot" + url.PathEscape(strings.TrimSpace(settings.TelegramBotToken)) + "/sendMessage"
	_, err = doChannelRequest(ctx, s.client, ChannelTelegram, http.MethodPost, endpoint,
		map[string]string{"Content-Type": "application/json"}, payload)
	return err
}

// BarkSender Bark 推送发送器。
type BarkSender struct {
	client *http.Client
}

func NewBarkSender() *BarkSender {
	return &BarkSender{client: newChannelHTTPClient()}
}

func (s *BarkSender) BuildPayload(title, message string) ([]byte, error) {
	return json.Marshal(map[string]any{
		"title": title,
		"body":  message,
		"group": "FMS",
	})
}

func (s *BarkSender) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasBark() {
		return appErrors.New(appErrors.NotifyChannelNotConfigured)
	}
	payload, err := s.BuildPayload(title, message)
	if err != nil {
		return err
	}
	base := strings.TrimRight(strings.TrimSpace(settings.BarkURL), "/")
	endpoint := base + "/" + url.PathEscape(strings.TrimSpace(settings.BarkDeviceKey))
	_, err = doChannelRequest(ctx, s.client, ChannelBark, http.MethodPost, endpoint,
		map[string]string{"Content-Type": "application/json"}, payload)
	return err
}

// NtfySender ntfy 推送发送器。
type NtfySender struct {
	client *http.Client
}

func NewNtfySender() *NtfySender {
	return &NtfySender{client: newChannelHTTPClient()}
}

func (s *NtfySender) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasNtfy() {
		return appErrors.New(appErrors.NotifyChannelNotConfigured)
	}
	base := strings.TrimRight(strings.TrimSpace(settings.NtfyServer), "/")
	endpoint := base + "/" + url.PathEscape(strings.TrimSpace(settings.NtfyTopic))
	safeTitle := strings.NewReplacer("\r", " ", "\n", " ").Replace(title)
	headers := map[string]string{
		"Content-Type": "text/plain; charset=utf-8",
		"Title":        safeTitle,
	}
	if token := strings.TrimSpace(settings.NtfyToken); token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	_, err := doChannelRequest(ctx, s.client, ChannelNtfy, http.MethodPost, endpoint, headers, []byte(message))
	return err
}

// WebhookSender 通用 Webhook 发送器，支持 HMAC-SHA256 签名。
type WebhookSender struct {
	client *http.Client
}

func NewWebhookSender() *WebhookSender {
	return &WebhookSender{client: newChannelHTTPClient()}
}

func (s *WebhookSender) BuildPayload(event, title, message string, ts time.Time) ([]byte, error) {
	return json.Marshal(map[string]any{
		"event":     event,
		"title":     title,
		"message":   message,
		"timestamp": ts.Format(time.RFC3339),
	})
}

func SignWebhook(rawBody []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (s *WebhookSender) Send(ctx context.Context, settings Settings, title, message string) error {
	if !settings.HasWebhook() {
		return appErrors.New(appErrors.NotifyChannelNotConfigured)
	}
	payload, err := s.BuildPayload(notifyEventFromCtx(ctx), title, message, time.Now())
	if err != nil {
		return err
	}
	headers := map[string]string{"Content-Type": "application/json"}
	if secret := strings.TrimSpace(settings.WebhookSecret); secret != "" {
		headers["X-FMS-Signature"] = SignWebhook(payload, secret)
	}
	_, err = doChannelRequest(ctx, s.client, ChannelWebhook, http.MethodPost,
		strings.TrimSpace(settings.WebhookURL), headers, payload)
	return err
}

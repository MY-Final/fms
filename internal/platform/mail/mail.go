package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type Scene string

const (
	SceneRegister      Scene = "REGISTER"
	SceneResetPassword Scene = "RESET_PASSWORD"
)

func (s Scene) Subject() string {
	switch s {
	case SceneRegister:
		return "FMS 注册验证码"
	case SceneResetPassword:
		return "FMS 重置密码验证码"
	default:
		return "FMS 验证码"
	}
}

// Config 是 sys_mail_config 的运行时快照；每次发送前重新读取，后台保存后立即生效。
type Config struct {
	Enabled            bool
	FromAddress        string
	ReplyTo            *string
	APIKey             *string
	BaseURL            string
	DailyLimit         int
	PerEmailDailyLimit int
	PerIPDailyLimit    int
	CooldownSeconds    int
	CodeTTLSeconds     int
	MaxAttempts        int
}

func DefaultConfig() Config {
	return Config{
		Enabled:            false,
		FromAddress:        "FMS <no-reply@example.com>",
		BaseURL:            "https://api.resend.com",
		DailyLimit:         90,
		PerEmailDailyLimit: 5,
		PerIPDailyLimit:    20,
		CooldownSeconds:    60,
		CodeTTLSeconds:     600,
		MaxAttempts:        5,
	}
}

func (c Config) HasAPIKey() bool {
	return c.APIKey != nil && strings.TrimSpace(*c.APIKey) != ""
}

func (c Config) Cooldown() time.Duration {
	return time.Duration(valueOr(c.CooldownSeconds, 60)) * time.Second
}

func (c Config) CodeTTL() time.Duration {
	return time.Duration(valueOr(c.CodeTTLSeconds, 600)) * time.Second
}

// Service 负责读取配置并调用 Resend。业务只依赖它，不直接碰 HTTP/SDK。
type Service struct {
	db     *gorm.DB
	client *http.Client
}

func New(db *gorm.DB) *Service {
	return &Service{
		db: db,
		client: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

// Snapshot 读取全局单例配置（id=1），缺失时返回默认值。
func (s *Service) Snapshot(ctx context.Context) (Config, error) {
	var config model.SysMailConfig
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Where("id = 1 AND deleted = 0").Limit(1).Find(&config).Error
	if err != nil {
		return DefaultConfig(), err
	}
	if config.ID == 0 {
		return DefaultConfig(), nil
	}
	return Config{
		Enabled:            config.Enabled == 1,
		FromAddress:        config.FromAddress,
		ReplyTo:            config.ReplyTo,
		APIKey:             config.APIKey,
		BaseURL:            config.BaseURL,
		DailyLimit:         valueOr(config.DailyLimit, 90),
		PerEmailDailyLimit: valueOr(config.PerEmailDailyLimit, 5),
		PerIPDailyLimit:    valueOr(config.PerIPDailyLimit, 20),
		CooldownSeconds:    valueOr(config.CooldownSeconds, 60),
		CodeTTLSeconds:     valueOr(config.CodeTTLSeconds, 600),
		MaxAttempts:        valueOr(config.MaxAttempts, 5),
	}, nil
}

// SendCode 发送验证码；邮件关闭时只写日志，开发流程仍可走通。
func (s *Service) SendCode(ctx context.Context, to string, scene Scene, code string) error {
	config, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	if !config.Enabled {
		slog.Info("[MAIL-DISABLED] code generated", "to", to, "scene", scene, "code", code,
			"ttlSeconds", int(config.CodeTTL().Seconds()))
		return nil
	}
	if !config.HasAPIKey() {
		return appErrors.New(appErrors.MailAPIKeyMissing)
	}
	minutes := int(config.CodeTTL().Minutes())
	if minutes < 1 {
		minutes = 1
	}
	subject := scene.Subject()
	html := fmt.Sprintf(`<div style="font-family:-apple-system,Segoe UI,Roboto,Arial,sans-serif;line-height:1.6;color:#222">
  <h2 style="margin:0 0 12px">%s</h2>
  <p>你的验证码是：</p>
  <p style="font-size:28px;letter-spacing:6px;font-weight:700;margin:12px 0">%s</p>
  <p>请在 %d 分钟内使用，验证码仅可使用一次。</p>
  <p style="color:#888;font-size:12px">如果不是你本人操作，请忽略这封邮件。</p>
</div>`, subject, code, minutes)
	text := fmt.Sprintf("%s\n验证码：%s\n%d 分钟内有效，仅可使用一次。", subject, code, minutes)
	return s.send(ctx, config, to, subject, html, text)
}

func (s *Service) SendTest(ctx context.Context, to string) error {
	config, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	if !config.Enabled {
		return appErrors.New(appErrors.MailDisabled)
	}
	if !config.HasAPIKey() {
		return appErrors.New(appErrors.MailAPIKeyMissing)
	}
	html := `<div style="font-family:-apple-system,Segoe UI,Roboto,Arial,sans-serif;line-height:1.7;color:#222">
  <h2 style="margin:0 0 12px">FMS 邮件配置测试</h2>
  <p>收到这封邮件，说明 Resend API Key 与发件域名配置可用。</p>
  <p style="color:#888;font-size:12px">这是系统设置里的测试邮件，不需要回复。</p>
</div>`
	text := "FMS 邮件配置测试\n\n收到这封邮件，说明 Resend API Key 与发件域名配置可用。"
	return s.send(ctx, config, to, "FMS 邮件配置测试", html, text)
}

// SendMessage 发送管理员通知；失败只记日志由调用方决定，邮件关闭时同样只记日志。
func (s *Service) SendMessage(ctx context.Context, to, subject, html, text string) error {
	config, err := s.Snapshot(ctx)
	if err != nil {
		return err
	}
	if !config.Enabled {
		slog.Info("[MAIL-DISABLED] notification skipped", "to", to, "subject", subject)
		return nil
	}
	if !config.HasAPIKey() {
		return appErrors.New(appErrors.MailAPIKeyMissing)
	}
	return s.send(ctx, config, to, subject, html, text)
}

func (s *Service) send(ctx context.Context, config Config, to, subject, html, text string) error {
	payload := map[string]any{
		"from":    config.FromAddress,
		"to":      []string{to},
		"subject": subject,
		"html":    html,
		"text":    text,
	}
	if config.ReplyTo != nil && strings.TrimSpace(*config.ReplyTo) != "" {
		payload["reply_to"] = *config.ReplyTo
	}
	body, _ := json.Marshal(payload)
	base := strings.TrimRight(config.BaseURL, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/emails", bytes.NewReader(body))
	if err != nil {
		return appErrors.New(appErrors.MailSendFailed)
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(*config.APIKey))
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		slog.Error("resend send failed", "to", to, "error", err.Error())
		return appErrors.New(appErrors.MailSendFailed)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		slog.Error("resend send failed", "to", to, "status", resp.StatusCode, "body", string(snippet))
		return appErrors.New(appErrors.MailSendFailed)
	}
	slog.Info("mail sent", "to", to, "subject", subject)
	return nil
}

func valueOr(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

package system

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/platform/mail"

	"gorm.io/gorm"
)

type MailConfigUpdateDTO struct {
	Enabled            *bool  `json:"enabled"`
	FromAddress        string `json:"fromAddress"`
	ReplyTo            string `json:"replyTo"`
	APIKey             string `json:"apiKey"`
	ClearAPIKey        bool   `json:"clearApiKey"`
	BaseURL            string `json:"baseUrl"`
	DailyLimit         *int   `json:"dailyLimit"`
	PerEmailDailyLimit *int   `json:"perEmailDailyLimit"`
	PerIPDailyLimit    *int   `json:"perIpDailyLimit"`
	CooldownSeconds    *int   `json:"cooldownSeconds"`
	CodeTTLSeconds     *int   `json:"codeTtlSeconds"`
	MaxAttempts        *int   `json:"maxAttempts"`
}

type MailTestDTO struct {
	Email string `json:"email"`
}

type MailConfigVO struct {
	Enabled            bool     `json:"enabled"`
	Provider           string   `json:"provider"`
	FromAddress        string   `json:"fromAddress"`
	ReplyTo            *string  `json:"replyTo"`
	APIKeyMasked       string   `json:"apiKeyMasked"`
	APIKeyConfigured   bool     `json:"apiKeyConfigured"`
	BaseURL            string   `json:"baseUrl"`
	DailyLimit         int      `json:"dailyLimit"`
	PerEmailDailyLimit int      `json:"perEmailDailyLimit"`
	PerIPDailyLimit    int      `json:"perIpDailyLimit"`
	CooldownSeconds    int      `json:"cooldownSeconds"`
	CodeTTLSeconds     int      `json:"codeTtlSeconds"`
	MaxAttempts        int      `json:"maxAttempts"`
	UpdateTime         api.Time `json:"updateTime"`
}

type MailConfigService struct {
	db   *gorm.DB
	mail *mail.Service
}

func NewMailConfigService(db *gorm.DB, mailSvc *mail.Service) *MailConfigService {
	return &MailConfigService{db: db, mail: mailSvc}
}

func (s *MailConfigService) Get(ctx context.Context) (MailConfigVO, error) {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return MailConfigVO{}, err
	}
	return toMailVO(config), nil
}

func (s *MailConfigService) Update(ctx context.Context, dto MailConfigUpdateDTO) error {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return err
	}
	if dto.Enabled != nil && *dto.Enabled {
		config.Enabled = 1
	} else {
		config.Enabled = 0
	}
	config.Provider = "RESEND"
	config.FromAddress = strings.TrimSpace(dto.FromAddress)
	config.ReplyTo = trimToNull(dto.ReplyTo)
	config.BaseURL = strings.TrimSpace(dto.BaseURL)
	if dto.ClearAPIKey {
		config.APIKey = nil
	} else if strings.TrimSpace(dto.APIKey) != "" {
		value := strings.TrimSpace(dto.APIKey)
		config.APIKey = &value
	}
	config.DailyLimit = valueOr(dto.DailyLimit, config.DailyLimit)
	config.PerEmailDailyLimit = valueOr(dto.PerEmailDailyLimit, config.PerEmailDailyLimit)
	config.PerIPDailyLimit = valueOr(dto.PerIPDailyLimit, config.PerIPDailyLimit)
	config.CooldownSeconds = valueOr(dto.CooldownSeconds, config.CooldownSeconds)
	config.CodeTTLSeconds = valueOr(dto.CodeTTLSeconds, config.CodeTTLSeconds)
	config.MaxAttempts = valueOr(dto.MaxAttempts, config.MaxAttempts)
	if config.Enabled == 1 && (config.APIKey == nil || strings.TrimSpace(*config.APIKey) == "") {
		return appErrors.New(appErrors.MailAPIKeyMissing)
	}
	return s.db.WithContext(ctx).Model(&model.SysMailConfig{}).Where("id = 1").Updates(map[string]any{
		"enabled": config.Enabled, "provider": config.Provider, "from_address": config.FromAddress,
		"reply_to": config.ReplyTo, "api_key": config.APIKey, "base_url": config.BaseURL,
		"daily_limit": config.DailyLimit, "per_email_daily_limit": config.PerEmailDailyLimit,
		"per_ip_daily_limit": config.PerIPDailyLimit, "cooldown_seconds": config.CooldownSeconds,
		"code_ttl_seconds": config.CodeTTLSeconds, "max_attempts": config.MaxAttempts,
	}).Error
}

func (s *MailConfigService) Snapshot(ctx context.Context) (mail.Config, error) {
	return s.mail.Snapshot(ctx)
}

func (s *MailConfigService) requireConfig(ctx context.Context) (model.SysMailConfig, error) {
	var config model.SysMailConfig
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Where("id = 1").Limit(1).Find(&config).Error; err != nil {
		return config, err
	}
	if config.ID != 0 {
		return config, nil
	}
	defaults := mail.DefaultConfig()
	config = model.SysMailConfig{
		Base: model.Base{ID: 1}, Enabled: 0, Provider: "RESEND", FromAddress: defaults.FromAddress,
		BaseURL: defaults.BaseURL, DailyLimit: defaults.DailyLimit,
		PerEmailDailyLimit: defaults.PerEmailDailyLimit, PerIPDailyLimit: defaults.PerIPDailyLimit,
		CooldownSeconds: defaults.CooldownSeconds, CodeTTLSeconds: defaults.CodeTTLSeconds,
		MaxAttempts: defaults.MaxAttempts,
	}
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Create(&config).Error; err != nil {
		var again model.SysMailConfig
		if findErr := s.db.WithContext(tenant.WithIgnore(ctx)).Where("id = 1").Limit(1).Find(&again).Error; findErr == nil && again.ID != 0 {
			return again, nil
		}
		return config, err
	}
	return config, nil
}

func toMailVO(config model.SysMailConfig) MailConfigVO {
	apiKey := ""
	if config.APIKey != nil {
		apiKey = *config.APIKey
	}
	return MailConfigVO{
		Enabled: config.Enabled == 1, Provider: config.Provider, FromAddress: config.FromAddress,
		ReplyTo: config.ReplyTo, APIKeyMasked: maskSecret(apiKey),
		APIKeyConfigured: apiKey != "", BaseURL: config.BaseURL,
		DailyLimit: valueOrDefault(config.DailyLimit, 90), PerEmailDailyLimit: valueOrDefault(config.PerEmailDailyLimit, 5),
		PerIPDailyLimit: valueOrDefault(config.PerIPDailyLimit, 20), CooldownSeconds: valueOrDefault(config.CooldownSeconds, 60),
		CodeTTLSeconds: valueOrDefault(config.CodeTTLSeconds, 600), MaxAttempts: valueOrDefault(config.MaxAttempts, 5),
		UpdateTime: api.Time{Time: config.UpdateTime},
	}
}

func maskSecret(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if len(value) <= 4 {
		return "••••"
	}
	return "••••" + value[len(value)-4:]
}

func valueOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func valueOrDefault(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func trimToNull(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

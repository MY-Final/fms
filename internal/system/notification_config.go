package system

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/platform/mail"

	"gorm.io/gorm"
)

type RuleUpdateDTO struct {
	EventType     string          `json:"eventType"`
	EmailEnabled  *bool           `json:"emailEnabled"`
	GotifyEnabled *bool           `json:"gotifyEnabled"`
	Channels      map[string]bool `json:"channels"`
}

type NotificationUpdateDTO struct {
	EmailEnabled          *bool           `json:"emailEnabled"`
	NotifyEmail           string          `json:"notifyEmail"`
	ReminderDays          *int            `json:"reminderDays"`
	GotifyEnabled         *bool           `json:"gotifyEnabled"`
	GotifyURL             string          `json:"gotifyUrl"`
	GotifyToken           string          `json:"gotifyToken"`
	ClearGotifyToken      bool            `json:"clearGotifyToken"`
	GotifyPriority        *int            `json:"gotifyPriority"`
	WecomEnabled          *bool           `json:"wecomEnabled"`
	WecomWebhook          string          `json:"wecomWebhook"`
	ClearWecomWebhook     bool            `json:"clearWecomWebhook"`
	TelegramEnabled       *bool           `json:"telegramEnabled"`
	TelegramBotToken      string          `json:"telegramBotToken"`
	ClearTelegramBotToken bool            `json:"clearTelegramBotToken"`
	TelegramChatID        string          `json:"telegramChatId"`
	BarkEnabled           *bool           `json:"barkEnabled"`
	BarkURL               string          `json:"barkUrl"`
	BarkDeviceKey         string          `json:"barkDeviceKey"`
	ClearBarkDeviceKey    bool            `json:"clearBarkDeviceKey"`
	NtfyEnabled           *bool           `json:"ntfyEnabled"`
	NtfyServer            string          `json:"ntfyServer"`
	NtfyTopic             string          `json:"ntfyTopic"`
	NtfyToken             string          `json:"ntfyToken"`
	ClearNtfyToken        bool            `json:"clearNtfyToken"`
	WebhookEnabled        *bool           `json:"webhookEnabled"`
	WebhookURL            string          `json:"webhookUrl"`
	ClearWebhookURL       bool            `json:"clearWebhookUrl"`
	WebhookSecret         string          `json:"webhookSecret"`
	ClearWebhookSecret    bool            `json:"clearWebhookSecret"`
	Rules                 []RuleUpdateDTO `json:"rules"`
}

type NotificationRuleVO struct {
	EventType     string          `json:"eventType"`
	Label         string          `json:"label"`
	Description   string          `json:"description"`
	EmailEnabled  bool            `json:"emailEnabled"`
	GotifyEnabled bool            `json:"gotifyEnabled"`
	Channels      map[string]bool `json:"channels"`
}

type NotificationConfigVO struct {
	EmailEnabled               bool                 `json:"emailEnabled"`
	NotifyEmail                *string              `json:"notifyEmail"`
	ReminderDays               int                  `json:"reminderDays"`
	GotifyEnabled              bool                 `json:"gotifyEnabled"`
	GotifyURL                  *string              `json:"gotifyUrl"`
	GotifyTokenMasked          string               `json:"gotifyTokenMasked"`
	GotifyTokenConfigured      bool                 `json:"gotifyTokenConfigured"`
	GotifyPriority             int                  `json:"gotifyPriority"`
	WecomEnabled               bool                 `json:"wecomEnabled"`
	WecomWebhookMasked         string               `json:"wecomWebhookMasked"`
	WecomWebhookConfigured     bool                 `json:"wecomWebhookConfigured"`
	TelegramEnabled            bool                 `json:"telegramEnabled"`
	TelegramBotTokenMasked     string               `json:"telegramBotTokenMasked"`
	TelegramBotTokenConfigured bool                 `json:"telegramBotTokenConfigured"`
	TelegramChatID             *string              `json:"telegramChatId"`
	BarkEnabled                bool                 `json:"barkEnabled"`
	BarkURL                    *string              `json:"barkUrl"`
	BarkDeviceKeyMasked        string               `json:"barkDeviceKeyMasked"`
	BarkDeviceKeyConfigured    bool                 `json:"barkDeviceKeyConfigured"`
	NtfyEnabled                bool                 `json:"ntfyEnabled"`
	NtfyServer                 *string              `json:"ntfyServer"`
	NtfyTopic                  *string              `json:"ntfyTopic"`
	NtfyTokenMasked            string               `json:"ntfyTokenMasked"`
	NtfyTokenConfigured        bool                 `json:"ntfyTokenConfigured"`
	WebhookEnabled             bool                 `json:"webhookEnabled"`
	WebhookURLMasked           string               `json:"webhookUrlMasked"`
	WebhookURLConfigured       bool                 `json:"webhookUrlConfigured"`
	WebhookSecretMasked        string               `json:"webhookSecretMasked"`
	WebhookSecretConfigured    bool                 `json:"webhookSecretConfigured"`
	MailReady                  bool                 `json:"mailReady"`
	Rules                      []NotificationRuleVO `json:"rules"`
	UpdateTime                 api.Time             `json:"updateTime"`
}

type eventMeta struct {
	Label       string
	Description string
}

var eventMetas = map[notify.Event]eventMeta{
	notify.EventUserRegistered:        {"新用户注册", "有新的账号完成注册"},
	notify.EventPasswordReset:         {"找回密码", "有账号完成密码重置"},
	notify.EventAssetExpiring:         {"资产到期", "资产过期或保修即将到期"},
	notify.EventSubscriptionExpiring:  {"订阅到期", "会员订阅即将到期"},
	notify.EventBillDue:               {"账单缴费", "周期账单即将到期或已逾期"},
	notify.EventOperatingCostExpiring: {"运营成本到期", "服务器、域名等基础设施即将到期或已逾期"},
	notify.EventMedicalFollowUp:       {"复诊提醒", "就诊记录复诊日期进入提醒窗口"},
	notify.EventCustomReminder:        {"自定义提醒", "用户或空间设置的定时/周期提醒"},
	notify.EventSyncFailed:            {"同步失败", "站点收入/签到数据自动同步失败，需要检查 Token 或接口"},
	notify.EventInventoryLow:          {"上游余额预警", "上游平台余额低于阈值，或按近期消耗速度可支撑天数不足"},
}

var eventOrder = []notify.Event{
	notify.EventUserRegistered,
	notify.EventPasswordReset,
	notify.EventAssetExpiring,
	notify.EventSubscriptionExpiring,
	notify.EventBillDue,
	notify.EventOperatingCostExpiring,
	notify.EventMedicalFollowUp,
	notify.EventCustomReminder,
	notify.EventSyncFailed,
	notify.EventInventoryLow,
}

type Settings struct {
	EmailEnabled     bool
	NotifyEmail      string
	ReminderDays     int
	GotifyEnabled    bool
	GotifyURL        string
	GotifyToken      string
	GotifyPriority   int
	WecomEnabled     bool
	WecomWebhook     string
	TelegramEnabled  bool
	TelegramBotToken string
	TelegramChatID   string
	BarkEnabled      bool
	BarkURL          string
	BarkDeviceKey    string
	NtfyEnabled      bool
	NtfyServer       string
	NtfyTopic        string
	NtfyToken        string
	WebhookEnabled   bool
	WebhookURL       string
	WebhookSecret    string
}

func (s Settings) HasGotify() bool {
	return strings.TrimSpace(s.GotifyURL) != "" && strings.TrimSpace(s.GotifyToken) != ""
}

func (s Settings) HasWeCom() bool {
	return strings.TrimSpace(s.WecomWebhook) != ""
}

func (s Settings) HasTelegram() bool {
	return strings.TrimSpace(s.TelegramBotToken) != "" && strings.TrimSpace(s.TelegramChatID) != ""
}

func (s Settings) HasBark() bool {
	return strings.TrimSpace(s.BarkURL) != "" && strings.TrimSpace(s.BarkDeviceKey) != ""
}

func (s Settings) HasNtfy() bool {
	return strings.TrimSpace(s.NtfyServer) != "" && strings.TrimSpace(s.NtfyTopic) != ""
}

func (s Settings) HasWebhook() bool {
	return strings.TrimSpace(s.WebhookURL) != ""
}

func (s Settings) AnyExternalEnabled() bool {
	return s.EmailEnabled || s.GotifyEnabled || s.WecomEnabled ||
		s.TelegramEnabled || s.BarkEnabled || s.NtfyEnabled || s.WebhookEnabled
}

type NotificationConfigService struct {
	db   *gorm.DB
	mail *mail.Service
}

func NewNotificationConfigService(db *gorm.DB, mailSvc *mail.Service) *NotificationConfigService {
	return &NotificationConfigService{db: db, mail: mailSvc}
}

func (s *NotificationConfigService) Get(ctx context.Context) (NotificationConfigVO, error) {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return NotificationConfigVO{}, err
	}
	var rules []model.SysNotificationRule
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Find(&rules).Error; err != nil {
		return NotificationConfigVO{}, err
	}
	ruleVOs := buildRuleVOs(indexRules(rules))

	mailConfig, err := s.mail.Snapshot(ctx)
	if err != nil {
		return NotificationConfigVO{}, err
	}
	ready := mailConfig.Enabled && mailConfig.HasAPIKey()

	gotifyToken := derefStr(config.GotifyToken)
	wecomWebhook := derefStr(config.WecomWebhook)
	tgToken := derefStr(config.TelegramBotToken)
	barkKey := derefStr(config.BarkDeviceKey)
	ntfyToken := derefStr(config.NtfyToken)
	webhookURL := derefStr(config.WebhookURL)
	webhookSecret := derefStr(config.WebhookSecret)

	return NotificationConfigVO{
		EmailEnabled:               config.EmailEnabled == 1,
		NotifyEmail:                config.NotifyEmail,
		ReminderDays:               valueOrDefault(config.ReminderDays, 7),
		GotifyEnabled:              config.GotifyEnabled == 1,
		GotifyURL:                  config.GotifyURL,
		GotifyTokenMasked:          maskSecret(gotifyToken),
		GotifyTokenConfigured:      strings.TrimSpace(gotifyToken) != "",
		GotifyPriority:             valueOrDefault(config.GotifyPriority, 5),
		WecomEnabled:               config.WecomEnabled == 1,
		WecomWebhookMasked:         maskSecret(wecomWebhook),
		WecomWebhookConfigured:     strings.TrimSpace(wecomWebhook) != "",
		TelegramEnabled:            config.TelegramEnabled == 1,
		TelegramBotTokenMasked:     maskSecret(tgToken),
		TelegramBotTokenConfigured: strings.TrimSpace(tgToken) != "",
		TelegramChatID:             config.TelegramChatID,
		BarkEnabled:                config.BarkEnabled == 1,
		BarkURL:                    config.BarkURL,
		BarkDeviceKeyMasked:        maskSecret(barkKey),
		BarkDeviceKeyConfigured:    strings.TrimSpace(barkKey) != "",
		NtfyEnabled:                config.NtfyEnabled == 1,
		NtfyServer:                 config.NtfyServer,
		NtfyTopic:                  config.NtfyTopic,
		NtfyTokenMasked:            maskSecret(ntfyToken),
		NtfyTokenConfigured:        strings.TrimSpace(ntfyToken) != "",
		WebhookEnabled:             config.WebhookEnabled == 1,
		WebhookURLMasked:           maskSecret(webhookURL),
		WebhookURLConfigured:       strings.TrimSpace(webhookURL) != "",
		WebhookSecretMasked:        maskSecret(webhookSecret),
		WebhookSecretConfigured:    strings.TrimSpace(webhookSecret) != "",
		MailReady:                  ready,
		Rules:                      ruleVOs,
		UpdateTime:                 api.Time{Time: config.UpdateTime},
	}, nil
}

func buildRuleVOs(index map[string]model.SysNotificationRule) []NotificationRuleVO {
	ruleVOs := make([]NotificationRuleVO, 0, len(eventOrder))
	for _, event := range eventOrder {
		meta := eventMetas[event]
		channels := make(map[string]bool, len(allChannels))
		for _, ch := range allChannels {
			channels[ch] = ruleEnabled(index, event, ch)
		}
		ruleVOs = append(ruleVOs, NotificationRuleVO{
			EventType:     string(event),
			Label:         meta.Label,
			Description:   meta.Description,
			EmailEnabled:  channels[ChannelEmail],
			GotifyEnabled: channels[ChannelGotify],
			Channels:      channels,
		})
	}
	return ruleVOs
}

func (s *NotificationConfigService) Update(ctx context.Context, dto NotificationUpdateDTO) error {
	if err := validateNotificationUpdate(dto); err != nil {
		return err
	}
	config, err := s.requireConfig(ctx)
	if err != nil {
		return err
	}
	config.EmailEnabled = boolToInt8(dto.EmailEnabled)
	config.NotifyEmail = trimToNull(dto.NotifyEmail)
	if dto.ReminderDays != nil {
		config.ReminderDays = *dto.ReminderDays
	}
	config.GotifyEnabled = boolToInt8(dto.GotifyEnabled)
	config.GotifyURL = trimToNull(dto.GotifyURL)
	config.GotifyToken = applySecret(config.GotifyToken, dto.GotifyToken, dto.ClearGotifyToken)
	if dto.GotifyPriority != nil {
		config.GotifyPriority = *dto.GotifyPriority
	}

	config.WecomEnabled = boolToInt8(dto.WecomEnabled)
	config.WecomWebhook = applySecret(config.WecomWebhook, dto.WecomWebhook, dto.ClearWecomWebhook)

	config.TelegramEnabled = boolToInt8(dto.TelegramEnabled)
	config.TelegramBotToken = applySecret(config.TelegramBotToken, dto.TelegramBotToken, dto.ClearTelegramBotToken)
	config.TelegramChatID = trimToNull(dto.TelegramChatID)

	config.BarkEnabled = boolToInt8(dto.BarkEnabled)
	config.BarkURL = trimToNull(dto.BarkURL)
	config.BarkDeviceKey = applySecret(config.BarkDeviceKey, dto.BarkDeviceKey, dto.ClearBarkDeviceKey)

	config.NtfyEnabled = boolToInt8(dto.NtfyEnabled)
	config.NtfyServer = trimToNull(dto.NtfyServer)
	config.NtfyTopic = trimToNull(dto.NtfyTopic)
	config.NtfyToken = applySecret(config.NtfyToken, dto.NtfyToken, dto.ClearNtfyToken)

	config.WebhookEnabled = boolToInt8(dto.WebhookEnabled)
	config.WebhookURL = applySecret(config.WebhookURL, dto.WebhookURL, dto.ClearWebhookURL)
	config.WebhookSecret = applySecret(config.WebhookSecret, dto.WebhookSecret, dto.ClearWebhookSecret)

	if config.EmailEnabled == 1 && config.NotifyEmail == nil {
		return appErrors.New(appErrors.NotifyEmailNotConfigured)
	}
	if config.GotifyEnabled == 1 && (config.GotifyURL == nil || isBlankPtr(config.GotifyToken)) {
		return appErrors.New(appErrors.NotifyGotifyNotConfigured)
	}
	if config.WecomEnabled == 1 && isBlankPtr(config.WecomWebhook) {
		return appErrors.NewMsg(appErrors.NotifyChannelNotConfigured, "请先配置企业微信 Webhook 地址")
	}
	if config.TelegramEnabled == 1 && (isBlankPtr(config.TelegramBotToken) || config.TelegramChatID == nil) {
		return appErrors.NewMsg(appErrors.NotifyChannelNotConfigured, "请先配置 Telegram Bot Token 和 Chat ID")
	}
	if config.BarkEnabled == 1 && (config.BarkURL == nil || isBlankPtr(config.BarkDeviceKey)) {
		return appErrors.NewMsg(appErrors.NotifyChannelNotConfigured, "请先配置 Bark 地址和 Device Key")
	}
	if config.NtfyEnabled == 1 && (config.NtfyServer == nil || config.NtfyTopic == nil) {
		return appErrors.NewMsg(appErrors.NotifyChannelNotConfigured, "请先配置 ntfy 服务地址和 Topic")
	}
	if config.WebhookEnabled == 1 && isBlankPtr(config.WebhookURL) {
		return appErrors.NewMsg(appErrors.NotifyChannelNotConfigured, "请先配置通用 Webhook URL")
	}

	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.SysNotificationConfig{}).Where("id = 1").
		Updates(map[string]any{
			"email_enabled":      config.EmailEnabled,
			"notify_email":       config.NotifyEmail,
			"reminder_days":      config.ReminderDays,
			"gotify_enabled":     config.GotifyEnabled,
			"gotify_url":         config.GotifyURL,
			"gotify_token":       config.GotifyToken,
			"gotify_priority":    config.GotifyPriority,
			"wecom_enabled":      config.WecomEnabled,
			"wecom_webhook":      config.WecomWebhook,
			"telegram_enabled":   config.TelegramEnabled,
			"telegram_bot_token": config.TelegramBotToken,
			"telegram_chat_id":   config.TelegramChatID,
			"bark_enabled":       config.BarkEnabled,
			"bark_url":           config.BarkURL,
			"bark_device_key":    config.BarkDeviceKey,
			"ntfy_enabled":       config.NtfyEnabled,
			"ntfy_server":        config.NtfyServer,
			"ntfy_topic":         config.NtfyTopic,
			"ntfy_token":         config.NtfyToken,
			"webhook_enabled":    config.WebhookEnabled,
			"webhook_url":        config.WebhookURL,
			"webhook_secret":     config.WebhookSecret,
		}).Error; err != nil {
		return err
	}
	if dto.Rules == nil {
		return nil
	}
	var existingRules []model.SysNotificationRule
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Find(&existingRules).Error; err != nil {
		return err
	}
	index := indexRules(existingRules)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return applyRuleUpdates(tx, index, dto.Rules)
	})
}

func applyRuleUpdates(tx *gorm.DB, index map[string]model.SysNotificationRule, updates []RuleUpdateDTO) error {
	for _, item := range updates {
		event := notify.Event(strings.ToUpper(strings.TrimSpace(item.EventType)))
		if _, ok := eventMetas[event]; !ok {
			return appErrors.New(appErrors.NotifyEventInvalid)
		}
		if len(item.Channels) > 0 {
			for _, ch := range allChannels {
				val, has := item.Channels[ch]
				if !has {
					continue
				}
				v := val
				if err := upsertRule(tx, index, event, ch, &v); err != nil {
					return err
				}
			}
			// 若调用方同时传了旧字段且 channels 未显式包含，保持兼容
			if _, has := item.Channels[ChannelEmail]; !has && item.EmailEnabled != nil {
				if err := upsertRule(tx, index, event, ChannelEmail, item.EmailEnabled); err != nil {
					return err
				}
			}
			if _, has := item.Channels[ChannelGotify]; !has && item.GotifyEnabled != nil {
				if err := upsertRule(tx, index, event, ChannelGotify, item.GotifyEnabled); err != nil {
					return err
				}
			}
			continue
		}
		if err := upsertRule(tx, index, event, ChannelEmail, item.EmailEnabled); err != nil {
			return err
		}
		if err := upsertRule(tx, index, event, ChannelGotify, item.GotifyEnabled); err != nil {
			return err
		}
	}
	return nil
}

func validateNotificationUpdate(dto NotificationUpdateDTO) error {
	urlChecks := []struct {
		val   string
		max   int
		label string
	}{
		{dto.GotifyURL, 255, "Gotify 地址"},
		{dto.WecomWebhook, 500, "企业微信 Webhook"},
		{dto.BarkURL, 255, "Bark 服务地址"},
		{dto.NtfyServer, 255, "ntfy 服务地址"},
		{dto.WebhookURL, 500, "Webhook URL"},
	}
	for _, item := range urlChecks {
		trimmed := strings.TrimSpace(item.val)
		if trimmed == "" {
			continue
		}
		if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
			return appErrors.NewMsg(appErrors.ParamError, item.label+"必须以 http:// 或 https:// 开头")
		}
		if len(trimmed) > item.max {
			return appErrors.NewMsg(appErrors.ParamError, item.label+"长度超出限制")
		}
	}
	lenChecks := []struct {
		val   string
		max   int
		label string
	}{
		{dto.TelegramBotToken, 255, "Telegram Bot Token"},
		{dto.TelegramChatID, 100, "Telegram Chat ID"},
		{dto.BarkDeviceKey, 255, "Bark Device Key"},
		{dto.NtfyTopic, 100, "ntfy Topic"},
		{dto.NtfyToken, 255, "ntfy Token"},
		{dto.WebhookSecret, 255, "Webhook Secret"},
	}
	for _, item := range lenChecks {
		if len(strings.TrimSpace(item.val)) > item.max {
			return appErrors.NewMsg(appErrors.ParamError, item.label+"长度超出限制")
		}
	}
	return nil
}

func (s *NotificationConfigService) Settings(ctx context.Context) (Settings, error) {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return Settings{}, err
	}
	return Settings{
		EmailEnabled:     config.EmailEnabled == 1,
		NotifyEmail:      derefStr(config.NotifyEmail),
		ReminderDays:     valueOrDefault(config.ReminderDays, 7),
		GotifyEnabled:    config.GotifyEnabled == 1,
		GotifyURL:        derefStr(config.GotifyURL),
		GotifyToken:      derefStr(config.GotifyToken),
		GotifyPriority:   valueOrDefault(config.GotifyPriority, 5),
		WecomEnabled:     config.WecomEnabled == 1,
		WecomWebhook:     derefStr(config.WecomWebhook),
		TelegramEnabled:  config.TelegramEnabled == 1,
		TelegramBotToken: derefStr(config.TelegramBotToken),
		TelegramChatID:   derefStr(config.TelegramChatID),
		BarkEnabled:      config.BarkEnabled == 1,
		BarkURL:          derefStr(config.BarkURL),
		BarkDeviceKey:    derefStr(config.BarkDeviceKey),
		NtfyEnabled:      config.NtfyEnabled == 1,
		NtfyServer:       derefStr(config.NtfyServer),
		NtfyTopic:        derefStr(config.NtfyTopic),
		NtfyToken:        derefStr(config.NtfyToken),
		WebhookEnabled:   config.WebhookEnabled == 1,
		WebhookURL:       derefStr(config.WebhookURL),
		WebhookSecret:    derefStr(config.WebhookSecret),
	}, nil
}

func (s *NotificationConfigService) MailReady(ctx context.Context) bool {
	config, err := s.mail.Snapshot(ctx)
	if err != nil {
		return false
	}
	return config.Enabled && config.HasAPIKey()
}

func (s *NotificationConfigService) Rules(ctx context.Context) ([]model.SysNotificationRule, error) {
	var rules []model.SysNotificationRule
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Find(&rules).Error
	return rules, err
}

func (s *NotificationConfigService) requireConfig(ctx context.Context) (model.SysNotificationConfig, error) {
	var config model.SysNotificationConfig
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Where("id = 1").Limit(1).Find(&config).Error; err != nil {
		return config, err
	}
	if config.ID != 0 {
		return config, nil
	}
	config = model.SysNotificationConfig{
		Base: model.Base{ID: 1}, EmailEnabled: 0, ReminderDays: 7, GotifyEnabled: 0, GotifyPriority: 5,
	}
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Create(&config).Error; err != nil {
		var again model.SysNotificationConfig
		if findErr := s.db.WithContext(tenant.WithIgnore(ctx)).Where("id = 1").Limit(1).Find(&again).Error; findErr == nil && again.ID != 0 {
			return again, nil
		}
		return config, err
	}
	return config, nil
}

func boolToInt8(v *bool) int8 {
	if v != nil && *v {
		return 1
	}
	return 0
}

func applySecret(existing *string, input string, clear bool) *string {
	if clear {
		return nil
	}
	if trimmed := strings.TrimSpace(input); trimmed != "" {
		return &trimmed
	}
	return existing
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func isBlankPtr(p *string) bool {
	return p == nil || strings.TrimSpace(*p) == ""
}

func indexRules(rules []model.SysNotificationRule) map[string]model.SysNotificationRule {
	out := map[string]model.SysNotificationRule{}
	for _, rule := range rules {
		out[rule.EventType+":"+rule.Channel] = rule
	}
	return out
}

func ruleEnabled(index map[string]model.SysNotificationRule, event notify.Event, channel string) bool {
	rule, ok := index[string(event)+":"+channel]
	return ok && rule.Enabled == 1
}

func upsertRule(tx *gorm.DB, index map[string]model.SysNotificationRule, event notify.Event, channel string,
	enabled *bool) error {
	key := string(event) + ":" + channel
	value := int8(0)
	if enabled != nil && *enabled {
		value = 1
	}
	if existing, ok := index[key]; ok {
		if err := tx.WithContext(tenant.WithIgnore(tx.Statement.Context)).Model(&model.SysNotificationRule{}).
			Where("id = ?", existing.ID).Update("enabled", value).Error; err != nil {
			return err
		}
		existing.Enabled = value
		index[key] = existing
		return nil
	}
	rule := model.SysNotificationRule{EventType: string(event), Channel: channel, Enabled: value}
	if err := tx.WithContext(tenant.WithIgnore(tx.Statement.Context)).Create(&rule).Error; err != nil {
		return err
	}
	index[key] = rule
	return nil
}

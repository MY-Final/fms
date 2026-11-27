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
	EventType     string `json:"eventType"`
	EmailEnabled  *bool  `json:"emailEnabled"`
	GotifyEnabled *bool  `json:"gotifyEnabled"`
}

type NotificationUpdateDTO struct {
	EmailEnabled     *bool           `json:"emailEnabled"`
	NotifyEmail      string          `json:"notifyEmail"`
	ReminderDays     *int            `json:"reminderDays"`
	GotifyEnabled    *bool           `json:"gotifyEnabled"`
	GotifyURL        string          `json:"gotifyUrl"`
	GotifyToken      string          `json:"gotifyToken"`
	ClearGotifyToken bool            `json:"clearGotifyToken"`
	GotifyPriority   *int            `json:"gotifyPriority"`
	Rules            []RuleUpdateDTO `json:"rules"`
}

type NotificationRuleVO struct {
	EventType     string `json:"eventType"`
	Label         string `json:"label"`
	Description   string `json:"description"`
	EmailEnabled  bool   `json:"emailEnabled"`
	GotifyEnabled bool   `json:"gotifyEnabled"`
}

type NotificationConfigVO struct {
	EmailEnabled          bool                 `json:"emailEnabled"`
	NotifyEmail           *string              `json:"notifyEmail"`
	ReminderDays          int                  `json:"reminderDays"`
	GotifyEnabled         bool                 `json:"gotifyEnabled"`
	GotifyURL             *string              `json:"gotifyUrl"`
	GotifyTokenMasked     string               `json:"gotifyTokenMasked"`
	GotifyTokenConfigured bool                 `json:"gotifyTokenConfigured"`
	GotifyPriority        int                  `json:"gotifyPriority"`
	MailReady             bool                 `json:"mailReady"`
	Rules                 []NotificationRuleVO `json:"rules"`
	UpdateTime            api.Time             `json:"updateTime"`
}

type eventMeta struct {
	Label       string
	Description string
}

var eventMetas = map[notify.Event]eventMeta{
	notify.EventUserRegistered:       {"新用户注册", "有新的账号完成注册"},
	notify.EventPasswordReset:        {"找回密码", "有账号完成密码重置"},
	notify.EventAssetExpiring:         {"资产到期", "资产过期或保修即将到期"},
	notify.EventSubscriptionExpiring:  {"订阅到期", "会员订阅即将到期"},
	notify.EventBillDue:               {"账单缴费", "周期账单即将到期或已逾期"},
	notify.EventOperatingCostExpiring: {"运营成本到期", "服务器、域名等基础设施即将到期或已逾期"},
}

var eventOrder = []notify.Event{
	notify.EventUserRegistered, notify.EventPasswordReset, notify.EventAssetExpiring,
	notify.EventSubscriptionExpiring, notify.EventBillDue, notify.EventOperatingCostExpiring,
}

type Settings struct {
	EmailEnabled   bool
	NotifyEmail    string
	ReminderDays   int
	GotifyEnabled  bool
	GotifyURL      string
	GotifyToken    string
	GotifyPriority int
}

func (s Settings) HasGotify() bool {
	return strings.TrimSpace(s.GotifyURL) != "" && strings.TrimSpace(s.GotifyToken) != ""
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
	index := indexRules(rules)
	ruleVOs := make([]NotificationRuleVO, 0, len(eventOrder))
	for _, event := range eventOrder {
		meta := eventMetas[event]
		ruleVOs = append(ruleVOs, NotificationRuleVO{
			EventType: string(event), Label: meta.Label, Description: meta.Description,
			EmailEnabled: ruleEnabled(index, event, "EMAIL"), GotifyEnabled: ruleEnabled(index, event, "GOTIFY"),
		})
	}
	mailConfig, err := s.mail.Snapshot(ctx)
	if err != nil {
		return NotificationConfigVO{}, err
	}
	ready := mailConfig.Enabled && mailConfig.HasAPIKey()
	token := ""
	if config.GotifyToken != nil {
		token = *config.GotifyToken
	}
	return NotificationConfigVO{
		EmailEnabled: config.EmailEnabled == 1, NotifyEmail: config.NotifyEmail,
		ReminderDays: valueOrDefault(config.ReminderDays, 7), GotifyEnabled: config.GotifyEnabled == 1,
		GotifyURL: config.GotifyURL, GotifyTokenMasked: maskSecret(token),
		GotifyTokenConfigured: strings.TrimSpace(token) != "", GotifyPriority: valueOrDefault(config.GotifyPriority, 5),
		MailReady: ready, Rules: ruleVOs, UpdateTime: api.Time{Time: config.UpdateTime},
	}, nil
}

func (s *NotificationConfigService) Update(ctx context.Context, dto NotificationUpdateDTO) error {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return err
	}
	if dto.EmailEnabled != nil && *dto.EmailEnabled {
		config.EmailEnabled = 1
	} else {
		config.EmailEnabled = 0
	}
	config.NotifyEmail = trimToNull(dto.NotifyEmail)
	if dto.ReminderDays != nil {
		config.ReminderDays = *dto.ReminderDays
	}
	if dto.GotifyEnabled != nil && *dto.GotifyEnabled {
		config.GotifyEnabled = 1
	} else {
		config.GotifyEnabled = 0
	}
	config.GotifyURL = trimToNull(dto.GotifyURL)
	if dto.ClearGotifyToken {
		config.GotifyToken = nil
	} else if strings.TrimSpace(dto.GotifyToken) != "" {
		value := strings.TrimSpace(dto.GotifyToken)
		config.GotifyToken = &value
	}
	if dto.GotifyPriority != nil {
		config.GotifyPriority = *dto.GotifyPriority
	}
	if config.EmailEnabled == 1 && config.NotifyEmail == nil {
		return appErrors.New(appErrors.NotifyEmailNotConfigured)
	}
	if config.GotifyEnabled == 1 && (config.GotifyURL == nil ||
		config.GotifyToken == nil || strings.TrimSpace(*config.GotifyToken) == "") {
		return appErrors.New(appErrors.NotifyGotifyNotConfigured)
	}
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.SysNotificationConfig{}).Where("id = 1").
		Updates(map[string]any{
			"email_enabled": config.EmailEnabled, "notify_email": config.NotifyEmail,
			"reminder_days": config.ReminderDays, "gotify_enabled": config.GotifyEnabled,
			"gotify_url": config.GotifyURL, "gotify_token": config.GotifyToken,
			"gotify_priority": config.GotifyPriority,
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
		for _, item := range dto.Rules {
			event := notify.Event(strings.ToUpper(strings.TrimSpace(item.EventType)))
			if _, ok := eventMetas[event]; !ok {
				return appErrors.New(appErrors.NotifyEventInvalid)
			}
			if err := upsertRule(tx, index, event, "EMAIL", item.EmailEnabled); err != nil {
				return err
			}
			if err := upsertRule(tx, index, event, "GOTIFY", item.GotifyEnabled); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *NotificationConfigService) Settings(ctx context.Context) (Settings, error) {
	config, err := s.requireConfig(ctx)
	if err != nil {
		return Settings{}, err
	}
	gotifyURL, gotifyToken := "", ""
	if config.GotifyURL != nil {
		gotifyURL = *config.GotifyURL
	}
	if config.GotifyToken != nil {
		gotifyToken = *config.GotifyToken
	}
	notifyEmail := ""
	if config.NotifyEmail != nil {
		notifyEmail = *config.NotifyEmail
	}
	return Settings{
		EmailEnabled: config.EmailEnabled == 1, NotifyEmail: notifyEmail,
		ReminderDays: valueOrDefault(config.ReminderDays, 7), GotifyEnabled: config.GotifyEnabled == 1,
		GotifyURL: gotifyURL, GotifyToken: gotifyToken,
		GotifyPriority: valueOrDefault(config.GotifyPriority, 5),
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

package system

import (
	"context"
	"html"
	"log/slog"
	"strings"
	"time"

	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/platform/mail"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const dailyDedupePrefix = "fms:notify:daily:"

type NotificationService struct {
	db     *gorm.DB
	rdb    *redis.Client
	config *NotificationConfigService
	mail   *mail.Service
	gotify *GotifyClient
}

func NewNotificationService(db *gorm.DB, rdb *redis.Client, config *NotificationConfigService,
	mailSvc *mail.Service, gotify *GotifyClient) *NotificationService {
	return &NotificationService{db: db, rdb: rdb, config: config, mail: mailSvc, gotify: gotify}
}

func (s *NotificationService) NotifyEvent(ctx context.Context, event notify.Event, title, message string) {
	s.sendEvent(ctx, event, title, message, "", false)
}

func (s *NotificationService) NotifyDailyReminders(force bool) {
	ctx := context.Background()
	settings, err := s.config.Settings(ctx)
	if err != nil {
		slog.Warn("读取通知配置失败", "error", err.Error())
		return
	}
	if !settings.EmailEnabled && !settings.GotifyEnabled {
		return
	}
	rules, err := s.config.Rules(ctx)
	if err != nil {
		slog.Warn("读取通知规则失败", "error", err.Error())
		return
	}
	index := indexRules(rules)
	assetEnabled := ruleEnabled(index, notify.EventAssetExpiring, "EMAIL") ||
		ruleEnabled(index, notify.EventAssetExpiring, "GOTIFY")
	subEnabled := ruleEnabled(index, notify.EventSubscriptionExpiring, "EMAIL") ||
		ruleEnabled(index, notify.EventSubscriptionExpiring, "GOTIFY")
	billEnabled := ruleEnabled(index, notify.EventBillDue, "EMAIL") ||
		ruleEnabled(index, notify.EventBillDue, "GOTIFY")
	opCostEnabled := ruleEnabled(index, notify.EventOperatingCostExpiring, "EMAIL") ||
		ruleEnabled(index, notify.EventOperatingCostExpiring, "GOTIFY")
	if !assetEnabled && !subEnabled && !billEnabled && !opCostEnabled {
		return
	}
	today := time.Now()
	var tenants []model.SysTenant
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Where("status = 1").Find(&tenants).Error; err != nil {
		slog.Warn("查询租户失败", "error", err.Error())
		return
	}
	assetLines := make([]string, 0)
	subLines := make([]string, 0)
	billLines := make([]string, 0)
	opCostLines := make([]string, 0)
	for _, space := range tenants {
		tenantCtx := tenant.WithTenant(ctx, space.ID)
		if assetEnabled {
			s.appendAssets(tenantCtx, space, today, settings.ReminderDays, &assetLines)
		}
		if subEnabled {
			s.appendSubscriptions(tenantCtx, space, today, settings.ReminderDays, &subLines)
		}
		if billEnabled {
			s.appendBills(tenantCtx, space, today, settings.ReminderDays, &billLines)
		}
		if opCostEnabled {
			s.appendOperatingCosts(tenantCtx, space, today, settings.ReminderDays, &opCostLines)
		}
	}
	dateKey := today.Format("2006-01-02")
	if len(assetLines) > 0 {
		s.sendEvent(ctx, notify.EventAssetExpiring, "FMS · 资产到期提醒",
			"以下资产即将到期：\n\n"+strings.Join(assetLines, "\n"),
			"ASSET_EXPIRING:"+dateKey, force)
	}
	if len(subLines) > 0 {
		s.sendEvent(ctx, notify.EventSubscriptionExpiring, "FMS · 订阅到期提醒",
			"以下订阅即将到期：\n\n"+strings.Join(subLines, "\n"),
			"SUBSCRIPTION_EXPIRING:"+dateKey, force)
	}
	if len(billLines) > 0 {
		s.sendEvent(ctx, notify.EventBillDue, "FMS · 账单缴费提醒",
			"以下账单即将到期或已逾期：\n\n"+strings.Join(billLines, "\n"),
			"BILL_DUE:"+dateKey, force)
	}
	if len(opCostLines) > 0 {
		s.sendEvent(ctx, notify.EventOperatingCostExpiring, "FMS · 运营成本到期提醒",
			"以下服务器/域名等运营成本即将到期或已逾期：\n\n"+strings.Join(opCostLines, "\n"),
			"OPERATING_COST_EXPIRING:"+dateKey, force)
	}
}

func (s *NotificationService) TestGotify(ctx context.Context) error {
	settings, err := s.config.Settings(ctx)
	if err != nil {
		return err
	}
	return s.gotify.Send(ctx, settings, "FMS · Gotify 测试",
		"如果你看到这条消息，说明 FMS 的 Gotify 通道配置可用。")
}

func (s *NotificationService) sendEvent(ctx context.Context, event notify.Event, title, message,
	dedupeKey string, force bool) {
	settings, err := s.config.Settings(ctx)
	if err != nil {
		return
	}
	rules, err := s.config.Rules(ctx)
	if err != nil {
		return
	}
	index := indexRules(rules)
	safeHTML := `<div style="font-family:-apple-system,Segoe UI,Roboto,Arial,sans-serif;` +
		`line-height:1.8;color:#222;white-space:pre-wrap">` + html.EscapeString(message) + `</div>`

	if ruleEnabled(index, event, "EMAIL") && settings.EmailEnabled && strings.TrimSpace(settings.NotifyEmail) != "" {
		if s.config.MailReady(ctx) {
			if dedupeKey == "" || force || s.acquire(ctx, dedupeKey, "EMAIL") {
				if err := s.mail.SendMessage(ctx, settings.NotifyEmail, title, safeHTML, message); err != nil {
					s.release(ctx, dedupeKey, "EMAIL")
					slog.Warn("通知邮件发送失败", "event", event, "error", err.Error())
				}
			}
		} else {
			slog.Info("邮件通知未发送：Resend 未启用或缺少 API Key", "event", event)
		}
	}
	if ruleEnabled(index, event, "GOTIFY") && settings.GotifyEnabled && settings.HasGotify() {
		if dedupeKey == "" || force || s.acquire(ctx, dedupeKey, "GOTIFY") {
			if err := s.gotify.Send(ctx, settings, title, message); err != nil {
				s.release(ctx, dedupeKey, "GOTIFY")
				slog.Warn("Gotify 通知发送失败", "event", event, "error", err.Error())
			}
		}
	}
}

func (s *NotificationService) acquire(ctx context.Context, dedupeKey, channel string) bool {
	key := dailyDedupePrefix + dedupeKey + ":" + channel
	ok, err := s.rdb.SetNX(ctx, key, "1", 48*time.Hour).Result()
	return err == nil && ok
}

func (s *NotificationService) release(ctx context.Context, dedupeKey, channel string) {
	if dedupeKey == "" {
		return
	}
	s.rdb.Del(ctx, dailyDedupePrefix+dedupeKey+":"+channel)
}

func (s *NotificationService) appendAssets(ctx context.Context, space model.SysTenant, today time.Time,
	days int, lines *[]string) {
	until := today.AddDate(0, 0, days)
	var items []model.AssetItem
	err := s.db.WithContext(ctx).
		Where("((expire_date BETWEEN ? AND ?) OR (warranty_end BETWEEN ? AND ?)) AND status NOT IN ?",
			today, until, today, until, []string{"SOLD", "SCRAPPED", "DEPLETED", "LOST"}).
		Find(&items).Error
	if err != nil {
		return
	}
	for _, item := range items {
		if item.ExpireDate != nil && !item.ExpireDate.Before(today) && !item.ExpireDate.After(until) {
			*lines = append(*lines, "• "+space.TenantName+" · "+item.Name+" — "+
				item.ExpireDate.Format("2006-01-02")+" 过期（"+daysText(today, *item.ExpireDate)+"）")
		}
		if item.WarrantyEnd != nil && !item.WarrantyEnd.Before(today) && !item.WarrantyEnd.After(until) {
			*lines = append(*lines, "• "+space.TenantName+" · "+item.Name+" — "+
				item.WarrantyEnd.Format("2006-01-02")+" 保修到期（"+daysText(today, *item.WarrantyEnd)+"）")
		}
	}
}

func (s *NotificationService) appendSubscriptions(ctx context.Context, space model.SysTenant, today time.Time,
	defaultDays int, lines *[]string) {
	maxUntil := today.AddDate(0, 0, maxInt(defaultDays, 30))
	var items []model.SubscriptionItem
	err := s.db.WithContext(ctx).Where("status = ?", "ACTIVE").
		Where("end_date BETWEEN ? AND ?", today, maxUntil).Find(&items).Error
	if err != nil {
		return
	}
	for _, item := range items {
		if item.EndDate == nil {
			continue
		}
		days := item.RemindDays
		if !item.EndDate.After(today.AddDate(0, 0, days)) {
			*lines = append(*lines, "• "+space.TenantName+" · "+item.Name+" — "+
				item.EndDate.Format("2006-01-02")+" 到期（"+daysText(today, *item.EndDate)+"）")
		}
	}
}

func (s *NotificationService) appendBills(ctx context.Context, space model.SysTenant, today time.Time,
	defaultDays int, lines *[]string) {
	maxUntil := today.AddDate(0, 0, maxInt(defaultDays, 30))
	var items []model.BillItem
	err := s.db.WithContext(ctx).Where("status = ?", "ACTIVE").
		Where("next_due_date <= ?", maxUntil).Find(&items).Error
	if err != nil {
		return
	}
	for _, item := range items {
		days := item.RemindDays
		if item.NextDueDate.After(today.AddDate(0, 0, days)) {
			continue
		}
		diff := int(item.NextDueDate.Sub(dayStart(today)).Hours() / 24)
		text := ""
		if diff < 0 {
			text = "已逾期 " + itoa(-diff) + " 天"
		} else if diff == 0 {
			text = "今天到期"
		} else {
			text = "还有 " + itoa(diff) + " 天"
		}
		*lines = append(*lines, "• "+space.TenantName+" · "+item.Name+" — "+
			item.NextDueDate.Format("2006-01-02")+" 到期（"+text+"）")
	}
}

func (s *NotificationService) appendOperatingCosts(ctx context.Context, space model.SysTenant, today time.Time,
	reminderDays int, lines *[]string) {
	days := reminderDays
	if days <= 0 {
		days = 7
	}
	until := today.AddDate(0, 0, days)
	var items []model.SiteOperatingCost
	err := s.db.WithContext(ctx).
		Where("status = ? AND expire_date IS NOT NULL AND expire_date <= ?", "ACTIVE", until).
		Order("expire_date ASC").
		Find(&items).Error
	if err != nil {
		return
	}
	for _, item := range items {
		if item.ExpireDate == nil {
			continue
		}
		diff := int(dayStart(*item.ExpireDate).Sub(dayStart(today)).Hours() / 24)
		text := ""
		if diff < 0 {
			text = "已逾期 " + itoa(-diff) + " 天"
		} else if diff == 0 {
			text = "今天到期"
		} else {
			text = "还有 " + itoa(diff) + " 天"
		}
		provider := ""
		if item.Provider != nil && strings.TrimSpace(*item.Provider) != "" {
			provider = "（" + strings.TrimSpace(*item.Provider) + "）"
		}
		*lines = append(*lines, "• "+space.TenantName+" · "+item.Name+provider+" — "+
			item.ExpireDate.Format("2006-01-02")+" 到期（"+text+"）")
	}
}

func daysText(from, to time.Time) string {
	days := int(dayStart(to).Sub(dayStart(from)).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return itoa(days) + " 天后"
}

func dayStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

package system

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/platform/mail"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	dailyDedupePrefix      = "fms:notify:daily:"
	inboxDailyDedupePrefix = "fms:inbox:daily:"
)

type dailyNoticeItem struct {
	Line    string
	Title   string
	Content string
	BizType string
	BizID   int64
}

type NotificationService struct {
	db      *gorm.DB
	rdb     *redis.Client
	config  *NotificationConfigService
	mail    *mail.Service
	gotify  *GotifyClient
	inbox   *InboxService
	senders map[string]ChannelSender
}

func NewNotificationService(db *gorm.DB, rdb *redis.Client, config *NotificationConfigService,
	mailSvc *mail.Service, gotify *GotifyClient, inbox *InboxService) *NotificationService {
	senders := map[string]ChannelSender{
		ChannelGotify:   gotify,
		ChannelWeCom:    NewWeComSender(),
		ChannelTelegram: NewTelegramSender(),
		ChannelBark:     NewBarkSender(),
		ChannelNtfy:     NewNtfySender(),
		ChannelWebhook:  NewWebhookSender(),
	}
	return &NotificationService{
		db:      db,
		rdb:     rdb,
		config:  config,
		mail:    mailSvc,
		gotify:  gotify,
		inbox:   inbox,
		senders: senders,
	}
}

func (s *NotificationService) NotifyEvent(ctx context.Context, event notify.Event, title, message string) {
	s.sendEvent(ctx, event, title, message, "", false)
}

func (s *NotificationService) TestGotify(ctx context.Context) error {
	return s.TestChannel(ctx, ChannelGotify)
}

func (s *NotificationService) TestChannel(ctx context.Context, channel string) error {
	ch := strings.ToUpper(strings.TrimSpace(channel))
	sender, ok := s.senders[ch]
	if !ok {
		return appErrors.New(appErrors.NotifyChannelInvalid)
	}
	settings, err := s.config.Settings(ctx)
	if err != nil {
		return err
	}
	title := "FMS · " + channelDisplayName(ch) + " 测试"
	message := "如果你看到这条消息，说明 FMS 的 " + channelDisplayName(ch) + " 通道配置可用。"
	return sender.Send(withNotifyEvent(ctx, "TEST"), settings, title, message)
}

func channelDisplayName(channel string) string {
	switch channel {
	case ChannelGotify:
		return "Gotify"
	case ChannelWeCom:
		return "企业微信"
	case ChannelTelegram:
		return "Telegram"
	case ChannelBark:
		return "Bark"
	case ChannelNtfy:
		return "ntfy"
	case ChannelWebhook:
		return "Webhook"
	default:
		return channel
	}
}

func (s *NotificationService) NotifyDailyReminders(force bool) {
	ctx := context.Background()
	settings, err := s.config.Settings(ctx)
	if err != nil {
		slog.Warn("读取通知配置失败", "error", err.Error())
		return
	}
	rules, err := s.config.Rules(ctx)
	if err != nil {
		slog.Warn("读取通知规则失败", "error", err.Error())
		return
	}
	index := indexRules(rules)
	externalEnabled := settings.AnyExternalEnabled()
	assetExt := externalEnabled && anyChannelRuleEnabled(index, notify.EventAssetExpiring)
	subExt := externalEnabled && anyChannelRuleEnabled(index, notify.EventSubscriptionExpiring)
	billExt := externalEnabled && anyChannelRuleEnabled(index, notify.EventBillDue)
	opCostExt := externalEnabled && anyChannelRuleEnabled(index, notify.EventOperatingCostExpiring)
	medicalExt := externalEnabled && anyChannelRuleEnabled(index, notify.EventMedicalFollowUp)

	today := time.Now()
	dateKey := today.Format("2006-01-02")

	var tenants []model.SysTenant
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Where("status = 1").Find(&tenants).Error; err != nil {
		slog.Warn("查询租户失败", "error", err.Error())
		return
	}

	assetLines := make([]string, 0)
	subLines := make([]string, 0)
	billLines := make([]string, 0)
	opCostLines := make([]string, 0)
	medicalLines := make([]string, 0)

	for _, space := range tenants {
		tenantCtx := tenant.WithTenant(ctx, space.ID)

		assetItems := s.collectAssets(tenantCtx, space, today, settings.ReminderDays)
		s.writeDailyInbox(ctx, space.ID, notify.EventAssetExpiring, dateKey, assetItems)
		if assetExt {
			for _, it := range assetItems {
				assetLines = append(assetLines, it.Line)
			}
		}

		subItems := s.collectSubscriptions(tenantCtx, space, today, settings.ReminderDays)
		s.writeDailyInbox(ctx, space.ID, notify.EventSubscriptionExpiring, dateKey, subItems)
		if subExt {
			for _, it := range subItems {
				subLines = append(subLines, it.Line)
			}
		}

		billItems := s.collectBills(tenantCtx, space, today, settings.ReminderDays)
		s.writeDailyInbox(ctx, space.ID, notify.EventBillDue, dateKey, billItems)
		if billExt {
			for _, it := range billItems {
				billLines = append(billLines, it.Line)
			}
		}

		opCostItems := s.collectOperatingCosts(tenantCtx, space, today, settings.ReminderDays)
		s.writeDailyInbox(ctx, space.ID, notify.EventOperatingCostExpiring, dateKey, opCostItems)
		if opCostExt {
			for _, it := range opCostItems {
				opCostLines = append(opCostLines, it.Line)
			}
		}

		medicalItems := s.collectMedicalFollowUps(ctx, space, today)
		s.writeDailyInbox(ctx, space.ID, notify.EventMedicalFollowUp, dateKey, medicalItems)
		if medicalExt {
			for _, it := range medicalItems {
				medicalLines = append(medicalLines, it.Line)
			}
		}
	}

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
	if len(medicalLines) > 0 {
		s.sendEvent(ctx, notify.EventMedicalFollowUp, "FMS · 复诊提醒",
			"以下就诊记录即将到达复诊日期：\n\n"+strings.Join(medicalLines, "\n"),
			"MEDICAL_FOLLOW_UP:"+dateKey, force)
	}
}

func (s *NotificationService) writeDailyInbox(ctx context.Context, tenantID int64,
	event notify.Event, dateKey string, items []dailyNoticeItem) {
	if s.inbox == nil || len(items) == 0 {
		return
	}
	if !s.acquireInboxDaily(ctx, tenantID, event, dateKey) {
		return
	}
	for _, it := range items {
		bizType := it.BizType
		bizID := it.BizID
		if err := s.inbox.CreateInboxForTenant(ctx, tenantID, event, it.Title, it.Content, &bizType, &bizID); err != nil {
			slog.Warn("写入站内每日提醒失败", "tenantId", tenantID, "event", event, "error", err.Error())
		}
	}
}

func anyChannelRuleEnabled(index map[string]model.SysNotificationRule, event notify.Event) bool {
	for _, ch := range allChannels {
		if ruleEnabled(index, event, ch) {
			return true
		}
	}
	return false
}

func channelConfiguredAndEnabled(settings Settings, channel string) bool {
	switch channel {
	case ChannelGotify:
		return settings.GotifyEnabled && settings.HasGotify()
	case ChannelWeCom:
		return settings.WecomEnabled && settings.HasWeCom()
	case ChannelTelegram:
		return settings.TelegramEnabled && settings.HasTelegram()
	case ChannelBark:
		return settings.BarkEnabled && settings.HasBark()
	case ChannelNtfy:
		return settings.NtfyEnabled && settings.HasNtfy()
	case ChannelWebhook:
		return settings.WebhookEnabled && settings.HasWebhook()
	default:
		return false
	}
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

	if ruleEnabled(index, event, ChannelEmail) && settings.EmailEnabled && strings.TrimSpace(settings.NotifyEmail) != "" {
		if s.config.MailReady(ctx) {
			if dedupeKey == "" || force || s.acquire(ctx, dedupeKey, ChannelEmail) {
				safeHTML := `<div style="font-family:-apple-system,Segoe UI,Roboto,Arial,sans-serif;` +
					`line-height:1.8;color:#222;white-space:pre-wrap">` + html.EscapeString(message) + `</div>`
				if err := s.mail.SendMessage(ctx, settings.NotifyEmail, title, safeHTML, message); err != nil {
					s.release(ctx, dedupeKey, ChannelEmail)
					slog.Warn("通知邮件发送失败", "event", event, "error", err.Error())
				}
			}
		} else {
			slog.Info("邮件通知未发送：Resend 未启用或缺少 API Key", "event", event)
		}
	}

	eventCtx := withNotifyEvent(ctx, string(event))
	for _, ch := range allChannels {
		if ch == ChannelEmail {
			continue
		}
		if !ruleEnabled(index, event, ch) || !channelConfiguredAndEnabled(settings, ch) {
			continue
		}
		sender, ok := s.senders[ch]
		if !ok {
			continue
		}
		if dedupeKey == "" || force || s.acquire(ctx, dedupeKey, ch) {
			if err := sender.Send(eventCtx, settings, title, message); err != nil {
				s.release(ctx, dedupeKey, ch)
				slog.Warn("通知渠道发送失败", "channel", ch, "event", event, "error", err.Error())
			}
		}
	}
}

func (s *NotificationService) acquire(ctx context.Context, dedupeKey, channel string) bool {
	if s.rdb == nil {
		return true
	}
	key := dailyDedupePrefix + dedupeKey + ":" + channel
	ok, err := s.rdb.SetNX(ctx, key, "1", 48*time.Hour).Result()
	return err == nil && ok
}

func (s *NotificationService) release(ctx context.Context, dedupeKey, channel string) {
	if s.rdb == nil || dedupeKey == "" {
		return
	}
	s.rdb.Del(ctx, dailyDedupePrefix+dedupeKey+":"+channel)
}

func (s *NotificationService) acquireInboxDaily(ctx context.Context, tenantID int64, event notify.Event, dateKey string) bool {
	if s.rdb == nil {
		return true
	}
	key := fmt.Sprintf("%s%d:%s:%s", inboxDailyDedupePrefix, tenantID, event, dateKey)
	ok, err := s.rdb.SetNX(ctx, key, "1", 48*time.Hour).Result()
	return err == nil && ok
}

func (s *NotificationService) collectAssets(ctx context.Context, space model.SysTenant, today time.Time,
	days int) []dailyNoticeItem {
	until := today.AddDate(0, 0, days)
	var items []model.AssetItem
	err := s.db.WithContext(ctx).
		Where("((expire_date BETWEEN ? AND ?) OR (warranty_end BETWEEN ? AND ?)) AND status NOT IN ?",
			today, until, today, until, []string{"SOLD", "SCRAPPED", "DEPLETED", "LOST"}).
		Find(&items).Error
	if err != nil {
		return nil
	}
	out := make([]dailyNoticeItem, 0)
	for _, item := range items {
		if item.ExpireDate != nil && !item.ExpireDate.Before(today) && !item.ExpireDate.After(until) {
			desc := item.ExpireDate.Format("2006-01-02") + " 过期（" + daysText(today, *item.ExpireDate) + "）"
			out = append(out, dailyNoticeItem{
				Line:    "• " + space.TenantName + " · " + item.Name + " — " + desc,
				Title:   "资产即将过期：" + item.Name,
				Content: desc,
				BizType: "ASSET",
				BizID:   item.ID,
			})
		}
		if item.WarrantyEnd != nil && !item.WarrantyEnd.Before(today) && !item.WarrantyEnd.After(until) {
			desc := item.WarrantyEnd.Format("2006-01-02") + " 保修到期（" + daysText(today, *item.WarrantyEnd) + "）"
			out = append(out, dailyNoticeItem{
				Line:    "• " + space.TenantName + " · " + item.Name + " — " + desc,
				Title:   "资产保修即将到期：" + item.Name,
				Content: desc,
				BizType: "ASSET",
				BizID:   item.ID,
			})
		}
	}
	return out
}

func (s *NotificationService) collectSubscriptions(ctx context.Context, space model.SysTenant, today time.Time,
	defaultDays int) []dailyNoticeItem {
	maxUntil := today.AddDate(0, 0, maxInt(defaultDays, 30))
	var items []model.SubscriptionItem
	err := s.db.WithContext(ctx).Where("status = ?", "ACTIVE").
		Where("end_date BETWEEN ? AND ?", today, maxUntil).Find(&items).Error
	if err != nil {
		return nil
	}
	out := make([]dailyNoticeItem, 0)
	for _, item := range items {
		if item.EndDate == nil {
			continue
		}
		days := item.RemindDays
		if !item.EndDate.After(today.AddDate(0, 0, days)) {
			desc := item.EndDate.Format("2006-01-02") + " 到期（" + daysText(today, *item.EndDate) + "）"
			out = append(out, dailyNoticeItem{
				Line:    "• " + space.TenantName + " · " + item.Name + " — " + desc,
				Title:   "订阅即将到期：" + item.Name,
				Content: desc,
				BizType: "SUBSCRIPTION",
				BizID:   item.ID,
			})
		}
	}
	return out
}

func (s *NotificationService) collectBills(ctx context.Context, space model.SysTenant, today time.Time,
	defaultDays int) []dailyNoticeItem {
	maxUntil := today.AddDate(0, 0, maxInt(defaultDays, 30))
	var items []model.BillItem
	err := s.db.WithContext(ctx).Where("status = ?", "ACTIVE").
		Where("next_due_date <= ?", maxUntil).Find(&items).Error
	if err != nil {
		return nil
	}
	out := make([]dailyNoticeItem, 0)
	for _, item := range items {
		days := item.RemindDays
		if item.NextDueDate.After(today.AddDate(0, 0, days)) {
			continue
		}
		diff := int(dayStart(item.NextDueDate).Sub(dayStart(today)).Hours() / 24)
		text := dueStatusText(diff)
		desc := item.NextDueDate.Format("2006-01-02") + " 到期（" + text + "）"
		out = append(out, dailyNoticeItem{
			Line:    "• " + space.TenantName + " · " + item.Name + " — " + desc,
			Title:   "账单缴费提醒：" + item.Name,
			Content: desc,
			BizType: "BILL",
			BizID:   item.ID,
		})
	}
	return out
}

func (s *NotificationService) collectOperatingCosts(ctx context.Context, space model.SysTenant, today time.Time,
	reminderDays int) []dailyNoticeItem {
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
		return nil
	}
	out := make([]dailyNoticeItem, 0)
	for _, item := range items {
		if item.ExpireDate == nil {
			continue
		}
		diff := int(dayStart(*item.ExpireDate).Sub(dayStart(today)).Hours() / 24)
		text := dueStatusText(diff)
		provider := ""
		if item.Provider != nil && strings.TrimSpace(*item.Provider) != "" {
			provider = "（" + strings.TrimSpace(*item.Provider) + "）"
		}
		desc := item.ExpireDate.Format("2006-01-02") + " 到期（" + text + "）"
		out = append(out, dailyNoticeItem{
			Line:    "• " + space.TenantName + " · " + item.Name + provider + " — " + desc,
			Title:   "运营成本到期：" + item.Name + provider,
			Content: desc,
			BizType: "OPERATING_COST",
			BizID:   item.ID,
		})
	}
	return out
}

func (s *NotificationService) collectMedicalFollowUps(ctx context.Context, space model.SysTenant,
	today time.Time) []dailyNoticeItem {
	todayStart := dayStart(today)
	maxUntil := todayStart.AddDate(0, 0, 30)
	type visitRow struct {
		ID           int64
		Hospital     string
		Department   *string
		Diagnosis    *string
		FollowUpDate time.Time
		RemindDays   int
		MemberName   string
	}
	var rows []visitRow
	err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Table("medical_visit mv").
		Select("mv.id, mv.hospital, mv.department, mv.diagnosis, mv.follow_up_date, mv.remind_days, mm.name AS member_name").
		Joins("JOIN medical_member mm ON mm.id = mv.member_id AND mm.deleted = 0").
		Where("mv.tenant_id = ? AND mv.deleted = 0 AND mv.follow_up_date IS NOT NULL AND mv.follow_up_date >= ? AND mv.follow_up_date <= ?",
			space.ID, todayStart, maxUntil).
		Order("mv.follow_up_date ASC").
		Scan(&rows).Error
	if err != nil {
		return nil
	}
	out := make([]dailyNoticeItem, 0)
	for _, r := range rows {
		days := r.RemindDays
		if days <= 0 {
			days = 3
		}
		if dayStart(r.FollowUpDate).After(todayStart.AddDate(0, 0, days)) {
			continue
		}
		dept := ""
		if r.Department != nil && strings.TrimSpace(*r.Department) != "" {
			dept = " · " + strings.TrimSpace(*r.Department)
		}
		diag := ""
		if r.Diagnosis != nil && strings.TrimSpace(*r.Diagnosis) != "" {
			diag = "（" + strings.TrimSpace(*r.Diagnosis) + "）"
		}
		desc := r.MemberName + " · " + r.Hospital + dept + diag + " — " +
			r.FollowUpDate.Format("2006-01-02") + " 复诊（" + daysText(today, r.FollowUpDate) + "）"
		out = append(out, dailyNoticeItem{
			Line:    "• " + space.TenantName + " · " + desc,
			Title:   "复诊提醒：" + r.MemberName + " · " + r.Hospital,
			Content: desc,
			BizType: "MEDICAL_VISIT",
			BizID:   r.ID,
		})
	}
	return out
}

func dueStatusText(diff int) string {
	if diff < 0 {
		return "已逾期 " + itoa(-diff) + " 天"
	}
	if diff == 0 {
		return "今天到期"
	}
	return "还有 " + itoa(diff) + " 天"
}

func daysText(from, to time.Time) string {
	days := int(dayStart(to).Sub(dayStart(from)).Hours() / 24)
	if days <= 0 {
		return "今天"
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

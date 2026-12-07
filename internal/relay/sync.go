package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type SyncCredentials struct {
	SiteName       string
	BaseURL        string
	AccessToken    string
	APIUserID      string
	ExcludedUsers  string
	LastSyncStatus string
}

type SyncConfigProvider interface {
	DecryptedConfig(ctx context.Context) (SyncCredentials, error)
	RecordSyncResult(ctx context.Context, status, message string)
}

type RevenueSyncResultVO struct {
	SiteName         string `json:"siteName"`
	TotalFetched     int    `json:"totalFetched"`
	Inserted         int    `json:"inserted"`
	SkippedDuplicate int    `json:"skippedDuplicate"`
	SkippedExcluded  int    `json:"skippedExcluded"`
	// Repaired 是本次同步顺带修正的历史记录数（旧版本把「手动补单」金额记成了 0）。
	Repaired int `json:"repaired"`
}

type CheckinSyncResultVO struct {
	SiteName    string  `json:"siteName"`
	TotalLogs   int     `json:"totalLogs"`
	MatchedLogs int     `json:"matchedLogs"`
	DaysSynced  int     `json:"daysSynced"`
	TotalQuota  float64 `json:"totalQuota"`
}

type AllSyncResultVO struct {
	Revenue RevenueSyncResultVO `json:"revenue"`
	Checkin CheckinSyncResultVO `json:"checkin"`
}

type SyncService struct {
	db       *gorm.DB
	provider SyncConfigProvider
	client   *http.Client
	notifier notify.Notifier
}

func NewSyncService(db *gorm.DB, provider SyncConfigProvider, notifier notify.Notifier) *SyncService {
	return &SyncService{
		db:       db,
		provider: provider,
		client:   &http.Client{Timeout: 25 * time.Second},
		notifier: notifier,
	}
}

// reportFailure 记录失败并在「从成功转为失败」时发一次通知，避免每次重试都打扰。
func (s *SyncService) reportFailure(ctx context.Context, creds SyncCredentials, message string) {
	s.provider.RecordSyncResult(ctx, "FAILED", message)
	if s.notifier == nil || strings.EqualFold(creds.LastSyncStatus, "FAILED") {
		return
	}
	s.notifier.NotifyEvent(ctx, notify.EventSyncFailed,
		"FMS · 数据同步失败", creds.SiteName+"："+message)
}

type newAPILogItem struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	Type      int    `json:"type"`
	Content   string `json:"content"`
	Quota     int64  `json:"quota"`
	RequestID string `json:"request_id"`
	Other     string `json:"other"`
}

var (
	reYuanAmount = regexp.MustCompile(`(?:实付|支付|payment amount[:：]?)\s*[¥￥]?\s*([0-9]+(?:\.[0-9]+)?)`)
	reQuotaNum   = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)`)
	reReason     = regexp.MustCompile(`原因[：:]\s*([^\s，,;；]+)`)
	// new-api 的财务补单日志：Manually credited user 292: paid 15000000, bonus 0; reason: 支付宝
	reManualCredit = regexp.MustCompile(`(?i)\bpaid\s+(-?[0-9]+(?:\.[0-9]+)?)\s*,\s*bonus\s+(-?[0-9]+(?:\.[0-9]+)?)`)
)

func (s *SyncService) SyncRevenues(ctx context.Context) (RevenueSyncResultVO, error) {
	creds, err := s.provider.DecryptedConfig(ctx)
	if err != nil {
		return RevenueSyncResultVO{}, err
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return RevenueSyncResultVO{}, appErrors.NewMsg(appErrors.Unauthorized, "请先选择空间")
	}

	items, err := s.fetchLogs(ctx, creds, 1, 50)
	if err != nil {
		s.reportFailure(ctx, creds, "收入同步失败: "+err.Error())
		return RevenueSyncResultVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, err.Error())
	}

	excludedSet := parseExcludedUsers(creds.ExcludedUsers)

	var existingRows []struct {
		ID      int64   `gorm:"column:id"`
		TradeNo *string `gorm:"column:trade_no"`
		Remark  *string `gorm:"column:remark"`
		Amount  string  `gorm:"column:amount"`
	}
	if err := s.db.WithContext(ctx).Model(&model.SiteRevenue{}).
		Select("id, trade_no, remark, amount").
		Where("site_name = ?", creds.SiteName).
		Find(&existingRows).Error; err != nil {
		return RevenueSyncResultVO{}, err
	}
	type existingRevenue struct {
		ID     int64
		Amount decimal.Decimal
	}
	seenTradeNo := make(map[string]bool, len(existingRows))
	seenLogID := make(map[string]existingRevenue, len(existingRows))
	for _, r := range existingRows {
		if r.TradeNo != nil && strings.TrimSpace(*r.TradeNo) != "" {
			seenTradeNo[strings.TrimSpace(*r.TradeNo)] = true
		}
		if r.Remark != nil {
			if idx := strings.Index(*r.Remark, "日志 #"); idx >= 0 {
				rest := (*r.Remark)[idx+len("日志 #"):]
				if end := strings.IndexAny(rest, "；; "); end > 0 {
					seenLogID[rest[:end]] = existingRevenue{ID: r.ID, Amount: parseMoney(r.Amount)}
				}
			}
		}
	}

	toInsert := make([]model.SiteRevenue, 0)
	repairByID := make(map[int64]model.SiteRevenue)
	skippedDup := 0
	skippedExcl := 0
	seenBatch := make(map[string]bool)

	for _, it := range items {
		uname := strings.TrimSpace(it.Username)
		if excludedSet[strings.ToLower(uname)] {
			skippedExcl++
			continue
		}
		if shouldSkipRevenueLog(it.Content) {
			continue
		}
		logIDStr := strconv.FormatInt(it.ID, 10)
		tradeNo := strings.TrimSpace(it.RequestID)
		if tradeNo == "" {
			tradeNo = "newapi-log-" + logIDStr
		}
		row := buildRevenueFromLog(tenantID, creds.SiteName, it, tradeNo)
		existing, seenByLog := existingRevenue{}, false
		if it.ID > 0 {
			existing, seenByLog = seenLogID[logIDStr]
		}
		if seenTradeNo[tradeNo] || seenBatch[tradeNo] || seenByLog {
			// 旧版本把「手动补单」的 paid 额度当成 0 入库，这里顺带修正历史记录。
			if seenByLog && existing.ID > 0 && existing.Amount.IsZero() &&
				(row.Amount.GreaterThan(decimal.Zero) || row.QuotaAmount.Decimal.GreaterThan(decimal.Zero)) {
				repairByID[existing.ID] = row
			}
			skippedDup++
			continue
		}
		seenBatch[tradeNo] = true
		toInsert = append(toInsert, row)
	}

	if len(toInsert) > 0 {
		if err := s.db.WithContext(ctx).CreateInBatches(toInsert, 100).Error; err != nil {
			s.reportFailure(ctx, creds, "收入写入失败: "+err.Error())
			return RevenueSyncResultVO{}, err
		}
	}

	repaired := 0
	for id, row := range repairByID {
		result := s.db.WithContext(ctx).Model(&model.SiteRevenue{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"amount":       row.Amount,
				"quota_amount": row.QuotaAmount,
			})
		if result.Error != nil {
			s.reportFailure(ctx, creds, "收入修正失败: "+result.Error.Error())
			return RevenueSyncResultVO{}, result.Error
		}
		if result.RowsAffected > 0 {
			repaired++
		}
	}

	res := RevenueSyncResultVO{
		SiteName:         creds.SiteName,
		TotalFetched:     len(items),
		Inserted:         len(toInsert),
		SkippedDuplicate: skippedDup,
		SkippedExcluded:  skippedExcl,
		Repaired:         repaired,
	}
	s.provider.RecordSyncResult(ctx, "SUCCESS",
		fmt.Sprintf("收入同步完成：拉取 %d 条，新增 %d 条，修正 %d 条，跳过重复 %d 条，排除账号 %d 条",
			res.TotalFetched, res.Inserted, res.Repaired, res.SkippedDuplicate, res.SkippedExcluded))
	return res, nil
}

func (s *SyncService) SyncCheckins(ctx context.Context) (CheckinSyncResultVO, error) {
	creds, err := s.provider.DecryptedConfig(ctx)
	if err != nil {
		return CheckinSyncResultVO{}, err
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return CheckinSyncResultVO{}, appErrors.NewMsg(appErrors.Unauthorized, "请先选择空间")
	}

	items, err := s.fetchLogs(ctx, creds, 4, 50)
	if err != nil {
		s.reportFailure(ctx, creds, "签到同步失败: "+err.Error())
		return CheckinSyncResultVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, err.Error())
	}

	loc := time.FixedZone("CST", 8*3600)
	seenID := make(map[int64]bool)
	type dayAgg struct {
		count int
		quota float64
	}
	byDay := make(map[string]*dayAgg)
	detailRows := make([]model.SiteCheckinDetail, 0)
	matched := 0

	for _, it := range items {
		if it.ID > 0 {
			if seenID[it.ID] {
				continue
			}
			seenID[it.ID] = true
		}
		lower := strings.ToLower(it.Content)
		if !strings.Contains(lower, "check-in") && !strings.Contains(it.Content, "签到") {
			continue
		}
		m := reQuotaNum.FindStringSubmatch(it.Content)
		if len(m) < 2 {
			continue
		}
		val, err := strconv.ParseFloat(m[1], 64)
		if err != nil || val <= 0 {
			continue
		}
		ts := time.Unix(it.CreatedAt, 0).In(loc)
		day := ts.Format("2006-01-02")
		dayTime, _ := time.ParseInLocation("2006-01-02", day, loc)
		agg := byDay[day]
		if agg == nil {
			agg = &dayAgg{}
			byDay[day] = agg
		}
		agg.count++
		agg.quota += val
		matched++

		username := strings.TrimSpace(it.Username)
		if username == "" {
			username = fmt.Sprintf("user#%d", it.UserID)
		}
		var uidPtr *int64
		if it.UserID > 0 {
			u := it.UserID
			uidPtr = &u
		}
		q := math.Round(val*10000) / 10000
		rawQ := int64(math.Round(val * 500000))
		estCost := decimal.NewFromFloat(math.Round(val*100) / 100)
		detailRows = append(detailRows, model.SiteCheckinDetail{
			Base:           model.Base{ID: id.Next()},
			TenantID:       tenantID,
			SiteName:       creds.SiteName,
			CheckinDate:    dayTime,
			CheckinTime:    &ts,
			Username:       username,
			UpstreamUserID: uidPtr,
			QuotaAmount:    decimal.NewFromFloat(q),
			QuotaCurrency:  "🥚",
			RawQuota:       &rawQ,
			EstimatedCost:  decimal.NullDecimal{Decimal: estCost, Valid: true},
			ExternalID:     it.ID,
		})
	}

	days := make([]string, 0, len(byDay))
	for d := range byDay {
		days = append(days, d)
	}
	sort.Strings(days)

	totalQuota := 0.0
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("site_name = ? AND customer_name = ?", creds.SiteName, "每日签到汇总").
			Delete(&model.SiteCheckinReward{}).Error; err != nil {
			return err
		}
		rows := make([]model.SiteCheckinReward, 0, len(days))
		for _, d := range days {
			agg := byDay[d]
			dayTime, _ := time.ParseInLocation("2006-01-02", d, loc)
			q := math.Round(agg.quota*10000) / 10000
			rawQ := int64(math.Round(agg.quota * 500000))
			estCost := decimal.NewFromFloat(math.Round(agg.quota*100) / 100)
			cust := "每日签到汇总"
			rem := fmt.Sprintf("同步自 %s 系统日志（%d 人次签到）", creds.SiteName, agg.count)
			rows = append(rows, model.SiteCheckinReward{
				Base:          model.Base{ID: id.Next()},
				TenantID:      tenantID,
				SiteName:      creds.SiteName,
				CheckinDate:   dayTime,
				CustomerName:  &cust,
				CheckinCount:  agg.count,
				QuotaAmount:   decimal.NewFromFloat(q),
				QuotaCurrency: "🥚",
				RawQuota:      &rawQ,
				EstimatedCost: decimal.NullDecimal{Decimal: estCost, Valid: true},
				Remark:        &rem,
			})
			totalQuota += q
		}
		if len(rows) > 0 {
			if err := tx.CreateInBatches(rows, 100).Error; err != nil {
				return err
			}
		}
		if len(detailRows) > 0 {
			var existingIDs []int64
			if err := tx.Model(&model.SiteCheckinDetail{}).
				Where("site_name = ?", creds.SiteName).
				Pluck("external_id", &existingIDs).Error; err != nil {
				return err
			}
			existingMap := make(map[int64]bool, len(existingIDs))
			for _, eid := range existingIDs {
				existingMap[eid] = true
			}
			toInsert := make([]model.SiteCheckinDetail, 0, len(detailRows))
			for _, d := range detailRows {
				if d.ExternalID > 0 && existingMap[d.ExternalID] {
					continue
				}
				toInsert = append(toInsert, d)
			}
			if len(toInsert) > 0 {
				if err := tx.CreateInBatches(toInsert, 200).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		s.reportFailure(ctx, creds, "签到写入失败: "+err.Error())
		return CheckinSyncResultVO{}, err
	}

	res := CheckinSyncResultVO{
		SiteName:    creds.SiteName,
		TotalLogs:   len(items),
		MatchedLogs: matched,
		DaysSynced:  len(days),
		TotalQuota:  math.Round(totalQuota*10000) / 10000,
	}
	s.provider.RecordSyncResult(ctx, "SUCCESS",
		fmt.Sprintf("签到同步完成：汇总 %d 天 / %d 人次（%.4f 🥚）", res.DaysSynced, res.MatchedLogs, res.TotalQuota))
	return res, nil
}

func (s *SyncService) SyncAll(ctx context.Context) (AllSyncResultVO, error) {
	rev, err := s.SyncRevenues(ctx)
	if err != nil {
		return AllSyncResultVO{}, err
	}
	chk, err := s.SyncCheckins(ctx)
	if err != nil {
		return AllSyncResultVO{}, err
	}
	s.provider.RecordSyncResult(ctx, "SUCCESS",
		fmt.Sprintf("全量同步完成：收入新增 %d 条（跳过 %d），签到汇总 %d 天 / %d 人次",
			rev.Inserted, rev.SkippedDuplicate, chk.DaysSynced, chk.MatchedLogs))
	return AllSyncResultVO{Revenue: rev, Checkin: chk}, nil
}

// SyncAllForTenants 遍历已开启自动同步的租户依次执行全量拉取，单个租户失败不影响其他租户。
func (s *SyncService) SyncAllForTenants(ctx context.Context, tenantIDs []int64) {
	for _, tid := range tenantIDs {
		tCtx := tenant.WithTenant(ctx, tid)
		res, err := s.SyncAll(tCtx)
		if err != nil {
			slog.Warn("定时自动同步站点数据失败", "tenantId", tid, "error", err.Error())
			continue
		}
		slog.Info("定时自动同步站点数据完成",
			"tenantId", tid,
			"revenueInserted", res.Revenue.Inserted,
			"checkinDays", res.Checkin.DaysSynced,
		)
	}
}

func (s *SyncService) fetchLogs(ctx context.Context, creds SyncCredentials, logType int, maxPages int) ([]newAPILogItem, error) {
	var all []newAPILogItem
	for page := 1; page <= maxPages; page++ {
		url := fmt.Sprintf("%s/api/log/?type=%d&p=%d&page_size=100", creds.BaseURL, logType, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+creds.AccessToken)
		req.Header.Set("New-Api-User", creds.APIUserID)

		resp, err := s.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("请求 %s 失败: %w", creds.BaseURL, err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		var parsed struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
			Data    struct {
				Items []newAPILogItem `json:"items"`
				Total int             `json:"total"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("解析日志响应失败 (HTTP %d)", resp.StatusCode)
		}
		if resp.StatusCode >= 400 || !parsed.Success {
			msg := parsed.Message
			if msg == "" {
				msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
			return nil, fmt.Errorf("站点返回错误: %s", msg)
		}
		all = append(all, parsed.Data.Items...)
		if len(all) >= parsed.Data.Total || len(parsed.Data.Items) == 0 {
			break
		}
	}
	return all, nil
}

func shouldSkipRevenueLog(content string) bool {
	lower := strings.ToLower(strings.TrimSpace(content))
	if lower == "" {
		return true
	}
	return strings.Contains(lower, "increased user quota") ||
		strings.Contains(lower, "decreased user quota") ||
		strings.Contains(lower, "overrode user quota") ||
		strings.Contains(content, "调整用户额度") ||
		strings.Contains(content, "重置用户额度")
}

// manualCreditFromLog 解析 new-api 财务补单日志里的 paid/bonus 额度（单位：NewAPI quota）。
// 新日志在 other.op.params 里带结构化字段，旧日志只有 Content，两种都兜底。
func manualCreditFromLog(it newAPILogItem) (paid, bonus float64, ok bool) {
	if raw := strings.TrimSpace(it.Other); raw != "" {
		var other struct {
			Op *struct {
				Action string `json:"action"`
				Params struct {
					PaidDelta  *float64 `json:"paid_delta"`
					BonusDelta *float64 `json:"bonus_delta"`
				} `json:"params"`
			} `json:"op"`
		}
		if err := json.Unmarshal([]byte(raw), &other); err == nil && other.Op != nil {
			params := other.Op.Params
			if params.PaidDelta != nil || params.BonusDelta != nil {
				if params.PaidDelta != nil {
					paid = *params.PaidDelta
				}
				if params.BonusDelta != nil {
					bonus = *params.BonusDelta
				}
				return paid, bonus, true
			}
		}
	}
	if m := reManualCredit.FindStringSubmatch(it.Content); len(m) >= 3 {
		p, errP := strconv.ParseFloat(m[1], 64)
		b, errB := strconv.ParseFloat(m[2], 64)
		if errP == nil && errB == nil {
			return p, b, true
		}
	}
	return 0, 0, false
}

func buildRevenueFromLog(tenantID int64, siteName string, it newAPILogItem, tradeNo string) model.SiteRevenue {
	content := strings.TrimSpace(it.Content)
	lower := strings.ToLower(content)
	quotaVal := math.Round((float64(it.Quota)/500000.0)*100) / 100
	if quotaVal == 0 && strings.Contains(content, "🥚") {
		if m := reQuotaNum.FindStringSubmatch(content); len(m) >= 2 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				quotaVal = math.Round(v*100) / 100
			}
		}
	}

	source := "topup"
	paymentMethod := detectPaymentMethod(content)
	amount := quotaVal

	// new-api 财务补单日志：paid/bonus 的单位是 NewAPI quota（500000 = 1 元），
	// 实收只算 paid，发放额度算 paid + bonus。兼容旧日志只有 Content 的情况。
	paidUnits, bonusUnits, manualCredit := manualCreditFromLog(it)
	if manualCredit {
		quotaVal = math.Round((paidUnits+bonusUnits)/500000.0*100) / 100
		amount = math.Round(paidUnits/500000.0*100) / 100
		if paidUnits <= 0 {
			// 只赠送、没实收，归到手动入账，避免拉高收入口径。
			source = "manual"
		}
	}

	switch {
	case manualCredit:
		// 金额与额度已在上方按 paid/bonus 换算，这里不再走关键词兜底。
	case strings.Contains(content, "兑换码") || strings.Contains(lower, "redemption"):
		source = "redemption"
		paymentMethod = "redemption_code"
	case strings.Contains(content, "套餐订阅") || strings.Contains(content, "购买订阅") || strings.Contains(lower, "subscription"):
		source = "subscription"
		if strings.Contains(content, "余额支付") || strings.Contains(content, "使用余额") || strings.Contains(lower, "with balance") {
			amount = 0
			paymentMethod = "manual"
		} else if m := reYuanAmount.FindStringSubmatch(content); len(m) >= 2 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				amount = math.Round(v*100) / 100
			}
		}
	case strings.Contains(content, "赠送") && !strings.Contains(content, "实付"):
		source = "manual"
		paymentMethod = "manual"
		amount = 0
	case strings.Contains(content, "实付"):
		source = "topup"
		if m := reYuanAmount.FindStringSubmatch(content); len(m) >= 2 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				amount = math.Round(v*100) / 100
			}
		}
	default:
		if m := reYuanAmount.FindStringSubmatch(content); len(m) >= 2 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				amount = math.Round(v*100) / 100
			}
		}
	}

	var custPtr *string
	if uname := strings.TrimSpace(it.Username); uname != "" {
		custPtr = &uname
	}
	pmPtr := &paymentMethod
	tnPtr := &tradeNo
	rem := fmt.Sprintf("%s 日志 #%d；UID %d；%s", siteName, it.ID, it.UserID, content)
	if len([]rune(rem)) > 490 {
		rem = string([]rune(rem)[:490])
	}

	received := time.Unix(it.CreatedAt, 0)
	if it.CreatedAt <= 0 {
		received = time.Now()
	}

	return model.SiteRevenue{
		Base:          model.Base{ID: id.Next()},
		TenantID:      tenantID,
		SiteName:      siteName,
		Source:        source,
		CustomerName:  custPtr,
		Amount:        decimal.NewFromFloat(amount),
		QuotaAmount:   decimal.NullDecimal{Decimal: decimal.NewFromFloat(quotaVal), Valid: true},
		QuotaCurrency: "🥚",
		ReceivedTime:  received,
		PaymentMethod: pmPtr,
		TradeNo:       tnPtr,
		Status:        "PAID",
		Remark:        &rem,
		SettledTime:   settledTimeFor(source),
	}
}

func detectPaymentMethod(content string) string {
	lower := strings.ToLower(content)
	if m := reReason.FindStringSubmatch(content); len(m) >= 2 {
		reasonLower := strings.ToLower(m[1])
		switch {
		case strings.Contains(reasonLower, "qq"):
			return "qq"
		case strings.Contains(reasonLower, "微信") || strings.Contains(reasonLower, "wechat") || strings.Contains(reasonLower, "wx"):
			return "wechat"
		case strings.Contains(reasonLower, "支付宝") || strings.Contains(reasonLower, "alipay"):
			return "alipay"
		}
	}
	switch {
	case strings.Contains(lower, "alipay") || strings.Contains(content, "支付宝"):
		return "alipay"
	case strings.Contains(lower, "wechat") || strings.Contains(lower, "wxpay") || strings.Contains(content, "微信"):
		return "wechat"
	case strings.Contains(lower, "qq"):
		return "qq"
	case strings.Contains(lower, "stripe"):
		return "stripe"
	case strings.Contains(lower, "creem"):
		return "creem"
	case strings.Contains(lower, "waffo"):
		return "waffo"
	case strings.Contains(lower, "epay") || strings.Contains(content, "易支付"):
		return "epay"
	default:
		return "manual"
	}
}

func parseExcludedUsers(raw string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		if u := strings.ToLower(strings.TrimSpace(part)); u != "" {
			out[u] = true
		}
	}
	return out
}

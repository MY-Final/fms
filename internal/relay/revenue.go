package relay

import (
	"context"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type RevenueCreateDTO struct {
	SiteName      string           `json:"siteName"`
	Source        string           `json:"source"`
	CustomerName  string           `json:"customerName"`
	Amount        *decimal.Decimal `json:"amount"`
	QuotaAmount   *decimal.Decimal `json:"quotaAmount"`
	QuotaCurrency string           `json:"quotaCurrency"`
	ReceivedTime  *api.Time        `json:"receivedTime"`
	PaymentMethod string           `json:"paymentMethod"`
	TradeNo       string           `json:"tradeNo"`
	Status        string           `json:"status"`
	Campaign      string           `json:"campaign"`
	Remark        string           `json:"remark"`
}

type RevenueUpdateDTO = RevenueCreateDTO

type RevenueQueryDTO struct {
	Keyword       string `json:"keyword"`
	Status        string `json:"status"`
	Source        string `json:"source"`
	SiteName      string `json:"siteName"`
	PaymentMethod string `json:"paymentMethod"`
	CustomerName  string `json:"customerName"`
	Campaign      string `json:"campaign"`
	// Gift 区分收款与赠送/补偿额度：yes=仅赠送（实收为 0 但有发放额度），no=仅实际收款。
	Gift string `json:"gift"`
	// Settled 回款状态：yes=已结算，no=待结算（兑换码等第三方渠道）。
	Settled  string    `json:"settled"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type RevenueVO struct {
	ID            api.ID       `json:"id"`
	SiteName      string       `json:"siteName"`
	Source        string       `json:"source"`
	CustomerName  *string      `json:"customerName"`
	Amount        api.Decimal  `json:"amount"`
	QuotaAmount   *api.Decimal `json:"quotaAmount"`
	QuotaCurrency string       `json:"quotaCurrency"`
	ReceivedTime  api.Time     `json:"receivedTime"`
	PaymentMethod *string      `json:"paymentMethod"`
	TradeNo       *string      `json:"tradeNo"`
	Status        string       `json:"status"`
	Campaign      *string      `json:"campaign"`
	Settled       bool         `json:"settled"`
	SettledTime   *api.Time    `json:"settledTime"`
	Remark        *string      `json:"remark"`
	CreateTime    api.Time     `json:"createTime"`
	UpdateTime    api.Time     `json:"updateTime"`
}

type RevenueStatsVO struct {
	TotalAmount      api.Decimal `json:"totalAmount"`
	MonthAmount      api.Decimal `json:"monthAmount"`
	PendingAmount    api.Decimal `json:"pendingAmount"`
	PendingCount     int64       `json:"pendingCount"`
	RefundedAmount   api.Decimal `json:"refundedAmount"`
	UnsettledAmount  api.Decimal `json:"unsettledAmount"`
	UnsettledCount   int64       `json:"unsettledCount"`
	TotalCount       int64       `json:"totalCount"`
	LastReceivedTime *api.Time   `json:"lastReceivedTime"`
}

type RevenueService struct{ db *gorm.DB }

func NewRevenueService(db *gorm.DB) *RevenueService { return &RevenueService{db: db} }

func (s *RevenueService) Page(ctx context.Context, page api.PageQuery, query RevenueQueryDTO) (api.PageResult[RevenueVO], error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return api.PageResult[RevenueVO]{}, appErrors.New(appErrors.SiteRevenueDateInvalid)
	}
	q := s.db.WithContext(ctx).Model(&model.SiteRevenue{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(site_name LIKE ? OR customer_name LIKE ? OR trade_no LIKE ? OR remark LIKE ?)",
			like, like, like, like)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		status = strings.ToUpper(status)
		if !validStatus(status) {
			return api.PageResult[RevenueVO]{}, appErrors.New(appErrors.SiteRevenueStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if source := strings.TrimSpace(query.Source); source != "" {
		source = strings.ToLower(source)
		if !validRevenueSource(source) {
			return api.PageResult[RevenueVO]{}, appErrors.New(appErrors.SiteRevenueSourceInvalid)
		}
		q = q.Where("source = ?", source)
	}
	if site := strings.TrimSpace(query.SiteName); site != "" {
		q = q.Where("site_name = ?", site)
	}
	if customer := strings.TrimSpace(query.CustomerName); customer != "" {
		q = q.Where("customer_name = ?", customer)
	}
	if campaign := strings.TrimSpace(query.Campaign); campaign != "" {
		q = q.Where("campaign = ?", campaign)
	}
	switch strings.ToLower(strings.TrimSpace(query.Gift)) {
	case "yes":
		// 赠送/补偿：没有实收，但发放了额度。余额支付的套餐订阅不算赠送，排除。
		q = q.Where("amount <= 0 AND quota_amount > 0 AND source <> 'subscription'")
	case "no":
		q = q.Where("(amount > 0 OR source = 'subscription' OR quota_amount IS NULL OR quota_amount <= 0)")
	}
	if settled := strings.ToLower(strings.TrimSpace(query.Settled)); settled != "" {
		switch settled {
		case "yes":
			q = q.Where("settled_time IS NOT NULL")
		case "no":
			q = q.Where("settled_time IS NULL")
		}
	}
	if method := strings.TrimSpace(query.PaymentMethod); method != "" {
		q = q.Where("payment_method = ?", method)
	}
	if query.FromDate != nil {
		q = q.Where("received_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("received_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[RevenueVO]{}, err
	}
	var rows []model.SiteRevenue
	if err := q.Order("received_time DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[RevenueVO]{}, err
	}
	out := make([]RevenueVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toRevenueVO(row))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *RevenueService) Stats(ctx context.Context) (RevenueStatsVO, error) {
	var rows []model.SiteRevenue
	if err := s.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return RevenueStatsVO{}, err
	}
	totalAmount := decimal.Zero
	monthAmount := decimal.Zero
	pendingAmount := decimal.Zero
	refundedAmount := decimal.Zero
	var pendingCount int64
	var paidCount int64
	var unsettledAmount decimal.Decimal
	var unsettledCount int64
	var lastReceivedTime *api.Time
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonthStart := monthStart.AddDate(0, 1, 0)

	for _, row := range rows {
		switch row.Status {
		case "PAID":
			paidCount++
			totalAmount = totalAmount.Add(row.Amount)
			if row.SettledTime == nil {
				unsettledAmount = unsettledAmount.Add(row.Amount)
				unsettledCount++
			}
			if !row.ReceivedTime.Before(monthStart) && row.ReceivedTime.Before(nextMonthStart) {
				monthAmount = monthAmount.Add(row.Amount)
			}
			if lastReceivedTime == nil || row.ReceivedTime.After(lastReceivedTime.Time) {
				t := api.Time{Time: row.ReceivedTime}
				lastReceivedTime = &t
			}
		case "PENDING":
			pendingCount++
			pendingAmount = pendingAmount.Add(row.Amount)
		case "REFUNDED":
			refundedAmount = refundedAmount.Add(row.Amount)
		}
	}
	return RevenueStatsVO{
		TotalAmount:      api.Decimal{Decimal: totalAmount},
		MonthAmount:      api.Decimal{Decimal: monthAmount},
		PendingAmount:    api.Decimal{Decimal: pendingAmount},
		PendingCount:     pendingCount,
		RefundedAmount:   api.Decimal{Decimal: refundedAmount},
		UnsettledAmount:  api.Decimal{Decimal: unsettledAmount},
		UnsettledCount:   unsettledCount,
		TotalCount:       paidCount,
		LastReceivedTime: lastReceivedTime,
	}, nil
}

func (s *RevenueService) Sites(ctx context.Context) ([]string, error) {
	var rows []model.SiteRevenue
	if err := s.db.WithContext(ctx).Select("site_name").Find(&rows).Error; err != nil {
		return nil, err
	}
	set := make(map[string]struct{})
	for _, row := range rows {
		if p := strings.TrimSpace(row.SiteName); p != "" {
			set[p] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func (s *RevenueService) Create(ctx context.Context, dto RevenueCreateDTO) (int64, error) {
	row, err := buildRevenueItem(dto)
	if err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *RevenueService) Update(ctx context.Context, id int64, dto RevenueUpdateDTO) error {
	if _, err := s.requireRevenue(ctx, id); err != nil {
		return err
	}
	row, err := buildRevenueItem(dto)
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.SiteRevenue{}).Where("id = ?", id).Updates(map[string]any{
		"site_name":      row.SiteName,
		"source":         row.Source,
		"customer_name":  row.CustomerName,
		"amount":         row.Amount,
		"quota_amount":   row.QuotaAmount,
		"quota_currency": row.QuotaCurrency,
		"received_time":  row.ReceivedTime,
		"payment_method": row.PaymentMethod,
		"trade_no":       row.TradeNo,
		"status":         row.Status,
		"campaign":       row.Campaign,
		"remark":         row.Remark,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SiteRevenueNotFound)
	}
	return nil
}

func (s *RevenueService) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireRevenue(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SiteRevenue{}).Where("id = ?", id).Update("deleted", 1).Error
}

// Settle 标记/取消标记渠道回款，settled=true 时写入当前时间。
func (s *RevenueService) Settle(ctx context.Context, id int64, settled bool) error {
	if _, err := s.requireRevenue(ctx, id); err != nil {
		return err
	}
	var value any
	if settled {
		value = time.Now()
	}
	return s.db.WithContext(ctx).Model(&model.SiteRevenue{}).Where("id = ?", id).
		Updates(map[string]any{"settled_time": value}).Error
}

func (s *RevenueService) requireRevenue(ctx context.Context, id int64) (model.SiteRevenue, error) {
	var rows []model.SiteRevenue
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.SiteRevenue{}, err
	}
	if len(rows) == 0 {
		return model.SiteRevenue{}, appErrors.New(appErrors.SiteRevenueNotFound)
	}
	return rows[0], nil
}

func buildRevenueItem(dto RevenueCreateDTO) (model.SiteRevenue, error) {
	siteName := strings.TrimSpace(dto.SiteName)
	if siteName == "" {
		siteName = "kunrouter"
	}
	source := strings.ToLower(strings.TrimSpace(dto.Source))
	if source == "" {
		source = "topup"
	}
	if !validRevenueSource(source) {
		return model.SiteRevenue{}, appErrors.New(appErrors.SiteRevenueSourceInvalid)
	}
	if dto.Amount == nil {
		return model.SiteRevenue{}, appErrors.NewMsg(appErrors.ParamError, "请输入实收金额")
	}
	if dto.Amount.LessThan(decimal.Zero) {
		return model.SiteRevenue{}, appErrors.NewMsg(appErrors.ParamError, "实收金额不能为负数")
	}
	// 手动入账和余额支付的套餐订阅允许实收为 0：只记录发放额度，不计入实际收款。
	if source != "manual" && source != "subscription" &&
		dto.Amount.LessThan(decimal.RequireFromString("0.01")) {
		return model.SiteRevenue{}, appErrors.New(appErrors.SiteRevenueAmountInvalid)
	}
	quota := decimal.NullDecimal{}
	if dto.QuotaAmount != nil {
		if dto.QuotaAmount.LessThanOrEqual(decimal.Zero) {
			return model.SiteRevenue{}, appErrors.New(appErrors.SiteRevenueQuotaInvalid)
		}
		quota = decimal.NullDecimal{Decimal: *dto.QuotaAmount, Valid: true}
	}
	if dto.ReceivedTime == nil || dto.ReceivedTime.IsZero() {
		return model.SiteRevenue{}, appErrors.NewMsg(appErrors.ParamError, "请选择收款时间")
	}
	status := strings.ToUpper(strings.TrimSpace(dto.Status))
	if status == "" {
		status = "PAID"
	}
	if !validStatus(status) {
		return model.SiteRevenue{}, appErrors.New(appErrors.SiteRevenueStatusInvalid)
	}
	currency := strings.ToUpper(strings.TrimSpace(dto.QuotaCurrency))
	if currency == "" {
		currency = "USD"
	}
	return model.SiteRevenue{
		SiteName:      siteName,
		Source:        source,
		CustomerName:  trimToNull(dto.CustomerName),
		Amount:        dto.Amount.Round(2),
		QuotaAmount:   quota,
		QuotaCurrency: currency,
		ReceivedTime:  dto.ReceivedTime.Time,
		PaymentMethod: trimToNull(dto.PaymentMethod),
		TradeNo:       trimToNull(dto.TradeNo),
		Status:        status,
		Campaign:      trimToNull(dto.Campaign),
		Remark:        trimToNull(dto.Remark),
		// 兑换码等第三方渠道先记为待结算，回款后再标记；其余渠道登记即视为已结算。
		SettledTime: settledTimeFor(source),
	}, nil
}

// settledTimeFor 返回登记时的结算时间：第三方渠道（兑换码）为空表示待结算。
func settledTimeFor(source string) *time.Time {
	if source == "redemption" {
		return nil
	}
	now := time.Now()
	return &now
}

func toRevenueVO(row model.SiteRevenue) RevenueVO {
	var quotaAmount *api.Decimal
	if row.QuotaAmount.Valid {
		v := api.Decimal{Decimal: row.QuotaAmount.Decimal}
		quotaAmount = &v
	}
	var settledTime *api.Time
	if row.SettledTime != nil {
		t := api.Time{Time: *row.SettledTime}
		settledTime = &t
	}
	return RevenueVO{
		ID:            api.ID(row.ID),
		SiteName:      row.SiteName,
		Source:        row.Source,
		CustomerName:  row.CustomerName,
		Amount:        api.Decimal{Decimal: row.Amount},
		QuotaAmount:   quotaAmount,
		QuotaCurrency: row.QuotaCurrency,
		ReceivedTime:  api.Time{Time: row.ReceivedTime},
		PaymentMethod: row.PaymentMethod,
		TradeNo:       row.TradeNo,
		Status:        row.Status,
		Campaign:      row.Campaign,
		Settled:       row.SettledTime != nil,
		SettledTime:   settledTime,
		Remark:        row.Remark,
		CreateTime:    api.Time{Time: row.CreateTime},
		UpdateTime:    api.Time{Time: row.UpdateTime},
	}
}

func validRevenueSource(source string) bool {
	switch source {
	case "topup", "subscription", "redemption", "manual":
		return true
	default:
		return false
	}
}

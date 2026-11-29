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

const (
	SettlementPrepaid = "PREPAID"
	SettlementCredit  = "CREDIT"
)

type CreateDTO struct {
	Platform        string           `json:"platform"`
	AccountLabel    string           `json:"accountLabel"`
	Amount          *decimal.Decimal `json:"amount"`
	CreditAmount    *decimal.Decimal `json:"creditAmount"`
	CreditCurrency  string           `json:"creditCurrency"`
	PaidTime        *api.Time        `json:"paidTime"`
	PaymentChannel  string           `json:"paymentChannel"`
	TransactionNo   string           `json:"transactionNo"`
	Status          string           `json:"status"`
	SettlementType  string           `json:"settlementType"`
	SettlementMonth string           `json:"settlementMonth"`
	Remark          string           `json:"remark"`
}

type UpdateDTO = CreateDTO

type SettleDTO struct {
	IDs             []api.ID         `json:"ids"`
	TotalPaidAmount *decimal.Decimal `json:"totalPaidAmount"`
	SettledTime     *api.Time        `json:"settledTime"`
	PaymentChannel  string           `json:"paymentChannel"`
	TransactionNo   string           `json:"transactionNo"`
	Remark          string           `json:"remark"`
}

type QueryDTO struct {
	Keyword         string    `json:"keyword"`
	Status          string    `json:"status"`
	Platform        string    `json:"platform"`
	SettlementType  string    `json:"settlementType"`
	SettlementMonth string    `json:"settlementMonth"`
	FromDate        *api.Date `json:"fromDate"`
	ToDate          *api.Date `json:"toDate"`
}

type VO struct {
	ID              api.ID       `json:"id"`
	Platform        string       `json:"platform"`
	AccountLabel    *string      `json:"accountLabel"`
	Amount          api.Decimal  `json:"amount"`
	CreditAmount    *api.Decimal `json:"creditAmount"`
	CreditCurrency  string       `json:"creditCurrency"`
	UnitCost        *api.Decimal `json:"unitCost"`
	PaidTime        api.Time     `json:"paidTime"`
	PaymentChannel  *string      `json:"paymentChannel"`
	TransactionNo   *string      `json:"transactionNo"`
	Status          string       `json:"status"`
	SettlementType  string       `json:"settlementType"`
	SettlementMonth *string      `json:"settlementMonth"`
	SettledTime     *api.Time    `json:"settledTime"`
	Remark          *string      `json:"remark"`
	CreateTime      api.Time     `json:"createTime"`
	UpdateTime      api.Time     `json:"updateTime"`
}

type PlatformPendingVO struct {
	Platform     string      `json:"platform"`
	Amount       api.Decimal `json:"amount"`
	CreditAmount api.Decimal `json:"creditAmount"`
	Count        int64       `json:"count"`
}

type StatsVO struct {
	TotalAmount             api.Decimal         `json:"totalAmount"`
	MonthAmount             api.Decimal         `json:"monthAmount"`
	PendingAmount           api.Decimal         `json:"pendingAmount"`
	PendingCount            int64               `json:"pendingCount"`
	CreditPendingAmount     api.Decimal         `json:"creditPendingAmount"`
	CreditPendingCount      int64               `json:"creditPendingCount"`
	CreditPendingByPlatform []PlatformPendingVO `json:"creditPendingByPlatform"`
	TotalCount              int64               `json:"totalCount"`
	LastPaidTime            *api.Time           `json:"lastPaidTime"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Page(ctx context.Context, page api.PageQuery, query QueryDTO) (api.PageResult[VO], error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return api.PageResult[VO]{}, appErrors.New(appErrors.RelayRechargeDateInvalid)
	}
	q := s.db.WithContext(ctx).Model(&model.RelayRecharge{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(platform LIKE ? OR account_label LIKE ? OR transaction_no LIKE ? OR remark LIKE ?)",
			like, like, like, like)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		status = strings.ToUpper(status)
		if !validStatus(status) {
			return api.PageResult[VO]{}, appErrors.New(appErrors.RelayRechargeStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if platform := strings.TrimSpace(query.Platform); platform != "" {
		q = q.Where("platform = ?", platform)
	}
	if st := strings.ToUpper(strings.TrimSpace(query.SettlementType)); st != "" {
		if !validSettlementType(st) {
			return api.PageResult[VO]{}, appErrors.NewMsg(appErrors.ParamError, "结算方式不合法")
		}
		q = q.Where("settlement_type = ?", st)
	}
	if sm := strings.TrimSpace(query.SettlementMonth); sm != "" {
		q = q.Where("settlement_month = ?", sm)
	}
	if query.FromDate != nil {
		q = q.Where("paid_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("paid_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[VO]{}, err
	}
	var rows []model.RelayRecharge
	if err := q.Order("paid_time DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[VO]{}, err
	}
	out := make([]VO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVO(row))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *Service) Stats(ctx context.Context) (StatsVO, error) {
	var rows []model.RelayRecharge
	if err := s.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return StatsVO{}, err
	}
	totalAmount := decimal.Zero
	monthAmount := decimal.Zero
	pendingAmount := decimal.Zero
	creditPendingAmount := decimal.Zero
	var pendingCount int64
	var creditPendingCount int64
	var lastPaidTime *time.Time
	now := time.Now()
	currentYear, currentMonth, _ := now.Date()

	type platAgg struct {
		amount       decimal.Decimal
		creditAmount decimal.Decimal
		count        int64
	}
	byPlatform := map[string]*platAgg{}

	for _, row := range rows {
		if row.Status == "PENDING" {
			pendingAmount = pendingAmount.Add(row.Amount)
			pendingCount++
			if normalizeSettlement(row.SettlementType) == SettlementCredit {
				creditPendingAmount = creditPendingAmount.Add(row.Amount)
				creditPendingCount++
			}
			agg, ok := byPlatform[row.Platform]
			if !ok {
				agg = &platAgg{}
				byPlatform[row.Platform] = agg
			}
			agg.amount = agg.amount.Add(row.Amount)
			if row.CreditAmount.Valid {
				agg.creditAmount = agg.creditAmount.Add(row.CreditAmount.Decimal)
			}
			agg.count++
			continue
		}
		if row.Status != "PAID" {
			continue
		}
		totalAmount = totalAmount.Add(row.Amount)
		effectiveTime := row.PaidTime
		if row.SettledTime != nil {
			effectiveTime = *row.SettledTime
		}
		year, month, _ := effectiveTime.Date()
		if year == currentYear && month == currentMonth {
			monthAmount = monthAmount.Add(row.Amount)
		}
		if lastPaidTime == nil || effectiveTime.After(*lastPaidTime) {
			value := effectiveTime
			lastPaidTime = &value
		}
	}

	platformPending := make([]PlatformPendingVO, 0, len(byPlatform))
	for plat, agg := range byPlatform {
		platformPending = append(platformPending, PlatformPendingVO{
			Platform:     plat,
			Amount:       api.Dec(agg.amount.Round(2)),
			CreditAmount: api.Dec(agg.creditAmount.Round(2)),
			Count:        agg.count,
		})
	}
	sort.Slice(platformPending, func(i, j int) bool {
		if !platformPending[i].Amount.Decimal.Equal(platformPending[j].Amount.Decimal) {
			return platformPending[i].Amount.Decimal.GreaterThan(platformPending[j].Amount.Decimal)
		}
		return platformPending[i].Platform < platformPending[j].Platform
	})

	return StatsVO{
		TotalAmount:             api.Dec(totalAmount.Round(2)),
		MonthAmount:             api.Dec(monthAmount.Round(2)),
		PendingAmount:           api.Dec(pendingAmount.Round(2)),
		PendingCount:            pendingCount,
		CreditPendingAmount:     api.Dec(creditPendingAmount.Round(2)),
		CreditPendingCount:      creditPendingCount,
		CreditPendingByPlatform: platformPending,
		TotalCount:              int64(len(rows)),
		LastPaidTime:            timePtr(lastPaidTime),
	}, nil
}

func (s *Service) Platforms(ctx context.Context) ([]string, error) {
	var rows []model.RelayRecharge
	if err := s.db.WithContext(ctx).Select("platform").Find(&rows).Error; err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	values := make([]string, 0)
	for _, row := range rows {
		value := strings.TrimSpace(row.Platform)
		if value != "" && !seen[value] {
			seen[value] = true
			values = append(values, value)
		}
	}
	sort.Strings(values)
	if len(values) > 100 {
		values = values[:100]
	}
	return values, nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO) (int64, error) {
	item, err := buildItem(dto)
	if err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *Service) Update(ctx context.Context, id int64, dto UpdateDTO) error {
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	item, err := buildItem(dto)
	if err != nil {
		return err
	}
	settledTime := existing.SettledTime
	if item.Status == "PAID" && existing.Status != "PAID" {
		now := time.Now()
		settledTime = &now
	} else if item.Status != "PAID" {
		settledTime = nil
	}
	result := s.db.WithContext(ctx).Model(&model.RelayRecharge{}).Where("id = ?", id).Updates(map[string]any{
		"platform":         item.Platform,
		"account_label":    item.AccountLabel,
		"amount":           item.Amount,
		"credit_amount":    item.CreditAmount,
		"credit_currency":  item.CreditCurrency,
		"paid_time":        item.PaidTime,
		"payment_channel":  item.PaymentChannel,
		"transaction_no":   item.TransactionNo,
		"status":           item.Status,
		"settlement_type":  item.SettlementType,
		"settlement_month": item.SettlementMonth,
		"settled_time":     settledTime,
		"remark":           item.Remark,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.RelayRechargeNotFound)
	}
	return nil
}

func (s *Service) Settle(ctx context.Context, dto SettleDTO) (int64, error) {
	if len(dto.IDs) == 0 {
		return 0, appErrors.NewMsg(appErrors.ParamError, "请选择需要结算的记录")
	}
	ids := make([]int64, 0, len(dto.IDs))
	seen := map[int64]struct{}{}
	for _, rawID := range dto.IDs {
		v := int64(rawID)
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		ids = append(ids, v)
	}
	if len(ids) == 0 {
		return 0, appErrors.NewMsg(appErrors.ParamError, "请选择需要结算的记录")
	}

	var rows []model.RelayRecharge
	if err := s.db.WithContext(ctx).
		Where("id IN ? AND status = ?", ids, "PENDING").
		Order("paid_time ASC, id ASC").
		Find(&rows).Error; err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, appErrors.NewMsg(appErrors.ParamError, "所选记录中没有待结算（PENDING）的记录")
	}

	settledAt := time.Now()
	if dto.SettledTime != nil && !dto.SettledTime.IsZero() {
		settledAt = dto.SettledTime.Time
	}

	var allocated []decimal.Decimal
	if dto.TotalPaidAmount != nil {
		if dto.TotalPaidAmount.IsNegative() {
			return 0, appErrors.NewMsg(appErrors.ParamError, "实付总额不能为负数")
		}
		allocated = allocateSettlementAmounts(rows, *dto.TotalPaidAmount)
	}

	channel := trimToNull(dto.PaymentChannel)
	txNo := trimToNull(dto.TransactionNo)
	extraRemark := strings.TrimSpace(dto.Remark)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, row := range rows {
			updates := map[string]any{
				"status":       "PAID",
				"settled_time": settledAt,
			}
			if allocated != nil {
				updates["amount"] = allocated[i]
			}
			if channel != nil {
				updates["payment_channel"] = *channel
			}
			if txNo != nil {
				updates["transaction_no"] = *txNo
			}
			if extraRemark != "" {
				if row.Remark != nil && strings.TrimSpace(*row.Remark) != "" {
					updates["remark"] = strings.TrimSpace(*row.Remark) + "；" + extraRemark
				} else {
					updates["remark"] = extraRemark
				}
			}
			if err := tx.WithContext(ctx).Model(&model.RelayRecharge{}).
				Where("id = ?", row.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return int64(len(rows)), nil
}

// allocateSettlementAmounts 将最终实付总额分摊到多笔挂账记录上：
// 1. 优先按各笔原 Amount 占比分摊；
// 2. 若原 Amount 全为 0，则按 CreditAmount 占比分摊；
// 3. 若仍全为 0，则均分；尾差统一落到最后一笔。
func allocateSettlementAmounts(rows []model.RelayRecharge, total decimal.Decimal) []decimal.Decimal {
	n := len(rows)
	out := make([]decimal.Decimal, n)
	if n == 0 {
		return out
	}
	totalRounded := total.Round(2)
	weights := make([]decimal.Decimal, n)
	weightSum := decimal.Zero
	for i, r := range rows {
		if r.Amount.GreaterThan(decimal.Zero) {
			weights[i] = r.Amount
			weightSum = weightSum.Add(r.Amount)
		}
	}
	if weightSum.IsZero() {
		for i, r := range rows {
			if r.CreditAmount.Valid && r.CreditAmount.Decimal.GreaterThan(decimal.Zero) {
				weights[i] = r.CreditAmount.Decimal
				weightSum = weightSum.Add(r.CreditAmount.Decimal)
			}
		}
	}
	if weightSum.IsZero() {
		for i := range rows {
			weights[i] = decimal.NewFromInt(1)
		}
		weightSum = decimal.NewFromInt(int64(n))
	}

	assigned := decimal.Zero
	for i := 0; i < n-1; i++ {
		part := totalRounded.Mul(weights[i]).Div(weightSum).Round(2)
		out[i] = part
		assigned = assigned.Add(part)
	}
	out[n-1] = totalRounded.Sub(assigned).Round(2)
	return out
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireItem(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.RelayRecharge{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) requireItem(ctx context.Context, id int64) (model.RelayRecharge, error) {
	var rows []model.RelayRecharge
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.RelayRecharge{}, err
	}
	if len(rows) == 0 {
		return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeNotFound)
	}
	return rows[0], nil
}

func buildItem(dto CreateDTO) (model.RelayRecharge, error) {
	platform := strings.TrimSpace(dto.Platform)
	if platform == "" {
		return model.RelayRecharge{}, appErrors.NewMsg(appErrors.ParamError, "请选择或输入上游平台")
	}
	settlementType := normalizeSettlement(dto.SettlementType)
	if !validSettlementType(settlementType) {
		return model.RelayRecharge{}, appErrors.NewMsg(appErrors.ParamError, "结算方式不合法")
	}
	if dto.Amount == nil {
		return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeAmountInvalid)
	}
	if settlementType == SettlementCredit {
		if dto.Amount.IsNegative() {
			return model.RelayRecharge{}, appErrors.NewMsg(appErrors.RelayRechargeAmountInvalid, "垫资金额不能为负数")
		}
	} else if dto.Amount.LessThanOrEqual(decimal.Zero) {
		return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeAmountInvalid)
	}

	var credit decimal.NullDecimal
	if dto.CreditAmount != nil {
		if dto.CreditAmount.LessThanOrEqual(decimal.Zero) {
			return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeCreditInvalid)
		}
		credit = decimal.NullDecimal{Decimal: dto.CreditAmount.Round(2), Valid: true}
	}
	if dto.PaidTime == nil {
		return model.RelayRecharge{}, appErrors.NewMsg(appErrors.ParamError, "请选择充值时间")
	}
	status := strings.ToUpper(strings.TrimSpace(dto.Status))
	if status == "" {
		if settlementType == SettlementCredit {
			status = "PENDING"
		} else {
			status = "PAID"
		}
	}
	if !validStatus(status) {
		return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeStatusInvalid)
	}
	var settlementMonth *string
	if sm := strings.TrimSpace(dto.SettlementMonth); sm != "" {
		settlementMonth = &sm
	} else if settlementType == SettlementCredit {
		m := dto.PaidTime.Time.Format("2006-01")
		settlementMonth = &m
	}
	var settledTime *time.Time
	if status == "PAID" && settlementType == SettlementCredit {
		now := time.Now()
		settledTime = &now
	}
	currency := strings.ToUpper(strings.TrimSpace(dto.CreditCurrency))
	if currency == "" {
		currency = "USD"
	}
	return model.RelayRecharge{
		Platform:        platform,
		AccountLabel:    trimToNull(dto.AccountLabel),
		Amount:          dto.Amount.Round(2),
		CreditAmount:    credit,
		CreditCurrency:  currency,
		PaidTime:        dto.PaidTime.Time,
		PaymentChannel:  trimToNull(dto.PaymentChannel),
		TransactionNo:   trimToNull(dto.TransactionNo),
		Status:          status,
		SettlementType:  settlementType,
		SettlementMonth: settlementMonth,
		SettledTime:     settledTime,
		Remark:          trimToNull(dto.Remark),
	}, nil
}

func toVO(row model.RelayRecharge) VO {
	var credit *api.Decimal
	if row.CreditAmount.Valid {
		credit = api.DecPtr(&row.CreditAmount.Decimal)
	}
	var unitCost *api.Decimal
	if row.CreditAmount.Valid && row.CreditAmount.Decimal.GreaterThan(decimal.Zero) && row.Amount.GreaterThan(decimal.Zero) {
		value := row.Amount.Div(row.CreditAmount.Decimal).Round(4)
		unitCost = api.DecPtr(&value)
	}
	return VO{
		ID:              api.ID(row.ID),
		Platform:        row.Platform,
		AccountLabel:    row.AccountLabel,
		Amount:          api.Dec(row.Amount),
		CreditAmount:    credit,
		CreditCurrency:  row.CreditCurrency,
		UnitCost:        unitCost,
		PaidTime:        api.Time{Time: row.PaidTime},
		PaymentChannel:  row.PaymentChannel,
		TransactionNo:   row.TransactionNo,
		Status:          row.Status,
		SettlementType:  normalizeSettlement(row.SettlementType),
		SettlementMonth: row.SettlementMonth,
		SettledTime:     timePtr(row.SettledTime),
		Remark:          row.Remark,
		CreateTime:      api.Time{Time: row.CreateTime},
		UpdateTime:      api.Time{Time: row.UpdateTime},
	}
}

func normalizeSettlement(s string) string {
	v := strings.ToUpper(strings.TrimSpace(s))
	if v == "" {
		return SettlementPrepaid
	}
	return v
}

func validSettlementType(s string) bool {
	return s == SettlementPrepaid || s == SettlementCredit
}

func validStatus(status string) bool {
	return status == "PAID" || status == "PENDING" || status == "REFUNDED"
}

func trimToNull(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

func timePtr(value *time.Time) *api.Time {
	if value == nil {
		return nil
	}
	t := api.Time{Time: *value}
	return &t
}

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

type CreateDTO struct {
	Platform       string           `json:"platform"`
	AccountLabel   string           `json:"accountLabel"`
	Amount         *decimal.Decimal `json:"amount"`
	CreditAmount   *decimal.Decimal `json:"creditAmount"`
	CreditCurrency string           `json:"creditCurrency"`
	PaidTime       *api.Time        `json:"paidTime"`
	PaymentChannel string           `json:"paymentChannel"`
	TransactionNo  string           `json:"transactionNo"`
	Status         string           `json:"status"`
	Remark         string           `json:"remark"`
}

type UpdateDTO = CreateDTO

type QueryDTO struct {
	Keyword  string    `json:"keyword"`
	Status   string    `json:"status"`
	Platform string    `json:"platform"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type VO struct {
	ID             api.ID       `json:"id"`
	Platform       string       `json:"platform"`
	AccountLabel   *string      `json:"accountLabel"`
	Amount         api.Decimal  `json:"amount"`
	CreditAmount   *api.Decimal `json:"creditAmount"`
	CreditCurrency string       `json:"creditCurrency"`
	UnitCost       *api.Decimal `json:"unitCost"`
	PaidTime       api.Time     `json:"paidTime"`
	PaymentChannel *string      `json:"paymentChannel"`
	TransactionNo  *string      `json:"transactionNo"`
	Status         string       `json:"status"`
	Remark         *string      `json:"remark"`
	CreateTime     api.Time     `json:"createTime"`
	UpdateTime     api.Time     `json:"updateTime"`
}

type StatsVO struct {
	TotalAmount   api.Decimal `json:"totalAmount"`
	MonthAmount   api.Decimal `json:"monthAmount"`
	PendingAmount api.Decimal `json:"pendingAmount"`
	PendingCount  int64       `json:"pendingCount"`
	TotalCount    int64       `json:"totalCount"`
	LastPaidTime  *api.Time   `json:"lastPaidTime"`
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
	var pendingCount int64
	var lastPaidTime *time.Time
	now := time.Now()
	currentYear, currentMonth, _ := now.Date()
	for _, row := range rows {
		if row.Status == "PENDING" {
			pendingAmount = pendingAmount.Add(row.Amount)
			pendingCount++
			continue
		}
		if row.Status != "PAID" {
			continue
		}
		totalAmount = totalAmount.Add(row.Amount)
		year, month, _ := row.PaidTime.Date()
		if year == currentYear && month == currentMonth {
			monthAmount = monthAmount.Add(row.Amount)
		}
		if lastPaidTime == nil || row.PaidTime.After(*lastPaidTime) {
			value := row.PaidTime
			lastPaidTime = &value
		}
	}
	return StatsVO{
		TotalAmount: api.Dec(totalAmount.Round(2)), MonthAmount: api.Dec(monthAmount.Round(2)),
		PendingAmount: api.Dec(pendingAmount.Round(2)), PendingCount: pendingCount,
		TotalCount: int64(len(rows)), LastPaidTime: timePtr(lastPaidTime),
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
	if _, err := s.requireItem(ctx, id); err != nil {
		return err
	}
	item, err := buildItem(dto)
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.RelayRecharge{}).Where("id = ?", id).Updates(map[string]any{
		"platform": item.Platform, "account_label": item.AccountLabel, "amount": item.Amount,
		"credit_amount": item.CreditAmount, "credit_currency": item.CreditCurrency,
		"paid_time": item.PaidTime, "payment_channel": item.PaymentChannel,
		"transaction_no": item.TransactionNo, "status": item.Status, "remark": item.Remark,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.RelayRechargeNotFound)
	}
	return nil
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
	if dto.Amount == nil || dto.Amount.LessThanOrEqual(decimal.Zero) {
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
		status = "PAID"
	}
	if !validStatus(status) {
		return model.RelayRecharge{}, appErrors.New(appErrors.RelayRechargeStatusInvalid)
	}
	currency := strings.ToUpper(strings.TrimSpace(dto.CreditCurrency))
	if currency == "" {
		currency = "USD"
	}
	return model.RelayRecharge{
		Platform: platform, AccountLabel: trimToNull(dto.AccountLabel),
		Amount: dto.Amount.Round(2), CreditAmount: credit, CreditCurrency: currency,
		PaidTime: dto.PaidTime.Time, PaymentChannel: trimToNull(dto.PaymentChannel),
		TransactionNo: trimToNull(dto.TransactionNo), Status: status, Remark: trimToNull(dto.Remark),
	}, nil
}

func toVO(row model.RelayRecharge) VO {
	var credit *api.Decimal
	if row.CreditAmount.Valid {
		credit = api.DecPtr(&row.CreditAmount.Decimal)
	}
	var unitCost *api.Decimal
	if row.CreditAmount.Valid && row.CreditAmount.Decimal.GreaterThan(decimal.Zero) {
		value := row.Amount.Div(row.CreditAmount.Decimal).Round(4)
		unitCost = api.DecPtr(&value)
	}
	return VO{
		ID: api.ID(row.ID), Platform: row.Platform, AccountLabel: row.AccountLabel,
		Amount: api.Dec(row.Amount), CreditAmount: credit, CreditCurrency: row.CreditCurrency,
		UnitCost: unitCost, PaidTime: api.Time{Time: row.PaidTime},
		PaymentChannel: row.PaymentChannel, TransactionNo: row.TransactionNo, Status: row.Status,
		Remark: row.Remark, CreateTime: api.Time{Time: row.CreateTime}, UpdateTime: api.Time{Time: row.UpdateTime},
	}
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

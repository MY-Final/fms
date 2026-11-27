package subscription

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type PaymentService struct {
	db    *gorm.DB
	items *ItemService
}

func NewPaymentService(db *gorm.DB, items *ItemService) *PaymentService {
	return &PaymentService{db: db, items: items}
}

func (s *PaymentService) Page(ctx context.Context, page api.PageQuery, query PaymentQueryDTO,
	session *cauth.Session) (api.PageResult[PaymentVO], error) {
	q := s.db.WithContext(ctx).Model(&model.SubscriptionPayment{})
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(remark LIKE ? OR transaction_no LIKE ?)", like, like)
	}
	if query.SubscriptionID != nil && *query.SubscriptionID > 0 {
		q = q.Where("subscription_id = ?", int64(*query.SubscriptionID))
	}
	if query.FromDate != nil {
		q = q.Where("paid_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("paid_date <= ?", query.ToDate.Time)
	}
	if s.items.selfOnly(ctx, session) {
		q = q.Where("create_by = ?", session.UserID)
	}
	q = applyPaymentSort(q, query.SortBy, query.SortOrder)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[PaymentVO]{}, err
	}
	var rows []model.SubscriptionPayment
	if err := q.Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[PaymentVO]{}, err
	}
	items, err := s.itemMap(ctx, rows)
	if err != nil {
		return api.PageResult[PaymentVO]{}, err
	}
	out := make([]PaymentVO, 0, len(rows))
	for _, row := range rows {
		var item *model.SubscriptionItem
		if value, ok := items[row.SubscriptionID]; ok {
			item = &value
		}
		out = append(out, paymentVO(row, item))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *PaymentService) Create(ctx context.Context, dto PaymentCreateDTO, session *cauth.Session) (int64, error) {
	if dto.SubscriptionID == nil {
		return 0, appErrors.NewMsg(appErrors.ParamError, "订阅不能为空")
	}
	item, err := s.items.requireItem(ctx, int64(*dto.SubscriptionID), session)
	if err != nil {
		return 0, err
	}
	amount := scaleMoney(decimalOr(dto.Amount, decimal.Zero))
	if amount.IsNegative() {
		return 0, appErrors.New(appErrors.SubscriptionPaymentAmountInvalid)
	}
	rate := item.ExchangeRate
	if dto.ExchangeRate != nil {
		rate, err = normalizeRate(dto.ExchangeRate)
		if err != nil {
			return 0, err
		}
	}
	fee := item.Fee
	if dto.Fee != nil {
		fee, err = normalizeFee(dto.Fee)
		if err != nil {
			return 0, err
		}
	}
	periodStart := timePtr(dto.PeriodStart)
	periodEnd := timePtr(dto.PeriodEnd)
	if periodStart != nil && periodEnd != nil && periodEnd.Before(*periodStart) {
		return 0, appErrors.New(appErrors.SubscriptionDateInvalid)
	}
	paidDate := timeValue(dto.PaidDate)
	payment := model.SubscriptionPayment{
		SubscriptionID: item.ID, Amount: amount, Currency: normalizeCurrency(dto.Currency),
		ExchangeRate: rate, Fee: fee, AmountCNY: totalCNY(amount, rate, fee), PaidDate: paidDate,
		PeriodStart: periodStart, PeriodEnd: periodEnd,
		PaymentChannel: trimToNull(dto.PaymentChannel), TransactionNo: trimToNull(dto.TransactionNo),
		Remark: trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&payment).Error; err != nil {
		return 0, err
	}
	return payment.ID, nil
}

func (s *PaymentService) Update(ctx context.Context, id int64, dto PaymentUpdateDTO, session *cauth.Session) error {
	existing, err := s.requirePayment(ctx, id, session)
	if err != nil {
		return err
	}
	amount := scaleMoney(decimalOr(dto.Amount, decimal.Zero))
	if amount.IsNegative() {
		return appErrors.New(appErrors.SubscriptionPaymentAmountInvalid)
	}
	rate := existing.ExchangeRate
	if dto.ExchangeRate != nil {
		rate, err = normalizeRate(dto.ExchangeRate)
		if err != nil {
			return err
		}
	}
	fee := existing.Fee
	if dto.Fee != nil {
		fee, err = normalizeFee(dto.Fee)
		if err != nil {
			return err
		}
	}
	periodStart := timePtr(dto.PeriodStart)
	periodEnd := timePtr(dto.PeriodEnd)
	if periodStart != nil && periodEnd != nil && periodEnd.Before(*periodStart) {
		return appErrors.New(appErrors.SubscriptionDateInvalid)
	}
	paidDate := timeValue(dto.PaidDate)
	result := s.db.WithContext(ctx).Model(&model.SubscriptionPayment{}).Where("id = ?", id).
		Updates(map[string]any{
			"amount": amount, "currency": normalizeCurrency(dto.Currency),
			"exchange_rate": rate, "fee": fee, "amount_cny": totalCNY(amount, rate, fee),
			"paid_date": paidDate, "period_start": periodStart, "period_end": periodEnd,
			"payment_channel": trimToNull(dto.PaymentChannel), "transaction_no": trimToNull(dto.TransactionNo),
			"remark": trimToNull(dto.Remark),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SubscriptionPaymentNotFound)
	}
	return nil
}

func (s *PaymentService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	existing, err := s.requirePayment(ctx, id, session)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SubscriptionPayment{}).Where("id = ?", existing.ID).
		Update("deleted", 1).Error
}

func (s *PaymentService) requirePayment(ctx context.Context, id int64, session *cauth.Session) (model.SubscriptionPayment, error) {
	q := s.db.WithContext(ctx).Where("id = ?", id)
	if s.items.selfOnly(ctx, session) {
		q = q.Where("create_by = ?", session.UserID)
	}
	var rows []model.SubscriptionPayment
	if err := q.Limit(1).Find(&rows).Error; err != nil {
		return model.SubscriptionPayment{}, err
	}
	if len(rows) == 0 {
		return model.SubscriptionPayment{}, appErrors.New(appErrors.SubscriptionPaymentNotFound)
	}
	return rows[0], nil
}

func (s *PaymentService) itemMap(ctx context.Context, payments []model.SubscriptionPayment) (map[int64]model.SubscriptionItem, error) {
	ids := make([]int64, 0)
	seen := map[int64]bool{}
	for _, payment := range payments {
		if payment.SubscriptionID > 0 && !seen[payment.SubscriptionID] {
			seen[payment.SubscriptionID] = true
			ids = append(ids, payment.SubscriptionID)
		}
	}
	out := map[int64]model.SubscriptionItem{}
	if len(ids) == 0 {
		return out, nil
	}
	var items []model.SubscriptionItem
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&items).Error; err != nil {
		return nil, err
	}
	for _, item := range items {
		out[item.ID] = item
	}
	return out, nil
}

func applyPaymentSort(q *gorm.DB, sortBy, sortOrder string) *gorm.DB {
	column := ""
	switch strings.TrimSpace(sortBy) {
	case "paidDate":
		column = "paid_date"
	case "amount":
		column = "amount"
	case "amountCny":
		column = "amount_cny"
	case "createTime":
		column = "create_time"
	}
	dir := "DESC"
	if strings.EqualFold(sortOrder, "asc") {
		dir = "ASC"
	}
	if column == "" {
		return q.Order("paid_date DESC").Order("id DESC")
	}
	return q.Order(column + " " + dir).Order("id DESC")
}

var _ = decimal.Zero

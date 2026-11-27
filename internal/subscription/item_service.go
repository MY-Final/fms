package subscription

import (
	"context"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/scope"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ItemService struct{ db *gorm.DB }

func NewItemService(db *gorm.DB) *ItemService { return &ItemService{db: db} }

func (s *ItemService) Page(ctx context.Context, page api.PageQuery, query ItemQueryDTO,
	session *cauth.Session) (api.PageResult[ItemVO], error) {
	q := s.scoped(ctx, session)
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where(`(name LIKE ? OR vendor LIKE ? OR plan LIKE ? OR account_label LIKE ?
			OR owner_name LIKE ? OR tags LIKE ?)`, like, like, like, like, like, like)
	}
	if strings.TrimSpace(query.Category) != "" {
		q = q.Where("category = ?", strings.TrimSpace(query.Category))
	}
	if validCycle(query.BillingCycle) {
		q = q.Where("billing_cycle = ?", query.BillingCycle)
	}
	if query.AutoRenew != nil {
		value := int8(0)
		if *query.AutoRenew {
			value = 1
		}
		q = q.Where("auto_renew = ?", value)
	}
	q = applyStatusFilter(q, query.Status)
	q = applyItemSort(q, query.SortBy, query.SortOrder)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[ItemVO]{}, err
	}
	var rows []model.SubscriptionItem
	if err := q.Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[ItemVO]{}, err
	}
	today := time.Now()
	out := make([]ItemVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, s.toVO(row, today))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *ItemService) Detail(ctx context.Context, id int64, session *cauth.Session) (ItemVO, error) {
	row, err := s.requireItem(ctx, id, session)
	if err != nil {
		return ItemVO{}, err
	}
	return s.toVO(row, time.Now()), nil
}

func (s *ItemService) Stats(ctx context.Context, session *cauth.Session) (StatsVO, error) {
	today := time.Now()
	var items []model.SubscriptionItem
	if err := s.scoped(ctx, session).Find(&items).Error; err != nil {
		return StatsVO{}, err
	}
	var activeCount, pausedCount, cancelledCount, expiringCount, upcomingCount int64
	monthly := decimal.Zero
	categoryCount := map[string]int64{}
	categoryCost := map[string]decimal.Decimal{}
	upcoming := make([]UpcomingRenewalVO, 0)
	for _, item := range items {
		effective := effectiveStatus(item.Status, item.EndDate, item.RemindDays, today)
		if item.Status == "PAUSED" {
			pausedCount++
		} else if item.Status == "CANCELLED" {
			cancelledCount++
		}
		if effective == "ACTIVE" || effective == "EXPIRING" {
			activeCount++
			itemMonthly := monthlyCostCNY(item.Price, item.ExchangeRate, item.Fee, item.BillingCycle)
			monthly = monthly.Add(itemMonthly)
			categoryCount[item.Category]++
			if existing, ok := categoryCost[item.Category]; ok {
				categoryCost[item.Category] = existing.Add(itemMonthly)
			} else {
				categoryCost[item.Category] = itemMonthly
			}
		}
		if effective == "EXPIRING" {
			expiringCount++
		}
		if item.Status == "ACTIVE" && item.EndDate != nil {
			end := dayStart(*item.EndDate)
			if !end.Before(dayStart(today)) && !end.After(dayStart(today.AddDate(0, 0, 30))) {
				upcomingCount++
				days := int64(end.Sub(dayStart(today)).Hours() / 24)
				upcoming = append(upcoming, UpcomingRenewalVO{
					ID: apiID(item.ID), Name: item.Name, Vendor: item.Vendor,
					EndDate: apiDate(*item.EndDate), DaysLeft: days, Price: api.Dec(item.Price),
					Currency: item.Currency, AutoRenew: item.AutoRenew == 1, RemindDays: item.RemindDays,
				})
			}
		}
	}
	sort.SliceStable(upcoming, func(i, j int) bool {
		return upcoming[i].EndDate.Time.Before(upcoming[j].EndDate.Time)
	})
	if len(upcoming) > 5 {
		upcoming = upcoming[:5]
	}
	categorySpend := make([]CategorySpendVO, 0, len(categoryCost))
	for category, cost := range categoryCost {
		categorySpend = append(categorySpend, CategorySpendVO{
			Category: category, Count: categoryCount[category], MonthlyCostCNY: api.Dec(cost.Round(2)),
		})
	}
	sort.SliceStable(categorySpend, func(i, j int) bool {
		return categorySpend[i].MonthlyCostCNY.Decimal.GreaterThan(categorySpend[j].MonthlyCostCNY.Decimal)
	})

	paymentQuery := s.db.WithContext(ctx).Model(&model.SubscriptionPayment{})
	if s.selfOnly(ctx, session) {
		paymentQuery = paymentQuery.Where("create_by = ?", session.UserID)
	}
	var payments []model.SubscriptionPayment
	if err := paymentQuery.Find(&payments).Error; err != nil {
		return StatsVO{}, err
	}
	thisYearPaid := decimal.Zero
	totalPaid := decimal.Zero
	for _, payment := range payments {
		totalPaid = totalPaid.Add(payment.AmountCNY)
		if payment.PaidDate.Year() == today.Year() {
			thisYearPaid = thisYearPaid.Add(payment.AmountCNY)
		}
	}
	monthly = monthly.Round(2)
	return StatsVO{
		TotalCount: int64(len(items)), ActiveCount: activeCount, PausedCount: pausedCount,
		CancelledCount: cancelledCount, ExpiringCount: expiringCount, UpcomingCount: upcomingCount,
		MonthlyCostCNY: api.Dec(monthly), YearlyCostCNY: api.Dec(yearlyCostCNY(monthly)),
		ThisYearPaidCNY: api.Dec(thisYearPaid.Round(2)), TotalPaidCNY: api.Dec(totalPaid.Round(2)),
		PaymentCount: int64(len(payments)), CategorySpend: categorySpend, Upcoming: upcoming,
	}, nil
}

func (s *ItemService) Create(ctx context.Context, dto ItemCreateDTO, session *cauth.Session) (int64, error) {
	cycle, err := normalizeCycle(dto.BillingCycle)
	if err != nil {
		return 0, err
	}
	rate, err := normalizeRate(dto.ExchangeRate)
	if err != nil {
		return 0, err
	}
	fee, err := normalizeFee(dto.Fee)
	if err != nil {
		return 0, err
	}
	start := timeValue(dto.StartDate)
	end, err := resolveEndDate(cycle, start, timePtr(dto.EndDate))
	if err != nil {
		return 0, err
	}
	status, err := normalizeStatus(dto.Status, "ACTIVE")
	if err != nil {
		return 0, err
	}
	item := model.SubscriptionItem{
		Name: strings.TrimSpace(dto.Name), Vendor: strings.TrimSpace(dto.Vendor),
		Category: normalizeCategory(dto.Category), Plan: trimToNull(dto.Plan),
		AccountLabel: trimToNull(dto.AccountLabel), OwnerName: trimToNull(dto.OwnerName),
		BillingCycle: cycle, Price: scaleMoney(decimalOr(dto.Price, decimal.Zero)),
		Currency: normalizeCurrency(dto.Currency), ExchangeRate: rate, Fee: fee,
		StartDate: start, EndDate: end, AutoRenew: resolveAutoRenew(dto.AutoRenew, cycle, status),
		Status: status, PaymentChannel: trimToNull(dto.PaymentChannel),
		RemindDays: resolveRemindDays(dto.RemindDays), Seats: resolveSeats(dto.Seats),
		Website: trimToNull(dto.Website), Tags: trimToNull(dto.Tags), Remark: trimToNull(dto.Remark),
		Version: 0,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		recordPayment := dto.RecordPayment == nil || *dto.RecordPayment
		if recordPayment && (item.Price.GreaterThan(decimal.Zero) || item.Fee.GreaterThan(decimal.Zero)) {
			return s.insertPaymentTx(ctx, tx, item, item.Price, item.Currency, item.ExchangeRate, item.Fee,
				item.StartDate, &item.StartDate, item.EndDate, item.PaymentChannel, nil, strPtr("首次订阅费用"))
		}
		return nil
	}); err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *ItemService) Update(ctx context.Context, id int64, dto ItemUpdateDTO, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	status, err := normalizeStatus(dto.Status, existing.Status)
	if err != nil {
		return err
	}
	cycle, err := normalizeCycle(dto.BillingCycle)
	if err != nil {
		return err
	}
	start := timeValue(dto.StartDate)
	end, err := resolveEndDate(cycle, start, timePtr(dto.EndDate))
	if err != nil {
		return err
	}
	rate, err := normalizeRate(dto.ExchangeRate)
	if err != nil {
		return err
	}
	fee, err := normalizeFee(dto.Fee)
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.SubscriptionItem{}).
		Where("id = ? AND version = ?", id, existing.Version).
		Updates(map[string]any{
			"name": strings.TrimSpace(dto.Name), "vendor": strings.TrimSpace(dto.Vendor),
			"category": normalizeCategory(dto.Category), "plan": trimToNull(dto.Plan),
			"account_label": trimToNull(dto.AccountLabel), "owner_name": trimToNull(dto.OwnerName),
			"billing_cycle": cycle, "price": scaleMoney(decimalOr(dto.Price, decimal.Zero)),
			"currency": normalizeCurrency(dto.Currency), "exchange_rate": rate, "fee": fee,
			"start_date": start, "end_date": end,
			"auto_renew": resolveAutoRenew(dto.AutoRenew, cycle, status), "status": status,
			"payment_channel": trimToNull(dto.PaymentChannel), "remind_days": resolveRemindDays(dto.RemindDays),
			"seats": resolveSeats(dto.Seats), "website": trimToNull(dto.Website),
			"tags": trimToNull(dto.Tags), "remark": trimToNull(dto.Remark),
			"version": gorm.Expr("version + 1"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SubscriptionConflict)
	}
	return nil
}

func (s *ItemService) UpdateStatus(ctx context.Context, id int64, status string, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	normalized, err := normalizeStatus(status, "")
	if err != nil {
		return err
	}
	updates := map[string]any{"status": normalized, "version": gorm.Expr("version + 1")}
	if normalized == "CANCELLED" {
		updates["auto_renew"] = 0
	}
	result := s.db.WithContext(ctx).Model(&model.SubscriptionItem{}).
		Where("id = ? AND version = ?", id, existing.Version).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SubscriptionConflict)
	}
	return nil
}

func (s *ItemService) Renew(ctx context.Context, id int64, dto RenewDTO, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	if !renewable(existing.BillingCycle) {
		return appErrors.New(appErrors.SubscriptionLifetimeRenew)
	}
	today := time.Now()
	periodStart := today
	if existing.EndDate != nil && !existing.EndDate.Before(dayStart(today)) {
		periodStart = *existing.EndDate
	}
	periodEnd := nextRenewal(existing.BillingCycle, periodStart)
	amount := existing.Price
	if dto.Amount != nil {
		amount = scaleMoney(*dto.Amount)
	}
	currency := existing.Currency
	if strings.TrimSpace(dto.Currency) != "" {
		currency = normalizeCurrency(dto.Currency)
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
	paidDate := today
	if dto.PaidDate != nil {
		paidDate = dto.PaidDate.Time
	}
	channel := existing.PaymentChannel
	if strings.TrimSpace(dto.PaymentChannel) != "" {
		channel = trimToNull(dto.PaymentChannel)
	}
	remark := trimToNull(dto.Remark)
	if remark == nil {
		remark = strPtr("续费")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.SubscriptionItem{}).
			Where("id = ? AND version = ?", id, existing.Version).
			Updates(map[string]any{
				"price": amount, "currency": currency, "exchange_rate": rate, "fee": fee,
				"end_date": periodEnd, "status": "ACTIVE", "version": gorm.Expr("version + 1"),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return appErrors.New(appErrors.SubscriptionConflict)
		}
		return s.insertPaymentTx(ctx, tx, existing, amount, currency, rate, fee, paidDate,
			&periodStart, periodEnd, channel, nil, remark)
	})
}

func (s *ItemService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.SubscriptionItem{}).Where("id = ?", existing.ID).
			Update("deleted", 1).Error; err != nil {
			return err
		}
		return tx.Model(&model.SubscriptionPayment{}).
			Where("subscription_id = ?", existing.ID).Update("deleted", 1).Error
	})
}

func (s *ItemService) Payments(ctx context.Context, id int64, session *cauth.Session) ([]PaymentVO, error) {
	item, err := s.requireItem(ctx, id, session)
	if err != nil {
		return nil, err
	}
	var rows []model.SubscriptionPayment
	if err := s.db.WithContext(ctx).Where("subscription_id = ?", id).
		Order("paid_date DESC").Order("id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]PaymentVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, paymentVO(row, &item))
	}
	return out, nil
}

func (s *ItemService) scoped(ctx context.Context, session *cauth.Session) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.SubscriptionItem{})
	if s.selfOnly(ctx, session) {
		q = q.Where("create_by = ?", session.UserID)
	}
	return q
}

func (s *ItemService) selfOnly(ctx context.Context, session *cauth.Session) bool {
	if session == nil || session.TenantID == nil {
		return false
	}
	return scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin)
}

func (s *ItemService) requireItem(ctx context.Context, id int64, session *cauth.Session) (model.SubscriptionItem, error) {
	var rows []model.SubscriptionItem
	if err := s.scoped(ctx, session).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.SubscriptionItem{}, err
	}
	if len(rows) == 0 {
		return model.SubscriptionItem{}, appErrors.New(appErrors.SubscriptionNotFound)
	}
	return rows[0], nil
}

func (s *ItemService) insertPayment(ctx context.Context, item model.SubscriptionItem, amount decimal.Decimal,
	currency string, rate, fee decimal.Decimal, paidDate time.Time, periodStart *time.Time,
	periodEnd *time.Time, channel *string, transactionNo *string, remark *string) error {
	return s.insertPaymentTx(ctx, s.db.WithContext(ctx), item, amount, currency, rate, fee, paidDate,
		periodStart, periodEnd, channel, transactionNo, remark)
}

func (s *ItemService) insertPaymentTx(ctx context.Context, tx *gorm.DB, item model.SubscriptionItem,
	amount decimal.Decimal, currency string, rate, fee decimal.Decimal, paidDate time.Time,
	periodStart *time.Time, periodEnd *time.Time, channel *string, transactionNo *string, remark *string) error {
	payment := model.SubscriptionPayment{
		SubscriptionID: item.ID, Amount: scaleMoney(amount), Currency: currency,
		ExchangeRate: rate, Fee: fee, AmountCNY: totalCNY(amount, rate, fee),
		PaidDate: paidDate, PeriodStart: periodStart, PeriodEnd: periodEnd,
		PaymentChannel: channel, TransactionNo: transactionNo, Remark: remark,
	}
	return tx.WithContext(ctx).Create(&payment).Error
}

func (s *ItemService) toVO(item model.SubscriptionItem, today time.Time) ItemVO {
	monthly := monthlyCostCNY(item.Price, item.ExchangeRate, item.Fee, item.BillingCycle)
	return ItemVO{
		ID: apiID(item.ID), Name: item.Name, Vendor: item.Vendor, Category: item.Category,
		Plan: item.Plan, AccountLabel: item.AccountLabel, OwnerName: item.OwnerName,
		BillingCycle: item.BillingCycle, Price: api.Dec(item.Price), Currency: item.Currency,
		ExchangeRate: api.Dec(item.ExchangeRate), Fee: api.Dec(item.Fee), MonthlyCostCNY: api.Dec(monthly),
		YearlyCostCNY: api.Dec(yearlyCostCNY(monthly)), StartDate: apiDate(item.StartDate),
		EndDate: apiDatePtr(item.EndDate), DaysLeft: daysLeft(item.EndDate, today),
		AutoRenew: item.AutoRenew == 1, Status: item.Status,
		EffectiveStatus: effectiveStatus(item.Status, item.EndDate, item.RemindDays, today),
		PaymentChannel:  item.PaymentChannel, RemindDays: item.RemindDays, Seats: item.Seats,
		Website: item.Website, Tags: item.Tags, Remark: item.Remark,
		CreateTime: apiTime(item.CreateTime), UpdateTime: apiTime(item.UpdateTime),
	}
}

func paymentVO(payment model.SubscriptionPayment, item *model.SubscriptionItem) PaymentVO {
	vo := PaymentVO{
		ID: apiID(payment.ID), SubscriptionID: apiID(payment.SubscriptionID), Amount: api.Dec(payment.Amount),
		Currency: payment.Currency, ExchangeRate: api.Dec(payment.ExchangeRate), Fee: api.Dec(payment.Fee),
		AmountCNY: api.Dec(payment.AmountCNY), PaidDate: apiDate(payment.PaidDate),
		PeriodStart: apiDatePtr(payment.PeriodStart), PeriodEnd: apiDatePtr(payment.PeriodEnd),
		PaymentChannel: payment.PaymentChannel, TransactionNo: payment.TransactionNo,
		Remark: payment.Remark, CreateTime: apiTime(payment.CreateTime),
	}
	if item != nil {
		vo.SubscriptionName = &item.Name
		vo.SubscriptionVendor = &item.Vendor
	}
	return vo
}

func applyStatusFilter(q *gorm.DB, status string) *gorm.DB {
	switch strings.TrimSpace(status) {
	case "ACTIVE":
		return q.Where("status = ?", "ACTIVE").Where(
			"end_date IS NULL OR end_date > DATE_ADD(CURDATE(), INTERVAL remind_days DAY)")
	case "EXPIRING":
		return q.Where("status = ?", "ACTIVE").Where("end_date IS NOT NULL").
			Where("end_date >= CURDATE()").Where("end_date <= DATE_ADD(CURDATE(), INTERVAL remind_days DAY)")
	case "EXPIRED":
		return q.Where("status = ?", "ACTIVE").Where("end_date IS NOT NULL").Where("end_date < CURDATE()")
	case "PAUSED":
		return q.Where("status = ?", "PAUSED")
	case "CANCELLED":
		return q.Where("status = ?", "CANCELLED")
	default:
		return q
	}
}

func applyItemSort(q *gorm.DB, sortBy, sortOrder string) *gorm.DB {
	column := ""
	switch strings.TrimSpace(sortBy) {
	case "name":
		column = "name"
	case "price":
		column = "price"
	case "endDate":
		column = "end_date"
	case "startDate":
		column = "start_date"
	case "updateTime":
		column = "update_time"
	}
	dir := "DESC"
	if strings.EqualFold(sortOrder, "asc") {
		dir = "ASC"
	}
	if column == "" {
		return q.Order("create_time DESC").Order("id DESC")
	}
	return q.Order(column + " " + dir).Order("id DESC")
}

func normalizeCategory(category string) string {
	if strings.TrimSpace(category) == "" {
		return "OTHER"
	}
	return strings.TrimSpace(category)
}

func normalizeCycle(cycle string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(cycle))
	if value == "" {
		return "MONTHLY", nil
	}
	if !validCycle(value) {
		return "", appErrors.New(appErrors.SubscriptionCycleInvalid)
	}
	return value, nil
}

func normalizeStatus(status, fallback string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(status))
	if value == "" {
		return fallback, nil
	}
	if value != "ACTIVE" && value != "PAUSED" && value != "CANCELLED" {
		return "", appErrors.New(appErrors.SubscriptionStatusInvalid)
	}
	return value, nil
}

func normalizeRate(rate *decimal.Decimal) (decimal.Decimal, error) {
	if rate == nil {
		return decimal.NewFromInt(1), nil
	}
	if rate.LessThanOrEqual(decimal.Zero) {
		return decimal.Zero, appErrors.NewMsg(appErrors.ParamError, "汇率必须大于 0")
	}
	return rate.Round(4), nil
}

func normalizeFee(fee *decimal.Decimal) (decimal.Decimal, error) {
	if fee == nil {
		return decimal.Zero, nil
	}
	if fee.IsNegative() {
		return decimal.Zero, appErrors.New(appErrors.SubscriptionFeeInvalid)
	}
	return fee.Round(2), nil
}

func normalizeCurrency(currency string) string {
	if strings.TrimSpace(currency) == "" {
		return "CNY"
	}
	return strings.ToUpper(strings.TrimSpace(currency))
}

func resolveEndDate(cycle string, start time.Time, end *time.Time) (*time.Time, error) {
	if !renewable(cycle) {
		return nil, nil
	}
	if start.IsZero() {
		return nil, appErrors.NewMsg(appErrors.ParamError, "开始日期不能为空")
	}
	resolved := end
	if resolved == nil {
		resolved = endOfPeriod(cycle, start)
	}
	if resolved.Before(start) {
		return nil, appErrors.New(appErrors.SubscriptionDateInvalid)
	}
	return resolved, nil
}

func resolveAutoRenew(autoRenew *bool, cycle, status string) int8 {
	if cycle == "LIFETIME" || status == "CANCELLED" {
		return 0
	}
	if autoRenew != nil && *autoRenew {
		return 1
	}
	return 0
}

func resolveRemindDays(value *int) int {
	if value == nil {
		return 7
	}
	if *value < 0 {
		return 0
	}
	return *value
}

func resolveSeats(value *int) int {
	if value == nil || *value < 1 {
		return 1
	}
	return *value
}

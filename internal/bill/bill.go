package bill

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/actor"
	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CreateDTO struct {
	Name           string           `json:"name"`
	Category       string           `json:"category"`
	Amount         *decimal.Decimal `json:"amount"`
	Cycle          string           `json:"cycle"`
	NextDueDate    *api.Date        `json:"nextDueDate"`
	RemindDays     *int             `json:"remindDays"`
	AutoPay        *bool            `json:"autoPay"`
	PaymentChannel string           `json:"paymentChannel"`
	Remark         string           `json:"remark"`
}

type UpdateDTO struct {
	Name           string           `json:"name"`
	Category       string           `json:"category"`
	Amount         *decimal.Decimal `json:"amount"`
	Cycle          string           `json:"cycle"`
	NextDueDate    *api.Date        `json:"nextDueDate"`
	RemindDays     *int             `json:"remindDays"`
	AutoPay        *bool            `json:"autoPay"`
	PaymentChannel string           `json:"paymentChannel"`
	Remark         string           `json:"remark"`
}

type QueryDTO struct {
	Status   string    `json:"status"`
	Keyword  string    `json:"keyword"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type StatusDTO struct {
	Status string `json:"status"`
}

type PayDTO struct {
	Amount         *decimal.Decimal `json:"amount"`
	PaidDate       *api.Date        `json:"paidDate"`
	PaymentChannel string           `json:"paymentChannel"`
	Remark         string           `json:"remark"`
}

type PaymentQueryDTO struct {
	BillID   *api.ID   `json:"billId"`
	Keyword  string    `json:"keyword"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type ItemVO struct {
	ID             api.ID       `json:"id"`
	Name           string       `json:"name"`
	Category       string       `json:"category"`
	Amount         *api.Decimal `json:"amount"`
	Cycle          string       `json:"cycle"`
	NextDueDate    api.Date     `json:"nextDueDate"`
	RemindDays     int          `json:"remindDays"`
	AutoPay        bool         `json:"autoPay"`
	PaymentChannel *string      `json:"paymentChannel"`
	Status         string       `json:"status"`
	Remark         *string      `json:"remark"`
	CreateTime     api.Time     `json:"createTime"`
	UpdateTime     api.Time     `json:"updateTime"`
}

type PaymentVO struct {
	ID             api.ID      `json:"id"`
	BillID         api.ID      `json:"billId"`
	BillName       string      `json:"billName"`
	DueDate        api.Date    `json:"dueDate"`
	Amount         api.Decimal `json:"amount"`
	PaidDate       api.Date    `json:"paidDate"`
	PaymentChannel *string     `json:"paymentChannel"`
	PaidBy         *api.ID     `json:"paidBy"`
	PaidByName     *string     `json:"paidByName"`
	Remark         *string     `json:"remark"`
	CreateTime     api.Time    `json:"createTime"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) List(ctx context.Context, query QueryDTO) ([]ItemVO, error) {
	q := s.db.WithContext(ctx).Model(&model.BillItem{})
	if status := strings.TrimSpace(query.Status); status != "" {
		status = strings.ToUpper(status)
		if !validBillStatus(status) {
			return nil, appErrors.New(appErrors.BillStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(name LIKE ? OR remark LIKE ?)", like, like)
	}
	if query.FromDate != nil {
		q = q.Where("next_due_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("next_due_date <= ?", query.ToDate.Time)
	}
	var rows []model.BillItem
	if err := q.Order("CASE WHEN status = 'ACTIVE' THEN 0 WHEN status = 'PAUSED' THEN 1 ELSE 2 END").
		Order("next_due_date ASC").Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ItemVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVO(row))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO) (int64, error) {
	cycle, err := normalizeCycle(dto.Cycle)
	if err != nil {
		return 0, err
	}
	amount, err := normalizeAmount(dto.Amount)
	if err != nil {
		return 0, err
	}
	if dto.NextDueDate == nil {
		return 0, appErrors.NewMsg(appErrors.ParamError, "下次到期日不能为空")
	}
	item := model.BillItem{
		Name: strings.TrimSpace(dto.Name), Category: normalizeCategory(dto.Category),
		Amount: amount, Cycle: cycle, NextDueDate: dto.NextDueDate.Time,
		RemindDays: normalizeRemindDays(dto.RemindDays), AutoPay: boolInt(dto.AutoPay),
		PaymentChannel: trimToNull(dto.PaymentChannel), Status: "ACTIVE", Remark: trimToNull(dto.Remark),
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
	cycle, err := normalizeCycle(dto.Cycle)
	if err != nil {
		return err
	}
	amount, err := normalizeAmount(dto.Amount)
	if err != nil {
		return err
	}
	if dto.NextDueDate == nil {
		return appErrors.NewMsg(appErrors.ParamError, "下次到期日不能为空")
	}
	result := s.db.WithContext(ctx).Model(&model.BillItem{}).Where("id = ?", id).Updates(map[string]any{
		"name": strings.TrimSpace(dto.Name), "category": normalizeCategory(dto.Category),
		"amount": amount, "cycle": cycle, "next_due_date": dto.NextDueDate.Time,
		"remind_days": normalizeRemindDays(dto.RemindDays), "auto_pay": boolInt(dto.AutoPay),
		"payment_channel": trimToNull(dto.PaymentChannel), "remark": trimToNull(dto.Remark),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.BillNotFound)
	}
	return nil
}

func (s *Service) UpdateStatus(ctx context.Context, id int64, status string) error {
	target := strings.ToUpper(strings.TrimSpace(status))
	if target != "ACTIVE" && target != "PAUSED" {
		return appErrors.New(appErrors.BillStatusInvalid)
	}
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	if existing.Status == "FINISHED" {
		return appErrors.New(appErrors.BillFinished)
	}
	if target == existing.Status {
		return nil
	}
	return s.db.WithContext(ctx).Model(&model.BillItem{}).Where("id = ?", id).
		Update("status", target).Error
}

func (s *Service) Pay(ctx context.Context, id int64, dto PayDTO) error {
	item, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	if item.Status != "ACTIVE" {
		return appErrors.New(appErrors.BillNotActive)
	}
	if !validCycle(item.Cycle) {
		return appErrors.New(appErrors.BillCycleInvalid)
	}
	if dto.Amount == nil || dto.Amount.LessThanOrEqual(decimal.Zero) {
		return appErrors.New(appErrors.BillAmountInvalid)
	}
	paidDate := time.Now()
	if dto.PaidDate != nil {
		paidDate = dto.PaidDate.Time
	}
	channel := trimToNull(dto.PaymentChannel)
	if channel == nil {
		channel = item.PaymentChannel
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userID := actor.UserID(ctx)
		payment := model.BillPayment{
			BillID: item.ID, BillName: item.Name, DueDate: item.NextDueDate,
			Amount: dto.Amount.Round(2), PaidDate: paidDate, PaymentChannel: channel,
			PaidBy: pointerIfPositive(userID), Remark: trimToNull(dto.Remark),
		}
		if err := tx.WithContext(ctx).Create(&payment).Error; err != nil {
			return err
		}
		nextDue := item.NextDueDate
		nextStatus := "ACTIVE"
		if item.Cycle == "ONCE" {
			nextStatus = "FINISHED"
		} else {
			nextDue = addMonthsClamped(item.NextDueDate, cycleMonths(item.Cycle))
		}
		result := tx.WithContext(ctx).Model(&model.BillItem{}).Where("id = ?", id).Updates(map[string]any{
			"amount": dto.Amount.Round(2), "payment_channel": channel,
			"next_due_date": nextDue, "status": nextStatus,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return appErrors.New(appErrors.BillNotFound)
		}
		return nil
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireItem(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.BillItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) History(ctx context.Context, query PaymentQueryDTO) ([]PaymentVO, error) {
	q := s.db.WithContext(ctx).Model(&model.BillPayment{})
	if query.BillID != nil && *query.BillID > 0 {
		q = q.Where("bill_id = ?", int64(*query.BillID))
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(bill_name LIKE ? OR remark LIKE ?)", like, like)
	}
	if query.FromDate != nil {
		q = q.Where("paid_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("paid_date <= ?", query.ToDate.Time)
	}
	var rows []model.BillPayment
	if err := q.Order("paid_date DESC").Order("create_time DESC").Order("id DESC").Limit(200).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0)
	for _, row := range rows {
		if row.PaidBy != nil && *row.PaidBy > 0 {
			userIDs = append(userIDs, *row.PaidBy)
		}
	}
	names := map[int64]string{}
	if len(userIDs) > 0 {
		var users []model.SysUser
		if err := s.db.WithContext(ctx).Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return nil, err
		}
		for _, user := range users {
			name := user.Nickname
			if strings.TrimSpace(name) == "" {
				name = user.Username
			}
			names[user.ID] = name
		}
	}
	out := make([]PaymentVO, 0, len(rows))
	for _, row := range rows {
		var paidByName *string
		if row.PaidBy != nil {
			if name, ok := names[*row.PaidBy]; ok {
				paidByName = &name
			}
		}
		out = append(out, PaymentVO{
			ID: api.ID(row.ID), BillID: api.ID(row.BillID), BillName: row.BillName,
			DueDate: api.Date{Time: row.DueDate}, Amount: api.Dec(row.Amount), PaidDate: api.Date{Time: row.PaidDate},
			PaymentChannel: row.PaymentChannel, PaidBy: idPtr(row.PaidBy), PaidByName: paidByName,
			Remark: row.Remark, CreateTime: api.Time{Time: row.CreateTime},
		})
	}
	return out, nil
}

func (s *Service) requireItem(ctx context.Context, id int64) (model.BillItem, error) {
	var rows []model.BillItem
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.BillItem{}, err
	}
	if len(rows) == 0 {
		return model.BillItem{}, appErrors.New(appErrors.BillNotFound)
	}
	return rows[0], nil
}

func toVO(row model.BillItem) ItemVO {
	return ItemVO{
		ID: api.ID(row.ID), Name: row.Name, Category: row.Category, Amount: api.DecNull(row.Amount),
		Cycle: row.Cycle, NextDueDate: api.Date{Time: row.NextDueDate}, RemindDays: row.RemindDays,
		AutoPay: row.AutoPay == 1, PaymentChannel: row.PaymentChannel, Status: row.Status,
		Remark: row.Remark, CreateTime: api.Time{Time: row.CreateTime}, UpdateTime: api.Time{Time: row.UpdateTime},
	}
}

var cycleMonthMap = map[string]int{"MONTHLY": 1, "QUARTERLY": 3, "YEARLY": 12, "ONCE": 0}

func validCycle(cycle string) bool {
	_, ok := cycleMonthMap[cycle]
	return ok
}

func validBillStatus(status string) bool {
	return status == "ACTIVE" || status == "PAUSED" || status == "FINISHED"
}

func cycleMonths(cycle string) int { return cycleMonthMap[cycle] }

func normalizeCycle(cycle string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(cycle))
	if value == "" {
		return "MONTHLY", nil
	}
	if !validCycle(value) {
		return "", appErrors.New(appErrors.BillCycleInvalid)
	}
	return value, nil
}

func normalizeCategory(category string) string {
	if strings.TrimSpace(category) == "" {
		return "OTHER"
	}
	return strings.TrimSpace(category)
}

func normalizeAmount(amount *decimal.Decimal) (decimal.NullDecimal, error) {
	if amount == nil {
		return decimal.NullDecimal{}, nil
	}
	if amount.IsNegative() {
		return decimal.NullDecimal{}, appErrors.New(appErrors.BillAmountInvalid)
	}
	return decimal.NullDecimal{Decimal: amount.Round(2), Valid: true}, nil
}

func normalizeRemindDays(value *int) int {
	if value == nil {
		return 7
	}
	if *value < 0 {
		return 0
	}
	if *value > 60 {
		return 60
	}
	return *value
}

func nullDecimal(value decimal.Decimal) decimal.NullDecimal {
	return decimal.NullDecimal{Decimal: value, Valid: true}
}

func nullDecimalPtr(value decimal.NullDecimal) *decimal.Decimal {
	if !value.Valid {
		return nil
	}
	v := value.Decimal
	return &v
}

func boolInt(value *bool) int8 {
	if value != nil && *value {
		return 1
	}
	return 0
}

func trimToNull(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

func idPtr(value *int64) *api.ID {
	if value == nil {
		return nil
	}
	id := api.ID(*value)
	return &id
}

func pointerIfPositive(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}

// addMonthsClamped 与 Java LocalDate.plusMonths 一致（月末收敛）。
func addMonthsClamped(date time.Time, months int) time.Time {
	year, month, day := date.Date()
	total := int(month) - 1 + months
	newYear := year + total/12
	newMonth := time.Month(total%12 + 1)
	lastDay := time.Date(newYear, newMonth+1, 0, 0, 0, 0, 0, date.Location()).Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(newYear, newMonth, day, 0, 0, 0, 0, date.Location())
}

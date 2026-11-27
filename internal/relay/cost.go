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

type CostCreateDTO struct {
	CostType     string           `json:"costType"`
	Name         string           `json:"name"`
	Provider     string           `json:"provider"`
	BillingCycle string           `json:"billingCycle"`
	Amount       *decimal.Decimal `json:"amount"`
	Currency     string           `json:"currency"`
	CnyAmount    *decimal.Decimal `json:"cnyAmount"`
	PaidDate     *api.Date        `json:"paidDate"`
	ExpireDate   *api.Date        `json:"expireDate"`
	Status       string           `json:"status"`
	Remark       string           `json:"remark"`
}

type CostUpdateDTO = CostCreateDTO

type CostQueryDTO struct {
	Keyword  string    `json:"keyword"`
	CostType string    `json:"costType"`
	Status   string    `json:"status"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type CostVO struct {
	ID           api.ID      `json:"id"`
	CostType     string      `json:"costType"`
	Name         string      `json:"name"`
	Provider     *string     `json:"provider"`
	BillingCycle string      `json:"billingCycle"`
	Amount       api.Decimal `json:"amount"`
	Currency     string      `json:"currency"`
	CnyAmount    api.Decimal `json:"cnyAmount"`
	PaidDate     api.Date    `json:"paidDate"`
	ExpireDate   *api.Date   `json:"expireDate"`
	Status       string      `json:"status"`
	Remark       *string     `json:"remark"`
	CreateTime   api.Time    `json:"createTime"`
	UpdateTime   api.Time    `json:"updateTime"`
}

type CostStatsVO struct {
	TotalCnyAmount  api.Decimal `json:"totalCnyAmount"`
	MonthCnyAmount  api.Decimal `json:"monthCnyAmount"`
	MonthlyRunRate  api.Decimal `json:"monthlyRunRate"`
	ServerCnyAmount api.Decimal `json:"serverCnyAmount"`
	DomainCnyAmount api.Decimal `json:"domainCnyAmount"`
	ExpiringCount   int64       `json:"expiringCount"`
	TotalCount      int64       `json:"totalCount"`
}

type CostService struct{ db *gorm.DB }

func NewCostService(db *gorm.DB) *CostService { return &CostService{db: db} }

func (s *CostService) Page(ctx context.Context, page api.PageQuery, query CostQueryDTO) (api.PageResult[CostVO], error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return api.PageResult[CostVO]{}, appErrors.New(appErrors.SiteCostDateInvalid)
	}
	q := s.db.WithContext(ctx).Model(&model.SiteOperatingCost{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(name LIKE ? OR provider LIKE ? OR remark LIKE ?)", like, like, like)
	}
	if costType := strings.TrimSpace(query.CostType); costType != "" {
		costType = strings.ToLower(costType)
		if !validCostType(costType) {
			return api.PageResult[CostVO]{}, appErrors.New(appErrors.SiteCostTypeInvalid)
		}
		q = q.Where("cost_type = ?", costType)
	}
	if status := strings.TrimSpace(query.Status); status != "" {
		status = strings.ToUpper(status)
		if !validCostStatus(status) {
			return api.PageResult[CostVO]{}, appErrors.New(appErrors.SiteCostStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if query.FromDate != nil {
		q = q.Where("paid_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("paid_date <= ?", query.ToDate.Time)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[CostVO]{}, err
	}
	var rows []model.SiteOperatingCost
	if err := q.Order("paid_date DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[CostVO]{}, err
	}
	out := make([]CostVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCostVO(row))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *CostService) Stats(ctx context.Context) (CostStatsVO, error) {
	var rows []model.SiteOperatingCost
	if err := s.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return CostStatsVO{}, err
	}
	totalCny := decimal.Zero
	monthCny := decimal.Zero
	monthlyRunRate := decimal.Zero
	serverCny := decimal.Zero
	domainCny := decimal.Zero
	var expiringCount int64

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonthStart := monthStart.AddDate(0, 1, 0)
	soon := today.AddDate(0, 0, 30)

	for _, row := range rows {
		totalCny = totalCny.Add(row.CnyAmount)
		if row.CostType == "server" {
			serverCny = serverCny.Add(row.CnyAmount)
		} else if row.CostType == "domain" {
			domainCny = domainCny.Add(row.CnyAmount)
		}
		if !row.PaidDate.Before(monthStart) && row.PaidDate.Before(nextMonthStart) {
			monthCny = monthCny.Add(row.CnyAmount)
		}
		if row.Status == "ACTIVE" {
			switch row.BillingCycle {
			case "MONTHLY":
				monthlyRunRate = monthlyRunRate.Add(row.CnyAmount)
			case "QUARTERLY":
				monthlyRunRate = monthlyRunRate.Add(row.CnyAmount.Div(decimal.NewFromInt(3)))
			case "YEARLY":
				monthlyRunRate = monthlyRunRate.Add(row.CnyAmount.Div(decimal.NewFromInt(12)))
			}
			if row.ExpireDate != nil && !row.ExpireDate.Before(today) && !row.ExpireDate.After(soon) {
				expiringCount++
			}
		}
	}
	return CostStatsVO{
		TotalCnyAmount:  api.Decimal{Decimal: totalCny.Round(2)},
		MonthCnyAmount:  api.Decimal{Decimal: monthCny.Round(2)},
		MonthlyRunRate:  api.Decimal{Decimal: monthlyRunRate.Round(2)},
		ServerCnyAmount: api.Decimal{Decimal: serverCny.Round(2)},
		DomainCnyAmount: api.Decimal{Decimal: domainCny.Round(2)},
		ExpiringCount:   expiringCount,
		TotalCount:      int64(len(rows)),
	}, nil
}

func (s *CostService) Providers(ctx context.Context) ([]string, error) {
	var rows []model.SiteOperatingCost
	if err := s.db.WithContext(ctx).Select("provider").Find(&rows).Error; err != nil {
		return nil, err
	}
	set := make(map[string]struct{})
	for _, row := range rows {
		if row.Provider != nil {
			if p := strings.TrimSpace(*row.Provider); p != "" {
				set[p] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

func (s *CostService) Create(ctx context.Context, dto CostCreateDTO) (int64, error) {
	row, err := buildCostItem(dto)
	if err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *CostService) Update(ctx context.Context, id int64, dto CostUpdateDTO) error {
	if _, err := s.requireCost(ctx, id); err != nil {
		return err
	}
	row, err := buildCostItem(dto)
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.SiteOperatingCost{}).Where("id = ?", id).Updates(map[string]any{
		"cost_type":     row.CostType,
		"name":          row.Name,
		"provider":      row.Provider,
		"billing_cycle": row.BillingCycle,
		"amount":        row.Amount,
		"currency":      row.Currency,
		"cny_amount":    row.CnyAmount,
		"paid_date":     row.PaidDate,
		"expire_date":   row.ExpireDate,
		"status":        row.Status,
		"remark":        row.Remark,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SiteCostNotFound)
	}
	return nil
}

func (s *CostService) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireCost(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SiteOperatingCost{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *CostService) requireCost(ctx context.Context, id int64) (model.SiteOperatingCost, error) {
	var rows []model.SiteOperatingCost
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.SiteOperatingCost{}, err
	}
	if len(rows) == 0 {
		return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostNotFound)
	}
	return rows[0], nil
}

func buildCostItem(dto CostCreateDTO) (model.SiteOperatingCost, error) {
	costType := strings.ToLower(strings.TrimSpace(dto.CostType))
	if costType == "" {
		costType = "server"
	}
	if !validCostType(costType) {
		return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostTypeInvalid)
	}
	name := strings.TrimSpace(dto.Name)
	if name == "" {
		return model.SiteOperatingCost{}, appErrors.NewMsg(appErrors.ParamError, "请输入项目名称")
	}
	cycle := strings.ToUpper(strings.TrimSpace(dto.BillingCycle))
	if cycle == "" {
		cycle = "MONTHLY"
	}
	if !validCostCycle(cycle) {
		return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostCycleInvalid)
	}
	if dto.Amount == nil || dto.Amount.LessThanOrEqual(decimal.Zero) {
		return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostAmountInvalid)
	}
	currency := strings.ToUpper(strings.TrimSpace(dto.Currency))
	if currency == "" {
		currency = "CNY"
	}
	cnyAmount := *dto.Amount
	if dto.CnyAmount != nil {
		if dto.CnyAmount.LessThanOrEqual(decimal.Zero) {
			return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostAmountInvalid)
		}
		cnyAmount = *dto.CnyAmount
	}
	if dto.PaidDate == nil || dto.PaidDate.IsZero() {
		return model.SiteOperatingCost{}, appErrors.NewMsg(appErrors.ParamError, "请选择付款日期")
	}
	var expireDate *time.Time
	if dto.ExpireDate != nil && !dto.ExpireDate.IsZero() {
		t := dto.ExpireDate.Time
		expireDate = &t
	}
	status := strings.ToUpper(strings.TrimSpace(dto.Status))
	if status == "" {
		status = "ACTIVE"
	}
	if !validCostStatus(status) {
		return model.SiteOperatingCost{}, appErrors.New(appErrors.SiteCostStatusInvalid)
	}
	return model.SiteOperatingCost{
		CostType:     costType,
		Name:         name,
		Provider:     trimToNull(dto.Provider),
		BillingCycle: cycle,
		Amount:       dto.Amount.Round(2),
		Currency:     currency,
		CnyAmount:    cnyAmount.Round(2),
		PaidDate:     dto.PaidDate.Time,
		ExpireDate:   expireDate,
		Status:       status,
		Remark:       trimToNull(dto.Remark),
	}, nil
}

func toCostVO(row model.SiteOperatingCost) CostVO {
	var exp *api.Date
	if row.ExpireDate != nil {
		d := api.Date{Time: *row.ExpireDate}
		exp = &d
	}
	return CostVO{
		ID:           api.ID(row.ID),
		CostType:     row.CostType,
		Name:         row.Name,
		Provider:     row.Provider,
		BillingCycle: row.BillingCycle,
		Amount:       api.Decimal{Decimal: row.Amount},
		Currency:     row.Currency,
		CnyAmount:    api.Decimal{Decimal: row.CnyAmount},
		PaidDate:     api.Date{Time: row.PaidDate},
		ExpireDate:   exp,
		Status:       row.Status,
		Remark:       row.Remark,
		CreateTime:   api.Time{Time: row.CreateTime},
		UpdateTime:   api.Time{Time: row.UpdateTime},
	}
}

func validCostType(t string) bool {
	switch t {
	case "server", "domain", "ssl", "storage", "other":
		return true
	default:
		return false
	}
}

func validCostCycle(c string) bool {
	switch c {
	case "MONTHLY", "QUARTERLY", "YEARLY", "ONCE":
		return true
	default:
		return false
	}
}

func validCostStatus(s string) bool {
	switch s {
	case "ACTIVE", "EXPIRED", "CANCELLED":
		return true
	default:
		return false
	}
}

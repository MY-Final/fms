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

type CheckinCreateDTO struct {
	SiteName      string           `json:"siteName"`
	CheckinDate   *api.Date        `json:"checkinDate"`
	CustomerName  string           `json:"customerName"`
	CheckinCount  int              `json:"checkinCount"`
	QuotaAmount   *decimal.Decimal `json:"quotaAmount"`
	QuotaCurrency string           `json:"quotaCurrency"`
	RawQuota      *int64           `json:"rawQuota"`
	EstimatedCost *decimal.Decimal `json:"estimatedCost"`
	Remark        string           `json:"remark"`
}

type CheckinUpdateDTO = CheckinCreateDTO

type CheckinQueryDTO struct {
	Keyword  string    `json:"keyword"`
	SiteName string    `json:"siteName"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type CheckinVO struct {
	ID            api.ID       `json:"id"`
	SiteName      string       `json:"siteName"`
	CheckinDate   api.Date     `json:"checkinDate"`
	CustomerName  *string      `json:"customerName"`
	CheckinCount  int          `json:"checkinCount"`
	QuotaAmount   api.Decimal  `json:"quotaAmount"`
	QuotaCurrency string       `json:"quotaCurrency"`
	RawQuota      *int64       `json:"rawQuota"`
	EstimatedCost *api.Decimal `json:"estimatedCost"`
	Remark        *string      `json:"remark"`
	CreateTime    api.Time     `json:"createTime"`
	UpdateTime    api.Time     `json:"updateTime"`
}

type CheckinStatsVO struct {
	TotalQuota      api.Decimal `json:"totalQuota"`
	MonthQuota      api.Decimal `json:"monthQuota"`
	TotalCost       api.Decimal `json:"totalCost"`
	MonthCost       api.Decimal `json:"monthCost"`
	TotalCheckins   int64       `json:"totalCheckins"`
	MonthCheckins   int64       `json:"monthCheckins"`
	RecordCount     int64       `json:"recordCount"`
	LastCheckinDate *api.Date   `json:"lastCheckinDate"`
}

type CheckinService struct{ db *gorm.DB }

func NewCheckinService(db *gorm.DB) *CheckinService { return &CheckinService{db: db} }

func (s *CheckinService) Page(ctx context.Context, page api.PageQuery, query CheckinQueryDTO) (api.PageResult[CheckinVO], error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return api.PageResult[CheckinVO]{}, appErrors.New(appErrors.SiteCheckinDateInvalid)
	}
	q := s.db.WithContext(ctx).Model(&model.SiteCheckinReward{})
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(site_name LIKE ? OR customer_name LIKE ? OR remark LIKE ?)", like, like, like)
	}
	if site := strings.TrimSpace(query.SiteName); site != "" {
		q = q.Where("site_name = ?", site)
	}
	if query.FromDate != nil {
		q = q.Where("checkin_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("checkin_date <= ?", query.ToDate.Time)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[CheckinVO]{}, err
	}
	var rows []model.SiteCheckinReward
	if err := q.Order("checkin_date DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[CheckinVO]{}, err
	}
	out := make([]CheckinVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toCheckinVO(row))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *CheckinService) Stats(ctx context.Context) (CheckinStatsVO, error) {
	var rows []model.SiteCheckinReward
	if err := s.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return CheckinStatsVO{}, err
	}
	totalQuota := decimal.Zero
	monthQuota := decimal.Zero
	totalCost := decimal.Zero
	monthCost := decimal.Zero
	var totalCheckins int64
	var monthCheckins int64
	var lastDate *api.Date

	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonthStart := monthStart.AddDate(0, 1, 0)

	for _, row := range rows {
		totalQuota = totalQuota.Add(row.QuotaAmount)
		totalCheckins += int64(row.CheckinCount)
		if row.EstimatedCost.Valid {
			totalCost = totalCost.Add(row.EstimatedCost.Decimal)
		}
		if !row.CheckinDate.Before(monthStart) && row.CheckinDate.Before(nextMonthStart) {
			monthQuota = monthQuota.Add(row.QuotaAmount)
			monthCheckins += int64(row.CheckinCount)
			if row.EstimatedCost.Valid {
				monthCost = monthCost.Add(row.EstimatedCost.Decimal)
			}
		}
		if lastDate == nil || row.CheckinDate.After(lastDate.Time) {
			d := api.Date{Time: row.CheckinDate}
			lastDate = &d
		}
	}
	return CheckinStatsVO{
		TotalQuota:      api.Decimal{Decimal: totalQuota},
		MonthQuota:      api.Decimal{Decimal: monthQuota},
		TotalCost:       api.Decimal{Decimal: totalCost},
		MonthCost:       api.Decimal{Decimal: monthCost},
		TotalCheckins:   totalCheckins,
		MonthCheckins:   monthCheckins,
		RecordCount:     int64(len(rows)),
		LastCheckinDate: lastDate,
	}, nil
}

func (s *CheckinService) Sites(ctx context.Context) ([]string, error) {
	var rows []model.SiteCheckinReward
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

func (s *CheckinService) Create(ctx context.Context, dto CheckinCreateDTO) (int64, error) {
	row, err := buildCheckinItem(dto)
	if err != nil {
		return 0, err
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *CheckinService) Update(ctx context.Context, id int64, dto CheckinUpdateDTO) error {
	if _, err := s.requireCheckin(ctx, id); err != nil {
		return err
	}
	row, err := buildCheckinItem(dto)
	if err != nil {
		return err
	}
	result := s.db.WithContext(ctx).Model(&model.SiteCheckinReward{}).Where("id = ?", id).Updates(map[string]any{
		"site_name":      row.SiteName,
		"checkin_date":   row.CheckinDate,
		"customer_name":  row.CustomerName,
		"checkin_count":  row.CheckinCount,
		"quota_amount":   row.QuotaAmount,
		"quota_currency": row.QuotaCurrency,
		"raw_quota":      row.RawQuota,
		"estimated_cost": row.EstimatedCost,
		"remark":         row.Remark,
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.SiteCheckinNotFound)
	}
	return nil
}

func (s *CheckinService) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireCheckin(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SiteCheckinReward{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *CheckinService) requireCheckin(ctx context.Context, id int64) (model.SiteCheckinReward, error) {
	var rows []model.SiteCheckinReward
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.SiteCheckinReward{}, err
	}
	if len(rows) == 0 {
		return model.SiteCheckinReward{}, appErrors.New(appErrors.SiteCheckinNotFound)
	}
	return rows[0], nil
}

func buildCheckinItem(dto CheckinCreateDTO) (model.SiteCheckinReward, error) {
	siteName := strings.TrimSpace(dto.SiteName)
	if siteName == "" {
		siteName = "kunrouter"
	}
	if dto.CheckinDate == nil || dto.CheckinDate.IsZero() {
		return model.SiteCheckinReward{}, appErrors.NewMsg(appErrors.ParamError, "请选择签到日期")
	}
	count := dto.CheckinCount
	if count == 0 {
		count = 1
	}
	if count < 0 {
		return model.SiteCheckinReward{}, appErrors.New(appErrors.SiteCheckinCountInvalid)
	}
	if dto.QuotaAmount == nil || dto.QuotaAmount.LessThanOrEqual(decimal.Zero) {
		return model.SiteCheckinReward{}, appErrors.New(appErrors.SiteCheckinQuotaInvalid)
	}
	currency := strings.TrimSpace(dto.QuotaCurrency)
	if currency == "" {
		currency = "🥚"
	}
	estCost := decimal.NullDecimal{}
	if dto.EstimatedCost != nil {
		estCost = decimal.NullDecimal{Decimal: dto.EstimatedCost.Round(2), Valid: true}
	}
	return model.SiteCheckinReward{
		SiteName:      siteName,
		CheckinDate:   dto.CheckinDate.Time,
		CustomerName:  trimToNull(dto.CustomerName),
		CheckinCount:  count,
		QuotaAmount:   dto.QuotaAmount.Round(4),
		QuotaCurrency: currency,
		RawQuota:      dto.RawQuota,
		EstimatedCost: estCost,
		Remark:        trimToNull(dto.Remark),
	}, nil
}

func toCheckinVO(row model.SiteCheckinReward) CheckinVO {
	var estCost *api.Decimal
	if row.EstimatedCost.Valid {
		v := api.Decimal{Decimal: row.EstimatedCost.Decimal}
		estCost = &v
	}
	return CheckinVO{
		ID:            api.ID(row.ID),
		SiteName:      row.SiteName,
		CheckinDate:   api.Date{Time: row.CheckinDate},
		CustomerName:  row.CustomerName,
		CheckinCount:  row.CheckinCount,
		QuotaAmount:   api.Decimal{Decimal: row.QuotaAmount},
		QuotaCurrency: row.QuotaCurrency,
		RawQuota:      row.RawQuota,
		EstimatedCost: estCost,
		Remark:        row.Remark,
		CreateTime:    api.Time{Time: row.CreateTime},
		UpdateTime:    api.Time{Time: row.UpdateTime},
	}
}

type CheckinDetailVO struct {
	ID             api.ID       `json:"id"`
	SiteName       string       `json:"siteName"`
	CheckinDate    api.Date     `json:"checkinDate"`
	CheckinTime    *api.Time    `json:"checkinTime"`
	Username       string       `json:"username"`
	UpstreamUserID *int64       `json:"upstreamUserId"`
	QuotaAmount    api.Decimal  `json:"quotaAmount"`
	QuotaCurrency  string       `json:"quotaCurrency"`
	EstimatedCost  *api.Decimal `json:"estimatedCost"`
}

type CheckinLeaderboardItemVO struct {
	Rank               int         `json:"rank"`
	Username           string      `json:"username"`
	SiteName           string      `json:"siteName"`
	CheckinCount       int64       `json:"checkinCount"`
	TotalQuota         api.Decimal `json:"totalQuota"`
	TotalEstimatedCost api.Decimal `json:"totalEstimatedCost"`
	LastCheckinTime    *api.Time   `json:"lastCheckinTime"`
	PaidOrderCount     int64       `json:"paidOrderCount"`
	PaidAmount         api.Decimal `json:"paidAmount"`
}

func (s *CheckinService) Details(ctx context.Context, siteName string, date *api.Date, keyword string) ([]CheckinDetailVO, error) {
	q := s.db.WithContext(ctx).Model(&model.SiteCheckinDetail{})
	if site := strings.TrimSpace(siteName); site != "" {
		q = q.Where("site_name = ?", site)
	}
	if date != nil && !date.IsZero() {
		q = q.Where("checkin_date = ?", date.Time)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q = q.Where("username LIKE ?", "%"+kw+"%")
	}
	var rows []model.SiteCheckinDetail
	if err := q.Order("checkin_time DESC").Order("quota_amount DESC").Order("id DESC").
		Limit(500).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]CheckinDetailVO, 0, len(rows))
	for _, row := range rows {
		var ct *api.Time
		if row.CheckinTime != nil {
			t := api.Time{Time: *row.CheckinTime}
			ct = &t
		}
		var est *api.Decimal
		if row.EstimatedCost.Valid {
			v := api.Decimal{Decimal: row.EstimatedCost.Decimal}
			est = &v
		}
		out = append(out, CheckinDetailVO{
			ID:             api.ID(row.ID),
			SiteName:       row.SiteName,
			CheckinDate:    api.Date{Time: row.CheckinDate},
			CheckinTime:    ct,
			Username:       row.Username,
			UpstreamUserID: row.UpstreamUserID,
			QuotaAmount:    api.Decimal{Decimal: row.QuotaAmount},
			QuotaCurrency:  row.QuotaCurrency,
			EstimatedCost:  est,
		})
	}
	return out, nil
}

func (s *CheckinService) Leaderboard(ctx context.Context, query CheckinQueryDTO) ([]CheckinLeaderboardItemVO, error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return nil, appErrors.New(appErrors.SiteCheckinDateInvalid)
	}
	type aggRow struct {
		Username           string
		SiteName           string
		CheckinCount       int64
		TotalQuota         decimal.Decimal
		TotalEstimatedCost decimal.Decimal
		LastCheckinTime    *time.Time
	}
	q := s.db.WithContext(ctx).Model(&model.SiteCheckinDetail{}).
		Select("username, MAX(site_name) AS site_name, COUNT(*) AS checkin_count, COALESCE(SUM(quota_amount), 0) AS total_quota, COALESCE(SUM(estimated_cost), 0) AS total_estimated_cost, MAX(checkin_time) AS last_checkin_time")
	if site := strings.TrimSpace(query.SiteName); site != "" {
		q = q.Where("site_name = ?", site)
	}
	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		q = q.Where("username LIKE ?", "%"+kw+"%")
	}
	if query.FromDate != nil {
		q = q.Where("checkin_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("checkin_date <= ?", query.ToDate.Time)
	}
	var rows []aggRow
	if err := q.Group("username").
		Order("checkin_count DESC").Order("total_quota DESC").
		Limit(200).Scan(&rows).Error; err != nil {
		return nil, err
	}

	type paidStat struct {
		Count  int64
		Amount decimal.Decimal
	}
	paidByUser := make(map[string]paidStat)
	if len(rows) > 0 {
		names := make([]string, 0, len(rows))
		for _, r := range rows {
			names = append(names, r.Username)
		}
		type revRow struct {
			CustomerName string
			OrderCount   int64
			TotalAmount  decimal.Decimal
		}
		var revRows []revRow
		if err := s.db.WithContext(ctx).Model(&model.SiteRevenue{}).
			Select("customer_name, COUNT(*) AS order_count, COALESCE(SUM(amount), 0) AS total_amount").
			Where("customer_name IN ? AND status <> ?", names, "CANCELLED").
			Group("customer_name").
			Scan(&revRows).Error; err == nil {
			for _, rr := range revRows {
				paidByUser[rr.CustomerName] = paidStat{
					Count:  rr.OrderCount,
					Amount: rr.TotalAmount,
				}
			}
		}
	}

	out := make([]CheckinLeaderboardItemVO, 0, len(rows))
	for i, r := range rows {
		var lastTime *api.Time
		if r.LastCheckinTime != nil {
			t := api.Time{Time: *r.LastCheckinTime}
			lastTime = &t
		}
		paid := paidByUser[r.Username]
		out = append(out, CheckinLeaderboardItemVO{
			Rank:               i + 1,
			Username:           r.Username,
			SiteName:           r.SiteName,
			CheckinCount:       r.CheckinCount,
			TotalQuota:         api.Decimal{Decimal: r.TotalQuota.Round(4)},
			TotalEstimatedCost: api.Decimal{Decimal: r.TotalEstimatedCost.Round(2)},
			LastCheckinTime:    lastTime,
			PaidOrderCount:     paid.Count,
			PaidAmount:         api.Decimal{Decimal: paid.Amount.Round(2)},
		})
	}
	return out, nil
}

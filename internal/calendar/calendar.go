package calendar

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/scope"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type CreateDTO struct {
	ItemType    string    `json:"itemType"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   *api.Time `json:"startTime"`
	EndTime     *api.Time `json:"endTime"`
	AllDay      *bool     `json:"allDay"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Color       string    `json:"color"`
}

type UpdateDTO struct {
	ItemType    string    `json:"itemType"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartTime   *api.Time `json:"startTime"`
	EndTime     *api.Time `json:"endTime"`
	AllDay      *bool     `json:"allDay"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Color       string    `json:"color"`
}

type QueryDTO struct {
	StartDate *api.Date `json:"startDate"`
	EndDate   *api.Date `json:"endDate"`
	ItemType  string    `json:"itemType"`
	Status    string    `json:"status"`
	Keyword   string    `json:"keyword"`
}

type StatusDTO struct {
	Status string `json:"status"`
}

type VO struct {
	ID          api.ID    `json:"id"`
	ItemType    string    `json:"itemType"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	StartTime   api.Time  `json:"startTime"`
	EndTime     *api.Time `json:"endTime"`
	AllDay      bool      `json:"allDay"`
	Status      string    `json:"status"`
	Priority    string    `json:"priority"`
	Color       *string   `json:"color"`
	CreateTime  api.Time  `json:"createTime"`
	UpdateTime  api.Time  `json:"updateTime"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) List(ctx context.Context, query QueryDTO, session *cauth.Session) ([]VO, error) {
	q := s.scoped(ctx, session)
	if query.StartDate != nil {
		q = q.Where("start_time >= ?", query.StartDate.Time)
	}
	if query.EndDate != nil {
		q = q.Where("start_time < ?", query.EndDate.Time.AddDate(0, 0, 1))
	}
	if strings.TrimSpace(query.ItemType) != "" {
		itemType, err := normalizeType(query.ItemType)
		if err != nil {
			return nil, err
		}
		q = q.Where("item_type = ?", itemType)
	}
	if strings.TrimSpace(query.Status) != "" {
		status, err := normalizeStatus(query.Status, "")
		if err != nil {
			return nil, err
		}
		q = q.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(title LIKE ? OR description LIKE ?)", like, like)
	}
	var rows []model.CalendarItem
	if err := q.Order("start_time ASC").Order("id ASC").Limit(500).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]VO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVO(row))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO, session *cauth.Session) (int64, error) {
	itemType, err := normalizeType(dto.ItemType)
	if err != nil {
		return 0, err
	}
	start, end, err := normalizeTimes(dto.StartTime, dto.EndTime, dto.AllDay)
	if err != nil {
		return 0, err
	}
	status, err := normalizeStatus(dto.Status, "OPEN")
	if err != nil {
		return 0, err
	}
	priority, err := normalizePriority(dto.Priority)
	if err != nil {
		return 0, err
	}
	item := model.CalendarItem{
		ItemType: itemType, Title: strings.TrimSpace(dto.Title), Description: trimToNull(dto.Description),
		StartTime: start, EndTime: end, AllDay: boolInt(dto.AllDay), Status: status,
		Priority: priority, Color: normalizeColor(dto.Color),
	}
	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *Service) Update(ctx context.Context, id int64, dto UpdateDTO, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	itemType, err := normalizeType(dto.ItemType)
	if err != nil {
		return err
	}
	start, end, err := normalizeTimes(dto.StartTime, dto.EndTime, dto.AllDay)
	if err != nil {
		return err
	}
	status, err := normalizeStatus(dto.Status, "OPEN")
	if err != nil {
		return err
	}
	priority, err := normalizePriority(dto.Priority)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.CalendarItem{}).Where("id = ?", id).Updates(map[string]any{
		"item_type": itemType, "title": strings.TrimSpace(dto.Title),
		"description": trimToNull(dto.Description), "start_time": start, "end_time": end,
		"all_day": boolInt(dto.AllDay), "status": status, "priority": priority,
		"color": normalizeColor(dto.Color),
	}).Error
}

func (s *Service) UpdateStatus(ctx context.Context, id int64, status string, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	normalized, err := normalizeStatus(status, "OPEN")
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.CalendarItem{}).Where("id = ?", id).
		Update("status", normalized).Error
}

func (s *Service) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.CalendarItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) scoped(ctx context.Context, session *cauth.Session) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.CalendarItem{})
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("create_by = ?", session.UserID)
	}
	return q
}

func (s *Service) requireItem(ctx context.Context, id int64, session *cauth.Session) (model.CalendarItem, error) {
	var rows []model.CalendarItem
	if err := s.scoped(ctx, session).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.CalendarItem{}, err
	}
	if len(rows) == 0 {
		return model.CalendarItem{}, appErrors.New(appErrors.CalendarNotFound)
	}
	return rows[0], nil
}

func normalizeTimes(start, end *api.Time, allDay *bool) (time.Time, *time.Time, error) {
	if start == nil {
		return time.Time{}, nil, appErrors.NewMsg(appErrors.ParamError, "开始时间不能为空")
	}
	startTime := start.Time
	var endTime *time.Time
	if end != nil {
		value := end.Time
		endTime = &value
	}
	if endTime != nil && endTime.Before(startTime) {
		return time.Time{}, nil, appErrors.New(appErrors.CalendarDateInvalid)
	}
	if allDay != nil && *allDay {
		startTime = time.Date(startTime.Year(), startTime.Month(), startTime.Day(), 0, 0, 0, 0, startTime.Location())
		if endTime != nil {
			value := time.Date(endTime.Year(), endTime.Month(), endTime.Day(), 23, 59, 59, 0, endTime.Location())
			endTime = &value
		}
	}
	return startTime, endTime, nil
}

func normalizeType(value string) (string, error) {
	itemType := strings.ToUpper(strings.TrimSpace(value))
	if itemType != "EVENT" && itemType != "TASK" {
		return "", appErrors.New(appErrors.CalendarTypeInvalid)
	}
	return itemType, nil
}

func normalizeStatus(value, fallback string) (string, error) {
	status := strings.ToUpper(strings.TrimSpace(value))
	if status == "" {
		return fallback, nil
	}
	if status != "OPEN" && status != "DONE" && status != "CANCELLED" {
		return "", appErrors.New(appErrors.CalendarStatusInvalid)
	}
	return status, nil
}

func normalizePriority(value string) (string, error) {
	priority := strings.ToUpper(strings.TrimSpace(value))
	if priority == "" {
		return "NORMAL", nil
	}
	if priority != "LOW" && priority != "NORMAL" && priority != "HIGH" {
		return "", appErrors.New(appErrors.CalendarPriorityInvalid)
	}
	return priority, nil
}

func normalizeColor(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	color := strings.ToUpper(strings.TrimSpace(value))
	return &color
}

func toVO(row model.CalendarItem) VO {
	return VO{
		ID: api.ID(row.ID), ItemType: row.ItemType, Title: row.Title, Description: row.Description,
		StartTime: api.Time{Time: row.StartTime}, EndTime: timePtr(row.EndTime), AllDay: row.AllDay == 1,
		Status: row.Status, Priority: row.Priority, Color: row.Color,
		CreateTime: api.Time{Time: row.CreateTime}, UpdateTime: api.Time{Time: row.UpdateTime},
	}
}

func timePtr(value *time.Time) *api.Time {
	if value == nil {
		return nil
	}
	t := api.Time{Time: *value}
	return &t
}

func trimToNull(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

func boolInt(value *bool) int8 {
	if value != nil && *value {
		return 1
	}
	return 0
}

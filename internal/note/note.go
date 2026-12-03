package note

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
	Title   string  `json:"title"`
	Content *string `json:"content"`
	Pinned  *bool   `json:"pinned"`
}

type UpdateDTO struct {
	Title   string  `json:"title"`
	Content *string `json:"content"`
	Pinned  *bool   `json:"pinned"`
}

type QueryDTO struct {
	Keyword  string    `json:"keyword"`
	Pinned   *bool     `json:"pinned"`
	FromDate *api.Date `json:"fromDate"`
	ToDate   *api.Date `json:"toDate"`
}

type VO struct {
	ID         api.ID   `json:"id"`
	Title      string   `json:"title"`
	Content    *string  `json:"content"`
	Pinned     bool     `json:"pinned"`
	CreateTime api.Time `json:"createTime"`
	UpdateTime api.Time `json:"updateTime"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Page(ctx context.Context, page api.PageQuery, query QueryDTO,
	session *cauth.Session) (api.PageResult[VO], error) {
	q := s.scoped(ctx, session)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(title LIKE ? OR content LIKE ?)", like, like)
	}
	if query.Pinned != nil {
		value := int8(0)
		if *query.Pinned {
			value = 1
		}
		q = q.Where("pinned = ?", value)
	}
	if query.FromDate != nil {
		q = q.Where("update_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("update_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[VO]{}, err
	}
	var rows []model.NoteItem
	if err := q.Order("pinned DESC").Order("update_time DESC").Order("id DESC").
		Offset(int(page.Offset())).Limit(int(page.Size)).Find(&rows).Error; err != nil {
		return api.PageResult[VO]{}, err
	}
	out := make([]VO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVO(row))
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO, session *cauth.Session) (int64, error) {
	content := ""
	if dto.Content != nil {
		content = *dto.Content
	}
	pinned := int8(0)
	if dto.Pinned != nil && *dto.Pinned {
		pinned = 1
	}
	note := model.NoteItem{
		Title: strings.TrimSpace(dto.Title), Content: &content, Pinned: pinned,
	}
	if err := s.db.WithContext(ctx).Create(&note).Error; err != nil {
		return 0, err
	}
	return note.ID, nil
}

func (s *Service) Update(ctx context.Context, id int64, dto UpdateDTO, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	content := ""
	if dto.Content != nil {
		content = *dto.Content
	}
	pinned := int8(0)
	if dto.Pinned != nil && *dto.Pinned {
		pinned = 1
	}
	return s.db.WithContext(ctx).Model(&model.NoteItem{}).Where("id = ?", id).Updates(map[string]any{
		"title": strings.TrimSpace(dto.Title), "content": content, "pinned": pinned,
	}).Error
}

// SetPinned 只更新置顶状态，避免用整篇笔记覆盖并发编辑。
func (s *Service) SetPinned(ctx context.Context, id int64, pinned bool, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	value := int8(0)
	if pinned {
		value = 1
	}
	return s.db.WithContext(ctx).Model(&model.NoteItem{}).Where("id = ?", id).Update("pinned", value).Error
}

func (s *Service) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.NoteItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) scoped(ctx context.Context, session *cauth.Session) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.NoteItem{})
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("create_by = ?", session.UserID)
	}
	return q
}

func (s *Service) requireItem(ctx context.Context, id int64, session *cauth.Session) (model.NoteItem, error) {
	var rows []model.NoteItem
	if err := s.scoped(ctx, session).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.NoteItem{}, err
	}
	if len(rows) == 0 {
		return model.NoteItem{}, appErrors.New(appErrors.NoteNotFound)
	}
	return rows[0], nil
}

func toVO(row model.NoteItem) VO {
	return VO{
		ID: api.ID(row.ID), Title: row.Title, Content: row.Content, Pinned: row.Pinned == 1,
		CreateTime: api.Time{Time: row.CreateTime}, UpdateTime: api.Time{Time: row.UpdateTime},
	}
}

var _ = time.Now

package dict

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type TypeInfo struct {
	Code        string
	Label       string
	Description string
}

var types = []TypeInfo{
	{"subscription_vendor", "服务商", "订阅服务商与工具"},
	{"subscription_category", "订阅分类", "订阅分类与统计分组"},
	{"payment_channel", "支付/缴费渠道", "订阅费用与账单的支付/缴费渠道"},
	{"bill_category", "账单分类", "水电燃气、物业、房租等账单分类"},
}

func typeOf(code string) *TypeInfo {
	code = strings.ToLower(strings.TrimSpace(code))
	for index := range types {
		if types[index].Code == code {
			return &types[index]
		}
	}
	return nil
}

type CreateDTO struct {
	DictType  string `json:"dictType"`
	ItemValue string `json:"itemValue"`
	ItemLabel string `json:"itemLabel"`
	Color     string `json:"color"`
	Sort      *int   `json:"sort"`
	Status    *int   `json:"status"`
	Remark    string `json:"remark"`
}

type UpdateDTO struct {
	ItemLabel string `json:"itemLabel"`
	Color     string `json:"color"`
	Sort      *int   `json:"sort"`
	Status    *int   `json:"status"`
	Remark    string `json:"remark"`
}

type QueryDTO struct {
	DictType        string `json:"dictType"`
	Keyword         string `json:"keyword"`
	IncludeDisabled *bool  `json:"includeDisabled"`
}

type TypeVO struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Count       int64  `json:"count"`
}

type ItemVO struct {
	ID         api.ID   `json:"id"`
	DictType   string   `json:"dictType"`
	ItemValue  string   `json:"itemValue"`
	ItemLabel  string   `json:"itemLabel"`
	Color      *string  `json:"color"`
	Sort       int      `json:"sort"`
	Status     int8     `json:"status"`
	IsSystem   bool     `json:"isSystem"`
	Remark     *string  `json:"remark"`
	CreateTime api.Time `json:"createTime"`
}

type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Types(ctx context.Context) ([]TypeVO, error) {
	out := make([]TypeVO, 0, len(types))
	for _, item := range types {
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.SysDictItem{}).
			Where("dict_type = ?", item.Code).Count(&count).Error; err != nil {
			return nil, err
		}
		out = append(out, TypeVO{Type: item.Code, Label: item.Label, Description: item.Description, Count: count})
	}
	return out, nil
}

func (s *Service) Items(ctx context.Context, query QueryDTO) ([]ItemVO, error) {
	info := typeOf(query.DictType)
	if info == nil {
		return nil, appErrors.New(appErrors.DictTypeInvalid)
	}
	q := s.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("dict_type = ?", info.Code)
	if query.IncludeDisabled == nil || !*query.IncludeDisabled {
		q = q.Where("status = 1")
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(item_label LIKE ? OR item_value LIKE ?)", like, like)
	}
	var rows []model.SysDictItem
	if err := q.Order("sort ASC").Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ItemVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toVO(row))
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO) (int64, error) {
	info := typeOf(dto.DictType)
	if info == nil {
		return 0, appErrors.New(appErrors.DictTypeInvalid)
	}
	label := strings.TrimSpace(dto.ItemLabel)
	value := strings.TrimSpace(dto.ItemValue)
	if value == "" {
		value = label
	}
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.SysDictItem{}).
		Where("dict_type = ? AND item_value = ?", info.Code, value).Count(&count).Error; err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, appErrors.New(appErrors.DictValueExists)
	}
	sortValue := 0
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	status := int8(1)
	if dto.Status != nil {
		status = int8(*dto.Status)
	}
	row := model.SysDictItem{
		DictType: info.Code, ItemValue: value, ItemLabel: label, Color: normalizeColor(dto.Color),
		Sort: sortValue, Status: status, IsSystem: 0, Remark: trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (s *Service) Update(ctx context.Context, id int64, dto UpdateDTO) error {
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	sortValue := existing.Sort
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	status := existing.Status
	if dto.Status != nil {
		status = int8(*dto.Status)
	}
	result := s.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("id = ?", id).Updates(map[string]any{
		"item_label": strings.TrimSpace(dto.ItemLabel), "color": normalizeColor(dto.Color),
		"sort": sortValue, "status": status, "remark": trimToNull(dto.Remark),
	})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.DictItemNotFound)
	}
	return nil
}

func (s *Service) UpdateStatus(ctx context.Context, id int64, status int) error {
	if _, err := s.requireItem(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("id = ?", id).
		Update("status", status).Error
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsSystem == 1 {
		return appErrors.New(appErrors.DictSystemReadonly)
	}
	return s.db.WithContext(ctx).Model(&model.SysDictItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) requireItem(ctx context.Context, id int64) (model.SysDictItem, error) {
	var rows []model.SysDictItem
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.SysDictItem{}, err
	}
	if len(rows) == 0 {
		return model.SysDictItem{}, appErrors.New(appErrors.DictItemNotFound)
	}
	return rows[0], nil
}

func toVO(row model.SysDictItem) ItemVO {
	return ItemVO{
		ID: api.ID(row.ID), DictType: row.DictType, ItemValue: row.ItemValue, ItemLabel: row.ItemLabel,
		Color: row.Color, Sort: row.Sort, Status: row.Status, IsSystem: row.IsSystem == 1,
		Remark: row.Remark, CreateTime: api.Time{Time: row.CreateTime},
	}
}

func normalizeColor(color string) *string {
	if strings.TrimSpace(color) == "" {
		return nil
	}
	value := strings.ToUpper(strings.TrimSpace(color))
	return &value
}

func trimToNull(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	v := strings.TrimSpace(value)
	return &v
}

var _ = time.Now

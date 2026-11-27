package asset

import (
	"context"
	"strings"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type CategoryService struct{ db *gorm.DB }

func NewCategoryService(db *gorm.DB) *CategoryService { return &CategoryService{db: db} }

func (s *CategoryService) Tree(ctx context.Context) ([]CategoryVO, error) {
	var rows []model.AssetCategory
	if err := s.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	children := map[int64][]model.AssetCategory{}
	for _, row := range rows {
		parent := row.ParentID
		children[parent] = append(children[parent], row)
	}
	roots := children[0]
	out := make([]CategoryVO, 0, len(roots))
	visited := map[int64]bool{}
	for _, row := range roots {
		out = append(out, categoryVO(row, children, visited))
	}
	return out, nil
}

func (s *CategoryService) Create(ctx context.Context, dto CategoryCreateDTO) (int64, error) {
	parentID := int64(0)
	if dto.ParentID != nil {
		parentID = int64(*dto.ParentID)
	}
	var parent *model.AssetCategory
	if parentID > 0 {
		var rows []model.AssetCategory
		if err := s.db.WithContext(ctx).Where("id = ?", parentID).Limit(1).Find(&rows).Error; err != nil {
			return 0, err
		}
		if len(rows) == 0 {
			return 0, appErrors.New(appErrors.CategoryNotFound)
		}
		parent = &rows[0]
	}
	code := trimToNull(dto.Code)
	if code != nil {
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.AssetCategory{}).
			Where("code = ?", *code).Count(&count).Error; err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, appErrors.New(appErrors.CategoryCodeExists)
		}
	}
	categoryID := id.Next()
	level := int8(1)
	pathValue := "/" + itoa64(categoryID) + "/"
	if parent != nil {
		level = parent.Level + 1
		pathValue = parent.Path + itoa64(categoryID) + "/"
	}
	sortValue := 0
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	category := model.AssetCategory{
		Base: model.Base{ID: categoryID}, ParentID: parentID, Name: strings.TrimSpace(dto.Name),
		Code: code, Icon: trimToNull(dto.Icon), Sort: sortValue, Remark: trimToNull(dto.Remark),
		Level: level, Path: pathValue,
	}
	if err := s.db.WithContext(ctx).Create(&category).Error; err != nil {
		return 0, err
	}
	return categoryID, nil
}

func (s *CategoryService) Update(ctx context.Context, categoryID int64, dto CategoryUpdateDTO) error {
	var rows []model.AssetCategory
	if err := s.db.WithContext(ctx).Where("id = ?", categoryID).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.CategoryNotFound)
	}
	code := trimToNull(dto.Code)
	if code != nil {
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.AssetCategory{}).
			Where("code = ? AND id <> ?", *code, categoryID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return appErrors.New(appErrors.CategoryCodeExists)
		}
	}
	sortValue := 0
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	return s.db.WithContext(ctx).Model(&model.AssetCategory{}).Where("id = ?", categoryID).Updates(map[string]any{
		"name": strings.TrimSpace(dto.Name), "code": code, "icon": trimToNull(dto.Icon),
		"sort": sortValue, "remark": trimToNull(dto.Remark),
	}).Error
}

func (s *CategoryService) Delete(ctx context.Context, categoryID int64) error {
	var rows []model.AssetCategory
	if err := s.db.WithContext(ctx).Where("id = ?", categoryID).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.CategoryNotFound)
	}
	var children int64
	if err := s.db.WithContext(ctx).Model(&model.AssetCategory{}).
		Where("parent_id = ?", categoryID).Count(&children).Error; err != nil {
		return err
	}
	if children > 0 {
		return appErrors.New(appErrors.CategoryHasChildren)
	}
	var items int64
	if err := s.db.WithContext(ctx).Model(&model.AssetItem{}).
		Where("category_id = ?", categoryID).Count(&items).Error; err != nil {
		return err
	}
	if items > 0 {
		return appErrors.New(appErrors.CategoryInUse)
	}
	return s.db.WithContext(ctx).Model(&model.AssetCategory{}).Where("id = ?", categoryID).
		Update("deleted", 1).Error
}

func categoryVO(row model.AssetCategory, children map[int64][]model.AssetCategory, visited map[int64]bool) CategoryVO {
	vo := CategoryVO{
		ID: apiID(row.ID), ParentID: apiID(row.ParentID), Name: row.Name, Code: row.Code,
		Level: row.Level, Path: row.Path, Icon: row.Icon, Sort: row.Sort, Remark: row.Remark,
		Children: []CategoryVO{},
	}
	if visited[row.ID] {
		return vo
	}
	visited[row.ID] = true
	for _, child := range children[row.ID] {
		vo.Children = append(vo.Children, categoryVO(child, children, visited))
	}
	return vo
}

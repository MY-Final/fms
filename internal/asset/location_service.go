package asset

import (
	"context"
	"strings"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type LocationService struct{ db *gorm.DB }

func NewLocationService(db *gorm.DB) *LocationService { return &LocationService{db: db} }

func (s *LocationService) Tree(ctx context.Context) ([]LocationVO, error) {
	var rows []model.AssetLocation
	if err := s.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	children := map[int64][]model.AssetLocation{}
	for _, row := range rows {
		children[row.ParentID] = append(children[row.ParentID], row)
	}
	out := make([]LocationVO, 0, len(children[0]))
	visited := map[int64]bool{}
	for _, row := range children[0] {
		out = append(out, locationVO(row, children, visited))
	}
	return out, nil
}

func (s *LocationService) Create(ctx context.Context, dto LocationCreateDTO) (int64, error) {
	parentID := int64(0)
	if dto.ParentID != nil {
		parentID = int64(*dto.ParentID)
	}
	var parent *model.AssetLocation
	if parentID > 0 {
		var rows []model.AssetLocation
		if err := s.db.WithContext(ctx).Where("id = ?", parentID).Limit(1).Find(&rows).Error; err != nil {
			return 0, err
		}
		if len(rows) == 0 {
			return 0, appErrors.New(appErrors.LocationNotFound)
		}
		parent = &rows[0]
	}
	locationID := id.Next()
	level := int8(1)
	pathValue := "/" + itoa64(locationID) + "/"
	if parent != nil {
		level = parent.Level + 1
		pathValue = parent.Path + itoa64(locationID) + "/"
	}
	sortValue := 0
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	location := model.AssetLocation{
		Base: model.Base{ID: locationID}, ParentID: parentID, Name: strings.TrimSpace(dto.Name),
		Level: level, Path: pathValue, Sort: sortValue, Remark: trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&location).Error; err != nil {
		return 0, err
	}
	return locationID, nil
}

func (s *LocationService) Update(ctx context.Context, locationID int64, dto LocationUpdateDTO) error {
	var rows []model.AssetLocation
	if err := s.db.WithContext(ctx).Where("id = ?", locationID).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.LocationNotFound)
	}
	sortValue := 0
	if dto.Sort != nil {
		sortValue = *dto.Sort
	}
	return s.db.WithContext(ctx).Model(&model.AssetLocation{}).Where("id = ?", locationID).
		Updates(map[string]any{"name": strings.TrimSpace(dto.Name), "sort": sortValue,
			"remark": trimToNull(dto.Remark)}).Error
}

func (s *LocationService) Delete(ctx context.Context, locationID int64) error {
	var rows []model.AssetLocation
	if err := s.db.WithContext(ctx).Where("id = ?", locationID).Limit(1).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 {
		return appErrors.New(appErrors.LocationNotFound)
	}
	var children int64
	if err := s.db.WithContext(ctx).Model(&model.AssetLocation{}).
		Where("parent_id = ?", locationID).Count(&children).Error; err != nil {
		return err
	}
	if children > 0 {
		return appErrors.New(appErrors.LocationHasChildren)
	}
	var items int64
	if err := s.db.WithContext(ctx).Model(&model.AssetItem{}).
		Where("location_id = ?", locationID).Count(&items).Error; err != nil {
		return err
	}
	if items > 0 {
		return appErrors.New(appErrors.LocationInUse)
	}
	return s.db.WithContext(ctx).Model(&model.AssetLocation{}).Where("id = ?", locationID).
		Update("deleted", 1).Error
}

func locationVO(row model.AssetLocation, children map[int64][]model.AssetLocation, visited map[int64]bool) LocationVO {
	vo := LocationVO{
		ID: apiID(row.ID), ParentID: apiID(row.ParentID), Name: row.Name,
		Level: row.Level, Path: row.Path, Sort: row.Sort, Remark: row.Remark,
		Children: []LocationVO{},
	}
	if visited[row.ID] {
		return vo
	}
	visited[row.ID] = true
	for _, child := range children[row.ID] {
		vo.Children = append(vo.Children, locationVO(child, children, visited))
	}
	return vo
}

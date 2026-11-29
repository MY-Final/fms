package shopping

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/asset"
	"fms-go/internal/common/actor"
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/scope"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CreateDTO struct {
	Name       string           `json:"name"`
	CategoryID *api.ID          `json:"categoryId"`
	Quantity   *decimal.Decimal `json:"quantity"`
	Unit       string           `json:"unit"`
	AssetID    *api.ID          `json:"assetId"`
	Source     string           `json:"source"`
	Remark     string           `json:"remark"`
}

type UpdateDTO struct {
	Name       string           `json:"name"`
	CategoryID *api.ID          `json:"categoryId"`
	Quantity   *decimal.Decimal `json:"quantity"`
	Unit       string           `json:"unit"`
	Remark     string           `json:"remark"`
}

type QueryDTO struct {
	Status     string    `json:"status"`
	Keyword    string    `json:"keyword"`
	CategoryID *api.ID   `json:"categoryId"`
	FromDate   *api.Date `json:"fromDate"`
	ToDate     *api.Date `json:"toDate"`
}

type StatusDTO struct {
	Status string `json:"status"`
}

type StockInDTO struct {
	Quantity  *decimal.Decimal `json:"quantity"`
	UnitPrice *decimal.Decimal `json:"unitPrice"`
}

type ItemVO struct {
	ID           api.ID      `json:"id"`
	Name         string      `json:"name"`
	CategoryID   api.ID      `json:"categoryId"`
	CategoryName *string     `json:"categoryName"`
	Quantity     api.Decimal `json:"quantity"`
	Unit         string      `json:"unit"`
	Status       string      `json:"status"`
	Source       string      `json:"source"`
	AssetID      *api.ID     `json:"assetId"`
	StockedIn    bool        `json:"stockedIn"`
	PurchasedAt  *api.Time   `json:"purchasedAt"`
	Remark       *string     `json:"remark"`
	CreateTime   api.Time    `json:"createTime"`
	UpdateTime   api.Time    `json:"updateTime"`
}

type SuggestionVO struct {
	AssetID      api.ID       `json:"assetId"`
	Name         string       `json:"name"`
	CategoryID   api.ID       `json:"categoryId"`
	CategoryName *string      `json:"categoryName"`
	Quantity     api.Decimal  `json:"quantity"`
	WarnQuantity *api.Decimal `json:"warnQuantity"`
	Unit         string       `json:"unit"`
	ExpireDate   *api.Date    `json:"expireDate"`
	LowStock     bool         `json:"lowStock"`
	Expiring     bool         `json:"expiring"`
}

type Service struct {
	db    *gorm.DB
	items *asset.ItemService
}

func NewService(db *gorm.DB, items *asset.ItemService) *Service {
	return &Service{db: db, items: items}
}

func (s *Service) List(ctx context.Context, query QueryDTO) ([]ItemVO, error) {
	q := s.db.WithContext(ctx).Model(&model.ShoppingItem{})
	if status := strings.TrimSpace(query.Status); status != "" {
		status = strings.ToUpper(status)
		if status != "TODO" && status != "DONE" {
			return nil, appErrors.New(appErrors.ShoppingStatusInvalid)
		}
		q = q.Where("status = ?", status)
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("(name LIKE ? OR remark LIKE ?)", like, like)
	}
	if query.CategoryID != nil && *query.CategoryID > 0 {
		q = q.Where("category_id = ?", int64(*query.CategoryID))
	}
	if query.FromDate != nil {
		q = q.Where("create_time >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("create_time < ?", query.ToDate.Time.AddDate(0, 0, 1))
	}
	q = q.Order("CASE WHEN status = 'TODO' THEN 0 ELSE 1 END").Order("create_time DESC").Limit(500)
	var rows []model.ShoppingItem
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return s.toVOs(ctx, rows)
}

func (s *Service) Suggestions(ctx context.Context, session *cauth.Session) ([]SuggestionVO, error) {
	today := time.Now()
	deadline := today.AddDate(0, 0, 7)
	q := s.db.WithContext(ctx).Model(&model.AssetItem{}).
		Where("kind = ?", "CONSUMABLE").
		Where("status NOT IN ?", []string{"SOLD", "SCRAPPED", "LOST"}).
		Where("((warn_quantity IS NOT NULL AND quantity <= warn_quantity) OR (expire_date BETWEEN ? AND ?))",
			today, deadline)
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("(owner_user_id = ? OR create_by = ?)", session.UserID, session.UserID)
	}
	var queued []model.ShoppingItem
	if err := s.db.WithContext(ctx).Where("status = ? AND asset_id IS NOT NULL", "TODO").
		Select("asset_id").Find(&queued).Error; err != nil {
		return nil, err
	}
	queuedIDs := make([]int64, 0, len(queued))
	for _, row := range queued {
		if row.AssetID != nil {
			queuedIDs = append(queuedIDs, *row.AssetID)
		}
	}
	if len(queuedIDs) > 0 {
		q = q.Where("id NOT IN ?", queuedIDs)
	}
	var assets []model.AssetItem
	if err := q.Order("expire_date ASC").Order("quantity ASC").Order("id DESC").Limit(30).
		Find(&assets).Error; err != nil {
		return nil, err
	}
	categoryNames, err := s.categoryNames(ctx, assets)
	if err != nil {
		return nil, err
	}
	out := make([]SuggestionVO, 0, len(assets))
	for _, item := range assets {
		lowStock := item.WarnQuantity.Valid && item.Quantity.LessThanOrEqual(item.WarnQuantity.Decimal)
		expiring := item.ExpireDate != nil && !item.ExpireDate.Before(today) && !item.ExpireDate.After(deadline)
		out = append(out, SuggestionVO{
			AssetID: api.ID(item.ID), Name: item.Name, CategoryID: api.ID(item.CategoryID),
			CategoryName: categoryNames[item.CategoryID], Quantity: api.Dec(item.Quantity),
			WarnQuantity: api.DecNull(item.WarnQuantity), Unit: item.Unit,
			ExpireDate: datePtr(item.ExpireDate), LowStock: lowStock, Expiring: expiring,
		})
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, dto CreateDTO, session *cauth.Session) (int64, error) {
	name := strings.TrimSpace(dto.Name)
	categoryID, err := s.validateCategory(ctx, dto.CategoryID)
	if err != nil {
		return 0, err
	}
	quantity := decimal.NewFromInt(1)
	if dto.Quantity != nil {
		quantity = *dto.Quantity
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return 0, appErrors.New(appErrors.ShoppingQuantityInvalid)
	}
	source := strings.ToUpper(strings.TrimSpace(dto.Source))
	if source == "" {
		source = "MANUAL"
	}
	if source != "MANUAL" && source != "LOW_STOCK" && source != "EXPIRING" {
		return 0, appErrors.New(appErrors.ShoppingSourceInvalid)
	}
	var assetID *int64
	if dto.AssetID != nil && *dto.AssetID > 0 {
		item, err := s.visibleAsset(ctx, int64(*dto.AssetID), session)
		if err != nil {
			return 0, err
		}
		if item.Kind != "CONSUMABLE" {
			return 0, appErrors.New(appErrors.AssetRestockDurable)
		}
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.ShoppingItem{}).
			Where("status = ? AND asset_id = ?", "TODO", item.ID).Count(&count).Error; err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, appErrors.New(appErrors.ShoppingItemExists)
		}
		assetID = &item.ID
	}
	item := model.ShoppingItem{
		Name: name, CategoryID: categoryID, Quantity: quantity, Unit: normalizeUnit(dto.Unit),
		Status: "TODO", Source: source, AssetID: assetID, StockedIn: 0, Remark: trimToNull(dto.Remark),
	}
	if err := s.db.WithContext(ctx).Create(&item).Error; err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *Service) Update(ctx context.Context, id int64, dto UpdateDTO) error {
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	if existing.StockedIn == 1 {
		return appErrors.New(appErrors.ShoppingAlreadyStocked)
	}
	categoryID, err := s.validateCategory(ctx, dto.CategoryID)
	if err != nil {
		return err
	}
	quantity := existing.Quantity
	if dto.Quantity != nil {
		quantity = *dto.Quantity
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return appErrors.New(appErrors.ShoppingQuantityInvalid)
	}
	return s.db.WithContext(ctx).Model(&model.ShoppingItem{}).Where("id = ?", id).Updates(map[string]any{
		"name": strings.TrimSpace(dto.Name), "category_id": categoryID, "quantity": quantity,
		"unit": normalizeUnit(dto.Unit), "remark": trimToNull(dto.Remark),
	}).Error
}

func (s *Service) UpdateStatus(ctx context.Context, id int64, status string) error {
	status = strings.ToUpper(strings.TrimSpace(status))
	if status != "TODO" && status != "DONE" {
		return appErrors.New(appErrors.ShoppingStatusInvalid)
	}
	existing, err := s.requireItem(ctx, id)
	if err != nil {
		return err
	}
	if status == existing.Status {
		return nil
	}
	if status == "TODO" && existing.StockedIn == 1 {
		return appErrors.New(appErrors.ShoppingStockedRevert)
	}
	updates := map[string]any{"status": status}
	if status == "DONE" {
		now := time.Now()
		userID := actor.UserID(ctx)
		updates["purchased_at"] = now
		updates["purchased_by"] = userID
	} else {
		updates["purchased_at"] = nil
		updates["purchased_by"] = nil
	}
	return s.db.WithContext(ctx).Model(&model.ShoppingItem{}).Where("id = ?", id).Updates(updates).Error
}

// StockIn 购物清单入库 + 资产库存流水必须同事务。
func (s *Service) StockIn(ctx context.Context, id int64, quantity decimal.Decimal, unitPrice *decimal.Decimal,
	session *cauth.Session) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []model.ShoppingItem
		if err := tx.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return appErrors.New(appErrors.ShoppingItemNotFound)
		}
		item := rows[0]
		if item.Status != "DONE" {
			return appErrors.New(appErrors.ShoppingNotDone)
		}
		if item.AssetID == nil || *item.AssetID <= 0 {
			return appErrors.New(appErrors.ShoppingAssetMissing)
		}
		if item.StockedIn == 1 {
			return appErrors.New(appErrors.ShoppingAlreadyStocked)
		}
		if quantity.LessThanOrEqual(decimal.Zero) {
			return appErrors.New(appErrors.ShoppingQuantityInvalid)
		}
		if err := s.items.RestockTx(ctx, tx, *item.AssetID, quantity, unitPrice, item.ID,
			"购物清单入库："+item.Name, session); err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(&model.ShoppingItem{}).Where("id = ?", id).
			Updates(map[string]any{"stocked_in": 1, "stocked_at": time.Now()}).Error
	})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if _, err := s.requireItem(ctx, id); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.ShoppingItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *Service) requireItem(ctx context.Context, id int64) (model.ShoppingItem, error) {
	var rows []model.ShoppingItem
	if err := s.db.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return model.ShoppingItem{}, err
	}
	if len(rows) == 0 {
		return model.ShoppingItem{}, appErrors.New(appErrors.ShoppingItemNotFound)
	}
	return rows[0], nil
}

func (s *Service) visibleAsset(ctx context.Context, id int64, session *cauth.Session) (model.AssetItem, error) {
	q := s.db.WithContext(ctx).Model(&model.AssetItem{}).Where("id = ?", id)
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("(owner_user_id = ? OR create_by = ?)", session.UserID, session.UserID)
	}
	var rows []model.AssetItem
	if err := q.Limit(1).Find(&rows).Error; err != nil {
		return model.AssetItem{}, err
	}
	if len(rows) == 0 {
		return model.AssetItem{}, appErrors.New(appErrors.AssetNotFound)
	}
	return rows[0], nil
}

func (s *Service) validateCategory(ctx context.Context, id *api.ID) (int64, error) {
	if id == nil || *id <= 0 {
		return 0, nil
	}
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.AssetCategory{}).Where("id = ?", int64(*id)).
		Count(&count).Error; err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, appErrors.New(appErrors.CategoryNotFound)
	}
	return int64(*id), nil
}

func (s *Service) toVOs(ctx context.Context, rows []model.ShoppingItem) ([]ItemVO, error) {
	if len(rows) == 0 {
		return []ItemVO{}, nil
	}
	ids := make([]int64, 0)
	for _, row := range rows {
		if row.CategoryID > 0 {
			ids = append(ids, row.CategoryID)
		}
	}
	categoryNames := map[int64]string{}
	if len(ids) > 0 {
		var categories []model.AssetCategory
		if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&categories).Error; err != nil {
			return nil, err
		}
		for _, category := range categories {
			categoryNames[category.ID] = category.Name
		}
	}
	out := make([]ItemVO, 0, len(rows))
	for _, row := range rows {
		var categoryName *string
		if name, ok := categoryNames[row.CategoryID]; ok {
			categoryName = &name
		}
		out = append(out, ItemVO{
			ID: api.ID(row.ID), Name: row.Name, CategoryID: api.ID(row.CategoryID),
			CategoryName: categoryName, Quantity: api.Dec(row.Quantity), Unit: row.Unit, Status: row.Status,
			Source: row.Source, AssetID: idPtr(row.AssetID), StockedIn: row.StockedIn == 1,
			PurchasedAt: timePtr(row.PurchasedAt), Remark: row.Remark,
			CreateTime: api.Time{Time: row.CreateTime}, UpdateTime: api.Time{Time: row.UpdateTime},
		})
	}
	return out, nil
}

func (s *Service) categoryNames(ctx context.Context, assets []model.AssetItem) (map[int64]*string, error) {
	ids := make([]int64, 0)
	for _, item := range assets {
		if item.CategoryID > 0 {
			ids = append(ids, item.CategoryID)
		}
	}
	out := map[int64]*string{}
	if len(ids) == 0 {
		return out, nil
	}
	var categories []model.AssetCategory
	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&categories).Error; err != nil {
		return nil, err
	}
	for _, category := range categories {
		name := category.Name
		out[category.ID] = &name
	}
	return out, nil
}

func nullDecimal(value decimal.NullDecimal) *decimal.Decimal {
	if !value.Valid {
		return nil
	}
	v := value.Decimal
	return &v
}

func idPtr(value *int64) *api.ID {
	if value == nil {
		return nil
	}
	id := api.ID(*value)
	return &id
}

func datePtr(value *time.Time) *api.Date {
	if value == nil {
		return nil
	}
	d := api.Date{Time: *value}
	return &d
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

func normalizeUnit(unit string) string {
	if strings.TrimSpace(unit) == "" {
		return "个"
	}
	return strings.TrimSpace(unit)
}

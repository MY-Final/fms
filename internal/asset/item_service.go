package asset

import (
	"context"
	"strings"
	"time"

	"fms-go/internal/common/actor"
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/scope"
	"fms-go/internal/model"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ItemService struct {
	db *gorm.DB
}

func NewItemService(db *gorm.DB) *ItemService { return &ItemService{db: db} }

func (s *ItemService) Page(ctx context.Context, page api.PageQuery, query AssetItemQueryDTO,
	session *cauth.Session) (api.PageResult[AssetItemVO], error) {
	q := s.scoped(ctx, session)
	keyword := strings.TrimSpace(query.Keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		pinyinKey := strings.ToLower(keyword)
		q = q.Where(`(name LIKE ? OR sn LIKE ? OR brand LIKE ? OR model LIKE ? OR spec LIKE ?
			OR search_pinyin LIKE ? OR search_initials LIKE ?)`,
			like, like, like, like, like, "%"+pinyinKey+"%", "%"+pinyinKey+"%")
	}
	if query.CategoryID != nil && *query.CategoryID > 0 {
		q = q.Where("category_id = ?", int64(*query.CategoryID))
	}
	if query.LocationID != nil && *query.LocationID > 0 {
		q = q.Where("location_id = ?", int64(*query.LocationID))
	}
	if validKind(query.Kind) {
		q = q.Where("kind = ?", query.Kind)
	}
	if validStatus(query.Status) {
		q = q.Where("status = ?", query.Status)
	}
	if query.FromDate != nil {
		q = q.Where("purchase_date >= ?", query.FromDate.Time)
	}
	if query.ToDate != nil {
		q = q.Where("purchase_date <= ?", query.ToDate.Time)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return api.PageResult[AssetItemVO]{}, err
	}
	q = applyItemSort(q, query.SortBy, query.SortOrder)
	var items []model.AssetItem
	if err := q.Offset(int(page.Offset())).Limit(int(page.Size)).Find(&items).Error; err != nil {
		return api.PageResult[AssetItemVO]{}, err
	}
	vos, err := s.toVOs(ctx, items)
	if err != nil {
		return api.PageResult[AssetItemVO]{}, err
	}
	return api.NewPageResult(vos, total, page.Current, page.Size), nil
}

func (s *ItemService) Detail(ctx context.Context, id int64, session *cauth.Session) (AssetItemVO, error) {
	item, err := s.requireItem(ctx, id, session)
	if err != nil {
		return AssetItemVO{}, err
	}
	vos, err := s.toVOs(ctx, []model.AssetItem{item})
	if err != nil {
		return AssetItemVO{}, err
	}
	return vos[0], nil
}

func (s *ItemService) Stats(ctx context.Context, session *cauth.Session) (AssetStatsVO, error) {
	q := s.scoped(ctx, session)
	var totalCount int64
	if err := q.Count(&totalCount).Error; err != nil {
		return AssetStatsVO{}, err
	}
	var totalValue decimal.Decimal
	if err := s.scoped(ctx, session).Select("COALESCE(SUM(purchase_price), 0)").Scan(&totalValue).Error; err != nil {
		return AssetStatsVO{}, err
	}
	today := time.Now()
	var expiringCount int64
	if err := s.scoped(ctx, session).Where("expire_date >= ? AND expire_date <= ?",
		today, today.AddDate(0, 0, 7)).Count(&expiringCount).Error; err != nil {
		return AssetStatsVO{}, err
	}
	var lentCount int64
	if err := s.scoped(ctx, session).Where("status = ?", "LENT").Count(&lentCount).Error; err != nil {
		return AssetStatsVO{}, err
	}
	return AssetStatsVO{
		TotalCount: totalCount, TotalValue: api.Dec(totalValue),
		ExpiringCount: expiringCount, LentCount: lentCount,
	}, nil
}

func (s *ItemService) Create(ctx context.Context, dto AssetItemCreateDTO, session *cauth.Session) (int64, error) {
	if !validKind(dto.Kind) {
		return 0, appErrors.New(appErrors.AssetKindInvalid)
	}
	status, err := normalizeStatus(dto.Status)
	if err != nil {
		return 0, err
	}
	categoryID, err := s.validateCategory(ctx, dto.CategoryID)
	if err != nil {
		return 0, err
	}
	locationID, err := s.validateLocation(ctx, dto.LocationID)
	if err != nil {
		return 0, err
	}
	quantity, err := normalizeQuantity(dto.Kind, dto.Quantity, decimal.NewFromInt(1))
	if err != nil {
		return 0, err
	}
	item := model.AssetItem{
		Kind:            dto.Kind,
		Name:            strings.TrimSpace(dto.Name),
		CategoryID:      categoryID,
		LocationID:      locationID,
		Brand:           trimToNull(dto.Brand),
		Model:           trimToNull(dto.Model),
		Spec:            trimToNull(dto.Spec),
		Barcode:         trimToNull(dto.Barcode),
		SN:              trimToNull(dto.SN),
		Unit:            normalizeUnit(dto.Unit),
		Quantity:        quantity,
		WarnQuantity:    nullDecimal(dto.WarnQuantity),
		PurchaseDate:    timePtr(dto.PurchaseDate),
		PurchasePrice:   nullDecimal(dto.PurchasePrice),
		Currency:        normalizeCurrency(dto.Currency),
		PurchaseChannel: trimToNull(dto.PurchaseChannel),
		CurrentValue:    nullDecimal(dto.CurrentValue),
		WarrantyEnd:     timePtr(dto.WarrantyEnd),
		ExpireDate:      timePtr(dto.ExpireDate),
		Status:          status,
		Tags:            trimToNull(dto.Tags),
		Remark:          trimToNull(dto.Remark),
		Version:         0,
	}
	item.SearchPinyin = strPtr(FullPinyin(searchSource(dto.Name, dto.Brand, dto.Model, dto.Spec)))
	item.SearchInitials = strPtr(Initials(searchSource(dto.Name, dto.Brand, dto.Model, dto.Spec)))
	item.OwnerUserID = &session.UserID
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&item).Error; err != nil {
			return err
		}
		return s.writeLogTx(ctx, tx, item, "IN", quantity, decimal.Zero, quantity, nil, &status,
			decimalPtrFromNull(item.PurchasePrice), nil, nil, strPtr("创建资产"))
	})
	if err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *ItemService) Update(ctx context.Context, id int64, dto AssetItemUpdateDTO, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	status := existing.Status
	if strings.TrimSpace(dto.Status) != "" {
		status, err = normalizeStatus(dto.Status)
		if err != nil {
			return err
		}
	}
	categoryID, err := s.validateCategory(ctx, dto.CategoryID)
	if err != nil {
		return err
	}
	locationID, err := s.validateLocation(ctx, dto.LocationID)
	if err != nil {
		return err
	}
	quantity := existing.Quantity
	if existing.Kind != "DURABLE" && dto.Quantity != nil {
		quantity = *dto.Quantity
	}
	if quantity.IsNegative() {
		return appErrors.New(appErrors.AssetQuantityInvalid)
	}
	if existing.Kind == "DURABLE" {
		quantity = decimal.NewFromInt(1)
	}
	pinyin := FullPinyin(searchSource(dto.Name, dto.Brand, dto.Model, dto.Spec))
	initials := Initials(searchSource(dto.Name, dto.Brand, dto.Model, dto.Spec))
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.AssetItem{}).
			Where("id = ? AND version = ?", id, existing.Version).
			Updates(map[string]any{
				"name":             strings.TrimSpace(dto.Name),
				"category_id":      categoryID,
				"location_id":      locationID,
				"brand":            trimToNull(dto.Brand),
				"model":            trimToNull(dto.Model),
				"spec":             trimToNull(dto.Spec),
				"search_pinyin":    pinyin,
				"search_initials":  initials,
				"barcode":          trimToNull(dto.Barcode),
				"sn":               trimToNull(dto.SN),
				"unit":             normalizeUnit(dto.Unit),
				"quantity":         quantity,
				"warn_quantity":    nullDecimal(dto.WarnQuantity),
				"purchase_date":    timePtr(dto.PurchaseDate),
				"purchase_price":   nullDecimal(dto.PurchasePrice),
				"current_value":    nullDecimal(dto.CurrentValue),
				"currency":         normalizeCurrency(dto.Currency),
				"purchase_channel": trimToNull(dto.PurchaseChannel),
				"warranty_end":     timePtr(dto.WarrantyEnd),
				"expire_date":      timePtr(dto.ExpireDate),
				"status":           status,
				"tags":             trimToNull(dto.Tags),
				"remark":           trimToNull(dto.Remark),
				"version":          gorm.Expr("version + 1"),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return appErrors.New(appErrors.AssetConflict)
		}
		if !quantity.Equal(existing.Quantity) {
			if err := s.writeLogTx(ctx, tx, existing, "ADJUST", quantity.Sub(existing.Quantity), existing.Quantity,
				quantity, &existing.Status, &status, nil, nil, nil, strPtr("修改数量")); err != nil {
				return err
			}
		}
		if status != existing.Status {
			if err := s.writeLogTx(ctx, tx, existing, "STATUS", decimal.Zero, quantity, quantity,
				&existing.Status, &status, nil, nil, nil, trimToNull(dto.Remark)); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

func (s *ItemService) UpdateStatus(ctx context.Context, id int64, dto AssetStatusUpdateDTO, session *cauth.Session) error {
	existing, err := s.requireItem(ctx, id, session)
	if err != nil {
		return err
	}
	if !validStatus(dto.Status) {
		return appErrors.New(appErrors.AssetStatusInvalid)
	}
	if dto.Status == existing.Status {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.AssetItem{}).
			Where("id = ? AND version = ?", id, existing.Version).
			Updates(map[string]any{"status": dto.Status, "version": gorm.Expr("version + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return appErrors.New(appErrors.AssetConflict)
		}
		return s.writeLogTx(ctx, tx, existing, "STATUS", decimal.Zero, existing.Quantity, existing.Quantity,
			&existing.Status, &dto.Status, nil, nil, nil, trimToNull(dto.Remark))
	})
}

func (s *ItemService) Restock(ctx context.Context, id int64, quantity decimal.Decimal, unitPrice *decimal.Decimal,
	refID int64, remark string, session *cauth.Session) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.RestockTx(ctx, tx, id, quantity, unitPrice, refID, remark, session)
	})
}

// RestockTx 让购物清单入库与库存流水处于同一个事务。
func (s *ItemService) RestockTx(ctx context.Context, tx *gorm.DB, id int64, quantity decimal.Decimal,
	unitPrice *decimal.Decimal, refID int64, remark string, session *cauth.Session) error {
	existing, err := s.requireItemTx(ctx, tx, id, session)
	if err != nil {
		return err
	}
	if existing.Kind != "CONSUMABLE" {
		return appErrors.New(appErrors.AssetRestockDurable)
	}
	if quantity.LessThanOrEqual(decimal.Zero) {
		return appErrors.New(appErrors.AssetQuantityInvalid)
	}
	before := existing.Quantity
	after := before.Add(quantity)
	afterStatus := existing.Status
	if existing.Status == "DEPLETED" {
		afterStatus = "IN_USE"
	}
	result := tx.WithContext(ctx).Model(&model.AssetItem{}).
		Where("id = ? AND version = ?", id, existing.Version).
		Updates(map[string]any{
			"quantity": after, "status": afterStatus, "version": gorm.Expr("version + 1"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.AssetConflict)
	}
	refType := "SHOPPING"
	return s.writeLogTx(ctx, tx, existing, "IN", quantity, before, after, &existing.Status, &afterStatus,
		unitPrice, &refType, &refID, trimToNull(remark))
}

func (s *ItemService) requireItemTx(ctx context.Context, tx *gorm.DB, id int64, session *cauth.Session) (model.AssetItem, error) {
	q := tx.WithContext(ctx).Model(&model.AssetItem{})
	if session != nil && session.TenantID != nil &&
		scope.SelfOnly(ctx, s.db, *session.TenantID, session.UserID, session.PlatformAdmin) {
		q = q.Where("(owner_user_id = ? OR create_by = ?)", session.UserID, session.UserID)
	}
	var items []model.AssetItem
	if err := q.Where("id = ?", id).Limit(1).Find(&items).Error; err != nil {
		return model.AssetItem{}, err
	}
	if len(items) == 0 {
		return model.AssetItem{}, appErrors.New(appErrors.AssetNotFound)
	}
	return items[0], nil
}

func (s *ItemService) Delete(ctx context.Context, id int64, session *cauth.Session) error {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&model.AssetItem{}).Where("id = ?", id).Update("deleted", 1).Error
}

func (s *ItemService) Logs(ctx context.Context, id int64, session *cauth.Session) ([]StockLogVO, error) {
	if _, err := s.requireItem(ctx, id, session); err != nil {
		return nil, err
	}
	var logs []model.AssetStockLog
	if err := s.db.WithContext(ctx).Where("item_id = ?", id).
		Order("oper_time DESC").Limit(100).Find(&logs).Error; err != nil {
		return nil, err
	}
	out := make([]StockLogVO, 0, len(logs))
	for _, row := range logs {
		out = append(out, StockLogVO{
			ID: apiID(row.ID), BizType: row.BizType,
			ChangeQuantity: api.Dec(row.ChangeQuantity), BeforeQuantity: api.Dec(row.BeforeQuantity),
			AfterQuantity: api.Dec(row.AfterQuantity), BeforeStatus: row.BeforeStatus, AfterStatus: row.AfterStatus,
			OperUserID: apiIDPtr(row.OperUserID), OperTime: apiTime(row.OperTime), Remark: row.Remark,
		})
	}
	return out, nil
}

func (s *ItemService) scoped(ctx context.Context, session *cauth.Session) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.AssetItem{})
	if session != nil && scope.SelfOnly(ctx, s.db, tenantID(session), session.UserID, session.PlatformAdmin) {
		q = q.Where("(owner_user_id = ? OR create_by = ?)", session.UserID, session.UserID)
	}
	return q
}

func (s *ItemService) requireItem(ctx context.Context, id int64, session *cauth.Session) (model.AssetItem, error) {
	var items []model.AssetItem
	if err := s.scoped(ctx, session).Where("id = ?", id).Limit(1).Find(&items).Error; err != nil {
		return model.AssetItem{}, err
	}
	if len(items) == 0 {
		return model.AssetItem{}, appErrors.New(appErrors.AssetNotFound)
	}
	return items[0], nil
}

func (s *ItemService) validateCategory(ctx context.Context, id *api.ID) (int64, error) {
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

func (s *ItemService) validateLocation(ctx context.Context, id *api.ID) (int64, error) {
	if id == nil || *id <= 0 {
		return 0, nil
	}
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.AssetLocation{}).Where("id = ?", int64(*id)).
		Count(&count).Error; err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, appErrors.New(appErrors.LocationNotFound)
	}
	return int64(*id), nil
}

func (s *ItemService) toVOs(ctx context.Context, items []model.AssetItem) ([]AssetItemVO, error) {
	if len(items) == 0 {
		return []AssetItemVO{}, nil
	}
	categoryIDs := make([]int64, 0)
	locationIDs := make([]int64, 0)
	for _, item := range items {
		if item.CategoryID > 0 {
			categoryIDs = append(categoryIDs, item.CategoryID)
		}
		if item.LocationID > 0 {
			locationIDs = append(locationIDs, item.LocationID)
		}
	}
	categoryNames := map[int64]string{}
	if len(categoryIDs) > 0 {
		var rows []model.AssetCategory
		if err := s.db.WithContext(ctx).Where("id IN ?", categoryIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			categoryNames[row.ID] = row.Name
		}
	}
	locationNames := map[int64]string{}
	if len(locationIDs) > 0 {
		var rows []model.AssetLocation
		if err := s.db.WithContext(ctx).Where("id IN ?", locationIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			locationNames[row.ID] = row.Name
		}
	}
	out := make([]AssetItemVO, 0, len(items))
	for _, item := range items {
		out = append(out, AssetItemVO{
			ID: apiID(item.ID), AssetCode: item.AssetCode, Kind: item.Kind,
			CategoryID: apiID(item.CategoryID), CategoryName: optionalName(categoryNames, item.CategoryID),
			LocationID: apiID(item.LocationID), LocationName: optionalName(locationNames, item.LocationID),
			Name: item.Name, Brand: item.Brand, Model: item.Model, Spec: item.Spec,
			Barcode: item.Barcode, SN: item.SN, Unit: item.Unit, Quantity: api.Dec(item.Quantity),
			WarnQuantity: api.DecNull(item.WarnQuantity), PurchasePrice: api.DecNull(item.PurchasePrice),
			CurrentValue: api.DecNull(item.CurrentValue), Currency: item.Currency,
			PurchaseChannel: item.PurchaseChannel, PurchaseDate: apiDatePtr(item.PurchaseDate),
			WarrantyEnd: apiDatePtr(item.WarrantyEnd), ExpireDate: apiDatePtr(item.ExpireDate),
			Status: item.Status, Tags: item.Tags, Remark: item.Remark, CreateTime: apiTime(item.CreateTime),
		})
	}
	return out, nil
}

func (s *ItemService) writeLog(ctx context.Context, item model.AssetItem, bizType string, change, before, after decimal.Decimal,
	beforeStatus, afterStatus *string, unitPrice *decimal.Decimal, refType *string, refID *int64, remark *string) error {
	return s.writeLogTx(ctx, s.db, item, bizType, change, before, after, beforeStatus, afterStatus,
		unitPrice, refType, refID, remark)
}

func (s *ItemService) writeLogTx(ctx context.Context, tx *gorm.DB, item model.AssetItem, bizType string,
	change, before, after decimal.Decimal, beforeStatus, afterStatus *string, unitPrice *decimal.Decimal,
	refType *string, refID *int64, remark *string) error {
	row := model.AssetStockLog{
		ItemID: item.ID, BizType: bizType, ChangeQuantity: change,
		BeforeQuantity: before, AfterQuantity: after,
		BeforeStatus: beforeStatus, AfterStatus: afterStatus,
		OperUserID: pointerIfPositive(actorUserID(ctx)), OperTime: time.Now(),
		RefType: refType, RefID: refID, Remark: remark,
	}
	if unitPrice != nil {
		row.UnitPrice = decimal.NullDecimal{Decimal: *unitPrice, Valid: true}
		row.Amount = decimal.NullDecimal{Decimal: unitPrice.Mul(change), Valid: true}
	}
	return tx.WithContext(ctx).Create(&row).Error
}

func applyItemSort(q *gorm.DB, sortBy, sortOrder string) *gorm.DB {
	asc := strings.EqualFold(sortOrder, "asc")
	column := ""
	switch strings.TrimSpace(sortBy) {
	case "name":
		column = "name"
	case "purchasePrice":
		column = "purchase_price"
	case "purchaseDate":
		column = "purchase_date"
	case "quantity":
		column = "quantity"
	case "warrantyEnd":
		column = "warranty_end"
	case "expireDate":
		column = "expire_date"
	case "updateTime":
		column = "update_time"
	case "createTime":
		column = "create_time"
	}
	if column == "" {
		return q.Order("create_time DESC").Order("id DESC")
	}
	dir := "DESC"
	if asc {
		dir = "ASC"
	}
	return q.Order(column + " " + dir).Order("id DESC")
}

func nullDecimal(value *decimal.Decimal) decimal.NullDecimal {
	if value == nil {
		return decimal.NullDecimal{}
	}
	return decimal.NullDecimal{Decimal: *value, Valid: true}
}

func nullDecimalPtr(value decimal.NullDecimal) *decimal.Decimal {
	if !value.Valid {
		return nil
	}
	v := value.Decimal
	return &v
}

func decimalPtrFromNull(value decimal.NullDecimal) *decimal.Decimal {
	return nullDecimalPtr(value)
}

func timePtr(value *api.Date) *time.Time {
	if value == nil || value.IsZero() {
		return nil
	}
	t := value.Time
	return &t
}

func normalizeStatus(status string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(status))
	if value == "" {
		return "IN_USE", nil
	}
	if !validStatus(value) {
		return "", appErrors.New(appErrors.AssetStatusInvalid)
	}
	return value, nil
}

func normalizeQuantity(kind string, quantity *decimal.Decimal, fallback decimal.Decimal) (decimal.Decimal, error) {
	if kind == "DURABLE" {
		return decimal.NewFromInt(1), nil
	}
	value := fallback
	if quantity != nil {
		value = *quantity
	}
	if value.IsNegative() {
		return decimal.Zero, appErrors.New(appErrors.AssetQuantityInvalid)
	}
	return value, nil
}

func normalizeUnit(unit string) string {
	if strings.TrimSpace(unit) == "" {
		return "个"
	}
	return strings.TrimSpace(unit)
}

func normalizeCurrency(currency string) string {
	if strings.TrimSpace(currency) == "" {
		return "CNY"
	}
	return strings.TrimSpace(currency)
}

func searchSource(parts ...string) string {
	var builder strings.Builder
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			builder.WriteString(part)
			builder.WriteString(" ")
		}
	}
	return builder.String()
}

func optionalName(names map[int64]string, id int64) *string {
	if name, ok := names[id]; ok {
		return &name
	}
	return nil
}

func tenantID(session *cauth.Session) int64 {
	if session == nil || session.TenantID == nil {
		return 0
	}
	return *session.TenantID
}

func actorUserID(ctx context.Context) int64 {
	return actor.UserID(ctx)
}

func pointerIfPositive(v int64) *int64 {
	if v <= 0 {
		return nil
	}
	return &v
}

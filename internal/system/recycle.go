package system

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

type RecycleTable struct {
	Name         string
	Label        string
	TitleExpr    string
	SubtitleExpr string
	QueryPerm    string
	RestoreOrder int
}

var recycleTables = []RecycleTable{
	// 10: 基础分类 / 档案 / 字典（父级）
	{Name: "asset_category", Label: "资产分类", TitleExpr: "name", SubtitleExpr: "''", QueryPerm: "asset:category:query", RestoreOrder: 10},
	{Name: "asset_location", Label: "存放位置", TitleExpr: "name", SubtitleExpr: "''", QueryPerm: "asset:location:query", RestoreOrder: 10},
	{Name: "medical_member", Label: "健康档案", TitleExpr: "name", SubtitleExpr: "relation", QueryPerm: "medical:member:query", RestoreOrder: 10},
	{Name: "sys_dict_item", Label: "字典项", TitleExpr: "item_label", SubtitleExpr: "dict_type", QueryPerm: "system:dict:query", RestoreOrder: 10},

	// 20: 主业务表
	{Name: "asset_item", Label: "资产台账", TitleExpr: "name", SubtitleExpr: "CONCAT_WS(' · ', brand, model, spec)", QueryPerm: "asset:item:query", RestoreOrder: 20},
	{Name: "subscription_item", Label: "会员订阅", TitleExpr: "name", SubtitleExpr: "vendor", QueryPerm: "subscription:item:query", RestoreOrder: 20},
	{Name: "note_item", Label: "记事本", TitleExpr: "title", SubtitleExpr: "''", QueryPerm: "note:item:query", RestoreOrder: 20},
	{Name: "calendar_item", Label: "日程任务", TitleExpr: "title", SubtitleExpr: "item_type", QueryPerm: "calendar:item:query", RestoreOrder: 20},
	{Name: "shopping_item", Label: "购物清单", TitleExpr: "name", SubtitleExpr: "CASE status WHEN 'TODO' THEN '待买' WHEN 'DONE' THEN '已购' ELSE status END", QueryPerm: "shopping:item:query", RestoreOrder: 20},
	{Name: "bill_item", Label: "周期账单", TitleExpr: "name", SubtitleExpr: "category", QueryPerm: "bill:item:query", RestoreOrder: 20},
	{Name: "sys_custom_reminder", Label: "自定义提醒", TitleExpr: "title", SubtitleExpr: "repeat_type", QueryPerm: "system:reminder:query", RestoreOrder: 20},
	{Name: "relay_recharge", Label: "中转充值", TitleExpr: "platform", SubtitleExpr: "IFNULL(transaction_no, '')", QueryPerm: "relay:recharge:query", RestoreOrder: 20},
	{Name: "site_revenue", Label: "站点收入", TitleExpr: "site_name", SubtitleExpr: "IFNULL(trade_no, '')", QueryPerm: "relay:revenue:query", RestoreOrder: 20},
	{Name: "site_checkin_reward", Label: "签到奖励", TitleExpr: "site_name", SubtitleExpr: "CAST(checkin_date AS CHAR)", QueryPerm: "relay:checkin:query", RestoreOrder: 20},
	{Name: "site_operating_cost", Label: "运营成本", TitleExpr: "name", SubtitleExpr: "IFNULL(provider, '')", QueryPerm: "relay:cost:query", RestoreOrder: 20},
	{Name: "relay_customer", Label: "客户档案", TitleExpr: "name", SubtitleExpr: "IFNULL(tags, '')", QueryPerm: "relay:revenue:query", RestoreOrder: 20},
	{Name: "relay_platform_inventory", Label: "平台库存", TitleExpr: "platform", SubtitleExpr: "credit_currency", QueryPerm: "relay:recharge:query", RestoreOrder: 20},
	{Name: "medical_visit", Label: "就诊记录", TitleExpr: "hospital", SubtitleExpr: "CONCAT(visit_date, ' ', IFNULL(department, ''))", QueryPerm: "medical:visit:query", RestoreOrder: 20},
	{Name: "medical_body_goal", Label: "身材目标", TitleExpr: "CONCAT('身材目标 #', member_id)", SubtitleExpr: "''", QueryPerm: "medical:body:query", RestoreOrder: 20},

	// 30: 子表
	{Name: "asset_attachment", Label: "资产附件", TitleExpr: "file_name", SubtitleExpr: "biz_type", QueryPerm: "asset:attachment:query", RestoreOrder: 30},
	{Name: "subscription_payment", Label: "订阅缴费", TitleExpr: "CONCAT('缴费 ', paid_date)", SubtitleExpr: "CONCAT(amount_cny, ' CNY')", QueryPerm: "subscription:payment:query", RestoreOrder: 30},
	{Name: "medical_expense", Label: "医疗消费", TitleExpr: "item_name", SubtitleExpr: "CAST(paid_date AS CHAR)", QueryPerm: "medical:expense:query", RestoreOrder: 30},
	{Name: "medical_body_log", Label: "体重记录", TitleExpr: "CONCAT('体重记录 ', record_date)", SubtitleExpr: "CONCAT(weight_kg, ' kg')", QueryPerm: "medical:body:query", RestoreOrder: 30},
}

var recycleTableMap = func() map[string]RecycleTable {
	m := make(map[string]RecycleTable, len(recycleTables))
	for _, t := range recycleTables {
		m[t.Name] = t
	}
	return m
}()

type RecycleQuery struct {
	Module   string
	Keyword  string
	FromDate *api.Date
	ToDate   *api.Date
}

type RecycleItemVO struct {
	Module      string   `json:"module"`
	ModuleLabel string   `json:"moduleLabel"`
	ID          api.ID   `json:"id"`
	Title       string   `json:"title"`
	Subtitle    string   `json:"subtitle"`
	DeletedAt   api.Time `json:"deletedAt"`
	DeletedBy   string   `json:"deletedBy"`
}

type RecycleModuleVO struct {
	Module string `json:"module"`
	Label  string `json:"label"`
	Count  int64  `json:"count"`
}

type RecycleItemRef struct {
	Module string `json:"module"`
	ID     api.ID `json:"id"`
}

type RecycleBatchDTO struct {
	Items []RecycleItemRef `json:"items"`
}

type RecycleService struct {
	db *gorm.DB
}

func NewRecycleService(db *gorm.DB) *RecycleService {
	return &RecycleService{db: db}
}

func (s *RecycleService) visibleTables(ctx context.Context, session *cauth.Session) ([]RecycleTable, error) {
	if session == nil || session.TenantID == nil {
		return nil, appErrors.New(appErrors.Unauthorized)
	}
	if session.PlatformAdmin {
		return recycleTables, nil
	}
	perms, err := cauth.LoadPermissionSet(ctx, s.db, session)
	if err != nil {
		return nil, err
	}
	out := make([]RecycleTable, 0, len(recycleTables))
	for _, t := range recycleTables {
		if perms[t.QueryPerm] {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *RecycleService) Modules(ctx context.Context, session *cauth.Session) ([]RecycleModuleVO, error) {
	tables, err := s.visibleTables(ctx, session)
	if err != nil {
		return nil, err
	}
	if len(tables) == 0 {
		return []RecycleModuleVO{}, nil
	}
	unionSQL, args := buildRecycleUnionSQL(tables, *session.TenantID)
	type countRow struct {
		Module string
		Cnt    int64
	}
	var counts []countRow
	sqlStr := fmt.Sprintf("SELECT module, COUNT(*) AS cnt FROM (%s) AS recycle_cnt GROUP BY module", unionSQL)
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(sqlStr, args...).Scan(&counts).Error; err != nil {
		return nil, err
	}
	cntMap := make(map[string]int64, len(counts))
	for _, c := range counts {
		cntMap[c.Module] = c.Cnt
	}
	out := make([]RecycleModuleVO, 0, len(tables))
	for _, t := range tables {
		out = append(out, RecycleModuleVO{
			Module: t.Name,
			Label:  t.Label,
			Count:  cntMap[t.Name],
		})
	}
	return out, nil
}

func (s *RecycleService) Page(ctx context.Context, page api.PageQuery, query RecycleQuery,
	session *cauth.Session) (api.PageResult[RecycleItemVO], error) {
	if query.FromDate != nil && query.ToDate != nil && query.FromDate.Time.After(query.ToDate.Time) {
		return api.PageResult[RecycleItemVO]{}, appErrors.NewMsg(appErrors.ParamError, "开始日期不能晚于结束日期")
	}
	tables, err := s.visibleTables(ctx, session)
	if err != nil {
		return api.PageResult[RecycleItemVO]{}, err
	}
	if mod := strings.TrimSpace(query.Module); mod != "" {
		tbl, ok := recycleTableMap[mod]
		if !ok {
			return api.PageResult[RecycleItemVO]{}, appErrors.New(appErrors.RecycleModuleInvalid)
		}
		allowed := false
		for _, vt := range tables {
			if vt.Name == tbl.Name {
				allowed = true
				break
			}
		}
		if !allowed {
			return api.PageResult[RecycleItemVO]{}, appErrors.New(appErrors.Forbidden)
		}
		tables = []RecycleTable{tbl}
	}
	if len(tables) == 0 {
		return api.NewPageResult([]RecycleItemVO{}, 0, page.Current, page.Size), nil
	}

	unionSQL, args := buildRecycleUnionSQL(tables, *session.TenantID)
	whereParts := []string{"1=1"}
	whereArgs := make([]any, 0, 4)

	if kw := strings.TrimSpace(query.Keyword); kw != "" {
		like := "%" + escapeLike(kw) + "%"
		whereParts = append(whereParts, "(title LIKE ? ESCAPE '!' OR subtitle LIKE ? ESCAPE '!')")
		whereArgs = append(whereArgs, like, like)
	}
	if query.FromDate != nil {
		whereParts = append(whereParts, "deleted_at >= ?")
		whereArgs = append(whereArgs, query.FromDate.Time)
	}
	if query.ToDate != nil {
		whereParts = append(whereParts, "deleted_at < ?")
		whereArgs = append(whereArgs, query.ToDate.Time.AddDate(0, 0, 1))
	}

	whereClause := strings.Join(whereParts, " AND ")
	allArgs := append(args, whereArgs...)

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS recycle_t WHERE %s", unionSQL, whereClause)
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(countSQL, allArgs...).Scan(&total).Error; err != nil {
		return api.PageResult[RecycleItemVO]{}, err
	}
	if total == 0 {
		return api.NewPageResult([]RecycleItemVO{}, 0, page.Current, page.Size), nil
	}

	var rows []recycleRawRow
	dataSQL := fmt.Sprintf(
		"SELECT id, module, title, subtitle, deleted_at, deleted_by FROM (%s) AS recycle_t WHERE %s ORDER BY deleted_at DESC, id DESC LIMIT ? OFFSET ?",
		unionSQL, whereClause,
	)
	dataArgs := append(allArgs, page.Size, page.Offset())
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(dataSQL, dataArgs...).Scan(&rows).Error; err != nil {
		return api.PageResult[RecycleItemVO]{}, err
	}

	userNames := s.loadUserNames(ctx, rows)
	out := make([]RecycleItemVO, 0, len(rows))
	for _, r := range rows {
		label := r.Module
		if tbl, ok := recycleTableMap[r.Module]; ok {
			label = tbl.Label
		}
		deletedBy := fmt.Sprintf("用户#%d", r.DeletedBy)
		if r.DeletedBy == 0 {
			deletedBy = "系统"
		} else if name, ok := userNames[r.DeletedBy]; ok && name != "" {
			deletedBy = name
		}
		out = append(out, RecycleItemVO{
			Module:      r.Module,
			ModuleLabel: label,
			ID:          api.ID(r.ID),
			Title:       r.Title,
			Subtitle:    r.Subtitle,
			DeletedAt:   api.Time{Time: r.DeletedAt},
			DeletedBy:   deletedBy,
		})
	}
	return api.NewPageResult(out, total, page.Current, page.Size), nil
}

type recycleRawRow struct {
	ID        int64
	Module    string
	Title     string
	Subtitle  string
	DeletedAt time.Time
	DeletedBy int64
}

func (s *RecycleService) loadUserNames(ctx context.Context, rows []recycleRawRow) map[int64]string {
	idsMap := map[int64]struct{}{}
	for _, r := range rows {
		if r.DeletedBy > 0 {
			idsMap[r.DeletedBy] = struct{}{}
		}
	}
	if len(idsMap) == 0 {
		return map[int64]string{}
	}
	ids := make([]int64, 0, len(idsMap))
	for id := range idsMap {
		ids = append(ids, id)
	}
	var users []model.SysUser
	if err := s.db.WithContext(tenant.WithIgnore(tenant.WithDeleted(ctx))).
		Select("id, nickname, username").Where("id IN ?", ids).Find(&users).Error; err != nil {
		return map[int64]string{}
	}
	out := make(map[int64]string, len(users))
	for _, u := range users {
		name := strings.TrimSpace(u.Nickname)
		if name == "" {
			name = u.Username
		}
		out[u.ID] = name
	}
	return out
}

func (s *RecycleService) Restore(ctx context.Context, items []RecycleItemRef, session *cauth.Session) (int64, error) {
	resolved, err := s.validateAndSortRefs(ctx, items, session)
	if err != nil {
		return 0, err
	}
	tenantID := *session.TenantID
	err = s.db.WithContext(tenant.WithIgnore(ctx)).Transaction(func(tx *gorm.DB) error {
		for _, it := range resolved {
			sqlStr := fmt.Sprintf(
				"UPDATE %s SET deleted = 0, update_by = ?, update_time = NOW(3) WHERE id = ? AND tenant_id = ? AND deleted = 1",
				it.table.Name,
			)
			res := tx.Exec(sqlStr, session.UserID, int64(it.ref.ID), tenantID)
			if res.Error != nil {
				if isDuplicateKeyError(res.Error) {
					return appErrors.New(appErrors.RecycleConflict)
				}
				return res.Error
			}
			if res.RowsAffected == 0 {
				return appErrors.New(appErrors.RecycleItemNotFound)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return int64(len(resolved)), nil
}

func (s *RecycleService) Purge(ctx context.Context, items []RecycleItemRef, session *cauth.Session) (int64, error) {
	resolved, err := s.validateAndSortRefs(ctx, items, session)
	if err != nil {
		return 0, err
	}
	tenantID := *session.TenantID
	err = s.db.WithContext(tenant.WithIgnore(ctx)).Transaction(func(tx *gorm.DB) error {
		for _, it := range resolved {
			sqlStr := fmt.Sprintf(
				"DELETE FROM %s WHERE id = ? AND tenant_id = ? AND deleted = 1",
				it.table.Name,
			)
			res := tx.Exec(sqlStr, int64(it.ref.ID), tenantID)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return appErrors.New(appErrors.RecycleItemNotFound)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return int64(len(resolved)), nil
}

type resolvedRecycleRef struct {
	ref   RecycleItemRef
	table RecycleTable
}

func (s *RecycleService) validateAndSortRefs(ctx context.Context, items []RecycleItemRef,
	session *cauth.Session) ([]resolvedRecycleRef, error) {
	if session == nil || session.TenantID == nil {
		return nil, appErrors.New(appErrors.Unauthorized)
	}
	if len(items) == 0 {
		return nil, appErrors.NewMsg(appErrors.ParamError, "请选择需要操作的记录")
	}
	visible, err := s.visibleTables(ctx, session)
	if err != nil {
		return nil, err
	}
	allowedMap := make(map[string]RecycleTable, len(visible))
	for _, t := range visible {
		allowedMap[t.Name] = t
	}

	seen := map[string]struct{}{}
	out := make([]resolvedRecycleRef, 0, len(items))
	for _, raw := range items {
		mod := strings.TrimSpace(raw.Module)
		if _, exists := recycleTableMap[mod]; !exists {
			return nil, appErrors.New(appErrors.RecycleModuleInvalid)
		}
		tbl, allowed := allowedMap[mod]
		if !allowed {
			return nil, appErrors.New(appErrors.Forbidden)
		}
		if int64(raw.ID) <= 0 {
			return nil, appErrors.NewMsg(appErrors.ParamError, "记录 ID 不合法")
		}
		key := fmt.Sprintf("%s:%d", mod, int64(raw.ID))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, resolvedRecycleRef{ref: raw, table: tbl})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].table.RestoreOrder != out[j].table.RestoreOrder {
			return out[i].table.RestoreOrder < out[j].table.RestoreOrder
		}
		if out[i].table.Name != out[j].table.Name {
			return out[i].table.Name < out[j].table.Name
		}
		return int64(out[i].ref.ID) < int64(out[j].ref.ID)
	})
	return out, nil
}

func buildRecycleUnionSQL(tables []RecycleTable, tenantID int64) (string, []any) {
	parts := make([]string, 0, len(tables))
	args := make([]any, 0, len(tables))
	for _, t := range tables {
		subExpr := t.SubtitleExpr
		if strings.TrimSpace(subExpr) == "" {
			subExpr = "''"
		}
		parts = append(parts, fmt.Sprintf(
			"SELECT id, '%s' AS module, IFNULL(CAST(%s AS CHAR), '') AS title, IFNULL(CAST(%s AS CHAR), '') AS subtitle, update_time AS deleted_at, update_by AS deleted_by FROM %s WHERE tenant_id = ? AND deleted = 1",
			t.Name, t.TitleExpr, subExpr, t.Name,
		))
		args = append(args, tenantID)
	}
	return strings.Join(parts, " UNION ALL "), args
}

func escapeLike(s string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return r.Replace(s)
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate entry") || strings.Contains(msg, "Error 1062")
}

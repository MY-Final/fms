package tenant

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type RoleService struct {
	db *gorm.DB
}

func NewRoleService(db *gorm.DB) *RoleService { return &RoleService{db: db} }

func (s *RoleService) List(ctx context.Context, tenantID int64) ([]RoleVO, error) {
	var roles []model.SysRole
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("sort ASC, id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		return []RoleVO{}, nil
	}
	roleIDs := make([]int64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var relations []model.SysRolePermission
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND role_id IN ?", tenantID, roleIDs).
		Find(&relations).Error; err != nil {
		return nil, err
	}
	permIDsByRole := map[int64][]int64{}
	allPermIDs := map[int64]bool{}
	for _, relation := range relations {
		permIDsByRole[relation.RoleID] = append(permIDsByRole[relation.RoleID], relation.PermID)
		allPermIDs[relation.PermID] = true
	}
	permCodes := map[int64]string{}
	if len(allPermIDs) > 0 {
		ids := make([]int64, 0, len(allPermIDs))
		for id := range allPermIDs {
			ids = append(ids, id)
		}
		var permissions []model.SysPermission
		if err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&permissions).Error; err != nil {
			return nil, err
		}
		for _, permission := range permissions {
			permCodes[permission.ID] = permission.PermCode
		}
	}
	type countRow struct {
		RoleID int64 `gorm:"column:role_id"`
		Count  int64 `gorm:"column:cnt"`
	}
	var counts []countRow
	if err := s.db.WithContext(ctx).Model(&model.SysUserTenantRole{}).
		Select("role_id, COUNT(*) AS cnt").Where("tenant_id = ?", tenantID).
		Group("role_id").Scan(&counts).Error; err != nil {
		return nil, err
	}
	memberCounts := map[int64]int64{}
	for _, row := range counts {
		memberCounts[row.RoleID] = row.Count
	}
	out := make([]RoleVO, 0, len(roles))
	for _, role := range roles {
		permissionIDs := permIDsByRole[role.ID]
		if permissionIDs == nil {
			permissionIDs = []int64{}
		}
		codes := make([]string, 0, len(permissionIDs))
		for _, permissionID := range permissionIDs {
			if code, ok := permCodes[permissionID]; ok {
				codes = append(codes, code)
			}
		}
		out = append(out, RoleVO{
			ID:              apiID(role.ID),
			RoleCode:        role.RoleCode,
			RoleName:        role.RoleName,
			DataScope:       role.DataScope,
			System:          role.IsSystem == 1,
			Status:          role.Status,
			MemberCount:     memberCounts[role.ID],
			PermissionIDs:   apiIDs(permissionIDs),
			PermissionCodes: codes,
		})
	}
	return out, nil
}

func (s *RoleService) Permissions(ctx context.Context) ([]PermissionVO, error) {
	var permissions []model.SysPermission
	if err := s.db.WithContext(ctx).Where("status = 1 AND module <> 'platform'").
		Order("module ASC, sort ASC").Find(&permissions).Error; err != nil {
		return nil, err
	}
	out := make([]PermissionVO, 0, len(permissions))
	for _, permission := range permissions {
		out = append(out, PermissionVO{
			ID: apiID(permission.ID), PermCode: permission.PermCode, PermName: permission.PermName,
			Module: permission.Module, PermType: permission.PermType,
		})
	}
	return out, nil
}

func (s *RoleService) Create(ctx context.Context, tenantID int64, dto RoleCreateDTO) (int64, error) {
	roleCode := strings.TrimSpace(dto.RoleCode)
	roleName := strings.TrimSpace(dto.RoleName)
	if roleCode == "" {
		return 0, appErrors.NewMsg(appErrors.ParamError, "角色编码不能为空")
	}
	if roleName == "" {
		return 0, appErrors.NewMsg(appErrors.ParamError, "角色名称不能为空")
	}
	var roleID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.SysRole{}).Where("tenant_id = ? AND role_code = ?", tenantID, roleCode).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return appErrors.New(appErrors.RoleCodeExists)
		}
		permissionIDs, err := validatePermissions(tx, toInt64s(dto.PermissionIDs))
		if err != nil {
			return err
		}
		role := model.SysRole{
			TenantID:  tenantID,
			RoleCode:  roleCode,
			RoleName:  roleName,
			DataScope: normalizeDataScope(dto.DataScope),
			IsSystem:  0,
			Status:    1,
			Sort:      100,
		}
		if err := tx.Create(&role).Error; err != nil {
			return err
		}
		roleID = role.ID
		return insertPermissions(tx, tenantID, role.ID, permissionIDs)
	})
	return roleID, err
}

func (s *RoleService) Update(ctx context.Context, tenantID, roleID int64, dto RoleUpdateDTO) error {
	roleName := strings.TrimSpace(dto.RoleName)
	if roleName == "" {
		return appErrors.NewMsg(appErrors.ParamError, "角色名称不能为空")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		role, err := requireRole(tx, tenantID, roleID)
		if err != nil {
			return err
		}
		if role.IsSystem == 1 {
			return appErrors.New(appErrors.RoleSystemReadonly)
		}
		permissionIDs, err := validatePermissions(tx, toInt64s(dto.PermissionIDs))
		if err != nil {
			return err
		}
		if err := tx.Model(&model.SysRole{}).Where("id = ?", role.ID).Updates(map[string]any{
			"role_name":  roleName,
			"data_scope": normalizeDataScope(dto.DataScope),
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("tenant_id = ? AND role_id = ?", tenantID, role.ID).
			Delete(&model.SysRolePermission{}).Error; err != nil {
			return err
		}
		return insertPermissions(tx, tenantID, role.ID, permissionIDs)
	})
}

func (s *RoleService) Delete(ctx context.Context, tenantID, roleID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		role, err := requireRole(tx, tenantID, roleID)
		if err != nil {
			return err
		}
		if role.IsSystem == 1 {
			return appErrors.New(appErrors.RoleSystemReadonly)
		}
		var assigned int64
		if err := tx.Model(&model.SysUserTenantRole{}).
			Where("tenant_id = ? AND role_id = ?", tenantID, role.ID).Count(&assigned).Error; err != nil {
			return err
		}
		if assigned > 0 {
			return appErrors.New(appErrors.RoleInUse)
		}
		if err := tx.Where("id = ?", role.ID).Delete(&model.SysRole{}).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND role_id = ?", tenantID, role.ID).
			Delete(&model.SysRolePermission{}).Error
	})
}

func requireRole(tx *gorm.DB, tenantID, roleID int64) (model.SysRole, error) {
	var role model.SysRole
	if err := tx.Where("id = ? AND tenant_id = ?", roleID, tenantID).Limit(1).Find(&role).Error; err != nil {
		return role, err
	}
	if role.ID == 0 {
		return role, appErrors.New(appErrors.RoleNotFound)
	}
	return role, nil
}

func validatePermissions(tx *gorm.DB, permissionIDs []int64) ([]int64, error) {
	ids := uniqueIDs(permissionIDs)
	if len(ids) == 0 {
		return nil, appErrors.NewMsg(appErrors.PermissionInvalid, "至少选择一个权限点")
	}
	var permissions []model.SysPermission
	if err := tx.Where("id IN ? AND status = 1 AND module <> 'platform'", ids).
		Find(&permissions).Error; err != nil {
		return nil, err
	}
	if len(permissions) != len(ids) {
		return nil, appErrors.New(appErrors.PermissionInvalid)
	}
	return ids, nil
}

func insertPermissions(tx *gorm.DB, tenantID, roleID int64, permissionIDs []int64) error {
	for _, permissionID := range permissionIDs {
		relation := model.SysRolePermission{TenantID: tenantID, RoleID: roleID, PermID: permissionID}
		if err := tx.Create(&relation).Error; err != nil {
			return err
		}
	}
	return nil
}

func normalizeDataScope(scope *string) string {
	if scope != nil && strings.EqualFold(strings.TrimSpace(*scope), "SELF") {
		return "SELF"
	}
	return "ALL"
}

func apiIDs(values []int64) []api.ID {
	out := make([]api.ID, 0, len(values))
	for _, v := range values {
		out = append(out, api.ID(v))
	}
	return out
}

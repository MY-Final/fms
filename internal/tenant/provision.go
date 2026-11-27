package tenant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

const TemplateTenantID int64 = 1

// ProvisionService 负责新租户初始化：建空间 + 复制 4 个内置角色与权限点 + 复制默认字典。
type ProvisionService struct {
	db *gorm.DB
}

func NewProvisionService(db *gorm.DB) *ProvisionService { return &ProvisionService{db: db} }

func (s *ProvisionService) CreateDefaultTenant(ctx context.Context, userID int64, displayName string) (int64, error) {
	var tenantID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		id, err := s.CreateDefaultTenantTx(tx, userID, displayName)
		tenantID = id
		return err
	})
	return tenantID, err
}

// CreateDefaultTenantTx 在调用方事务内创建空间，注册流程要求用户 + 租户 + 角色同事务。
func (s *ProvisionService) CreateDefaultTenantTx(tx *gorm.DB, userID int64, displayName string) (int64, error) {
	name := displayName
	if name == "" {
		name = "我"
	}
	tenant := model.SysTenant{
		TenantCode:  "t" + randomHex(12),
		TenantName:  name + "的空间",
		OwnerUserID: &userID,
		Status:      1,
		Sort:        0,
	}
	if err := tx.Create(&tenant).Error; err != nil {
		return 0, err
	}
	ownerRoleID, err := s.copySystemRoles(tx, tenant.ID)
	if err != nil {
		return 0, err
	}
	if err := s.joinTenantTx(tx, tenant.ID, userID, ownerRoleID); err != nil {
		return 0, err
	}
	if err := copyDefaultDicts(tx, tenant.ID); err != nil {
		return 0, err
	}
	return tenant.ID, nil
}

func (s *ProvisionService) JoinTenant(ctx context.Context, tenantID, userID, roleID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.joinTenantTx(tx, tenantID, userID, roleID)
	})
}

// JoinTenantTx 在调用方事务内加入租户。
func (s *ProvisionService) JoinTenantTx(tx *gorm.DB, tenantID, userID, roleID int64) error {
	return s.joinTenantTx(tx, tenantID, userID, roleID)
}

func (s *ProvisionService) joinTenantTx(tx *gorm.DB, tenantID, userID, roleID int64) error {
	var existing model.SysUserTenant
	err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).Limit(1).Find(&existing).Error
	if err != nil {
		return err
	}
	if existing.ID == 0 {
		membership := model.SysUserTenant{
			TenantID: tenantID,
			UserID:   userID,
			Status:   1,
			JoinTime: time.Now(),
		}
		if err := tx.Create(&membership).Error; err != nil {
			return err
		}
	} else {
		if err := tx.Model(&model.SysUserTenant{}).Where("id = ?", existing.ID).
			Update("status", 1).Error; err != nil {
			return err
		}
	}
	relation := model.SysUserTenantRole{TenantID: tenantID, UserID: userID, RoleID: roleID}
	return tx.Create(&relation).Error
}

func (s *ProvisionService) copySystemRoles(tx *gorm.DB, tenantID int64) (int64, error) {
	var templates []model.SysRole
	if err := tx.Where("tenant_id = ? AND is_system = 1", TemplateTenantID).
		Order("sort ASC").Find(&templates).Error; err != nil {
		return 0, err
	}
	if len(templates) == 0 {
		return 0, appErrors.NewMsg(appErrors.SystemError, "系统模板角色缺失，请联系管理员")
	}
	var ownerRoleID int64
	for _, template := range templates {
		role := model.SysRole{
			TenantID:  tenantID,
			RoleCode:  template.RoleCode,
			RoleName:  template.RoleName,
			DataScope: template.DataScope,
			IsSystem:  1,
			Sort:      template.Sort,
			Status:    1,
		}
		if err := tx.Create(&role).Error; err != nil {
			return 0, err
		}
		if template.RoleCode == "OWNER" {
			ownerRoleID = role.ID
		}
		var permissions []model.SysRolePermission
		if err := tx.Where("tenant_id = ? AND role_id = ?", TemplateTenantID, template.ID).
			Find(&permissions).Error; err != nil {
			return 0, err
		}
		for _, source := range permissions {
			copyRow := model.SysRolePermission{
				TenantID: tenantID,
				RoleID:   role.ID,
				PermID:   source.PermID,
			}
			if err := tx.Create(&copyRow).Error; err != nil {
				return 0, err
			}
		}
	}
	if ownerRoleID == 0 {
		return 0, appErrors.NewMsg(appErrors.SystemError, "系统模板缺少 OWNER 角色，请联系管理员")
	}
	return ownerRoleID, nil
}

func copyDefaultDicts(tx *gorm.DB, tenantID int64) error {
	sql := `INSERT INTO sys_dict_item
		(id, tenant_id, dict_type, item_value, item_label, color, sort, status, is_system, remark,
		 create_by, create_time, update_by, update_time, deleted)
		SELECT UUID_SHORT(), ?, dict_type, item_value, item_label, color, sort, status, is_system, remark,
		       1, NOW(3), 1, NOW(3), 0
		FROM sys_dict_item
		WHERE tenant_id = ? AND deleted = 0 AND is_system = 1`
	return tx.Exec(sql, tenantID, TemplateTenantID).Error
}

func randomHex(n int) string {
	buf := make([]byte, (n+1)/2)
	if _, err := rand.Read(buf); err != nil {
		return "000000000000"
	}
	return hex.EncodeToString(buf)[:n]
}

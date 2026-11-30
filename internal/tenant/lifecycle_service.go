package tenant

import (
	"context"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// LifecycleService 负责空间所有权的转让与成员自助退出。
type LifecycleService struct {
	db *gorm.DB
}

func NewLifecycleService(db *gorm.DB) *LifecycleService { return &LifecycleService{db: db} }

// TransferOwner 把空间所有权转给另一位成员：新的所有者拿到 OWNER 角色，
// 原所有者降级为 ADMIN（空间没有 ADMIN 角色时只移除 OWNER）。
func (s *LifecycleService) TransferOwner(ctx context.Context, tenantID, currentUserID, targetUserID int64) error {
	if targetUserID <= 0 || targetUserID == currentUserID {
		return appErrors.NewMsg(appErrors.ParamError, "请选择其他成员作为新的所有者")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var space model.SysTenant
		if err := tx.Where("id = ? AND deleted = 0", tenantID).Limit(1).Find(&space).Error; err != nil {
			return err
		}
		if space.ID == 0 {
			return appErrors.New(appErrors.TenantNotFound)
		}
		if space.OwnerUserID == nil || *space.OwnerUserID != currentUserID {
			return appErrors.NewMsg(appErrors.Forbidden, "只有空间所有者可以转让所有权")
		}
		var membership model.SysUserTenant
		if err := tx.Where("tenant_id = ? AND user_id = ? AND status = 1", tenantID, targetUserID).
			Limit(1).Find(&membership).Error; err != nil {
			return err
		}
		if membership.ID == 0 {
			return appErrors.New(appErrors.MemberNotFound)
		}
		ownerRoleID, adminRoleID, err := tenantRoleIDs(tx, tenantID)
		if err != nil {
			return err
		}
		if ownerRoleID == 0 {
			return appErrors.NewMsg(appErrors.SystemError, "当前空间缺少 OWNER 角色，无法转让")
		}
		if err := tx.Model(&model.SysTenant{}).Where("id = ?", tenantID).
			Update("owner_user_id", targetUserID).Error; err != nil {
			return err
		}
		if err := assignRole(tx, tenantID, targetUserID, ownerRoleID); err != nil {
			return err
		}
		return demoteOwner(tx, tenantID, currentUserID, ownerRoleID, adminRoleID)
	})
}

// Leave 让成员退出空间；所有者必须先转让所有权。
func (s *LifecycleService) Leave(ctx context.Context, tenantID, userID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := protectOwner(tx, tenantID, userID); err != nil {
			return err
		}
		var membership model.SysUserTenant
		if err := tx.Where("tenant_id = ? AND user_id = ? AND status = 1", tenantID, userID).
			Limit(1).Find(&membership).Error; err != nil {
			return err
		}
		if membership.ID == 0 {
			return appErrors.New(appErrors.MemberNotFound)
		}
		if err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
			Delete(&model.SysUserTenant{}).Error; err != nil {
			return err
		}
		return tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
			Delete(&model.SysUserTenantRole{}).Error
	})
}

func tenantRoleIDs(tx *gorm.DB, tenantID int64) (int64, int64, error) {
	var roles []model.SysRole
	if err := tx.Where("tenant_id = ? AND role_code IN ? AND deleted = 0", tenantID,
		[]string{"OWNER", "ADMIN"}).Find(&roles).Error; err != nil {
		return 0, 0, err
	}
	var ownerID, adminID int64
	for _, role := range roles {
		switch role.RoleCode {
		case "OWNER":
			ownerID = role.ID
		case "ADMIN":
			adminID = role.ID
		}
	}
	return ownerID, adminID, nil
}

func assignRole(tx *gorm.DB, tenantID, userID, roleID int64) error {
	var count int64
	if err := tx.Model(&model.SysUserTenantRole{}).
		Where("tenant_id = ? AND user_id = ? AND role_id = ?", tenantID, userID, roleID).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return tx.Create(&model.SysUserTenantRole{
		TenantID: tenantID, UserID: userID, RoleID: roleID,
	}).Error
}

func demoteOwner(tx *gorm.DB, tenantID, userID, ownerRoleID, adminRoleID int64) error {
	if err := tx.Where("tenant_id = ? AND user_id = ? AND role_id = ?", tenantID, userID, ownerRoleID).
		Delete(&model.SysUserTenantRole{}).Error; err != nil {
		return err
	}
	if adminRoleID == 0 {
		return nil
	}
	return assignRole(tx, tenantID, userID, adminRoleID)
}

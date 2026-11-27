package tenant

import (
	"context"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// MemberService 成员管理。租户 ID 一律由调用方从 token session 传入，不接受前端 tenantId。
type MemberService struct {
	db *gorm.DB
}

func NewMemberService(db *gorm.DB) *MemberService { return &MemberService{db: db} }

func (s *MemberService) List(ctx context.Context, tenantID int64) ([]MemberVO, error) {
	type row struct {
		UserID           int64     `gorm:"column:user_id"`
		NicknameInTenant *string   `gorm:"column:nickname_in_tenant"`
		Status           int8      `gorm:"column:status"`
		JoinTime         time.Time `gorm:"column:join_time"`
		Username         string    `gorm:"column:username"`
		Nickname         string    `gorm:"column:nickname"`
		Avatar           *string   `gorm:"column:avatar"`
	}
	var rows []row
	if err := s.db.WithContext(ctx).Raw(`
		SELECT ut.user_id, ut.nickname_in_tenant, ut.status, ut.join_time,
		       u.username, u.nickname, u.avatar
		FROM sys_user_tenant ut
		JOIN sys_user u ON u.id = ut.user_id AND u.deleted = 0
		WHERE ut.tenant_id = ?
		ORDER BY ut.join_time, ut.user_id`, tenantID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	type roleRow struct {
		UserID   int64  `gorm:"column:user_id"`
		RoleID   int64  `gorm:"column:role_id"`
		RoleCode string `gorm:"column:role_code"`
		RoleName string `gorm:"column:role_name"`
	}
	var roleRows []roleRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT utr.user_id, r.id AS role_id, r.role_code, r.role_name
		FROM sys_user_tenant_role utr
		JOIN sys_role r ON r.id = utr.role_id AND r.deleted = 0
		WHERE utr.tenant_id = ?
		ORDER BY r.sort, r.id`, tenantID).Scan(&roleRows).Error; err != nil {
		return nil, err
	}
	rolesByUser := map[int64][]RoleBriefVO{}
	for _, r := range roleRows {
		rolesByUser[r.UserID] = append(rolesByUser[r.UserID], RoleBriefVO{
			RoleID: apiID(r.RoleID), RoleCode: r.RoleCode, RoleName: r.RoleName,
		})
	}
	out := make([]MemberVO, 0, len(rows))
	for _, r := range rows {
		roles := rolesByUser[r.UserID]
		if roles == nil {
			roles = []RoleBriefVO{}
		}
		out = append(out, MemberVO{
			UserID:           apiID(r.UserID),
			Username:         r.Username,
			Nickname:         r.Nickname,
			NicknameInTenant: r.NicknameInTenant,
			Avatar:           r.Avatar,
			Status:           r.Status,
			JoinTime:         apiTime(r.JoinTime),
			Roles:            roles,
		})
	}
	return out, nil
}

func (s *MemberService) Add(ctx context.Context, tenantID int64, dto MemberAddDTO) error {
	if strings.TrimSpace(dto.Username) == "" {
		return appErrors.NewMsg(appErrors.ParamError, "账号不能为空")
	}
	if len(dto.RoleIDs) == 0 {
		return appErrors.NewMsg(appErrors.ParamError, "至少选择一个角色")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.SysUser
		if err := tx.Where("username = ? AND status = 1", strings.TrimSpace(dto.Username)).
			Limit(1).Find(&user).Error; err != nil {
			return err
		}
		if user.ID == 0 {
			return appErrors.New(appErrors.UserNotFound)
		}
		var existing model.SysUserTenant
		if err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, user.ID).
			Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if existing.ID != 0 && existing.Status == 1 {
			return appErrors.New(appErrors.MemberExists)
		}
		roleIDs, err := validateRoles(tx, tenantID, toInt64s(dto.RoleIDs))
		if err != nil {
			return err
		}
		nickname := resolveNickname(dto.NicknameInTenant, user)
		if existing.ID == 0 {
			membership := model.SysUserTenant{
				TenantID:         tenantID,
				UserID:           user.ID,
				NicknameInTenant: nickname,
				Status:           1,
				JoinTime:         time.Now(),
			}
			if err := tx.Create(&membership).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&model.SysUserTenant{}).Where("id = ?", existing.ID).
			Updates(map[string]any{"status": 1, "nickname_in_tenant": nickname}).Error; err != nil {
			return err
		}
		return replaceRoles(tx, tenantID, user.ID, roleIDs)
	})
}

func (s *MemberService) UpdateRoles(ctx context.Context, tenantID, userID int64, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return appErrors.NewMsg(appErrors.ParamError, "至少选择一个角色")
	}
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
		ids, err := validateRoles(tx, tenantID, roleIDs)
		if err != nil {
			return err
		}
		return replaceRoles(tx, tenantID, userID, ids)
	})
}

func (s *MemberService) Remove(ctx context.Context, tenantID, userID, currentUserID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := protectOwner(tx, tenantID, userID); err != nil {
			return err
		}
		if currentUserID != 0 && currentUserID == userID {
			return appErrors.New(appErrors.SelfProtected)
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

func protectOwner(tx *gorm.DB, tenantID, userID int64) error {
	var tenant model.SysTenant
	if err := tx.Where("id = ?", tenantID).Limit(1).Find(&tenant).Error; err != nil {
		return err
	}
	if tenant.OwnerUserID != nil && *tenant.OwnerUserID == userID {
		return appErrors.New(appErrors.OwnerProtected)
	}
	return nil
}

func validateRoles(tx *gorm.DB, tenantID int64, roleIDs []int64) ([]int64, error) {
	ids := uniqueIDs(roleIDs)
	if len(ids) == 0 {
		return nil, appErrors.NewMsg(appErrors.ParamError, "至少选择一个角色")
	}
	var roles []model.SysRole
	if err := tx.Where("tenant_id = ? AND id IN ? AND status = 1", tenantID, ids).Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) != len(ids) {
		return nil, appErrors.NewMsg(appErrors.RoleNotFound, "角色不存在或已停用")
	}
	for _, role := range roles {
		if strings.EqualFold(role.RoleCode, "OWNER") {
			return nil, appErrors.NewMsg(appErrors.OwnerProtected, "所有者角色不能直接分配")
		}
	}
	return ids, nil
}

func replaceRoles(tx *gorm.DB, tenantID, userID int64, roleIDs []int64) error {
	if err := tx.Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Delete(&model.SysUserTenantRole{}).Error; err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		relation := model.SysUserTenantRole{TenantID: tenantID, UserID: userID, RoleID: roleID}
		if err := tx.Create(&relation).Error; err != nil {
			return err
		}
	}
	return nil
}

func resolveNickname(nickname *string, user model.SysUser) *string {
	if nickname != nil && strings.TrimSpace(*nickname) != "" {
		v := strings.TrimSpace(*nickname)
		return &v
	}
	if strings.TrimSpace(user.Nickname) != "" {
		return &user.Nickname
	}
	return &user.Username
}

func uniqueIDs(values []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(values))
	for _, v := range values {
		if v > 0 && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
